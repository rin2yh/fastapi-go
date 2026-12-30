//go:build !arm64 && !amd64

package p117

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p116"
	"unsafe"
)

func Fn335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ag, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = d
a:
	if e != 0 {
		k = e
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		f = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		f = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = f
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
r:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if x != 0 {
		goto v
	}
	y = 6
w:
	if x == -1 {
		goto x
	}
	r = y
y:
	if r == 0 {
		goto z
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	v = -1
	goto k
t:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	E = 0
C:
	p = E
A:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto u
	}
	n = b
	goto d
v:
	y = 0
	goto w
x:
	r = 5
	goto y
B:
	E = -1
	goto C
s:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G27
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+56043)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+52588)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+41824)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+84572, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+41776)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G25
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn680(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn686(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn680(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G18
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn632(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G27
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+56043)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+52588)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+41824)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+84572, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+41776)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn768(m *base.Module, l0 int32) {
	a := m.M
	var f, o, b, g, p, q, r, h, i, s, t, d, j, u, c, k int32
	var v, w, x, e, l, n int32
	_ = x
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if p&4 == f {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+52))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = h
b:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 10655
	v = m.G10
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, k+95334, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	m.G0 = b + 16
	return
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	s = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if s == i {
		goto a
	}
	t = m.Env.PyDict_Next(m, l0, b+8, b+12, int32(0))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != 1 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = u
	goto b
}
func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, I, b, p, k, J, K, L, q, N, r, O, s, d, c, f int32
	var t, u, P, Q, R, S, T, e, v, w, l, U, V, W, X, n int32
	var x, y, z, A, B, C, g, Y, Z, aa, h, D, E, i, F, G int32
	var H, j int32
	var ab, ac int64
	_, _, _ = T, X, aa
	o = 0
	I = m.G0
	b = I - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	p = m.G1
	ab = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	J = m.G1
	K = Fn1066(m, l3, l1+l2<<2, b+64, b+80, 0, k, J+17962)
	a = m.M
	if -1 < K {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = L
j:
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if i == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	H = m.G1
	Fn969(m, H+17943, 312, H+4316)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
f:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g + 17962
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g + 24961
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, g+94797, b+16)
	a = m.M
	goto a
k:
	n = Fn1103(m, c, d)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		j = n
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		j = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = n
	goto d
e:
	if l2 != 0 {
		goto f
	}
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 17962
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, l+84514, b)
	a = m.M
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q != 0 {
		d = q
		goto l
	}
	N = m.G12
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < r {
		goto m
	}
	O = m.G12
	*(*int32)(unsafe.Add(a, uint32(O))) = r + 1
m:
	s = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	d = s
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c != 0 {
		goto n
	}
	t = b + 64
