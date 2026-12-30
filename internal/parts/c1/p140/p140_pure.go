//go:build !arm64 && !amd64

package p140

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p139"
	"unsafe"
)

func Fn241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, aa, b, u, ab, v, q, w, ac, x, y, r, z, A, B, g int32
	var C, D, o, ad, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ae, N, O, P, Q, R, S, T, U, c, af, k int32
	var V, W, f, X, Y, l, n int32
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[0])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ae, l1, L)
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
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	c = d
a:
	if e != 0 {
		k = e
		goto p
	}
	af = m.Env.PyImport_ImportModuleLevelObject(m, l0, aa, j, c, int32(0))
	a = m.M
	k = af
p:
	if c == 0 {
		f = k
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		f = k
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		l = f
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
q:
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
		goto r
	}
	return 0
i:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
t:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ac)
	a = m.M
	if x != 0 {
		goto u
	}
	y = 6
v:
	if x == -1 {
		goto w
	}
	r = y
x:
	if r == 0 {
		goto y
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto q
	}
j:
	v = -1
	goto k
s:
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
		goto z
	}
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto A
	}
	E = 0
B:
	p = E
z:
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
y:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto t
	}
	n = b
	goto d
u:
	y = 0
	goto v
w:
	r = 5
	goto x
A:
	E = -1
	goto B
r:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[1])))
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
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G44
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+59738)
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
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+54897)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+42924)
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
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+88304, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+42876)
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
func Fn589(m *base.Module, l0 int32) {
	a := m.M
	var J, K, L, N, O, P, Q, b, n, o, c, p, q, d, r, s int32
	var e, t, u, f, v, w, g, x, y, h, z, A, i, B, C, j int32
	var D, E, k, F, G, R, H, l, S, I, T int32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+196))
	if K == 0 {
		goto a
	}
	L = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if L != 0 {
		goto a
	}
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if P != N+119 {
		goto a
	}
	Q = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Q != 0 {
		goto l
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	R = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	if 7 < l {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if S != 52 {
		goto m
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2]))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(I+878996+l<<2+3196))) = l0
	return
l:
	return
m:
	T = *(*int32)(unsafe.Add(a, uint32(H)+160))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto l
}
func Fn688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 12079
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	O = m.G26
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+98397, b)
	a = m.M
a:
	C = m.G1
	Fn508(m, C+12063, 429, C+2099)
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
	T = m.G33
	U = m.G34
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
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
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
	G = Fn641(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, F+12079, o)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 12079
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	H = m.G26
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+98397, b+32)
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
	Fn508(m, z+12063, 432, z+2099)
	a = m.M
	g = 0
	goto h
l:
	f = U
	goto m
}
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, g, W, h, i, c, u, X, Y, Z, v, aa, ab, w, x, y int32
	var j, ac, z, o, b, k, d, ad, ae, A, af, p, B, q, C, r int32
	var D, s, E, F, ag, ah, ai, G, H, I, J, K, L, l, n, N int32
	var O, aj, t, ak, al, P, am, Q, an, R, ao, ap, f, S, aq, T int32
	var e, U int32
	_ = Z
	V = m.G0
	g = V - 16
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if W != 0 {
		U = 0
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 89567
	X = m.G50
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, u+9653, g)
	a = m.M
	f = 0
b:
	Fn467(m, f)
	a = m.M
	S = 0
	Fn467(m, S)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == S {
		e = h
		goto a
	}
	T = m.G1
	Fn705(m)
	a = m.M
	Fn508(m, T+34517, 500, T+2099)
	a = m.M
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn525(m, l0)
	a = m.M
	U = e
