//go:build !arm64 && !amd64

package p154

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p153"
	"unsafe"
)

func Fn238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn291(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn553(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn627(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn704(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn705(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+106544, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn786(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn1178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn1198(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn1313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn1336(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn1361(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	m.Env.PyErr_SetString(m, F, D+67423)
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
	m.Env.PyErr_SetString(m, J, H+61001)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+47787)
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
	V = m.Env.PyErr_Format(m, U, S+96181, b)
	a = m.M
	j = d
	goto n
}
func Fn1448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn1466(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn1524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn1544(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn1642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn1662(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn1761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn1775(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn1826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn1845(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn1891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn1918(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	m.Env.PyErr_SetString(m, F, D+67423)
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
	m.Env.PyErr_SetString(m, J, H+61001)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+47787)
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
	V = m.Env.PyErr_Format(m, U, S+96181, b)
	a = m.M
	j = d
	goto n
}
func Fn2046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn2074(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn2099(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	m.Env.PyErr_SetString(m, F, D+67423)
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
	m.Env.PyErr_SetString(m, J, H+61001)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+47787)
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
	V = m.Env.PyErr_Format(m, U, S+96181, b)
	a = m.M
	j = d
	goto n
}
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn2268(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn2293(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	m.Env.PyErr_SetString(m, F, D+67423)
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
	m.Env.PyErr_SetString(m, J, H+61001)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+47787)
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
	V = m.Env.PyErr_Format(m, U, S+96181, b)
	a = m.M
	j = d
	goto n
}
func Fn2435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn2454(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn2561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn2591(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn2618(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	m.Env.PyErr_SetString(m, F, D+67423)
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
	m.Env.PyErr_SetString(m, J, H+61001)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+47787)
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
	V = m.Env.PyErr_Format(m, U, S+96181, b)
	a = m.M
	j = d
	goto n
}
func Fn2817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn2840(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn2898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn2924(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn2949(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	m.Env.PyErr_SetString(m, F, D+67423)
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
	m.Env.PyErr_SetString(m, J, H+61001)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+47787)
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
	V = m.Env.PyErr_Format(m, U, S+96181, b)
	a = m.M
	j = d
	goto n
}
func Fn3037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn3059(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn3204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn3229(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn3368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn3394(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn3518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn3549(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn3574(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	m.Env.PyErr_SetString(m, F, D+67423)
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
	m.Env.PyErr_SetString(m, J, H+61001)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+47787)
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
	V = m.Env.PyErr_Format(m, U, S+96181, b)
	a = m.M
	j = d
	goto n
}
func Fn3697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn3716(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn3757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn3805(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn3830(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	m.Env.PyErr_SetString(m, F, D+67423)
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
	m.Env.PyErr_SetString(m, J, H+61001)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+47787)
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
	V = m.Env.PyErr_Format(m, U, S+96181, b)
	a = m.M
	j = d
	goto n
}
func Fn4021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn4044(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn4137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn4159(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn4307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn4334(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn4358(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	m.Env.PyErr_SetString(m, F, D+67423)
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
	m.Env.PyErr_SetString(m, J, H+61001)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+47787)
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
	V = m.Env.PyErr_Format(m, U, S+96181, b)
	a = m.M
	j = d
	goto n
}
func Fn4463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn4489(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn4514(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	m.Env.PyErr_SetString(m, F, D+67423)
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
	m.Env.PyErr_SetString(m, J, H+61001)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+47787)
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
	V = m.Env.PyErr_Format(m, U, S+96181, b)
	a = m.M
	j = d
	goto n
}
func Fn4599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn4648(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn5042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn5067(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn5142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn5159(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn5270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn5293(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn5360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn5376(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn5495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn5508(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn5563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn5596(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn5705(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn5730(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	m.Env.PyErr_SetString(m, F, D+67423)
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
	m.Env.PyErr_SetString(m, J, H+61001)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+47787)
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
	V = m.Env.PyErr_Format(m, U, S+96181, b)
	a = m.M
	j = d
	goto n
}
func Fn5841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn5866(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn5930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn5967(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn6065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn6091(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn6138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn6241(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn6966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn6992(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn7015(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	m.Env.PyErr_SetString(m, F, D+67423)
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
	m.Env.PyErr_SetString(m, J, H+61001)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+47787)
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
	V = m.Env.PyErr_Format(m, U, S+96181, b)
	a = m.M
	j = d
	goto n
}
func Fn7113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn7138(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn7265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn7293(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn7416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn7437(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn7528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn7537(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn7583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn7603(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn7660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn7681(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn7778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn7810(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn8001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn8018(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn8098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn8134(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn8367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn8384(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn8488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn8523(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn8751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn8800(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn9103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn9141(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn9371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn9401(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn9456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn9482(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn9615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn9649(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn9760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn9777(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn9850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn9870(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn9968(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn10210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn10243(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn10393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn10417(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn10429(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+86777)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn10406(m, P, d+12, -2147483647)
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
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+13479)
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
func Fn10476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn10491(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn10533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn10564(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn10623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn10672(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn11013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn11038(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn11056(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.Env.Py_EnterRecursiveCall(m, N+86777)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn11028(m, P, d+12, -2147483647)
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
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+13479)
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
func Fn11108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn11131(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn11149(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.Env.Py_EnterRecursiveCall(m, N+86777)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn11126(m, P, d+12, -2147483647)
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
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+13479)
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
func Fn11182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn11203(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn11230(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+86777)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn11193(m, P, d+12, -2147483647)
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
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+13479)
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
func Fn11276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn11295(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn11327(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+86777)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn11286(m, P, d+12, -2147483647)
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
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+13479)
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
func Fn11365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn11385(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn11452(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+86777)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn11400(m, P, d+12, -2147483647)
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
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+13479)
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
func Fn11506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn11526(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn11538(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+86777)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn11513(m, P, d+12, -2147483647)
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
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+13479)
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
func Fn11582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn11604(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn11616(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+86777)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn11594(m, P, d+12, -2147483647)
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
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+13479)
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
func Fn11680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn11727(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn11883(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[8])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+86777)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn11712(m, P, d+12, -2147483647)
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
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+13479)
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
func Fn12176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn12193(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn12255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn12295(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn12321(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[9])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+86777)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn12278(m, P, d+12, -2147483647)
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
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+13479)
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
func Fn12381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = m.Env.PyImport_AddModuleRef(m, E+97226)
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
	R = Fn12404(m, c, h, Q)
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
	k = G + 14149
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G16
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
	k = J + 58611
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 58611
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
func Fn12422(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[10])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+86777)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn12394(m, P, d+12, -2147483647)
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
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+13479)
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
