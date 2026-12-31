//go:build !arm64 && !amd64

package p152

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p151"
	"unsafe"
)

func Fn383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 57831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn277(m, x+57815, 390, x+2009)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn277(m, u+57815, 393, u+2009)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[1])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn411(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+57831, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 57831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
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
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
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
	L = l2 << 2
	if L == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aa, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	c = f
d:
	if d != 0 {
		k = d
		goto n
	}
	ab = m.Env.PyImport_ImportModuleLevelObject(m, l0, W, j, c, int32(0))
	a = m.M
	k = ab
n:
	if c == 0 {
		e = k
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		l = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
o:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto p
	}
	return 0
i:
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		n = b
		goto c
	}
	q = l1
	w = l2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, Y)
	a = m.M
	if x != 0 {
		goto s
	}
	y = 6
t:
	if x == -1 {
		goto u
	}
	r = y
v:
	if r == 0 {
		goto w
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto o
	}
j:
	v = -1
	goto k
q:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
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
		goto x
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto y
	}
	E = 0
z:
	p = E
x:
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
w:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto r
	}
	n = b
	goto c
s:
	y = 0
	goto t
u:
	r = 5
	goto v
y:
	E = -1
	goto z
p:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, y, b, z, e, p, j, q, k, A, B, l, C, D, E, f int32
	var F, G, H, n, r, c, s, g, t, u, h, I, J, K, i, v int32
	var w, x, d int32
	var L int64
	_, _ = H, K
	o = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == o {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	p = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 16700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn780(m, x+16664, 940, x+2244)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c != 0 {
		goto i
	}
	s = m.G1
	Fn780(m, s+16664, 942, s+2244)
	a = m.M
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		d = c
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	goto b
e:
	if l2 != 1 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto d
f:
	l = 0
	C = m.G1
	D = Fn927(m, l3, p, b+64, l, b+76, l2, e, C+16700, l)
	a = m.M
	if D < l {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 16700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+106331, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	k = 0
	A = m.G1
	B = Fn927(m, l3, p, b+64, k, b+76, l2, e, A+16700, k)
	a = m.M
	if k <= B {
		goto d
	}
	goto c
	goto c
}
func Fn1207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 46151
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+106331, b)
	a = m.M
a:
	u = m.G1
	Fn1773(m, u+46136, 64, u+1457)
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
	A = Fn1813(m, l3, l, b+64, b+76, l2, d, z+46151)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 46151
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+106331, b+32)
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
	y = Fn1813(m, l3, l, b+64, b+76, l2, d, x+46151)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn1855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1896(m *base.Module) int32 {
	a := m.M
	var u, b, i, v, j, w, k, x, y, z, A, B, C, e, D, l int32
	var E, n, F, G, H, I, J, K, f, L, o, N, p, q, O, P int32
	var Q, R, S, g, T, r, U, s, V, W, X, Y, Z, aa, c, ab int32
	var h, t, d int32
	_, _, _, _, _, _, _, _ = w, B, E, J, N, S, U, Z
	u = m.G0
	b = u - 64
	m.G0 = b
	i = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+60)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = k
		D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
		l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
		E = m.Env.PyObject_GetOptionalAttr(m, D, l, b+60)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+60))
		if n != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = n
			L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
			o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
			N = m.Env.PyObject_GetOptionalAttr(m, L, o, b+60)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+60))
			if p != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = p
				T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
				r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
				U = m.Env.PyObject_GetOptionalAttr(m, T, r, b+60)
				a = m.M
				s = *(*int32)(unsafe.Add(a, uint32(b)+60))
				if s != 0 {
					c = m.G1
					ab = m.G11
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = ab
					h = m.G9
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = s
					t = c + 922196
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = t
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = c + 922320
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = t
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = c + 922108
					d = 0
				} else {
					V = m.Env.PyErr_Occurred(m)
					a = m.M
					if V != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
						W = m.G1
						X = m.G17
						Y = *(*int32)(unsafe.Add(a, uint32(X)))
						Z = m.Env.PyErr_Format(m, Y, W+77365, b+48)
						a = m.M
					}
					aa = m.G1
					*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17]))) = 0
					d = -1
				}
			} else {
				q = -1
				O = m.Env.PyErr_Occurred(m)
				a = m.M
				if O != 0 {
					d = q
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
					P = m.G1
					Q = m.G17
					R = *(*int32)(unsafe.Add(a, uint32(Q)))
					S = m.Env.PyErr_Format(m, R, P+77365, b+32)
					a = m.M
					d = q
				}
			}
		} else {
			F = m.Env.PyErr_Occurred(m)
			a = m.M
			if F != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
				G = m.G1
				H = m.G17
				I = *(*int32)(unsafe.Add(a, uint32(H)))
				J = m.Env.PyErr_Format(m, I, G+77365, b+16)
				a = m.M
			}
			K = m.G1
			*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9]))) = 0
			d = -1
		}
	} else {
		x = m.Env.PyErr_Occurred(m)
		a = m.M
		if x != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			y = m.G1
			z = m.G17
			A = *(*int32)(unsafe.Add(a, uint32(z)))
			B = m.Env.PyErr_Format(m, A, y+77365, b)
			a = m.M
		}
		C = m.G1
		*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7]))) = 0
		d = -1
	}
	m.G0 = b + 64
	return d
}
func Fn1974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 69400
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+69136, 54, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+69136, 56, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+69400, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 69400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 68866
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+68837, 58, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+68837, 60, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+68866, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 68866
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 50344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+50096, 62, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+50096, 64, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[25])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+50344, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 50344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 69400
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+69275, 122, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+69275, 124, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+69400, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 69400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 25078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+25051, 126, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+25051, 128, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[26])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+25078, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 25078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 69896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+69812, 203, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+69812, 205, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+69896, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 69896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 68659
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+68627, 315, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+68627, 317, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[28])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+68659, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 68659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 20227
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+20192, 368, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+20192, 370, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[29])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+20227, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 20227
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 39453
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+39414, 424, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+39414, 426, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+39453, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 39453
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 39408
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+39369, 428, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+39369, 430, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+39408, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 39408
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 49849
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+49743, 432, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+49743, 434, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+49849, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 49849
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 66113
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+66074, 475, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+66074, 477, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[33])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+66113, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 66113
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 66203
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+66164, 479, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+66164, 481, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+66203, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 66203
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 48167
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+48121, 497, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+48121, 499, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[35])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+48167, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 48167
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 62920
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2266(m, x+62869, 518, x+777)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2266(m, u+62869, 520, u+777)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2356(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+62920, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 62920
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[37])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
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
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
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
	L = l2 << 2
	if L == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aa, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	c = f
