//go:build !arm64 && !amd64

package p156

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p155"
	"unsafe"
)

func Fn242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	s = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	t = s
l:
	g = s
	h = t
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = W
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		d = o
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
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
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if u != 0 {
		goto q
	}
	v = 6
r:
	if u == -1 {
		goto s
	}
	w = v
t:
	switch w {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	t = -1
	goto l
p:
	x = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch x + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	y = 0
	f = m.Env.PyUnicode_Substring(m, l0, y, x)
	a = m.M
	if f == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	B = 0
w:
	q = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		g = p
		h = q
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	v = o
	goto r
s:
	w = 5
	goto t
v:
	B = -1
	goto w
}
func Fn261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&2047, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn317(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = m.G1
	g = m.Env.PyUnicode_FromFormat(m, f+110041, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58228
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	v = m.G1
	Fn249(m, v+58221, 388, v+3523)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn403(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn403(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn346(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+58228)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 58228
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+124861, b+32)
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
	goto d
}
func Fn431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	s = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	t = s
l:
	g = s
	h = t
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = W
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		d = o
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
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
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if u != 0 {
		goto q
	}
	v = 6
r:
	if u == -1 {
		goto s
	}
	w = v
t:
	switch w {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	t = -1
	goto l
p:
	x = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch x + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	y = 0
	f = m.Env.PyUnicode_Substring(m, l0, y, x)
	a = m.M
	if f == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	B = 0
w:
	q = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		g = p
		h = q
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	v = o
	goto r
s:
	w = 5
	goto t
v:
	B = -1
	goto w
}
func Fn448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&1023, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, s, H, k, t, I, u, v, b, J, K, L, N, O, i int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, c, U, V, g, F, j int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	h = 1
	if l0 == l1 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G10
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ge(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
b:
	return int32(uint32(j^-1) >> 31)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
a:
	return c
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	T = Fn538(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G26
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto k
	}
	f = int32(uint32(e) >> 3)
l:
	if f == 0 {
		c = h
		goto a
	}
	if f == 1 {
		goto j
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto m
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto n
	}
	if base.F64_ge(d, float64(0)) == 0 {
		goto c
	}
	c = h
	goto a
n:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto o
	}
	v = 1
	if uint32(v) < uint32(u) {
		c = v
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
p:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if b != 0 {
		goto q
	}
	return -1
o:
	if u == 0 {
		goto c
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		c = h
		goto a
	}
	goto p
q:
	J = m.G18
	if b == J {
		goto f
	}
	K = m.G17
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G18
	i = base.B2i32(b == N)
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
r:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = O
	goto s
k:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		j = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		j = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		j = C
		goto b
	}
	f = B
	goto l
i:
	if e&2 != 0 {
		goto t
	}
	F = g
u:
	j = F
	goto b
t:
	F = 0 - g
	goto u
}
func Fn579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 24782
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	v = m.G1
	Fn435(m, v+24739, 302, v+2336)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn573(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn573(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn540(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+24782)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 24782
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+124861, b+32)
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
	goto d
}
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 52312
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn609(m, s+52278, 78, s+1887)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn656(m, B)
	a = m.M
	n = m.G1
	Fn609(m, n+52278, 85, n+1887)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+52312)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 52312
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 56910
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn609(m, s+56876, 87, s+1887)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn656(m, B)
	a = m.M
	n = m.G1
	Fn609(m, n+56876, 94, n+1887)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+56910)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 56910
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 105047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn609(m, s+105031, 106, s+1887)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn656(m, B)
	a = m.M
	n = m.G1
	Fn609(m, n+105031, 109, n+1887)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+105047)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 105047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 95787
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn609(m, s+95771, 111, s+1887)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn656(m, B)
	a = m.M
	n = m.G1
	Fn609(m, n+95771, 114, n+1887)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+95787)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 95787
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 96860
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn609(m, s+96844, 154, s+1887)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn656(m, B)
	a = m.M
	n = m.G1
	Fn609(m, n+96844, 157, n+1887)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+96860)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 96860
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 60216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn609(m, s+60177, 159, s+1887)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn656(m, B)
	a = m.M
	n = m.G1
	Fn609(m, n+60177, 162, n+1887)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+60216)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 60216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 94705
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn609(m, s+94692, 183, s+1887)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn656(m, B)
	a = m.M
	n = m.G1
	Fn609(m, n+94692, 188, n+1887)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+94705)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 94705
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 106320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn609(m, s+106307, 190, s+1887)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn656(m, B)
	a = m.M
	n = m.G1
	Fn609(m, n+106307, 201, n+1887)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+106320)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 106320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 99693
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn609(m, s+99680, 203, s+1887)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn656(m, B)
	a = m.M
	n = m.G1
	Fn609(m, n+99680, 206, n+1887)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+99693)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 99693
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 104222
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn609(m, s+104209, 208, s+1887)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn656(m, B)
	a = m.M
	n = m.G1
	Fn609(m, n+104209, 211, n+1887)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+104222)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 104222
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, v, b, w, j, k, n, x, y, d, g, z, A, B, h, o int32
	var c, e, p, q, r, i, C, D, E, s, t, u, f int32
	var F int64
	_, _ = B, E
	l = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	w = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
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
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 52312
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124861, b)
	a = m.M
a:
	u = m.G1
	Fn609(m, u+52299, 275, u+1887)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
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
c:
	e = m.Env.PyNumber_Positive(m, c)
	a = m.M
	if e != 0 {
		goto i
	}
	p = m.G1
	Fn609(m, p+52299, 278, p+1887)
	a = m.M
i:
	if c == 0 {
		f = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		f = e
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
	goto b
d:
	if l2 != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	c = h
	goto c
e:
	x = m.G1
	y = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, j, x+52312)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y < 0 {
		goto h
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 52312
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125320
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, g+124861, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, v, b, w, j, k, n, x, y, d, g, z, A, B, h, o int32
	var c, e, p, q, r, i, C, D, E, s, t, u, f int32
	var F int64
	_, _ = B, E
	l = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	w = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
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
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 60216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124861, b)
	a = m.M
a:
	u = m.G1
	Fn609(m, u+60203, 285, u+1887)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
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
c:
	e = m.Env.PyNumber_Positive(m, c)
	a = m.M
	if e != 0 {
		goto i
	}
	p = m.G1
	Fn609(m, p+60203, 287, p+1887)
	a = m.M
i:
	if c == 0 {
		f = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		f = e
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
	goto b
d:
	if l2 != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	c = h
	goto c
e:
	x = m.G1
	y = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, j, x+60216)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y < 0 {
		goto h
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 60216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125320
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, g+124861, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 36689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn609(m, s+36672, 301, s+1887)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn656(m, B)
	a = m.M
	n = m.G1
	Fn609(m, n+36672, 305, n+1887)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+36689)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 36689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 36745
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn609(m, s+36728, 307, s+1887)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn656(m, B)
	a = m.M
	n = m.G1
	Fn609(m, n+36728, 314, n+1887)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+36745)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 36745
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87475
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn609(m, s+87458, 337, s+1887)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn656(m, B)
	a = m.M
	n = m.G1
	Fn609(m, n+87458, 340, n+1887)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+87475)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 87475
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87447
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn609(m, s+87430, 407, s+1887)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn656(m, B)
	a = m.M
	n = m.G1
	Fn609(m, n+87430, 410, n+1887)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+87447)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 87447
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, v, b, w, j, k, n, x, y, d, g, z, A, B, h, o int32
	var c, e, p, q, r, i, C, D, E, s, t, u, f int32
	var F int64
	_, _ = B, E
	l = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	w = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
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
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 36689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124861, b)
	a = m.M
a:
	u = m.G1
	Fn609(m, u+36645, 417, u+1887)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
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
c:
	e = m.Env.PyNumber_Positive(m, c)
	a = m.M
	if e != 0 {
		goto i
	}
	p = m.G1
	Fn609(m, p+36645, 420, p+1887)
	a = m.M
i:
	if c == 0 {
		f = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		f = e
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
	goto b
d:
	if l2 != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	c = h
	goto c
e:
	x = m.G1
	y = Fn649(m, l3, l1+l2<<2, b+64, b+76, l2, j, x+36689)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y < 0 {
		goto h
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 36689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125320
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, g+124861, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, b, J, K, L, N, O, h int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, U, V, g, F, i, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G10
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
b:
	return int32(uint32(i) >> 31)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	F = g
j:
	i = F
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	T = Fn866(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G26
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto l
	}
	f = int32(uint32(e) >> 3)
m:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto k
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
n:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto n
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto o
	}
	if base.F64_lt(d, float64(0)) == 0 {
		goto c
	}
	return 1
o:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto p
	}
	v = 1
	if uint32(v) < uint32(u) {
		goto c
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = v
		goto a
	}
q:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto r
	}
	return -1
p:
	if u == 0 {
		return 1
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto q
r:
	J = m.G18
	if b == J {
		goto f
	}
	K = m.G17
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G18
	h = base.B2i32(b == N)
t:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = h
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
s:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = O
	goto t
l:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		i = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		i = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		i = C
		goto b
	}
	f = B
	goto m
i:
	F = 0 - g
	goto j
}
func Fn997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&255, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn1282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, u, b, v, h, i, k, w, l, x, c, e, y, z, A, f int32
	var n, d, B, C, o, p, q, g, D, E, F, r, s, t int32
	var G int64
	_, _ = A, F
	j = 0
	u = m.G0
	b = u - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	v = m.G1
	G = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 50836
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, g+124861, b)
	a = m.M
a:
	t = m.G1
	Fn1228(m, t+50798, 23, t+1388)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	B = m.G9
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn1274(m, C)
	a = m.M
	o = m.G1
	Fn1228(m, o+50798, 24, o+1388)
	a = m.M
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	d = f
	goto c
e:
	w = m.G1
	l = 0
	x = Fn1273(m, l3, l1+l2<<2, b+64, b+76, l2, h, w+50836, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x < l {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 50836
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn1283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, u, b, v, h, i, k, w, l, x, c, e, y, z, A, f int32
	var n, d, B, C, o, p, q, g, D, E, F, r, s, t int32
	var G int64
	_, _ = A, F
	j = 0
	u = m.G0
	b = u - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	v = m.G1
	G = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 44988
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, g+124861, b)
	a = m.M
a:
	t = m.G1
	Fn1228(m, t+44922, 26, t+1388)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	B = m.G9
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn1274(m, C)
	a = m.M
	o = m.G1
	Fn1228(m, o+44922, 27, o+1388)
	a = m.M
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	d = f
	goto c
e:
	w = m.G1
	l = 0
	x = Fn1273(m, l3, l1+l2<<2, b+64, b+76, l2, h, w+44988, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x < l {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 44988
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn1388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, T, y, z, p, A, U, B int32
	var C, q, D, E, F, r, G, V, H, I, J, s, W, t, g, K int32
	var d, L, u, N, j, O, k, l, n, P, Q, e, R, S int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 8)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	y = T
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	B = U
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&256 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	H = V
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	W = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = W<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = n
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[12])))
	if d != 0 {
		goto m
	}
	N = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[13])))
	if l4 != 0 {
		goto o
	}
	O = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&15, h, int32(0), int32(uint32(c)>>12)&1023, N, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>22)&511, O, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	N = d
	goto n
o:
	O = l4
	goto p
}
func Fn1492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 6)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[14])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>(uint(L)%32))&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&2047, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn2089(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, w, g, x, i, j, y, z, h, k, A, B, C, D, c, l int32
	var E, n, F, o, G, H, I, e, J, p, K, q, L, N, d, O int32
	var P, Q, R, f, r, s, t, u, v int32
	b = m.Env.PyTuple_New(m, int32(8))
	a = m.M
	if b == 0 {
		goto a
	}
	w = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g {
		j = g
		goto f
	}
	x = m.G5
	i = g + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	j = i
f:
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = *(*int32)(unsafe.Add(a, uint32(z)+8))
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k {
		c = j
		l = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = k + 1
	A = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c = B
	l = D
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if c < 1073741824 {
		goto h
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
i:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
c:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	I = m.G18
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	if e < 1073741824 {
		goto j
	}
	J = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
k:
	K = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
d:
	N = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto b
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16])))
	Q = m.G5
	R = m.Env.PyDict_SetItem(m, d, P, Q)
	a = m.M
	if R < 0 {
		goto b
	}
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	return f
a:
	v = m.G1
	Fn2093(m, v+95368, 349, v+4405)
	a = m.M
	return 0
l:
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = c + 2
	if 1073741821 < c {
		goto c
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = c + 3
	goto c
h:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(n))) = c + 1
	if c != 1073741823 {
		goto l
	}
	goto i
m:
	q = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(q))) = e + 2
	if 1073741821 < e {
		goto d
	}
	L = m.G18
	*(*int32)(unsafe.Add(a, uint32(L))) = e + 3
	goto d
j:
	p = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = e + 1
	if e != 1073741823 {
		goto m
	}
	goto k
b:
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
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn2091(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, w, g, x, i, j, y, z, h, k, A, B, C, D, c, l int32
	var E, n, F, o, G, H, I, e, J, p, K, q, L, N, d, O int32
	var P, Q, R, f, r, s, t, u, v int32
	b = m.Env.PyTuple_New(m, int32(8))
	a = m.M
	if b == 0 {
		goto a
	}
	w = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g {
		j = g
		goto f
	}
	x = m.G5
	i = g + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	j = i
f:
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = *(*int32)(unsafe.Add(a, uint32(z)+8))
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k {
		c = j
		l = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = k + 1
	A = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c = B
	l = D
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if c < 1073741824 {
		goto h
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
i:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
c:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	I = m.G18
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	if e < 1073741824 {
		goto j
	}
	J = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
k:
	K = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
d:
	N = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto b
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16])))
	Q = m.G5
	R = m.Env.PyDict_SetItem(m, d, P, Q)
	a = m.M
	if R < 0 {
		goto b
	}
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	return f
a:
	v = m.G1
	Fn2093(m, v+95368, 503, v+4405)
	a = m.M
	return 0
l:
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = c + 2
	if 1073741821 < c {
		goto c
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = c + 3
	goto c
h:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(n))) = c + 1
	if c != 1073741823 {
		goto l
	}
	goto i
m:
	q = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(q))) = e + 2
	if 1073741821 < e {
		goto d
	}
	L = m.G18
	*(*int32)(unsafe.Add(a, uint32(L))) = e + 3
	goto d
j:
	p = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = e + 1
	if e != 1073741823 {
		goto m
	}
	goto k
b:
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
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn2094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 6)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[17])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[18])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&15, int32(uint32(c)>>4)&L, int32(uint32(c)>>5)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&1023, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn2318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[20])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&127, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn2452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[21])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[22])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&1023, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn2633(m *base.Module) int32 {
	a := m.M
	var x, b, l, c, d, y, z, A, B, C, D, E, n, e, F, G int32
	var H, I, J, o, f, K, L, N, O, P, p, g, Q, R, S, T int32
	var U, q, h, V, W, X, Y, Z, r, s, t, j, u, k, v, w int32
	var i int32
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
	d = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	n = Fn2646(m, b+16, b+20, C, D, E, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = n
	if n == 0 {
		goto b
	}
	e = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	o = Fn2646(m, b+12, b+20, H, I, J, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = o
	if o == 0 {
		goto b
	}
	f = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	p = Fn2646(m, b+8, b+20, N, O, P, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))) = p
	if p == 0 {
		goto b
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	q = Fn2646(m, b+4, b+20, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))) = q
	if q == 0 {
		goto b
	}
	h = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	r = Fn2646(m, b, b+20, X, Y, Z, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))) = r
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
func Fn2725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, V, y, z, p, A, W, B int32
	var C, q, D, E, F, r, G, X, H, I, J, s, Y, t, g, K int32
	var d, L, N, O, u, P, j, Q, k, l, n, R, S, e, T, U int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 4)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	y = V
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	B = W
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&16 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	H = X
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = Y<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		e = n
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = 1
	O = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[45])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>9)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&127, Q, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	P = d
	goto n
o:
	Q = l4
	goto p
}
func Fn2819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 41326
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+124861, b)
	a = m.M
a:
	w = m.G1
	Fn2724(m, w+41299, 30, w+1481)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn2820(m, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn2820(m, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn2813(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+41326, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 41326
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+124861, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn3100(m *base.Module) int32 {
	a := m.M
	var f, d, i, w, P, o, p, q, r, b, x, y, z, A, B, C int32
	var s, Q, t, g, D, e, u, E, v, F, j, G, k, l, n, H int32
	var I, c, J, K, h, R, L, N, O int32
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		return -1
	}
	d = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	b = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if b != 0 {
		goto e
	}
	h = 0
b:
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[56]))) = h
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if h != 0 {
		goto f
	}
	O = -1
g:
	return O
e:
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	B = m.Env.PyDict_SetDefault(m, f, b, b)
	a = m.M
	if B != 0 {
		goto l
	}
	c = 0
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		h = c
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = c
	goto b
l:
	C = 0
	if i == C {
		e = C
		goto c
	}
	s = 0
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	t = Q<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		c = s
		goto a
	}
	D = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if D != 0 {
		goto m
	}
	l = g
	n = 0
n:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		c = n
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = n
	goto a
c:
	u = 0
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
	if e != 0 {
		goto o
	}
	F = v
p:
	j = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[55])))
	if i != 0 {
		goto q
	}
	G = v
r:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, int32(2), u, u, int32(4), u, int32(3), F, j, j, B, j, j, P, w, w, int32(17), G, v)
	a = m.M
	if k == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
s:
	if e == 0 {
		c = k
		goto a
	}
	l = e
	n = k
	goto n
m:
	if t == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, D, int32(0), t)
	e = g
	goto c
o:
	F = e
	goto p
q:
	G = i
	goto r
f:
	O = 0
	goto g
}
func Fn3200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[57])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[58])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&L, int32(uint32(c)>>4)&1, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&511, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn3363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, l, y, z, d, g, A, B, C, h int32
	var p, c, e, q, r, s, i, D, E, F, t, u, v, f int32
	var G int64
	_, _ = C, F
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	G = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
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
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 56872
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, i+124861, b)
	a = m.M
a:
	v = m.G1
	Fn3199(m, v+56863, 120, v+2677)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	e = m.Env.PyNumber_Negative(m, c)
	a = m.M
	if e != 0 {
		goto i
	}
	q = m.G1
	Fn3199(m, q+56863, 122, q+2677)
	a = m.M
i:
	if c == 0 {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		f = e
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
	goto b
d:
	if l2 != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	c = h
	goto c
e:
	l = 0
	y = m.G1
	z = Fn3314(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, y+56872, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < l {
		goto h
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 56872
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, g+124861, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn3366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, l, y, z, d, g, A, B, C, h int32
	var p, c, e, q, r, s, i, D, E, F, t, u, v, f int32
	var G int64
	_, _ = C, F
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	G = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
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
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 18947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, i+124861, b)
	a = m.M
a:
	v = m.G1
	Fn3199(m, v+18938, 128, v+2677)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	e = m.Env.PyNumber_Positive(m, c)
	a = m.M
	if e != 0 {
		goto i
	}
	q = m.G1
	Fn3199(m, q+18938, 130, q+2677)
	a = m.M
i:
	if c == 0 {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		f = e
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
	goto b
d:
	if l2 != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	c = h
	goto c
e:
	l = 0
	y = m.G1
	z = Fn3314(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, y+18947, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < l {
		goto h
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 18947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, g+124861, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn3593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, b, J, K, L, N, O, h int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, U, V, g, F, i, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G10
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
b:
	return int32(uint32(i) >> 31)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	F = g
j:
	i = F
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	T = Fn3592(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G26
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto l
	}
	f = int32(uint32(e) >> 3)
m:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto k
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
n:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto n
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto o
	}
	if base.F64_lt(d, float64(0)) == 0 {
		goto c
	}
	return 1
o:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto p
	}
	v = 1
	if uint32(v) < uint32(u) {
		goto c
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = v
		goto a
	}
q:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto r
	}
	return -1
p:
	if u == 0 {
		return 1
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto q
r:
	J = m.G18
	if b == J {
		goto f
	}
	K = m.G17
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G18
	h = base.B2i32(b == N)
t:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = h
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
s:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = O
	goto t
l:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		i = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		i = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		i = C
		goto b
	}
	f = B
	goto m
i:
	F = 0 - g
	goto j
}
func Fn3795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[60])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[61])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&511, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn3937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[62])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[63])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&511, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn4048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, v, b, w, h, i, n, j, x, y, c, e, z, A, B, f int32
	var o, d, C, D, k, p, q, r, g, E, F, G, s, t, u int32
	var H int64
	_, _ = B, G
	l = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	w = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == l {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 41254
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	u = m.G1
	Fn3936(m, u+41226, 92, u+2454)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
	goto a
c:
	C = m.G44
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = 0
	Fn3969(m, D, k, k)
	a = m.M
	p = m.G1
	Fn3936(m, p+41226, 98, p+2454)
	a = m.M
	if d == k {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	d = f
	goto c
e:
	j = 0
	x = m.G1
	y = Fn4020(m, l3, l1+l2<<2, b+64, j, b+76, l2, h, x+41254, j)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y < j {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 41254
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn4050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, v, b, w, h, i, n, j, x, y, c, e, z, A, B, f int32
	var o, d, C, D, k, p, q, r, g, E, F, G, s, t, u int32
	var H int64
	_, _ = B, G
	l = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	w = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == l {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 104316
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	u = m.G1
	Fn3936(m, u+104288, 108, u+2454)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
	goto a
c:
	C = m.G44
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = 0
	Fn3969(m, D, k, k)
	a = m.M
	p = m.G1
	Fn3936(m, p+104288, 111, p+2454)
	a = m.M
	if d == k {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	d = f
	goto c
e:
	j = 0
	x = m.G1
	y = Fn4020(m, l3, l1+l2<<2, b+64, j, b+76, l2, h, x+104316, j)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y < j {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 104316
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn4082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, v, b, w, h, i, n, j, x, y, c, e, z, A, B, f int32
	var o, d, C, D, k, p, q, r, g, E, F, G, s, t, u int32
	var H int64
	_, _ = B, G
	l = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	w = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == l {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 46940
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	u = m.G1
	Fn3936(m, u+46894, 284, u+2454)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
	goto a
c:
	C = m.G44
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = 0
	Fn3969(m, D, k, k)
	a = m.M
	p = m.G1
	Fn3936(m, p+46894, 291, p+2454)
	a = m.M
	if d == k {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	d = f
	goto c
e:
	j = 0
	x = m.G1
	y = Fn4020(m, l3, l1+l2<<2, b+64, j, b+76, l2, h, x+46940, j)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y < j {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 46940
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn4083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, v, b, w, h, i, n, j, x, y, c, e, z, A, B, f int32
	var o, d, C, D, k, p, q, r, g, E, F, G, s, t, u int32
	var H int64
	_, _ = B, G
	l = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	w = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == l {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 100469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	u = m.G1
	Fn3936(m, u+100441, 293, u+2454)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
	goto a
c:
	C = m.G44
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = 0
	Fn3969(m, D, k, k)
	a = m.M
	p = m.G1
	Fn3936(m, p+100441, 299, p+2454)
	a = m.M
	if d == k {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	d = f
	goto c
e:
	j = 0
	x = m.G1
	y = Fn4020(m, l3, l1+l2<<2, b+64, j, b+76, l2, h, x+100469, j)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y < j {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 100469
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn4086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, v, b, w, h, i, n, j, x, y, c, e, z, A, B, f int32
	var o, d, C, D, k, p, q, r, g, E, F, G, s, t, u int32
	var H int64
	_, _ = B, G
	l = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	w = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == l {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 39434
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	u = m.G1
	Fn3936(m, u+39385, 318, u+2454)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
	goto a
c:
	C = m.G44
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = 0
	Fn3969(m, D, k, k)
	a = m.M
	p = m.G1
	Fn3936(m, p+39385, 325, p+2454)
	a = m.M
	if d == k {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	d = f
	goto c
e:
	j = 0
	x = m.G1
	y = Fn4020(m, l3, l1+l2<<2, b+64, j, b+76, l2, h, x+39434, j)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y < j {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 39434
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn4094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, v, b, w, h, i, n, j, x, y, c, e, z, A, B, f int32
	var o, d, C, D, k, p, q, r, g, E, F, G, s, t, u int32
	var H int64
	_, _ = B, G
	l = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	w = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == l {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 52763
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	u = m.G1
	Fn3936(m, u+52713, 374, u+2454)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
	goto a
c:
	C = m.G44
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = 0
	Fn3969(m, D, k, k)
	a = m.M
	p = m.G1
	Fn3936(m, p+52713, 379, p+2454)
	a = m.M
	if d == k {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	d = f
	goto c
e:
	j = 0
	x = m.G1
	y = Fn4020(m, l3, l1+l2<<2, b+64, j, b+76, l2, h, x+52763, j)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y < j {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 52763
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn4098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, v, b, w, h, i, n, j, x, y, c, e, z, A, B, f int32
	var o, d, C, D, k, p, q, r, g, E, F, G, s, t, u int32
	var H int64
	_, _ = B, G
	l = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	w = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == l {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 39543
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	u = m.G1
	Fn3936(m, u+39496, 416, u+2454)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
	goto a
c:
	C = m.G44
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = 0
	Fn3969(m, D, k, k)
	a = m.M
	p = m.G1
	Fn3936(m, p+39496, 421, p+2454)
	a = m.M
	if d == k {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	d = f
	goto c
e:
	j = 0
	x = m.G1
	y = Fn4020(m, l3, l1+l2<<2, b+64, j, b+76, l2, h, x+39543, j)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y < j {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 39543
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn4448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, w, h, b, f, x, i, p, y, U, z, A, q, B, V, C int32
	var D, r, E, F, G, s, H, W, I, J, K, t, X, u, g, L int32
	var d, j, N, v, O, k, P, l, n, o, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(uint32(c) >> 3)
	h = w & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		E = 0
		goto e
	}
	f = l1
	x = 0
	i = b + 20
f:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		z = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	z = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = z
	A = f + 4
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		C = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	C = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	D = 8
	r = x + 2
	if w&14 != r {
		f = f + D
		x = r
		i = i + D
		goto f
	}
	if c&8 == 0 {
		goto c
	}
	E = r
e:
	F = E << 2
	G = l1 + F
	s = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		I = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	I = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+F))) = I
c:
	J = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if J != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	K = 0
	if l4 == K {
		d = K
		goto b
	}
	t = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		e = t
		goto a
	}
	L = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if L != 0 {
		goto k
	}
	n = g
	o = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		e = o
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = o
	goto a
b:
	j = 1
	N = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[65])))
	if d != 0 {
		goto m
	}
	O = v
n:
	k = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[66])))
	if l4 != 0 {
		goto o
	}
	P = v
p:
	l = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&j, int32(uint32(c)>>(uint(j)%32))&j, int32(uint32(c)>>2)&j, h, int32(0), int32(uint32(c)>>7)&1023, O, k, k, J, k, k, l2, l3, l3, int32(uint32(c)>>17)&511, P, v)
	a = m.M
	if l == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l)+120)) = 0
q:
	if d == 0 {
		e = l
		goto a
	}
	n = d
	o = l
	goto l
k:
	if u == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, L, int32(0), u)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn4519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[67])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[68])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&511, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn4619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, c, F, l, n, G, g, o, H, p, q, h, r, I, J int32
	var K, L, e, j, s, t, N, O, P, Q, f, k, u, v, R, w int32
	var x, y, S, i, z, T, U, V, A, B, W, C, D, X, Y, b int32
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G14
	if c != F {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = l1>>31&l + l1
	if uint32(l) <= uint32(n) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(G+n<<2)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	Y = Fn4622(m, l0, l1)
	a = m.M
	b = Y
	goto a
f:
	H = m.G13
	if c != H {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = l1>>31&p + l1
	if uint32(p) <= uint32(q) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+q<<2+16)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	b = h
	goto a
g:
	I = m.G16
	if c != I {
		goto h
	}
	J = m.G16
	K = *(*int32)(unsafe.Add(a, uint32(J)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto i
	}
	b = 0
	goto a
h:
	N = m.G35
	if c != N {
		goto j
	}
	O = m.G35
	P = *(*int32)(unsafe.Add(a, uint32(O)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto k
	}
	b = 0
	goto a
i:
	j = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		b = j
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
j:
	R = *(*int32)(unsafe.Add(a, uint32(c)+84))
	w = R & 96
	if w == 32 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto c
	}
	S = Fn4620(m, l0, y, l1)
	a = m.M
	b = S
	goto a
k:
	k = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		b = k
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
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
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z == 0 {
		goto d
	}
	if -1 < l1 {
		A = l1
		B = z
		goto e
	}
	T = Fn4621(m, l0, i, d+12)
	a = m.M
	if T != -1 {
		goto l
	}
	b = 0
	goto a
d:
	if w != 32 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto b
	}
	X = Fn4620(m, l0, D, l1)
	a = m.M
	b = X
	goto a
e:
	W = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, A)
	a = m.M
	b = W
	goto a
l:
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = V
	B = U
	goto e
}
func Fn4810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, w, h, b, f, x, i, o, y, U, z, A, p, B, V, C int32
	var D, q, E, F, G, r, H, W, I, J, K, s, X, t, g, L int32
	var d, u, N, v, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(uint32(c) >> 5)
	h = w & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		E = 0
		goto e
	}
	f = l1
	x = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		z = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	z = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = z
	A = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		C = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	C = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	D = 8
	q = x + 2
	if w&14 != q {
		f = f + D
		x = q
		i = i + D
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	E = q
e:
	F = E << 2
	G = l1 + F
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		I = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	I = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+F))) = I
c:
	J = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if J != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	K = 0
	if l4 == K {
		d = K
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	L = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if L != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	u = 3
	N = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[69])))
	if d != 0 {
		goto m
	}
	O = v
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[70])))
	if l4 != 0 {
		goto o
	}
	P = v
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&u, int32(uint32(c)>>2)&1, int32(uint32(c)>>(uint(u)%32))&u, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, J, j, j, l2, l3, l3, int32(uint32(c)>>19)&127, P, v)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, L, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn4891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, w, h, b, f, x, i, o, y, U, z, A, p, B, V, C int32
	var D, q, E, F, G, r, H, W, I, J, K, s, X, t, g, L int32
	var d, u, N, v, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(uint32(c) >> 5)
	h = w & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		E = 0
		goto e
	}
	f = l1
	x = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		z = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	z = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = z
	A = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		C = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	C = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	D = 8
	q = x + 2
	if w&14 != q {
		f = f + D
		x = q
		i = i + D
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	E = q
e:
	F = E << 2
	G = l1 + F
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		I = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	I = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+F))) = I
c:
	J = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if J != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	K = 0
	if l4 == K {
		d = K
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	L = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if L != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	u = 3
	N = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71])))
	if d != 0 {
		goto m
	}
	O = v
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[72])))
	if l4 != 0 {
		goto o
	}
	P = v
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&u, int32(uint32(c)>>2)&1, int32(uint32(c)>>(uint(u)%32))&u, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, J, j, j, l2, l3, l3, int32(uint32(c)>>19)&255, P, v)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, L, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn4980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, u, o, L, b, d, v, w, N, i, j, p, e, c, q, x int32
	var O, y, z, r, P, f, g, s, A, Q, B, C, R, D, k, h int32
	var l, t, E, S, F, G, T, H, U, V, W, I, J, n int32
	K = m.G1
	u = 4
	if l2 < u {
		goto h
	}
	o = u