o:
	u = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 17962
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, u+84514, b+48)
	a = m.M
	e = c
	goto j
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if f != 0 {
		goto k
	}
	t = b + 64 | 4
	goto o
}
func Fn1233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G25
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1229(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn1234(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn1229(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G18
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1185(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn1331(m *base.Module, l0 int32) {
	a := m.M
	var H, e, I, f, c, n, g, o, h, p, d, b, J, K, L, q int32
	var N, i, r, s, O, P, j, t, u, v, w, x, y, Q, R, S int32
	var T, U, V, W, k, z, A, X, Y, l, B, C, D, E, F, G int32
	_, _ = P, Y
	H = m.G0
	e = H - 16
	m.G0 = e
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if I < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	if c != 0 {
		goto n
	}
	n = 0
	d = n
	b = n
c:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	if K != L {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if N != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	i = Fn1313(m, q, e+12, -2147483647)
	a = m.M
	if i != 0 {
		goto o
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
e:
	if c == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if O == b {
		goto k
	}
	P = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	if d == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if b == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y == 0 {
		goto l
	}
a:
	m.G0 = e + 16
	return
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
p:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 0 {
		d = g
		b = 0
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	d = g
	b = h
	goto c
l:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
d:
	if c != 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if Q != 0 {
		goto m
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	S = m.G1
	T = m.G19
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_WarnFormat(m, U, int32(1), S+63749, e)
	a = m.M
	if -1 < V {
		goto q
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
q:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if l == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if b == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto a
	}
	goto l
o:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	W = Fn1332(m, l0, e+8)
	a = m.M
	if W != -1 {
		goto r
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if X == b {
		goto h
	}
	Y = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
	goto h
r:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn1350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G25
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1346(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn1351(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn1346(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G18
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1301(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn1523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G25
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1519(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn1525(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn1519(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G18
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1471(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn1743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, B, b, C, k, l, o, D, E, d, f, F, G, H, g, p int32
	var c, I, q, J, r, K, h, L, N, O, s, t, P, e, Q, R int32
	var u, v, w, x, i, y, z, A, j int32
	var S int64
	_, _ = H, O
	n = 0
	B = m.G0
	b = B - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	C = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	if l3 == n {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 82810
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 95378
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, h+94797, b)
	a = m.M
a:
	A = m.G1
	Fn1645(m, A+82456, 69, A+2171)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
f:
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	u = Fn1643(m, R, b+60, -2147483647)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if u != 0 {
		i = u
		goto k
	}
j:
	x = m.G1
	Fn1645(m, x+82456, 70, x+2171)
	a = m.M
	i = 0
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		j = i
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto c
l:
	P = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = P
	goto f
m:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	I = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+72))
	if r == 0 {
		goto l
	}
	K = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = K
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	D = m.G1
	E = Fn1731(m, l3, l1+l2<<2, b+56, b+52, l2, k, D+82810)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E < 0 {
		goto m
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 82810
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 95378
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+94797, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = o + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto e
}
func Fn1798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[8])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	w = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	x = w
k:
	h = w
	i = x
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	O = l2 << 2
	if O == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ag, l1, O)
l:
	if l2 == 1 {
		U = 0
		goto m
	}
	P = 0
	q = l1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
p:
	v = P + 2
	if l2&30 != v {
		P = v
		q = q + 8
		goto n
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	U = v
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = f
d:
	if d != 0 {
		k = d
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		e = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
r:
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = t
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	y = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if z != 0 {
		goto v
	}
	A = 6
w:
	if z == -1 {
		goto x
	}
	s = A
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	x = -1
	goto k
t:
	C = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch C + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	D = 0
	g = m.Env.PyUnicode_Substring(m, l0, D, C)
	a = m.M
	if g == D {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	G = 0
C:
	p = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		h = o
		i = p
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	B = y + -1
	if B != 0 {
		r = r + 4
		y = B
		goto u
	}
	n = b
	goto c
v:
	A = 0
	goto w
x:
	s = 5
	goto y
B:
	G = -1
	goto C
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G25
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1835(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn1841(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn1835(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G18
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1763(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn1840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G27
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+56043)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+52588)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+41824)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+84572, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+41776)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn2135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, g, W, l, h, c, s, X, Y, Z, t, aa, ab, u, v, w int32
	var i, ac, x, n, b, j, d, ad, ae, y, af, o, z, p, A, B int32
	var q, r, C, D, ag, ah, ai, E, F, G, H, I, J, K, k, L int32
	var N, aj, ak, al, am, O, an, P, ao, Q, ap, aq, f, R, ar, S int32
	var T, e, U int32
	_ = Z
	V = m.G0
	g = V - 16
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if W != 0 {
		U = 0
		goto i
	}
	l = 0
	if l2 == l {
		f = l
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c != 0 {
		goto j
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 85806
	X = m.G37
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, s+9457, g)
	a = m.M
	f = 0
b:
	Fn1763(m, f)
	a = m.M
	R = 0
	Fn1763(m, R)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ar == R {
		e = l
		goto a
	}
	S = 0
	Fn2095(m, S)
	a = m.M
	T = m.G1
	Fn1806(m, T+31976, 642, T+2056)
	a = m.M
	e = S
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	U = e
i:
	m.G0 = g + 16
	return U
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = m.G30
	if t == aa {
		goto k
	}
	ab = m.G31
	if t != ab {
		goto l
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto m
	}
	n = 0
	b = c
	j = 0
e:
	d = n
n:
	if j != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = m.G30
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != ae {
		goto p
	}
	if y <= d {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(af+d<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 1073741824 {
		B = z
		q = o
		goto f
	}
	r = o
g:
	J = d + 1
	K = r
q:
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	if k == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+87)))
	if al&16 != 0 {
		d = J
		goto n
	}
	am = m.G11
	O = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < O {
		goto r
	}
	an = m.G11
	*(*int32)(unsafe.Add(a, uint32(an))) = O + 1
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = m.G11
	if 1073741823 < P {
		e = ao
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	ap = m.G11
	if Q != 0 {
		e = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aq = m.G11
	e = aq
	goto a
l:
	w = 0
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i == w {
		f = w
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	if x == 0 {
		f = i
		goto b
	}
	n = -1
	b = i
	j = x
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	v = 0
	n = v
	b = c
	j = v
	goto e
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G12
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	e = I
	goto a
o:
	C = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C != 0 {
		J = d
		K = C
		goto q
	}
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto c
	}
	ag = m.G25
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = Fn1841(m, D, ah)
	a = m.M
	if ai != 0 {
		goto s
	}
	f = b
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	r = q
	goto g
p:
	if y <= d {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		r = p
		goto g
	}
	B = A
	q = p
	goto f
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
}
func Fn2192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, F, b, p, j, q, G, H, c, d, e, k, r, I, J, K int32
	var L, N, s, t, l, O, P, Q, R, n, u, v, w, x, y, z int32
	var f, S, T, U, g, A, B, h, C, D, E, i int32
	var V, W int64
	_, _, _ = N, R, U
	o = 0
	F = m.G0
	b = F - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	p = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == o {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	q = 0
	G = m.G1
	H = Fn2072(m, l3, l1+l2<<2, b+64, b+80, q, j, G+62748)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H < q {
		goto j
	}
	if c != 0 {
		goto k
	}
	k = b + 64
g:
	r = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 62748
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, r+84514, b+48)
	a = m.M
j:
	if c == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if h == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	E = m.G1
	Fn1806(m, E+62721, 1480, E+2056)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
f:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f + 62748
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f + 24961
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, f+94797, b+16)
	a = m.M
	goto a
l:
	n = Fn2193(m, c, d, e)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto h
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto i
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		i = n
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		i = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto d
e:
	if l2 != 0 {
		goto f
	}
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 62748
	O = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, l+84514, b)
	a = m.M
	goto a
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d == 0 {
		k = b + 64 | 4
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if e != 0 {
		goto l
	}
	k = b + 64 | 8
	goto g
}
func Fn2349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G25
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2345(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn2350(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn2345(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G18
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2306(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn2566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G25
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2562(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn2567(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn2562(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G18
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2524(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn2724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, c, U, l, p, V, W, d, q, X, n, Y, g, r, s, Z int32
	var aa, ab, t, b, ac, ad, j, e, u, v, w, x, ae, y, o, af int32
	var z, f, h, i, A, B, C, D, E, F, G, H, I, J, K, L int32
	var k, N, O, P, Q, R, S int32
	T = m.G0
	c = T - 16
	m.G0 = c
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		d = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	d = W
j:
	q = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	n = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, X, n, Y)
	a = m.M
	if g == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		b = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	b = g
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = m.G21
	if ac != ad {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
m:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ae = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[15])))
	if y == 0 {
		goto o
	}
	f = y
	h = j
	i = e
	A = c + 8
	B = 1
p:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
q:
	D = m.Env.PyObject_Vectorcall(m, h, A, B, f)
	a = m.M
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
b:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if D == 0 {
		goto a
	}
	Q = D
r:
	if d == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	m.G0 = c + 16
	return Q
a:
	P = m.G1
	Fn2668(m, P+45499, 389, P+2466)
	a = m.M
	Q = 0
	goto r
k:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s == 0 {
		goto s
	}
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_GivenExceptionMatches(m, s, aa)
	a = m.M
	if ab == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	t = Fn2709(m, n)
	a = m.M
	if t == 0 {
		goto a
	}
	b = t
	goto d
h:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	k = j
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	af = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[15])))
	if z == o {
		k = b
		goto h
	}
	f = z
	h = b
	i = o
	A = c + 12
	B = -2147483648
	goto p
}
func Fn2734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[16])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ag, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = d
a:
	if e != 0 {
		k = e
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		f = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		f = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = f
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
r:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if x != 0 {
		goto v
	}
	y = 6
w:
	if x == -1 {
		goto x
	}
	r = y
y:
	if r == 0 {
		goto z
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	v = -1
	goto k
t:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	E = 0
C:
	p = E
A:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto u
	}
	n = b
	goto d
v:
	y = 0
	goto w
x:
	r = 5
	goto y
B:
	E = -1
	goto C
s:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, o, b, v, ac, w, r, x, ad, y, z, s, A, B, C int32
	var g, D, E, p, ae, F, q, G, H, h, i, I, J, t, K, L int32
	var e, u, j, d, N, af, O, P, Q, R, S, T, U, V, c, ag int32
	var k, W, X, f, Y, Z, l, n int32
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17])))
	if l3 != 0 {
		goto i
	}
	o = l0
j:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto k
	}
	v = 0
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = e
		goto b
	}
	if l1 == 0 {
		c = u
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	N = l2 << 2
	if N == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, af, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
p:
	if l2 == 2 {
		c = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
q:
	if l2 == 3 {
		c = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	c = d
a:
	if e != 0 {
		k = e
		goto r
	}
	ag = m.Env.PyImport_ImportModuleLevelObject(m, l0, ab, j, c, l4)
	a = m.M
	k = ag
r:
	if c == 0 {
		f = k
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		f = k
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		l = f
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
s:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		e = t
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		e = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = t
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto t
	}
	return 0
k:
	if l1 == 0 {
		goto u
	}
	if l2 == 0 {
		n = b
		goto d
	}
	r = l1
	x = l2
v:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, ad)
	a = m.M
	if y != 0 {
		goto w
	}
	z = 6
x:
	if y == -1 {
		goto y
	}
	s = z
z:
	if s == 0 {
		goto A
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto s
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
u:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	C = 0
	g = m.Env.PyUnicode_Substring(m, o, C, B)
	a = m.M
	if g == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto B
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		goto C
	}
	F = 0
D:
	q = F
B:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = p
		i = q
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
A:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto v
	}
	n = b
	goto d
w:
	z = 0
	goto x
y:
	s = 5
	goto z
C:
	F = -1
	goto D
t:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G27
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+56043)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+52588)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+41824)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+84572, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+41776)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn4178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G25
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4174(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn4180(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn4174(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G18
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4120(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G25
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4498(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn4504(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn4498(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G18
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4440(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4571(m *base.Module, l0 int32) {
	a := m.M
	var N, O, P, Q, R, S, T, b, o, p, c, q, r, d, s, t int32
	var e, u, v, f, w, x, g, y, z, h, A, B, i, C, D, j int32
	var E, F, k, G, H, l, I, J, U, K, n, V, L, W int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+196))
	if O == 0 {
		goto a
	}
	P = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if P != 0 {
		goto a
	}
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if S != Q+2392 {
		goto a
	}
	T = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if T != 0 {
		goto m
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	U = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	if 7 < n {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if V != 52 {
		goto n
	}
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18]))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(L+850452+n<<2+2228))) = l0
	return
m:
	return
n:
	W = *(*int32)(unsafe.Add(a, uint32(K)+160))
	m.T0[W].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto m
}
func Fn4701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, c, u, l, aa, ab, ac, f, p, ad, ae, af, ag, q, g, r int32
	var s, v, ah, ai, aj, w, x, y, z, A, d, B, n, C, ak, D int32
	var E, i, al, am, F, G, H, I, e, t, J, K, an, j, ao, ap int32
	var aq, ar, as, o, L, N, k, O, P, Q, R, S, T, h, U, V int32
	var W, X, b int32
	var Y int64
	_, _ = ac, al
	Z = m.G0
	c = Z - 32
	m.G0 = c
	if l2 < 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 37218
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 24961
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+94797, c)
	a = m.M
	b = u
a:
	m.G0 = c + 32
	return b
i:
	if l3 == 0 {
		goto e
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < f {
		b = f
		goto a
	}
	if p == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		q = p
		goto j
	}
	af = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if af == 0 {
		b = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	q = ag
j:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		b = f
		goto a
	}
	if q < 1 {
		d = g
		goto c
	}
	r = l1 + l2<<2
	s = l3 + 16
	v = q
k:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = m.Env.PyDict_SetItem(m, g, ah, ai)
	a = m.M
	if aj <= -1 {
		goto l
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = g
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto k
f:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	b = W
	goto a
c:
	B = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	if C < 1 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ak != 16 {
		goto g
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[20]))) = E
	i = *(*int32)(unsafe.Add(a, uint32(D+850452+E<<2)+2336))
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(i))) = Y
	al = m.Env.PyObject_Init(m, i, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	e = i
m:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
o:
	an = m.G2
	j = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	o = Fn4646(m, ao, an+2412, ap, e, aq, ar, as)
	a = m.M
	if o == 0 {
		k = e
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		h = o
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N == 0 {
		S = e
		T = o
		goto h
	}
	h = o
b:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		b = h
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		b = h
		goto a
	}
	W = h
	X = d
	goto f
e:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A != 0 {
		d = A
		goto c
	}
	b = 0
	goto a
l:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		b = f
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z == 0 {
		W = f
		X = g
		goto f
	}
	b = f
	goto a
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = T
	goto b
d:
	O = m.G1
	Fn4470(m, O+37184, 318, O+1187)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		h = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	R = 0
	if Q != 0 {
		h = R
		goto b
	}
	S = k
	T = R
	goto h
g:
	am = *(*int32)(unsafe.Add(a, uint32(n)+152))
	F = m.T0[am].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if F != 0 {
		e = F
		goto m
	}
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		k = G
		goto d
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	k = I
	goto d
}
func Fn4976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, c, f, C, d, D, E, F, g, G, h, i, H, I, J, K int32
	var j, k, L, l, n, N, o, O, p, P, q, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, r, ac, s, t, u, ad, v, w, ae int32
	var af, x, ag, y, z, ah, ai, aj, b int32
	var ak, al, A, e, am float64
	_ = Y
	B = m.G0
	c = B - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = m.G33
	if f != C {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = m.G33
	if d != D {
		goto h
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	E = m.Env.PyFloat_FromDouble(m, base.F64_add(ak, al))
	a = m.M
	b = E
a:
	m.G0 = c + 16
	return b
g:
	Z = m.G34
	if f != Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G34
	if aa != ab {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = ac * (1 - r&3)
	if s != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= 1073741823 {
		goto l
	}
	b = l1
	goto a
h:
	F = m.G34
	if d != F {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = G * (1 - g&3)
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto p
	}
	b = l0
	goto a
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if J&1 == 0 {
		goto d
	}
	K = m.G33
	j = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto d
	}
	L = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = L
	goto a
e:
	am = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	I = m.Env.PyFloat_FromDouble(m, base.F64_add(e, am))
	a = m.M
	b = I
	goto a
o:
	e = base.F64_convert_i32_s(h)
	goto e
n:
	A = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(A, float64(-1)) != 0 {
		e = A
		goto e
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		e = float64(-1)
		goto e
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto b
	}
	N = m.G38
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if N != o {
		b = o
		goto a
	}
	O = m.G38
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < p {
		goto b
	}
	P = m.G38
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	if q != 0 {
		goto b
	}
	Q = m.G38
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, V+95158, c)
	a = m.M
	b = 0
	goto a
i:
	aj = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aj
	goto a
c:
	ai = Fn4978(m, l0, l1)
	a = m.M
	b = ai
	goto a
f:
	ag = m.G34
	y = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	ah = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ah
	goto a
j:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if af&1 == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto q
	}
	b = l0
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = ad * (1 - u&3)
	if v != 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto s
	}
	b = l0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	b = l1
	goto a
r:
	ae = m.Env.PyLong_FromSsize_t(m, v+s)
	a = m.M
	b = ae
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
}
func Fn5116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[26])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ag, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = d
a:
	if e != 0 {
		k = e
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		f = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		f = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = f
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
r:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if x != 0 {
		goto v
	}
	y = 6
w:
	if x == -1 {
		goto x
	}
	r = y
y:
	if r == 0 {
		goto z
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	v = -1
	goto k
t:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	E = 0
C:
	p = E
A:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto u
	}
	n = b
	goto d
v:
	y = 0
	goto w
x:
	r = 5
	goto y
B:
	E = -1
	goto C
s:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G27
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+56043)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+52588)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+41824)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+84572, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+41776)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn5359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, e, D, E, f, F, g, h, G, H, I, J, i, j, K int32
	var L, k, N, l, O, n, P, Q, o, R, S, T, p, q, U, r int32
	var s, V, W, X, t, Y, u, v, Z, aa, w, x, ab, y, ac, z int32
	var ad, A, ae, af, ag, ah, ai, aj, ak, al, am, an, b int32
	var B, d, ao float64
	_ = am
	C = m.G0
	c = C - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.G33
	if e != D {
		goto g
	}
	E = m.G5
	if l1 == E {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = F * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	S = m.G34
	if e != S {
		goto l
	}
	T = m.G5
	if l1 == T {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = U * (1 - q&3)
	if r != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s <= 1073741823 {
		goto o
	}
	b = l0
	goto a
h:
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto b
	}
	K = m.G38
	L = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, L)
	a = m.M
	if K != k {
		b = k
		goto a
	}
	N = m.G38
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < l {
		goto b
	}
	O = m.G38
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	if n != 0 {
		goto b
	}
	P = m.G38
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b:
	Q = m.G1
	o = 0
	R = m.G5
	Fn5354(m, l0, R, Q+94709, o)
	a = m.M
	b = o
	goto a
e:
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	H = m.Env.PyFloat_FromDouble(m, base.F64_sub(ao, d))
	a = m.M
	b = H
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	B = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(B, float64(-1)) != 0 {
		d = B
		goto e
	}
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	an = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = an
	goto a
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	ab = m.G38
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ab != y {
		b = y
		goto a
	}
	ac = m.G38
	z = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < z {
		goto c
	}
	ad = m.G38
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = A
	if A != 0 {
		goto c
	}
	ae = m.G38
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+95158, c)
	a = m.M
	b = 0
	goto a