d:
	if d != 0 {
		k = d
		goto n
	}
	ab = m.Env.PyImport_ImportModuleLevelObject(m, l0, W, j, c, int32(0))
	a = m.M
	k = ab
n:
	if c == 0 {
		e = k
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		l = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
o:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto p
	}
	return 0
i:
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		n = b
		goto c
	}
	q = l1
	w = l2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, Y)
	a = m.M
	if x != 0 {
		goto s
	}
	y = 6
t:
	if x == -1 {
		goto u
	}
	r = y
v:
	if r == 0 {
		goto w
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto o
	}
j:
	v = -1
	goto k
q:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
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
		goto x
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto y
	}
	E = 0
z:
	p = E
x:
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
w:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto r
	}
	n = b
	goto c
s:
	y = 0
	goto t
u:
	r = 5
	goto v
y:
	E = -1
	goto z
p:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn2667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 51471
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2591(m, x+51449, 227, x+2886)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2591(m, u+51449, 228, u+2886)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2694(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+51471, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 51471
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 12570
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2591(m, x+12548, 410, x+2886)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2591(m, u+12548, 413, u+2886)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2694(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+12570, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 12570
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 66438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn2591(m, x+66416, 650, x+2886)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn2591(m, u+66416, 657, u+2886)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn2694(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+66438, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 66438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn3123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn3314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn3469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn3623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn3736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn3945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn4112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn4269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn4422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+23311)
	a = m.M
	K = 0
n:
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
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn4488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[42])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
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
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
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
	L = l2 << 2
	if L == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aa, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	c = f
d:
	if d != 0 {
		k = d
		goto n
	}
	ab = m.Env.PyImport_ImportModuleLevelObject(m, l0, W, j, c, int32(0))
	a = m.M
	k = ab
n:
	if c == 0 {
		e = k
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		l = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
o:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto p
	}
	return 0
i:
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		n = b
		goto c
	}
	q = l1
	w = l2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, Y)
	a = m.M
	if x != 0 {
		goto s
	}
	y = 6
t:
	if x == -1 {
		goto u
	}
	r = y
v:
	if r == 0 {
		goto w
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto o
	}
j:
	v = -1
	goto k
q:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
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
		goto x
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto y
	}
	E = 0
z:
	p = E
x:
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
w:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto r
	}
	n = b
	goto c
s:
	y = 0
	goto t
u:
	r = 5
	goto v
y:
	E = -1
	goto z
p:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 97581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b)
	a = m.M
a:
	w = m.G1
	Fn5071(m, w+97482, 93, w+1482)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn5071(m, t+97482, 93, t+1482)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn5123(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+97581)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 97581
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn5138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 97272
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b)
	a = m.M
a:
	w = m.G1
	Fn5071(m, w+97203, 105, w+1482)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn5071(m, t+97203, 105, t+1482)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[45])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn5123(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+97272)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 97272
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn5354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 18783
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b)
	a = m.M
