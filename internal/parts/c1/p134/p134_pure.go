//go:build !arm64 && !amd64

package p134

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p133"
	"unsafe"
)

func Fn479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, A, af, k, B, q, C, r, D, s, ag, ah, t, E, u int32
	var F, l, ai, aj, ak, v, al, am, G, w, x, H, an, I, J, y int32
	var d, e, ao, ap, aq, ar, K, as, L, g, f, at, N, au, av, c int32
	var O, aw, ax, ay, P, Q, z, R, S, T, U, h, V, W, X, Y int32
	var i, n, az, aA, aB, o, Z, aa, p, ab, ac, ad, j int32
	var aC int64
	_, _ = ak, aB
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	A = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	aC = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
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
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 12868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+106450, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ad = m.G1
	Fn277(m, ad+12852, 575, ad+2009)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 12868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 29262
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+106450, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	as = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if N == 0 {
		goto q
	}
	au = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	c = au
r:
	if c == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
t:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	P = m.Env.PyObject_VectorcallMethod(m, ay, b+64, int32(-2147483645), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto g
	}
	z = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		S = z
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto g
	}
	S = R
u:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if P != 0 {
		h = P
		goto v
	}
s:
	U = m.G1
	Fn277(m, U+12852, 576, U+2009)
	a = m.M
	h = 0
v:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		j = h
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	G = (2 - l2) & 3
	if G == 0 {
		y = l2
		goto w
	}
	w = l2
	x = b + 56 + l2<<2
	H = G
x:
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if an == 0 {
		i = w
		goto a
	}
	I = w + 1
	J = H + -1
	if J != 0 {
		w = I
		x = x + 4
		H = J
		goto x
	}
	y = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = y
	e = b + 56 + y<<2
y:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao == 0 {
		i = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ap != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	v = 0
	al = m.G1
	am = Fn411(m, l3, B, b+64, v, b+56, l2, k, al+12868, v)
	a = m.M
	if am < v {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	s = 0
	ag = m.G1
	ah = Fn411(m, l3, B, b+64, s, b+56, l2, k, ag+12868, s)
	a = m.M
	if ah < s {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto i
z:
	aq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aq == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ar == 0 {
		goto p
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto y
	}
	goto e
q:
	av = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	c = av
	goto r
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G28
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+67755)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+61306)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+47936)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96620, b)
	a = m.M
	j = d
	goto n
}
func Fn981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, af, b, ag, w, x, E, y, ah, ai, j, s, aj, ak, al, t int32
	var F, d, z, A, h, u, am, an, ao, G, H, ap, I, aq, J, ar int32
	var as, c, K, L, at, k, au, av, B, aw, ax, ay, e, N, az, aA int32
	var aB, aC, aD, C, O, P, Q, aE, l, R, S, T, v, i, aF, U int32
	var aG, V, aH, aI, n, W, X, Y, Z, aa, o, p, q, ab, aJ, f int32
	var g, ac, ad, ae, r int32
	var aK int64
	_, _ = al, ao
	D = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ag = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 69448
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, u+106450, b)
	a = m.M
a:
	ae = m.G1
	Fn780(m, ae+69226, 334, ae+2244)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	if f == 0 {
		r = g
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		r = g
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = g
	goto e
c:
	Fn746(m, o)
	a = m.M
	Fn746(m, p)
	a = m.M
	ab = m.G1
	Fn780(m, ab+69226, q, ab+2244)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = aJ
	g = A
	goto b
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto q
	}
	T = 337
	v = 0
	i = Fn948(m, d, v, v)
	a = m.M
	if i != 0 {
		goto r
	}
	o = v
	p = 0
	q = T
	goto c
s:
	aE = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(aE != 0)
	goto d
t:
	az = m.G26
	if e == az {
		goto k
	}
	aA = m.G14
	if e == aA {
		goto k
	}
	aB = m.G5
	if e != aB {
		goto u
	}
k:
	aC = m.G26
	C = base.B2i32(e == aC)
v:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	Q = 0
	if C < Q {
		o = Q
		p = c
		q = z
		goto c
	}
	l = C
	goto d
m:
	o = 0
	p = N
	q = z
	goto c
w:
	ap = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if J == 0 {
		goto x
	}
	ar = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	c = ar
y:
	if c != 0 {
		goto z
	}
	o = h
	p = 0
	q = z
	goto c
A:
	if j == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	z = 336
	A = 0
	h = Fn948(m, d, A, A)
	a = m.M
	if h != 0 {
		goto w
	}
	N = 0
	goto m
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto f
i:
	y = 0
	ah = m.G1
	ai = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ah+69448, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < y {
		goto A
	}
	if l2 != 0 {
		d = j
		goto f
	}
	if j != 0 {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 69448
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107070
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, s+106450, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
x:
	as = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	c = as
	goto y
z:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	at = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[6])))
	au = m.G5
	if k != au {
		goto D
	}
	av = m.G5
	if c == av {
		l = 1
		goto d
	}
g:
	e = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if e != 0 {
		goto t
	}
	N = c
	goto m
D:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G25
	if B == aw {
		goto g
	}
	ax = m.G27
	if B != ax {
		goto E
	}
	if c != k {
		goto g
	}
	l = 1
	goto d
E:
	ay = m.G33
	if B != ay {
		goto g
	}
	if c != k {
		goto s
	}
	l = 1
	goto d
u:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aD
	goto v
q:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = d
		g = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = d
	g = aa
	goto b
r:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[7])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if V == 0 {
		goto F
	}
	aH = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	n = aH
G:
	if n == 0 {
		o = v
		p = i
		q = T
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W <= 1073741823 {
		goto H
	}
	f = d
	g = n
	goto b
F:
	aI = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	n = aI
	goto G
H:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		f = d
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = d
	g = n
	goto b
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
	aI = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 24030
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107070
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, v+106450, b)
	a = m.M
b:
	ac = m.G1
	Fn780(m, ac+23997, 390, ac+2244)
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
	Fn780(m, Z+23997, n, Z+2244)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = aH
	i = 0
	goto c
p:
	an = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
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
	ag = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, af+24030, y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 24030
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107070
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, s+106450, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[8])))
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
	V = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[9])))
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
	aI = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 23793
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107070
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, v+106450, b)
	a = m.M
b:
	ac = m.G1
	Fn780(m, ac+23760, 396, ac+2244)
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
	Fn780(m, Z+23760, n, Z+2244)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = aH
	i = 0
	goto c
p:
	an = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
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
	ag = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, af+23793, y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 23793
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107070
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, s+106450, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[8])))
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
	V = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[10])))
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
func Fn1002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, af, b, ag, w, x, E, y, ah, ai, j, s, aj, ak, al, t int32
	var F, d, z, A, h, u, am, an, ao, G, H, ap, I, aq, J, ar int32
	var as, c, K, L, at, k, au, av, B, aw, ax, ay, e, N, az, aA int32
	var aB, aC, aD, C, O, P, Q, aE, l, R, S, T, v, i, aF, U int32
	var aG, V, aH, aI, n, W, X, Y, Z, aa, o, p, q, ab, aJ, f int32
	var g, ac, ad, ae, r int32
	var aK int64
	_, _ = al, ao
	D = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ag = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 69448
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, u+106450, b)
	a = m.M
a:
	ae = m.G1
	Fn780(m, ae+69136, 482, ae+2244)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	if f == 0 {
		r = g
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		r = g
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = g
	goto e
c:
	Fn746(m, o)
	a = m.M
	Fn746(m, p)
	a = m.M
	ab = m.G1
	Fn780(m, ab+69136, q, ab+2244)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = aJ
	g = A
	goto b
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto q
	}
	T = 485
	v = 0
	i = Fn948(m, d, v, v)
	a = m.M
	if i != 0 {
		goto r
	}
	o = v
	p = 0
	q = T
	goto c
s:
	aE = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(aE != 0)
	goto d
t:
	az = m.G26
	if e == az {
		goto k
	}
	aA = m.G14
	if e == aA {
		goto k
	}
	aB = m.G5
	if e != aB {
		goto u
	}
k:
	aC = m.G26
	C = base.B2i32(e == aC)
v:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	Q = 0
	if C < Q {
		o = Q
		p = c
		q = z
		goto c
	}
	l = C
	goto d
m:
	o = 0
	p = N
	q = z
	goto c
w:
	ap = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if J == 0 {
		goto x
	}
	ar = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	c = ar
y:
	if c != 0 {
		goto z
	}
	o = h
	p = 0
	q = z
	goto c
A:
	if j == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	z = 484
	A = 0
	h = Fn948(m, d, A, A)
	a = m.M
	if h != 0 {
		goto w
	}
	N = 0
	goto m
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto f
i:
	y = 0
	ah = m.G1
	ai = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ah+69448, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < y {
		goto A
	}
	if l2 != 0 {
		d = j
		goto f
	}
	if j != 0 {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 69448
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107070
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, s+106450, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
x:
	as = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	c = as
	goto y
z:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	at = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[11])))
	au = m.G5
	if k != au {
		goto D
	}
	av = m.G5
	if c == av {
		l = 1
		goto d
	}
g:
	e = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if e != 0 {
		goto t
	}
	N = c
	goto m
D:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G25
	if B == aw {
		goto g
	}
	ax = m.G27
	if B != ax {
		goto E
	}
	if c != k {
		goto g
	}
	l = 1
	goto d
E:
	ay = m.G33
	if B != ay {
		goto g
	}
	if c != k {
		goto s
	}
	l = 1
	goto d
u:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aD
	goto v
q:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = d
		g = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = d
	g = aa
	goto b
r:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[7])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if V == 0 {
		goto F
	}
	aH = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	n = aH
G:
	if n == 0 {
		o = v
		p = i
		q = T
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W <= 1073741823 {
		goto H
	}
	f = d
	g = n
	goto b
F:
	aI = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	n = aI
	goto G
H:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		f = d
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = d
	g = n
	goto b
}
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, af, b, ag, w, x, E, y, ah, ai, j, s, aj, ak, al, t int32
	var F, d, z, A, h, u, am, an, ao, G, H, ap, I, aq, J, ar int32
	var as, c, K, L, at, k, au, av, B, aw, ax, ay, e, N, az, aA int32
	var aB, aC, aD, C, O, P, Q, aE, l, R, S, T, v, i, aF, U int32
	var aG, V, aH, aI, n, W, X, Y, Z, aa, o, p, q, ab, aJ, f int32
	var g, ac, ad, ae, r int32
	var aK int64
	_, _ = al, ao
	D = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ag = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 62496
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, u+106450, b)
	a = m.M
a:
	ae = m.G1
	Fn780(m, ae+62344, 495, ae+2244)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	if f == 0 {
		r = g
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		r = g
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = g
	goto e
c:
	Fn746(m, o)
	a = m.M
	Fn746(m, p)
	a = m.M
	ab = m.G1
	Fn780(m, ab+62344, q, ab+2244)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = aJ
	g = A
	goto b
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto q
	}
	T = 498
	v = 0
	i = Fn948(m, d, v, v)
	a = m.M
	if i != 0 {
		goto r
	}
	o = v
	p = 0
	q = T
	goto c
s:
	aE = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(aE != 0)
	goto d
t:
	az = m.G26
	if e == az {
		goto k
	}
	aA = m.G14
	if e == aA {
		goto k
	}
	aB = m.G5
	if e != aB {
		goto u
	}
k:
	aC = m.G26
	C = base.B2i32(e == aC)
v:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	Q = 0
	if C < Q {
		o = Q
		p = c
		q = z
		goto c
	}
	l = C
	goto d
m:
	o = 0
	p = N
	q = z
	goto c
w:
	ap = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if J == 0 {
		goto x
	}
	ar = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	c = ar
y:
	if c != 0 {
		goto z
	}
	o = h
	p = 0
	q = z
	goto c
A:
	if j == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	z = 497
	A = 0
	h = Fn948(m, d, A, A)
	a = m.M
	if h != 0 {
		goto w
	}
	N = 0
	goto m
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto f
i:
	y = 0
	ah = m.G1
	ai = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ah+62496, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < y {
		goto A
	}
	if l2 != 0 {
		d = j
		goto f
	}
	if j != 0 {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 62496
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107070
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, s+106450, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
x:
	as = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	c = as
	goto y
z:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	at = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[11])))
	au = m.G5
	if k != au {
		goto D
	}
	av = m.G5
	if c == av {
		l = 1
		goto d
	}