f:
	Y = m.G34
	u = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto d
	}
	Z = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = Z
	goto a
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if X&1 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t <= 1073741823 {
		goto p
	}
	b = l0
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = m.Env.PyLong_FromSsize_t(m, V*(1-p&3)-r)
	a = m.M
	b = W
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	b = l0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	b = l0
	goto a
}
func Fn5361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var K, c, L, N, O, P, Q, e, q, r, f, s, R, t, S, g int32
	var u, T, v, w, h, x, U, y, z, V, i, W, X, j, Y, Z int32
	var k, A, B, aa, l, C, D, n, b, ab, ac, E, o, F, p, G int32
	var H, I, J, ad, d int32
	K = m.G0
	c = K - 16
	m.G0 = c
	if l6 == 0 {
		goto g
	}
	L = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == L {
		goto h
	}
	N = m.G1
	O = m.G6
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	m.Env.PyErr_SetString(m, P, N+42663)
	a = m.M
	d = -1
a:
	m.G0 = c + 16
	return d
b:
	d = 1
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = m.G31
	if z != V {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i < W {
		goto j
	}
	d = 0
	goto a
h:
	Q = m.Env.PyDict_Next(m, l0, l2, c+12, c+8)
	a = m.M
	if Q == 0 {
		d = 0
		goto a
	}
	if l5 == 0 {
		goto k
	}
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto l
	}
	d = -1
	goto a
k:
	if l3 == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		v = g
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = T
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
m:
	w = 1
	if l4 == 0 {
		d = w
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		y = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = U
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	d = w
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
p:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		t = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = R
q:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	goto b
c:
	if l5 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = b
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	b = n
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0+i<<2+16)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= C {
		b = l
		goto c
	}
	D = C
	n = l
	goto d
i:
	X = m.G30
	if z != X {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < Y {
		goto t
	}
	d = 0
	goto a
s:
	B = m.Env.PyIter_Next(m, l0)
	a = m.M
	if B != 0 {
		b = B
		goto c
	}
	aa = Fn5329(m)
	a = m.M
	d = aa
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(Z+j<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if A < 1073741824 {
		D = A
		n = k
		goto d
	}
	b = k
	goto c
r:
	if l3 == 0 {
		goto e
	}
	if l4 == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if ac&4 == 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != 2 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
w:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
x:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	goto b
e:
	if l3 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	goto b
u:
	ad = Fn5363(m, b, l3, l4)
	a = m.M
	if ad == 0 {
		goto b
	}
	d = -1
	goto a
v:
	J = -1
	if E < 0 {
		d = J
		goto a
	}
	Fn5362(m, b)
	a = m.M
	d = J
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	goto b
}
func Fn5377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, d, g, I, J, K, h int32
	var r, c, L, s, N, t, O, i, P, Q, R, u, v, S, e, T int32
	var U, V, W, w, X, Y, x, j, y, z, A, f, B, C, D, k int32
	var Z int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 83847
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 95378
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+94797, b)
	a = m.M
a:
	D = m.G1
	Fn5134(m, D+83771, 491, D+2003)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[29])))
	V = m.Env.PyObject_GetOptionalAttr(m, e, U, b+64)
	a = m.M
	if V != 0 {
		goto k
	}
	W = m.G11
	w = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < w {
		goto l
	}
	X = m.G11
	*(*int32)(unsafe.Add(a, uint32(X))) = w + 1
l:
	Y = m.G11
	j = Y
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		f = j
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = S
	goto g
o:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto b
f:
	o = 0
	G = m.G1
	H = Fn5294(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+83847, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto o
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 83847
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 95378
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, g+94797, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn5093(m, e)
	a = m.M
	A = m.G1
	Fn5134(m, A+83771, 493, A+2003)
	a = m.M
	f = 0
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto h
	}
	j = x
	goto m
}
func Fn5421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, g, V, h, i, c, s, W, X, Y, t, Z, aa, u, v, w int32
	var j, ab, x, n, b, k, d, ac, ad, y, ae, o, z, p, A, B int32
	var q, r, C, D, af, ag, ah, E, F, G, H, I, J, K, l, L int32
	var N, ai, aj, ak, al, O, am, P, an, Q, ao, ap, f, R, aq, S int32
	var e, T int32
	_ = Y
	U = m.G0
	g = U - 16
	m.G0 = g
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if V != 0 {
		T = 0
		goto i
	}
	h = 0
	if l2 == h {
		f = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c != 0 {
		goto j
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 85806
	W = m.G37
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, s+9457, g)
	a = m.M
	f = 0
b:
	Fn5093(m, f)
	a = m.M
	R = 0
	Fn5093(m, R)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == R {
		e = h
		goto a
	}
	S = m.G1
	Fn5368(m)
	a = m.M
	Fn5134(m, S+31976, 941, S+2003)
	a = m.M
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5147(m, l0)
	a = m.M
	T = e
i:
	m.G0 = g + 16
	return T
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = m.G30
	if t == Z {
		goto k
	}
	aa = m.G31
	if t != aa {
		goto l
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto m
	}
	n = 0
	b = c
	k = 0
e:
	d = n
n:
	if k != 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = m.G30
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac != ad {
		goto p
	}
	if y <= d {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(ae+d<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 1073741824 {
		B = z
		q = o
		goto f
	}
	r = o
g:
	J = d + 1
	K = r
q:
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	if ak < 0 {
		d = J
		goto n
	}
	al = m.G11
	O = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < O {
		goto r
	}
	am = m.G11
	*(*int32)(unsafe.Add(a, uint32(am))) = O + 1
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	an = m.G11
	if 1073741823 < P {
		e = an
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	ao = m.G11
	if Q != 0 {
		e = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ap = m.G11
	e = ap
	goto a
l:
	w = 0
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == w {
		f = w
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	if x == 0 {
		f = j
		goto b
	}
	n = -1
	b = j
	k = x
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	v = 0
	n = v
	b = c
	k = v
	goto e
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G12
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	e = I
	goto a
o:
	C = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C != 0 {
		J = d
		K = C
		goto q
	}
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto c
	}
	af = m.G25
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = Fn5158(m, D, ag)
	a = m.M
	if ah != 0 {
		goto s
	}
	f = b
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	r = q
	goto g
p:
	if y <= d {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		r = p
		goto g
	}
	B = A
	q = p
	goto f
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
}
func Fn5430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, d, g, I, J, K, h int32
	var r, c, L, s, N, t, O, i, P, Q, R, u, v, S, e, T int32
	var U, V, W, w, X, Y, x, j, y, z, A, f, B, C, D, k int32
	var Z int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 83847
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 95378
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+94797, b)
	a = m.M
a:
	D = m.G1
	Fn5134(m, D+83816, 1040, D+2003)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[29])))
	V = m.Env.PyObject_GetOptionalAttr(m, e, U, b+64)
	a = m.M
	if V != 0 {
		goto k
	}
	W = m.G11
	w = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < w {
		goto l
	}
	X = m.G11
	*(*int32)(unsafe.Add(a, uint32(X))) = w + 1
