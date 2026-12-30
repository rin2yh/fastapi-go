//go:build !arm64 && !amd64

package p130

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129"
	"unsafe"
)

func Fn269(m *base.Module, l0 int32) int32 {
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
	g = m.Env.PyUnicode_FromFormat(m, f+81741, a)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn277(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn247(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, d, f, p, q, r, s, t, J, K, L, e, N, u, v, w int32
	var k, g, x, l, h, O, P, Q, y, n, z, A, b, o, B, C int32
	var i, R, S, T, U, V, D, E, j, F, G, H, c int32
	I = m.G0
	d = I - 16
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
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	L = m.Env.PyDict_GetItemRef(m, s, K, d+4)
	a = m.M
	if L < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	N = m.G5
	if e != N {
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
	O = m.G1
	P = m.Env.Py_EnterRecursiveCall(m, O+68568)
	a = m.M
	if P != 0 {
		b = l
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn352(m, Q, d+12, -2147483647, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		b = n
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if S&32 != 0 {
		goto k
	}
	T = m.G1
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.Env.PyErr_SetString(m, V, T+9036)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = i
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if j == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	c = b
	goto a
}
func Fn744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, n, H, I, J, o, K, i, L, c, p, q, N, O, P int32
	var r, s, Q, j, R, d, t, u, S, T, U, v, w, x, y, k int32
	var e, z, A, l, f, B, C, b, g, V, D, h, E int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch F {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
		E = 0
	}
l:
	return E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn382(m, l0)
	a = m.M
	E = h
	goto l
a:
	g = 0
	Fn315(m, g)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if V == g {
		h = g
		goto b
	}
	D = m.G1
	Fn586(m)
	a = m.M
	Fn363(m, D+71249, b, D+1587)
	a = m.M
	h = g
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return l
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return k
k:
	if l2 != 0 {
		goto m
	}
	b = 1201
	goto a
j:
	if l2 != 0 {
		goto n
	}
	b = 1200
	goto a
i:
	G = m.G5
	if l2 == G {
		goto o
	}
	n = 1198
	if l2 == 0 {
		b = n
		goto a
	}
	H = m.G1
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+22475)
	a = m.M
	b = n
	goto a
o:
	o = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = m.Env.X_PyDict_GetItem_KnownHash(m, K, i, L)
	a = m.M
	if c == 0 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	l = c
	goto c
p:
	q = m.Env.PyErr_Occurred(m)
	a = m.M
	if q == 0 {
		goto g
	}
	N = m.G15
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_GivenExceptionMatches(m, q, O)
	a = m.M
	if P != 0 {
		goto q
	}
	b = 1200
	goto a
g:
	r = Fn366(m, i)
	a = m.M
	if r != 0 {
		l = r
		goto c
	}
	b = 1200
	goto a
q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
n:
	s = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d = m.Env.X_PyDict_GetItem_KnownHash(m, Q, j, R)
	a = m.M
	if d == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		k = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	k = d
	goto e
r:
	u = m.Env.PyErr_Occurred(m)
	a = m.M
	if u == 0 {
		goto h
	}
	S = m.G15
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_GivenExceptionMatches(m, u, T)
	a = m.M
	if U != 0 {
		goto s
	}
	b = 1201
	goto a
h:
	v = Fn366(m, j)
	a = m.M
	if v != 0 {
		k = v
		goto e
	}
	b = 1201
	goto a
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
m:
	w = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
		h = w
		goto b
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = x + 1
	h = y
	goto b
}
func Fn839(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn768(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn1068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, d, f, p, q, r, s, t, J, K, L, e, N, u, v, w int32
	var k, g, x, l, h, O, P, Q, y, n, z, A, b, o, B, C int32
	var i, R, S, T, U, V, D, E, j, F, G, H, c int32
	I = m.G0
	d = I - 16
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
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	L = m.Env.PyDict_GetItemRef(m, s, K, d+4)
	a = m.M
	if L < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	N = m.G5
	if e != N {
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
	O = m.G1
	P = m.Env.Py_EnterRecursiveCall(m, O+68568)
	a = m.M
	if P != 0 {
		b = l
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn949(m, Q, d+12, -2147483647, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		b = n
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if S&32 != 0 {
		goto k
	}
	T = m.G1
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.Env.PyErr_SetString(m, V, T+9036)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = i
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if j == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	c = b
	goto a
}
func Fn1330(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn1223(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn1539(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn1509(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn1633(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn1601(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn1681(m *base.Module) int32 {
	a := m.M
	var w, b, d, x, y, l, e, z, A, n, f, B, C, o, g, D int32
	var E, p, h, F, G, q, i, H, I, r, j, J, K, s, k, L int32
	var N, t, c, O, P, Q, R, S, T, U, V, W, X, u, v int32
	var Y int64
	w = m.G0
	b = w - 48
	m.G0 = b
	d = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))) = n
	if n == 0 {
		goto a
	}
	f = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))) = o
	if o == 0 {
		goto a
	}
	g = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = p
	if p == 0 {
		goto a
	}
	h = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))) = q
	if q == 0 {
		goto a
	}
	i = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))) = r
	if r == 0 {
		goto a
	}
	j = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24]))) = s
	if s == 0 {
		goto a
	}
	k = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26]))) = t
	if t == 0 {
		goto a
	}
	c = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(Y, int64(32))
	u = m.Env.PyTuple_FromArray(m, b, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = u
	if u != 0 {
		v = 0
		goto b
	}
a:
	v = -1
b:
	m.G0 = b + 48
	return v
}
func Fn1713(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn1695(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn1789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, q, J, b, K, L, N, r, O, P, n, d, s, Q, j, R int32
	var S, T, U, V, e, t, W, f, u, v, w, x, y, X, Y, Z int32
	var z, A, B, aa, ab, C, o, g, D, ac, k, ad, ae, af, ag, ah int32
	var l, E, p, ai, h, F, i, G, H, c int32
	if l1 == 0 {
		goto b
	}
	I = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[40])))
	J = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, l1, q, J)
	a = m.M
	if b != 0 {
		goto g
	}
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto b
	}
	m.Env.PyErr_WriteUnraisable(m, int32(0))
	a = m.M
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if N&4 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r < 1 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	n = l0 + 16
	d = P
	s = r
h:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	j = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if d != 0 {
		goto i
	}
	e = j
d:
	t = s + -1
	if t != 0 {
		n = n + 4
		d = e
		s = t
		goto h
	}
	W = m.G8
	if e != 0 {
		goto j
	}
	f = W
k:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	return f
a:
	return c
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 1
l:
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	Z = m.Env.PyDict_DelItem(m, l1, Y)
	a = m.M
	if -1 < Z {
		goto m
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
c:
	v = m.G8
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		c = v
		goto a
	}
	x = m.G8
	*(*int32)(unsafe.Add(a, uint32(x))) = w + 1
	c = x
	goto a
i:
	R = m.Env.PyType_IsSubtype(m, d, j)
	a = m.M
	if R != 0 {
		e = d
		goto d
	}
	S = m.Env.PyType_IsSubtype(m, j, d)
	a = m.M
	if S != 0 {
		e = j
		goto d
	}
	T = m.G1
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.Env.PyErr_SetString(m, V, T+16647)
	a = m.M
	return 0
j:
	f = e
	goto k
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if !(ab <= -1) {
		return b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C < 1 {
		p = b
		goto n
	}
	o = l0 + 16
	g = b
	D = C
o:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if g != 0 {
		goto p
	}
	l = k
e:
	E = D + -1
	if E != 0 {
		o = o + 4
		g = l
		D = E
		goto o
	}
	p = l
n:
	ai = m.G8
	if p != 0 {
		goto q
	}
	h = ai
r:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		i = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	i = h
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		c = i
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
p:
	ad = m.Env.PyType_IsSubtype(m, g, k)
	a = m.M
	if ad != 0 {
		l = g
		goto e
	}
	ae = m.Env.PyType_IsSubtype(m, k, g)
	a = m.M
	if ae != 0 {
		l = k
		goto e
	}
	af = m.G1
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+16647)
	a = m.M
	i = 0
	goto f