g:
	e = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if e != 0 {
		goto t
	}
	N = c
	goto m
D:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G25
	if B == aw {
		goto g
	}
	ax = m.G27
	if B != ax {
		goto E
	}
	if c != k {
		goto g
	}
	l = 1
	goto d
E:
	ay = m.G33
	if B != ay {
		goto g
	}
	if c != k {
		goto s
	}
	l = 1
	goto d
u:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aD
	goto v
q:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = d
		g = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = d
	g = aa
	goto b
r:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[12])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if V == 0 {
		goto F
	}
	aH = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	n = aH
G:
	if n == 0 {
		o = v
		p = i
		q = T
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W <= 1073741823 {
		goto H
	}
	f = d
	g = n
	goto b
F:
	aI = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	n = aI
	goto G
H:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		f = d
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = d
	g = n
	goto b
}
func Fn1008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aa, b, ab, s, t, y, u, ac, ad, f, k, ae, af, ag, l int32
	var z, e, g, ah, ai, aj, n, ak, al, am, A, B, C, D, E, o int32
	var v, an, ao, ap, F, G, aq, ar, d, H, I, as, J, at, K, au int32
	var av, c, p, L, N, O, aw, ax, h, P, w, Q, R, S, ay, az int32
	var q, r, T, U, V, W, i, X, Y, Z, j int32
	var aA int64
	_, _ = ag, am
	x = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ab = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == x {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 50236
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107070
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+106450, b)
	a = m.M
b:
	Z = m.G1
	Fn780(m, Z+50111, 521, Z+2244)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
d:
	if e == 0 {
		j = i
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		j = i
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = i
	goto c
a:
	W = m.G1
	Fn780(m, W+50111, 523, W+2244)
	a = m.M
	i = 0
	goto d
n:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	D = b + 68
	E = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	if v != an {
		goto p
	}
	F = 24
q:
	G = *(*int32)(unsafe.Add(a, uint32(o+F)))
	if G == 0 {
		goto i
	}
	aq = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, D, -2147483646, 0)
	a = m.M
	d = aq
r:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if d == 0 {
		goto a
	}
	as = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[15])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if K == 0 {
		goto s
	}
	au = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	c = au
t:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto u
	}
	if 1073741823 < p {
		goto k
	}
	L = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, ax, b+64, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto f
	}
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		R = w
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto f
	}
	R = Q
w:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if h == 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[17])))
	q = m.Env.PyUnicode_Join(m, az, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if q == 0 {
		goto x
	}
	if 1073741823 < r {
		i = q
		goto d
	}
	T = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = q
	goto d
y:
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto n
	}
	ah = m.G1
	ai = m.G6
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+52889)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto e
h:
	u = 0
	ac = m.G1
	ad = Fn927(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, ac+50236, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad < u {
		goto y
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 50236
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107070
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106450, b+32)
	a = m.M
	goto b
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
i:
	ar = m.Env.PyObject_VectorcallDict(m, o, D, int32(-2147483646), int32(0))
	a = m.M
	d = ar
	goto r
p:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if ao&8 == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)+28))
	F = ap
	goto q
s:
	av = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	c = av
	goto t
u:
	if 1073741823 < p {
		goto a
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
x:
	if 1073741823 < r {
		goto a
	}
	U = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
}
func Fn1027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aa, b, ab, s, t, y, u, ac, ad, f, k, ae, af, ag, l int32
	var z, e, g, ah, ai, aj, n, ak, al, am, A, B, C, D, E, o int32
	var v, an, ao, ap, F, G, aq, ar, d, H, I, as, J, at, K, au int32
	var av, c, p, L, N, O, aw, ax, h, P, w, Q, R, S, ay, az int32
	var q, r, T, U, V, W, i, X, Y, Z, j int32
	var aA int64
	_, _ = ag, am
	x = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ab = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == x {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 50236
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107070
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+106450, b)
	a = m.M
b:
	Z = m.G1
	Fn780(m, Z+50152, 668, Z+2244)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
d:
	if e == 0 {
		j = i
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		j = i
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = i
	goto c
a:
	W = m.G1
	Fn780(m, W+50152, 670, W+2244)
	a = m.M
	i = 0
	goto d
n:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	D = b + 68
	E = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	if v != an {
		goto p
	}
	F = 24
q:
	G = *(*int32)(unsafe.Add(a, uint32(o+F)))
	if G == 0 {
		goto i
	}
	aq = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, D, -2147483646, 0)
	a = m.M
	d = aq
r:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if d == 0 {
		goto a
	}
	as = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[15])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if K == 0 {
		goto s
	}
	au = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	c = au
t:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto u
	}
	if 1073741823 < p {
		goto k
	}
	L = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, ax, b+64, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto f
	}
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		R = w
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto f
	}
	R = Q
w:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if h == 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[17])))
	q = m.Env.PyUnicode_Join(m, az, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if q == 0 {
		goto x
	}
	if 1073741823 < r {
		i = q
		goto d
	}
	T = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = q
	goto d
y:
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto n
	}
	ah = m.G1
	ai = m.G6
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+52889)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto e
h:
	u = 0
	ac = m.G1
	ad = Fn927(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, ac+50236, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad < u {
		goto y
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 50236
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107070
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+106450, b+32)
	a = m.M
	goto b
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
i:
	ar = m.Env.PyObject_VectorcallDict(m, o, D, int32(-2147483646), int32(0))
	a = m.M
	d = ar
	goto r
p:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if ao&8 == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)+28))
	F = ap
	goto q
s:
	av = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	c = av
	goto t
u:
	if 1073741823 < p {
		goto a
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
x:
	if 1073741823 < r {
		goto a
	}
	U = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
}
func Fn1280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, q, r, z, ag, ah, f, k, ai, aj, ak, l, A int32
	var s, B, al, t, am, h, C, n, an, ao, ap, D, E, F, aq, ar int32
	var as, G, d, at, au, u, v, H, I, J, K, g, i, L, N, c int32
	var O, P, Q, R, w, av, S, T, aw, ax, ay, az, aA, U, V, W int32
	var aB, aC, X, Y, Z, aD, x, o, aa, e, p, ab, ac, ad, j int32
	var aE int64
	_, _, _ = ak, ap, aA
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	af = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	if l3 == y {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 63658
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 107070
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+106450, b+16)
	a = m.M
a:
	ad = m.G1
	Fn1193(m, ad+63641, 183, ad+2429)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		j = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		j = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = e
	goto c
j:
	if 1073741823 < x {
		e = o
		goto b
	}
	aa = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = o
	goto b
k:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aD
	o = Z
	goto j
l:
	Y = m.G1
	Fn1193(m, Y+63641, 187, Y+2429)
	a = m.M
	Z = 0
	goto k
q:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[21])))
	X = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	if X != 0 {
		Z = X
		goto k
	}
	goto l
d:
	W = m.G1
	Fn1193(m, W+63641, 185, W+2429)
	a = m.M
	e = 0
	goto b
e:
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = m.G32
	if at == au {
		goto r
	}
	g = 0
	i = d
	L = b + 76
	N = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	c = Fn1200(m, i, L, N)
	a = m.M
	if g == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if c == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if av&4 == 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(w)+56))
	if S == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T != 0 {
		goto q
	}
u:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = m.G1
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, ax+71406, b)
	a = m.M
	goto l
v:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto w
	}
	aq = m.G20
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, F, ar)
	a = m.M
	if as == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	G = Fn1199(m, t)
	a = m.M
	if G == 0 {
		goto d
	}
	d = G
	goto e
x:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	B = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	am = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, al, t, am)
	a = m.M
	if h == 0 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	d = h
	goto e
h:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	s = l
	goto g
i:
	ag = m.G1
	ah = Fn1234(m, l3, l1+l2<<2, b+72, b+68, l2, q, ag+63658)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah < 0 {
		goto x
	}
	if l2 != 0 {
		s = f
		goto g
	}
	if f != 0 {
		s = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 63658
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 107070
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, k+106450, b+48)
	a = m.M
	goto a
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	goto i
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
A:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto n
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	g = v
	i = u
	L = b + 72
	N = 2
	goto s
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(U <= 1073741823) {
		e = c
		goto b
	}
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	x = V
	o = c
	goto j
}
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, A, ah, k, B, r, C, s, D, ai, aj, t, E, u, F int32
	var l, ak, al, am, an, ao, G, v, w, H, ap, I, J, x, d, e int32
	var aq, ar, as, at, K, L, au, y, av, z, aw, h, N, O, ax, ay int32
	var az, P, c, aA, Q, R, S, T, U, V, W, aB, f, g, X, Y int32
	var n, Z, aa, i, o, aC, aD, aE, p, ab, ac, q, ad, ae, af, j int32
	var aF int64
	_, _ = am, aE
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	B = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 28854
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+106450, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	af = m.G1
	Fn1541(m, af+28840, 167, af+1088)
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
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 28854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29262
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+106450, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	L = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[24])))
	z = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[25])))
	aw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, z, aw)
	a = m.M
	if h == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		c = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	c = h
j:
	aA = m.Env.PyObject_SetItem(m, c, y, au)
	a = m.M
	if aA < 0 {
		V = c
		goto k
	}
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
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		f = y
		g = S
		goto m
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	f = y
	g = U
m:
	if f == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		j = g
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = g
	goto d
n:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto u
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
v:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap == 0 {
		i = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto v
	}
	x = I
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
w:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq == 0 {
		i = d
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ar != 0 {
		goto x
	}
	i = d + 1
	goto a
o:
	an = m.G1
	ao = Fn1588(m, l3, B, b+56, b+72, l2, k, an+28854)
	a = m.M
	if ao < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ai = m.G1
	aj = Fn1588(m, l3, B, b+56, b+72, l2, k, ai+28854)
	a = m.M
	if aj < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
x:
	as = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if at == 0 {
		goto s
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto w
	}
	goto e
k:
	Fn1526(m, V)
	a = m.M
	W = m.G1
	Fn1541(m, W+28840, 173, W+1088)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = aB
	g = 0
	goto m
t:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto C
	}
	ax = m.G20
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	P = Fn1543(m, z)
	a = m.M
	if P != 0 {
		c = P
		goto j
	}
D:
	V = 0
	goto k
}
func Fn1600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, A, ah, k, B, r, C, s, D, ai, aj, t, E, u, F int32
	var l, ak, al, am, an, ao, G, v, w, H, ap, I, J, x, d, e int32
	var aq, ar, as, at, K, L, au, y, av, z, aw, h, N, O, ax, ay int32
	var az, P, c, aA, Q, R, S, T, U, V, W, aB, f, g, X, Y int32
	var n, Z, aa, i, o, aC, aD, aE, p, ab, ac, q, ad, ae, af, j int32
	var aF int64
	_, _ = am, aE
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
	B = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 79854
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29262
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+106450, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	af = m.G1
	Fn1541(m, af+79840, 176, af+1088)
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
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 79854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29262
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+106450, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	L = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[24])))
	z = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	aw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, z, aw)
	a = m.M
	if h == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		c = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	c = h
j:
	aA = m.Env.PyObject_SetItem(m, c, y, au)
	a = m.M
	if aA < 0 {
		V = c
		goto k
	}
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
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		f = y
		g = S
		goto m
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	f = y
	g = U
m:
	if f == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		j = g
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = g
	goto d
n:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto u
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
v:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap == 0 {
		i = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto v
	}
	x = I
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
w:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq == 0 {
		i = d
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ar != 0 {
		goto x
	}
	i = d + 1
	goto a
o:
	an = m.G1
	ao = Fn1588(m, l3, B, b+56, b+72, l2, k, an+79854)
	a = m.M
	if ao < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ai = m.G1
	aj = Fn1588(m, l3, B, b+56, b+72, l2, k, ai+79854)
	a = m.M
	if aj < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
x:
	as = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if at == 0 {
		goto s
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto w
	}
	goto e
k:
	Fn1526(m, V)
	a = m.M
	W = m.G1
	Fn1541(m, W+79840, 183, W+1088)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = aB
	g = 0
	goto m
t:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto C
	}
	ax = m.G20
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	P = Fn1543(m, z)
	a = m.M
	if P != 0 {
		c = P
		goto j
	}
D:
	V = 0
	goto k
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
	aZ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 59265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107070
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+106450, b)
	a = m.M
