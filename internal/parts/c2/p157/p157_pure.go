//go:build !arm64 && !amd64

package p157

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156"
	"unsafe"
)

func Fn246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, s, b, t, j, k, n, u, v, d, g, w, x, y, h, o int32
	var c, e, i, z, A, B, p, q, r, f int32
	var C int64
	_, _ = y, B
	l = 0
	s = m.G0
	b = s - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	t = m.G1
	C = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 50528
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, i+124861, b)
	a = m.M
a:
	r = m.G1
	Fn249(m, r+50521, 38, r+3523)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	if e == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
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
	u = m.G1
	v = Fn346(m, l3, l1+l2<<2, b+64, b+76, l2, j, u+50528)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 50528
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125320
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, g+124861, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, p, D, h, E, F, G, q, H, I, J, K, e, i, L int32
	var r, j, s, t, u, v, f, w, k, l, n, N, O, o, x, P int32
	var Q, R, g, y, z, S, T, c, A, b, U int32
	var d float64
	B = m.G5
	if l1 == B {
		goto f
	}
	C = m.G17
	if l0 == l1 {
		b = C
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.G10
	if p != D {
		goto h
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = m.G18
	if base.F64_lt(d, base.F64_convert_i32_s(E*(1-h&3))) != 0 {
		b = F
		goto a
	}
c:
	U = m.G17
	return U
a:
	return b
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	return c
b:
	T = m.G17
	c = T
	goto d
g:
	S = m.G18
	if z < 0 {
		c = S
		goto d
	}
	goto b
e:
	if g == 0 {
		goto b
	}
	if e&2 != 0 {
		goto j
	}
	y = g
k:
	z = y
	goto g
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = Q - R
	goto e
f:
	P = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	b = P
	goto a
h:
	K = m.G26
	if p != K {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != i {
		goto m
	}
	f = int32(uint32(e) >> 3)
n:
	if f == 0 {
		goto b
	}
	if f == 1 {
		goto l
	}
	w = f<<2 + 8
	k = l0 + w
	l = l1 + w
	n = f
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	o = N - O
	if uint32(n) < 2 {
		g = o
		goto e
	}
	x = -4
	if o == 0 {
		k = k + x
		l = l + x
		n = n + -1
		goto o
	}
	g = o
	goto e
i:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto p
	}
	G = m.G18
	if base.F64_lt(d, float64(0)) == 0 {
		goto c
	}
	b = G
	goto a
p:
	q = h & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto q
	}
	if 1 < uint32(q) {
		goto c
	}
	H = m.G18
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = H
		goto a
	}
r:
	J = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	return J
q:
	I = m.G18
	if q == 0 {
		b = I
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto r
m:
	L = m.G18
	r = 3
	j = e & r
	s = i & r
	if uint32(s) < uint32(j) {
		c = L
		goto d
	}
	if uint32(j) < uint32(s) {
		goto b
	}
	t = 3
	u = int32(uint32(e) >> (uint(t) % 32))
	v = (u - int32(uint32(i)>>(uint(t)%32))) * (1 - j)
	if v != 0 {
		z = v
		goto g
	}
	f = u
	goto n
j:
	y = 0 - g
	goto k
}
func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, b, o, p, q, g, F, h, d, i, r, G, s, t, H int32
	var I, J, e, u, v, K, L, N, O, j, w, x, P, Q, R, f int32
	var y, z, A, B, C, k, l, n, D int32
	_, _ = J, O
	E = m.G0
	c = E - 32
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	o = 0
	k = l0
	l = o
	n = o
b:
	Fn718(m, b)
	a = m.M
	Fn718(m, n)
	a = m.M
	Fn718(m, l)
	a = m.M
	Fn718(m, k)
	a = m.M
	D = -1
g:
	m.G0 = c + 32
	return D
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	g = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(F)+112))
	d = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == g {
		r = g
		goto h
	}
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if i != 0 {
		goto i
	}
	r = 1
h:
	G = Fn740(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 27635
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G9
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+53039, c)
	a = m.M
j:
	k = g
	l = 0
	n = d
	goto b
i:
	e = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if e == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	K = m.G1
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+124945, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 125320
	goto l
m:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto a
	}
	P = m.G25
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn730(m, x, Q)
	a = m.M
	if R == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+88))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = y
	if f == y {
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
a:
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	D = 0
	goto g
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, b, o, p, q, g, F, h, d, i, r, G, s, t, H int32
	var I, J, e, u, v, K, L, N, O, j, w, x, P, Q, R, f int32
	var y, z, A, B, C, k, l, n, D int32
	_, _ = J, O
	E = m.G0
	c = E - 32
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	o = 0
	k = l0
	l = o
	n = o
b:
	Fn745(m, b)
	a = m.M
	Fn745(m, n)
	a = m.M
	Fn745(m, l)
	a = m.M
	Fn745(m, k)
	a = m.M
	D = -1
g:
	m.G0 = c + 32
	return D
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	g = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(F)+112))
	d = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == g {
		r = g
		goto h
	}
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if i != 0 {
		goto i
	}
	r = 1
h:
	G = Fn868(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 27635
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G9
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+53039, c)
	a = m.M
j:
	k = g
	l = 0
	n = d
	goto b
i:
	e = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if e == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	K = m.G1
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+124945, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 125320
	goto l
m:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto a
	}
	P = m.G25
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn788(m, x, Q)
	a = m.M
	if R == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+88))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = y
	if f == y {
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
a:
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	D = 0
	goto g
}
func Fn1043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn1401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn1505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn1664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn1855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn1909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, t, R, u, o, S, v, w, x, y, z, f, A, B int32
	var p, T, C, q, D, E, g, h, F, G, i, H, I, d, r, j int32
	var k, U, s, J, c, V, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	t = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	u = t
l:
	g = t
	h = u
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
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	V = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = V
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
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		d = o
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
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
	v = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if v != 0 {
		goto q
	}
	w = 6
r:
	if v == -1 {
		goto s
	}
	x = w