q:
	h = p
	goto r
}
func Fn1862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, d, f, p, q, r, s, t, J, K, L, e, N, u, v, w int32
	var k, g, x, l, h, O, P, Q, y, n, z, A, b, o, B, C int32
	var i, R, S, T, U, V, D, E, j, F, G, H, c int32
	I = m.G0
	d = I - 16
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
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[41])))
	L = m.Env.PyDict_GetItemRef(m, s, K, d+4)
	a = m.M
	if L < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	N = m.G5
	if e != N {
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
	O = m.G1
	P = m.Env.Py_EnterRecursiveCall(m, O+68568)
	a = m.M
	if P != 0 {
		b = l
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn1785(m, Q, d+12, -2147483647, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		b = n
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if S&32 != 0 {
		goto k
	}
	T = m.G1
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.Env.PyErr_SetString(m, V, T+9036)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = i
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if j == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	c = b
	goto a
}
func Fn2031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, S, l, b, g, n, T, o, p, h, q, r, s, i, t, u int32
	var U, j, e, c, v, V, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, k, K, L, d, N, O, P, Q, f int32
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[42])))
	if l3 != 0 {
		goto f
	}
	l = l0
g:
	b = m.Env.PyImport_GetModule(m, l)
	a = m.M
	if b == 0 {
		goto h
	}
	g = l1
	n = l2
i:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	o = m.Env.PyObject_HasAttrWithError(m, b, T)
	a = m.M
	if o != 0 {
		goto j
	}
	p = 6
k:
	if o == -1 {
		goto l
	}
	h = p
m:
	if h == 0 {
		goto n
	}
	switch h + -5 {
	default:
	case 1:
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r <= 1073741823 {
		goto p
	}
	return 0
b:
	return f
e:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	f = Q
	goto b
c:
	j = 0
	e = m.Env.PyFrozenDict_New(m, j)
	a = m.M
	if e == j {
		f = j
		goto b
	}
	c = m.Env.PyList_New(m, l2)
	a = m.M
	if c != 0 {
		goto q
	}
	d = 0
d:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		f = d
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		f = d
		goto b
	}
	P = e
	Q = d
	goto e
h:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto c
	}
	return 0
f:
	l = l3
	goto g
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto c
r:
	return b
n:
	q = n + -1
	if q != 0 {
		g = g + 4
		n = q
		goto i
	}
	goto r
j:
	p = 0
	goto k
l:
	h = 5
	goto m
p:
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	i = 0
	if s == i {
		P = b
		Q = i
		goto e
	}
	f = i
	goto b
q:
	v = l2 << 2
	if v == 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, V, l1, v)
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
t:
	if l2 == 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
u:
	if l2 == 2 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
v:
	if l2 == 3 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
w:
	if l2 == 4 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
x:
	if l2 == 5 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = H + 1
y:
	if l2 == 6 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
a:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, S, e, c, int32(1))
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		d = k
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		d = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto d
}
func Fn2076(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[43])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn2059(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn2156(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn2138(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn2203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, q, J, b, K, L, N, r, O, P, n, d, s, Q, j, R int32
	var S, T, U, V, e, t, W, f, u, v, w, x, y, X, Y, Z int32
	var z, A, B, aa, ab, C, o, g, D, ac, k, ad, ae, af, ag, ah int32
	var l, E, p, ai, h, F, i, G, H, c int32
	if l1 == 0 {
		goto b
	}
	I = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	J = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, l1, q, J)
	a = m.M
	if b != 0 {
		goto g
	}
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto b
	}
	m.Env.PyErr_WriteUnraisable(m, int32(0))
	a = m.M
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if N&4 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r < 1 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	n = l0 + 16
	d = P
	s = r
h:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	j = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if d != 0 {
		goto i
	}
	e = j
d:
	t = s + -1
	if t != 0 {
		n = n + 4
		d = e
		s = t
		goto h
	}
	W = m.G8
	if e != 0 {
		goto j
	}
	f = W
k:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	return f
a:
	return c
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 1
l:
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[45])))
	Z = m.Env.PyDict_DelItem(m, l1, Y)
	a = m.M
	if -1 < Z {
		goto m
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
c:
	v = m.G8
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		c = v
		goto a
	}
	x = m.G8
	*(*int32)(unsafe.Add(a, uint32(x))) = w + 1
	c = x
	goto a