a:
	at = m.G1
	Fn3061(m, at+59253, 60, at+1860)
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
	Fn3061(m, ao+59253, j, ao+1860)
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
	D = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[30])))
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
	ax = Fn3150(m, l3, l1+l2<<2, b+64, b+76, l2, u, aw+59265)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 59265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107070
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+106450, b+32)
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
	m.Env.PyErr_SetString(m, aY, aW+53042)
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
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[32])))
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
	J = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[31])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[33])))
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
func Fn3197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Z, b, aa, r, s, v, ab, ac, e, k, ad, ae, af, l, w int32
	var c, x, y, ag, t, ah, i, z, n, ai, aj, ak, A, B, C, al int32
	var am, an, D, g, E, ao, ap, d, F, G, H, I, J, h, aq, o int32
	var ar, K, as, at, L, au, N, O, P, Q, R, S, T, U, av, j int32
	var p, V, f, W, X, Y, q int32
	var aw int64
	_, _ = af, ak
	u = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	aa = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == u {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 98233
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107070
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+106450, b)
	a = m.M
a:
	Y = m.G1
	Fn3061(m, Y+98221, 372, Y+1860)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
b:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		q = f
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = f
	goto d
e:
	if 1073741823 < p {
		f = j
		goto b
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	goto b
i:
	U = m.G1
	Fn3061(m, U+98221, T, U+1860)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	j = 0
	p = av
	goto e
j:
	f = 0
	goto b
r:
	S = m.G1
	Fn3061(m, S+98221, 374, S+1860)
	a = m.M
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	R = m.G1
	Fn3061(m, R+98221, 374, R+1860)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	E = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ap, b+64, int32(-2147483645), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto m
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto n
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		goto r
	}
	J = m.Env.PyObject_Size(m, d)
	a = m.M
	if J != -1 {
		goto s
	}
	T = 375
	goto i
t:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto u
	}
	al = m.G20
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_GivenExceptionMatches(m, C, am)
	a = m.M
	if an == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn3064(m, t)
	a = m.M
	if D == 0 {
		goto k
	}
	g = D
	goto f
v:
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
w:
	y = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
	t = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[36])))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ag, t, ah)
	a = m.M
	if i == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		g = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	g = i
	goto f
g:
	if l2 != 1 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	c = l
	goto c
h:
	ab = m.G1
	ac = Fn3150(m, l3, l1+l2<<2, b+64, b+60, l2, r, ab+98233)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac < 0 {
		goto v
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 98233
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107070
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+106450, b+32)
	a = m.M
	goto a
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto h
s:
	if 2 < J {
		goto y
	}
	h = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if h != 0 {
		goto z
	}
	T = 376
	goto i
y:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N <= 1073741823 {
		goto A
	}
	f = d
	goto b
z:
	aq = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	if o < 1073741824 {
		goto B
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ar
o:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = at
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	j = h
	p = au
	goto e
B:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(K))) = o + 1
	if o == 1073741823 {
		goto o
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = o + 2
	goto o
A:
	O = N + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	j = d
	p = O
	goto e
}
func Fn3369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, ag, c, l, ah, ai, x, aj, ak, al, q, y, am, an, z, ao int32
	var ap, aq, b, n, ar, h, as, at, r, au, av, aw, ax, e, ay, az int32
	var aA, aB, aC, s, A, B, i, C, D, E, o, F, aD, aE, aF, G int32
	var aG, aH, f, aI, aJ, t, u, H, I, J, K, g, j, L, N, aK int32
	var k, O, P, Q, R, S, T, U, V, v, W, X, p, Y, Z, aa int32
	var ab, d, aL, ac, ad, ae, aM, aN, af int32
	_ = aF
	w = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ah {
	case 0:
		goto p
	case 1:
		goto q
	default:
		af = w
	}
r:
	m.G0 = c + 16
	return af
h:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = aN
	goto r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3243(m, l0)
	a = m.M
	goto h
c:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		goto b
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = ae + 1
	goto b
a:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aL == 0 {
		goto b
	}
	ac = m.G1
	Fn3340(m)
	a = m.M
	Fn3230(m, ac+65596, d, ac+1058)
	a = m.M
	goto b
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		d = n
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
q:
	if l2 != 0 {
		goto c
	}
	d = 92
	goto a
p:
	ai = m.G5
	if l2 == ai {
		goto s
	}
	x = 88
	if l2 == 0 {
		d = x
		goto a
	}
	aj = m.G1
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.Env.PyErr_SetString(m, al, aj+68036)
	a = m.M
	d = x
	goto a
s:
	q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = m.G9
	an = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[39])))
	if y == am {
		goto t
	}
	ao = m.G10
	if y != ao {
		goto u
	}
t:
	ap = Fn3361(m, q, z)
	a = m.M
	b = ap
v:
	n = 90
	if b == 0 {
		d = n
		goto a
	}
	ar = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[40])))
	as = m.G5
	if h != as {
		goto w
	}
	at = m.G5
	if b != at {
		goto d
	}
	i = 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if i == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = 1
x:
	o = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if o != 0 {
		goto y
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 75299
	aD = m.G17
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, F+67446, c)
	a = m.M
	d = 92
	goto a
u:
	aq = m.Env.PyObject_GetItem(m, q, z)
	a = m.M
	b = aq
	goto v
d:
	e = m.Env.PyObject_RichCompare(m, b, h, int32(2))
	a = m.M
	if e == 0 {
		goto i
	}
	ay = m.G26
	if e == ay {
		goto k
	}
	az = m.G14
	if e == az {
		goto k
	}
	aA = m.G5
	if e != aA {
		goto z
	}
k:
	aB = m.G26
	s = base.B2i32(e == aB)
A:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if s < 0 {
		goto i
	}
	i = s
	goto e
w:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = m.G25
	if r == au {
		goto d
	}
	av = m.G27
	if r != av {
		goto B
	}
	if b != h {
		goto d
	}
	i = 1
	goto e
B:
	aw = m.G33
	if r != aw {
		goto d
	}
	if b == h {
		i = 1
		goto e
	}
	ax = m.Env.PyUnicode_Equal(m, b, h)
	a = m.M
	i = base.B2i32(ax != 0)
	goto e
z:
	aC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	s = aC
	goto A
y:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		f = o
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+32))
	f = aH
C:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G32
	if aI == aJ {
		goto D
	}
	g = 0
	j = f
	L = -2147483647
	N = c + 8
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	k = Fn3260(m, j, N, L)
	a = m.M
	if g == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	S = 92
	if k == 0 {
		d = S
		goto a
	}
	T = Fn3360(m, l0, k, c+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if T == 1 {
		goto F
	}
	if T != 0 {
		d = S
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
D:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
G:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
H:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto o
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	g = u
	j = t
	L = 2
	N = c + 4
	goto E
F:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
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
	aD = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[41])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 44671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+106450, b)
	a = m.M
a:
	ad = m.G1
	Fn3396(m, ad+44648, 108, ad+2957)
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
	aq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[43])))
	t = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44])))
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
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[42])))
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
	ah = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, r, ag+44671)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 44671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107070
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+106450, b+32)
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
	Fn3396(m, aa+44648, 110, aa+2957)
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
func Fn3533(m *base.Module) int32 {
	a := m.M
	var Y, b, n, o, p, Z, q, r, aa, s, g, ab, t, u, ac, v int32
	var w, ad, x, y, ae, z, h, af, ag, A, c, ah, ai, aj, ak, al int32
	var am, an, B, d, ao, ap, aq, ar, as, at, C, D, au, E, i, av int32
	var aw, F, G, ax, H, I, ay, J, e, az, aA, aB, K, L, aC, N int32
	var j, aD, aE, O, k, aF, aG, P, Q, aH, R, f, aI, aJ, aK, S int32
	var l, aL, aM, T, U, V, aN, aO, W, X int32
	var aP, aQ, aR int64
	Y = m.G0
	b = Y - 32
	m.G0 = b
	n = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	aQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[55]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62]))) = A
	if A == 0 {
		goto a
	}
	c = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	B = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = B
	if B == 0 {
		goto a
	}
	d = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	C = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73]))) = E
	if E == 0 {
		goto a
	}
	i = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[78]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80]))) = J
	if J == 0 {
		goto a
	}
	e = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	K = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[85]))) = N
	if N == 0 {
		goto a
	}
	j = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88]))) = O
	if O == 0 {
		goto a
	}
	k = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[93]))) = R
	if R == 0 {
		goto a
	}
	f = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	S = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))) = S
	if S == 0 {
		goto a
	}
	l = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99]))) = V
	if V == 0 {
		goto a
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = m.G1
	W = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[100]))) = W
	if W != 0 {
		X = 0
		goto b
	}
a:
	X = -1
b:
	m.G0 = b + 32
	return X
}
func Fn4026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aa, b, ab, o, p, v, q, ac, ad, e, h, ae, af, ag, i int32
	var w, d, r, j, x, ah, ai, aj, k, ak, al, am, y, z, an, A int32
	var ao, B, ap, aq, c, C, D, E, ar, as, at, F, G, au, av, aw int32
	var ax, f, H, ay, az, l, I, J, K, L, N, O, P, Q, R, S int32
	var T, s, U, V, W, X, aA, t, n, Y, Z, g int32
	var aB int64
	_, _, _, _, _ = ag, aj, am, at, aw
	u = 0
	aa = m.G0
	b = aa - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	ab = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	if l3 == u {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 38350
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 107070
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+106450, b+48)
	a = m.M
b:
	Z = m.G1
	Fn3811(m, Z+38118, 5034, Z+1634)
	a = m.M
	g = 0
c:
	m.G0 = b + 128
	return g
g:
	if 1073741823 < t {
		g = n
		goto c
	}
	Y = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		g = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = n
	goto c
a:
	X = m.G1
	Fn3811(m, X+38118, 5035, X+1634)
	a = m.M
	if d != 0 {
		goto o
	}
	g = 0
	goto c
p:
	an = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[102])))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if B == 0 {
		goto q
	}
	ap = m.T0[B].(func(*base.Module, int32, int32) int32)(m, j, A)
	a = m.M
	c = ap
r:
	if c == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
s:
	D = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if D != 0 {
		goto t
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 56828
	ar = m.G17
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, E+67446, b+16)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto a
	}
	s = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		V = s
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto a
	}
	V = U
u:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
v:
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if j != 0 {
		goto p
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59187
	ah = m.G17
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, x+67446, b)
	a = m.M
	goto a
e:
	if l2 != 1 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	d = i
	goto d
f:
	q = 0
	ac = m.G1
	ad = Fn3972(m, l3, l1+l2<<2, b+112, q, b+108, l2, o, ac+38350, q)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad < q {
		goto v
	}
	if l2 != 0 {
		d = e
		goto d
	}
	if e != 0 {
		d = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h + 38350
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h + 107070
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+106450, b+80)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	goto f
q:
	aq = m.Env.PyObject_GetAttr(m, j, A)
	a = m.M
	c = aq
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 69944
		au = m.G17
		av = *(*int32)(unsafe.Add(a, uint32(au)))
		aw = m.Env.PyErr_Format(m, av, G+67446, b+32)
		a = m.M
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	ax = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[103])))
	if f == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
x:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[104])))
	l = m.Env.PyObject_VectorcallMethod(m, az, b+112, int32(-2147483645), f)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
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
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if l == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(R <= 1073741823) {
		g = d
		goto c
	}
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	t = S
	n = d
	goto g
o:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aA
	n = 0
	goto g
}
func Fn5053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, q, ax, n, r, e, F, ay, az, aA, s, G, aB, aC, H, I int32
	var o, t, u, aD, J, x, b, v, f, aE, aF, K, aG, y, L, z int32
	var N, O, A, B, P, Q, aH, aI, aJ, R, S, T, U, V, W, X int32
	var w, Y, Z, aK, aa, C, aL, ab, aM, aN, d, D, ac, aO, E, aP int32
	var p, ad, ae, aQ, aR, aS, af, c, aT, ag, aU, ah, aV, aW, g, ai int32
	var aj, ak, al, am, an, ao, aX, ap, aY, aq, aZ, ar, a0, a1, as, h int32
	var i, j, k, a2, at, au, l, av int32
	_ = aA
	aw = m.G0
	q = aw - 16
	m.G0 = q
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ax != 0 {
		av = 0
		goto p
	}
	n = 0
	if l2 == n {
		h = n
		i = n
		j = n
		k = n
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if e != 0 {
		goto q
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 98260
	ay = m.G43
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, F+10711, q)
	a = m.M
	s = 0
	h = s
	i = s
	j = s
	k = s
a:
	Fn4616(m, k)
	a = m.M
	Fn4616(m, j)
	a = m.M
	Fn4616(m, i)
	a = m.M
	Fn4616(m, h)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a2 == 0 {
		l = n
		goto b
	}
	at = 0
	Fn4949(m, at)
	a = m.M
	au = m.G1
	Fn4659(m, au+37198, 1543, au+1823)
	a = m.M
	l = at
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	av = l
p:
	m.G0 = q + 16
	return av
q:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = m.G11
	if G == aB {
		goto r
	}
	aC = m.G13
	if G != aC {
		goto s
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H <= 1073741823 {
		goto t
	}
	x = 0
	b = e
	v = 0
e:
	f = x
u:
	if v != 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aE != aF {
		goto w
	}
	if K <= f {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aG+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if L < 1073741824 {
		O = L
		A = y
		goto f
	}
	B = y
g:
	W = f + 1
	X = B
x:
	w = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = X
	if w == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
d:
	aK = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[105])))
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if ab == 0 {
		goto y
	}
	aM = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, C, aa)
	a = m.M
	d = aM