a:
	w = m.G1
	Fn5307(m, w+18726, 190, w+1509)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn5307(m, t+18726, 191, t+1509)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[47])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn5347(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+18783)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 18783
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn5521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[48])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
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
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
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
	L = l2 << 2
	if L == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aa, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	c = f
d:
	if d != 0 {
		k = d
		goto n
	}
	ab = m.Env.PyImport_ImportModuleLevelObject(m, l0, W, j, c, int32(0))
	a = m.M
	k = ab
n:
	if c == 0 {
		e = k
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		l = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
o:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto p
	}
	return 0
i:
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		n = b
		goto c
	}
	q = l1
	w = l2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, Y)
	a = m.M
	if x != 0 {
		goto s
	}
	y = 6
t:
	if x == -1 {
		goto u
	}
	r = y
v:
	if r == 0 {
		goto w
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto o
	}
j:
	v = -1
	goto k
q:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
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
		goto x
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto y
	}
	E = 0
z:
	p = E
x:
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
w:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto r
	}
	n = b
	goto c
s:
	y = 0
	goto t
u:
	r = 5
	goto v
y:
	E = -1
	goto z
p:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5587(m *base.Module) int32 {
	a := m.M
	var x, b, l, c, h, y, z, A, B, C, n, g, D, E, F, G int32
	var H, I, o, d, J, K, L, N, O, P, Q, p, e, R, S, T int32
	var U, V, W, X, q, f, Y, Z, aa, ab, ac, ad, ae, r, s, t int32
	var j, u, k, v, w, i int32
	x = m.G0
	b = x - 32
	m.G0 = b
	l = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = l
		goto a
	}
	h = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	n = Fn5608(m, b+16, b+20, A, B, C, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))) = n
	if n == 0 {
		goto b
	}
	g = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	o = Fn5608(m, b+12, b+20, G, H, I, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59]))) = o
	if o == 0 {
		goto b
	}
	d = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	p = Fn5608(m, b+8, b+20, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = p
	if p == 0 {
		goto b
	}
	e = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	q = Fn5608(m, b+4, b+20, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))) = q
	if q == 0 {
		goto b
	}
	f = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	r = Fn5608(m, b, b+20, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76]))) = r
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		i = 0
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	j = 0
	if t == j {
		w = j
		goto c
	}
	i = j
a:
	m.G0 = b + 32
	return i
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = w
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = l
		goto a
	}
	k = -1
	v = u + k
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = k
		goto a
	}
	w = k
	goto c
}
func Fn5893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if L == 0 {
		goto s
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	if N != 0 {
		b = N
		goto a
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O == 0 {
		goto t
	}
	P = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, O, l2)
	a = m.M
	if P != 0 {
		b = P
		goto a
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Q == 0 {
		goto u
	}
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if R != 0 {
		b = R
		goto a
	}
u:
	b = 0
a:
	return b
}
func Fn6002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if L == 0 {
		goto s
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	if N != 0 {
		b = N
		goto a
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O == 0 {
		goto t
	}
	P = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, O, l2)
	a = m.M
	if P != 0 {
		b = P
		goto a
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Q == 0 {
		goto u
	}
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if R != 0 {
		b = R
		goto a
	}
u:
	b = 0
a:
	return b
}
func Fn6466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if L == 0 {
		goto s
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	if N != 0 {
		b = N
		goto a
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O == 0 {
		goto t
	}
	P = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, O, l2)
	a = m.M
	if P != 0 {
		b = P
		goto a
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Q == 0 {
		goto u
	}
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if R != 0 {
		b = R
		goto a
	}
u:
	b = 0
a:
	return b
}
func Fn7294(m *base.Module) int32 {
	a := m.M
	var y, b, c, z, A, B, C, i, h, D, E, j, e, F, G, H int32
	var k, l, I, n, d, J, K, L, N, o, p, O, q, r, s, P int32
	var t, f, Q, u, g, R, v, S, T, w, x int32
	var U, V, W, X, Y int64
	y = m.G0
	b = y - 32
	m.G0 = b
	c = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	U = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	i = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = i
	if i == 0 {
		goto a
	}
	h = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))) = j
	if j == 0 {
		goto a
	}
	e = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	k = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90]))) = n
	if n == 0 {
		goto a
	}
	d = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	o = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95]))) = q
	if q == 0 {
		goto a
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	V = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	u = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	X = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	v = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105]))) = v
	if v == 0 {
		goto a
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = m.G1
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[106]))) = w
	if w != 0 {
		x = 0
		goto b
	}
a:
	x = -1
b:
	m.G0 = b + 32
	return x
}
func Fn8339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[107])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 65003
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+106331, b)
	a = m.M
a:
	u = m.G1
	Fn8159(m, u+64796, 65, u+1010)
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
	A = Fn8325(m, l3, l, b+64, b+76, l2, d, z+65003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 65003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+106331, b+32)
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
	y = Fn8325(m, l3, l, b+64, b+76, l2, d, x+65003)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn8342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[107])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 59129
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+106331, b)
	a = m.M