i:
	R = m.Env.PyType_IsSubtype(m, d, j)
	a = m.M
	if R != 0 {
		e = d
		goto d
	}
	S = m.Env.PyType_IsSubtype(m, j, d)
	a = m.M
	if S != 0 {
		e = j
		goto d
	}
	T = m.G1
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.Env.PyErr_SetString(m, V, T+16647)
	a = m.M
	return 0
j:
	f = e
	goto k
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if !(ab <= -1) {
		return b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C < 1 {
		p = b
		goto n
	}
	o = l0 + 16
	g = b
	D = C
o:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if g != 0 {
		goto p
	}
	l = k
e:
	E = D + -1
	if E != 0 {
		o = o + 4
		g = l
		D = E
		goto o
	}
	p = l
n:
	ai = m.G8
	if p != 0 {
		goto q
	}
	h = ai
r:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		i = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	i = h
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		c = i
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
p:
	ad = m.Env.PyType_IsSubtype(m, g, k)
	a = m.M
	if ad != 0 {
		l = g
		goto e
	}
	ae = m.Env.PyType_IsSubtype(m, k, g)
	a = m.M
	if ae != 0 {
		l = k
		goto e
	}
	af = m.G1
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+16647)
	a = m.M
	i = 0
	goto f
q:
	h = p
	goto r
}
func Fn2301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, d, f, p, q, r, s, t, J, K, L, e, N, u, v, w int32
	var k, g, x, l, h, O, P, Q, y, n, z, A, b, o, B, C int32
	var i, R, S, T, U, V, D, E, j, F, G, H, c int32
	I = m.G0
	d = I - 16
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
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[46])))
	L = m.Env.PyDict_GetItemRef(m, s, K, d+4)
	a = m.M
	if L < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	N = m.G5
	if e != N {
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
	O = m.G1
	P = m.Env.Py_EnterRecursiveCall(m, O+68568)
	a = m.M
	if P != 0 {
		b = l
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn2205(m, Q, d+12, -2147483647, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		b = n
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if S&32 != 0 {
		goto k
	}
	T = m.G1
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.Env.PyErr_SetString(m, V, T+9036)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = i
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if j == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	c = b
	goto a
}
func Fn2397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, A, l, B, C, D, E, n, F, f, h, o, p, q, r, s int32
	var e, t, i, j, k, G, H, u, v, I, J, K, L, N, O, P int32
	var w, Q, R, S, T, U, x, V, W, X, Y, b, Z, aa, ab, ac int32
	var ad, g, y, z, c, ae, af int32
	var ag, ah float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G27
	if d != A {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G27
	if l != B {
		goto f
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(ag, ah) != 0 {
		goto c
	}
	return 1
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(ae-af == 0)
a:
	return c
c:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
e:
	E = m.G26
	if d != E {
		goto i
	}
	if l0 == l1 {
		c = 1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = m.G26
	if n != F {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != h {
		goto k
	}
	e = int32(uint32(f) >> 3)
l:
	if e == 0 {
		c = 1
		goto a
	}
	if e == 1 {
		goto g
	}
	t = e<<2 + 8
	i = l0 + t
	j = l1 + t
	k = e
m:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	u = G - H
	if uint32(k) < 2 {
		goto n
	}
	v = -4
	if u == 0 {
		i = i + v
		j = j + v
		k = k + -1
		goto m
	}
n:
	return base.B2i32(u == 0)
f:
	C = m.G26
	if l != C {
		goto b
	}
	D = Fn2398(m, l0, l1)
	a = m.M
	return D
i:
	K = m.G10
	if d != K {
		goto o
	}
	if l0 != l1 {
		goto p
	}
	return 1
j:
	I = m.G27
	if n != I {
		goto b
	}
	J = Fn2399(m, l0, l1)
	a = m.M
	return J
k:
	o = 3
	p = f & o
	if p != h&o {
		goto c
	}
	q = 0
	r = 3
	s = int32(uint32(f) >> (uint(r) % 32))
	if base.B2i32(s-int32(uint32(h)>>(uint(r)%32)) != q)&base.B2i32(p != 1) != 0 {
		c = q
		goto a
	}
	e = s
	goto l
o:
	P = m.G32
	if d != P {
		goto q
	}
	if l0 != l1 {
		goto r
	}
	return 1
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G10
	if L != N {
		goto b
	}
	O = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(O != 0)
q:
	U = m.G41
	if d != U {
		goto b
	}
	if l0 != l1 {
		goto s
	}
	return 1
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = m.G32
	if w == Q {
		R = Fn2400(m, l0, l1)
		a = m.M
		return R
	}
	S = m.G41
	if w != S {
		goto b
	}
	T = Fn2401(m, l0, l1)
	a = m.M
	return T
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = m.G41
	if x == V {
		W = Fn2402(m, l0, l1)
		a = m.M
		return W
	}
	X = m.G32
	if x != X {
		goto b
	}
	Y = Fn2403(m, l0, l1)
	a = m.M
	return Y
h:
	Z = m.G11
	if b == Z {
		goto d
	}
	aa = m.G12
	if b == aa {
		goto d
	}
	ab = m.G5
	if b != ab {
		goto t
	}
d:
	ac = m.G11
	g = base.B2i32(b == ac)
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		c = g
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return g
t:
	ad = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	g = ad
	goto u
}
func Fn2535(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[47])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn2517(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn2662(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[48])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn2635(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn2819(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn2741(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn3024(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[50])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn2989(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn3128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn3134(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[51])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn3113(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn3198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn3204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, d, f, p, q, r, s, t, J, K, L, e, N, u, v, w int32
	var k, g, x, l, h, O, P, Q, y, n, z, A, b, o, B, C int32
	var i, R, S, T, U, V, D, E, j, F, G, H, c int32
	I = m.G0
	d = I - 16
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
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[52])))
	L = m.Env.PyDict_GetItemRef(m, s, K, d+4)
	a = m.M
	if L < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	N = m.G5
	if e != N {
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
	O = m.G1
	P = m.Env.Py_EnterRecursiveCall(m, O+68568)
	a = m.M
	if P != 0 {
		b = l
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn3178(m, Q, d+12, -2147483647, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		b = n
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if S&32 != 0 {
		goto k
	}
	T = m.G1
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.Env.PyErr_SetString(m, V, T+9036)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = i
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if j == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	c = b
	goto a
}
func Fn3384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn3390(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn3324(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn3592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn3598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, d, f, p, q, r, s, t, J, K, L, e, N, u, v, w int32
	var k, g, x, l, h, O, P, Q, y, n, z, A, b, o, B, C int32
	var i, R, S, T, U, V, D, E, j, F, G, H, c int32
	I = m.G0
	d = I - 16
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
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[54])))
	L = m.Env.PyDict_GetItemRef(m, s, K, d+4)
	a = m.M
	if L < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	N = m.G5
	if e != N {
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
	O = m.G1
	P = m.Env.Py_EnterRecursiveCall(m, O+68568)
	a = m.M
	if P != 0 {
		b = l
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn3502(m, Q, d+12, -2147483647, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		b = n
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if S&32 != 0 {
		goto k
	}
	T = m.G1
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.Env.PyErr_SetString(m, V, T+9036)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = i
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if j == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	c = b
	goto a
}
func Fn3832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn3838(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[55])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn3774(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn3944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn3950(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[56])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn3901(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn4100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn4106(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[57])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn4088(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn4141(m *base.Module) int32 {
	a := m.M
	var x, b, k, d, c, y, z, A, B, l, C, D, E, F, G, H int32
	var I, n, g, J, K, L, N, O, o, f, P, Q, R, S, T, U int32
	var V, p, e, W, X, Y, Z, q, aa, ab, ac, ad, r, s, t, i int32
	var u, j, v, w, h int32
	x = m.G0
	b = x - 64
	m.G0 = b
	k = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		h = k
		goto a
	}
	c = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	n = Fn4152(m, b+12, b+16, F, G, H, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = n
	if n == 0 {
		goto b
	}
	g = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	o = Fn4152(m, b+8, b+16, L, N, O, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74]))) = o
	if o == 0 {
		goto b
	}
	f = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	p = Fn4152(m, b+4, b+16, T, U, V, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))) = p
	if p == 0 {
		goto b
	}
	e = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	r = Fn4152(m, b, b+16, ab, ac, ad, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88]))) = r
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		h = 0
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	i = 0
	if t == i {
		w = i
		goto c
	}
	h = i
a:
	m.G0 = b + 64
	return h
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = w
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		h = k
		goto a
	}
	j = -1
	v = u + j
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		h = j
		goto a
	}
	w = j
	goto c
}
func Fn4228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn4234(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[89])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn4180(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn4358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn4364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, d, f, p, q, r, s, t, J, K, L, e, N, u, v, w int32
	var k, g, x, l, h, O, P, Q, y, n, z, A, b, o, B, C int32
	var i, R, S, T, U, V, D, E, j, F, G, H, c int32
	I = m.G0
	d = I - 16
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
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[90])))
	L = m.Env.PyDict_GetItemRef(m, s, K, d+4)
	a = m.M
	if L < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	N = m.G5
	if e != N {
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
	O = m.G1
	P = m.Env.Py_EnterRecursiveCall(m, O+68568)
	a = m.M
	if P != 0 {
		b = l
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn4294(m, Q, d+12, -2147483647, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		b = n
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if S&32 != 0 {
		goto k
	}
	T = m.G1
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.Env.PyErr_SetString(m, V, T+9036)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = i
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if j == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	c = b
	goto a
}
func Fn4489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn4495(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn4416(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn4564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn4570(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[92])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn4542(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn4740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn4746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, d, f, p, q, r, s, t, J, K, L, e, N, u, v, w int32
	var k, g, x, l, h, O, P, Q, y, n, z, A, b, o, B, C int32
	var i, R, S, T, U, V, D, E, j, F, G, H, c int32
	I = m.G0
	d = I - 16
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
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[93])))
	L = m.Env.PyDict_GetItemRef(m, s, K, d+4)
	a = m.M
	if L < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	N = m.G5
	if e != N {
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
	O = m.G1
	P = m.Env.Py_EnterRecursiveCall(m, O+68568)
	a = m.M
	if P != 0 {
		b = l
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn4644(m, Q, d+12, -2147483647, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		b = n
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if S&32 != 0 {
		goto k
	}
	T = m.G1
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.Env.PyErr_SetString(m, V, T+9036)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = i
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if j == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	c = b
	goto a
}
func Fn4954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn4960(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[94])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn4943(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn5087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn5093(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[95])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn5017(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn5194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn5200(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn5171(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn5341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn5347(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[97])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn5257(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn5474(m *base.Module, l0 int32) {
	a := m.M
	var D, E, F, G, H, I, J, b, k, l, c, n, o, d, p, q int32
	var e, r, s, f, t, u, g, v, w, h, x, y, i, z, A, K int32
	var B, j, L, C, N int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+196))
	if E == 0 {
		goto a
	}
	F = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if F != 0 {
		goto a
	}
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if I != G+2895 {
		goto a
	}
	J = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if J != 0 {
		goto j
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	K = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[98])))
	if 7 < j {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if L != 40 {
		goto k
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[98]))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(C+800916+j<<2+836))) = l0
	return
j:
	return
k:
	N = *(*int32)(unsafe.Add(a, uint32(B)+160))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto j
}
func Fn5495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn5501(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn5420(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn5647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn5653(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[100])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn5592(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn5795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn5801(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[101])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn5747(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn5948(m *base.Module, l0 int32) {
	a := m.M
	var D, E, F, G, H, I, J, b, k, l, c, n, o, d, p, q int32
	var e, r, s, f, t, u, g, v, w, h, x, y, i, z, A, K int32
	var B, j, L, C, N int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+196))
	if E == 0 {
		goto a
	}
	F = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if F != 0 {
		goto a
	}
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if I != G+3158 {
		goto a
	}
	J = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if J != 0 {
		goto j
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	K = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
	if 7 < j {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if L != 40 {
		goto k
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[102]))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(C+803732+j<<2+1108))) = l0
	return
j:
	return
k:
	N = *(*int32)(unsafe.Add(a, uint32(B)+160))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto j
}
func Fn5977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn5983(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[103])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn5873(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn6119(m *base.Module, l0 int32) {
	a := m.M
	var D, E, F, G, H, I, J, b, k, l, c, n, o, d, p, q int32
	var e, r, s, f, t, u, g, v, w, h, x, y, i, z, A, K int32
	var B, j, L, C, N int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+196))
	if E == 0 {
		goto a
	}
	F = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if F != 0 {
		goto a
	}
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if I != G+3272 {
		goto a
	}
	J = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if J != 0 {
		goto j
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	K = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[104])))
	if 7 < j {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if L != 40 {
		goto k
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[104]))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(C+805076+j<<2+424))) = l0
	return
j:
	return
k:
	N = *(*int32)(unsafe.Add(a, uint32(B)+160))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto j
}
func Fn6128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn6134(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[105])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+68568)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn6093(m, P, d+12, -2147483647)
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
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+9036)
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
func Fn6244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn6423(m *base.Module, l0 int32) {
	a := m.M
	var D, E, F, G, H, I, J, b, k, l, c, n, o, d, p, q int32
	var e, r, s, f, t, u, g, v, w, h, x, y, i, z, A, K int32
	var B, j, L, C, N int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+196))
	if E == 0 {
		goto a
	}
	F = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if F != 0 {
		goto a
	}
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if I != G+3414 {
		goto a
	}
	J = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if J != 0 {
		goto j
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	K = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[106])))
	if 7 < j {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if L != 40 {
		goto k
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106]))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(C+806180+j<<2+2720))) = l0
	return