t:
	switch x {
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
	u = -1
	goto l
p:
	y = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch y + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	z = 0
	f = m.Env.PyUnicode_Substring(m, l0, z, y)
	a = m.M
	if f == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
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
	C = 0
w:
	q = C
u:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = p
		h = q
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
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
	w = o
	goto r
s:
	x = 5
	goto t
v:
	C = -1
	goto w
}
func Fn1934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn2014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[11])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn2087(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, c, w, x, y, d, z, e, A, f, g, h, i, B, j, C int32
	var D, k, l, E, F, G, n, H, o, p, I, J, q, r, K, L int32
	var s, N, t, O, u, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, b int32
	_ = Y
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = m.G26
	if w != x {
		goto e
	}
	y = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = m.G26
	if d != z {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = A * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		b = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	b = i
a:
	m.G0 = c + 16
	return b
e:
	Z = m.G5
	aa = m.Env.PyNumber_Or(m, l0, Z)
	a = m.M
	b = aa
	goto a
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+60))
	if r == 0 {
		goto b
	}
	K = m.G33
	L = m.G5
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, L)
	a = m.M
	if K != s {
		b = s
		goto a
	}
	N = m.G33
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < t {
		goto b
	}
	O = m.G33
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	if u != 0 {
		goto b
	}
	P = m.G33
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, V+125165, c)
	a = m.M
	b = 0
	goto a
d:
	H = m.G26
	o = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto c
	}
	I = m.G5
	J = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, I)
	a = m.M
	b = J
	goto a
f:
	F = m.G5
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if G&1 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n <= 1073741823 {
		goto h
	}
	b = l0
	goto a
g:
	B = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 15 < uint32(j) {
		goto d
	}
	C = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	k = D * (1 - j&3)
	if k != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l <= 1073741823 {
		goto j
	}
	b = l0
	goto a
i:
	E = m.Env.PyLong_FromSsize_t(m, k|f)
	a = m.M
	b = E
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
	b = l0
	goto a
}
func Fn2088(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, v, g, w, i, j, x, y, h, k, z, A, B, C, c, l int32
	var D, n, E, o, F, G, H, e, I, p, J, K, d, L, N, O int32
	var P, f, q, r, s, t, u int32
	b = m.Env.PyTuple_New(m, int32(7))
	a = m.M
	if b == 0 {
		goto a
	}
	v = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g {
		j = g
		goto f
	}
	w = m.G5
	i = g + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	j = i
f:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k {
		c = j
		l = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = k + 1
	z = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c = A
	l = C
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if c < 1073741824 {
		goto h
	}
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
i:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
c:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	H = m.G18
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	if e < 1073741824 {
		goto j
	}
	I = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
d:
	K = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto b
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[12])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, d, N, O)
	a = m.M
	if P < 0 {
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
	u = m.G1
	Fn2093(m, u+95368, 278, u+4405)
	a = m.M
	return 0
k:
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = c + 2
	if 1073741821 < c {
		goto c
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = c + 3
	goto c
h:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(n))) = c + 1
	if c != 1073741823 {
		goto k
	}
	goto i
j:
	p = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = e + 1
	if e == 1073741823 {
		goto d
	}
	J = m.G18
	*(*int32)(unsafe.Add(a, uint32(J))) = e + 2
	goto d
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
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
}
func Fn2090(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, v, g, w, i, j, x, y, h, k, z, A, B, C, c, l int32
	var D, n, E, o, F, G, H, e, I, p, J, K, d, L, N, O int32
	var P, f, q, r, s, t, u int32
	b = m.Env.PyTuple_New(m, int32(7))
	a = m.M
	if b == 0 {
		goto a
	}
	v = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g {
		j = g
		goto f
	}
	w = m.G5
	i = g + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	j = i
f:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k {
		c = j
		l = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = k + 1
	z = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c = A
	l = C
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if c < 1073741824 {
		goto h
	}
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
i:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
c:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	H = m.G18
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	if e < 1073741824 {
		goto j
	}
	I = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
d:
	K = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto b
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[12])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, d, N, O)
	a = m.M
	if P < 0 {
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
	u = m.G1
	Fn2093(m, u+95368, 475, u+4405)
	a = m.M
	return 0
k:
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = c + 2
	if 1073741821 < c {
		goto c
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = c + 3
	goto c
h:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(n))) = c + 1
	if c != 1073741823 {
		goto k
	}
	goto i
j:
	p = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = e + 1
	if e == 1073741823 {
		goto d
	}
	J = m.G18
	*(*int32)(unsafe.Add(a, uint32(J))) = e + 2
	goto d
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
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
}
func Fn2143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[13])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn2150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, b int32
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
	b = 0
a:
	return b
}
func Fn2364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn2500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[15])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn2552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, s, b, t, j, k, n, u, v, d, g, w, x, y, h, o int32
	var c, e, i, z, A, B, p, q, r, f int32
	var C int64
	_, _ = y, B
	l = 0
	s = m.G0
	b = s - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	t = m.G1
	C = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 100072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, i+124861, b)
	a = m.M
a:
	r = m.G1
	Fn2451(m, r+100042, 181, r+3214)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	if e == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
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
	u = m.G1
	v = Fn2537(m, l3, l1+l2<<2, b+64, b+76, l2, j, u+100072)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 100072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125320
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, g+124861, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[17])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn2770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn2924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn2925(m *base.Module, l0 int32) {
	a := m.M
	var A, B, C, D, E, F, G, b, j, k, c, l, n, d, o, p int32
	var e, q, r, f, s, t, g, u, v, h, w, x, H, y, i, I int32
	var z, J int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+196))
	if B == 0 {
		goto a
	}
	C = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if C != 0 {
		goto a
	}
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if F != D+1460 {
		goto a
	}
	G = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if G != 0 {
		goto i
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	H = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	if 7 < i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if I != 36 {
		goto j
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20]))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(z+973876+i<<2+512))) = l0
	return
i:
	return
j:
	J = *(*int32)(unsafe.Add(a, uint32(y)+160))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto i
}
func Fn3249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[21])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn3354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 1073741823 {
		goto h
	}
	b = l0
a:
	m.G0 = c + 16
	return b