i:
	L = *(*int32)(unsafe.Add(a, uint32(K+355552+o<<2)))
	b = m.Env.PyUnicode_New(m, l1, L)
	a = m.M
	if b == 0 {
		goto b
	}
	d = o >> 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v&32 == 0 {
		goto j
	}
	if v&64 != 0 {
		goto k
	}
	w = 28
l:
	i = b + w
m:
	j = int32(base.Ui32(int32(2147483647)) >> (uint(d) % 32))
	if j < l1 {
		goto a
	}
	p = int32(1) << (uint(d) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto c
	}
	if j < c {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q&32 == 0 {
		goto n
	}
	if q&64 != 0 {
		goto o
	}
	x = 28
p:
	y = e + x
q:
	if int32(uint32(q)>>2)&7 != p {
		goto r
	}
	z = c << (uint(d) % 32)
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, i, y, z)
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		k = c
		goto g
	}
	if j-g < c {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s&32 == 0 {
		goto s
	}
	if s&64 != 0 {
		goto t
	}
	A = 28
u:
	B = f + A
v:
	if int32(uint32(s)>>2)&7 == p {
		goto w
	}
	C = 0
	R = m.Env.PyUnicode_CopyCharacters(m, b, c, f, C, g)
	a = m.M
	if C <= R {
		goto d
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	n = 0
f:
	return n
h:
	o = l2
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = N
	goto m
k:
	w = 20
	goto l
a:
	U = m.G1
	V = m.G34
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+55380)
	a = m.M
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(e)+28))
	y = O
	goto q
o:
	x = 20
	goto p
r:
	r = 0
	P = m.Env.PyUnicode_CopyCharacters(m, b, r, e, r, c)
	a = m.M
	if P < r {
		goto e
	}
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 0 {
		n = b
		goto f
	}
	if j-l < k {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t&32 == 0 {
		goto x
	}
	if t&64 != 0 {
		goto y
	}
	E = 28
z:
	F = h + E
A:
	if int32(uint32(t)>>2)&7 == p {
		goto B
	}
	G = 0
	T = m.Env.PyUnicode_CopyCharacters(m, b, k, h, G, l)
	a = m.M
	if T < G {
		goto e
	}
	n = b
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	B = Q
	goto v
t:
	A = 20
	goto u
d:
	k = g + c
	goto g
w:
	D = g << (uint(d) % 32)
	if D == 0 {
		goto d
	}
	base.MemoryCopy(m, int32(int64(i)+int64(c<<(uint(d)%32))), B, D)
	goto d
x:
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	F = S
	goto A
y:
	E = 20
	goto z
B:
	H = l << (uint(d) % 32)
	if H == 0 {
		n = b
		goto f
	}
	base.MemoryCopy(m, int32(int64(i)+int64(k<<(uint(d)%32))), F, H)
	return b
}
func Fn5144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 18913
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	v = m.G1
	Fn5020(m, v+18868, 327, v+1555)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn5141(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn5141(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn5123(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+18913)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 18913
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+124861, b+32)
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
	goto d
}
func Fn5369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 63711
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	v = m.G1
	Fn5316(m, v+63675, 62, v+3034)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn5370(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn5370(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn5357(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+63711)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 63711
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+124861, b+32)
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
	goto d
}
func Fn5411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, Y, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 7)
	h = v & 63
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&62 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&128 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = 7
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[75])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[76])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>13)&1023, O, j, j, I, j, j, l2, l3, l3, Y&1023, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn5546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, s, H, k, t, I, u, v, b, J, K, L, N, O, i int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, c, U, V, g, F, j int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	h = 1
	if l0 == l1 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G10
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_le(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
b:
	return base.B2i32(j < 1)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
a:
	return c
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	T = Fn5547(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G26
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto k
	}
	f = int32(uint32(e) >> 3)
l:
	if f == 0 {
		c = h
		goto a
	}
	if f == 1 {
		goto j
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto m
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto n
	}
	if base.F64_le(d, float64(0)) == 0 {
		goto c
	}
	c = h
	goto a
n:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto o
	}
	v = 1
	if uint32(v) < uint32(u) {
		goto c
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = v
		goto a
	}
p:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if b != 0 {
		goto q
	}
	return -1
o:
	if u == 0 {
		c = h
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto p
q:
	J = m.G18
	if b == J {
		goto f
	}
	K = m.G17
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G18
	i = base.B2i32(b == N)
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
r:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = O
	goto s
k:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		j = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		j = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		j = C
		goto b
	}
	f = B
	goto l
i:
	if e&2 != 0 {
		goto t
	}
	F = g
u:
	j = F
	goto b
t:
	F = 0 - g
	goto u
}
func Fn5701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, Y, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 63
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&62 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[77])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[78])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>11)&1023, O, j, j, I, j, j, l2, l3, l3, Y&4095, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn5848(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, G, j, k, c, l, n, H, o, p, d, q, r, I int32
	var s, t, e, u, v, J, w, x, f, y, z, K, A, B, g, C int32
	var D, L, E, F int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		G = m.G5
		*(*int32)(unsafe.Add(a, uint32(G))) = i + 1
	}
	if b == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
	} else {
		H = m.G5
		*(*int32)(unsafe.Add(a, uint32(H))) = n + 1
	}
	if c == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
	} else {
		I = m.G5
		*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
	} else {
		J = m.G5
		*(*int32)(unsafe.Add(a, uint32(J))) = v + 1
	}
	if e == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
	} else {
		K = m.G5
		*(*int32)(unsafe.Add(a, uint32(K))) = z + 1
	}
	if f == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
	} else {
		L = m.G5
		*(*int32)(unsafe.Add(a, uint32(L))) = D + 1
	}
	if g == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, h, I, i, j, o, b, t, c, u, J, K, L, v, p, w int32
	var x, N, O, q, y, k, z, A, P, d, Q, r, R, s, B, C int32
	var l, D, E, e, f, g, S, F, n, G int32
	_ = L
	H = m.G0
	h = H - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if I != 0 {
		G = 0
		goto e
	}
	i = 0
	if l2 == i {
		e = i
		f = i
		g = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 0
	b = m.Env.PyList_New(m, o)
	a = m.M
	if b != 0 {
		goto f
	}
	t = 0
	e = t
	f = o
	g = t
a:
	Fn5650(m, e)
	a = m.M
	Fn5650(m, g)
	a = m.M
	Fn5650(m, f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if S == 0 {
		goto g
	}
	F = m.G1
	Fn6048(m)
	a = m.M
	Fn5700(m, F+35888, 1572, F+3818)
	a = m.M
g:
	n = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5713(m, l0)
	a = m.M
	G = n
e:
	m.G0 = h + 16
	return G
f:
	c = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if c == 0 {
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = u + 117444
		J = m.G41
		K = *(*int32)(unsafe.Add(a, uint32(J)))
		L = m.Env.PyErr_Format(m, K, u+9038, h)
		a = m.M
		e = b
		f = o
		g = 0
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
h:
	p = 0
	w = -1
i:
	x = w + 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N <= x {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(O+p)))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	if k == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d = m.Env.PyObject_Repr(m, P)
	a = m.M
	if d != 0 {
		goto l
	}
	e = b
	f = 0
	g = c
	goto a
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		n = b
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		n = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = b
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q <= r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(R+r<<2))) = d
	l = 0
d:
	if l != 0 {
		e = b
		f = d
		g = c
		goto a
	}
	p = p + 4
	w = x
	goto i
m:
	s = m.Env.PyList_Append(m, b, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		l = s
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		l = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = s
	goto d
}
func Fn6121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 42327
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	v = m.G1
	Fn5700(m, v+42257, 2357, v+3818)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn6120(m, l0, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn6120(m, l0, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn5903(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+42327)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 42327
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+124861, b+32)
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
	goto d
}
func Fn6501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 49895
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	v = m.G1
	Fn6399(m, v+49771, 133, v+2793)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn6500(m, l0, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn6500(m, l0, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn6483(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+49895)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 49895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+124861, b+32)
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
	goto d
}
func Fn6508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 49895
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	v = m.G1
	Fn6399(m, v+49846, 174, v+2793)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn6507(m, l0, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn6507(m, l0, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn6483(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+49895)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 49895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+124861, b+32)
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
	goto d
}
func Fn6515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 49895
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	v = m.G1
	Fn6399(m, v+49699, 217, v+2793)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn6514(m, l0, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn6514(m, l0, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn6483(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+49895)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 49895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+124861, b+32)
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
	goto d
}
func Fn6547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, V, y, z, p, A, W, B int32
	var C, q, D, E, F, r, G, X, H, I, J, s, Y, t, g, K int32
	var d, Z, L, N, O, u, P, j, Q, k, l, n, R, S, e, T int32
	var U int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 8)
	h = v & 63
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	y = V
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	B = W
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&62 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&256 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	H = X
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = Y<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		e = n
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = 7
	N = 3
	O = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[81])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[82])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>(uint(N)%32))&N, int32(uint32(c)>>5)&L, h, int32(0), int32(uint32(c)>>14)&1023, P, j, j, I, j, j, l2, l3, l3, Z&1023, Q, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	P = d
	goto n
o:
	Q = l4
	goto p
}
func Fn7158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, u, o, L, b, d, v, w, N, i, j, p, e, c, q, x int32
	var O, y, z, r, P, f, g, s, A, Q, B, C, R, D, k, h int32
	var l, t, E, S, F, G, T, H, U, V, W, I, J, n int32
	K = m.G1
	u = 4
	if l2 < u {
		goto h
	}
	o = u
i:
	L = *(*int32)(unsafe.Add(a, uint32(K+477168+o<<2)))
	b = m.Env.PyUnicode_New(m, l1, L)
	a = m.M
	if b == 0 {
		goto b
	}
	d = o >> 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v&32 == 0 {
		goto j
	}
	if v&64 != 0 {
		goto k
	}
	w = 28
l:
	i = b + w
m:
	j = int32(base.Ui32(int32(2147483647)) >> (uint(d) % 32))
	if j < l1 {
		goto a
	}
	p = int32(1) << (uint(d) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto c
	}
	if j < c {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q&32 == 0 {
		goto n
	}
	if q&64 != 0 {
		goto o
	}
	x = 28
p:
	y = e + x
q:
	if int32(uint32(q)>>2)&7 != p {
		goto r
	}
	z = c << (uint(d) % 32)
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, i, y, z)
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		k = c
		goto g
	}
	if j-g < c {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s&32 == 0 {
		goto s
	}
	if s&64 != 0 {
		goto t
	}
	A = 28
u:
	B = f + A
v:
	if int32(uint32(s)>>2)&7 == p {
		goto w
	}
	C = 0
	R = m.Env.PyUnicode_CopyCharacters(m, b, c, f, C, g)
	a = m.M
	if C <= R {
		goto d
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	n = 0
f:
	return n
h:
	o = l2
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = N
	goto m
k:
	w = 20
	goto l
a:
	U = m.G1
	V = m.G34
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+55380)
	a = m.M
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(e)+28))
	y = O
	goto q
o:
	x = 20
	goto p