l:
	Y = m.G11
	j = Y
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		f = j
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = S
	goto g
o:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto b
f:
	o = 0
	G = m.G1
	H = Fn5294(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+83847, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto o
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 83847
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 95378
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, g+94797, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn5093(m, e)
	a = m.M
	A = m.G1
	Fn5134(m, A+83816, 1042, A+2003)
	a = m.M
	f = 0
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto h
	}
	j = x
	goto m
}
func Fn5436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, T int32
	var w, U, x, V, W, g, y, z, A, f, B, C, D, k int32
	var X int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 84007
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+94797, b)
	a = m.M
a:
	D = m.G1
	Fn5134(m, D+83971, 1122, D+2003)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	T = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[28])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if x == 0 {
		goto k
	}
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	g = V
l:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
n:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto m
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn5294(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+84007, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 84007
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+94797, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn5093(m, d)
	a = m.M
	A = m.G1
	Fn5134(m, A+83971, 1124, A+2003)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn5437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, T int32
	var w, U, x, V, W, g, y, z, A, f, B, C, D, k int32
	var X int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 34505
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+94797, b)
	a = m.M
a:
	D = m.G1
	Fn5134(m, D+34395, 1126, D+2003)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	T = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[31])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if x == 0 {
		goto k
	}
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	g = V
l:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
n:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto m
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn5294(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+34505, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 34505
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+94797, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn5093(m, d)
	a = m.M
	A = m.G1
	Fn5134(m, A+34395, 1128, A+2003)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn5500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G25
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5502(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn5501(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn5502(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G18
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5445(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn5565(m *base.Module, l0 int32) {
	a := m.M
	var N, O, P, Q, R, S, T, b, o, p, c, q, r, d, s, t int32
	var e, u, v, f, w, x, g, y, z, h, A, B, i, C, D, j int32
	var E, F, k, G, H, l, I, J, U, K, n, V, L, W int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+196))
	if O == 0 {
		goto a
	}
	P = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if P != 0 {
		goto a
	}
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if S != Q+2965 {
		goto a
	}
	T = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if T != 0 {
		goto m
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	U = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[32])))
	if 7 < n {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if V != 60 {
		goto n
	}
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[32]))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(L+858884+n<<2+1808))) = l0
	return
m:
	return
n:
	W = *(*int32)(unsafe.Add(a, uint32(K)+160))
	m.T0[W].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto m
}
func Fn5718(m *base.Module) int32 {
	a := m.M
	var x, b, l, e, c, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, n, h, L, N, O, P, Q, R, o, f, S, T, U, V int32
	var W, X, Y, p, g, Z, aa, ab, ac, ad, ae, af, q, d, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, r, s, t, j, u, k, v int32
	var w, i int32
	x = m.G0
	b = x - 80
	m.G0 = b
	l = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		i = l
		goto a
	}
	c = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	n = Fn5734(m, b+28, b+32, I, J, K, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = n
	if n == 0 {
		goto b
	}
	h = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	o = Fn5734(m, b+24, b+32, P, Q, R, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))) = o
	if o == 0 {
		goto b
	}
	f = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	p = Fn5734(m, b+20, b+32, W, X, Y, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))) = p
	if p == 0 {
		goto b
	}
	g = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	q = Fn5734(m, b+16, b+32, ad, ae, af, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61]))) = q
	if q == 0 {
		goto b
	}
	d = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	r = Fn5734(m, b+12, b+32, an, ao, ap, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = r
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		i = 0
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	j = 0
	if t == j {
		w = j
		goto c
	}
	i = j
a:
	m.G0 = b + 80
	return i
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = w
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		i = l
		goto a
	}
	k = -1
	v = u + k
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		i = k
		goto a
	}
	w = k
	goto c
}
func Fn5841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G25
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5824(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn5842(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn5824(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G18
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5798(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn5943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, I, J, f, K, L, N, O, g, h, P, Q, i, R, j, S int32
	var k, T, U, V, W, l, X, n, o, p, Y, q, r, Z, aa, s int32
	var ab, t, u, ac, v, w, x, ad, y, ae, z, af, A, ag, B, C int32
	var D, ah, E, ai, aj, b, c, ak, F, al int32
	var G, d, H float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = m.G33
	if e != I {
		goto i
	}
	J = m.G5
	if l1 == J {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = base.F64_convert_i32_s(K * (1 - f&3))
f:
	H = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(H, float64(0)) != 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F <= 1073741823 {
		goto m
	}
	return l0
c:
	ak = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	return ak
d:
	return b
i:
	V = m.G34
	if e != V {
		goto n
	}
	W = m.G5
	if l1 == W {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(l) {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = X * (1 - l&3)
	if n != 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o <= 1073741823 {
		goto q
	}
	return l0
j:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = *(*int32)(unsafe.Add(a, uint32(O)+48))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 0 {
		goto a
	}
	P = m.G38
	Q = m.G5
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, Q)
	a = m.M
	if P != i {
		b = i
		goto d
	}
	R = m.G38
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < j {
		goto a
	}
	S = m.G38
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	if k != 0 {
		goto a
	}
	T = m.G38
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a:
	U = m.G5
	Fn5947(m, l0, U)
	a = m.M
	return 0
k:
	G = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(G, float64(-1)) != 0 {
		d = G
		goto f
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		d = float64(-1)
		goto f
	}
	return 0
n:
	aj = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	b = aj
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+48))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto b
	}
	ad = m.G38
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ad != y {
		b = y
		goto d
	}
	ae = m.G38
	z = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < z {
		goto b
	}
	af = m.G38
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	if A != 0 {
		goto b
	}
	ag = m.G38
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if B == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(D) {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = ah * (1 - D&3)
	goto c
h:
	ab = m.G34
	t = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u == 0 {
		goto e
	}
	ac = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return ac
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aa&1 == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s <= 1073741823 {
		goto s
	}
	return l1
p:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(p) {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = Y * (1 - p&3)
	if q != 0 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= 1073741823 {
		goto u
	}
	return l1
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	return l0
t:
	Z = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(q)*base.I64_extend_i32_s(n))
	a = m.M
	return Z
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
	return l1
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	return l1
g:
	Fn5947(m, l0, l1)
	a = m.M
	return 0
r:
	E = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if E != -1 {
		c = E
		goto c
	}
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		c = -1
		goto c
	}
	return 0
l:
	al = m.Env.PyFloat_FromDouble(m, base.F64_mul(d, H))
	a = m.M
	return al
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 1
	return l0
}
func Fn6079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, I, b, J, j, k, r, K, L, e, N, l, s, O, n, t int32
	var f, P, u, v, Q, R, S, w, x, o, y, p, g, c, T, d int32
	var z, U, V, W, A, X, Y, B, C, D, E, h, F, G, H, i int32
	var Z int64
	_, _ = S, W
	q = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	J = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	if l3 == q {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j <= -1 {
		goto a
	}
	if j == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 35772
	P = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	if -1 < l2 {
		goto k
	}
	u = f + 7675
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	if -1 < l2 {
		goto m
	}
	v = f + 24961
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, f+94797, b)
	a = m.M
a:
	H = m.G1
	Fn5971(m, H+35743, 47, H+3376)
	a = m.M
	i = 0
c:
	m.G0 = b + 48
	return i
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if d != 0 {
		goto o
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 58728
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, z+55760, b+32)
	a = m.M
g:
	E = m.G1
	Fn5971(m, E+35743, 48, E+3376)
	a = m.M
	h = 0
p:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		i = h
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = h
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
q:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= y {
		c = o
		goto b
	}
	p = y
	g = o
	goto d
r:
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	switch l2 {
	case 0:
		goto s
	case 1:
		goto q
	default:
		goto j
	}
f:
	K = m.G1
	L = Fn6072(m, l3, l1+l2<<2, b+40, b+36, l2, j, K+35772)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if L < 0 {
		goto r
	}
	if e != 0 {
		c = e
		goto b
	}
	N = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[74])))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if s < 1073741824 {
		p = s
		g = l
		goto d
	}
	c = l
	goto b
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	goto f
s:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[74])))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if t < 1073741824 {
		p = t
		g = n
		goto d
	}
	c = n
	goto b