e:
	if l2 == 0 {
		goto i
	}
	R = m.Env.PyNumber_InPlaceAnd(m, l0, l1)
	a = m.M
	b = R
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if p == 0 {
		goto b
	}
	D = m.G33
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G33
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G33
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G33
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 38
	if l2 == 0 {
		goto j
	}
	H = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(H)
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+125165, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k <= 1073741823 {
		goto k
	}
	b = l1
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j <= 1073741823 {
		goto m
	}
	b = l1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	b = l0
	goto a
l:
	z = m.Env.PyLong_FromSsize_t(m, i&f)
	a = m.M
	b = z
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	b = l1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	b = l1
	goto a
i:
	S = m.Env.PyNumber_And(m, l0, l1)
	a = m.M
	b = S
	goto a
}
func Fn3365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	if l2 == 0 {
		goto i
	}
	R = m.Env.PyNumber_InPlaceOr(m, l0, l1)
	a = m.M
	b = R
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G33
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G33
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G33
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G33
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	if l2 == 0 {
		goto j
	}
	H = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(H)
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+125165, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto k
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto m
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
l:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
i:
	S = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = S
	goto a
}
func Fn3373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	if l2 == 0 {
		goto i
	}
	R = m.Env.PyNumber_InPlaceXor(m, l0, l1)
	a = m.M
	b = R
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if p == 0 {
		goto b
	}
	D = m.G33
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G33
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G33
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G33
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 94
	if l2 == 0 {
		goto j
	}
	H = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(H)
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+125165, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto k
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto m
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
l:
	z = m.Env.PyLong_FromSsize_t(m, i^f)
	a = m.M
	b = z
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
i:
	S = m.Env.PyNumber_Xor(m, l0, l1)
	a = m.M
	b = S
	goto a
}
func Fn3420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, b, o, p, q, g, F, h, d, i, r, G, s, t, H int32
	var I, J, e, u, v, K, L, N, O, j, w, x, P, Q, R, f int32
	var y, z, A, B, C, k, l, n, D int32
	_, _ = J, O
	E = m.G0
	c = E - 32
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	o = 0
	k = l0
	l = o
	n = o
b:
	Fn3174(m, b)
	a = m.M
	Fn3174(m, n)
	a = m.M
	Fn3174(m, l)
	a = m.M
	Fn3174(m, k)
	a = m.M
	D = -1
g:
	m.G0 = c + 32
	return D
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	g = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(F)+112))
	d = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == g {
		r = g
		goto h
	}
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if i != 0 {
		goto i
	}
	r = 1
h:
	G = Fn3418(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 27635
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G9
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+53039, c)
	a = m.M
j:
	k = g
	l = 0
	n = d
	goto b
i:
	e = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if e == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	K = m.G1
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+124945, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 125320
	goto l
m:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto a
	}
	P = m.G25
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn3224(m, x, Q)
	a = m.M
	if R == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+88))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = y
	if f == y {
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
a:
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	D = 0
	goto g
}
func Fn3472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[22])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[23])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>(uint(L)%32))&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>11)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>21), P, u)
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
func Fn3521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[23])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn3747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	if l2 == 0 {
		goto i
	}
	R = m.Env.PyNumber_InPlaceOr(m, l0, l1)
	a = m.M
	b = R
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G33
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G33
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G33
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G33
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	if l2 == 0 {
		goto j
	}
	H = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(H)
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+125165, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto k
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto m
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
l:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
i:
	S = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = S
	goto a
}
func Fn3840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn3922(m *base.Module) int32 {
	a := m.M
	var x, b, f, y, g, h, z, i, j, k, A, l, n, B, o, p int32
	var C, q, d, D, r, c, E, F, G, H, s, e, I, t, J, K int32
	var u, L, N, v, w int32
	var O, P int64
	x = m.G0
	b = x - 16
	m.G0 = b
	f = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	i = m.G5
	j = m.Env.PySlice_New(m, i, i, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34]))) = q
	if q == 0 {
		goto a
	}
	d = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	O = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	r = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = r
	if r == 0 {
		goto a
	}
	c = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	s = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	P = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))) = t
	if t == 0 {
		goto a
	}
	J = m.G17
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = m.G1
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[45]))) = u
	if u == 0 {
		goto a
	}
	L = m.G18
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = m.G1
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[46]))) = v
	if v != 0 {
		w = 0
		goto b
	}
a:
	w = -1
b:
	m.G0 = b + 16
	return w
}
func Fn3927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, b, g, l, O, n, o, h, p, q, r, i, s, t, P int32
	var j, e, c, u, Q, v, w, x, y, z, A, B, C, D, E, k int32
	var F, G, d, H, I, J, K, f int32
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[47])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, O)
	a = m.M
	if n != 0 {
		goto h
	}
	o = 6
i:
	if n == -1 {
		goto j
	}
	h = o
k:
	if h == 0 {
		goto l
	}
	switch h + -5 {
	default:
	case 1:
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= 1073741823 {
		goto n
	}
	return 0
a:
	return f
e:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = K
	goto a
c:
	j = 0
	e = m.Env.PyFrozenDict_New(m, j)
	a = m.M
	if e == j {
		f = j
		goto a
	}
	c = m.Env.PyList_New(m, l2)
	a = m.M
	if c != 0 {
		goto o
	}
	d = 0
d:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		f = d
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		f = d
		goto a
	}
	J = e
	K = d
	goto e
f:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto c
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto c
p:
	return b
l:
	p = l + -1
	if p != 0 {
		g = g + 4
		l = p
		goto g
	}
	goto p
h:
	o = 0
	goto i
j:
	h = 5
	goto k