z:
	if d != 0 {
		goto A
	}
B:
	D = 0
	h = D
	i = D
	j = D
	k = b
	goto a
s:
	o = 0
	t = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if t == o {
		h = o
		i = o
		j = o
		k = o
		goto a
	}
	u = 0
	aD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	if J == u {
		h = u
		i = u
		j = u
		k = t
		goto a
	}
	x = -1
	b = t
	v = J
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	I = 0
	x = I
	b = e
	v = I
	goto e
h:
	h = as
	i = 0
	j = d
	k = b
	goto a
i:
	as = 0
	goto h
j:
	aX = m.G26
	ap = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ap {
		goto C
	}
	aY = m.G26
	*(*int32)(unsafe.Add(a, uint32(aY))) = ap + 1
C:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	aZ = m.G26
	if 1073741823 < aq {
		l = aZ
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	a0 = m.G26
	if ar != 0 {
		l = a0
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a1 = m.G26
	l = a1
	goto b
A:
	ac = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[106])))
	E = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[107])))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aO, E, aP)
	a = m.M
	if p == 0 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		c = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	c = p
k:
	aT = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[108])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ah == 0 {
		goto E
	}
	aV = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	g = aV
F:
	if g != 0 {
		goto G
	}
	h = 0
	i = c
	j = d
	k = b
	goto a
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	T = m.G14
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		l = T
		goto b
	}
	V = m.G14
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	l = V
	goto b
v:
	P = m.T0[v].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		W = f
		X = P
		goto x
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto c
	}
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = Fn4694(m, Q, aI)
	a = m.M
	if aJ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
	B = A
	goto g
w:
	if K <= f {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		B = z
		goto g
	}
	O = N
	A = z
	goto f
y:
	aN = m.Env.PyObject_GetAttr(m, C, aa)
	a = m.M
	d = aN
	goto z
D:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto H
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, ae, aR)
	a = m.M
	if aS == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	af = Fn4666(m, E)
	a = m.M
	if af == 0 {
		goto i
	}
	c = af
	goto k
E:
	aW = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	g = aW
	goto F
G:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ak = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	if ak == -1 {
		as = g
		goto h
	}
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
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if ak == 0 {
		f = W
		goto u
	}
	goto j
	goto j
}
func Fn5054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, q, ax, n, r, e, F, ay, az, aA, s, G, aB, aC, H, I int32
	var o, t, u, aD, J, x, b, v, f, aE, aF, K, aG, y, L, z int32
	var N, O, A, B, P, Q, aH, aI, aJ, R, S, T, U, V, W, X int32
	var w, Y, Z, aK, aa, C, aL, ab, aM, aN, d, D, ac, aO, E, aP int32
	var p, ad, ae, aQ, aR, aS, af, c, aT, ag, aU, ah, aV, aW, g, ai int32
	var aj, ak, al, am, an, ao, aX, ap, aY, aq, aZ, ar, a0, a1, as, h int32
	var i, j, k, a2, at, au, l, av int32
	_ = aA
	aw = m.G0
	q = aw - 16
	m.G0 = q
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ax != 0 {
		av = 0
		goto p
	}
	n = 0
	if l2 == n {
		h = n
		i = n
		j = n
		k = n
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if e != 0 {
		goto q
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 98260
	ay = m.G43
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, F+10711, q)
	a = m.M
	s = 0
	h = s
	i = s
	j = s
	k = s
a:
	Fn4616(m, k)
	a = m.M
	Fn4616(m, j)
	a = m.M
	Fn4616(m, i)
	a = m.M
	Fn4616(m, h)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a2 == 0 {
		l = n
		goto b
	}
	at = 0
	Fn4949(m, at)
	a = m.M
	au = m.G1
	Fn4659(m, au+37198, 1545, au+1823)
	a = m.M
	l = at
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	av = l
p:
	m.G0 = q + 16
	return av
q:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = m.G11
	if G == aB {
		goto r
	}
	aC = m.G13
	if G != aC {
		goto s
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H <= 1073741823 {
		goto t
	}
	x = 0
	b = e
	v = 0
e:
	f = x
u:
	if v != 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aE != aF {
		goto w
	}
	if K <= f {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aG+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if L < 1073741824 {
		O = L
		A = y
		goto f
	}
	B = y
g:
	W = f + 1
	X = B
x:
	w = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = X
	if w == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
d:
	aK = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[105])))
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if ab == 0 {
		goto y
	}
	aM = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, C, aa)
	a = m.M
	d = aM
z:
	if d != 0 {
		goto A
	}
B:
	D = 0
	h = D
	i = D
	j = D
	k = b
	goto a
s:
	o = 0
	t = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if t == o {
		h = o
		i = o
		j = o
		k = o
		goto a
	}
	u = 0
	aD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	if J == u {
		h = u
		i = u
		j = u
		k = t
		goto a
	}
	x = -1
	b = t
	v = J
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	I = 0
	x = I
	b = e
	v = I
	goto e
h:
	h = as
	i = 0
	j = d
	k = b
	goto a
i:
	as = 0
	goto h
j:
	aX = m.G26
	ap = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ap {
		goto C
	}
	aY = m.G26
	*(*int32)(unsafe.Add(a, uint32(aY))) = ap + 1
C:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	aZ = m.G26
	if 1073741823 < aq {
		l = aZ
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	a0 = m.G26
	if ar != 0 {
		l = a0
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a1 = m.G26
	l = a1
	goto b
A:
	ac = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[106])))
	E = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[107])))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aO, E, aP)
	a = m.M
	if p == 0 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		c = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	c = p
k:
	aT = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[109])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ah == 0 {
		goto E
	}
	aV = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	g = aV
F:
	if g != 0 {
		goto G
	}
	h = 0
	i = c
	j = d
	k = b
	goto a
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	T = m.G14
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		l = T
		goto b
	}
	V = m.G14
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	l = V
	goto b
v:
	P = m.T0[v].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		W = f
		X = P
		goto x
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto c
	}
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = Fn4694(m, Q, aI)
	a = m.M
	if aJ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
	B = A
	goto g
w:
	if K <= f {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		B = z
		goto g
	}
	O = N
	A = z
	goto f
y:
	aN = m.Env.PyObject_GetAttr(m, C, aa)
	a = m.M
	d = aN
	goto z
D:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto H
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, ae, aR)
	a = m.M
	if aS == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	af = Fn4666(m, E)
	a = m.M
	if af == 0 {
		goto i
	}
	c = af
	goto k
E:
	aW = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	g = aW
	goto F
G:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ak = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	if ak == -1 {
		as = g
		goto h
	}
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
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if ak == 0 {
		f = W
		goto u
	}
	goto j
	goto j
}
func Fn5876(m *base.Module, l0 int32) int32 {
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
	var bN, bO, bP, bQ, d, h, i, j, k, l int32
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
	b = m.Env.X_PyDict_NewPresized(m, int32(30))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[110])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[111])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = m.Env.PyDict_SetItem(m, b, w, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[112])))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	E = m.Env.PyDict_SetItem(m, b, B, D)
	a = m.M
	if E < 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[113])))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	J = m.Env.PyDict_SetItem(m, b, G, I)
	a = m.M
	if J < 0 {
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[114])))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	P = m.Env.PyDict_SetItem(m, b, L, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[115])))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	T = *(*int32)(unsafe.Add(a, uint32(S)+32))
	U = m.Env.PyDict_SetItem(m, b, R, T)
	a = m.M
	if U < 0 {
		goto a
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[116])))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+36))
	Z = m.Env.PyDict_SetItem(m, b, W, Y)
	a = m.M
	if Z < 0 {
		goto a
	}
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[117])))
	ac = m.G5
	ad = m.Env.PyDict_SetItem(m, b, ab, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[118])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[119])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[120])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[121])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[122])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[123])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[124])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[125])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[126])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[127])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+48))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[128])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[129])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[130])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+60))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[131])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+64))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[132])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+68))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[133])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[134])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+76))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[135])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+80))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[136])))
	bB = m.G5
	bC = m.Env.PyDict_SetItem(m, b, bA, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[137])))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	bH = m.Env.PyDict_SetItem(m, b, bE, bG)
	a = m.M
	if bH < 0 {
		goto a
	}
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[138])))
	bK = m.G26
	bL = m.Env.PyDict_SetItem(m, b, bJ, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[139])))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+88))
	bQ = m.Env.PyDict_SetItem(m, b, bN, bP)
	a = m.M
	if bQ < 0 {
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
	Fn5882(m, l+87467, 375, l+1538)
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
func Fn5878(m *base.Module, l0 int32) int32 {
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
	var bN, bO, bP, bQ, d, h, i, j, k, l int32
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
	b = m.Env.X_PyDict_NewPresized(m, int32(30))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[110])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[111])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = m.Env.PyDict_SetItem(m, b, w, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[112])))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	E = m.Env.PyDict_SetItem(m, b, B, D)
	a = m.M
	if E < 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[113])))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	J = m.Env.PyDict_SetItem(m, b, G, I)
	a = m.M
	if J < 0 {
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[114])))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	P = m.Env.PyDict_SetItem(m, b, L, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[115])))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	T = *(*int32)(unsafe.Add(a, uint32(S)+32))
	U = m.Env.PyDict_SetItem(m, b, R, T)
	a = m.M
	if U < 0 {
		goto a
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[116])))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+36))
	Z = m.Env.PyDict_SetItem(m, b, W, Y)
	a = m.M
	if Z < 0 {
		goto a
	}
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[117])))
	ac = m.G5
	ad = m.Env.PyDict_SetItem(m, b, ab, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[118])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[119])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[120])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[121])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[122])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[123])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[124])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[125])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[126])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[127])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+48))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[128])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[129])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[130])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+60))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[131])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+64))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[132])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+68))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[133])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[134])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+76))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[135])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+80))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[136])))
	bB = m.G5
	bC = m.Env.PyDict_SetItem(m, b, bA, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[137])))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	bH = m.Env.PyDict_SetItem(m, b, bE, bG)
	a = m.M
	if bH < 0 {
		goto a
	}
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[138])))
	bK = m.G26
	bL = m.Env.PyDict_SetItem(m, b, bJ, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[139])))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+88))
	bQ = m.Env.PyDict_SetItem(m, b, bN, bP)
	a = m.M
	if bQ < 0 {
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
	Fn5882(m, l+87467, 1066, l+1538)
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
func Fn5900(m *base.Module, l0 int32) {
	a := m.M
	var ao, ap, aq, ar, as, at, au, b, x, y, c, z, A, d, B, C int32
	var e, D, E, f, F, G, g, H, I, h, J, K, i, L, N, j int32
	var O, P, k, Q, R, l, S, T, n, U, V, o, W, X, p, Y int32
	var Z, q, aa, ab, r, ac, ad, s, ae, af, t, ag, ah, u, ai, aj int32
	var v, ak, al, w, am, an, av, aw int32
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+196))
	if ap == 0 {
		goto a
	}
	aq = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aq != 0 {
		goto a
	}
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if at != ar+3219 {
		goto a
	}
	au = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if au != 0 {
		goto w
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+160))
	m.T0[aw].(func(*base.Module, int32))(m, l0)
	a = m.M