a:
	u = m.G1
	Fn8159(m, u+59104, 79, u+1010)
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
	A = Fn8325(m, l3, l, b+64, b+76, l2, d, z+59129)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 59129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+106331, b+32)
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
	y = Fn8325(m, l3, l, b+64, b+76, l2, d, x+59129)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn8725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 38868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b)
	a = m.M
a:
	w = m.G1
	Fn8569(m, w+38849, 441, w+1614)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn8569(m, t+38849, 443, t+1614)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[109])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn8670(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+38868)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 38868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn8726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 38944
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b)
	a = m.M
a:
	w = m.G1
	Fn8569(m, w+38925, 445, w+1614)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn8569(m, t+38925, 447, t+1614)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[110])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn8670(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+38944)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 38944
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn8954(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, L, k, l, c, n, o, N, p, q, d, r, s, O int32
	var t, u, e, v, w, P, x, y, f, z, A, Q, B, C, g, D int32
	var E, R, F, G, h, H, I, S, J, K int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		L = m.G5
		*(*int32)(unsafe.Add(a, uint32(L))) = j + 1
	}
	if b == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		N = m.G5
		*(*int32)(unsafe.Add(a, uint32(N))) = o + 1
	}
	if c == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < s {
	} else {
		O = m.G5
		*(*int32)(unsafe.Add(a, uint32(O))) = s + 1
	}
	if d == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = u
			if u != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
	} else {
		P = m.G5
		*(*int32)(unsafe.Add(a, uint32(P))) = w + 1
	}
	if e == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = y
			if y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
	} else {
		Q = m.G5
		*(*int32)(unsafe.Add(a, uint32(Q))) = A + 1
	}
	if f == 0 {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = C
			if C != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
	} else {
		R = m.G5
		*(*int32)(unsafe.Add(a, uint32(R))) = E + 1
	}
	if g == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = G
			if G != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = H
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
	} else {
		S = m.G5
		*(*int32)(unsafe.Add(a, uint32(S))) = I + 1
	}
	if h == 0 {
	} else {
		J = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = K
			if K != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	return 0
}
func Fn9063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, z, b, A, e, q, j, r, k, B, C, l, D, E, F, f int32
	var G, H, I, n, s, J, o, t, K, L, c, g, u, v, h, N int32
	var O, P, i, w, x, y, d int32
	var Q int64
	_, _ = I, P
	p = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	A = m.G1
	Q = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	if l3 == p {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	q = l1 + l2<<2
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 95696
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, h+106331, b)
	a = m.M
a:
	y = m.G1
	Fn8845(m, y+95669, 292, y+1770)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	J = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[112])))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < t {
		c = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = t + 1
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	c = L
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		d = c
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	goto b
e:
	if l2 != 1 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = s + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto d
f:
	l = 0
	D = m.G1
	E = Fn9006(m, l3, q, b+64, l, b+76, l2, e, D+95696, l)
	a = m.M
	if E < l {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 95696
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, f+106331, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	k = 0
	B = m.G1
	C = Fn9006(m, l3, q, b+64, k, b+76, l2, e, B+95696, k)
	a = m.M
	if k <= C {
		goto d
	}
	goto c
	goto c
}
func Fn9160(m *base.Module) int32 {
	a := m.M
	var u, b, i, v, j, w, k, x, y, z, A, B, C, e, D, l int32
	var E, n, F, G, H, I, J, K, f, L, o, N, p, O, P, Q int32
	var R, S, T, g, U, q, V, r, s, W, X, Y, Z, aa, c, ab int32
	var h, t, d int32
	_, _, _, _, _, _, _, _ = w, B, E, J, N, S, V, aa
	u = m.G0
	b = u - 64
	m.G0 = b
	i = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+60)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = k
		D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
		l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
		E = m.Env.PyObject_GetOptionalAttr(m, D, l, b+60)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+60))
		if n != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117]))) = n
			L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
			o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
			N = m.Env.PyObject_GetOptionalAttr(m, L, o, b+60)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+60))
			if p != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119]))) = p
				U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
				q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
				V = m.Env.PyObject_GetOptionalAttr(m, U, q, b+60)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(b)+60))
				if r != 0 {
					c = m.G1
					ab = m.G11
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = ab
					h = m.G9
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = r
					t = c + 987004
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = t
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = c + 987164
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = t
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = c + 986880
					d = 0
				} else {
					s = -1
					W = m.Env.PyErr_Occurred(m)
					a = m.M
					if W != 0 {
						d = s
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
						X = m.G1
						Y = m.G17
						Z = *(*int32)(unsafe.Add(a, uint32(Y)))
						aa = m.Env.PyErr_Format(m, Z, X+77365, b+48)
						a = m.M
						d = s
					}
				}
			} else {
				O = m.Env.PyErr_Occurred(m)
				a = m.M
				if O != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
					P = m.G1
					Q = m.G17
					R = *(*int32)(unsafe.Add(a, uint32(Q)))
					S = m.Env.PyErr_Format(m, R, P+77365, b+32)
					a = m.M
				}
				T = m.G1
				*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[119]))) = 0
				d = -1
			}
		} else {
			F = m.Env.PyErr_Occurred(m)
			a = m.M
			if F != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
				G = m.G1
				H = m.G17
				I = *(*int32)(unsafe.Add(a, uint32(H)))
				J = m.Env.PyErr_Format(m, I, G+77365, b+16)
				a = m.M
			}
			K = m.G1
			*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117]))) = 0
			d = -1
		}
	} else {
		x = m.Env.PyErr_Occurred(m)
		a = m.M
		if x != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			y = m.G1
			z = m.G17
			A = *(*int32)(unsafe.Add(a, uint32(z)))
			B = m.Env.PyErr_Format(m, A, y+77365, b)
			a = m.M
		}
		C = m.G1
		*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[115]))) = 0
		d = -1
	}
	m.G0 = b + 64
	return d
}
func Fn9996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, d, F, G, H, I, J, e, o, K, p, q, f, r, L, s int32
	var t, N, g, O, P, h, Q, R, i, u, v, S, j, w, x, k int32
	var b, T, U, y, l, z, n, A, B, C, D, V, c int32
	E = m.G0
	d = E - 16
	m.G0 = d
	if l5 == 0 {
		goto g
	}
	F = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == F {
		goto h
	}
	G = m.G1
	H = m.G6
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	m.Env.PyErr_SetString(m, I, G+49159)
	a = m.M
	c = -1