n:
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 0
	if r == i {
		J = b
		K = i
		goto e
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, Q, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
s:
	if l2 == 2 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
t:
	if l2 == 3 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
u:
	if l2 == 4 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
b:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, N, e, c, int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		d = k
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		d = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto d
}
func Fn3983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[48])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn4133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[49])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[50])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>11)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>21), P, u)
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
func Fn4182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[50])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn4283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, p, D, h, E, F, G, q, H, I, J, K, e, i, r int32
	var j, s, L, t, u, v, f, N, w, k, l, n, O, P, o, x int32
	var Q, R, S, g, T, y, z, U, V, b, A, c, W int32
	var d float64
	B = m.G5
	if l1 == B {
		goto e
	}
	C = m.G18
	if l0 == l1 {
		c = C
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.G10
	if p != D {
		goto h
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = m.G18
	if base.F64_ge(d, base.F64_convert_i32_s(E*(1-h&3))) != 0 {
		c = F
		goto a
	}
c:
	W = m.G17
	return W
a:
	return c
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	return b
f:
	V = m.G17
	b = V
	goto b
g:
	U = m.G18
	if -1 < z {
		b = U
		goto b
	}
	goto f
d:
	T = m.G18
	if g == 0 {
		b = T
		goto b
	}
	if e&2 != 0 {
		goto j
	}
	y = g
k:
	z = y
	goto g
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = R - S
	goto d
e:
	Q = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	c = Q
	goto a
h:
	K = m.G26
	if p != K {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != i {
		goto m
	}
	f = int32(uint32(e) >> 3)
n:
	N = m.G18
	if f == 0 {
		b = N
		goto b
	}
	if f == 1 {
		goto l
	}
	w = f<<2 + 8
	k = l0 + w
	l = l1 + w
	n = f
o:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	o = O - P
	if uint32(n) < 2 {
		g = o
		goto d
	}
	x = -4
	if o == 0 {
		k = k + x
		l = l + x
		n = n + -1
		goto o
	}
	g = o
	goto d
i:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto p
	}
	G = m.G18
	if base.F64_ge(d, float64(0)) == 0 {
		goto c
	}
	c = G
	goto a
p:
	q = h & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto q
	}
	H = m.G18
	if 1 < uint32(q) {
		c = H
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
r:
	J = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	return J
q:
	if q == 0 {
		goto c
	}
	I = m.G18
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		c = I
		goto a
	}
	goto r
m:
	r = 3
	j = e & r
	s = i & r
	if uint32(s) < uint32(j) {
		goto f
	}
	L = m.G18
	if uint32(j) < uint32(s) {
		b = L
		goto b
	}
	t = 3
	u = int32(uint32(e) >> (uint(t) % 32))
	v = (u - int32(uint32(i)>>(uint(t)%32))) * (1 - j)
	if v != 0 {
		z = v
		goto g
	}
	f = u
	goto n
j:
	y = 0 - g
	goto k
}
func Fn4565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[51])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn4627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, b, o, p, q, g, F, h, d, i, r, G, s, t, H int32
	var I, J, e, u, v, K, L, N, O, j, w, x, P, Q, R, f int32
	var y, z, A, B, C, k, l, n, D int32
	_, _ = J, O
	E = m.G0
	c = E - 32
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	o = 0
	k = l0
	l = o
	n = o
b:
	Fn4501(m, b)
	a = m.M
	Fn4501(m, n)
	a = m.M
	Fn4501(m, l)
	a = m.M
	Fn4501(m, k)
	a = m.M
	D = -1
g:
	m.G0 = c + 32
	return D
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	g = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(F)+112))
	d = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == g {
		r = g
		goto h
	}
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if i != 0 {
		goto i
	}
	r = 1
h:
	G = Fn4625(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 27635
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G9
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+53039, c)
	a = m.M
j:
	k = g
	l = 0
	n = d
	goto b
i:
	e = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if e == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	K = m.G1
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+124945, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 125320
	goto l
m:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto a
	}
	P = m.G25
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn4540(m, x, Q)
	a = m.M
	if R == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+88))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = y
	if f == y {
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
a:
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	D = 0
	goto g
}
func Fn4682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[52])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn4866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, b, o, p, q, g, F, h, d, i, r, G, s, t, H int32
	var I, J, e, u, v, K, L, N, O, j, w, x, P, Q, R, f int32
	var y, z, A, B, C, k, l, n, D int32
	_, _ = J, O
	E = m.G0
	c = E - 32
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	o = 0
	k = l0
	l = o
	n = o
b:
	Fn4798(m, b)
	a = m.M
	Fn4798(m, n)
	a = m.M
	Fn4798(m, l)
	a = m.M
	Fn4798(m, k)
	a = m.M
	D = -1
g:
	m.G0 = c + 32
	return D
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	g = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(F)+112))
	d = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == g {
		r = g
		goto h
	}
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if i != 0 {
		goto i
	}
	r = 1
h:
	G = Fn4864(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 27635
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G9
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+53039, c)
	a = m.M
j:
	k = g
	l = 0
	n = d
	goto b
i:
	e = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if e == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	K = m.G1
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+124945, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 125320
	goto l
m:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto a
	}
	P = m.G25
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn4862(m, x, Q)
	a = m.M
	if R == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+88))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = y
	if f == y {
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
a:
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	D = 0
	goto g
}
func Fn4936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[53])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn5021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[54])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[55])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&L, int32(uint32(c)>>4)&7, h, int32(0), int32(uint32(c)>>12)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>22), P, u)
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
func Fn5063(m *base.Module, l0 int32) {
	a := m.M
	var A, B, C, D, E, F, G, b, j, k, c, l, n, d, o, p int32
	var e, q, r, f, s, t, g, u, v, h, w, x, H, y, i, I int32
	var z, J int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+196))
	if B == 0 {
		goto a
	}
	C = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if C != 0 {
		goto a
	}
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if F != D+2655 {
		goto a
	}
	G = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if G != 0 {
		goto i
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	H = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	if 7 < i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if I != 36 {
		goto j
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[56]))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(z+993572+i<<2+1892))) = l0
	return
i:
	return
j:
	J = *(*int32)(unsafe.Add(a, uint32(y)+160))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto i
}
func Fn5069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[55])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn5200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, V, y, z, p, A, W, B int32
	var C, q, D, E, F, r, G, X, H, I, J, s, Y, t, g, K int32
	var d, L, N, O, u, P, j, Q, k, l, n, R, S, e, T, U int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 4)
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
	if v&14 != q {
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
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[57])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[58])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>8)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>18)&511, Q, u)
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
func Fn5307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, t, R, u, o, S, v, w, x, y, z, f, A, B int32
	var p, T, C, q, D, E, g, h, F, G, i, H, I, d, r, j int32
	var k, U, s, J, c, V, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[59])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	t = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	u = t