k:
	u = f + 7248
	goto l
m:
	v = f + 95378
	goto n
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	B = m.Env.PyObject_VectorcallMethod(m, Y, b+40, int32(-2147483646), int32(0))
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if B != 0 {
		h = B
		goto p
	}
	goto g
	goto g
}
func Fn6268(m *base.Module) int32 {
	a := m.M
	var w, b, j, x, k, y, l, z, A, B, C, D, E, e, F, n int32
	var G, o, H, I, J, K, L, N, f, O, p, P, q, Q, R, S int32
	var T, U, V, g, W, r, X, s, Y, Z, aa, ab, ac, ad, h, ae int32
	var t, af, u, v, ag, ah, ai, aj, ak, c, i, d int32
	_, _, _, _, _, _, _, _, _, _ = y, D, G, L, P, U, X, ac, af, ak
	w = m.G0
	b = w - 80
	m.G0 = b
	j = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	y = m.Env.PyObject_GetOptionalAttr(m, x, k, b+76)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78]))) = l
		F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
		n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
		G = m.Env.PyObject_GetOptionalAttr(m, F, n, b+76)
		a = m.M
		o = *(*int32)(unsafe.Add(a, uint32(b)+76))
		if o != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))) = o
			O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
			p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
			P = m.Env.PyObject_GetOptionalAttr(m, O, p, b+76)
			a = m.M
			q = *(*int32)(unsafe.Add(a, uint32(b)+76))
			if q != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82]))) = q
				W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
				r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
				X = m.Env.PyObject_GetOptionalAttr(m, W, r, b+76)
				a = m.M
				s = *(*int32)(unsafe.Add(a, uint32(b)+76))
				if s != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84]))) = s
					ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
					t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
					af = m.Env.PyObject_GetOptionalAttr(m, ae, t, b+76)
					a = m.M
					u = *(*int32)(unsafe.Add(a, uint32(b)+76))
					if u != 0 {
						c = m.G1
						i = m.G9
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))) = u
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = c + 885336
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = c + 885072
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = c + 884904
						d = 0
					} else {
						v = -1
						ag = m.Env.PyErr_Occurred(m)
						a = m.M
						if ag != 0 {
							d = v
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
							ah = m.G1
							ai = m.G16
							aj = *(*int32)(unsafe.Add(a, uint32(ai)))
							ak = m.Env.PyErr_Format(m, aj, ah+64208, b+64)
							a = m.M
							d = v
						}
					}
				} else {
					Y = m.Env.PyErr_Occurred(m)
					a = m.M
					if Y != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
						Z = m.G1
						aa = m.G16
						ab = *(*int32)(unsafe.Add(a, uint32(aa)))
						ac = m.Env.PyErr_Format(m, ab, Z+64208, b+48)
						a = m.M
					}
					ad = m.G1
					*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[84]))) = 0
					d = -1
				}
			} else {
				Q = m.Env.PyErr_Occurred(m)
				a = m.M
				if Q != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
					R = m.G1
					S = m.G16
					T = *(*int32)(unsafe.Add(a, uint32(S)))
					U = m.Env.PyErr_Format(m, T, R+64208, b+32)
					a = m.M
				}
				V = m.G1
				*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[82]))) = 0
				d = -1
			}
		} else {
			H = m.Env.PyErr_Occurred(m)
			a = m.M
			if H != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
				I = m.G1
				J = m.G16
				K = *(*int32)(unsafe.Add(a, uint32(J)))
				L = m.Env.PyErr_Format(m, K, I+64208, b+16)
				a = m.M
			}
			N = m.G1
			*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[80]))) = 0
			d = -1
		}
	} else {
		z = m.Env.PyErr_Occurred(m)
		a = m.M
		if z != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			A = m.G1
			B = m.G16
			C = *(*int32)(unsafe.Add(a, uint32(B)))
			D = m.Env.PyErr_Format(m, C, A+64208, b)
			a = m.M
		}
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[78]))) = 0
		d = -1
	}
	m.G0 = b + 80
	return d
}
func Fn6335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G27
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+56043)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+52588)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+41824)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+84572, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+41776)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn6432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, b, r, J, k, l, s, n, K, L, t, N, u, O, v, o int32
	var P, d, Q, R, S, e, w, x, p, y, T, z, U, A, q, V int32
	var f, g, B, C, h, D, E, i, W, X, Y, j, F, G, H, c int32
	var Z int64
	_, _ = S, Y
	I = m.G0
	b = I - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	r = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	Z = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	if l3 == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 43401
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 95378
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+94797, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	H = m.G1
	Fn6298(m, H+43376, 338, H+1266)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = Fn6433(m, V, q)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		c = f
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		c = f
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		c = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = f
	goto b
g:
	if l2 != 1 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < z {
		goto l
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = z + 1
l:
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	q = A
	goto e
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	n = 0
	K = m.G1
	L = Fn6398(m, l3, l1+l2<<2, b+56, n, b+72, l2, k, K+43401, n)
	a = m.M
	if L < n {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t != 0 {
		o = t
		goto m
	}
	N = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < u {
		goto n
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = u + 1
n:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	o = v
m:
	if l2 != 0 {
		q = o
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P != 0 {
		q = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 43401
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 95378
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, d+94797, b+32)
	a = m.M
	goto c
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < s {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	goto h
}
func Fn6448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, D, b, E, l, n, q, o, F, G, d, h, H, I, J, i int32
	var r, c, K, s, L, t, N, j, O, P, Q, u, v, R, e, w int32
	var x, S, T, U, f, y, z, g, A, B, C, k int32
	var V int64
	_, _ = J, Q
	p = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	E = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	if l3 == p {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 63950
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+94797, b)
	a = m.M
a:
	C = m.G1
	Fn6298(m, C+63925, 477, C+1266)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
f:
	if e == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	S = m.G5
	T = m.G11
	U = m.G12
	if e == S {
		goto l
	}
	f = T
m:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		g = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	g = f
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = g
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto c
n:
	R = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = R
	goto f
o:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	K = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if t == 0 {
		goto n
	}
	N = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = N
	goto f
d:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
e:
	o = 0
	F = m.G1
	G = Fn6398(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, F+63950, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < o {
		goto o
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 63950
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+94797, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto e
k:
	z = m.G1
	Fn6298(m, z+63925, 485, z+1266)
	a = m.M
	g = 0
	goto h
l:
	f = U
	goto m
}
func Fn6461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, f, A, d, B, C, D, g, E, h, i, F, G, H, I int32
	var j, k, J, l, n, K, o, L, p, N, q, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, r, s, ab, t, u, ac, ad, ae int32
	var v, af, w, x, ag, ah, ai, aj, b int32
	var ak, al, y, e, am float64
	_ = X
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G33
	if f != A {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G33
	if d != B {
		goto h
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	C = m.Env.PyFloat_FromDouble(m, base.F64_sub(ak, al))
	a = m.M
	b = C
a:
	m.G0 = c + 16
	return b
g:
	Y = m.G34
	if f != Y {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G34
	if Z != aa {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(s) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = ab * (1 - s&3)
	if t != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto l
	}
	b = l0
	goto a
h:
	D = m.G34
	if d != D {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = E * (1 - g&3)
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto p
	}
	b = l0
	goto a
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if H&1 == 0 {
		goto d
	}
	I = m.G33
	j = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto d
	}
	J = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = J
	goto a
e:
	am = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	G = m.Env.PyFloat_FromDouble(m, base.F64_sub(am, e))
	a = m.M
	b = G
	goto a
o:
	e = base.F64_convert_i32_s(h)
	goto e
n:
	y = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(y, float64(-1)) != 0 {
		e = y
		goto e
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		e = float64(-1)
		goto e
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	K = m.G38
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if K != o {
		b = o
		goto a
	}
	L = m.G38
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < p {
		goto b
	}
	N = m.G38
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	if q != 0 {
		goto b
	}
	O = m.G38
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	if l2 == 0 {
		goto q
	}
	P = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(P)
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, U+95158, c)
	a = m.M
	b = 0
	goto a
i:
	if l2 == 0 {
		goto r
	}
	ai = m.Env.PyNumber_InPlaceSubtract(m, l0, l1)
	a = m.M
	b = ai
	goto a
c:
	ah = Fn6462(m, l0, l1, l2)
	a = m.M
	b = ah
	goto a
f:
	af = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(af)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	ag = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ag
	goto a
j:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ae&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto s
	}
	b = l0
	goto a
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = m.Env.PyLong_FromSsize_t(m, ac*(1-r&3)-t)
	a = m.M
	b = ad
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
r:
	aj = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aj
	goto a
}
func Fn7042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G27
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+56043)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+52588)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+41824)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+84572, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+41776)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn7215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, T int32
	var w, U, x, V, W, g, y, z, A, f, B, C, D, k int32
	var X int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 57701
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+94797, b)
	a = m.M
a:
	D = m.G1
	Fn7008(m, D+57671, 227, D+4278)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	T = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if x == 0 {
		goto k
	}
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	g = V
l:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
n:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto m
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn7196(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+57701, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 57701
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+94797, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn6965(m, d)
	a = m.M
	A = m.G1
	Fn7008(m, A+57671, 229, A+4278)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn7216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, T int32
	var w, U, x, V, W, g, y, z, A, f, B, C, D, k int32
	var X int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 25025
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+94797, b)
	a = m.M