w:
	return
}
func Fn5971(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, c, bP, d, e, bQ, bR, f, g, h, i int32
	b = m.Env.X_PyDict_NewPresized(m, int32(31))
	a = m.M
	if b == 0 {
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = m.Env.PyDict_SetItem(m, b, k, n)
	a = m.M
	if o < 0 {
		goto a
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141])))
	r = m.G5
	s = m.Env.PyDict_SetItem(m, b, q, r)
	a = m.M
	if s < 0 {
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[142])))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.Env.PyDict_SetItem(m, b, u, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = m.Env.PyDict_SetItem(m, b, z, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[144])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	H = m.Env.PyDict_SetItem(m, b, E, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	N = m.Env.PyDict_SetItem(m, b, J, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[146])))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	S = m.Env.PyDict_SetItem(m, b, P, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[147])))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+32))
	X = m.Env.PyDict_SetItem(m, b, U, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[148])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[149])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[150])))
	ai = m.G5
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[151])))
	am = m.G5
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[152])))
	aq = m.G5
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[153])))
	au = m.G5
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[154])))
	ay = m.G5
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[155])))
	aC = m.G5
	aD = m.Env.PyDict_SetItem(m, b, aB, aC)
	a = m.M
	if aD < 0 {
		goto a
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[156])))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	aI = m.Env.PyDict_SetItem(m, b, aF, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[157])))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+40))
	aN = m.Env.PyDict_SetItem(m, b, aK, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[158])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+44))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[159])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[160])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[161])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[162])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+60))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[163])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+64))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[164])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+68))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[165])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[166])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[167])))
	bz = m.G5
	bA = m.Env.PyDict_SetItem(m, b, by, bz)
	a = m.M
	if bA < 0 {
		goto a
	}
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[168])))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+80))
	bF = m.Env.PyDict_SetItem(m, b, bC, bE)
	a = m.M
	if bF < 0 {
		goto a
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[169])))
	bI = m.G26
	bJ = m.Env.PyDict_SetItem(m, b, bH, bI)
	a = m.M
	if bJ < 0 {
		goto a
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[170])))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+84))
	bO = m.Env.PyDict_SetItem(m, b, bL, bN)
	a = m.M
	if bO < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	bP = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[171])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[171])))
	f = bR
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	return c
b:
	i = m.G1
	Fn5981(m, i+87561, 146, i+1665)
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
func Fn5993(m *base.Module, l0 int32) {
	a := m.M
	var ao, ap, aq, ar, as, at, au, b, x, y, c, z, A, d, B, C int32
	var e, D, E, f, F, G, g, H, I, h, J, K, i, L, N, j int32
	var O, P, k, Q, R, l, S, T, n, U, V, o, W, X, p, Y int32
	var Z, q, aa, ab, r, ac, ad, s, ae, af, t, ag, ah, u, ai, aj int32
	var v, ak, al, w, am, an, av, aw int32
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+196))
	if ap == 0 {
		goto a
	}
	aq = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aq != 0 {
		goto a
	}
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if at != ar+3278 {
		goto a
	}
	au = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if au != 0 {
		goto w
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+160))
	m.T0[aw].(func(*base.Module, int32))(m, l0)
	a = m.M
w:
	return
}
func Fn6744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ak, b, A, w, i, al, am, d, j, k, B, l, C, an, D int32
	var E, e, ao, x, ap, aq, ar, as, at, F, G, H, I, n, au, av int32
	var aw, c, J, K, L, ax, o, ay, az, N, aA, p, O, P, g, Q int32
	var R, S, T, U, V, f, q, W, X, r, Y, Z, s, aa, ab, y int32
	var ac, aB, aC, aD, aE, aF, ad, ae, t, af, ag, u, ah, ai, aj, h int32
	var aG, aH, v int64
	_, _, _, _ = ao, as, aw, aF
	z = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	if l3 == z {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto i
	}
	if l2 != 0 {
		goto j
	}
	i = 0
	al = m.G1
	am = Fn6687(m, l3, l1+l2<<2, b+64, i, b+80, i, w, al+48392, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am < i {
		goto o
	}
	if d != 0 {
		goto p
	}
	y = b + 64
k:
	ac = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 48392
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, ac+96562, b+48)
	a = m.M
o:
	if d == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	aj = m.G1
	Fn6255(m, aj+48376, 401, aj+2714)
	a = m.M
	h = 0
c:
	m.G0 = b + 96
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		h = f
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		h = f
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = f
	goto c
l:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = V
	goto b
h:
	Q = m.G1
	Fn6255(m, Q+48376, 401, Q+2714)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		f = 0
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	T = 0
	if S != 0 {
		f = T
		goto b
	}
	U = g
	V = T
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
s:
	ax = m.G2
	o = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	az = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	N = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	p = Fn6695(m, ay, ax+3518, az, c, N, N, aA)
	a = m.M
	if p == 0 {
		g = c
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		f = p
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P == 0 {
		U = c
		V = p
		goto l
	}
	f = p
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 48392
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 29262
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+106450, b+16)
	a = m.M
	goto a
n:
	at = *(*int32)(unsafe.Add(a, uint32(l)+152))
	F = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if F != 0 {
		c = F
		goto m
	}
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		g = G
		goto h
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	g = I
	goto h
i:
	if l2 != 0 {
		goto j
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 48392
	ap = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, x+96562, b)
	a = m.M
	goto a
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		y = b + 64 | 4
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		y = b + 64 | 8
		goto k
	}
	B = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[179])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[180])))
	if C < 1 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if an != 36 {
		goto n
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[180]))) = E
	e = *(*int32)(unsafe.Add(a, uint32(D+958836+E<<2)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	ao = m.Env.PyObject_Init(m, e, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto m
}
func Fn6796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ad, b, ae, s, t, y, u, af, ag, g, n, ah, ai, aj, o int32
	var z, c, A, B, ak, v, al, i, C, p, am, an, ao, D, E, F int32
	var ap, aq, ar, G, H, h, j, as, at, d, I, J, K, L, N, O int32
	var P, k, Q, R, S, T, U, V, W, au, av, aw, ax, X, Y, q int32
	var ay, az, Z, aA, r, w, aa, e, f, ab, ac, l int32
	var aB int64
	_, _ = aj, ao
	x = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ae = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	if l3 == x {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 67349
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, p+106450, b)
	a = m.M
a:
	H = m.G1
	Fn6255(m, H+67333, 977, H+2714)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		l = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = e
	goto c
q:
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[186])))
	if av == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if ax&32 == 0 {
		goto s
	}
r:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X <= 1073741823 {
		goto t
	}
	e = d
	f = c
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if k == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	U = m.G1
	Fn6255(m, U+67333, 978, U+2714)
	a = m.M
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W != 0 {
		e = V
		f = W
		goto b
	}
	l = V
	goto c
e:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		k = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, at, b+64, int32(-2147483645), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if d != 0 {
		goto q
	}
	P = m.G1
	Fn6255(m, P+67333, 978, P+2714)
	a = m.M
	e = 0
	f = c
	goto b
u:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto v
	}
	ap = m.G20
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_GivenExceptionMatches(m, F, aq)
	a = m.M
	if ar == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	G = Fn6258(m, v)
	a = m.M
	if G != 0 {
		h = G
		goto e
	}
w:
	k = 0
	goto i
x:
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
y:
	B = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[184])))
	al = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ak, v, al)
	a = m.M
	if i == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		h = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	h = i
	goto e
g:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = o
	goto f
h:
	u = 0
	af = m.G1
	ag = Fn6687(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, af+67349, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag < u {
		goto x
	}
	if l2 != 0 {
		c = g
		goto f
	}
	if g != 0 {
		c = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 67349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, n+106450, b+32)
	a = m.M
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
n:
	if 1073741823 < w {
		e = r
		f = c
		goto b
	}
	aa = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		e = r
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = r
	f = c
	goto b
s:
	q = 0
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	Fn6291(m, az, q, q, q)
	a = m.M
	Z = m.G1
	Fn6255(m, Z+67333, 979, Z+2714)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	r = q
	w = aA
	goto n
t:
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	r = d
	w = Y
	goto n
}
func Fn7790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ad, b, ae, s, t, y, af, ag, e, n, ah, ai, aj, o, z int32
	var d, A, ak, u, al, k, B, p, am, an, ao, C, D, E, ap, aq int32
	var ar, F, G, f, H, I, J, K, L, N, v, as, O, at, P, au int32
	var av, c, aw, Q, R, ax, ay, az, aA, aB, S, q, aC, T, U, aD int32
	var aE, aF, aG, aH, V, g, W, X, aI, aJ, l, Y, r, Z, w, aa int32
	var h, i, ab, ac, j int32
	var aK int64
	var aL, aM float64
	_, _ = aj, ao
	x = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	ae = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == x {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 13885
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, p+106450, b)
	a = m.M
a:
	G = m.G1
	Fn7703(m, G+13862, 193, G+2629)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
d:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		j = i
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = i
	goto c
e:
	Fn7687(m, r)
	a = m.M
	Z = m.G1
	Fn7703(m, Z+13862, 194, Z+2629)
	a = m.M
	w = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == w {
		j = w
		goto c
	}
	h = aa
	i = w
	goto d
f:
	r = 0
	goto e
g:
	H = m.Env.PyObject_IsInstance(m, d, f)
	a = m.M
	if H == -1 {
		r = f
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if H != 0 {
		goto p
	}
	K = m.G14
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		v = K
		goto q
	}
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	v = N
q:
	if d != 0 {
		h = d
		i = v
		goto d
	}
	j = v
	goto c
r:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto s
	}
	ap = m.G20
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_GivenExceptionMatches(m, E, aq)
	a = m.M
	if ar == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	F = Fn7705(m, u)
	a = m.M
	if F != 0 {
		f = F
		goto g
	}
	goto f
t:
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
h:
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[188])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[189])))
	al = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ak, u, al)
	a = m.M
	if k == 0 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		f = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
	f = k
	goto g
i:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto h
j:
	af = m.G1
	ag = Fn7780(m, l3, l1+l2<<2, b+64, b+76, l2, s, af+13885)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < 0 {
		goto t
	}
	if l2 != 0 {
		d = e
		goto h
	}
	if e != 0 {
		d = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 13885
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, n+106450, b+32)
	a = m.M
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
p:
	as = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[190])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if P == 0 {
		goto w
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	c = au
x:
	if c == 0 {
		goto f
	}
	aw = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[191])))
	if c == Q {
		g = 1
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G27
	if R != ax {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay&-6 != 8 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = base.B2i32(az == 1000)
l:
	if q != 0 {
		g = q
		goto b
	}
z:
	aC = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[192])))
	if c == T {
		g = 1
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = m.G27
	if U != aD {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE&-6 != 8 {
		g = 0
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = base.B2i32(aF == 1001)
b:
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
	aI = m.G14
	aJ = m.G26
	if g != 0 {
		goto B
	}
	l = aI
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		h = d
		i = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	h = d
	i = l
	goto d
w:
	av = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	c = av
	goto x
y:
	aA = m.G25
	if R == aA {
		aL = *(*float64)(unsafe.Add(a, uint32(c)+8))
		q = base.F64_eq(aL, float64(1000))
		goto l
	}
	aB = m.Env.PyObject_RichCompare(m, c, Q, int32(2))
	a = m.M
	S = Fn7789(m, aB)
	a = m.M
	if S < 0 {
		r = c
		goto e
	}
	q = S
	goto l
A:
	aG = m.G25
	if U == aG {
		aM = *(*float64)(unsafe.Add(a, uint32(c)+8))
		g = base.F64_eq(aM, float64(1001))
		goto b
	}
	aH = m.Env.PyObject_RichCompare(m, c, T, int32(2))
	a = m.M
	V = Fn7789(m, aH)
	a = m.M
	if V < 0 {
		r = c
		goto e
	}
	g = V
	goto b
B:
	l = aJ
	goto C
}
func Fn7993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, d, c, at, au, av, aw, ax, h, E, ay, az, aA, F, aB, aC int32
	var G, H, o, aD, I, J, u, aE, aF, v, b, k, f, aG, aH, K int32
	var aI, w, L, x, N, y, O, z, P, Q, aJ, aK, aL, R, S, T int32
	var U, V, A, W, p, X, Y, i, Z, aa, aM, aN, e, ab, ac, aO int32
	var aP, aQ, aR, ad, ae, af, ag, j, ah, B, aS, aT, ai, aj, ak, q int32
	var al, am, l, n, r, s, an, ao, g, ap, aq, C, aU, ar, t, D int32
	_ = aA
	as = m.G0
	d = as - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch at {
	case 0:
		goto s
	case 1:
		goto t
	default:
		D = 0
	}
i:
	m.G0 = d + 16
	return D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7843(m, l0)
	a = m.M
	D = t
	goto i
a:
	C = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aU == C {
		t = C
		goto b
	}
	ar = m.G1
	Fn7976(m)
	a = m.M
	Fn7830(m, ar+37198, 176, ar+2662)
	a = m.M
	t = C
	goto b
c:
	if g == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
j:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		g = r
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		g = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = r
	goto c
d:
	if n == 0 {
		g = l
		goto c
	}
	r = l
	s = n
	goto j
f:
	f = v
u:
	if k != 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aG != aH {
		goto w
	}
	if K <= f {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(aI+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if L < 1073741824 {
		y = w
		O = L
		goto k
	}
	z = w
l:
	A = f + 1
	W = z
x:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	if p == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
y:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	e = m.Env.PyObject_VectorcallMethod(m, aN, d+8, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	aO = m.G26
	if e == aO {
		goto o
	}
	aP = m.G14
	if e == aP {
		goto o
	}
	aQ = m.G5
	if e != aQ {
		goto z
	}
o:
	aR = m.G26
	ae = base.B2i32(e == aR)
A:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if ae == 0 {
		f = A
		goto u
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
B:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	ai = m.Env.PyObject_VectorcallMethod(m, aT, d+8, int32(-2147483647), B)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if ai == 0 {
		l = B
		n = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	D = ai
	goto i
t:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	if l2 == u {
		l = u
		n = J
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = aF
	b = J
	k = aE
	goto f
s:
	au = m.G5
	if l2 == au {
		goto C
	}
	if l2 == 0 {
		goto a
	}
	av = m.G1
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+38840)
	a = m.M
	goto a
C:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = E + 98260
		ay = m.G43
		az = *(*int32)(unsafe.Add(a, uint32(ay)))
		aA = m.Env.PyErr_Format(m, az, E+10711, d)
		a = m.M
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = m.G11
	if F == aB {
		goto D
	}
	aC = m.G13
	if F != aC {
		goto E
	}
D:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		H = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	H = 0
F:
	v = 0
	b = h
	k = H
	goto f
E:
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	if I != 0 {
		v = -1
		b = o
		k = I
		goto f
	}
	r = 0
	s = o
	goto j
z:
	ad = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ad < 0 {
		l = e
		n = b
		goto d
	}
	ae = ad
	goto A
n:
	l = 0
	n = b
	goto d
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto r
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		t = T
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	t = V
	goto b
v:
	P = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		A = f
		W = P
		goto x
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto e
	}
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = Fn7866(m, Q, aK)
	a = m.M
	if aL == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
	z = y
	goto l
w:
	if K <= f {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		z = x
		goto l
	}
	y = x
	O = N
	goto k
}
func Fn8011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, af, b, g, ag, ah, x, ai, aj, ak, al, o, y, am, an, ao int32
	var z, ap, aq, f, ar, as, r, s, A, B, C, D, j, h, E, F int32
	var G, k, H, I, J, K, L, N, O, P, at, p, Q, R, S, i int32
	var T, au, av, U, aw, ax, ay, c, q, az, l, aA, aB, t, aC, aD int32
	var aE, aF, e, aG, aH, aI, aJ, aK, u, V, W, n, X, Y, aL, v int32
	var Z, aM, aa, ab, ac, d, aN, ad, aO, ae int32
	_ = ao
	w = 0
	af = m.G0
	b = af - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ag {
	case 0:
		goto p
	case 1:
		goto q
	default:
		ae = w
	}
r:
	m.G0 = b + 16
	return ae
h:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = aO
	goto r
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7843(m, l0)
	a = m.M
	goto h
a:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aN == 0 {
		goto d
	}
	ad = m.G1
	Fn7976(m)
	a = m.M
	Fn7830(m, ad+60158, d, ad+2662)
	a = m.M
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = m.G9
	av = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[194])))
	if T == au {
		goto s
	}
	aw = m.G10
	if T != aw {
		goto t
	}
s:
	ax = Fn7973(m, i, U)
	a = m.M
	c = ax
u:
	q = 424
	if c == 0 {
		d = q
		goto a
	}
	az = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[195])))
	aA = m.G5
	if l != aA {
		goto v
	}
	aB = m.G5
	if c != aB {
		goto b
	}
	n = 1
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if n == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aL)+32)) = 1
w:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		aa = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = aM
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	goto d
q:
	if l2 != 0 {
		goto y
	}
	d = 423
	goto a
p:
	ah = m.G5
	if l2 == ah {
		goto z
	}
	x = 421
	if l2 == 0 {
		d = x
		goto a
	}
	ai = m.G1
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.Env.PyErr_SetString(m, ak, ai+68036)
	a = m.M
	d = x
	goto a
z:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(al)+100))
	if o == 0 {
		y = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = y + 60249
		am = m.G17
		an = *(*int32)(unsafe.Add(a, uint32(am)))
		ao = m.Env.PyErr_Format(m, an, y+67446, b)
		a = m.M
		d = 423
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		f = o
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+100))
	f = aq
A:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = m.G32
	if ar == as {
		goto B
	}
	j = f
	h = 0
	E = -2147483648
	F = b + 8
C:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	k = Fn7829(m, j, F, E)
	a = m.M
	if h == G {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	L = 423
	if k == 0 {
		d = L
		goto a
	}
	N = Fn7989(m, l0, k, b+12)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if N == 1 {
		goto D
	}
	if N != 0 {
		d = L
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = at
	goto e
B:
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
E:
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
F:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto l
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	j = r
	h = s
	E = 1
	F = b + 4
	goto C
D:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
y:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < S {
		i = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = S + 1
	i = l2
	goto e
t:
	ay = m.Env.PyObject_GetItem(m, i, U)
	a = m.M
	c = ay
	goto u
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = q
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = q
	goto a
b:
	e = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if e == 0 {
		goto m
	}
	aG = m.G26
	if e == aG {
		goto n
	}
	aH = m.G14
	if e == aH {
		goto n
	}
	aI = m.G5
	if e != aI {
		goto G
	}
n:
	aJ = m.G26
	u = base.B2i32(e == aJ)
H:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if u < 0 {
		goto m
	}
	n = u
	goto c
v:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G25
	if t == aC {
		goto b
	}
	aD = m.G27
	if t != aD {
		goto I
	}
	if c != l {
		goto b
	}
	n = 1
	goto c
I:
	aE = m.G33
	if t != aE {
		goto b
	}
	if c == l {
		n = 1
		goto c
	}
	aF = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(aF != 0)
	goto c
G:
	aK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	u = aK
	goto H
}
func Fn8098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ae, b, af, t, u, A, ag, ah, e, l, ai, aj, ak, n, B int32
	var v, C, al, w, am, i, D, o, an, ao, ap, E, F, G, aq, ar int32
	var as, H, c, at, I, au, J, av, aw, d, p, K, ax, ay, x, y int32
	var L, N, O, P, h, j, Q, R, az, aA, f, S, T, U, V, q int32
	var r, W, X, Y, Z, aa, g, s, ab, ac, ad, k int32
	var aB int64
	_, _ = ak, ap
	z = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	af = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 26245
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107070
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+106450, b)
	a = m.M
b:
	ad = m.G1
	Fn8042(m, ad+26231, 43, ad+1882)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		k = g
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		k = g
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = g
	goto c
a:
	aa = m.G1
	Fn8042(m, aa+26231, 44, aa+1882)
	a = m.M
	g = 0
	goto d
e:
	at = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[199])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if J == 0 {
		goto p
	}
	av = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	d = av
q:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto r
	}
	if 1073741823 < p {
		goto j
	}
	K = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = m.G32
	if ax == ay {
		goto s
	}
	h = 0
	j = d
	Q = b + 68
	R = -2147483646
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	f = Fn8069(m, j, Q, R)
	a = m.M
	if h == 0 {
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
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if f == 0 {
		goto a
	}
	q = m.Env.PySet_New(m, f)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto u
	}
	if 1073741823 < r {
		g = q
		goto d
	}
	W = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		g = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	goto d
v:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto w
	}
	aq = m.G20
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, G, ar)
	a = m.M
	if as == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	H = Fn8044(m, w)
	a = m.M
	if H == 0 {
		goto a
	}
	c = H
	goto e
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
g:
	C = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[197])))
	w = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[198])))
	am = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, al, w, am)
	a = m.M
	if i == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	c = i
	goto e
h:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	v = n
	goto g
i:
	ag = m.G1
	ah = Fn8089(m, l3, l1+l2<<2, b+64, b+60, l2, t, ag+26245)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah < 0 {
		goto x
	}
	if l2 != 0 {
		v = e
		goto g
	}
	if e != 0 {
		v = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 26245
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107070
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+106450, b+32)
	a = m.M
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto i
p:
	aw = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	d = aw
	goto q
l:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto a
r:
	if 1073741823 < p {
		goto a
	}
	Y = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto a
	}
	Z = c
	goto l
s:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
A:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
B:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	h = y
	j = x
	Q = b + 64
	R = 3
	goto t
u:
	if 1073741823 < r {
		goto a
	}
	X = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X == 0 {
		Z = f
		goto l
	}
	goto a
	goto a
}
func Fn8380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, ad, b, l, ae, af, q, ag, ah, ai, aj, d, r, ak, al, am int32
	var s, e, t, an, ao, ap, aq, ar, h, u, v, w, x, y, z, as int32
	var f, A, at, au, av, B, C, aw, ax, g, D, E, F, G, H, I int32
	var n, J, K, i, L, N, O, P, j, Q, R, ay, S, T, az, aA int32
	var aB, U, k, V, W, o, X, Y, Z, aa, aC, c, aD, ab, aE, ac int32
	_, _, _ = am, av, aB
	p = 0
	ad = m.G0
	b = ad - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ae {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
		ac = p
	}
s:
	m.G0 = b + 48
	return ac
d:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac = aE
	goto s
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8171(m, l0)
	a = m.M
	goto d
a:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aD == 0 {
		goto b
	}
	ab = m.G1
	Fn8354(m)
	a = m.M
	Fn8160(m, ab+47389, c, ab+1010)
	a = m.M
	goto b
c:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		goto b
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aa + 1
	goto b
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	S = *(*int32)(unsafe.Add(a, uint32(ay)+40))
	if S != 0 {
		goto t
	}
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 54461
	az = m.G17
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, T+67446, b+32)
	a = m.M
	c = 227
	goto a
h:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	j = 225
	if e == 0 {
		c = j
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		c = j
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = j
	goto a
r:
	if l2 != 0 {
		goto c
	}
	c = 227
	goto a
q:
	if l2 != 0 {
		goto g
	}
	c = 226
	goto a
p:
	af = m.G5
	if l2 == af {
		goto u
	}
	q = 224
	if l2 == 0 {
		c = q
		goto a
	}
	ag = m.G1
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+68036)
	a = m.M
	c = q
	goto a
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if d == 0 {
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = r + 4667
		ak = m.G17
		al = *(*int32)(unsafe.Add(a, uint32(ak)))
		am = m.Env.PyErr_Format(m, al, r+67446, b)
		a = m.M
		c = 225
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
v:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto h
	}
	t = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[201])))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[202])))
	ap = m.Env.PyDict_SetItem(m, e, an, ao)
	a = m.M
	if ap < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	h = m.Env.PyObject_VectorcallMethod(m, ar, b+36, int32(-2147483646), int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto j
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto k
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if h == 0 {
		c = 225
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto l
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if f == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 78662
		at = m.G17
		au = *(*int32)(unsafe.Add(a, uint32(at)))
		av = m.Env.PyErr_Format(m, au, A+67446, b+16)
		a = m.M
		c = 226
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
w:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	g = m.Env.PyObject_VectorcallMethod(m, ax, b+36, int32(-2147483647), C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto m
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	F = 226
	if g == 0 {
		c = F
		goto a
	}
	G = Fn8353(m, l0, g, b+44)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto n
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if G == 1 {
		goto x
	}
	if G != 0 {
		c = F
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto o
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto g
x:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
t:
	U = Fn8353(m, l0, S, b+44)
	a = m.M
	if U == 1 {
		goto y
	}
	if U != 0 {
		c = 227
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
y:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
}
func Fn8399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, c, v, l, aq, p, ar, j, w, x, as, at, au, y, d, av int32
	var z, aw, A, ax, ay, e, n, B, az, aA, q, r, C, D, E, F int32
	var G, k, i, H, s, b, I, J, K, L, N, O, P, aB, aC, aD int32
	var f, Q, R, aE, aF, aG, aH, g, S, aI, aJ, T, U, V, W, X int32
	var Y, Z, aa, ab, o, ac, ad, ae, af, ag, ah, h, ai, t, aj, ak int32
	var al, am, an, ao, u int32
	_, _ = aD, aG
	ap = m.G0
	c = ap - 32
	m.G0 = c
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[205])))
	p = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[206])))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aq, p, ar)
	a = m.M
	if j == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	d = j