l:
	g = t
	h = u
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
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	V = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = V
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
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		d = o
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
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
	v = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if v != 0 {
		goto q
	}
	w = 6
r:
	if v == -1 {
		goto s
	}
	x = w
t:
	switch x {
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
	u = -1
	goto l
p:
	y = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch y + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	z = 0
	f = m.Env.PyUnicode_Substring(m, l0, z, y)
	a = m.M
	if f == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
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
	C = 0
w:
	q = C
u:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = p
		h = q
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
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
	w = o
	goto r
s:
	x = 5
	goto t
v:
	C = -1
	goto w
}
func Fn5317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, V, y, z, p, A, W, B int32
	var C, q, D, E, F, r, G, X, H, I, J, s, Y, t, g, K int32
	var d, L, N, O, u, P, j, Q, k, l, n, R, S, e, T, U int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 4)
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
	if v&14 != q {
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
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[60])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[61])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>8)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>18)&127, Q, u)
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
func Fn5459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[62])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn5751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[63])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn6001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, s, b, t, j, k, n, u, v, d, g, w, x, y, h, o int32
	var c, e, i, z, A, B, p, q, r, f int32
	var C int64
	_, _ = y, B
	l = 0
	s = m.G0
	b = s - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	t = m.G1
	C = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 115725
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, i+124861, b)
	a = m.M
a:
	r = m.G1
	Fn5700(m, r+115661, 594, r+3818)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	if e == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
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
	u = m.G1
	v = Fn5903(m, l3, l1+l2<<2, b+64, b+76, l2, j, u+115725)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 115725
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125320
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, g+124861, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn6122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, s, b, t, j, k, n, u, v, d, g, w, x, y, h, o int32
	var c, e, i, z, A, B, p, q, r, f int32
	var C int64
	_, _ = y, B
	l = 0
	s = m.G0
	b = s - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	t = m.G1
	C = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 110984
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, i+124861, b)
	a = m.M
a:
	r = m.G1
	Fn5700(m, r+110948, 2347, r+3818)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	if e == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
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
	u = m.G1
	v = Fn5903(m, l3, l1+l2<<2, b+64, b+76, l2, j, u+110984)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 110984
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125320
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, g+124861, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn6246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[65])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[66])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>9)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&511, Q, u)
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
func Fn6296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn6379(m *base.Module) int32 {
	a := m.M
	var x, b, h, y, i, j, z, k, e, A, B, l, f, C, D, n int32
	var d, E, F, G, o, p, H, q, r, I, s, g, t, c, J, K int32
	var L, N, u, O, P, v, w int32
	var Q, R int64
	x = m.G0
	b = x - 16
	m.G0 = b
	h = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70]))) = k
	if k == 0 {
		goto a
	}
	e = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))) = l
	if l == 0 {
		goto a
	}
	f = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))) = n
	if n == 0 {
		goto a
	}
	d = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	o = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[81]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	Q = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(R, int64(32))
	t = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84]))) = t
	if t == 0 {
		goto a
	}
	c = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	u = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = u
	if u == 0 {
		goto a
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = m.G1
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[88]))) = v
	if v != 0 {
		w = 0
		goto b
	}
a:
	w = -1
b:
	m.G0 = b + 16
	return w
}
func Fn6418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[89])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn6595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[90])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn6796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[91])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn6936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[92])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn7025(m *base.Module) int32 {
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
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	b = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if b != 0 {
		goto e
	}
	h = 0
b:
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[102]))) = h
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
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[100])))
	if e != 0 {
		goto o
	}
	F = v
p:
	j = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[101])))
	if i != 0 {
		goto q
	}
	G = v
r:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, int32(2), u, u, int32(4), u, int32(3), F, j, j, B, j, j, P, w, w, int32(32), G, v)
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
func Fn7241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, b, o, p, q, g, F, h, d, i, r, G, s, t, H int32
	var I, J, e, u, v, K, L, N, O, j, w, x, P, Q, R, f int32
	var y, z, A, B, C, k, l, n, D int32
	_, _ = J, O
	E = m.G0
	c = E - 32
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	o = 0
	k = l0
	l = o
	n = o
b:
	Fn7168(m, b)
	a = m.M
	Fn7168(m, n)
	a = m.M
	Fn7168(m, l)
	a = m.M
	Fn7168(m, k)
	a = m.M
	D = -1
g:
	m.G0 = c + 32
	return D
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	g = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(F)+112))
	d = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == g {
		r = g
		goto h
	}
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if i != 0 {
		goto i
	}
	r = 1
h:
	G = Fn7239(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 27635
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G9
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+53039, c)
	a = m.M
j:
	k = g
	l = 0
	n = d
	goto b
i:
	e = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if e == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	K = m.G1
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+124945, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 125320
	goto l
m:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto a
	}
	P = m.G25
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn7232(m, x, Q)
	a = m.M
	if R == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+88))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = y
	if f == y {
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
a:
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	D = 0
	goto g
}
func Fn7277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[103])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn7369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[104])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn7488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, V, y, z, p, A, W, B int32
	var C, q, D, E, F, r, G, X, H, I, J, s, Y, t, g, K int32
	var d, L, N, O, u, P, j, Q, k, l, n, R, S, e, T, U int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 4)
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
	if v&14 != q {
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
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[105])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[106])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>8)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>18)&511, Q, u)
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
func Fn7536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[106])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn7684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[107])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn7922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn7973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[109])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn8152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[110])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn8186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, r, b, s, g, d, t, c, j, u, v, w, x, y, h, z int32
	var A, B, C, k, l, D, n, E, o, F, p, G, H, e, I, J int32
	var K, q, f int32
	var L int64
	_, _, _ = y, C, K
	i = 0
	r = m.G0
	b = r - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	s = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == i {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	d = 0
	t = Fn8187(m, l3, l1+l2<<2, b+64, d, b+76, d, g, d)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t < d {
		goto e
	}
	if c != 0 {
		goto f
	}
	j = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 56535
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, j+109862, b+48)
	a = m.M