a:
	D = m.G1
	Fn7008(m, D+24995, 231, D+4278)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	T = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[100])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if x == 0 {
		goto k
	}
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	g = V
l:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
n:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto m
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn7196(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+25025, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 25025
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+94797, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn6965(m, d)
	a = m.M
	A = m.G1
	Fn7008(m, A+24995, 233, A+4278)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn7225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, I, b, J, n, o, t, p, K, L, d, i, N, O, P, j int32
	var u, c, v, Q, R, w, k, S, T, U, x, y, q, V, W, l int32
	var X, Y, f, r, z, A, g, B, C, D, E, e, F, G, H, h int32
	var Z int64
	_, _ = P, U
	s = 0
	I = m.G0
	b = I - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	J = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	if l3 == s {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 7369
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 95378
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, k+94797, b)
	a = m.M
a:
	H = m.G1
	Fn7008(m, H+7339, 279, H+4278)
	a = m.M
	h = 0
c:
	m.G0 = b + 64
	return h
e:
	if c == 0 {
		h = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		h = e
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
	goto c
j:
	C = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
		e = C
		goto e
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(E))) = D + 1
	e = E
	goto e
b:
	B = m.G1
	Fn7008(m, B+7339, g, B+4278)
	a = m.M
	e = v
	goto e
k:
	if w != 1 {
		goto j
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	l = 289
	X = m.G24
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	f = Fn7000(m, Y, b+60, -2147483647, q)
	a = m.M
	if f == q {
		g = l
		goto b
	}
	r = 0
	Fn7042(m, f, r, r, r)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		g = l
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = l
	goto b
l:
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	v = 0
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[102])))
	w = m.Env.PySequence_Contains(m, c, R)
	a = m.M
	if v <= w {
		goto k
	}
	g = 288
	goto b
f:
	if l2 != 1 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		c = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto d
g:
	p = 0
	K = m.G1
	L = Fn7196(m, l3, l1+l2<<2, b+56, p, b+52, l2, n, K+7369, p)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L < p {
		goto l
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 7369
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 95378
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, i+94797, b+32)
	a = m.M
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < t {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = t + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto g
}
func Fn7276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, w int32
	var T, U, x, V, W, X, g, y, z, A, f, B, C, D, k int32
	var Y int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 57517
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+94797, b)
	a = m.M
a:
	D = m.G1
	Fn7008(m, D+57470, 558, D+4278)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = m.G9
	U = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[105])))
	if w == T {
		goto k
	}
	V = m.G32
	if w != V {
		goto l
	}
k:
	W = Fn7277(m, d, x)
	a = m.M
	g = W
m:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
o:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[104])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn7196(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+57517, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto o
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 57517
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+94797, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn6965(m, d)
	a = m.M
	A = m.G1
	Fn7008(m, A+57470, 561, A+4278)
	a = m.M
	f = 0
	goto d
l:
	X = m.Env.PyObject_GetItem(m, d, x)
	a = m.M
	g = X
	goto m
}
func Fn7279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, w int32
	var T, U, x, V, W, X, g, y, z, A, f, B, C, D, k int32
	var Y int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 43219
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+94797, b)
	a = m.M
a:
	D = m.G1
	Fn7008(m, D+43160, 568, D+4278)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = m.G9
	U = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[106])))
	if w == T {
		goto k
	}
	V = m.G32
	if w != V {
		goto l
	}
k:
	W = Fn7277(m, d, x)
	a = m.M
	g = W
m:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
o:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[104])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn7196(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+43219, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto o
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 43219
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+94797, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn6965(m, d)
	a = m.M
	A = m.G1
	Fn7008(m, A+43160, 571, A+4278)
	a = m.M
	f = 0
	goto d
l:
	X = m.Env.PyObject_GetItem(m, d, x)
	a = m.M
	g = X
	goto m
}
func Fn7743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G25
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7747(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn7746(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn7747(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G18
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7707(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn8097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G27
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+56043)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+52588)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+41824)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+84572, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+41776)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn8445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var c, K, r, L, s, N, j, O, P, Q, t, u, R, d, S, v int32
	var T, w, U, V, g, x, y, z, f, A, B, C, k int32
	var W int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == o {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 47400
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+94797, b)
	a = m.M
a:
	C = m.G1
	Fn8063(m, C+47376, 1423, C+1558)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[109])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if w == 0 {
		goto k
	}
	U = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	g = U
l:
	if g == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = g
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = f
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	R = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = R
	goto g
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[108])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto m
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = N
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	c = i
	goto b
f:
	F = m.G1
	G = Fn8248(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+47400)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 47400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+94797, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn8022(m, d)
	a = m.M
	z = m.G1
	Fn8063(m, z+47376, 1425, z+1558)
	a = m.M
	f = 0
	goto d
k:
	V = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	g = V
	goto l
}
func Fn8499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var c, K, r, L, s, N, j, O, P, Q, t, u, R, d, S, v int32
	var T, w, U, V, g, x, y, z, f, A, B, C, k int32
	var W int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == o {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 47400
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+94797, b)
	a = m.M
a:
	C = m.G1
	Fn8063(m, C+47343, 2217, C+1558)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[109])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if w == 0 {
		goto k
	}
	U = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	g = U
l:
	if g == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = g
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = f
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	R = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = R
	goto g
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[108])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto m
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = N
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	c = i
	goto b
f:
	F = m.G1
	G = Fn8248(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+47400)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 47400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+94797, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn8022(m, d)
	a = m.M
	z = m.G1
	Fn8063(m, z+47343, 2219, z+1558)
	a = m.M
	f = 0
	goto d
k:
	V = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	g = V
	goto l
}
func Fn8883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G27
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+56043)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+52588)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+41824)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+84572, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+41776)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn9311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[110])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ag, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = d
a:
	if e != 0 {
		k = e
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		f = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		f = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = f
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
r:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if x != 0 {
		goto v
	}
	y = 6
w:
	if x == -1 {
		goto x
	}
	r = y
y:
	if r == 0 {
		goto z
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	v = -1
	goto k
t:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	E = 0
C:
	p = E
A:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto u
	}
	n = b
	goto d
v:
	y = 0
	goto w
x:
	r = 5
	goto y
B:
	E = -1
	goto C
s:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn9471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, e, E, F, f, G, g, h, H, I, J, K, i, j, L int32
	var N, k, O, l, P, n, Q, R, S, T, o, U, p, q, r, V int32
	var s, t, W, X, u, Y, v, w, Z, aa, x, y, ab, z, ac, A int32
	var ad, B, ae, af, ag, ah, ai, aj, ak, al, am, an, b int32
	var C, d, ao float64
	_ = am
	D = m.G0
	c = D - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = m.G33
	if e != E {
		goto g
	}
	F = m.G5
	if l1 == F {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = G * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	S = m.G34
	if e != S {
		goto l
	}
	T = m.G5
	if l1 == T {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(o) {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = U * (1 - o&3)
	if p != 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= 1073741823 {
		goto o
	}
	b = l1
	goto a
h:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto b
	}
	L = m.G38
	N = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, N)
	a = m.M
	if L != k {
		b = k
		goto a
	}
	O = m.G38
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < l {
		goto b
	}
	P = m.G38
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	if n != 0 {
		goto b
	}
	Q = m.G38
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b:
	R = m.G5
	Fn9472(m, l0, R)
	a = m.M
	b = 0
	goto a
e:
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	I = m.Env.PyFloat_FromDouble(m, base.F64_add(d, ao))
	a = m.M
	b = I
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	C = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(C, float64(-1)) != 0 {
		d = C
		goto e
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	an = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = an
	goto a
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto c
	}
	ab = m.G38
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ab != z {
		b = z
		goto a
	}
	ac = m.G38
	A = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < A {
		goto c
	}
	ad = m.G38
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = B
	if B != 0 {
		goto c
	}
	ae = m.G38
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15659
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+95158, c)
	a = m.M
	b = 0
	goto a
f:
	Y = m.G34
	v = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto d
	}
	Z = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = Z
	goto a
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if X&1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto p
	}
	b = l0
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = V * (1 - r&3)
	if s != 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t <= 1073741823 {
		goto r
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	b = l1
	goto a
q:
	W = m.Env.PyLong_FromSsize_t(m, s+p)
	a = m.M
	b = W
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	b = l0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
}
func Fn9477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, j, k, q, J, K, c, f, L, N, O, g, r int32
	var e, P, s, Q, t, R, h, S, T, U, u, v, V, d, l, w int32
	var x, y, z, n, A, B, C, D, i, E, F, G, o int32
	var W int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	I = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == p {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 79430
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 95378
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+94797, b)
	a = m.M
a:
	G = m.G1
	Fn9351(m, G+79294, 230, G+3646)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
f:
	l = 0
	if d == l {
		n = l
		goto g
	}
	w = m.Env.PyObject_Size(m, d)
	a = m.M
	if w != -1 {
		goto l
	}
	n = d
g:
	Fn9332(m, n)
	a = m.M
	A = m.G1
	Fn9351(m, A+79294, 231, A+3646)
	a = m.M
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == B {
		o = l
		goto e
	}
	D = B
	i = C
m:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	o = D
	goto e
n:
	V = m.Env.PyObject_GetAttr(m, e, s)
	a = m.M
	d = V
	goto f