j:
	return
k:
	N = *(*int32)(unsafe.Add(a, uint32(B)+160))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto j
}
func Fn6498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn6504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, d, f, p, q, r, s, t, J, K, L, e, N, u, v, w int32
	var k, g, x, l, h, O, P, Q, y, n, z, A, b, o, B, C int32
	var i, R, S, T, U, V, D, E, j, F, G, H, c int32
	I = m.G0
	d = I - 16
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
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[107])))
	L = m.Env.PyDict_GetItemRef(m, s, K, d+4)
	a = m.M
	if L < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	N = m.G5
	if e != N {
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
	O = m.G1
	P = m.Env.Py_EnterRecursiveCall(m, O+68568)
	a = m.M
	if P != 0 {
		b = l
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn6326(m, Q, d+12, -2147483647, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		b = n
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if S&32 != 0 {
		goto k
	}
	T = m.G1
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.Env.PyErr_SetString(m, V, T+9036)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = i
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if j == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	c = b
	goto a
}
func Fn6754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn6847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn7097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn7245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn7374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn7597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn7813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn7987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn8222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn8363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn8473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn8642(m *base.Module, l0 int32) {
	a := m.M
	var D, E, F, G, H, I, J, b, k, l, c, n, o, d, p, q int32
	var e, r, s, f, t, u, g, v, w, h, x, y, i, z, A, K int32
	var B, j, L, C, N int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+196))
	if E == 0 {
		goto a
	}
	F = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if F != 0 {
		goto a
	}
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if I != G+4702 {
		goto a
	}
	J = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if J != 0 {
		goto j
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	K = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[108])))
	if 7 < j {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if L != 48 {
		goto k
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[108]))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(C+827732+j<<2+3120))) = l0
	return