r:
	r = 0
	P = m.Env.PyUnicode_CopyCharacters(m, b, r, e, r, c)
	a = m.M
	if P < r {
		goto e
	}
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 0 {
		n = b
		goto f
	}
	if j-l < k {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t&32 == 0 {
		goto x
	}
	if t&64 != 0 {
		goto y
	}
	E = 28
z:
	F = h + E
A:
	if int32(uint32(t)>>2)&7 == p {
		goto B
	}
	G = 0
	T = m.Env.PyUnicode_CopyCharacters(m, b, k, h, G, l)
	a = m.M
	if T < G {
		goto e
	}
	n = b
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	B = Q
	goto v
t:
	A = 20
	goto u
d:
	k = g + c
	goto g
w:
	D = g << (uint(d) % 32)
	if D == 0 {
		goto d
	}
	base.MemoryCopy(m, int32(int64(i)+int64(c<<(uint(d)%32))), B, D)
	goto d
x:
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	F = S
	goto A
y:
	E = 20
	goto z
B:
	H = l << (uint(d) % 32)
	if H == 0 {
		n = b
		goto f
	}
	base.MemoryCopy(m, int32(int64(i)+int64(k<<(uint(d)%32))), F, H)
	return b
}
func Fn7182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 7)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&128 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 7
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[83])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[84])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>12)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>22)&255, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn7354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 6)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[85])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[86])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>(uint(L)%32))&L, int32(uint32(c)>>5)&1, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&511, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn7668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[87])))
	if l3 != 0 {
		goto j
	}
	o = l0
k:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto l
	}
	u = 0
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S != 0 {
		goto m
	}
	v = u
n:
	g = u
	h = v
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	s = 0
	j = m.Env.PyFrozenDict_New(m, s)
	a = m.M
	if j == s {
		n = d
		goto b
	}
	if l1 == 0 {
		c = s
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	c = k
f:
	if d != 0 {
		l = d
		goto o
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, R, j, c, l4)
	a = m.M
	l = W
o:
	if c == 0 {
		e = l
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		e = l
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		n = e
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		d = p
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		d = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = p
	goto e
a:
	return i
g:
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
	i = 0
	goto a
l:
	if l1 == 0 {
		goto r
	}
	if l2 == 0 {
		i = b
		goto a
	}
	p = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = m.Env.PyObject_HasAttrWithError(m, b, T)
	a = m.M
	if w != 0 {
		goto s
	}
	x = 6
t:
	if w == -1 {
		goto u
	}
	y = x
v:
	switch y {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto p
	case 5:
		goto g
	case 6:
		goto q
	}
j:
	o = l3
	goto k
m:
	v = -1
	goto n
r:
	z = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch z + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	A = 0
	f = m.Env.PyUnicode_Substring(m, o, A, z)
	a = m.M
	if f == A {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	q = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if q != 0 {
		r = 1
		goto w
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U != 0 {
		goto x
	}
	D = 0
y:
	r = D
w:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		g = q
		h = r
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		g = q
		h = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	h = r
	goto d
s:
	x = p
	goto t
u:
	y = 5
	goto v
x:
	D = -1
	goto y
}
func Fn7878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64705
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn7832(m, s+64656, 116, s+1809)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn7873(m, B)
	a = m.M
	n = m.G1
	Fn7832(m, n+64656, 119, n+1809)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn7879(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+64705)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 64705
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn7884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 68593
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+124861, b)
	a = m.M
a:
	s = m.G1
	Fn7832(m, s+68544, 121, s+1809)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	A = m.G44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn7873(m, B)
	a = m.M
	n = m.G1
	Fn7832(m, n+68544, 123, n+1809)
	a = m.M
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn7879(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+68593)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 68593
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn8066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, h, I, i, j, o, b, t, c, u, J, K, L, v, p, w int32
	var x, N, O, q, y, k, z, A, P, Q, R, d, S, r, T, s int32
	var B, C, l, D, E, e, f, g, U, F, n, G int32
	_ = L
	H = m.G0
	h = H - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if I != 0 {
		G = 0
		goto e
	}
	i = 0
	if l2 == i {
		e = i
		f = i
		g = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 0
	b = m.Env.PyList_New(m, o)
	a = m.M
	if b != 0 {
		goto f
	}
	t = 0
	e = t
	f = o
	g = t
a:
	Fn7887(m, e)
	a = m.M
	Fn7887(m, g)
	a = m.M
	Fn7887(m, f)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto g
	}
	F = m.G1
	Fn8070(m)
	a = m.M
	Fn7921(m, F+35888, 152, F+2740)
	a = m.M
g:
	n = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7937(m, l0)
	a = m.M
	G = n
e:
	m.G0 = h + 16
	return G
f:
	c = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if c == 0 {
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = u + 117444
		J = m.G41
		K = *(*int32)(unsafe.Add(a, uint32(J)))
		L = m.Env.PyErr_Format(m, K, u+9038, h)
		a = m.M
		e = b
		f = o
		g = 0
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
h:
	p = 0
	w = -1
i:
	x = w + 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N <= x {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(O+p)))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	if k == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	R = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[89])))
	d = m.Env.PyObject_Format(m, Q, R)
	a = m.M
	if d != 0 {
		goto l
	}
	e = b
	f = 0
	g = c
	goto a
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		n = b
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		n = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = b
	goto b
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S <= r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(T+r<<2))) = d
	l = 0
d:
	if l != 0 {
		e = b
		f = d
		g = c
		goto a
	}
	p = p + 4
	w = x
	goto i
m:
	s = m.Env.PyList_Append(m, b, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		l = s
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		l = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = s
	goto d
}
func Fn8091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 27984
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	v = m.G1
	Fn7921(m, v+27941, 281, v+2740)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn8092(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn8092(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn8050(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+27984)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 27984
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+124861, b+32)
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
	goto d
}
func Fn8198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, u, o, L, b, d, v, w, N, i, j, p, e, c, q, x int32
	var O, y, z, r, P, f, g, s, A, Q, B, C, R, D, k, h int32
	var l, t, E, S, F, G, T, H, U, V, W, I, J, n int32
	K = m.G1
	u = 4
	if l2 < u {
		goto h
	}
	o = u
i:
	L = *(*int32)(unsafe.Add(a, uint32(K+527120+o<<2)))
	b = m.Env.PyUnicode_New(m, l1, L)
	a = m.M
	if b == 0 {
		goto b
	}
	d = o >> 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v&32 == 0 {
		goto j
	}
	if v&64 != 0 {
		goto k
	}
	w = 28
l:
	i = b + w
m:
	j = int32(base.Ui32(int32(2147483647)) >> (uint(d) % 32))
	if j < l1 {
		goto a
	}
	p = int32(1) << (uint(d) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto c
	}
	if j < c {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q&32 == 0 {
		goto n
	}
	if q&64 != 0 {
		goto o
	}
	x = 28
p:
	y = e + x
q:
	if int32(uint32(q)>>2)&7 != p {
		goto r
	}
	z = c << (uint(d) % 32)
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, i, y, z)
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		k = c
		goto g
	}
	if j-g < c {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s&32 == 0 {
		goto s
	}
	if s&64 != 0 {
		goto t
	}
	A = 28
u:
	B = f + A
v:
	if int32(uint32(s)>>2)&7 == p {
		goto w
	}
	C = 0
	R = m.Env.PyUnicode_CopyCharacters(m, b, c, f, C, g)
	a = m.M
	if C <= R {
		goto d
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	n = 0
f:
	return n
h:
	o = l2
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = N
	goto m
k:
	w = 20
	goto l
a:
	U = m.G1
	V = m.G34
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+55380)
	a = m.M
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(e)+28))
	y = O
	goto q
o:
	x = 20
	goto p
r:
	r = 0
	P = m.Env.PyUnicode_CopyCharacters(m, b, r, e, r, c)
	a = m.M
	if P < r {
		goto e
	}
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 0 {
		n = b
		goto f
	}
	if j-l < k {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t&32 == 0 {
		goto x
	}
	if t&64 != 0 {
		goto y
	}
	E = 28
z:
	F = h + E
A:
	if int32(uint32(t)>>2)&7 == p {
		goto B
	}
	G = 0
	T = m.Env.PyUnicode_CopyCharacters(m, b, k, h, G, l)
	a = m.M
	if T < G {
		goto e
	}
	n = b
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	B = Q
	goto v
t:
	A = 20
	goto u
d:
	k = g + c
	goto g
w:
	D = g << (uint(d) % 32)
	if D == 0 {
		goto d
	}
	base.MemoryCopy(m, int32(int64(i)+int64(c<<(uint(d)%32))), B, D)
	goto d
x:
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	F = S
	goto A
y:
	E = 20
	goto z
B:
	H = l << (uint(d) % 32)
	if H == 0 {
		n = b
		goto f
	}
	base.MemoryCopy(m, int32(int64(i)+int64(k<<(uint(d)%32))), F, H)
	return b
}
func Fn8326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, T, y, z, p, A, U, B int32
	var C, q, D, E, F, r, G, V, H, I, J, s, W, t, g, K int32
	var d, X, L, u, N, j, O, k, l, n, P, Q, e, R, S int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 10)
	h = v & 63
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	y = T
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	B = U
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&62 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&1024 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	H = V
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	W = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = W<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = n
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[91])))
	if d != 0 {
		goto m
	}
	N = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[92])))
	if l4 != 0 {
		goto o
	}
	O = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&63, h, int32(0), int32(uint32(c)>>16)&1023, N, j, j, I, j, j, l2, l3, l3, X&2047, O, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	N = d
	goto n