a:
	m.G0 = d + 16
	return c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = m.G13
	if t != N {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < O {
		goto j
	}
	c = 0
	goto a
h:
	J = m.Env.PyDict_Next(m, l0, l2, d+12, d+8)
	a = m.M
	if J == 0 {
		c = 0
		goto a
	}
	if l3 == 0 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		p = e
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = K
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
k:
	q = 1
	if l4 == 0 {
		c = q
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		s = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = L
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	c = q
	goto a
b:
	if l3 == 0 {
		goto d
	}
	if l4 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if U&4 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 2 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
c:
	c = 1
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	b = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+g<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= w {
		b = j
		goto b
	}
	x = w
	k = j
	goto f
i:
	P = m.G11
	if t != P {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < Q {
		goto s
	}
	c = 0
	goto a
r:
	v = m.Env.PyIter_Next(m, l0)
	a = m.M
	if v != 0 {
		b = v
		goto b
	}
	S = Fn10017(m)
	a = m.M
	c = S
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u < 1073741824 {
		x = u
		k = i
		goto f
	}
	b = i
	goto b
d:
	if l3 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	goto c
n:
	V = Fn10019(m, b, l3, l4)
	a = m.M
	if V == 0 {
		goto c
	}
	c = -1
	goto a
o:
	D = -1
	if y < 0 {
		c = D
		goto a
	}
	Fn10018(m, b)
	a = m.M
	c = D
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	goto c
}
func Fn10214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 47262
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn10013(m, x+47219, 813, x+1036)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn10013(m, u+47219, 834, u+1036)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[131])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn10114(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+47262, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 47262
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn10215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 52213
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn10013(m, x+52188, 836, x+1036)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn10013(m, u+52188, 846, u+1036)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[132])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn10114(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+52213, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 52213
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn10216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 72636
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn10013(m, x+72611, 848, x+1036)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn10013(m, u+72611, 853, u+1036)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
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
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[133])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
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
	l = 0
	A = m.G1
	B = Fn10114(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+72636, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 72636
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn10271(m *base.Module) int32 {
	a := m.M
	var s, b, i, t, j, u, k, v, w, x, y, z, A, e, B, l int32
	var C, n, D, E, F, G, H, I, f, J, o, K, p, L, N, O int32
	var P, Q, R, g, S, q, T, r, U, V, W, X, Y, Z, c, h int32
	var d int32
	_, _, _, _, _, _, _, _ = u, z, C, H, K, Q, T, Y
	s = m.G0
	b = s - 64
	m.G0 = b
	i = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	u = m.Env.PyObject_GetOptionalAttr(m, t, j, b+60)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136]))) = k
		B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
		l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
		C = m.Env.PyObject_GetOptionalAttr(m, B, l, b+60)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+60))
		if n != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138]))) = n
			J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
			o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
			K = m.Env.PyObject_GetOptionalAttr(m, J, o, b+60)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+60))
			if p != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140]))) = p
				S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
				q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
				T = m.Env.PyObject_GetOptionalAttr(m, S, q, b+60)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(b)+60))
				if r != 0 {
					c = m.G1
					h = m.G9
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = r
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = c + 1014352
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = c + 1014200
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = c + 1014084
					d = 0
				} else {
					U = m.Env.PyErr_Occurred(m)
					a = m.M
					if U != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
						V = m.G1
						W = m.G17
						X = *(*int32)(unsafe.Add(a, uint32(W)))
						Y = m.Env.PyErr_Format(m, X, V+77365, b+48)
						a = m.M
					}
					Z = m.G1
					*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[145]))) = 0
					d = -1
				}
			} else {
				L = m.Env.PyErr_Occurred(m)
				a = m.M
				if L != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
					N = m.G1
					O = m.G17
					P = *(*int32)(unsafe.Add(a, uint32(O)))
					Q = m.Env.PyErr_Format(m, P, N+77365, b+32)
					a = m.M
				}
				R = m.G1
				*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[140]))) = 0
				d = -1
			}
		} else {
			D = m.Env.PyErr_Occurred(m)
			a = m.M
			if D != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
				E = m.G1
				F = m.G17
				G = *(*int32)(unsafe.Add(a, uint32(F)))
				H = m.Env.PyErr_Format(m, G, E+77365, b+16)
				a = m.M
			}
			I = m.G1
			*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[138]))) = 0
			d = -1
		}
	} else {
		v = m.Env.PyErr_Occurred(m)
		a = m.M
		if v != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			w = m.G1
			x = m.G17
			y = *(*int32)(unsafe.Add(a, uint32(x)))
			z = m.Env.PyErr_Format(m, y, w+77365, b)
			a = m.M
		}
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[136]))) = 0
		d = -1
	}
	m.G0 = b + 64
	return d
}
func Fn10278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[149])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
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
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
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
	L = l2 << 2
	if L == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aa, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	c = f