j:
	return
k:
	N = *(*int32)(unsafe.Add(a, uint32(B)+160))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto j
}
func Fn8657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn8932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn9137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn9306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn9312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, d, f, p, q, r, s, t, J, K, L, e, N, u, v, w int32
	var k, g, x, l, h, O, P, Q, y, n, z, A, b, o, B, C int32
	var i, R, S, T, U, V, D, E, j, F, G, H, c int32
	I = m.G0
	d = I - 16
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
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[109])))
	L = m.Env.PyDict_GetItemRef(m, s, K, d+4)
	a = m.M
	if L < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	N = m.G5
	if e != N {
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
	O = m.G1
	P = m.Env.Py_EnterRecursiveCall(m, O+68568)
	a = m.M
	if P != 0 {
		b = l
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn9204(m, Q, d+12, -2147483647, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		b = n
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if S&32 != 0 {
		goto k
	}
	T = m.G1
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.Env.PyErr_SetString(m, V, T+9036)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = i
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if j == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	c = b
	goto a
}
func Fn9593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn9641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, A, l, B, C, D, E, n, F, f, h, o, p, q, r, s int32
	var e, t, i, j, k, G, H, u, v, I, J, K, L, N, O, P int32
	var w, Q, R, S, T, U, x, V, W, X, Y, b, Z, aa, ab, ac int32
	var ad, g, y, z, c, ae, af int32
	var ag, ah float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G27
	if d != A {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G27
	if l != B {
		goto f
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(ag, ah) != 0 {
		goto c
	}
	return 1
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(ae-af == 0)
a:
	return c
c:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
e:
	E = m.G26
	if d != E {
		goto i
	}
	if l0 == l1 {
		c = 1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = m.G26
	if n != F {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != h {
		goto k
	}
	e = int32(uint32(f) >> 3)
l:
	if e == 0 {
		c = 1
		goto a
	}
	if e == 1 {
		goto g
	}
	t = e<<2 + 8
	i = l0 + t
	j = l1 + t
	k = e
m:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	u = G - H
	if uint32(k) < 2 {
		goto n
	}
	v = -4
	if u == 0 {
		i = i + v
		j = j + v
		k = k + -1
		goto m
	}
n:
	return base.B2i32(u == 0)
f:
	C = m.G26
	if l != C {
		goto b
	}
	D = Fn9650(m, l0, l1)
	a = m.M
	return D
i:
	K = m.G10
	if d != K {
		goto o
	}
	if l0 != l1 {
		goto p
	}
	return 1
j:
	I = m.G27
	if n != I {
		goto b
	}
	J = Fn9651(m, l0, l1)
	a = m.M
	return J
k:
	o = 3
	p = f & o
	if p != h&o {
		goto c
	}
	q = 0
	r = 3
	s = int32(uint32(f) >> (uint(r) % 32))
	if base.B2i32(s-int32(uint32(h)>>(uint(r)%32)) != q)&base.B2i32(p != 1) != 0 {
		c = q
		goto a
	}
	e = s
	goto l
o:
	P = m.G32
	if d != P {
		goto q
	}
	if l0 != l1 {
		goto r
	}
	return 1
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G10
	if L != N {
		goto b
	}
	O = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(O != 0)
q:
	U = m.G41
	if d != U {
		goto b
	}
	if l0 != l1 {
		goto s
	}
	return 1
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = m.G32
	if w == Q {
		R = Fn9652(m, l0, l1)
		a = m.M
		return R
	}
	S = m.G41
	if w != S {
		goto b
	}
	T = Fn9653(m, l0, l1)
	a = m.M
	return T
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = m.G41
	if x == V {
		W = Fn9654(m, l0, l1)
		a = m.M
		return W
	}
	X = m.G32
	if x != X {
		goto b
	}
	Y = Fn9655(m, l0, l1)
	a = m.M
	return Y
h:
	Z = m.G11
	if b == Z {
		goto d
	}
	aa = m.G12
	if b == aa {
		goto d
	}
	ab = m.G5
	if b != ab {
		goto t
	}
d:
	ac = m.G11
	g = base.B2i32(b == ac)
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		c = g
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return g
t:
	ad = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	g = ad
	goto u
}
func Fn9928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn10051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn10163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn10239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn10358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
func Fn10502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+14952)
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