o:
	O = l4
	goto p
}
func Fn8458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, e, w, i, x, y, z, A, B, j, C, D, E, F int32
	var G, H, d, k, l, n, I, J, K, f, o, p, q, g, r, h int32
	var L, N, O, s, t, P, Q, b int32
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93])))
	if e == 0 {
		goto e
	}
	w = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	switch i + -128 {
	case 0:
		goto f
	case 1:
		goto b
	case 2:
		goto g
	default:
	}
	if i != 8 {
		goto b
	}
	x = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = x
a:
	m.G0 = c + 16
	return b
c:
	q = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	r = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95])))
	if h != L {
		goto h
	}
	s = 24
i:
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	if t == 0 {
		goto d
	}
	P = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, r, -2147483646, 0)
	a = m.M
	b = P
	goto a
b:
	G = m.G1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[96]))))
	if H&1 == 0 {
		goto c
	}
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto j
	}
	b = 0
	goto a
e:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	if B != 0 {
		goto c
	}
	j = 0
	C = m.G1
	D = Fn8464(m, C+1028756)
	a = m.M
	if D < j {
		b = j
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	if F == 0 {
		goto c
	}
	goto b
g:
	z = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, 1, 0)
	a = m.M
	b = z
	goto a
f:
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, 1)
	a = m.M
	b = y
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[96]))))
	if I&2 == 0 {
		goto l
	}
	J = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, 0)
	a = m.M
	f = J
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		b = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
	goto a
l:
	K = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	f = K
	goto m
d:
	Q = m.Env.PyObject_VectorcallDict(m, g, r, int32(-2147483646), int32(0))
	a = m.M
	b = Q
	goto a
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if N&8 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+28))
	s = O
	goto i
}
func Fn8517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, u, o, L, b, d, v, w, N, i, j, p, e, c, q, x int32
	var O, y, z, r, P, f, g, s, A, Q, B, C, R, D, k, h int32
	var l, t, E, S, F, G, T, H, U, V, W, I, J, n int32
	K = m.G1
	u = 4
	if l2 < u {
		goto h
	}
	o = u
i:
	L = *(*int32)(unsafe.Add(a, uint32(K+555344+o<<2)))
	b = m.Env.PyUnicode_New(m, l1, L)
	a = m.M
	if b == 0 {
		goto b
	}
	d = o >> 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v&32 == 0 {
		goto j
	}
	if v&64 != 0 {
		goto k
	}
	w = 28
l:
	i = b + w
m:
	j = int32(base.Ui32(int32(2147483647)) >> (uint(d) % 32))
	if j < l1 {
		goto a
	}
	p = int32(1) << (uint(d) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto c
	}
	if j < c {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q&32 == 0 {
		goto n
	}
	if q&64 != 0 {
		goto o
	}
	x = 28
p:
	y = e + x
q:
	if int32(uint32(q)>>2)&7 != p {
		goto r
	}
	z = c << (uint(d) % 32)
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, i, y, z)
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		k = c
		goto g
	}
	if j-g < c {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s&32 == 0 {
		goto s
	}
	if s&64 != 0 {
		goto t
	}
	A = 28
u:
	B = f + A
v:
	if int32(uint32(s)>>2)&7 == p {
		goto w
	}
	C = 0
	R = m.Env.PyUnicode_CopyCharacters(m, b, c, f, C, g)
	a = m.M
	if C <= R {
		goto d
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	n = 0
f:
	return n
h:
	o = l2
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = N
	goto m
k:
	w = 20
	goto l
a:
	U = m.G1
	V = m.G34
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+55380)
	a = m.M
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(e)+28))
	y = O
	goto q
o:
	x = 20
	goto p
r:
	r = 0
	P = m.Env.PyUnicode_CopyCharacters(m, b, r, e, r, c)
	a = m.M
	if P < r {
		goto e
	}
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 0 {
		n = b
		goto f
	}
	if j-l < k {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t&32 == 0 {
		goto x
	}
	if t&64 != 0 {
		goto y
	}
	E = 28
z:
	F = h + E
A:
	if int32(uint32(t)>>2)&7 == p {
		goto B
	}
	G = 0
	T = m.Env.PyUnicode_CopyCharacters(m, b, k, h, G, l)
	a = m.M
	if T < G {
		goto e
	}
	n = b
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	B = Q
	goto v
t:
	A = 20
	goto u
d:
	k = g + c
	goto g
w:
	D = g << (uint(d) % 32)
	if D == 0 {
		goto d
	}
	base.MemoryCopy(m, int32(int64(i)+int64(c<<(uint(d)%32))), B, D)
	goto d
x:
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	F = S
	goto A
y:
	E = 20
	goto z
B:
	H = l << (uint(d) % 32)
	if H == 0 {
		n = b
		goto f
	}
	base.MemoryCopy(m, int32(int64(i)+int64(k<<(uint(d)%32))), F, H)
	return b
}
func Fn8537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, s, H, k, t, I, u, v, b, J, K, L, N, O, i int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, c, U, V, g, F, j int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	h = 1
	if l0 == l1 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G10
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_le(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
b:
	return base.B2i32(j < 1)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
a:
	return c
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	T = Fn8300(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G26
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto k
	}
	f = int32(uint32(e) >> 3)
l:
	if f == 0 {
		c = h
		goto a
	}
	if f == 1 {
		goto j
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto m
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto n
	}
	if base.F64_le(d, float64(0)) == 0 {
		goto c
	}
	c = h
	goto a
n:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto o
	}
	v = 1
	if uint32(v) < uint32(u) {
		goto c
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = v
		goto a
	}
p:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if b != 0 {
		goto q
	}
	return -1
o:
	if u == 0 {
		c = h
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto p
q:
	J = m.G18
	if b == J {
		goto f
	}
	K = m.G17
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G18
	i = base.B2i32(b == N)
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
r:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = O
	goto s
k:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		j = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		j = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		j = C
		goto b
	}
	f = B
	goto l
i:
	if e&2 != 0 {
		goto t
	}
	F = g
u:
	j = F
	goto b
t:
	F = 0 - g
	goto u
}
func Fn8543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 74009
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+124861, b)
	a = m.M
a:
	w = m.G1
	Fn8325(m, w+73978, 2027, w+2515)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn8542(m, l0, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn8542(m, l0, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn8451(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+74009, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 74009
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+124861, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn8766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, Y, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 7)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&128 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = 7
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[98])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>12)&1023, O, j, j, I, j, j, l2, l3, l3, Y&4095, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn9082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 22280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	v = m.G1
	Fn8765(m, v+22220, 2633, v+3787)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn9081(m, l0, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn9081(m, l0, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn8903(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+22280)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 22280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+124861, b+32)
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
	goto d
}
func Fn9112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 7357
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	v = m.G1
	Fn8765(m, v+7305, 2925, v+3787)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn9110(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn9110(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn8903(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+7357)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 7357
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+124861, b+32)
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
	goto d
}
func Fn9156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, Y, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 8)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&256 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[102])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[103])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&L, int32(uint32(c)>>4)&15, h, int32(0), int32(uint32(c)>>12)&1023, O, j, j, I, j, j, l2, l3, l3, Y&2047, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn9356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 7)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&128 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 7
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[104])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[105])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>11)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>21)&255, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn9499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 6)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[106])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[107])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&15, int32(uint32(c)>>4)&L, int32(uint32(c)>>5)&L, h, int32(0), int32(uint32(c)>>11)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>21)&255, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn9658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, Y, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 9)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&512 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[108])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[109])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>(uint(L)%32))&L, int32(uint32(c)>>5)&15, h, int32(0), int32(uint32(c)>>14)&1023, O, j, j, I, j, j, l2, l3, l3, Y&4095, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn9816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, u, b, v, h, i, l, w, x, c, e, y, z, A, f, n int32
	var d, B, C, j, o, p, q, g, D, E, F, r, s, t int32
	var G int64
	_, _ = A, F
	k = 0
	u = m.G0
	b = u - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	v = m.G1
	G = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	if l3 == k {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, g+124861, b)
	a = m.M