d:
	if d != 0 {
		k = d
		goto n
	}
	ab = m.Env.PyImport_ImportModuleLevelObject(m, l0, W, j, c, int32(0))
	a = m.M
	k = ab
n:
	if c == 0 {
		e = k
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		l = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
o:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto p
	}
	return 0
i:
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		n = b
		goto c
	}
	q = l1
	w = l2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, Y)
	a = m.M
	if x != 0 {
		goto s
	}
	y = 6
t:
	if x == -1 {
		goto u
	}
	r = y
v:
	if r == 0 {
		goto w
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto o
	}
j:
	v = -1
	goto k
q:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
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
		goto x
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto y
	}
	E = 0
z:
	p = E
x:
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
w:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto r
	}
	n = b
	goto c
s:
	y = 0
	goto t
u:
	r = 5
	goto v
y:
	E = -1
	goto z
p:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 4002
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b)
	a = m.M
a:
	w = m.G1
	Fn10294(m, w+3982, 291, w+2132)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn10294(m, t+3982, 293, t+2132)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[151])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn10386(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+4002)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 4002
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn10410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 61301
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b)
	a = m.M
a:
	w = m.G1
	Fn10294(m, w+60942, 295, w+2132)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn10294(m, t+60942, 297, t+2132)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[152])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn10386(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+61301)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 61301
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn10411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 60708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b)
	a = m.M
a:
	w = m.G1
	Fn10294(m, w+60688, 299, w+2132)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn10294(m, t+60688, 301, t+2132)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[153])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn10386(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+60708)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 60708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn10665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[154])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 27447
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+106331, b)
	a = m.M
a:
	u = m.G1
	Fn10603(m, u+27334, 43, u+3015)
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
	A = Fn10659(m, l3, l, b+64, b+76, l2, d, z+27447)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 27447
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+106331, b+32)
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
	y = Fn10659(m, l3, l, b+64, b+76, l2, d, x+27447)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn10667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[154])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 27447
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+106331, b)
	a = m.M
a:
	u = m.G1
	Fn10603(m, u+27286, 66, u+3015)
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
	A = Fn10659(m, l3, l, b+64, b+76, l2, d, z+27447)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 27447
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+106331, b+32)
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
	y = Fn10659(m, l3, l, b+64, b+76, l2, d, x+27447)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn11070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, A, b, B, k, l, p, n, C, D, d, h, E, F, G, i int32
	var q, c, r, H, I, s, J, K, f, t, j, L, N, O, u, v int32
	var w, e, x, y, z, g int32
	var P int64
	_, _ = G, O
	o = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	B = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 69605
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, j+106331, b)
	a = m.M
a:
	z = m.G1
	Fn10725(m, z+69566, 1203, z+3421)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
d:
	if c == 0 {
		g = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		g = e
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		g = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = e
	goto b
i:
	w = m.G1
	Fn10725(m, w+69566, 1204, w+3421)
	a = m.M
	e = r
	goto d
j:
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
c:
	r = 0
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[156])))
	s = m.Env.PySequence_Contains(m, c, I)
	a = m.M
	if s < r {
		goto i
	}
	J = m.G26
	K = m.G14
	if s != 0 {
		goto k
	}
	f = J
l:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
	e = f
	goto d
e:
	if l2 != 1 {
		goto h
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
f:
	n = 0
	C = m.G1
	D = Fn10914(m, l3, l1+l2<<2, b+64, n, b+76, l2, k, C+69605, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D < n {
		goto j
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 69605
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106951
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, h+106331, b+32)
	a = m.M
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto f
k:
	f = K
	goto l
}
func Fn11076(m *base.Module) int32 {
	a := m.M
	var s, b, i, t, j, u, k, v, w, x, y, z, A, e, B, l int32
	var C, n, D, E, F, G, H, I, f, J, o, K, p, L, N, O int32
	var P, Q, R, g, S, q, T, r, U, V, W, X, Y, Z, c, h int32
	var d int32
	_, _, _, _, _, _, _, _ = u, z, C, H, K, Q, T, Y
	s = m.G0
	b = s - 64
	m.G0 = b
	i = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	u = m.Env.PyObject_GetOptionalAttr(m, t, j, b+60)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159]))) = k
		B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
		l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
		C = m.Env.PyObject_GetOptionalAttr(m, B, l, b+60)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+60))
		if n != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161]))) = n
			J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
			o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
			K = m.Env.PyObject_GetOptionalAttr(m, J, o, b+60)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+60))
			if p != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163]))) = p
				S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
				q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
				T = m.Env.PyObject_GetOptionalAttr(m, S, q, b+60)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(b)+60))
				if r != 0 {
					c = m.G1
					h = m.G9
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))) = r
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))) = c + 1020960
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))) = c + 1020884
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))) = c + 1020824
					d = 0
				} else {
					U = m.Env.PyErr_Occurred(m)
					a = m.M
					if U != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
						V = m.G1
						W = m.G17
						X = *(*int32)(unsafe.Add(a, uint32(W)))
						Y = m.Env.PyErr_Format(m, X, V+77365, b+48)
						a = m.M
					}
					Z = m.G1
					*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[168]))) = 0
					d = -1
				}
			} else {
				L = m.Env.PyErr_Occurred(m)
				a = m.M
				if L != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
					N = m.G1
					O = m.G17
					P = *(*int32)(unsafe.Add(a, uint32(O)))
					Q = m.Env.PyErr_Format(m, P, N+77365, b+32)
					a = m.M
				}
				R = m.G1
				*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[163]))) = 0
				d = -1
			}
		} else {
			D = m.Env.PyErr_Occurred(m)
			a = m.M
			if D != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
				E = m.G1
				F = m.G17
				G = *(*int32)(unsafe.Add(a, uint32(F)))
				H = m.Env.PyErr_Format(m, G, E+77365, b+16)
				a = m.M
			}
			I = m.G1
			*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[161]))) = 0
			d = -1
		}
	} else {
		v = m.Env.PyErr_Occurred(m)
		a = m.M
		if v != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			w = m.G1
			x = m.G17
			y = *(*int32)(unsafe.Add(a, uint32(x)))
			z = m.Env.PyErr_Format(m, y, w+77365, b)
			a = m.M
		}
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[159]))) = 0
		d = -1
	}
	m.G0 = b + 64
	return d
}
func Fn11551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[172])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 81069
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+106331, b)
	a = m.M
a:
	u = m.G1
	Fn11440(m, u+81023, 118, u+1690)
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
	F = m.G26
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G26
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G26
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G26
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G26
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
	A = Fn11536(m, l3, l, b+64, b+76, l2, d, z+81069)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 81069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+106331, b+32)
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
	y = Fn11536(m, l3, l, b+64, b+76, l2, d, x+81069)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn11621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+106331, b)
	a = m.M
a:
	u = m.G1
	Fn11582(m, u+91723, 16, u+3087)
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
	A = Fn11622(m, l3, l, b+64, b+76, l2, d, z+91764)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+106331, b+32)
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
	y = Fn11622(m, l3, l, b+64, b+76, l2, d, x+91764)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn11629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 91044
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+106331, b)
	a = m.M
a:
	u = m.G1
	Fn11582(m, u+91003, 22, u+3087)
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
	A = Fn11622(m, l3, l, b+64, b+76, l2, d, z+91044)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 91044
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+106331, b+32)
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
	y = Fn11622(m, l3, l, b+64, b+76, l2, d, x+91044)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn11634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 47813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+106331, b)
	a = m.M
a:
	u = m.G1
	Fn11582(m, u+47762, 44, u+3087)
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
	A = Fn11622(m, l3, l, b+64, b+76, l2, d, z+47813)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 47813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+106331, b+32)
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
	y = Fn11622(m, l3, l, b+64, b+76, l2, d, x+47813)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn11637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 10383
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+106331, b)
	a = m.M