a:
	q = m.G1
	Fn8136(m, q+56519, 1218, q+3286)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 56535
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 27635
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, e+124861, b+16)
	a = m.M
	goto a
f:
	D = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < n {
		goto g
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(E))) = n + 1
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	F = m.G5
	if 1073741823 < o {
		f = F
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	G = m.G5
	if p != 0 {
		f = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = m.G5
	f = H
	goto b
e:
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	if l2 != 0 {
		goto d
	}
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 56535
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, h+109862, b)
	a = m.M
	goto a
}
func Fn8284(m *base.Module) int32 {
	a := m.M
	var p, c, h, q, i, r, j, s, t, u, v, w, x, f, y, k int32
	var z, l, A, B, C, D, E, F, g, G, n, H, o, I, J, K int32
	var L, N, O, b, d, e int32
	_, _, _, _, _, _ = r, w, z, E, H, N
	p = m.G0
	c = p - 48
	m.G0 = c
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	r = m.Env.PyObject_GetOptionalAttr(m, q, i, c+44)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if j != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = j
		y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
		k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
		z = m.Env.PyObject_GetOptionalAttr(m, y, k, c+44)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(c)+44))
		if l != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117]))) = l
			G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
			n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
			H = m.Env.PyObject_GetOptionalAttr(m, G, n, c+44)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(c)+44))
			if o != 0 {
				b = m.G1
				d = m.G16
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = d
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = d
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = d
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = d
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = o
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = b + 1030760
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = b + 1030784
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = b + 1030540
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = b + 1030392
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = b + 1030336
				e = 0
			} else {
				I = m.Env.PyErr_Occurred(m)
				a = m.M
				if I != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
					J = m.G1
					K = m.G11
					L = *(*int32)(unsafe.Add(a, uint32(K)))
					N = m.Env.PyErr_Format(m, L, J+71504, c+32)
					a = m.M
				}
				O = m.G1
				*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124]))) = 0
				e = -1
			}
		} else {
			A = m.Env.PyErr_Occurred(m)
			a = m.M
			if A != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
				B = m.G1
				C = m.G11
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				E = m.Env.PyErr_Format(m, D, B+71504, c+16)
				a = m.M
			}
			F = m.G1
			*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117]))) = 0
			e = -1
		}
	} else {
		s = m.Env.PyErr_Occurred(m)
		a = m.M
		if s != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			t = m.G1
			u = m.G11
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			w = m.Env.PyErr_Format(m, v, t+71504, c)
			a = m.M
		}
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115]))) = 0
		e = -1
	}
	m.G0 = c + 48
	return e
}
func Fn8324(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, c, ae int32
	var d, e, af, ag, f, g, h, i int32
	b = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if b == 0 {
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	l = m.G5
	n = m.Env.PyDict_SetItem(m, b, k, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[132])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[134])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[135])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	K = m.G5
	L = m.Env.PyDict_SetItem(m, b, J, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[137])))
	P = m.G5
	Q = m.Env.PyDict_SetItem(m, b, O, P)
	a = m.M
	if Q < 0 {
		goto a
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[138])))
	T = m.G5
	U = m.Env.PyDict_SetItem(m, b, S, T)
	a = m.M
	if U < 0 {
		goto a
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[139])))
	X = m.G5
	Y = m.Env.PyDict_SetItem(m, b, W, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[140])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ad = m.Env.PyDict_SetItem(m, b, aa, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	ae = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[141])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[141])))
	f = ag
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	return c
b:
	i = m.G1
	Fn8325(m, i+95069, 1865, i+2515)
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
func Fn8374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[142])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn8574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, V, y, z, p, A, W, B int32
	var C, q, D, E, F, r, G, X, H, I, J, s, Y, t, g, K int32
	var d, L, N, O, u, P, j, Q, k, l, n, R, S, e, T, U int32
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
	L = 7
	N = 3
	O = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[143])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[144])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>(uint(N)%32))&L, int32(uint32(c)>>6)&N, h, int32(0), int32(uint32(c)>>12)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>22), Q, u)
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
func Fn8623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[144])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn8694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, i, c, j, d, k, e, l, f, n, z, o, A, p, q int32
	var r, s, t, u, v, B, w, C, D, g, E, F, G, x, h int32
	_ = G
	y = m.G0
	b = y - 32
	m.G0 = b
	if l3 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto b
	}
	Fn8693(m, l3)
	a = m.M
c:
	x = m.G1
	Fn8573(m, x+104038, 338, x+1635)
	a = m.M
	h = 0
a:
	m.G0 = b + 32
	return h
b:
	if l2 != 4 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
h:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
j:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
k:
	z = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < o {
		goto l
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = o + 1
l:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	B = m.G5
	if 1073741823 < v {
		h = B
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	C = m.G5
	if w != 0 {
		h = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = m.G5
	h = D
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 104148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
	goto c
}
func Fn8695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, i, c, j, d, k, e, l, f, n, z, o, A, p, q int32
	var r, s, t, u, v, B, w, C, D, g, E, F, G, x, h int32
	_ = G
	y = m.G0
	b = y - 32
	m.G0 = b
	if l3 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto b
	}
	Fn8693(m, l3)
	a = m.M
c:
	x = m.G1
	Fn8573(m, x+103830, 341, x+1635)
	a = m.M
	h = 0
a:
	m.G0 = b + 32
	return h
b:
	if l2 != 4 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
h:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
j:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
k:
	z = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < o {
		goto l
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = o + 1
l:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	B = m.G5
	if 1073741823 < v {
		h = B
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	C = m.G5
	if w != 0 {
		h = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = m.G5
	h = D
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 104148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
	goto c
}
func Fn8709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, b, n, g, o, h, c, p, d, q, D, j, E, r, s, k int32
	var l, F, e, t, u, v, w, x, G, y, H, I, f, J, z, A int32
	var K, L, N, B, i int32
	_, _ = J, N
	C = m.G0
	b = C - 32
	m.G0 = b
	if l3 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto c
	}
	Fn8693(m, l3)
	a = m.M
d:
	B = m.G1
	Fn8573(m, B+102868, 530, B+1635)
	a = m.M
	i = 0
a:
	m.G0 = b + 32
	return i
c:
	switch l2 + -2 {
	case 0:
		h = 0
		goto b
	case 1:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 104148
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27635
	J = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto i
	}
	z = f + 6745
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if l2 < 2 {
		goto k
	}
	A = 3
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+124861, b)
	a = m.M
	goto d
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
m:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
n:
	D = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	if h != 0 {
		k = h
		l = j
		goto o
	}
	E = m.G5
	if 1073741823 < j {
		e = E
		goto e
	}
	r = m.G5
	s = j + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	k = r
	l = s
o:
	if 1073741823 < l {
		e = k
		goto e
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = l + 1
	e = k
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	G = m.G5
	if 1073741823 < x {
		i = G
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	H = m.G5
	if y != 0 {
		i = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	I = m.G5
	i = I
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	h = g
	goto b
i:
	z = f + 7219
	goto j
k:
	A = 2
	goto l
}
func Fn8710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, i, c, j, d, k, e, l, f, n, z, o, A, p, q int32
	var r, s, t, u, v, B, w, C, D, g, E, F, G, x, h int32
	_ = G
	y = m.G0
	b = y - 32
	m.G0 = b
	if l3 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto b
	}
	Fn8693(m, l3)
	a = m.M
c:
	x = m.G1
	Fn8573(m, x+103276, 544, x+1635)
	a = m.M
	h = 0
a:
	m.G0 = b + 32
	return h
b:
	if l2 != 4 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
h:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
j:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
k:
	z = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < o {
		goto l
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = o + 1
l:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	B = m.G5
	if 1073741823 < v {
		h = B
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	C = m.G5
	if w != 0 {
		h = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = m.G5
	h = D
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 104148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
	goto c
}
func Fn8715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, i, c, j, d, k, e, l, f, n, z, o, A, p, q int32
	var r, s, t, u, v, B, w, C, D, g, E, F, G, x, h int32
	_ = G
	y = m.G0
	b = y - 32
	m.G0 = b
	if l3 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto b
	}
	Fn8693(m, l3)
	a = m.M
c:
	x = m.G1
	Fn8573(m, x+102718, 620, x+1635)
	a = m.M
	h = 0
a:
	m.G0 = b + 32
	return h
b:
	if l2 != 4 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
h:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
j:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
k:
	z = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < o {
		goto l
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = o + 1
l:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	B = m.G5
	if 1073741823 < v {
		h = B
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	C = m.G5
	if w != 0 {
		h = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = m.G5
	h = D
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 104148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+124861, b)
	a = m.M
	goto c
}
func Fn8716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, r, b, s, f, i, t, u, c, j, v, w, x, y, z, g int32
	var A, B, C, D, k, l, E, n, F, o, G, p, H, I, d, J int32
	var K, L, q, e int32
	var N int64
	_, _, _ = z, D, L
	h = 0
	r = m.G0
	b = r - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	s = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == h {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	i = 0
	t = m.G1
	u = Fn8678(m, l3, l1+l2<<2, b+64, b+76, i, f, t+37927)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u < i {
		goto e
	}
	if c != 0 {
		goto f
	}
	j = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 37927
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, j+109862, b+48)
	a = m.M
a:
	q = m.G1
	Fn8573(m, q+37896, 650, q+1635)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + 37927
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + 27635
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, d+124861, b+16)
	a = m.M
	goto a
f:
	E = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < n {
		goto g
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = n + 1
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	G = m.G5
	if 1073741823 < o {
		e = G
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	H = m.G5
	if p != 0 {
		e = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = m.G5
	e = I
	goto b
e:
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	if l2 != 0 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 37927
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, g+109862, b)
	a = m.M
	goto a
}
func Fn8717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, r, b, s, f, i, t, u, c, j, v, w, x, y, z, g int32
	var A, B, C, D, k, l, E, n, F, o, G, p, H, I, d, J int32
	var K, L, q, e int32
	var N int64
	_, _, _ = z, D, L
	h = 0
	r = m.G0
	b = r - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	s = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == h {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	i = 0
	t = m.G1
	u = Fn8678(m, l3, l1+l2<<2, b+64, b+76, i, f, t+37927)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u < i {
		goto e
	}
	if c != 0 {
		goto f
	}
	j = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 37927
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, j+109862, b+48)
	a = m.M
a:
	q = m.G1
	Fn8573(m, q+37896, 659, q+1635)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + 37927
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + 27635
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, d+124861, b+16)
	a = m.M
	goto a
f:
	E = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < n {
		goto g
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = n + 1
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	G = m.G5
	if 1073741823 < o {
		e = G
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	H = m.G5
	if p != 0 {
		e = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = m.G5
	e = I
	goto b
e:
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	if l2 != 0 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 37927
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, g+109862, b)
	a = m.M
	goto a
}
func Fn8718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, r, b, s, f, i, t, u, c, j, v, w, x, y, z, g int32
	var A, B, C, D, k, l, E, n, F, o, G, p, H, I, d, J int32
	var K, L, q, e int32
	var N int64
	_, _, _ = z, D, L
	h = 0
	r = m.G0
	b = r - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	s = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == h {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	i = 0
	t = m.G1
	u = Fn8678(m, l3, l1+l2<<2, b+64, b+76, i, f, t+37927)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u < i {
		goto e
	}
	if c != 0 {
		goto f
	}
	j = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 37927
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, j+109862, b+48)
	a = m.M
a:
	q = m.G1
	Fn8573(m, q+37896, 668, q+1635)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + 37927
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + 27635
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, d+124861, b+16)
	a = m.M
	goto a
f:
	E = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < n {
		goto g
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = n + 1
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	G = m.G5
	if 1073741823 < o {
		e = G
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	H = m.G5
	if p != 0 {
		e = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = m.G5
	e = I
	goto b
e:
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	if l2 != 0 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 37927
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, g+109862, b)
	a = m.M
	goto a
}
func Fn8816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[147])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn9174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[148])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn9548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn9712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[150])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn9942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[151])))
	if d != 0 {
		goto m
	}
	O = v