a:
	t = m.G1
	Fn9657(m, t+5249, 1573, t+2429)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	B = m.G44
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = 0
	Fn9698(m, C, j, j)
	a = m.M
	o = m.G1
	Fn9657(m, o+5249, 1574, o+2429)
	a = m.M
	if d == j {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	d = f
	goto c
e:
	w = m.G1
	x = Fn9762(m, l3, l1+l2<<2, b+64, b+76, l2, h, w+5276)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 5276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, e+124861, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < l {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn9913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 57487
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	v = m.G1
	Fn9657(m, v+57442, 3123, v+2429)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn9912(m, l0, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn9912(m, l0, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn9762(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+57487)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 57487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+124861, b+32)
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
	goto d
}
func Fn10061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 7)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&128 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 7
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[112])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[113])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>11)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>21)&511, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn10105(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, G, j, k, c, l, n, H, o, p, d, q, r, I int32
	var s, t, e, u, v, J, w, x, f, y, z, K, A, B, g, C int32
	var D, L, E, F int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		G = m.G5
		*(*int32)(unsafe.Add(a, uint32(G))) = i + 1
	}
	if b == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
	} else {
		H = m.G5
		*(*int32)(unsafe.Add(a, uint32(H))) = n + 1
	}
	if c == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
	} else {
		I = m.G5
		*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
	} else {
		J = m.G5
		*(*int32)(unsafe.Add(a, uint32(J))) = v + 1
	}
	if e == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
	} else {
		K = m.G5
		*(*int32)(unsafe.Add(a, uint32(K))) = z + 1
	}
	if f == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
	} else {
		L = m.G5
		*(*int32)(unsafe.Add(a, uint32(L))) = D + 1
	}
	if g == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn10432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, h, I, i, j, o, b, t, c, u, J, K, L, v, p, w int32
	var x, N, O, q, y, k, z, A, P, Q, R, d, S, r, T, s int32
	var B, C, l, D, E, e, f, g, U, F, n, G int32
	_ = L
	H = m.G0
	h = H - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if I != 0 {
		G = 0
		goto e
	}
	i = 0
	if l2 == i {
		e = i
		f = i
		g = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 0
	b = m.Env.PyList_New(m, o)
	a = m.M
	if b != 0 {
		goto f
	}
	t = 0
	e = t
	f = o
	g = t
a:
	Fn10248(m, e)
	a = m.M
	Fn10248(m, g)
	a = m.M
	Fn10248(m, f)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto g
	}
	F = m.G1
	Fn10436(m)
	a = m.M
	Fn10282(m, F+35888, 114, F+2765)
	a = m.M
g:
	n = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10298(m, l0)
	a = m.M
	G = n
e:
	m.G0 = h + 16
	return G
f:
	c = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if c == 0 {
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = u + 117444
		J = m.G41
		K = *(*int32)(unsafe.Add(a, uint32(J)))
		L = m.Env.PyErr_Format(m, K, u+9038, h)
		a = m.M
		e = b
		f = o
		g = 0
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
h:
	p = 0
	w = -1
i:
	x = w + 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N <= x {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(O+p)))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	if k == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	R = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[114])))
	d = m.Env.PyObject_Format(m, Q, R)
	a = m.M
	if d != 0 {
		goto l
	}
	e = b
	f = 0
	g = c
	goto a
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		n = b
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		n = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = b
	goto b
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S <= r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(T+r<<2))) = d
	l = 0
d:
	if l != 0 {
		e = b
		f = d
		g = c
		goto a
	}
	p = p + 4
	w = x
	goto i
m:
	s = m.Env.PyList_Append(m, b, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		l = s
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		l = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = s
	goto d
}
func Fn10457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 27984
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
a:
	v = m.G1
	Fn10282(m, v+27966, 222, v+2765)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn10458(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn10458(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn10416(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+27984)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 27984
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+124861, b+32)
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
	goto d
}
func Fn10602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, T, y, z, p, A, U, B int32
	var C, q, D, E, F, r, G, V, H, I, J, s, W, t, g, K int32
	var d, L, u, N, j, O, k, l, n, P, Q, e, R, S int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 8)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	y = T
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	B = U
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&256 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	H = V
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	W = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = W<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = n
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[116])))
	if d != 0 {
		goto m
	}
	N = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[117])))
	if l4 != 0 {
		goto o
	}
	O = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&15, h, int32(0), int32(uint32(c)>>12)&1023, N, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>22)&511, O, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	N = d
	goto n
o:
	O = l4
	goto p
}
func Fn10732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 45495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+124861, b)
	a = m.M
a:
	w = m.G1
	Fn10601(m, w+45461, 198, w+2275)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn10731(m, l0, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn10731(m, l0, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn10720(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+45495, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 45495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+124861, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn10787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, u, o, L, b, d, v, w, N, i, j, p, e, c, q, x int32
	var O, y, z, r, P, f, g, s, A, Q, B, C, R, D, k, h int32
	var l, t, E, S, F, G, T, H, U, V, W, I, J, n int32
	K = m.G1
	u = 4
	if l2 < u {
		goto h
	}
	o = u
i:
	L = *(*int32)(unsafe.Add(a, uint32(K+731808+o<<2)))
	b = m.Env.PyUnicode_New(m, l1, L)
	a = m.M
	if b == 0 {
		goto b
	}
	d = o >> 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v&32 == 0 {
		goto j
	}
	if v&64 != 0 {
		goto k
	}
	w = 28
l:
	i = b + w
m:
	j = int32(base.Ui32(int32(2147483647)) >> (uint(d) % 32))
	if j < l1 {
		goto a
	}
	p = int32(1) << (uint(d) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto c
	}
	if j < c {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q&32 == 0 {
		goto n
	}
	if q&64 != 0 {
		goto o
	}
	x = 28
p:
	y = e + x
q:
	if int32(uint32(q)>>2)&7 != p {
		goto r
	}
	z = c << (uint(d) % 32)
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, i, y, z)
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		k = c
		goto g
	}
	if j-g < c {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s&32 == 0 {
		goto s
	}
	if s&64 != 0 {
		goto t
	}
	A = 28
u:
	B = f + A
v:
	if int32(uint32(s)>>2)&7 == p {
		goto w
	}
	C = 0
	R = m.Env.PyUnicode_CopyCharacters(m, b, c, f, C, g)
	a = m.M
	if C <= R {
		goto d
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	n = 0
f:
	return n
h:
	o = l2
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = N
	goto m
k:
	w = 20
	goto l
a:
	U = m.G1
	V = m.G34
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+55380)
	a = m.M
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(e)+28))
	y = O
	goto q
o:
	x = 20
	goto p
r:
	r = 0
	P = m.Env.PyUnicode_CopyCharacters(m, b, r, e, r, c)
	a = m.M
	if P < r {
		goto e
	}
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 0 {
		n = b
		goto f
	}
	if j-l < k {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t&32 == 0 {
		goto x
	}
	if t&64 != 0 {
		goto y
	}
	E = 28
z:
	F = h + E
A:
	if int32(uint32(t)>>2)&7 == p {
		goto B
	}
	G = 0
	T = m.Env.PyUnicode_CopyCharacters(m, b, k, h, G, l)
	a = m.M
	if T < G {
		goto e
	}
	n = b
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	B = Q
	goto v
t:
	A = 20
	goto u
d:
	k = g + c
	goto g
w:
	D = g << (uint(d) % 32)
	if D == 0 {
		goto d
	}
	base.MemoryCopy(m, int32(int64(i)+int64(c<<(uint(d)%32))), B, D)
	goto d
x:
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	F = S
	goto A
y:
	E = 20
	goto z
B:
	H = l << (uint(d) % 32)
	if H == 0 {
		n = b
		goto f
	}
	base.MemoryCopy(m, int32(int64(i)+int64(k<<(uint(d)%32))), F, H)
	return b
}
func Fn10981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 60941
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+124861, b)
	a = m.M
a:
	w = m.G1
	Fn10905(m, w+60819, 35, w+2645)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn10980(m, l0, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn10980(m, l0, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn10971(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+60941, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 60941
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+124861, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn11052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 6)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[120])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[121])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>(uint(L)%32))&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>11)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>21)&511, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn11547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, T, y, z, p, A, U, B int32
	var C, q, D, E, F, r, G, V, H, I, J, s, W, t, g, K int32
	var d, X, L, u, N, j, O, k, l, n, P, Q, e, R, S int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 9)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	y = T
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	B = U
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&512 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	H = V
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	W = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = W<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = n
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[122])))
	if d != 0 {
		goto m
	}
	N = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[123])))
	if l4 != 0 {
		goto o
	}
	O = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&31, h, int32(0), int32(uint32(c)>>14)&1023, N, j, j, I, j, j, l2, l3, l3, X&2047, O, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	N = d
	goto n
o:
	O = l4
	goto p
}
func Fn11729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 21493
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+124861, b)
	a = m.M
a:
	w = m.G1
	Fn11546(m, w+21463, 581, w+2541)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn11730(m, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn11730(m, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn11665(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+21493, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 21493
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+124861, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn11742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 17723
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+124861, b)
	a = m.M
a:
	w = m.G1
	Fn11546(m, w+17693, 814, w+2541)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn11743(m, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn11743(m, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn11665(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+17723, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 17723
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+124861, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