i:
	m.G0 = g + 16
	return U
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = m.G22
	if v == aa {
		goto k
	}
	ab = m.G16
	if v != ab {
		goto l
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w <= 1073741823 {
		goto m
	}
	o = 0
	b = c
	k = 0
d:
	d = o
n:
	if k != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = m.G22
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != ae {
		goto p
	}
	if A <= d {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(af+d<<2)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B < 1073741824 {
		r = p
		D = B
		goto e
	}
	s = p
f:
	L = d + 1
	l = s
q:
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	if n == 0 {
		t = l
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		t = l
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = aj
g:
	ak = m.G5
	if t == ak {
		d = L
		goto n
	}
	al = m.G34
	P = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < P {
		goto s
	}
	am = m.G34
	*(*int32)(unsafe.Add(a, uint32(am))) = P + 1
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	an = m.G34
	if 1073741823 < Q {
		e = an
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	ao = m.G34
	if R != 0 {
		e = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ap = m.G34
	e = ap
	goto a
l:
	y = 0
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == y {
		f = y
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	if z == 0 {
		f = j
		goto b
	}
	o = -1
	b = j
	k = z
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	x = 0
	o = x
	b = c
	k = x
	goto d
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	I = m.G33
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		e = I
		goto a
	}
	K = m.G33
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	e = K
	goto a
o:
	E = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if E != 0 {
		L = d
		l = E
		goto q
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto c
	}
	ag = m.G37
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = Fn507(m, F, ah)
	a = m.M
	if ai != 0 {
		goto t
	}
	f = b
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
	s = r
	goto f
p:
	if A <= d {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		s = q
		goto f
	}
	r = q
	D = C
	goto e
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
}
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = m.G12
	if f != A {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G12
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
	Y = m.G11
	if f != Y {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G11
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
	D = m.G11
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
	I = m.G12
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
	K = m.G43
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if K != o {
		b = o
		goto a
	}
	L = m.G43
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < p {
		goto b
	}
	N = m.G43
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	if q != 0 {
		goto b
	}
	O = m.G43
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
	V = m.G26
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, U+98797, c)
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
	ah = Fn701(m, l0, l1, l2)
	a = m.M
	b = ah
	goto a
f:
	af = m.G11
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
func Fn735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 89567
	W = m.G50
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, s+9653, g)
	a = m.M
	f = 0
b:
	Fn467(m, f)
	a = m.M
	R = 0
	Fn467(m, R)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == R {
		e = h
		goto a
	}
	S = m.G1
	Fn705(m)
	a = m.M
	Fn508(m, S+34517, 900, S+2099)
	a = m.M
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn525(m, l0)
	a = m.M
	T = e
i:
	m.G0 = g + 16
	return T
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = m.G22
	if t == Z {
		goto k
	}
	aa = m.G16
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
	ad = m.G22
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
	if ak&1 == 0 {
		d = J
		goto n
	}
	al = m.G33
	O = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < O {
		goto r
	}
	am = m.G33
	*(*int32)(unsafe.Add(a, uint32(am))) = O + 1
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	an = m.G33
	if 1073741823 < P {
		e = an
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	ao = m.G33
	if Q != 0 {
		e = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ap = m.G33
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
	G = m.G34
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G34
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
	af = m.G37
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = Fn507(m, D, ag)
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
func Fn1175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, G, b, H, k, l, r, n, I, J, e, h, K, L, N, i int32
	var s, d, o, c, t, u, O, P, v, w, p, x, y, z, A, f int32
	var B, C, j, Q, R, S, D, E, F, g int32
	var T int64
	_, _ = N, S
	q = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	H = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	if l3 == q {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 13726
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	Q = m.G26
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, j+98397, b)
	a = m.M
a:
	F = m.G1
	Fn1009(m, F+13572, 157, F+2354)
	a = m.M
	g = 0
b:
	m.G0 = b + 64
	return g
i:
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	o = 0
	c = Fn1176(m, d, o, o)
	a = m.M
	if c == o {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
k:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	v = m.Env.PyObject_VectorcallMethod(m, P, b+56, int32(-2147483647), u)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto d
	}
	p = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		y = p
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto d
	}
	y = x
l:
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if v != 0 {
		f = v
		goto m
	}
j:
	A = m.G1
	Fn1009(m, A+13572, 158, A+2354)
	a = m.M
	f = 0
m:
	if d == 0 {
		g = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		g = f
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = f
	goto b
e:
	if l2 != 1 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	d = i
	goto c
f:
	n = 0
	I = m.G1
	J = Fn1155(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, I+13726, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < n {
		goto i
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 13726
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	K = m.G26
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+98397, b+32)
	a = m.M
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn1218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, D, b, E, k, l, r, n, F, G, e, h, H, I, J, i int32
	var s, c, o, d, j, K, L, N, t, u, O, v, P, w, Q, R int32
	var p, x, y, z, A, f, B, C, g int32
	var S int64
	_, _ = J, N
	q = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	E = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == q {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 61436
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	K = m.G26
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+98397, b)
	a = m.M
a:
	z = m.G1
	Fn1009(m, z+61351, 402, z+2354)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	if c == 0 {
		g = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		g = f
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
g:
	Fn975(m, d)
	a = m.M
	A = m.G1
	Fn1009(m, A+61351, 404, A+2354)
	a = m.M
	f = o
	goto f
k:
	O = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if w == 0 {
		goto l
	}
	Q = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	p = Q
m:
	if p == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	f = p
	goto f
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
c:
	o = 0
	d = Fn1176(m, c, o, o)
	a = m.M
	if d != 0 {
		goto k
	}
	goto g
d:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto c
e:
	n = 0
	F = m.G1
	G = Fn1155(m, l3, l1+l2<<2, b+64, n, b+76, l2, k, F+61436, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < n {
		goto n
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 61436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	H = m.G26
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+98397, b+32)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto e
l:
	R = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	p = R
	goto m
}
func Fn1220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 8260
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 99017
	J = m.G26
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, k+98397, b)
	a = m.M
a:
	y = m.G1
	Fn1009(m, y+8129, 417, y+2354)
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
	Fn975(m, d)
	a = m.M
	z = m.G1
	Fn1009(m, z+8129, 419, z+2354)
	a = m.M
	f = 0
	goto c
j:
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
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
	d = Fn1176(m, c, -1, 1)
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
	F = Fn1155(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, E+8260, o)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 8260
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 99017
	G = m.G26
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, i+98397, b+32)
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
func Fn1231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, D, b, E, k, l, r, n, F, G, e, h, H, I, J, i int32
	var s, c, o, d, j, K, L, N, t, u, O, v, P, w, Q, R int32
	var p, x, y, z, A, f, B, C, g int32
	var S int64
	_, _ = J, N
	q = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	E = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == q {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 8260
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	K = m.G26
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+98397, b)
	a = m.M
a:
	z = m.G1
	Fn1009(m, z+8035, 487, z+2354)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	if c == 0 {
		g = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		g = f
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
g:
	Fn975(m, d)
	a = m.M
	A = m.G1
	Fn1009(m, A+8035, 489, A+2354)
	a = m.M
	f = o
	goto f
k:
	O = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if w == 0 {
		goto l
	}
	Q = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	p = Q
m:
	if p == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	f = p
	goto f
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
c:
	o = 0
	d = Fn1176(m, c, o, o)
	a = m.M
	if d != 0 {
		goto k
	}
	goto g
d:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto c
e:
	n = 0
	F = m.G1
	G = Fn1155(m, l3, l1+l2<<2, b+64, n, b+76, l2, k, F+8260, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < n {
		goto n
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 8260
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	H = m.G26
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+98397, b+32)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto e
l:
	R = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	p = R
	goto m
}
func Fn1232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, D, b, E, k, l, r, n, F, G, e, h, H, I, J, i int32
	var s, c, o, d, j, K, L, N, t, u, O, v, P, w, Q, R int32
	var p, x, y, z, A, f, B, C, g int32
	var S int64
	_, _ = J, N
	q = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	E = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == q {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 45093
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	K = m.G26
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+98397, b)
	a = m.M
a:
	z = m.G1
	Fn1009(m, z+44803, 491, z+2354)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	if c == 0 {
		g = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		g = f
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
g:
	Fn975(m, d)
	a = m.M
	A = m.G1
	Fn1009(m, A+44803, 493, A+2354)
	a = m.M
	f = o
	goto f
k:
	O = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[9])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if w == 0 {
		goto l
	}
	Q = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	p = Q
m:
	if p == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	f = p
	goto f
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
c:
	o = 0
	d = Fn1176(m, c, o, o)
	a = m.M
	if d != 0 {
		goto k
	}
	goto g
d:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto c
e:
	n = 0
	F = m.G1
	G = Fn1155(m, l3, l1+l2<<2, b+64, n, b+76, l2, k, F+45093, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < n {
		goto n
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 45093
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	H = m.G26
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+98397, b+32)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto e
l:
	R = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	p = R
	goto m
}
func Fn1234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, D, b, E, k, l, r, n, F, G, e, h, H, I, J, i int32
	var s, c, o, d, j, K, L, N, t, u, O, v, P, w, Q, R int32
	var p, x, y, z, A, f, B, C, g int32
	var S int64
	_, _ = J, N
	q = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	E = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == q {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 71047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	K = m.G26
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+98397, b)
	a = m.M
a:
	z = m.G1
	Fn1009(m, z+70834, 500, z+2354)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	if c == 0 {
		g = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		g = f
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
g:
	Fn975(m, d)
	a = m.M
	A = m.G1
	Fn1009(m, A+70834, 502, A+2354)
	a = m.M
	f = o
	goto f
k:
	O = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[10])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if w == 0 {
		goto l
	}
	Q = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	p = Q
m:
	if p == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	f = p
	goto f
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
c:
	o = 0
	d = Fn1176(m, c, o, o)
	a = m.M
	if d != 0 {
		goto k
	}
	goto g
d:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto c
e:
	n = 0
	F = m.G1
	G = Fn1155(m, l3, l1+l2<<2, b+64, n, b+76, l2, k, F+71047, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < n {
		goto n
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 71047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	H = m.G26
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+98397, b+32)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto e
l:
	R = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	p = R
	goto m
}
func Fn1237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, D, b, E, k, l, r, n, F, G, e, h, H, I, J, i int32
	var s, c, o, d, j, K, L, N, t, u, O, v, P, w, Q, R int32
	var p, x, y, z, A, f, B, C, g int32
	var S int64
	_, _ = J, N
	q = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	E = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == q {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 8260
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	K = m.G26
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+98397, b)
	a = m.M
a:
	z = m.G1
	Fn1009(m, z+8224, 545, z+2354)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	if c == 0 {
		g = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		g = f
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
g:
	Fn975(m, d)
	a = m.M
	A = m.G1
	Fn1009(m, A+8224, 547, A+2354)
	a = m.M
	f = o
	goto f
k:
	O = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if w == 0 {
		goto l
	}
	Q = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	p = Q
m:
	if p == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	f = p
	goto f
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
c:
	o = 0
	d = Fn1176(m, c, o, o)
	a = m.M
	if d != 0 {
		goto k
	}
	goto g
d:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto c
e:
	n = 0
	F = m.G1
	G = Fn1155(m, l3, l1+l2<<2, b+64, n, b+76, l2, k, F+8260, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < n {
		goto n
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 8260
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	H = m.G26
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+98397, b+32)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto e
l:
	R = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	p = R
	goto m
}
func Fn1384(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = m.G12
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
	S = m.G11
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
	K = m.G43
	L = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, L)
	a = m.M
	if K != k {
		b = k
		goto a
	}
	N = m.G43
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < l {
		goto b
	}
	O = m.G43
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	if n != 0 {
		goto b
	}
	P = m.G43
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b:
	Q = m.G1
	o = 0
	R = m.G5
	Fn1153(m, l0, R, Q+98309, o)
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
	ab = m.G43
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ab != y {
		b = y
		goto a
	}
	ac = m.G43
	z = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < z {
		goto c
	}
	ad = m.G43
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = A
	if A != 0 {
		goto c
	}
	ae = m.G43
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
	ak = m.G26
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+98797, c)
	a = m.M
	b = 0
	goto a
f:
	Y = m.G11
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
func Fn1534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[11])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 83087
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 99017
	S = m.G26
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+98397, b)
	a = m.M
a:
	G = m.G1
	Fn1421(m, G+82894, 527, G+2539)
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
	Fn1407(m, n)
	a = m.M
	A = m.G1
	Fn1421(m, A+82894, 528, A+2539)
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
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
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
	K = Fn1462(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+83087)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 83087
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 99017
	L = m.G26
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+98397, b+32)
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
func Fn2052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 41190
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 99017
	L = m.G26
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+98397, b)
	a = m.M
a:
	u = m.G1
	Fn2000(m, u+41175, 64, u+1538)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn2040(m, l3, l, b+64, b+76, l2, d, z+41190)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 41190
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 99017
	C = m.G26
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+98397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn2040(m, l3, l, b+64, b+76, l2, d, x+41190)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn2278(m *base.Module) int32 {
	a := m.M
	var y, b, j, z, k, A, l, n, B, C, D, E, F, e, G, o int32
	var H, p, q, I, J, K, L, N, f, O, r, P, s, Q, R, S int32
	var T, U, V, g, W, t, X, u, Y, Z, aa, ab, ac, ad, h, ae int32
	var v, af, w, ag, ah, ai, aj, ak, al, c, am, i, x, d int32
	_, _, _, _, _, _, _, _, _, _ = A, F, H, N, P, U, X, ac, af, ak
	y = m.G0
	b = y - 80
	m.G0 = b
	j = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	A = m.Env.PyObject_GetOptionalAttr(m, z, k, b+76)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = l
		G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
		o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
		H = m.Env.PyObject_GetOptionalAttr(m, G, o, b+76)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+76))
		if p != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = p
			O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
			r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
			P = m.Env.PyObject_GetOptionalAttr(m, O, r, b+76)
			a = m.M
			s = *(*int32)(unsafe.Add(a, uint32(b)+76))
			if s != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = s
				W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
				t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
				X = m.Env.PyObject_GetOptionalAttr(m, W, t, b+76)
				a = m.M
				u = *(*int32)(unsafe.Add(a, uint32(b)+76))
				if u != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22]))) = u
					ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
					v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
					af = m.Env.PyObject_GetOptionalAttr(m, ae, v, b+76)
					a = m.M
					w = *(*int32)(unsafe.Add(a, uint32(b)+76))
					if w != 0 {
						c = m.G1
						am = m.G22
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = am
						i = m.G23
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = w
						x = c + 897480
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = x
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = c + 897604
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = x
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = c + 897368
						d = 0
					} else {
						ag = m.Env.PyErr_Occurred(m)
						a = m.M
						if ag != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
							ah = m.G1
							ai = m.G9
							aj = *(*int32)(unsafe.Add(a, uint32(ai)))
							ak = m.Env.PyErr_Format(m, aj, ah+68755, b+64)
							a = m.M
						}
						al = m.G1
						*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[28]))) = 0
						d = -1
					}
				} else {
					Y = m.Env.PyErr_Occurred(m)
					a = m.M
					if Y != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
						Z = m.G1
						aa = m.G9
						ab = *(*int32)(unsafe.Add(a, uint32(aa)))
						ac = m.Env.PyErr_Format(m, ab, Z+68755, b+48)
						a = m.M
					}
					ad = m.G1
					*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[22]))) = 0
					d = -1
				}
			} else {
				Q = m.Env.PyErr_Occurred(m)
				a = m.M
				if Q != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
					R = m.G1
					S = m.G9
					T = *(*int32)(unsafe.Add(a, uint32(S)))
					U = m.Env.PyErr_Format(m, T, R+68755, b+32)
					a = m.M
				}
				V = m.G1
				*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[20]))) = 0
				d = -1
			}
		} else {
			q = -1
			I = m.Env.PyErr_Occurred(m)
			a = m.M
			if I != 0 {
				d = q
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				J = m.G1
				K = m.G9
				L = *(*int32)(unsafe.Add(a, uint32(K)))
				N = m.Env.PyErr_Format(m, L, J+68755, b+16)
				a = m.M
				d = q
			}
		}
	} else {
		n = -1
		B = m.Env.PyErr_Occurred(m)
		a = m.M
		if B != 0 {
			d = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			C = m.G1
			D = m.G9
			E = *(*int32)(unsafe.Add(a, uint32(D)))
			F = m.Env.PyErr_Format(m, E, C+68755, b)
			a = m.M
			d = n
		}
	}
	m.G0 = b + 80
	return d
}
func Fn2870(m *base.Module, l0 int32) {
	a := m.M
	var J, K, L, N, O, P, Q, b, n, o, c, p, q, d, r, s int32
	var e, t, u, f, v, w, g, x, y, h, z, A, i, B, C, j int32
	var D, E, k, F, G, R, H, l, S, I, T int32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+196))
	if K == 0 {
		goto a
	}
	L = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if L != 0 {
		goto a
	}
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if P != N+1390 {
		goto a
	}
	Q = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Q != 0 {
		goto l
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	R = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[33])))
	if 7 < l {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if S != 56 {
		goto m
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[33]))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(I+900372+l<<2+2520))) = l0
	return