n:
	k = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[152])))
	if l4 != 0 {
		goto o
	}
	P = v
p:
	l = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&j, int32(uint32(c)>>(uint(j)%32))&j, int32(uint32(c)>>2)&j, h, int32(0), int32(uint32(c)>>7)&1023, O, k, k, J, k, k, l2, l3, l3, int32(uint32(c)>>17)&63, P, v)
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
func Fn9986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[152])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn10032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, b, o, p, q, g, F, h, d, i, r, G, s, t, H int32
	var I, J, e, u, v, K, L, N, O, j, w, x, P, Q, R, f int32
	var y, z, A, B, C, k, l, n, D int32
	_, _ = J, O
	E = m.G0
	c = E - 32
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	o = 0
	k = l0
	l = o
	n = o
b:
	Fn9929(m, b)
	a = m.M
	Fn9929(m, n)
	a = m.M
	Fn9929(m, l)
	a = m.M
	Fn9929(m, k)
	a = m.M
	D = -1
g:
	m.G0 = c + 32
	return D
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	g = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(F)+112))
	d = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == g {
		r = g
		goto h
	}
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if i != 0 {
		goto i
	}
	r = 1
h:
	G = Fn10030(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 27635
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G9
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+53039, c)
	a = m.M
j:
	k = g
	l = 0
	n = d
	goto b
i:
	e = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if e == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	K = m.G1
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+124945, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 125320
	goto l
m:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto a
	}
	P = m.G25
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn9962(m, x, Q)
	a = m.M
	if R == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+88))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = y
	if f == y {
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
a:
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	D = 0
	goto g
}
func Fn10110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[153])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn10190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, e, C, f, b, j, D, E, F, d, G, k, l, h, n, o int32
	var H, i, p, g, q, r, I, J, K, L, s, N, t, O, u, P int32
	var Q, v, w, x, y, z, c, A int32
	_ = F
	B = m.G0
	e = B - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C != 0 {
		A = 0
		goto d
	}
	if l2 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b != 0 {
		goto f
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 117444
	D = m.G41
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, j+9038, e)
	a = m.M
e:
	d = 0
	Fn10036(m, d)
	a = m.M
	Fn10036(m, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if G == d {
		c = d
		goto a
	}
	k = m.G1
	Fn10192(m)
	a = m.M
	Fn10060(m, k+35888, 78, k+1596)
	a = m.M
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10073(m, l0)
	a = m.M
	A = c
d:
	m.G0 = e + 16
	return A
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
g:
	h = b + 16
	n = -1
h:
	o = n + 1
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H <= o {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
j:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if K&16 != 0 {
		h = h + 4
		n = o
		goto h
	}
	L = m.G17
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < s {
		goto k
	}
	N = m.G17
	*(*int32)(unsafe.Add(a, uint32(N))) = s + 1
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	O = m.G17
	if 1073741823 < t {
		c = O
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	P = m.G17
	if u != 0 {
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	Q = m.G17
	c = Q
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	x = m.G18
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		c = x
		goto a
	}
	z = m.G18
	*(*int32)(unsafe.Add(a, uint32(z))) = y + 1
	c = z
	goto a
}
func Fn10283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[154])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[155])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&511, P, u)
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
func Fn10334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[155])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn10654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[156])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn10792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, V, y, z, p, A, W, B int32
	var C, q, D, E, F, r, G, X, H, I, J, s, Y, t, g, K int32
	var d, L, N, O, u, P, j, Q, k, l, n, R, S, e, T, U int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 4)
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
	if v&14 != q {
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
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[157])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[158])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>8)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>18)&255, Q, u)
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
func Fn10879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, b, o, p, q, g, F, h, d, i, r, G, s, t, H int32
	var I, J, e, u, v, K, L, N, O, j, w, x, P, Q, R, f int32
	var y, z, A, B, C, k, l, n, D int32
	_, _ = J, O
	E = m.G0
	c = E - 32
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	o = 0
	k = l0
	l = o
	n = o
b:
	Fn10776(m, b)
	a = m.M
	Fn10776(m, n)
	a = m.M
	Fn10776(m, l)
	a = m.M
	Fn10776(m, k)
	a = m.M
	D = -1
g:
	m.G0 = c + 32
	return D
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	g = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(F)+112))
	d = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == g {
		r = g
		goto h
	}
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if i != 0 {
		goto i
	}
	r = 1
h:
	G = Fn10877(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 27635
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G9
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+53039, c)
	a = m.M
j:
	k = g
	l = 0
	n = d
	goto b
i:
	e = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if e == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	K = m.G1
	L = m.G9
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+124945, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 125320
	goto l
m:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto a
	}
	P = m.G25
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn10857(m, x, Q)
	a = m.M
	if R == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+88))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = y
	if f == y {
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
a:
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	D = 0
	goto g
}
func Fn10906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[159])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[160])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&255, P, u)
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
func Fn10924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[160])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn11101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[161])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn11236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, V, y, z, p, A, W, B int32
	var C, q, D, E, F, r, G, X, H, I, J, s, Y, t, g, K int32
	var d, L, N, O, u, P, j, Q, k, l, n, R, S, e, T, U int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 4)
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
	if v&14 != q {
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
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[162])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[163])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>8)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>18)&255, Q, u)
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
func Fn11287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[163])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn11439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[164])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn11597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+25695, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[165])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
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
}
func Fn11671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, t, b, u, j, k, o, l, v, w, d, g, x, y, z, h int32
	var p, c, e, i, A, B, C, q, r, s, f int32
	var D int64
	_, _ = z, C
	n = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	u = m.G1
	D = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 86607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, i+124861, b)
	a = m.M
a:
	s = m.G1
	Fn11546(m, s+86574, 73, s+2541)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	if e == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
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
	v = m.G1
	w = Fn11665(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, v+86607, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < l {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 86607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125320
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, g+124861, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