f:
	av = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[207])))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if A == 0 {
		goto p
	}
	ax = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	e = ax
q:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto r
	}
	if 1073741823 < n {
		goto g
	}
	B = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = m.G32
	if az == aA {
		goto s
	}
	G = c + 24
	k = e
	i = 0
	H = -2147483648
t:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	b = Fn8153(m, k, G, H, s)
	a = m.M
	if i == s {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if b == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
u:
	O = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if O != 0 {
		goto v
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 7417
	aB = m.G17
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, P+67446, c)
	a = m.M
	h = 0
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto d
	}
	t = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		ak = t
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj
w:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if h == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	ao = m.G1
	Fn8160(m, ao+7277, 321, ao+1010)
	a = m.M
	u = 0
i:
	m.G0 = c + 32
	return u
o:
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == 0 {
		goto x
	}
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, x, at)
	a = m.M
	if au == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	y = Fn8163(m, p)
	a = m.M
	if y == 0 {
		goto a
	}
	d = y
	goto f
p:
	ay = m.Env.PyObject_GetAttr(m, d, z)
	a = m.M
	e = ay
	goto q
r:
	if 1073741823 < n {
		goto a
	}
	ah = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
s:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
y:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
z:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	G = c + 20
	k = q
	i = r
	H = 1
	goto t
v:
	f = Fn8397(m, O)
	a = m.M
	if f == 0 {
		h = 0
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if Q == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = R + 6617
		aE = m.G17
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, R+67446, c+16)
		a = m.M
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	aH = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[208])))
	if g == 0 {
		h = f
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
A:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[209])))
	T = m.Env.PyObject_VectorcallMethod(m, aJ, c+20, int32(-2147483646), g)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	if T == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = T
	if o == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		u = ae
		goto i
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	u = ag
	goto i
}
func Fn8432(m *base.Module) int32 {
	a := m.M
	var G, b, q, d, l, H, I, J, K, L, r, j, N, O, P, Q int32
	var R, S, s, k, T, U, V, W, t, f, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, u, g, ag, ah, ai, aj, ak, al, am, an, ao, v, h int32
	var ap, aq, ar, as, at, au, av, w, i, aw, ax, ay, az, aA, aB, aC int32
	var x, c, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var y, aR, aS, aT, aU, z, e, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, A, B, C, o, D, p, E, F, n int32
	var a8, a9 int64
	G = m.G0
	b = G - 112
	m.G0 = b
	q = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		n = q
		goto b
	}
	l = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212])))
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	L = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	r = Fn8441(m, b+44, b+48, J, K, L, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[215]))) = r
	if r == 0 {
		goto a
	}
	j = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	s = Fn8441(m, b+40, b+48, Q, R, S, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221]))) = s
	if s == 0 {
		goto a
	}
	k = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	a9 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_rotl(a9, int64(32))
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[224])))
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[225])))
	t = Fn8441(m, b+36, b+48, U, V, W, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	u = Fn8441(m, b+32, b+48, ad, ae, af, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236])))
	v = Fn8441(m, b+28, b+48, am, an, ao, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	w = Fn8441(m, b+24, b+48, at, au, av, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[245])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	x = Fn8441(m, b+20, b+48, aA, aB, aC, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247]))) = x
	if x == 0 {
		goto a
	}
	c = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261])))
	z = Fn8441(m, b+16, b+48, aS, aT, aU, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
	A = Fn8441(m, b+12, b+48, a5, a6, a7, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[270]))) = A
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		n = 0
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	o = 0
	if C == o {
		F = o
		goto c
	}
	n = o
b:
	m.G0 = b + 112
	return n
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = F
	goto b
a:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		n = q
		goto b
	}
	p = -1
	E = D + p
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		n = p
		goto b
	}
	F = p
	goto c
}
func Fn8719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8720(m, ai+16506, l3)
	a = m.M
g:
	z = m.G1
	Fn8579(m, z+16487, 361, z+1614)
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
	Fn8579(m, Z+16487, Y, Z+1614)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	n = R
	s = aG
	goto j
b:
	X = m.G1
	Fn8579(m, X+16487, 368, X+1614)
	a = m.M
	h = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	C = b + 24
	D = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[273])))
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[274])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[275])))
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
	O = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[276])))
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
	B = Fn8575(m, p)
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
	aj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[271])))
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[272])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 16506
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29262
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+106450, b)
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
	S = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[277])))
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
func Fn8724(m *base.Module, l0 int32, l1 int32) int32 {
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
		aA = Fn8726(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G38
	if V != aB {
		goto c
	}
	aC = Fn8727(m, l0, l1)
	a = m.M
	return aC
L:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = m.G38
	if W == aE {
		aF = Fn8728(m, l0, l1)
		a = m.M
		return aF
	}
	aG = m.G42
	if W != aG {
		goto c
	}
	aH = Fn8729(m, l0, l1)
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
func Fn10418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[278])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 107070
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+106450, b)
	a = m.M
a:
	Z = m.G1
	Fn10304(m, Z+85461, 284, Z+2132)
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
	A = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[280])))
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
	D = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[281])))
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
	H = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[282])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[283])))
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
	Fn10304(m, W+85461, e, W+2132)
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
	u = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[279])))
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
	ad = Fn10396(m, l3, l1+l2<<2, b+64, b+60, l2, n, ac+86927)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 107070
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+106450, b+32)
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
func Fn10689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[285])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 80607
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
	Fn10613(m, aa+80580, 241, aa+3015)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 80607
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
	ai = Fn10669(m, l3, C, b+64, b+80, l2, g, ah+80607)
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
	ad = Fn10669(m, l3, C, b+64, b+80, l2, g, ac+80607)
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
func Fn10992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, c, b, aF, aG, aH, aI, aJ, f, K, aK, aL, aM, n, aN, aO int32
	var L, N, o, aP, O, p, y, P, Q, aQ, g, z, e, aR, R, aS int32
	var A, S, B, T, U, C, D, V, i, E, W, X, aT, aU, aV, j int32
	var Y, Z, aa, ab, ac, ad, q, ae, af, r, ag, ah, F, ai, aW, d int32
	var aX, aY, aj, aZ, a0, a1, a2, a3, G, H, ak, al, am, an, ao, l int32
	var k, ap, a4, a5, aq, ar, as, at, au, av, s, aw, ax, ay, t, u int32
	var v, w, az, aA, h, aB, aC, I, a6, aD, x, J int32
	_, _ = aM, a1
	aE = m.G0
	c = aE - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aF {
	case 0:
		goto t
	case 1:
		goto u
	default:
		J = 0
	}
j:
	m.G0 = c + 32
	return J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10746(m, l0)
	a = m.M
	J = x
	goto j
a:
	I = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a6 == I {
		x = I
		goto b
	}
	aD = m.G1
	Fn10936(m)
	a = m.M
	Fn10735(m, aD+37198, 486, aD+3421)
	a = m.M
	x = I
	goto b
c:
	if h == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		h = w
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		h = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = w
	goto c
e:
	if t == 0 {
		h = u
		goto c
	}
	v = t
	w = u
	goto k
l:
	t = ay
	u = 0
	goto e
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	if r == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		d = F
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = aW
v:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if aY != 0 {
		goto w
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj + 6617
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, aj+67446, c+16)
	a = m.M
	t = q
	u = d
	goto e
d:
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
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		x = aa
		goto b
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	x = ac
	goto b
o:
	W = m.T0[E].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if W != 0 {
		ad = V
		q = i
		ae = W
		af = E
		goto m
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		j = i
		goto d
	}
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = Fn10758(m, X, aU)
	a = m.M
	if aV == 0 {
		ay = i
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto d
g:
	aR = m.G11
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z != aR {
		goto x
	}
	if R <= g {
		j = e
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aS+g<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if S < 1073741824 {
		U = S
		C = A
		goto p
	}
	D = A
q:
	ad = g + 1
	q = e
	ae = D
	af = 0
	goto m
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if l2 == y {
		t = p
		u = y
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Q != 0 {
		V = P
		i = p
		E = Q
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = P
	z = aQ
	e = p
	goto g
t:
	aG = m.G5
	if l2 == aG {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aH = m.G1
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+38840)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = K + 98260
		aK = m.G43
		aL = *(*int32)(unsafe.Add(a, uint32(aK)))
		aM = m.Env.PyErr_Format(m, aL, K+10711, c)
		a = m.M
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = m.G11
	if n == aN {
		goto z
	}
	aO = m.G13
	if n != aO {
		goto A
	}
z:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		g = L
		z = n
		e = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	g = L
	z = n
	e = f
	goto g
A:
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if o == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	if O != 0 {
		V = -1
		i = o
		E = O
		goto o
	}
	v = o
	w = 0
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
	D = C
	goto q
x:
	if R <= g {
		j = e
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		D = B
		goto q
	}
	U = T
	C = B
	goto p
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G32
	if a2 == a3 {
		goto B
	}
	ao = c + 28
	l = d
	k = 0
	ap = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a5
	aq = 0
	ar = Fn10727(m, l, ao, ap, aq)
	a = m.M
	if k == aq {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ar == 0 {
		ay = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = ar
	goto j
B:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
D:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
E:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ao = c + 24
	l = G
	k = H
	ap = 2
	goto C
}
func Fn11077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, af, b, ag, s, t, y, u, ah, ai, g, k, aj, ak, al, l int32
	var z, e, am, A, an, B, ao, n, ap, aq, ar, C, D, as, f, c int32
	var o, E, at, au, d, j, F, G, av, H, I, J, v, K, L, aw int32
	var ax, ay, p, N, O, P, Q, az, aA, aB, R, aC, S, aD, aE, aF int32
	var T, U, V, W, X, Y, q, w, Z, h, aa, ab, i, ac, ad, ae int32
	var r int32
	var aG int64
	_, _, _ = al, ar, aB
	x = 0
	af = m.G0
	b = af - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	ag = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	if l3 == x {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 7859
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+106450, b+16)
	a = m.M
b:
	ae = m.G1
	Fn10735(m, ae+7840, 1168, ae+3421)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
j:
	if f == 0 {
		goto a
	}
	c = m.Env.PyObject_GetIter(m, f)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto r
	}
	if 1073741823 < o {
		goto k
	}
	E = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+112))
	d = m.T0[au].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if d == 0 {
		goto s
	}
	j = m.Env.PySequence_List(m, c)
	a = m.M
	if j == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto l
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if av == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H <= 1073741823 {
		goto v
	}
	h = d
f:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		i = h
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		i = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = h
g:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		r = i
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = i
	goto e
w:
	as = m.Env.PyObject_GetAttr(m, e, A)
	a = m.M
	f = as
	goto j
x:
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	am = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[287])))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if B == 0 {
		goto w
	}
	ao = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, A)
	a = m.M
	f = ao
	goto j
h:
	if l2 != 1 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