l:
	return
m:
	T = *(*int32)(unsafe.Add(a, uint32(H)+160))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto l
}
func Fn2875(m *base.Module, l0 int32) {
	a := m.M
	var J, K, L, N, O, P, Q, b, n, o, c, p, q, d, r, s int32
	var e, t, u, f, v, w, g, x, y, h, z, A, i, B, C, j int32
	var D, E, k, F, G, R, H, l, S, I, T int32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+196))
	if K == 0 {
		goto a
	}
	L = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if L != 0 {
		goto a
	}
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if P != N+1392 {
		goto a
	}
	Q = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Q != 0 {
		goto l
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	R = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[34])))
	if 7 < l {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if S != 60 {
		goto m
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[34]))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(I+900372+l<<2+2556))) = l0
	return
l:
	return
m:
	T = *(*int32)(unsafe.Add(a, uint32(H)+160))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto l
}
func Fn2974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, I, b, J, j, k, r, l, K, L, c, f, N, O, P, g int32
	var s, e, Q, t, R, u, S, h, T, U, V, v, w, W, d, n int32
	var x, y, z, A, o, B, C, D, E, i, F, G, H, p int32
	var X int64
	_, _ = P, V
	q = 0
	I = m.G0
	b = I - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	J = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == q {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 83087
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 99017
	T = m.G26
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+98397, b)
	a = m.M
a:
	H = m.G1
	Fn2814(m, H+83016, 418, H+3024)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
f:
	n = 0
	if d == n {
		o = n
		goto g
	}
	x = m.Env.PyObject_Size(m, d)
	a = m.M
	if x != -1 {
		goto l
	}
	o = d
g:
	Fn2790(m, o)
	a = m.M
	B = m.G1
	Fn2814(m, B+83016, 420, B+3024)
	a = m.M
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == C {
		p = n
		goto e
	}
	E = C
	i = D
m:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	p = E
	goto e
n:
	W = m.Env.PyObject_GetAttr(m, e, t)
	a = m.M
	d = W
	goto f
o:
	if c == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	Q = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[36])))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if u == 0 {
		goto n
	}
	S = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, t)
	a = m.M
	d = S
	goto f
c:
	if l2 != 1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	e = g
	goto b
d:
	l = 0
	K = m.G1
	L = Fn2916(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, K+83087, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L < l {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 83087
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 99017
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, f+98397, b+32)
	a = m.M
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
l:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	A = m.Env.PyLong_FromSsize_t(m, x)
	a = m.M
	if A != 0 {
		E = A
		i = e
		goto m
	}
	o = 0
	goto g
}
func Fn3136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[37])))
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
func Fn3315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G44
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+59738)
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
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+54897)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+42924)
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
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+88304, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+42876)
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
func Fn3454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, h, b, S, T, o, u, U, V, W, d, v, X, Y, Z, w int32
	var x, y, z, aa, i, c, p, q, ab, r, A, j, B, C, e, ac int32
	var ad, ae, af, D, E, F, G, H, I, J, K, s, L, ag, N, k int32
	var O, P, f, g, l, ah, Q, n, t int32
	_ = Z
	R = m.G0
	h = R - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch S {
	case 0:
		goto i
	case 1:
		goto j
	default:
		t = 0
	}
f:
	m.G0 = h + 16
	return t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3463(m, l0)
	a = m.M
	t = n
	goto f
a:
	Fn3433(m, f)
	a = m.M
	l = 0
	Fn3433(m, l)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ah == l {
		n = l
		goto b
	}
	Q = m.G1
	Fn3559(m)
	a = m.M
	Fn3450(m, Q+34517, g, Q+1139)
	a = m.M
	n = l
	goto b
c:
	p = i
	q = i<<2 + c + 16
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab <= p {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if j == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = m.G33
	if e == ac {
		goto g
	}
	ad = m.G34
	if e == ad {
		goto g
	}
	ae = m.G5
	if e != ae {
		goto n
	}
g:
	af = m.G33
	J = base.B2i32(e == af)
o:
	K = p + 1
	if J == 0 {
		p = K
		q = q + 4
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		N = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = ag
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	t = N
	goto f
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	if l2 == z {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = aa
	c = y
	goto c
i:
	T = m.G5
	if l2 == T {
		goto r
	}
	o = 0
	u = 15
	if l2 == o {
		f = o
		g = u
		goto a
	}
	U = m.G1
	V = m.G26
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+35711)
	a = m.M
	f = o
	g = u
	goto a
r:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = v + 89567
		X = m.G50
		Y = *(*int32)(unsafe.Add(a, uint32(X)))
		Z = m.Env.PyErr_Format(m, Y, v+9653, h)
		a = m.M
		f = 0
		g = 16
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		i = w
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	i = w
	c = d
	goto c
q:
	f = y
	g = 15
	goto a
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		n = G
		goto b
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	n = I
	goto b
n:
	D = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= D {
		J = D
		goto o
	}
	f = c
	g = 17
	goto a
}
func Fn3486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G44
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+59738)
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
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+54897)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+42924)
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
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+88304, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+42876)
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
func Fn4544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	S = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 86363
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 99017
	L = m.G26
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, h+98397, b)
	a = m.M