o:
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[112])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, s)
	a = m.M
	d = R
	goto f
c:
	if l2 != 1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	e = g
	goto b
d:
	J = m.G1
	K = Fn9438(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+79430)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K < 0 {
		goto o
	}
	if l2 != 0 {
		e = c
		goto b
	}
	if c != 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 79430
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 95378
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+94797, b+32)
	a = m.M
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto i
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	z = m.Env.PyLong_FromSsize_t(m, w)
	a = m.M
	if z != 0 {
		D = z
		i = e
		goto m
	}
	n = 0
	goto g
}
func Fn9717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, l, n, p, I, J, f, h, K, L, N, i, q int32
	var c, O, r, P, s, Q, j, R, S, T, t, u, U, d, v, e int32
	var V, w, x, y, z, A, B, C, g, D, E, F, k int32
	var W int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	H = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == o {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 24184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, j+94797, b)
	a = m.M
a:
	F = m.G1
	Fn9582(m, F+24129, 213, F+3834)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
h:
	if d == 0 {
		goto b
	}
	v = 0
	e = m.Env.PySet_New(m, v)
	a = m.M
	if e == v {
		goto i
	}
	V = m.Env.PySet_Add(m, e, d)
	a = m.M
	if V < 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		g = e
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		g = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = e
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		k = g
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto d
m:
	U = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = U
	goto h
n:
	if f == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[114])))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto m
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = Q
	goto h
f:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	c = i
	goto c
g:
	I = m.G1
	J = Fn9680(m, l3, l1+l2<<2, b+64, b+76, l2, l, I+24184)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J < 0 {
		goto n
	}
	if l2 != 0 {
		c = f
		goto c
	}
	if f != 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 24184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+94797, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto g
b:
	C = m.G1
	Fn9582(m, C+24129, 216, C+3834)
	a = m.M
	g = 0
	goto e
i:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto j
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn9730(m *base.Module) int32 {
	a := m.M
	var C, b, o, c, e, D, E, F, G, H, I, p, g, J, K, L int32
	var N, O, q, f, P, Q, R, S, T, U, r, d, V, W, X, Y int32
	var Z, aa, ab, ac, s, t, k, ad, ae, af, ag, u, h, ah, ai, aj int32
	var ak, al, v, i, am, an, ao, ap, aq, w, x, y, l, z, n, A int32
	var B, j int32
	C = m.G0
	b = C - 48
	m.G0 = b
	o = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		j = o
		goto b
	}
	e = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	p = Fn9739(m, b+28, b+32, G, H, I, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))) = p
	if p == 0 {
		goto a
	}
	g = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	q = Fn9739(m, b+24, b+32, L, N, O, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126]))) = q
	if q == 0 {
		goto a
	}
	f = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	r = Fn9739(m, b+20, b+32, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132]))) = r
	if r == 0 {
		goto a
	}
	d = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	s = Fn9739(m, b+16, b+32, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138]))) = s
	if s == 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	k = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	u = Fn9739(m, b+12, b+32, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142]))) = u
	if u == t {
		goto a
	}
	h = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	v = Fn9739(m, b+8, b+32, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	w = Fn9739(m, b+4, b+32, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151]))) = w
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		j = 0
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	l = 0
	if y == l {
		B = l
		goto c
	}
	j = l
b:
	m.G0 = b + 48
	return j
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = B
	goto b
a:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		j = o
		goto b
	}
	n = -1
	A = z + n
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		j = n
		goto b
	}
	B = n
	goto c
}
func Fn10065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[152])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	w = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	x = w
k:
	h = w
	i = x
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	O = l2 << 2
	if O == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ag, l1, O)
l:
	if l2 == 1 {
		U = 0
		goto m
	}
	P = 0
	q = l1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