i:
	u = 0
	ah = m.G1
	ai = Fn10924(m, l3, l1+l2<<2, b+80, u, b+92, l2, s, ah+7859, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai < u {
		goto x
	}
	if l2 != 0 {
		e = g
		goto d
	}
	if g != 0 {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 7859
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 107070
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+106450, b+48)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	goto i
m:
	if 1073741823 < w {
		h = q
		goto f
	}
	Z = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		h = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = q
	goto f
a:
	Y = m.G1
	Fn10735(m, Y+7840, 1172, Y+3421)
	a = m.M
	i = 0
	goto g
t:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
r:
	if 1073741823 < o {
		goto a
	}
	T = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
u:
	aC = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < S {
		goto z
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = S + 1
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = m.G5
	q = aF
	w = aE
	goto m
v:
	R = H + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	q = d
	w = R
	goto m
s:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto o
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if K == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L == 0 {
		goto c
	}
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = Fn10758(m, L, ax)
	a = m.M
	if ay == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(v)+88))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = N
	if p == N {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 29262
	az = m.G34
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, Q+55352, b)
	a = m.M
	goto a
}
func Fn11088(m *base.Module) int32 {
	a := m.M
	var L, b, s, c, l, N, O, P, Q, R, t, j, S, T, U, V int32
	var W, X, u, f, Y, Z, aa, ab, ac, ad, ae, v, e, af, ag, ah int32
	var ai, aj, ak, al, am, w, g, an, ao, ap, aq, ar, as, at, x, h int32
	var au, av, aw, ax, ay, az, aA, y, n, aB, aC, aD, aE, aF, z, i int32
	var aG, aH, aI, aJ, aK, aL, aM, A, d, aN, B, aO, aP, aQ, aR, aS int32
	var aT, aU, C, o, aV, aW, aX, aY, aZ, D, k, a0, E, a1, a2, a3 int32
	var a4, F, G, H, q, I, r, J, K, p int32
	L = m.G0
	b = L - 80
	m.G0 = b
	s = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = s
		goto b
	}
	l = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[290])))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[291])))
	R = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[292])))
	t = Fn11104(m, b+44, b+48, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[293]))) = t
	if t == 0 {
		goto a
	}
	j = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	U = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[290])))
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	u = Fn11104(m, b+40, b+48, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[299]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[290])))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303])))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[304])))
	v = Fn11104(m, b+36, b+48, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[305]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	w = Fn11104(m, b+32, b+48, ak, al, am, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[290])))
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[317])))
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[318])))
	x = Fn11104(m, b+28, b+48, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[319]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[290])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[323])))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[324])))
	y = Fn11104(m, b+24, b+48, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[325]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[327])))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[328])))
	z = Fn11104(m, b+20, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[329]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[332])))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[333])))
	A = Fn11104(m, b+16, b+48, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[334]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[290])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[337])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[338])))
	C = Fn11104(m, b+12, b+48, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[339]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[290])))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[341])))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[342])))
	D = Fn11104(m, b+8, b+48, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[343]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[290])))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[345])))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[346])))
	F = Fn11104(m, b+4, b+48, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[347]))) = F
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		p = 0
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	q = 0
	if H == q {
		K = q
		goto c
	}
	p = q
b:
	m.G0 = b + 80
	return p
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = K
	goto b
a:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		p = s
		goto b
	}
	r = -1
	J = I + r
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		p = r
		goto b
	}
	K = r
	goto c
}
func Fn12132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[348])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+106450, b)
	a = m.M
b:
	ae = m.G1
	Fn11792(m, ae+8628, 1015, ae+1278)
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
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[350])))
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
	Fn11751(m, x)
	a = m.M
	Fn11751(m, y)
	a = m.M
	aa = m.G1
	Fn11792(m, aa+8628, z, aa+1278)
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
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[349])))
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
	ai = Fn11978(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+8651)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+106450, b+32)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[351])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[350])))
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
func Fn12143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[348])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 76691
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+106450, b)
	a = m.M
b:
	ae = m.G1
	Fn11792(m, ae+76668, 1047, ae+1278)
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
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[352])))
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
	Fn11751(m, x)
	a = m.M
	Fn11751(m, y)
	a = m.M
	aa = m.G1
	Fn11792(m, aa+76668, z, aa+1278)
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
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[349])))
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
	ai = Fn11978(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+76691)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 76691
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+106450, b+32)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[351])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[352])))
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
func Fn12144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[348])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 54207
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+106450, b)
	a = m.M
b:
	ae = m.G1
	Fn11792(m, ae+54184, 1059, ae+1278)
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
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[353])))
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
	Fn11751(m, x)
	a = m.M
	Fn11751(m, y)
	a = m.M
	aa = m.G1
	Fn11792(m, aa+54184, z, aa+1278)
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
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[349])))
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
	ai = Fn11978(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+54207)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 54207
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+106450, b+32)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[351])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[353])))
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
func Fn12149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[348])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 78293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+106450, b)
	a = m.M
b:
	ae = m.G1
	Fn11792(m, ae+78192, 1098, ae+1278)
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
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[354])))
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
	Fn11751(m, x)
	a = m.M
	Fn11751(m, y)
	a = m.M
	aa = m.G1
	Fn11792(m, aa+78192, z, aa+1278)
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
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[349])))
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
	ai = Fn11978(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+78293)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 78293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+106450, b+32)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[351])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[354])))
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
func Fn12150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[348])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 55518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+106450, b)
	a = m.M
b:
	ae = m.G1
	Fn11792(m, ae+55459, 1110, ae+1278)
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
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[355])))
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
	Fn11751(m, x)
	a = m.M
	Fn11751(m, y)
	a = m.M
	aa = m.G1
	Fn11792(m, aa+55459, z, aa+1278)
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
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[349])))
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
	ai = Fn11978(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+55518)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 55518
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+106450, b+32)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[351])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[355])))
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
func Fn12179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ai, b, aj, w, x, E, ak, al, g, q, am, an, ao, r, F int32
	var c, ap, G, aq, H, ar, s, as, at, au, I, J, av, h, i, aw int32
	var K, ax, L, ay, az, o, y, aA, N, aB, O, aC, aD, e, aE, P int32
	var aF, Q, aG, aH, d, R, S, aI, aJ, T, U, V, aK, t, z, W int32
	var p, f, X, A, Y, Z, u, aa, B, j, k, l, n, ab, ac, ad int32
	var v, ae, af, ag, ah, C int32
	var aL int64
	_, _ = ao, au
	D = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	aj = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == D {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 95010
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, s+106450, b)
	a = m.M
a:
	ah = m.G1
	Fn11792(m, ah+94947, 1455, ah+1278)
	a = m.M
	C = 0
g:
	m.G0 = b + 80
	return C
h:
	i = 0
	if h == i {
		j = i
		k = i
		l = i
		n = i
		goto b
	}
	aw = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[357])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if L == 0 {
		goto p
	}
	ay = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	o = ay
q:
	if o != 0 {
		goto r
	}
	y = 0
	j = y
	k = y
	l = y
	n = h
b:
	Fn11751(m, n)
	a = m.M
	Fn11751(m, l)
	a = m.M
	Fn11751(m, j)
	a = m.M
	Fn11751(m, k)
	a = m.M
	ab = m.G1
	Fn11792(m, ab+94947, 1456, ab+1278)
	a = m.M
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == ac {
		C = i
		goto g
	}
	v = ad
	ae = ac
s:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	C = ae
	goto g
t:
	av = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	h = av
	goto h
u:
	if g == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
c:
	ap = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[356])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if H == 0 {
		goto t
	}
	ar = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	h = ar
	goto h
e:
	if l2 != 1 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	c = r
	goto c
f:
	ak = m.G1
	al = Fn11978(m, l3, l1+l2<<2, b+64, b+76, l2, w, ak+95010)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < 0 {
		goto u
	}
	if l2 != 0 {
		c = g
		goto c
	}
	if g != 0 {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 95010
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, q+106450, b+32)
	a = m.M
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
p:
	az = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	o = az
	goto q
r:
	aA = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[358])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if O == 0 {
		goto x
	}
	aC = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	e = aC
y:
	if e != 0 {
		goto z
	}
	B = 0
j:
	j = B
	k = 0
	l = o
	n = h
	goto b
x:
	aD = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	e = aD
	goto y
z:
	aE = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[349])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if Q == 0 {
		goto A
	}
	aG = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	d = aG
B:
	if d == 0 {
		B = e
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G27
	if aI != aJ {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T <= 1073741823 {
		goto D
	}
	p = d
d:
	f = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f == 0 {
		B = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	X = m.Env.PyObject_Hash(m, f)
	a = m.M
	if X != -1 {
		goto E
	}
	A = 0
	j = A
	k = f
	l = A
	n = A
	goto b
A:
	aH = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	d = aH
	goto B
l:
	if 1073741823 < z {
		p = t
		goto d
	}
	W = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		p = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = t
	goto d
C:
	V = m.Env.PyNumber_Long(m, d)
	a = m.M
	if V != 0 {
		goto F
	}
	j = 0
	k = d
	l = o
	n = h
	goto b
D:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	t = d
	z = U
	goto l
F:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	t = V
	z = aK
	goto l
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
	u = 0
	aa = m.Env.PyLong_FromSsize_t(m, X)
	a = m.M
	if aa != 0 {
		v = c
		ae = aa
		goto s
	}
	j = u
	k = u
	l = u
	n = u
	goto b
}
func Fn12233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ai, b, aj, w, x, E, ak, al, g, q, am, an, ao, r, F int32
	var c, ap, G, aq, H, ar, s, as, at, au, I, J, av, h, i, aw int32
	var K, ax, L, ay, az, o, y, aA, N, aB, O, aC, aD, e, aE, P int32
	var aF, Q, aG, aH, d, R, S, aI, aJ, T, U, V, aK, t, z, W int32
	var p, f, X, A, Y, Z, u, aa, B, j, k, l, n, ab, ac, ad int32
	var v, ae, af, ag, ah, C int32
	var aL int64
	_, _ = ao, au
	D = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	aj = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == D {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 95010
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107070
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, s+106450, b)
	a = m.M
a:
	ah = m.G1
	Fn11792(m, ah+94914, 2249, ah+1278)
	a = m.M
	C = 0
g:
	m.G0 = b + 80
	return C
h:
	i = 0
	if h == i {
		j = i
		k = i
		l = i
		n = i
		goto b
	}
	aw = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[357])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if L == 0 {
		goto p
	}
	ay = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	o = ay
q:
	if o != 0 {
		goto r
	}
	y = 0
	j = y
	k = y
	l = y
	n = h
b:
	Fn11751(m, n)
	a = m.M
	Fn11751(m, l)
	a = m.M
	Fn11751(m, j)
	a = m.M
	Fn11751(m, k)
	a = m.M
	ab = m.G1
	Fn11792(m, ab+94914, 2250, ab+1278)
	a = m.M
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == ac {
		C = i
		goto g
	}
	v = ad
	ae = ac
s:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	C = ae
	goto g
t:
	av = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	h = av
	goto h
u:
	if g == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
c:
	ap = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[356])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if H == 0 {
		goto t
	}
	ar = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	h = ar
	goto h
e:
	if l2 != 1 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	c = r
	goto c
f:
	ak = m.G1
	al = Fn11978(m, l3, l1+l2<<2, b+64, b+76, l2, w, ak+95010)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < 0 {
		goto u
	}
	if l2 != 0 {
		c = g
		goto c
	}
	if g != 0 {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 95010
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, q+106450, b+32)
	a = m.M
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
p:
	az = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	o = az
	goto q
r:
	aA = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[358])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if O == 0 {
		goto x
	}
	aC = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	e = aC
y:
	if e != 0 {
		goto z
	}
	B = 0
j:
	j = B
	k = 0
	l = o
	n = h
	goto b
x:
	aD = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	e = aD
	goto y
z:
	aE = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[349])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if Q == 0 {
		goto A
	}
	aG = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	d = aG
B:
	if d == 0 {
		B = e
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G27
	if aI != aJ {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T <= 1073741823 {
		goto D
	}
	p = d
d:
	f = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f == 0 {
		B = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	X = m.Env.PyObject_Hash(m, f)
	a = m.M
	if X != -1 {
		goto E
	}
	A = 0
	j = A
	k = f
	l = A
	n = A
	goto b
A:
	aH = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	d = aH
	goto B
l:
	if 1073741823 < z {
		p = t
		goto d
	}
	W = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		p = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = t
	goto d
C:
	V = m.Env.PyNumber_Long(m, d)
	a = m.M
	if V != 0 {
		goto F
	}
	j = 0
	k = d
	l = o
	n = h
	goto b
D:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	t = d
	z = U
	goto l
F:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	t = V
	z = aK
	goto l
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
	u = 0
	aa = m.Env.PyLong_FromSsize_t(m, X)
	a = m.M
	if aa != 0 {
		v = c
		ae = aa
		goto s
	}
	j = u
	k = u
	l = u
	n = u
	goto b
}
func Fn12244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[348])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 54279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+106450, b)
	a = m.M
b:
	ae = m.G1
	Fn11792(m, ae+54257, 2358, ae+1278)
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
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[359])))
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
	Fn11751(m, x)
	a = m.M
	Fn11751(m, y)
	a = m.M
	aa = m.G1
	Fn11792(m, aa+54257, z, aa+1278)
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
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[349])))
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
	ai = Fn11978(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+54279)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 54279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+106450, b+32)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[351])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[359])))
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