a:
	A = m.G1
	Fn4446(m, A+86009, 69, A+2028)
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
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	u = Fn4444(m, R, b+60, -2147483647)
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
	Fn4446(m, x+86009, 70, x+2028)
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
	q = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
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
	E = Fn4532(m, l3, l1+l2<<2, b+56, b+52, l2, k, D+86363)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 86363
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 99017
	F = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+98397, b+32)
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
func Fn4567(m *base.Module) int32 {
	a := m.M
	var w, c, i, x, j, y, k, z, A, B, C, D, E, f, F, l int32
	var G, n, H, I, J, K, L, N, g, O, o, P, p, Q, R, S int32
	var T, U, V, h, W, q, X, r, s, Y, Z, aa, ab, ac, b, t int32
	var e, ad, u, v, d int32
	_, _, _, _, _, _, _, _ = y, D, G, L, P, U, X, ac
	w = m.G0
	c = w - 64
	m.G0 = c
	i = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	y = m.Env.PyObject_GetOptionalAttr(m, x, j, c+60)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if k != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))) = k
		F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
		l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
		G = m.Env.PyObject_GetOptionalAttr(m, F, l, c+60)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(c)+60))
		if n != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))) = n
			O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
			o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
			P = m.Env.PyObject_GetOptionalAttr(m, O, o, c+60)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(c)+60))
			if p != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))) = p
				W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
				q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
				X = m.Env.PyObject_GetOptionalAttr(m, W, q, c+60)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(c)+60))
				if r != 0 {
					b = m.G1
					t = m.G24
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
					e = m.G23
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = e
					ad = m.G22
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = ad
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = e
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = e
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = e
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = r
					u = b + 917588
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = u
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = b + 916960
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = u
					v = b + 917248
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = v
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = b + 917660
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = v
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = b + 917012
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = b + 916824
					d = 0
				} else {
					s = -1
					Y = m.Env.PyErr_Occurred(m)
					a = m.M
					if Y != 0 {
						d = s
					} else {
						*(*int32)(unsafe.Add(a, uint32(c)+48)) = q
						Z = m.G1
						aa = m.G9
						ab = *(*int32)(unsafe.Add(a, uint32(aa)))
						ac = m.Env.PyErr_Format(m, ab, Z+68755, c+48)
						a = m.M
						d = s
					}
				}
			} else {
				Q = m.Env.PyErr_Occurred(m)
				a = m.M
				if Q != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
					R = m.G1
					S = m.G9
					T = *(*int32)(unsafe.Add(a, uint32(S)))
					U = m.Env.PyErr_Format(m, T, R+68755, c+32)
					a = m.M
				}
				V = m.G1
				*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[47]))) = 0
				d = -1
			}
		} else {
			H = m.Env.PyErr_Occurred(m)
			a = m.M
			if H != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
				I = m.G1
				J = m.G9
				K = *(*int32)(unsafe.Add(a, uint32(J)))
				L = m.Env.PyErr_Format(m, K, I+68755, c+16)
				a = m.M
			}
			N = m.G1
			*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45]))) = 0
			d = -1
		}
	} else {
		z = m.Env.PyErr_Occurred(m)
		a = m.M
		if z != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			A = m.G1
			B = m.G9
			C = *(*int32)(unsafe.Add(a, uint32(B)))
			D = m.Env.PyErr_Format(m, C, A+68755, c)
			a = m.M
		}
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[43]))) = 0
		d = -1
	}
	m.G0 = c + 64
	return d
}
func Fn4599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[66])))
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
func Fn4641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G44
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+59738)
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
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+54897)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+42924)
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
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+88304, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+42876)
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
func Fn4707(m *base.Module, l0 int32) {
	a := m.M
	var J, K, L, N, O, P, Q, b, n, o, c, p, q, d, r, s int32
	var e, t, u, f, v, w, g, x, y, h, z, A, i, B, C, j int32
	var D, E, k, F, G, R, H, l, S, I, T int32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+196))
	if K == 0 {
		goto a
	}
	L = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if L != 0 {
		goto a
	}
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if P != N+2402 {
		goto a
	}
	Q = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Q != 0 {
		goto l
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	R = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[67])))
	if 7 < l {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if S != 48 {
		goto m
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67]))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(I+914436+l<<2+3608))) = l0
	return
l:
	return
m:
	T = *(*int32)(unsafe.Add(a, uint32(H)+160))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto l
}
func Fn4770(m *base.Module, l0 int32) {
	a := m.M
	var J, K, L, N, O, P, Q, b, n, o, c, p, q, d, r, s int32
	var e, t, u, f, v, w, g, x, y, h, z, A, i, B, C, j int32
	var D, E, k, F, G, R, H, l, S, I, T int32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+196))
	if K == 0 {
		goto a
	}
	L = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if L != 0 {
		goto a
	}
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if P != N+2426 {
		goto a
	}
	Q = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Q != 0 {
		goto l
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	R = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[68])))
	if 7 < l {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if S != 64 {
		goto m
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68]))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(I+914436+l<<2+4040))) = l0
	return
l:
	return
m:
	T = *(*int32)(unsafe.Add(a, uint32(H)+160))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto l
}
func Fn4785(m *base.Module, l0 int32) {
	a := m.M
	var J, K, L, N, O, P, Q, b, n, o, c, p, q, d, r, s int32
	var e, t, u, f, v, w, g, x, y, h, z, A, i, B, C, j int32
	var D, E, k, F, G, R, H, l, S, I, T int32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+196))
	if K == 0 {
		goto a
	}
	L = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if L != 0 {
		goto a
	}
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if P != N+2432 {
		goto a
	}
	Q = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Q != 0 {
		goto l
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	R = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[69])))
	if 7 < l {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if S != 48 {
		goto m
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69]))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(I+914436+l<<2)+uint32(_consts[70]))) = l0
	return
l:
	return
m:
	T = *(*int32)(unsafe.Add(a, uint32(H)+160))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto l
}
func Fn4936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 89567
	X = m.G50
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, s+9653, g)
	a = m.M
	f = 0
b:
	Fn4564(m, f)
	a = m.M
	R = 0
	Fn4564(m, R)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ar == R {
		e = l
		goto a
	}
	S = 0
	Fn4896(m, S)
	a = m.M
	T = m.G1
	Fn4607(m, T+34517, 642, T+1913)
	a = m.M
	e = S
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4618(m, l0)
	a = m.M
	U = e
i:
	m.G0 = g + 16
	return U
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = m.G22
	if t == aa {
		goto k
	}
	ab = m.G16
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
	ae = m.G22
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
	am = m.G34
	O = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < O {
		goto r
	}
	an = m.G34
	*(*int32)(unsafe.Add(a, uint32(an))) = O + 1
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = m.G34
	if 1073741823 < P {
		e = ao
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	ap = m.G34
	if Q != 0 {
		e = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aq = m.G34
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
	G = m.G33
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G33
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
	ag = m.G37
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = Fn4642(m, D, ah)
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
func Fn4993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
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
	H = Fn4873(m, l3, l1+l2<<2, b+64, b+80, q, j, G+67290)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 67290
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = m.G26
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, r+88246, b+48)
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
	Fn4607(m, E+67263, 1480, E+1913)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
f:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f + 67290
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f + 26280
	S = m.G26
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, f+98397, b+16)
	a = m.M
	goto a
l:
	n = Fn4994(m, c, d, e)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 67290
	O = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, l+88246, b)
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
func Fn5525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, c, U, l, p, V, W, d, q, X, n, Y, g, r, s, Z int32
	var aa, ab, t, b, ac, ad, j, e, u, v, w, x, ae, y, o, af int32
	var z, f, h, i, A, B, C, D, E, F, G, H, I, J, K, L int32
	var k, N, O, P, Q, R, S int32
	T = m.G0
	c = T - 16
	m.G0 = c
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[74])))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		d = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[74])))
	d = W
j:
	q = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[75])))
	n = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[76])))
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
	ad = m.G32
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
	y = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[77])))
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
	Fn5469(m, P+46780, 389, P+2296)
	a = m.M
	Q = 0
	goto r
k:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s == 0 {
		goto s
	}
	Z = m.G8
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_GivenExceptionMatches(m, s, aa)
	a = m.M
	if ab == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	t = Fn5510(m, n)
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
	z = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[77])))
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
func Fn5535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[78])))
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
func Fn5904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, o, b, v, ac, w, r, x, ad, y, z, s, A, B, C int32
	var g, D, E, p, ae, F, q, G, H, h, i, I, J, t, K, L int32
	var e, u, j, d, N, af, O, P, Q, R, S, T, U, V, c, ag int32
	var k, W, X, f, Y, Z, l, n int32
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[79])))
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
func Fn6306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G44
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+59738)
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
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+54897)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+42924)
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
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+88304, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+42876)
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
func Fn6333(m *base.Module, l0 int32) {
	a := m.M
	var J, K, L, N, O, P, Q, b, n, o, c, p, q, d, r, s int32
	var e, t, u, f, v, w, g, x, y, h, z, A, i, B, C, j int32
	var D, E, k, F, G, R, H, l, S, I, T int32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+196))
	if K == 0 {
		goto a
	}
	L = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if L != 0 {
		goto a
	}
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if P != N+3359 {
		goto a
	}
	Q = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Q != 0 {
		goto l
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	R = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[80])))
	if 7 < l {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if S != 48 {
		goto m
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80]))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(I+931012+l<<2+796))) = l0
	return
l:
	return
m:
	T = *(*int32)(unsafe.Add(a, uint32(H)+160))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto l
}
func Fn6806(m *base.Module) int32 {
	a := m.M
	var D, b, c, E, F, G, H, n, d, I, J, K, o, e, L, N int32
	var O, p, f, P, q, g, Q, R, r, s, S, t, u, T, v, h int32
	var U, V, w, W, X, x, i, Y, Z, y, j, aa, ab, z, k, ac int32
	var ad, A, l, ae, af, B, C int32
	var ag, ah int64
	D = m.G0
	b = D - 32
	m.G0 = b
	c = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	ag = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	n = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = n
	if n == 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	o = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))) = o
	if o == 0 {
		goto a
	}
	e = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	p = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	ah = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	q = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96]))) = q
	if q == 0 {
		goto a
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103]))) = w
	if w == 0 {
		goto a
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	X = m.G1
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[104]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107]))) = y
	if y == 0 {
		goto a
	}
	j = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110]))) = z
	if z == 0 {
		goto a
	}
	k = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115]))) = B
	if B != 0 {
		C = 0
		goto b
	}
a:
	C = -1
b:
	m.G0 = b + 32
	return C
}
func Fn7151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, o, b, v, ac, w, r, x, ad, y, z, s, A, B, C int32
	var g, D, E, p, ae, F, q, G, H, h, i, I, J, t, K, L int32
	var e, u, j, d, N, af, O, P, Q, R, S, T, U, V, c, ag int32
	var k, W, X, f, Y, Z, l, n int32
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[116])))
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
func Fn7261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, aa, b, u, ab, v, q, w, ac, x, y, r, z, A, B, g int32
	var C, D, o, ad, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ae, N, O, P, Q, R, S, T, U, c, af, k int32
	var V, W, f, X, Y, l, n int32
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[117])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ae, l1, L)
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
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	c = d
a:
	if e != 0 {
		k = e
		goto p
	}
	af = m.Env.PyImport_ImportModuleLevelObject(m, l0, aa, j, c, int32(0))
	a = m.M
	k = af
p:
	if c == 0 {
		f = k
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		f = k
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		l = f
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
q:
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
		goto r
	}
	return 0
i:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
t:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ac)
	a = m.M
	if x != 0 {
		goto u
	}
	y = 6
v:
	if x == -1 {
		goto w
	}
	r = y
x:
	if r == 0 {
		goto y
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto q
	}
j:
	v = -1
	goto k
s:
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
		goto z
	}
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto A
	}
	E = 0
B:
	p = E
z:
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
y:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto t
	}
	n = b
	goto d
u:
	y = 0
	goto v
w:
	r = 5
	goto x
A:
	E = -1
	goto B
r:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn7777(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = m.G12
	if f != C {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = m.G12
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
	Z = m.G11
	if f != Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G11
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
	F = m.G11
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
	K = m.G12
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
	N = m.G43
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if N != o {
		b = o
		goto a
	}
	O = m.G43
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < p {
		goto b
	}
	P = m.G43
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	if q != 0 {
		goto b
	}
	Q = m.G43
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
	W = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, V+98797, c)
	a = m.M
	b = 0
	goto a
i:
	aj = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aj
	goto a
c:
	ai = Fn7779(m, l0, l1)
	a = m.M
	b = ai
	goto a
f:
	ag = m.G11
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
func Fn7782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, f, A, d, B, C, D, g, E, h, i, F, G, H, I int32
	var j, k, J, l, n, K, o, L, p, N, q, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, r, s, aa, t, u, ab, ac, ad, v int32
	var ae, w, x, af, ag, ah, b int32
	var ai, aj, y, e, ak float64
	_ = W
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G12
	if f != A {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G12
	if d != B {
		goto h
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	C = m.Env.PyFloat_FromDouble(m, base.F64_sub(ai, aj))
	a = m.M
	b = C
a:
	m.G0 = c + 16
	return b
g:
	X = m.G11
	if f != X {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = m.G11
	if Y != Z {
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
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = aa * (1 - s&3)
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
	D = m.G11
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
	I = m.G12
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
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	G = m.Env.PyFloat_FromDouble(m, base.F64_sub(ak, e))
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
	K = m.G43
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if K != o {
		b = o
		goto a
	}
	L = m.G43
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < p {
		goto b
	}
	N = m.G43
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	if q != 0 {
		goto b
	}
	O = m.G43
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, T+98797, c)
	a = m.M
	b = 0
	goto a
i:
	ah = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = ah
	goto a
c:
	ag = Fn7784(m, l0, l1)
	a = m.M
	b = ag
	goto a
f:
	ae = m.G11
	w = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	af = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = af
	goto a
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ad&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto q
	}
	b = l0
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = m.Env.PyLong_FromSsize_t(m, ab*(1-r&3)-t)
	a = m.M
	b = ac
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
}
func Fn7917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[118])))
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
func Fn7968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G44
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+59738)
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
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+54897)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+42924)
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
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+88304, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+42876)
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
func Fn8160(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = m.G12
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
	S = m.G11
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
	K = m.G43
	L = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, L)
	a = m.M
	if K != k {
		b = k
		goto a
	}
	N = m.G43
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < l {
		goto b
	}
	O = m.G43
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	if n != 0 {
		goto b
	}
	P = m.G43
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b:
	Q = m.G1
	o = 0
	R = m.G5
	Fn8155(m, l0, R, Q+98309, o)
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
	ab = m.G43
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ab != y {
		b = y
		goto a
	}
	ac = m.G43
	z = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < z {
		goto c
	}
	ad = m.G43
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = A
	if A != 0 {
		goto c
	}
	ae = m.G43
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
	ak = m.G26
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+98797, c)
	a = m.M
	b = 0
	goto a
f:
	Y = m.G11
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
func Fn8162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	m.Env.PyErr_SetString(m, P, N+43941)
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
	V = m.G16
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
	X = m.G22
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
	aa = Fn8130(m)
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
	ad = Fn8164(m, b, l3, l4)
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
	Fn8163(m, b)
	a = m.M
	d = J
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	goto b
}
func Fn8222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 89567
	W = m.G50
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, s+9653, g)
	a = m.M
	f = 0
b:
	Fn7894(m, f)
	a = m.M
	R = 0
	Fn7894(m, R)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == R {
		e = h
		goto a
	}
	S = m.G1
	Fn8169(m)
	a = m.M
	Fn7935(m, S+34517, 941, S+1860)
	a = m.M
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7948(m, l0)
	a = m.M
	T = e
i:
	m.G0 = g + 16
	return T
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = m.G22
	if t == Z {
		goto k
	}
	aa = m.G16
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
	ad = m.G22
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
	al = m.G34
	O = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < O {
		goto r
	}
	am = m.G34
	*(*int32)(unsafe.Add(a, uint32(am))) = O + 1
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	an = m.G34
	if 1073741823 < P {
		e = an
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	ao = m.G34
	if Q != 0 {
		e = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ap = m.G34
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
	G = m.G33
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G33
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
	af = m.G37
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = Fn7959(m, D, ag)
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
func Fn8237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[119])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 87551
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	P = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+98397, b)
	a = m.M
a:
	D = m.G1
	Fn7935(m, D+87515, 1122, D+1860)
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
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[121])))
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
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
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
	H = Fn8095(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+87551, o)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 87551
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+98397, b+32)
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
	Fn7894(m, d)
	a = m.M
	A = m.G1
	Fn7935(m, A+87515, 1124, A+1860)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn8238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[119])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 37329
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	P = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+98397, b)
	a = m.M