p:
	v = P + 2
	if l2&30 != v {
		P = v
		q = q + 8
		goto n
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	U = v
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = f
d:
	if d != 0 {
		k = d
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		e = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
r:
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = t
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	y = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if z != 0 {
		goto v
	}
	A = 6
w:
	if z == -1 {
		goto x
	}
	s = A
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	x = -1
	goto k
t:
	C = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch C + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	D = 0
	g = m.Env.PyUnicode_Substring(m, l0, D, C)
	a = m.M
	if g == D {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	G = 0
C:
	p = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		h = o
		i = p
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	B = y + -1
	if B != 0 {
		r = r + 4
		y = B
		goto u
	}
	n = b
	goto c
v:
	A = 0
	goto w
x:
	s = 5
	goto y
B:
	G = -1
	goto C
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, g, V, h, i, c, s, W, X, Y, t, Z, aa, u, v, w int32
	var j, ab, x, n, b, k, d, ac, ad, y, ae, o, z, p, A, B int32
	var q, r, C, D, af, ag, ah, E, F, G, H, I, J, K, l, L int32
	var N, ai, aj, ak, al, O, am, P, an, Q, ao, ap, f, R, aq, S int32
	var e, T int32
	_ = Y
	U = m.G0
	g = U - 16
	m.G0 = g
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if V != 0 {
		T = 0
		goto i
	}
	h = 0
	if l2 == h {
		f = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c != 0 {
		goto j
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 85806
	W = m.G37
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, s+9457, g)
	a = m.M
	f = 0
b:
	Fn10178(m, f)
	a = m.M
	R = 0
	Fn10178(m, R)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == R {
		e = h
		goto a
	}
	S = m.G1
	Fn10293(m)
	a = m.M
	Fn10200(m, S+31976, 53, S+1213)
	a = m.M
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10213(m, l0)
	a = m.M
	T = e
i:
	m.G0 = g + 16
	return T
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = m.G30
	if t == Z {
		goto k
	}
	aa = m.G31
	if t != aa {
		goto l
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto m
	}
	n = 0
	b = c
	k = 0
e:
	d = n
n:
	if k != 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = m.G30
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac != ad {
		goto p
	}
	if y <= d {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(ae+d<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 1073741824 {
		B = z
		q = o
		goto f
	}
	r = o
g:
	J = d + 1
	K = r
q:
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if ak&16 != 0 {
		d = J
		goto n
	}
	al = m.G11
	O = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < O {
		goto r
	}
	am = m.G11
	*(*int32)(unsafe.Add(a, uint32(am))) = O + 1
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	an = m.G11
	if 1073741823 < P {
		e = an
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	ao = m.G11
	if Q != 0 {
		e = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ap = m.G11
	e = ap
	goto a
l:
	w = 0
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == w {
		f = w
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	if x == 0 {
		f = j
		goto b
	}
	n = -1
	b = j
	k = x
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	v = 0
	n = v
	b = c
	k = v
	goto e
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G12
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	e = I
	goto a
o:
	C = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C != 0 {
		J = d
		K = C
		goto q
	}
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto c
	}
	af = m.G25
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = Fn10224(m, D, ag)
	a = m.M
	if ah != 0 {
		goto s
	}
	f = b
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	r = q
	goto g
p:
	if y <= d {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		r = p
		goto g
	}
	B = A
	q = p
	goto f
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
}
func Fn10296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, h, W, i, f, d, t, X, Y, Z, u, aa, ab, v, w, x int32
	var j, ac, y, o, b, k, c, ad, ae, z, af, p, A, q, B, C int32
	var r, s, D, E, ag, ah, ai, F, G, H, I, J, l, K, n, L int32
	var N, aj, O, ak, al, am, an, ao, ap, aq, P, ar, Q, as, R, at int32
	var au, g, S, av, T, e, U int32
	_ = Z
	V = m.G0
	h = V - 16
	m.G0 = h
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if W != 0 {
		U = 0
		goto j
	}
	i = 0
	if l2 == i {
		g = i
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d != 0 {
		goto k
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 85806
	X = m.G37
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, t+9457, h)
	a = m.M
	g = 0
b:
	Fn10178(m, g)
	a = m.M
	S = 0
	Fn10178(m, S)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if av == S {
		e = i
		goto a
	}
	T = m.G1
	Fn10293(m)
	a = m.M
	Fn10200(m, T+31976, 73, T+1213)
	a = m.M
	e = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10213(m, l0)
	a = m.M
	U = e
j:
	m.G0 = h + 16
	return U
k:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = m.G30
	if u == aa {
		goto l
	}
	ab = m.G31
	if u != ab {
		goto m
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v <= 1073741823 {
		goto n
	}
	o = 0
	b = d
	k = 0
f:
	c = o
d:
	if k != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = m.G30
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != ae {
		goto p
	}
	if z <= c {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(af+c<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if A < 1073741824 {
		C = A
		r = p
		goto g
	}
	s = p
h:
	l = c + 1
	K = s
q:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	if n == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = m.G33
	if O == ak {
		c = l
		goto d
	}
	al = m.G33
	am = m.Env.PyType_IsSubtype(m, O, al)
	a = m.M
	if am != 0 {
		c = l
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if ap&1 != 0 {
		c = l
		goto d
	}
	aq = m.G11
	P = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < P {
		goto r
	}
	ar = m.G11
	*(*int32)(unsafe.Add(a, uint32(ar))) = P + 1
r:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	as = m.G11
	if 1073741823 < Q {
		e = as
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	at = m.G11
	if R != 0 {
		e = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	au = m.G11
	e = au
	goto a
m:
	x = 0
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j == x {
		g = x
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	if y == 0 {
		g = j
		goto b
	}
	o = -1
	b = j
	k = y
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	w = 0
	o = w
	b = d
	k = w
	goto f
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	H = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		e = H
		goto a
	}
	J = m.G12
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	e = J
	goto a
o:
	D = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if D != 0 {
		l = c
		K = D
		goto q
	}
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto c
	}
	ag = m.G25
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = Fn10224(m, E, ah)
	a = m.M
	if ai != 0 {
		goto s
	}
	g = b
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
	s = r
	goto h
p:
	if z <= c {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+16+c<<2)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		s = q
		goto h
	}
	C = B
	r = q
	goto g
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
}
func Fn10660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[153])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	w = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	x = w
k:
	h = w
	i = x
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	O = l2 << 2
	if O == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ag, l1, O)
l:
	if l2 == 1 {
		U = 0
		goto m
	}
	P = 0
	q = l1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
p:
	v = P + 2
	if l2&14 != v {
		P = v
		q = q + 8
		goto n
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	U = v
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = f
d:
	if d != 0 {
		k = d
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		e = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
r:
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = t
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	y = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if z != 0 {
		goto v
	}
	A = 6
w:
	if z == -1 {
		goto x
	}
	s = A
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	x = -1
	goto k
t:
	C = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch C + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	D = 0
	g = m.Env.PyUnicode_Substring(m, l0, D, C)
	a = m.M
	if g == D {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	G = 0
C:
	p = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		h = o
		i = p
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	B = y + -1
	if B != 0 {
		r = r + 4
		y = B
		goto u
	}
	n = b
	goto c
v:
	A = 0
	goto w
x:
	s = 5
	goto y
B:
	G = -1
	goto C
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10664(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[154])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn10663(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+57708)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn10893(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[155])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn10892(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+57708)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn10989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, e, E, F, f, G, g, h, H, I, J, K, i, j, L int32
	var N, k, O, l, P, n, Q, R, S, T, o, U, p, q, r, V int32
	var s, t, W, X, u, Y, v, w, Z, aa, x, y, ab, z, ac, A int32
	var ad, B, ae, af, ag, ah, ai, aj, ak, al, am, an, b int32
	var C, d, ao float64
	_ = am
	D = m.G0
	c = D - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = m.G33
	if e != E {
		goto g
	}
	F = m.G5
	if l1 == F {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = G * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	S = m.G34
	if e != S {
		goto l
	}
	T = m.G5
	if l1 == T {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(o) {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = U * (1 - o&3)
	if p != 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= 1073741823 {
		goto o
	}
	b = l1
	goto a
h:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto b
	}
	L = m.G38
	N = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, N)
	a = m.M
	if L != k {
		b = k
		goto a
	}
	O = m.G38
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < l {
		goto b
	}
	P = m.G38
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	if n != 0 {
		goto b
	}
	Q = m.G38
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b:
	R = m.G5
	Fn10999(m, l0, R)
	a = m.M
	b = 0
	goto a
e:
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	I = m.Env.PyFloat_FromDouble(m, base.F64_add(d, ao))
	a = m.M
	b = I
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	C = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(C, float64(-1)) != 0 {
		d = C
		goto e
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	an = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = an
	goto a
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto c
	}
	ab = m.G38
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ab != z {
		b = z
		goto a
	}
	ac = m.G38
	A = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < A {
		goto c
	}
	ad = m.G38
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = B
	if B != 0 {
		goto c
	}
	ae = m.G38
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+95158, c)
	a = m.M
	b = 0
	goto a
f:
	Y = m.G34
	v = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto d
	}
	Z = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = Z
	goto a
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if X&1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto p
	}
	b = l0
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = V * (1 - r&3)
	if s != 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t <= 1073741823 {
		goto r
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	b = l1
	goto a
q:
	W = m.Env.PyLong_FromSsize_t(m, s+p)
	a = m.M
	b = W
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	b = l0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
}
func Fn11025(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[156])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn11022(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+57708)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn11152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, j, k, q, J, K, c, f, L, N, O, g, r int32
	var e, P, s, Q, t, R, h, S, T, U, u, v, V, d, l, w int32
	var x, y, z, n, A, B, C, D, i, E, F, G, o int32
	var W int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	I = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == p {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 79430
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 95378
	S = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+94797, b)
	a = m.M
a:
	G = m.G1
	Fn11033(m, G+79345, 277, G+2830)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
f:
	l = 0
	if d == l {
		n = l
		goto g
	}
	w = m.Env.PyObject_Size(m, d)
	a = m.M
	if w != -1 {
		goto l
	}
	n = d
g:
	Fn11010(m, n)
	a = m.M
	A = m.G1
	Fn11033(m, A+79345, 278, A+2830)
	a = m.M
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == B {
		o = l
		goto e
	}
	D = B
	i = C
m:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	o = D
	goto e
n:
	V = m.Env.PyObject_GetAttr(m, e, s)
	a = m.M
	d = V
	goto f
o:
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[158])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, s)
	a = m.M
	d = R
	goto f
c:
	if l2 != 1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	e = g
	goto b
d:
	J = m.G1
	K = Fn11118(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+79430)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K < 0 {
		goto o
	}
	if l2 != 0 {
		e = c
		goto b
	}
	if c != 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 79430
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 95378
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+94797, b+32)
	a = m.M
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto i
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	z = m.Env.PyLong_FromSsize_t(m, w)
	a = m.M
	if z != 0 {
		D = z
		i = e
		goto m
	}
	n = 0
	goto g
}
func Fn11220(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[159])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn11219(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+57708)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn11299(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[160])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn11296(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+57708)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn11435(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[161])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn11433(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+57708)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn11474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G25
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G25
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11470(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn11476(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn11470(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G18
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11421(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn11475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G27
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+56043)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+52588)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+41824)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+84572, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+41776)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn11564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, c, i, o, S, T, U, p, q, f, r, s, t, V, k, W int32
	var g, u, v, X, Y, Z, w, b, aa, ab, ac, l, n, x, y, z int32
	var A, e, h, B, C, ad, D, E, F, G, H, I, ae, af, ag, J int32
	var K, L, j, N, O, P, Q, d int32
	_ = ag
	R = m.G0
	c = R - 32
	m.G0 = c
	if l2 == 0 {
		goto d
	}
	i = 0
	o = m.Env.PyDict_Size(m, l2)
	a = m.M
	if o < i {
		d = i
		goto a
	}
	if o == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 != 0 {
		goto i
	}
	U = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if U == 0 {
		d = i
		goto a
	}
i:
	p = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if p == 0 {
		d = i
		goto a
	}
	f = p
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
k:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, V, k, W)
	a = m.M
	if g == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		b = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
	b = g
e:
	aa = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aa == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = m.G21
	if ab == ac {
		goto n
	}
	e = 0
	h = b
	B = c + 16 | 4
	C = -2147483645
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	D = Fn11433(m, h, B, C)
	a = m.M
	if e == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if D == 0 {
		goto b
	}
	j = D
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		d = j
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		d = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = j
a:
	m.G0 = c + 32
	return d
d:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		f = q
		goto j
	}
	d = 0
	goto a
b:
	L = m.G1
	Fn11441(m, L+36443, 65, L+2497)
	a = m.M
	j = 0
	goto p
l:
	v = m.Env.PyErr_Occurred(m)
	a = m.M
	if v == 0 {
		goto q
	}
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_GivenExceptionMatches(m, v, Y)
	a = m.M
	if Z == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	w = Fn11444(m, k)
	a = m.M
	if w == 0 {
		goto b
	}
	b = w
	goto e
m:
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 66733
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, I+55760, c)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
r:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	e = n
	h = l
	B = c + 16
	C = 4
	goto o
}
func Fn11986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, E, b, F, n, o, s, p, G, H, d, g, I, J, K, h int32
	var t, c, L, i, u, v, w, x, N, j, O, P, Q, y, z, R int32
	var S, T, k, A, l, U, V, W, q, e, B, C, D, f int32
	var X int64
	_, _, _ = K, Q, W
	r = 0
	E = m.G0
	b = E - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	F = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	if l3 == r {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 66733
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 95378
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+94797, b+16)
	a = m.M
a:
	D = m.G1
	Fn11778(m, D+66704, 290, D+2537)
	a = m.M
	f = 0
b:
	m.G0 = b + 96
	return f
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		f = e
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
	goto b
l:
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 44878
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, l+55760, b)
	a = m.M
	Fn11778(m, l+66704, 291, l+2537)
	a = m.M
	q = 0
	if c == q {
		f = q
		goto b
	}
	e = q
	goto d
e:
	if k != 0 {
		e = k
		goto d
	}
	A = m.G1
	Fn11778(m, A+66704, 291, A+2537)
	a = m.M
	e = 0
	goto d
h:
	if v == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if R == 0 {
		goto i
	}
	S = Fn11963(m, c, i)
	a = m.M
	k = S
	goto e
m:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if i == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+52))
	w = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if w == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto h
	}
	N = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	k = N
	goto e
f:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
	c = h
	goto c
g:
	p = 0
	G = m.G1
	H = Fn11892(m, l3, l1+l2<<2, b+80, p, b+92, l2, n, G+66733, p)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H < p {
		goto m
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g + 66733
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g + 95378
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, g+94797, b+48)
	a = m.M
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	goto g
i:
	T = Fn11964(m, c, i)
	a = m.M
	k = T
	goto e
}
