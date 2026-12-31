//go:build !arm64 && !amd64

package p162

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p161"
	"unsafe"
)

func Fn301(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn302(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+26 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn408(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn417(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn416(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+176 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn585(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn638(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn639(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+216 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn703(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn709(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn708(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn798(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn799(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+310 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn924(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn932(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn931(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn1231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+566 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1232(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn1237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1240(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn1239(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn1254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var w, f, l, g, n, x, y, h, i, b, z, A, j, B, C, D int32
	var E, F, G, H, o, c, p, I, d, q, r, s, t, J, k, u int32
	var v, e int32
	_ = H
	w = m.G0
	f = w - 16
	m.G0 = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if n == 0 {
		goto e
	}
	if l5 != 0 {
		goto g
	}
	if l3 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = x
	b = 0
f:
	if l4 == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = z
j:
	c = 0
	p = o
k:
	I = m.G5
	d = m.Env.PySlice_New(m, i, p, I)
	a = m.M
	if b == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if c == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if d == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		e = k
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = k
b:
	m.G0 = f + 16
	return e
a:
	e = 0
	goto b
e:
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	E = m.G1
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, E+71830, f)
	a = m.M
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, B)
	a = m.M
	e = C
	goto b
h:
	y = m.G5
	if l6 == 0 {
		i = y
		b = 0
		goto f
	}
	h = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if h == 0 {
		goto a
	}
	i = h
	b = h
	goto f
i:
	A = m.G5
	if l7 == 0 {
		o = A
		goto j
	}
	j = m.Env.PyLong_FromSsize_t(m, l2)
	a = m.M
	if j != 0 {
		c = j
		p = j
		goto k
	}
	Fn1179(m, b)
	a = m.M
	goto a
}
func Fn1349(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn1350(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn1405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+625 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1406(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn1410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1414(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn1413(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn1507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+703 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1508(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn1512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1515(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn1514(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn1585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+745 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1586(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn1591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1594(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn1593(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn1702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+796 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1703(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[8])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1710(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn1709(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn1810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+850 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1811(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn1815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1818(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn1817(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn1879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+887 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1880(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn1883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1887(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn1886(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn1932(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn1933(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn1998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+928 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1999(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn2002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn2005(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn2004(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn2089(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn2090(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn2157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1012 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2158(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn2163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn2186(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn2185(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn2284(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn2285(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn2353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1107 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2354(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[13])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn2360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn2364(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn2363(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn2471(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn2472(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn2541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1228 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2542(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn2547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn2550(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn2549(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn2609(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn2610(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn2691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1303 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2692(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn2696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn2700(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn2699(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn2885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1445 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2886(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn2889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn2893(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn2892(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn2943(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn2944(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn3007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1495 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3008(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn3011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn3015(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn3014(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn3079(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn3080(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn3147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1565 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3148(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn3152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn3155(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn3154(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn3226(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, f, k, C, l, n, c, D, E, o, p, q, r, b, s, F int32
	var g, G, H, t, I, h, u, v, d, w, x, y, z, A, B, e int32
	var i int64
	_ = D
	j = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	if k < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if C != 24 {
		goto c
	}
	l = m.G1
	n = k + -1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))) = n
	c = *(*int32)(unsafe.Add(a, uint32(l+935204+n<<2)+600))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	D = m.Env.PyObject_Init(m, c, f)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	b = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
f:
	F = m.G2
	g = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	h = Fn3235(m, G, F+1645, H, b, t, t, I)
	a = m.M
	if h == 0 {
		d = b
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		e = h
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		A = h
		B = b
		goto d
	}
	e = h
a:
	return e
d:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = A
	goto a
b:
	w = m.G1
	Fn3230(m, w+33956, 15, w+1058)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		e = 0
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	z = 0
	if y != 0 {
		e = z
		goto a
	}
	A = z
	B = d
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(f)+152))
	o = m.T0[E].(func(*base.Module, int32, int32) int32)(m, f, 0)
	a = m.M
	if o != 0 {
		b = o
		goto e
	}
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		d = p
		goto b
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	d = r
	goto b
}
func Fn3338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1658 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3339(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn3345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn3348(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn3347(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn3416(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn3417(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn3493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1754 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3494(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn3501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn3504(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn3503(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn3572(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn3573(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1845 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3648(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn3655(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn3654(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn3760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1941 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3761(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn3763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, F, G, k, l, n, e, o, p, f, g, d, H, q, I int32
	var h, r, s, t, i, u, J, v, w, K, x, L, y, z, A, j int32
	var N, B, O, P, C, D, Q, R, S, T, b int32
	_ = S
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = m.G33
	if F != G {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != H {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != I {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	L = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn3766(m, l0, l1, l2, l3)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != O {
		goto p
	}
	P = Fn3765(m, B, l0)
	a = m.M
	if P != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	J = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = J
	goto j
h:
	u = 20
	goto i
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = K
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 17719
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn3969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2012 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3970(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[29])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn3974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn3978(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn3977(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn4136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2156 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4137(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[30])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn4140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn4144(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn4143(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn4228(m *base.Module, l0 int32) int32 {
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
	y = m.G32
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
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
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
	F = Fn4163(m, b, c+8, -2147483647)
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
func Fn4293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2226 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4294(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[32])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn4299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn4302(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn4301(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn4446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2331 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4447(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn4452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn4455(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn4454(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn4517(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn4518(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn4581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2420 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4582(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn4585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn4588(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn4587(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2550 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4917(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[35])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn5117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2793 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5118(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[36])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn5164(m *base.Module) int32 {
	a := m.M
	var t, b, j, c, d, u, v, w, x, y, z, A, k, e, B, C int32
	var D, E, F, G, l, f, H, I, J, K, L, N, n, o, p, h int32
	var q, i, r, s, g int32
	t = m.G0
	b = t - 32
	m.G0 = b
	j = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		g = j
		goto a
	}
	d = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	k = Fn5173(m, b+16, b+20, y, z, A, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))) = k
	if k == 0 {
		goto b
	}
	e = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	l = Fn5173(m, b+12, b+20, E, F, G, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))) = l
	if l == 0 {
		goto b
	}
	f = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	n = Fn5173(m, b+8, b+20, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))) = n
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		g = 0
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	h = 0
	if p == h {
		s = h
		goto c
	}
	g = h
a:
	m.G0 = b + 32
	return g
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = s
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		g = j
		goto a
	}
	i = -1
	r = q + i
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		g = i
		goto a
	}
	s = i
	goto c
}
func Fn5270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2839 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5271(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[54])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn5344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2912 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5345(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[55])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn5476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2958 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5477(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[56])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn5561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+3032 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5562(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[57])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn5628(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn5629(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn5682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+3069 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5683(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[58])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn5738(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn5739(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn5814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+3134 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5815(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[59])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn5934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+3221 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5935(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[60])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn6035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+3282 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6036(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[61])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn6145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+3336 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6146(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[62])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn6679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+3506 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6680(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[63])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn6772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, h, l, C, n, o, b, D, E, p, q, r, s, c, j, t int32
	var F, e, G, H, I, J, K, i, u, v, f, w, x, y, z, A int32
	var B, g int32
	var d int64
	_ = D
	k = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	if l < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if C != 48 {
		goto c
	}
	n = m.G1
	o = l + -1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65]))) = o
	b = *(*int32)(unsafe.Add(a, uint32(n+961620+o<<2)+uint32(_consts[71])))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	D = m.Env.PyObject_Init(m, b, h)
	a = m.M
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	c = b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
f:
	F = m.G2
	e = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	i = Fn6695(m, G, F+3525, H, c, I, J, K)
	a = m.M
	if i == 0 {
		f = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		g = i
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		A = c
		B = i
		goto d
	}
	g = i
a:
	return g
d:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	g = B
	goto a
b:
	w = m.G1
	Fn6255(m, w+44389, 665, w+2714)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		g = 0
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	z = 0
	if y != 0 {
		g = z
		goto a
	}
	A = f
	B = z
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(h)+152))
	p = m.T0[E].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	if p != 0 {
		c = p
		goto e
	}
	q = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
		f = q
		goto b
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(s))) = r + 1
	f = s
	goto b
}
func Fn6906(m *base.Module, l0 int32) float64 {
	a := m.M
	var u, c, f, v, w, x, y, z, A, B, C, D, i, j, d, k int32
	var E, F, G, H, I, J, K, L, N, l, n, o, O, p, e, q int32
	var r, s int32
	var P, Q, R, S, g, h, t, b float64
	_ = N
	u = m.G0
	c = u - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G33
	if f != v {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if w&64 == 0 {
		goto f
	}
	x = m.Env.PyUnicode_AsUTF8AndSize(m, l0, c+8)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = Fn6907(m, l0, x, y)
	a = m.M
	b = P
a:
	m.G0 = c + 16
	return b
e:
	z = m.G42
	if f != z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = Fn6907(m, l0, l0+16, A)
	a = m.M
	b = R
	goto a
f:
	Q = Fn6908(m, l0)
	a = m.M
	b = Q
	goto a
g:
	B = m.G38
	if f == B {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		S = Fn6907(m, l0, C, D)
		a = m.M
		b = S
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if j == 0 {
		goto c
	}
	g = float64(-1)
	d = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if d == 0 {
		b = g
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = m.G25
	if k == E {
		e = d
		goto b
	}
	F = m.G25
	G = m.Env.PyType_IsSubtype(m, k, F)
	a = m.M
	if G != 0 {
		e = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	J = m.G1
	K = m.G16
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, J+106760, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n == 0 {
		s = d
		t = g
		goto d
	}
	b = g
	goto a
d:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = t
	goto a
b:
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		b = h
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		b = h
		goto a
	}
	s = e
	t = h
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	O = m.G25
	p = Fn6235(m, O, c+12, -2147483647, o)
	a = m.M
	if p != 0 {
		e = p
		goto b
	}
	b = float64(-1)
	goto a
}
func Fn7106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4000 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7107(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[72])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn7258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4089 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7259(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[73])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn7415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4183 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7416(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[74])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn7542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4268 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7543(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[75])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn7599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, F, G, k, l, n, e, o, p, f, g, d, H, q, I int32
	var h, r, s, t, i, u, J, v, w, K, x, L, y, z, A, j int32
	var N, B, O, P, C, D, Q, R, S, T, b int32
	_ = S
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = m.G33
	if F != G {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != H {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != I {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	L = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn7604(m, l0, l1, l2, l3)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != O {
		goto p
	}
	P = Fn7603(m, B, l0)
	a = m.M
	if P != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	J = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = J
	goto j
h:
	u = 20
	goto i
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = K
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 52246
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn7662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4366 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7663(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[76])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn7720(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn7721(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn7777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4407 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7778(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[77])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn7954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4483 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7955(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[78])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn8086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4589 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8087(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[79])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn8349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4672 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8350(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[80])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn8484(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn8485(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn8540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4851 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8541(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[81])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn8624(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn8625(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn8704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4922 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8705(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[82])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn8803(m *base.Module, l0 int32) float64 {
	a := m.M
	var t, c, f, u, v, w, x, y, z, A, B, C, i, j, d, k int32
	var D, E, F, G, H, I, J, K, L, l, n, N, o, e, p, q int32
	var r int32
	var O, P, Q, R, g, h, s, b float64
	_ = L
	t = m.G0
	c = t - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G33
	if f != u {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if v&64 == 0 {
		goto f
	}
	w = m.Env.PyUnicode_AsUTF8AndSize(m, l0, c+8)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = Fn8795(m, l0, w, x)
	a = m.M
	b = O
a:
	m.G0 = c + 16
	return b
e:
	y = m.G42
	if f != y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = Fn8795(m, l0, l0+16, z)
	a = m.M
	b = Q
	goto a
f:
	P = Fn8796(m, l0)
	a = m.M
	b = P
	goto a
g:
	A = m.G38
	if f == A {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		R = Fn8795(m, l0, B, C)
		a = m.M
		b = R
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if j == 0 {
		goto c
	}
	g = float64(-1)
	d = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if d == 0 {
		b = g
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = m.G25
	if k == D {
		e = d
		goto b
	}
	E = m.G25
	F = m.Env.PyType_IsSubtype(m, k, E)
	a = m.M
	if F != 0 {
		e = d
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	I = m.G1
	J = m.G16
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, I+106760, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n == 0 {
		r = d
		s = g
		goto d
	}
	b = g
	goto a
d:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b = s
	goto a
b:
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		b = h
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		b = h
		goto a
	}
	r = e
	s = h
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	N = m.G25
	o = Fn8592(m, N, c+12, -2147483647)
	a = m.M
	if o != 0 {
		e = o
		goto b
	}
	b = float64(-1)
	goto a
}
func Fn8902(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn8903(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn9040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5074 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9041(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[83])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn9244(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn9245(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn9374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5290 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9375(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[84])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn9525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5432 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9526(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[85])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn9586(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn9587(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn9642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5470 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9643(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[86])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn9754(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn9755(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn9820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5548 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9821(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[87])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn9903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5623 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9904(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[88])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn9996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5660 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9997(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[89])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn10074(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn10075(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn10147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5713 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10148(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[90])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn10160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var w, f, l, g, n, x, y, h, i, b, z, A, j, B, C, D int32
	var E, F, G, H, o, c, p, I, d, q, r, s, t, J, k, u int32
	var v, e int32
	_ = H
	w = m.G0
	f = w - 16
	m.G0 = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if n == 0 {
		goto e
	}
	if l5 != 0 {
		goto g
	}
	if l3 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = x
	b = 0
f:
	if l4 == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = z
j:
	c = 0
	p = o
k:
	I = m.G5
	d = m.Env.PySlice_New(m, i, p, I)
	a = m.M
	if b == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if c == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if d == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		e = k
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = k
b:
	m.G0 = f + 16
	return e
a:
	e = 0
	goto b
e:
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	E = m.G1
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, E+71830, f)
	a = m.M
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, B)
	a = m.M
	e = C
	goto b
h:
	y = m.G5
	if l6 == 0 {
		i = y
		b = 0
		goto f
	}
	h = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if h == 0 {
		goto a
	}
	i = h
	b = h
	goto f
i:
	A = m.G5
	if l7 == 0 {
		o = A
		goto j
	}
	j = m.Env.PyLong_FromSsize_t(m, l2)
	a = m.M
	if j != 0 {
		c = j
		p = j
		goto k
	}
	Fn10017(m, b)
	a = m.M
	goto a
}
func Fn10350(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn10351(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn10417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5855 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10418(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[91])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn10545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5951 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10546(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[92])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn10582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, y, b, z, A, p, c, q, l, B, i, C, D, j, r, n int32
	var E, d, s, e, f, t, F, o, G, H, I, u, v, J, K, g int32
	var w, x, L, N, O, h int32
	k = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if l0 == k {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if -1 < A {
		e = l0
		f = k
		goto e
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p < 1 {
		n = l0
		goto f
	}
	c = l0
	q = p
	l = l2 + 16
g:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	i = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if c != 0 {
		goto h
	}
	j = i
c:
	r = q + -1
	if r != 0 {
		c = j
		q = r
		l = l + 4
		goto g
	}
	n = j
f:
	E = m.G8
	if n != 0 {
		goto i
	}
	d = E
j:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
k:
	e = d
	f = d
e:
	t = b | 4
	if l4 != 0 {
		goto b
	}
	F = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[93])))
	if o != G {
		goto l
	}
	u = 24
m:
	v = *(*int32)(unsafe.Add(a, uint32(e+u)))
	if v == 0 {
		goto b
	}
	J = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, t, -2147483645, 0)
	a = m.M
	g = J
n:
	if f == 0 {
		h = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		h = g
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		h = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = g
a:
	m.G0 = b + 16
	return h
o:
	L = m.G1
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+25330)
	a = m.M
	h = 0
	goto a
h:
	C = m.Env.PyType_IsSubtype(m, c, i)
	a = m.M
	if C != 0 {
		j = c
		goto c
	}
	D = m.Env.PyType_IsSubtype(m, i, c)
	a = m.M
	if D == 0 {
		goto o
	}
	j = i
	goto c
i:
	d = n
	goto j
b:
	K = m.Env.PyObject_VectorcallDict(m, e, t, int32(-2147483645), l4)
	a = m.M
	g = K
	goto n
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+85)))
	if H&8 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+28))
	u = I
	goto m
}
func Fn10620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5986 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10621(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[94])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn10623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, F, G, k, l, n, e, o, p, f, g, d, H, q, I int32
	var h, r, s, t, i, u, J, v, w, K, x, L, y, z, A, j int32
	var N, B, O, P, C, D, Q, R, S, T, b int32
	_ = S
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = m.G33
	if F != G {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != H {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != I {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	L = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn10626(m, l0, l1, l2, l3)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != O {
		goto p
	}
	P = Fn10625(m, B, l0)
	a = m.M
	if P != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	J = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = J
	goto j
h:
	u = 20
	goto i
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = K
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 70508
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+107328, c)
	a = m.M
	b = -1
	goto a
}
func Fn10650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, y, b, z, A, p, e, q, l, B, j, C, D, k, r, n int32
	var E, f, s, c, d, t, F, o, G, H, I, u, v, J, K, g int32
	var w, x, L, N, O, h int32
	i = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if l5 == i {
		c = l0
		d = i
		goto c
	}
	if l0 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if -1 < A {
		c = l0
		d = i
		goto c
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p < 1 {
		n = l0
		goto f
	}
	e = l0
	q = p
	l = l2 + 16
g:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	j = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if e != 0 {
		goto h
	}
	k = j
d:
	r = q + -1
	if r != 0 {
		e = k
		q = r
		l = l + 4
		goto g
	}
	n = k
f:
	E = m.G8
	if n != 0 {
		goto i
	}
	f = E
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
k:
	c = f
	d = f
c:
	t = b | 4
	if l4 != 0 {
		goto b
	}
	F = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	if o != G {
		goto l
	}
	u = 24
m:
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	if v == 0 {
		goto b
	}
	J = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, t, -2147483645, 0)
	a = m.M
	g = J
n:
	if d == 0 {
		h = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		h = g
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		h = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
a:
	m.G0 = b + 16
	return h
o:
	L = m.G1
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+25330)
	a = m.M
	h = 0
	goto a
h:
	C = m.Env.PyType_IsSubtype(m, e, j)
	a = m.M
	if C != 0 {
		k = e
		goto d
	}
	D = m.Env.PyType_IsSubtype(m, j, e)
	a = m.M
	if D == 0 {
		goto o
	}
	k = j
	goto d
i:
	f = n
	goto j
b:
	K = m.Env.PyObject_VectorcallDict(m, c, t, int32(-2147483645), l4)
	a = m.M
	g = K
	goto n
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+85)))
	if H&8 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+28))
	u = I
	goto m
}
func Fn10692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6019 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10693(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn10755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, y, b, z, A, p, e, q, l, B, j, C, D, k, r, n int32
	var E, f, s, c, d, t, F, o, G, H, I, u, v, J, K, g int32
	var w, x, L, N, O, h int32
	i = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if l5 == i {
		c = l0
		d = i
		goto c
	}
	if l0 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if -1 < A {
		c = l0
		d = i
		goto c
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p < 1 {
		n = l0
		goto f
	}
	e = l0
	q = p
	l = l2 + 16
g:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	j = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if e != 0 {
		goto h
	}
	k = j
d:
	r = q + -1
	if r != 0 {
		e = k
		q = r
		l = l + 4
		goto g
	}
	n = k
f:
	E = m.G8
	if n != 0 {
		goto i
	}
	f = E
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
k:
	c = f
	d = f
c:
	t = b | 4
	if l4 != 0 {
		goto b
	}
	F = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[97])))
	if o != G {
		goto l
	}
	u = 24
m:
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	if v == 0 {
		goto b
	}
	J = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, t, -2147483645, 0)
	a = m.M
	g = J
n:
	if d == 0 {
		h = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		h = g
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		h = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
a:
	m.G0 = b + 16
	return h
o:
	L = m.G1
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+25330)
	a = m.M
	h = 0
	goto a
h:
	C = m.Env.PyType_IsSubtype(m, e, j)
	a = m.M
	if C != 0 {
		k = e
		goto d
	}
	D = m.Env.PyType_IsSubtype(m, j, e)
	a = m.M
	if D == 0 {
		goto o
	}
	k = j
	goto d
i:
	f = n
	goto j
b:
	K = m.Env.PyObject_VectorcallDict(m, c, t, int32(-2147483645), l4)
	a = m.M
	g = K
	goto n
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+85)))
	if H&8 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+28))
	u = I
	goto m
}
func Fn10780(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn10781(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn10948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6110 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10949(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[98])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn11173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6348 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11174(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn11266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6396 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11267(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[100])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn11347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6442 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11348(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[101])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn11444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6498 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11445(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn11494(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn11495(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn11570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6559 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11571(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[103])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn11656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6631 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11657(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[104])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn11734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6678 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11735(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[105])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn11837(m *base.Module, l0 int32) {
	a := m.M
	var x, e, y, f, c, k, g, l, h, n, z, o, d, b, A, i int32
	var p, q, B, C, j, r, s, t, u, v, w int32
	_ = C
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y < 0 {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+88))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = k
	if c == k {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto i
	}
	d = g
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn11838(m, l0, e+12)
	a = m.M
	if A != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == b {
		goto f
	}
	C = m.Env.PyException_SetTraceback(m, c, b)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	m.G0 = e + 16
	return
k:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = c
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto k
	}
	o = 0
	d = o
	b = o
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		d = g
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	d = g
	b = h
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
}
func Fn12002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6764 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn12003(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[106])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn12324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+7041 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn12325(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[107])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn12440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+7088 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn12441(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[108])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
func Fn12541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77184)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68220)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+7138 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn12542(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[109])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return N
}