a:
	D = m.G1
	Fn7935(m, D+37219, 1126, D+1860)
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
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[122])))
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
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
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
	H = Fn8095(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+37329, o)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 37329
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+98397, b+32)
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
	Fn7894(m, d)
	a = m.M
	A = m.G1
	Fn7935(m, A+37219, 1128, A+1860)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn8343(m *base.Module, l0 int32) {
	a := m.M
	var J, K, L, N, O, P, Q, b, n, o, c, p, q, d, r, s int32
	var e, t, u, f, v, w, g, x, y, h, z, A, i, B, C, j int32
	var D, E, k, F, G, R, H, l, S, I, T int32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+196))
	if K == 0 {
		goto a
	}
	L = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if L != 0 {
		goto a
	}
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if P != N+4488 {
		goto a
	}
	Q = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Q != 0 {
		goto l
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	R = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[123])))
	if 7 < l {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if S != 64 {
		goto m
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[123]))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(I+947236+l<<2+1664))) = l0
	return
l:
	return
m:
	T = *(*int32)(unsafe.Add(a, uint32(H)+160))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto l
}
func Fn8519(m *base.Module) int32 {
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
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	n = Fn8535(m, b+28, b+32, I, J, K, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137]))) = n
	if n == 0 {
		goto b
	}
	h = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	o = Fn8535(m, b+24, b+32, P, Q, R, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142]))) = o
	if o == 0 {
		goto b
	}
	f = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	p = Fn8535(m, b+20, b+32, W, X, Y, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))) = p
	if p == 0 {
		goto b
	}
	g = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	q = Fn8535(m, b+16, b+32, ad, ae, af, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152]))) = q
	if q == 0 {
		goto b
	}
	d = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	r = Fn8535(m, b+12, b+32, an, ao, ap, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163]))) = r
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
func Fn8744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, I, J, f, K, L, N, O, g, h, P, Q, i, R, j, S int32
	var k, T, U, V, W, l, X, n, o, p, Y, q, r, Z, aa, s int32
	var ab, t, u, ac, v, w, x, ad, y, ae, z, af, A, ag, B, C int32
	var D, ah, E, ai, aj, b, c, ak, F, al int32
	var G, d, H float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = m.G12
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
	V = m.G11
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
	P = m.G43
	Q = m.G5
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, Q)
	a = m.M
	if P != i {
		b = i
		goto d
	}
	R = m.G43
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < j {
		goto a
	}
	S = m.G43
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	if k != 0 {
		goto a
	}
	T = m.G43
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a:
	U = m.G5
	Fn8748(m, l0, U)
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
	ad = m.G43
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ad != y {
		b = y
		goto d
	}
	ae = m.G43
	z = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < z {
		goto b
	}
	af = m.G43
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	if A != 0 {
		goto b
	}
	ag = m.G43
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
	ab = m.G11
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
	Fn8748(m, l0, l1)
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
func Fn9053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, z, b, A, k, l, o, B, C, e, h, D, E, F, i, p int32
	var d, G, H, c, I, J, K, L, j, N, O, P, q, r, Q, s int32
	var t, R, S, u, v, f, w, x, y, g int32
	var T int64
	_, _ = F, P
	n = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	A = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	if l3 == n {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 48019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, j+98397, b)
	a = m.M
a:
	y = m.G1
	Fn9008(m, y+48003, 33, y+3429)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
c:
	if d == 0 {
		g = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		g = f
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = f
	goto b
g:
	v = m.G1
	Fn9008(m, v+48003, 35, v+3429)
	a = m.M
	f = 0
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto i
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[166])))
	u = Fn9055(m, d, S)
	a = m.M
	if u != 0 {
		f = u
		goto c
	}
	goto g
m:
	Q = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if Q == 0 {
		f = c
		goto c
	}
	goto h
n:
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[165])))
	c = Fn9054(m, H, d)
	a = m.M
	if c == 0 {
		goto g
	}
	I = m.G33
	if c == I {
		goto j
	}
	J = m.G34
	if c == J {
		goto j
	}
	K = m.G5
	if c != K {
		goto m
	}
j:
	L = m.G33
	if c == L {
		goto h
	}
	f = c
	goto c
e:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	d = i
	goto d
f:
	B = m.G1
	C = Fn9048(m, l3, l1+l2<<2, b+64, b+76, l2, k, B+48019)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C < 0 {
		goto n
	}
	if l2 != 0 {
		d = e
		goto d
	}
	if e != 0 {
		d = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 48019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	D = m.G26
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, h+98397, b+32)
	a = m.M
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = o + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto f
}
func Fn9057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, z, b, A, k, l, o, B, C, e, h, D, E, F, i, p int32
	var d, G, H, c, I, J, K, L, j, N, O, P, q, r, Q, s int32
	var t, R, S, u, v, f, w, x, y, g int32
	var T int64
	_, _ = F, P
	n = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	A = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	if l3 == n {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 16518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, j+98397, b)
	a = m.M
a:
	y = m.G1
	Fn9008(m, y+16502, 37, y+3429)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
c:
	if d == 0 {
		g = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		g = f
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = f
	goto b
g:
	v = m.G1
	Fn9008(m, v+16502, 39, v+3429)
	a = m.M
	f = 0
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto i
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[168])))
	u = Fn9055(m, d, S)
	a = m.M
	if u != 0 {
		f = u
		goto c
	}
	goto g
m:
	Q = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if Q == 0 {
		f = c
		goto c
	}
	goto h
n:
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[167])))
	c = Fn9054(m, H, d)
	a = m.M
	if c == 0 {
		goto g
	}
	I = m.G33
	if c == I {
		goto j
	}
	J = m.G34
	if c == J {
		goto j
	}
	K = m.G5
	if c != K {
		goto m
	}
j:
	L = m.G33
	if c == L {
		goto h
	}
	f = c
	goto c
e:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	d = i
	goto d
f:
	B = m.G1
	C = Fn9048(m, l3, l1+l2<<2, b+64, b+76, l2, k, B+16518)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C < 0 {
		goto n
	}
	if l2 != 0 {
		d = e
		goto d
	}
	if e != 0 {
		d = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 16518
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	D = m.G26
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, h+98397, b+32)
	a = m.M
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = o + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto f
}
func Fn9058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, z, b, A, k, l, o, B, C, e, h, D, E, F, i, p int32
	var d, G, H, c, I, J, K, L, j, N, O, P, q, r, Q, s int32
	var t, R, S, u, v, f, w, x, y, g int32
	var T int64
	_, _ = F, P
	n = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	A = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	if l3 == n {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 43524
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, j+98397, b)
	a = m.M
a:
	y = m.G1
	Fn9008(m, y+43508, 41, y+3429)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
c:
	if d == 0 {
		g = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		g = f
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = f
	goto b
g:
	v = m.G1
	Fn9008(m, v+43508, 43, v+3429)
	a = m.M
	f = 0
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto i
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[170])))
	u = Fn9055(m, d, S)
	a = m.M
	if u != 0 {
		f = u
		goto c
	}
	goto g
m:
	Q = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if Q == 0 {
		f = c
		goto c
	}
	goto h
n:
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[169])))
	c = Fn9054(m, H, d)
	a = m.M
	if c == 0 {
		goto g
	}
	I = m.G33
	if c == I {
		goto j
	}
	J = m.G34
	if c == J {
		goto j
	}
	K = m.G5
	if c != K {
		goto m
	}
j:
	L = m.G33
	if c == L {
		goto h
	}
	f = c
	goto c
e:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	d = i
	goto d
f:
	B = m.G1
	C = Fn9048(m, l3, l1+l2<<2, b+64, b+76, l2, k, B+43524)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C < 0 {
		goto n
	}
	if l2 != 0 {
		d = e
		goto d
	}
	if e != 0 {
		d = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 43524
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	D = m.G26
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, h+98397, b+32)
	a = m.M
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = o + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto f
}
func Fn9059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, z, b, A, k, l, o, B, C, e, h, D, E, F, i, p int32
	var d, G, H, c, I, J, K, L, j, N, O, P, q, r, Q, s int32
	var t, R, S, u, v, f, w, x, y, g int32
	var T int64
	_, _ = F, P
	n = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	A = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	if l3 == n {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 36098
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, j+98397, b)
	a = m.M
a:
	y = m.G1
	Fn9008(m, y+36082, 45, y+3429)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
c:
	if d == 0 {
		g = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		g = f
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = f
	goto b
g:
	v = m.G1
	Fn9008(m, v+36082, 47, v+3429)
	a = m.M
	f = 0
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto i
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[172])))
	u = Fn9055(m, d, S)
	a = m.M
	if u != 0 {
		f = u
		goto c
	}
	goto g
m:
	Q = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if Q == 0 {
		f = c
		goto c
	}
	goto h
n:
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[171])))
	c = Fn9054(m, H, d)
	a = m.M
	if c == 0 {
		goto g
	}
	I = m.G33
	if c == I {
		goto j
	}
	J = m.G34
	if c == J {
		goto j
	}
	K = m.G5
	if c != K {
		goto m
	}