a:
	u = m.G1
	Fn11582(m, u+10347, 64, u+3087)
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
	A = Fn11622(m, l3, l, b+64, b+76, l2, d, z+10383)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 10383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+106331, b+32)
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
	y = Fn11622(m, l3, l, b+64, b+76, l2, d, x+10383)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn11639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 24365
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+106331, b)
	a = m.M
a:
	u = m.G1
	Fn11582(m, u+24329, 69, u+3087)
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
	A = Fn11622(m, l3, l, b+64, b+76, l2, d, z+24365)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 24365
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+106331, b+32)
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
	y = Fn11622(m, l3, l, b+64, b+76, l2, d, x+24365)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn11640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 15726
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+106331, b)
	a = m.M
a:
	u = m.G1
	Fn11582(m, u+15690, 71, u+3087)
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
	A = Fn11622(m, l3, l, b+64, b+76, l2, d, z+15726)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 15726
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+106331, b+32)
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
	y = Fn11622(m, l3, l, b+64, b+76, l2, d, x+15726)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn12049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, A, B, d, f, C, D, E, g, p int32
	var c, F, G, q, h, H, I, J, r, s, t, u, v, K, l, i int32
	var w, x, e int32
	var L int64
	_, _ = E, J
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 77027
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn11782(m, x+77002, 391, x+1278)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
f:
	if 1073741823 < l {
		e = i
		goto b
	}
	w = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		e = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
	goto b
i:
	u = m.Env.PyObject_Str(m, c)
	a = m.M
	if u != 0 {
		goto j
	}
	v = m.G1
	Fn11782(m, v+77002, 394, v+1278)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	l = K
	i = u
	goto f
k:
	t = q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	l = t
	i = c
	goto f
l:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = m.G33
	if F != G {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q <= 1073741823 {
		goto k
	}
	e = c
	goto b
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto c
e:
	A = m.G1
	B = Fn11968(m, l3, l1+l2<<2, b+64, b+76, l2, j, A+77027)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < 0 {
		goto l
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 77027
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn12068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 81744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b)
	a = m.M
a:
	w = m.G1
	Fn11782(m, w+81694, 566, w+1278)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn11782(m, t+81694, 567, t+1278)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[175])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn11968(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+81744)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 81744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn12114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 50729
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b)
	a = m.M
a:
	w = m.G1
	Fn11782(m, w+50706, 784, w+1278)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn11782(m, t+50706, 786, t+1278)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[176])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn11968(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+50729)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 50729
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn12141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, A, B, d, f, C, D, E, g, p int32
	var c, F, G, q, h, H, I, J, r, s, t, u, v, K, l, i int32
	var w, x, e int32
	var L int64
	_, _ = E, J
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 58312
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b)
	a = m.M
a:
	x = m.G1
	Fn11782(m, x+58294, 1150, x+1278)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
f:
	if 1073741823 < l {
		e = i
		goto b
	}
	w = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		e = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
	goto b
i:
	u = m.Env.PyObject_Str(m, c)
	a = m.M
	if u != 0 {
		goto j
	}
	v = m.G1
	Fn11782(m, v+58294, 1151, v+1278)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	l = K
	i = u
	goto f
k:
	t = q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	l = t
	i = c
	goto f
l:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = m.G33
	if F != G {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q <= 1073741823 {
		goto k
	}
	e = c
	goto b
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto c
e:
	A = m.G1
	B = Fn11968(m, l3, l1+l2<<2, b+64, b+76, l2, j, A+58312)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < 0 {
		goto l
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 58312
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn12201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 76383
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b)
	a = m.M
a:
	w = m.G1
	Fn11782(m, w+76361, 2020, w+1278)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn11782(m, t+76361, 2030, t+1278)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[177])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn11968(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+76383)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 76383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+106331, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn12245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, X, o, b, v, Y, w, r, x, Z, y, z, s, A, B, C int32
	var g, D, E, p, aa, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, f, N, ab, O, P, Q, R, c, ac, k, S, T, e int32
	var U, V, l, n int32
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[178])))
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
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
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
	N = l2 << 2
	if N == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ab, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = f
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	c = f
d:
	if d != 0 {
		k = d
		goto p
	}
	ac = m.Env.PyImport_ImportModuleLevelObject(m, l0, X, j, c, l4)
	a = m.M
	k = ac
p:
	if c == 0 {
		e = k
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		e = k
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		l = e
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
q:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		d = t
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto r
	}
	return 0
k:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	x = l2
t:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, Z)
	a = m.M
	if y != 0 {
		goto u
	}
	z = 6
v:
	if y == -1 {
		goto w
	}
	s = z
x:
	if s == 0 {
		goto y
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto q
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
s:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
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
		goto z
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa != 0 {
		goto A
	}
	F = 0
B:
	q = F
z:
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
y:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto t
	}
	n = b
	goto c
u:
	z = 0
	goto v
w:
	s = 5
	goto x
A:
	F = -1
	goto B
r:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
