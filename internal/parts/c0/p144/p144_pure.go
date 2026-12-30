//go:build !arm64 && !amd64

package p144

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p143"
	"unsafe"
)

func Fn290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn317(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn302(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn426(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn401(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G20
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn531(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G21
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G28
	if c != P {
		goto n
	}
	Q = m.G28
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn540(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn541(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn540(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn944(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn1132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn1145(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn1197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn1233(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn1257(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn1341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn1378(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn1403(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn1610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn1641(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn1667(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn1695(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, c, w, j, g, k, e, b, l, x, y, n, h, z, o, i int32
	var A, B, C, p, q, D, E, F, d, r, s, t, u, f int32
	v = m.G0
	c = v - 16
	m.G0 = c
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(w)
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if g == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
f:
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if b == e {
		f = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = m.G43
	if x != y {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	z = m.G1
	o = c + 8
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	if i != A {
		goto i
	}
	p = 24
j:
	q = *(*int32)(unsafe.Add(a, uint32(h+p)))
	if q == 0 {
		goto c
	}
	D = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, o, -2147483646, 0)
	a = m.M
	d = D
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	if d != 0 {
		goto k
	}
	f = 1
a:
	m.G0 = c + 16
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	F = Fn1631(m, b, c+8, -2147483647)
	a = m.M
	d = F
	goto d
c:
	E = m.Env.PyObject_VectorcallDict(m, h, o, int32(-2147483646), int32(0))
	a = m.M
	d = E
	goto d
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+85)))
	if B&8 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+28))
	p = C
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		f = e
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		f = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = e
	goto a
}
func Fn1862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn1888(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn1912(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn2004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn2032(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn2166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn2190(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn2280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn2383(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn3090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn3117(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn3240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn3252(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn3344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn3355(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn3367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, d, f, p, q, r, s, t, I, J, K, e, L, u, v, w int32
	var k, g, x, l, h, N, O, P, n, y, z, b, o, A, B, i int32
	var Q, R, S, T, U, C, D, j, E, F, G, c int32
	H = m.G0
	d = H - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	c = f
a:
	m.G0 = d + 16
	return c
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	r = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if r == q {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto b
	}
	t = 0
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	K = m.Env.PyDict_GetItemRef(m, s, J, d+4)
	a = m.M
	if K < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	L = m.G5
	if e != L {
		goto i
	}
h:
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w != 0 {
		g = w
		goto e
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto j
	}
	c = 0
	goto a
i:
	l = 0
	h = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if h == l {
		b = l
		goto c
	}
	N = m.G1
	O = m.Env.Py_EnterRecursiveCall(m, N+103436)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn3369(m, P, d+12, -2147483647)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		b = n
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	i = 0
	if b == i {
		c = i
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if R&32 != 0 {
		goto k
	}
	S = m.G1
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+18385)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	c = g
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = k
	g = k
	goto e
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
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
	c = b
	goto a
}
func Fn3395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn3447(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn3627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G20
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn3630(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G21
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G28
	if c != P {
		goto n
	}
	Q = m.G28
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn3628(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn3629(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn3628(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn3719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn3742(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn3791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn3818(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn3844(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn3953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn4003(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn4028(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn4356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn4417(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn4767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn4784(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn4888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn4912(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn4983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn5034(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn5330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn5353(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn5462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn5505(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn5660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G20
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn5663(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G21
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G28
	if c != P {
		goto n
	}
	Q = m.G28
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn5661(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn5662(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn5661(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn5727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn5763(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn5935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn5956(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn6054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn6084(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn6107(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn6224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn6243(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn6290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn6329(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn6561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn6595(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn6716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G20
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn6719(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G21
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G28
	if c != P {
		goto n
	}
	Q = m.G28
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn6717(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn6718(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn6717(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn6789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn6842(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn7187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn7218(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn7242(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn7352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn7383(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn7536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn7565(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn7714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn7749(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn7925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn7967(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn8181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn8206(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn8312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G20
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn8315(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G21
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G28
	if c != P {
		goto n
	}
	Q = m.G28
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn8313(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn8314(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn8313(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn8338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn8360(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn8496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn8514(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn8604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn8636(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn8661(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn8842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn8858(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn8870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, d, f, p, q, r, s, t, I, J, K, e, L, u, v, w int32
	var k, g, x, l, h, N, O, P, n, y, z, b, o, A, B, i int32
	var Q, R, S, T, U, C, D, j, E, F, G, c int32
	H = m.G0
	d = H - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	c = f
a:
	m.G0 = d + 16
	return c
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	r = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if r == q {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto b
	}
	t = 0
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	K = m.Env.PyDict_GetItemRef(m, s, J, d+4)
	a = m.M
	if K < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	L = m.G5
	if e != L {
		goto i
	}
h:
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w != 0 {
		g = w
		goto e
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto j
	}
	c = 0
	goto a
i:
	l = 0
	h = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if h == l {
		b = l
		goto c
	}
	N = m.G1
	O = m.Env.Py_EnterRecursiveCall(m, N+103436)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn8872(m, P, d+12)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		b = n
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	i = 0
	if b == i {
		c = i
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if R&32 != 0 {
		goto k
	}
	S = m.G1
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+18385)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	c = g
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = k
	g = k
	goto e
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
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
	c = b
	goto a
}
func Fn8901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn8972(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn9481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn9496(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn9482(m *base.Module) int32 {
	a := m.M
	var y, b, l, c, f, z, A, B, C, D, n, g, E, F, G, H int32
	var I, o, d, J, K, p, L, N, O, P, q, e, Q, R, S, T int32
	var U, V, r, h, W, X, Y, Z, s, t, u, j, v, k, w, x int32
	var i int32
	var aa, ab int64
	y = m.G0
	b = y - 48
	m.G0 = b
	l = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = l
		goto a
	}
	f = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	n = Fn9490(m, b+28, b+32, B, C, D, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = n
	if n == 0 {
		goto b
	}
	g = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	o = Fn9490(m, b+24, b+32, G, H, I, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = o
	if o == 0 {
		goto b
	}
	d = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	q = Fn9490(m, b+20, b+32, N, O, P, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = q
	if q == 0 {
		goto b
	}
	e = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	r = Fn9490(m, b+16, b+32, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = r
	if r == 0 {
		goto b
	}
	h = m.G1
	ab = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	s = Fn9490(m, b+12, b+32, X, Y, Z, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))) = s
	if s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		i = 0
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	j = 0
	if u == j {
		x = j
		goto c
	}
	i = j
a:
	m.G0 = b + 48
	return i
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = x
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = l
		goto a
	}
	k = -1
	w = v + k
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = k
		goto a
	}
	x = k
	goto c
}
func Fn9555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn9584(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn9609(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn9765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn9782(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn9847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn9863(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn9923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn9943(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn9990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn10030(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn10055(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn10300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn10316(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn10363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn10381(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn10438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn10467(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn10491(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn10625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn10646(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn10670(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn10761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn10807(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn11096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn11127(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn11308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn11341(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn11366(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn11516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn11534(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn11663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn11709(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn11978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn11990(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn12079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn12103(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn12224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn12244(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn12337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn12352(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn12419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn12453(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn12698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn12721(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn12819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn12839(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn12901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn12922(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn12983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn12994(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn13071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn13094(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn13176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn13211(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn13237(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G26
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+77896)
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+69744)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+49744)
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
	T = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+114090, b)
	a = m.M
	j = d
	goto n
}
func Fn13427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn13453(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn13548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn13572(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn13636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn13664(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn13763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn13814(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn14194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn14222(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
func Fn14301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+115232)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn14316(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 19489
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 63607
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 63607
	goto h
m:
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
}