j:
	L = m.G33
	if c == L {
		goto h
	}
	f = c
	goto c
e:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	d = i
	goto d
f:
	B = m.G1
	C = Fn9048(m, l3, l1+l2<<2, b+64, b+76, l2, k, B+36098)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C < 0 {
		goto n
	}
	if l2 != 0 {
		d = e
		goto d
	}
	if e != 0 {
		d = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 36098
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	D = m.G26
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, h+98397, b+32)
	a = m.M
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = o + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto f
}
func Fn9060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, z, b, A, k, l, o, B, C, e, h, D, E, F, i, p int32
	var d, G, H, c, I, J, K, L, j, N, O, P, q, r, Q, s int32
	var t, R, S, u, v, f, w, x, y, g int32
	var T int64
	_, _ = F, P
	n = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	A = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	if l3 == n {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 36171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, j+98397, b)
	a = m.M
a:
	y = m.G1
	Fn9008(m, y+36155, 49, y+3429)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
c:
	if d == 0 {
		g = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		g = f
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = f
	goto b
g:
	v = m.G1
	Fn9008(m, v+36155, 51, v+3429)
	a = m.M
	f = 0
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto i
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[174])))
	u = Fn9055(m, d, S)
	a = m.M
	if u != 0 {
		f = u
		goto c
	}
	goto g
m:
	Q = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if Q == 0 {
		f = c
		goto c
	}
	goto h
n:
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[173])))
	c = Fn9054(m, H, d)
	a = m.M
	if c == 0 {
		goto g
	}
	I = m.G33
	if c == I {
		goto j
	}
	J = m.G34
	if c == J {
		goto j
	}
	K = m.G5
	if c != K {
		goto m
	}
j:
	L = m.G33
	if c == L {
		goto h
	}
	f = c
	goto c
e:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	d = i
	goto d
f:
	B = m.G1
	C = Fn9048(m, l3, l1+l2<<2, b+64, b+76, l2, k, B+36171)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C < 0 {
		goto n
	}
	if l2 != 0 {
		d = e
		goto d
	}
	if e != 0 {
		d = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 36171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	D = m.G26
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, h+98397, b+32)
	a = m.M
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = o + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto f
}
func Fn9069(m *base.Module) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	y = m.Env.PyObject_GetOptionalAttr(m, x, k, b+76)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177]))) = l
		F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
		n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
		G = m.Env.PyObject_GetOptionalAttr(m, F, n, b+76)
		a = m.M
		o = *(*int32)(unsafe.Add(a, uint32(b)+76))
		if o != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179]))) = o
			O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
			p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
			P = m.Env.PyObject_GetOptionalAttr(m, O, p, b+76)
			a = m.M
			q = *(*int32)(unsafe.Add(a, uint32(b)+76))
			if q != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181]))) = q
				W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
				r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
				X = m.Env.PyObject_GetOptionalAttr(m, W, r, b+76)
				a = m.M
				s = *(*int32)(unsafe.Add(a, uint32(b)+76))
				if s != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183]))) = s
					ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
					t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
					af = m.Env.PyObject_GetOptionalAttr(m, ae, t, b+76)
					a = m.M
					u = *(*int32)(unsafe.Add(a, uint32(b)+76))
					if u != 0 {
						c = m.G1
						i = m.G23
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188]))) = u
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))) = c + 973688
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))) = c + 973424
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))) = c + 973256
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
							ai = m.G9
							aj = *(*int32)(unsafe.Add(a, uint32(ai)))
							ak = m.Env.PyErr_Format(m, aj, ah+68755, b+64)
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
						aa = m.G9
						ab = *(*int32)(unsafe.Add(a, uint32(aa)))
						ac = m.Env.PyErr_Format(m, ab, Z+68755, b+48)
						a = m.M
					}
					ad = m.G1
					*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[183]))) = 0
					d = -1
				}
			} else {
				Q = m.Env.PyErr_Occurred(m)
				a = m.M
				if Q != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
					R = m.G1
					S = m.G9
					T = *(*int32)(unsafe.Add(a, uint32(S)))
					U = m.Env.PyErr_Format(m, T, R+68755, b+32)
					a = m.M
				}
				V = m.G1
				*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[181]))) = 0
				d = -1
			}
		} else {
			H = m.Env.PyErr_Occurred(m)
			a = m.M
			if H != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
				I = m.G1
				J = m.G9
				K = *(*int32)(unsafe.Add(a, uint32(J)))
				L = m.Env.PyErr_Format(m, K, I+68755, b+16)
				a = m.M
			}
			N = m.G1
			*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[179]))) = 0
			d = -1
		}
	} else {
		z = m.Env.PyErr_Occurred(m)
		a = m.M
		if z != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			A = m.G1
			B = m.G9
			C = *(*int32)(unsafe.Add(a, uint32(B)))
			D = m.Env.PyErr_Format(m, C, A+68755, b)
			a = m.M
		}
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[177]))) = 0
		d = -1
	}
	m.G0 = b + 80
	return d
}
func Fn9136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G44
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+59738)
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
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+54897)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+42924)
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
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+88304, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+42876)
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
func Fn9233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	Z = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[193])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 44718
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 99017
	W = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+98397, b)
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
	Fn9099(m, H+44693, 338, H+1117)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = Fn9234(m, V, q)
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
	L = Fn9199(m, l3, l1+l2<<2, b+56, n, b+72, l2, k, K+44718, n)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 44718
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 99017
	Q = m.G26
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, d+98397, b+32)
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
func Fn9249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	V = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[194])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 68453
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	O = m.G26
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+98397, b)
	a = m.M
a:
	C = m.G1
	Fn9099(m, C+68428, 477, C+1117)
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
	T = m.G34
	U = m.G33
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
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[195])))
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
	G = Fn9199(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, F+68453, o)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 68453
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	H = m.G26
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+98397, b+32)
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
	Fn9099(m, z+68428, 485, z+1117)
	a = m.M
	g = 0
	goto h
l:
	f = U
	goto m
}
func Fn9262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = m.G12
	if f != A {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G12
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
	Y = m.G11
	if f != Y {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G11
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
	D = m.G11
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
	I = m.G12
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
	K = m.G43
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if K != o {
		b = o
		goto a
	}
	L = m.G43
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < p {
		goto b
	}
	N = m.G43
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	if q != 0 {
		goto b
	}
	O = m.G43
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
	V = m.G26
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, U+98797, c)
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
	ah = Fn9263(m, l0, l1, l2)
	a = m.M
	b = ah
	goto a
f:
	af = m.G11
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
func Fn9794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, o, b, v, ac, w, r, x, ad, y, z, s, A, B, C int32
	var g, D, E, p, ae, F, q, G, H, h, i, I, J, t, K, L int32
	var e, u, j, d, N, af, O, P, Q, R, S, T, U, V, c, ag int32
	var k, W, X, f, Y, Z, l, n int32
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[196])))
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
func Fn9843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G44
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+59738)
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
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+54897)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+42924)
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
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+88304, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+42876)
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
func Fn10016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[197])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 62082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	P = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+98397, b)
	a = m.M
a:
	D = m.G1
	Fn9809(m, D+62052, 227, D+3661)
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
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[199])))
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
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[198])))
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
	H = Fn9997(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+62082, o)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 62082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+98397, b+32)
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
	Fn9766(m, d)
	a = m.M
	A = m.G1
	Fn9809(m, A+62052, 229, A+3661)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn10017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[197])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 26344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	P = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+98397, b)
	a = m.M
a:
	D = m.G1
	Fn9809(m, D+26314, 231, D+3661)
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
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[200])))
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
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[198])))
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
	H = Fn9997(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+26344, o)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 26344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+98397, b+32)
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
	Fn9766(m, d)
	a = m.M
	A = m.G1
	Fn9809(m, A+26314, 233, A+3661)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn10655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, aa, b, u, ab, v, q, w, ac, x, y, r, z, A, B, g int32
	var C, D, o, ad, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ae, N, O, P, Q, R, S, T, U, c, af, k int32
	var V, W, f, X, Y, l, n int32
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[201])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ae, l1, L)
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
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	c = d
a:
	if e != 0 {
		k = e
		goto p
	}
	af = m.Env.PyImport_ImportModuleLevelObject(m, l0, aa, j, c, int32(0))
	a = m.M
	k = af
p:
	if c == 0 {
		f = k
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		f = k
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		l = f
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
q:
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
		goto r
	}
	return 0
i:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
t:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ac)
	a = m.M
	if x != 0 {
		goto u
	}
	y = 6
v:
	if x == -1 {
		goto w
	}
	r = y
x:
	if r == 0 {
		goto y
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto q
	}
j:
	v = -1
	goto k
s:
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
		goto z
	}
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto A
	}
	E = 0
B:
	p = E
z:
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
y:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto t
	}
	n = b
	goto d
u:
	y = 0
	goto v
w:
	r = 5
	goto x
A:
	E = -1
	goto B
r:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G44
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+59738)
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
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+54897)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+42924)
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
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+88304, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+42876)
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
func Fn10937(m *base.Module, l0 int32) {
	a := m.M
	var J, K, L, N, O, P, Q, b, n, o, c, p, q, d, r, s int32
	var e, t, u, f, v, w, g, x, y, h, z, A, i, B, C, j int32
	var D, E, k, F, G, R, H, l, S, I, T int32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+196))
	if K == 0 {
		goto a
	}
	L = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if L != 0 {
		goto a
	}
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if P != N+5945 {
		goto a
	}
	Q = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if Q != 0 {
		goto l
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	R = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[202])))
	if 7 < l {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if S != 52 {
		goto m
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[202]))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(I+985892+l<<2+4036))) = l0
	return
l:
	return
m:
	T = *(*int32)(unsafe.Add(a, uint32(H)+160))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto l
}
func Fn11096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, f, A, d, B, C, D, g, E, h, i, F, G, H, I int32
	var j, k, J, l, n, K, o, L, p, N, q, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, r, s, aa, t, u, ab, ac, ad, v int32
	var ae, w, x, af, ag, ah, b int32
	var ai, aj, y, e, ak float64
	_ = W
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G12
	if f != A {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G12
	if d != B {
		goto h
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	C = m.Env.PyFloat_FromDouble(m, base.F64_sub(ai, aj))
	a = m.M
	b = C
a:
	m.G0 = c + 16
	return b
g:
	X = m.G11
	if f != X {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = m.G11
	if Y != Z {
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
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = aa * (1 - s&3)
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
	D = m.G11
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
	I = m.G12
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
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	G = m.Env.PyFloat_FromDouble(m, base.F64_sub(ak, e))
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
	K = m.G43
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if K != o {
		b = o
		goto a
	}
	L = m.G43
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < p {
		goto b
	}
	N = m.G43
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	if q != 0 {
		goto b
	}
	O = m.G43
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, T+98797, c)
	a = m.M
	b = 0
	goto a
i:
	ah = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = ah
	goto a
c:
	ag = Fn11108(m, l0, l1)
	a = m.M
	b = ag
	goto a
f:
	ae = m.G11
	w = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	af = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = af
	goto a
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ad&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto q
	}
	b = l0
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = m.Env.PyLong_FromSsize_t(m, ab*(1-r&3)-t)
	a = m.M
	b = ac
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
}
func Fn11246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[203])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 48778
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	O = m.G26
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+98397, b)
	a = m.M
a:
	C = m.G1
	Fn10864(m, C+48754, 1423, C+1359)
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
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[205])))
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
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[204])))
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
	G = Fn11049(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+48778)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 48778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	H = m.G26
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+98397, b+32)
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
	Fn10823(m, d)
	a = m.M
	z = m.G1
	Fn10864(m, z+48754, 1425, z+1359)
	a = m.M
	f = 0
	goto d
k:
	V = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	g = V
	goto l
}
func Fn11300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[203])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 48778
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	O = m.G26
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+98397, b)
	a = m.M
a:
	C = m.G1
	Fn10864(m, C+48721, 2217, C+1359)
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
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[205])))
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
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[204])))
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
	G = Fn11049(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+48778)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 48778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	H = m.G26
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+98397, b+32)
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
	Fn10823(m, d)
	a = m.M
	z = m.G1
	Fn10864(m, z+48721, 2219, z+1359)
	a = m.M
	f = 0
	goto d
k:
	V = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	g = V
	goto l
}
func Fn11684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	G = m.G44
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+59738)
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
	N = m.G26
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+54897)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+42924)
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
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+88304, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+42876)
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
func Fn12042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, B, b, C, j, k, n, D, E, d, g, F, G, H, h, o int32
	var c, I, p, q, J, K, L, N, r, i, O, P, Q, s, t, R int32
	var S, T, u, v, w, x, e, y, z, A, f int32
	var U int64
	var V float64
	_, _ = H, Q
	l = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	C = m.G1
	U = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	if l3 == l {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 83980
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 99017
	O = m.G26
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, i+98397, b)
	a = m.M
a:
	A = m.G1
	Fn11997(m, A+83797, 74, A+1590)
	a = m.M
	f = 0
c:
	m.G0 = b + 80
	return f
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		f = e
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		f = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
	goto c
i:
	x = m.G34
	if c == 0 {
		f = x
		goto c
	}
	e = x
	goto b
j:
	R = m.G12
	if q != R {
		goto k
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+8))
	S = m.G34
	T = m.G33
	if base.F64_ne(V, float64(0)) != 0 {
		goto l
	}
	u = S
m:
	e = u
	goto b
n:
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
d:
	I = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[207])))
	if c == p {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = m.G11
	if q != J {
		goto j
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	L = m.G33
	N = m.G34
	if K&1 != 0 {
		goto o
	}
	r = L
p:
	e = r
	goto b
e:
	if l2 != 1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	c = h
	goto d
f:
	D = m.G1
	E = Fn12037(m, l3, l1+l2<<2, b+64, b+76, l2, j, D+83980)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E < 0 {
		goto n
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 83980
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 99017
	F = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+98397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto f
o:
	r = N
	goto p
k:
	v = m.Env.PyObject_RichCompare(m, c, p, int32(3))
	a = m.M
	if v != 0 {
		e = v
		goto b
	}
	w = m.G1
	Fn11997(m, w+83797, 76, w+1590)
	a = m.M
	e = 0
	goto b
l:
	u = T
	goto m
}
func Fn12101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, E, b, F, l, n, p, G, H, d, h, I, J, K, i, q int32
	var c, L, N, r, j, O, P, Q, s, t, u, e, R, v, w, x int32
	var y, z, f, k, A, B, C, g int32
	var S int64
	var D float64
	_, _ = K, Q
	o = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	F = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 78365
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	O = m.G26
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+98397, b)
	a = m.M
a:
	C = m.G1
	Fn11997(m, C+78298, 413, C+1590)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		g = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		g = f
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = f
	goto b
h:
	Fn11982(m, y)
	a = m.M
	z = m.G1
	Fn11997(m, z+78298, 415, z+1590)
	a = m.M
	f = 0
	goto g
i:
	y = 0
	goto h
c:
	D = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(D, float64(-1)) != 0 {
		goto m
	}
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		y = e
		goto h
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	x = m.Env.PyFloat_FromDouble(m, D)
	a = m.M
	if x != 0 {
		f = x
		goto g
	}
	goto i
n:
	u = m.Env.PyNumber_Long(m, c)
	a = m.M
	if u == 0 {
		goto i
	}
	e = u
	goto c
o:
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
d:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = m.G11
	if L != N {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	e = c
	goto c
e:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	c = i
	goto d
f:
	G = m.G1
	H = Fn12037(m, l3, l1+l2<<2, b+64, b+76, l2, l, G+78365)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < 0 {
		goto o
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 78365
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+98397, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
}
func Fn12109(m *base.Module) int32 {
	a := m.M
	var w, b, d, x, y, j, e, z, A, B, C, k, l, n, o, D int32
	var p, f, E, F, G, H, q, g, I, J, K, r, h, L, N, s int32
	var i, O, P, t, c, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, u, v int32
	var ag, ah, ai, aj, ak, al int64
	w = m.G0
	b = w - 96
	m.G0 = b
	d = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	ag = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ag
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	ah = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	j = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212]))) = j
	if j == 0 {
		goto a
	}
	e = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	k = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[218]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	q = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223]))) = q
	if q == 0 {
		goto a
	}
	g = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	r = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227]))) = t
	if t == 0 {
		goto a
	}
	c = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ak
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	al = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	u = m.Env.PyTuple_FromArray(m, b, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247]))) = u
	if u != 0 {
		v = 0
		goto b
	}
a:
	v = -1
b:
	m.G0 = b + 96
	return v
}
func Fn12112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[248])))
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
func Fn12278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[249])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 83087
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 99017
	S = m.G26
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+98397, b)
	a = m.M
a:
	G = m.G1
	Fn12152(m, G+82931, 230, G+3385)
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
	Fn12133(m, n)
	a = m.M
	A = m.G1
	Fn12152(m, A+82931, 231, A+3385)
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
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[250])))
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
	K = Fn12239(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+83087)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 83087
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 99017
	L = m.G26
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+98397, b+32)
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
