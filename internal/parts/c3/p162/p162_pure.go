//go:build !arm64 && !amd64

package p162

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p161"
	"unsafe"
)

func Fn287(m *base.Module, l0 int32) {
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
	A = Fn288(m, l0, e+12)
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
func Fn398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+29 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn399(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn407(m, l0, l1, l2, l3, l4)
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
	O = Fn406(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn563(m *base.Module, l0 int32) {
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
	A = Fn564(m, l0, e+12)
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
func Fn658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+175 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn659(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn677(m, l0, l1, l2, l3, l4)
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
	O = Fn676(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+306 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn820(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn828(m, l0, l1, l2, l3, l4)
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
	O = Fn827(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn889(m *base.Module, l0 int32) {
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
	A = Fn890(m, l0, e+12)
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
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+370 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1002(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn1011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn1014(m, l0, l1, l2, l3, l4)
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
	O = Fn1013(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+496 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1155(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn1161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn1165(m, l0, l1, l2, l3, l4)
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
	O = Fn1164(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn1248(m *base.Module, l0 int32) {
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
	A = Fn1249(m, l0, e+12)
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
func Fn1430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+589 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1431(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn1435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn1438(m, l0, l1, l2, l3, l4)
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
	O = Fn1437(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn1585(m *base.Module, l0 int32) float64 {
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
	v = m.G27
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
	P = Fn1579(m, l0, x, y)
	a = m.M
	b = P
a:
	m.G0 = c + 16
	return b
e:
	z = m.G35
	if f != z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = Fn1579(m, l0, l0+16, A)
	a = m.M
	b = R
	goto a
f:
	Q = Fn1580(m, l0)
	a = m.M
	b = Q
	goto a
g:
	B = m.G36
	if f == B {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		S = Fn1579(m, l0, C, D)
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
	E = m.G29
	if k == E {
		e = d
		goto b
	}
	F = m.G29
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
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, J+104244, c)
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
	O = m.G29
	p = Fn1211(m, O, c+12, -2147483647, o)
	a = m.M
	if p != 0 {
		e = p
		goto b
	}
	b = float64(-1)
	goto a
}
func Fn1651(m *base.Module, l0 int32) {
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
	A = Fn1652(m, l0, e+12)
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
func Fn1718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+834 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1719(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn1722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn1725(m, l0, l1, l2, l3, l4)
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
	O = Fn1724(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn1837(m *base.Module, l0 int32) {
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
	A = Fn1838(m, l0, e+12)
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
func Fn1948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+954 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1949(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn1965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn1969(m, l0, l1, l2, l3, l4)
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
	O = Fn1968(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn2109(m *base.Module, l0 int32) {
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
	A = Fn2110(m, l0, e+12)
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
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+1121 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2212(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn2218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn2221(m, l0, l1, l2, l3, l4)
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
	O = Fn2220(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn2245(m *base.Module, l0 int32) float64 {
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
	u = m.G27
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
	O = Fn2237(m, l0, w, x)
	a = m.M
	b = O
a:
	m.G0 = c + 16
	return b
e:
	y = m.G35
	if f != y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = Fn2237(m, l0, l0+16, z)
	a = m.M
	b = Q
	goto a
f:
	P = Fn2238(m, l0)
	a = m.M
	b = P
	goto a
g:
	A = m.G36
	if f == A {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		R = Fn2237(m, l0, B, C)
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
	D = m.G29
	if k == D {
		e = d
		goto b
	}
	E = m.G29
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
	J = m.G12
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, I+104244, c)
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
	N = m.G29
	o = Fn2085(m, N, c+12, -2147483647)
	a = m.M
	if o != 0 {
		e = o
		goto b
	}
	b = float64(-1)
	goto a
}
func Fn2365(m *base.Module, l0 int32) {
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
	A = Fn2366(m, l0, e+12)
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
func Fn2421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+1262 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2422(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn2458(m *base.Module, l0 int32) {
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
	A = Fn2459(m, l0, e+12)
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
func Fn2516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+1316 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2517(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn2536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, F, G, k, l, n, e, o, p, f, g, d, H, q, I int32
	var h, r, s, t, i, u, J, v, w, K, x, L, y, z, A, j int32
	var N, B, O, P, C, D, Q, R, S, T, b int32
	_ = S
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = m.G27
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
	T = Fn2539(m, l0, l1, l2, l3)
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
	P = Fn2538(m, B, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 40302
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn2596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+1373 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2597(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn2604(m, l0, l1, l2, l3, l4)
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
	O = Fn2603(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn2683(m *base.Module, l0 int32) {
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
	A = Fn2684(m, l0, e+12)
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
func Fn2746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+1421 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2747(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn2755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn2759(m, l0, l1, l2, l3, l4)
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
	O = Fn2758(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn2960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+1605 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2961(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn2967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn2970(m, l0, l1, l2, l3, l4)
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
	O = Fn2969(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn3040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+1648 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3041(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn3043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, F, G, k, l, n, e, o, p, f, g, d, H, q, I int32
	var h, r, s, t, i, u, J, v, w, K, x, L, y, z, A, j int32
	var N, B, O, P, C, D, Q, R, S, T, b int32
	_ = S
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = m.G27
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
	T = Fn3046(m, l0, l1, l2, l3)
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
	P = Fn3045(m, B, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 80351
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn3103(m *base.Module, l0 int32) {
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
	A = Fn3104(m, l0, e+12)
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
func Fn3186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+1697 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3187(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn3190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn3193(m, l0, l1, l2, l3, l4)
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
	O = Fn3192(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn3207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	F = m.G12
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, E+61493, f)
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
	Fn3049(m, b)
	a = m.M
	goto a
}
func Fn3420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+1844 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3421(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn3426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn3429(m, l0, l1, l2, l3, l4)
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
	O = Fn3428(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn3547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+1908 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3548(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn3562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn3565(m, l0, l1, l2, l3, l4)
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
	O = Fn3564(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn3640(m *base.Module, l0 int32) {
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
	A = Fn3641(m, l0, e+12)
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
func Fn3705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+1961 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3706(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn3709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn3712(m, l0, l1, l2, l3, l4)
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
	O = Fn3711(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn3910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+2060 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3911(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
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
func Fn3914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn3917(m, l0, l1, l2, l3, l4)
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
	O = Fn3916(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn4020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+2119 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4021(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[20])))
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
func Fn4025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn4028(m, l0, l1, l2, l3, l4)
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
	O = Fn4027(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn4090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+2155 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4091(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[21])))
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
func Fn4099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn4102(m, l0, l1, l2, l3, l4)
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
	O = Fn4101(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn4222(m *base.Module, l0 int32) {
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
	A = Fn4223(m, l0, e+12)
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
func Fn4277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+2232 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4278(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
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
func Fn4281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn4284(m, l0, l1, l2, l3, l4)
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
	O = Fn4283(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn4386(m *base.Module, l0 int32) {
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
	A = Fn4387(m, l0, e+12)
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
func Fn4486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+2320 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4487(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[23])))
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
func Fn4492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn4495(m, l0, l1, l2, l3, l4)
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
	O = Fn4494(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn4663(m *base.Module, l0 int32) {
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
	A = Fn4664(m, l0, e+12)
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
func Fn4727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+2471 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4728(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[24])))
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
func Fn4731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn4734(m, l0, l1, l2, l3, l4)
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
	O = Fn4733(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn4839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+2549 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4840(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn4846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn4849(m, l0, l1, l2, l3, l4)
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
	O = Fn4848(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn4995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+2640 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4996(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn5124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+2682 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5125(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn5131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn5134(m, l0, l1, l2, l3, l4)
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
	O = Fn5133(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn5255(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn5254(m, l0, l1, 0)
	return a
}
func Fn5306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+2764 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5307(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn5315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn5318(m, l0, l1, l2, l3, l4)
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
	O = Fn5317(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn5451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+2876 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5452(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn5455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn5459(m, l0, l1, l2, l3, l4)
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
	O = Fn5458(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn5583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+2952 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5584(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn5587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn5591(m, l0, l1, l2, l3, l4)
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
	O = Fn5590(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn5753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+3031 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5754(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[31])))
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
func Fn5769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn5773(m, l0, l1, l2, l3, l4)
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
	O = Fn5772(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn5837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+3132 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5838(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn5845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn5848(m, l0, l1, l2, l3, l4)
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
	O = Fn5847(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn6014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+3189 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6015(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn6019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn6028(m, l0, l1, l2, l3, l4)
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
	O = Fn6027(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn6228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+3373 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6229(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn6233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn6236(m, l0, l1, l2, l3, l4)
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
	O = Fn6235(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn6362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+3415 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6363(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn6366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn6369(m, l0, l1, l2, l3, l4)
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
	O = Fn6368(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn6469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+3499 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6470(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn6475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn6480(m, l0, l1, l2, l3, l4)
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
	O = Fn6479(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn6686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+3555 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6687(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[37])))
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
func Fn6693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn6696(m, l0, l1, l2, l3, l4)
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
	O = Fn6695(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn6725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, h, l, C, n, o, b, D, E, p, q, r, s, c, j, t int32
	var F, d, G, H, I, J, K, i, u, v, e, w, x, y, z, A int32
	var B, f int32
	var g int64
	_ = D
	k = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	if l < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if C != 44 {
		goto c
	}
	n = m.G1
	o = l + -1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39]))) = o
	b = *(*int32)(unsafe.Add(a, uint32(n+931060+o<<2)+1208))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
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
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	i = Fn6699(m, G, F+3563, H, c, I, J, K)
	a = m.M
	if i == 0 {
		e = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		f = i
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		A = c
		B = i
		goto d
	}
	f = i
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f = B
	goto a
b:
	w = m.G1
	Fn6522(m, w+35962, 144, w+2465)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		f = 0
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	z = 0
	if y != 0 {
		f = z
		goto a
	}
	A = e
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
		e = q
		goto b
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(s))) = r + 1
	e = s
	goto b
}
func Fn6863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+3696 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6864(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[45])))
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
func Fn6867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn6870(m, l0, l1, l2, l3, l4)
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
	O = Fn6869(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn7018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+3787 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7019(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[46])))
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
func Fn7023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G27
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
	T = Fn7026(m, l0, l1, l2, l3, l4)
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
	O = Fn7025(m, B, l0)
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
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn7171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+3873 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7172(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[47])))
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
func Fn7320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+3963 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7321(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[48])))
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
func Fn7503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+4057 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7504(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[49])))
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
func Fn7655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+4163 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7656(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[50])))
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
func Fn7772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+4228 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7773(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[51])))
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
func Fn7999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+4315 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8000(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[52])))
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
func Fn8313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+4507 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8314(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[53])))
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
func Fn8673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+4735 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8674(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn8780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, x, e, y, j, z, A, B, C, k, f, D, l, E, F int32
	var b, n, o, G, H, I, p, q, g, r, s, t, d, h, J, u int32
	var i, v int32
	var K int64
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if x != 0 {
		v = 0
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G5
	if l2 == y {
		goto e
	}
	j = 565
	if l2 == 0 {
		d = j
		goto a
	}
	z = m.G1
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	m.Env.PyErr_SetString(m, B, z+57674)
	a = m.M
	d = j
a:
	h = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if J == h {
		i = h
		goto c
	}
	u = m.G1
	Fn8688(m)
	a = m.M
	Fn8478(m, u+74301, d, u+2303)
	a = m.M
	i = h
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8491(m, l0)
	a = m.M
	v = i
d:
	m.G0 = c + 16
	return v
e:
	C = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[55])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if l == 0 {
		goto f
	}
	E = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, k)
	a = m.M
	b = E
g:
	n = 571
	if b == 0 {
		d = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
h:
	K = *(*int64)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = K
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	p = m.Env.PyObject_VectorcallMethod(m, I, c, int32(-2147483644), int32(0))
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	g = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		s = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r
i:
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	if p != 0 {
		i = p
		goto c
	}
	d = n
	goto a
f:
	F = m.Env.PyObject_GetAttr(m, f, k)
	a = m.M
	b = F
	goto g
}
func Fn8930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+4944 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8931(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn9024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+5024 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9025(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn9027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, F, G, k, l, n, e, o, p, f, g, d, H, q, I int32
	var h, r, s, t, i, u, J, v, w, K, x, L, y, z, A, j int32
	var N, B, O, P, C, D, Q, R, S, T, b int32
	_ = S
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = m.G27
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
	T = Fn9032(m, l0, l1, l2, l3)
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
	P = Fn9031(m, B, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 85042
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn9274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+5090 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9275(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn9422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+5257 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9423(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn9551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+5327 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9552(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn9682(m *base.Module, l0 int32) {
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
	A = Fn9683(m, l0, e+12)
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
func Fn9775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+5410 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9776(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn9936(m *base.Module, l0 int32) {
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
	A = Fn9937(m, l0, e+12)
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
func Fn9992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+5567 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9993(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn10166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+5645 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10167(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[64])))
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
func Fn10401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+5820 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10402(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[65])))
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
func Fn10468(m *base.Module, l0 int32) {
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
	A = Fn10469(m, l0, e+12)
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
func Fn10543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+5863 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10544(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[66])))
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
func Fn10653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+5939 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10654(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[67])))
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
func Fn10729(m *base.Module, l0 int32) {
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
	A = Fn10730(m, l0, e+12)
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
func Fn10838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+6005 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10839(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[68])))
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
func Fn10902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	F = m.G12
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, E+61493, f)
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
	Fn10673(m, b)
	a = m.M
	goto a
}
func Fn11040(m *base.Module, l0 int32) {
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
	A = Fn11041(m, l0, e+12)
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
func Fn11114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+6181 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11115(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[69])))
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
func Fn11319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+6304 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11320(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[70])))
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
func Fn11382(m *base.Module, l0 int32) {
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
	A = Fn11383(m, l0, e+12)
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
func Fn11489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+6358 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11490(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[71])))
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
func Fn11662(m *base.Module, l0 int32) {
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
	A = Fn11663(m, l0, e+12)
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
func Fn11777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+6537 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11778(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn11789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	F = m.G12
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, E+61493, f)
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
	Fn11604(m, b)
	a = m.M
	goto a
}
func Fn12050(m *base.Module, l0 int32) {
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
	A = Fn12051(m, l0, e+12)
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
func Fn12113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+6737 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn12114(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn12237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+6839 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn12238(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn12284(m *base.Module, l0 int32) {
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
	A = Fn12285(m, l0, e+12)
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
func Fn12349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+6883 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn12350(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn12426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+6949 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn12427(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn12429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, F, G, k, l, n, e, o, p, f, g, d, H, q, I int32
	var h, r, s, t, i, u, J, v, w, K, x, L, y, z, A, j int32
	var N, B, O, P, C, D, Q, R, S, T, b int32
	_ = S
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = m.G27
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
	T = Fn12435(m, l0, l1, l2, l3)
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
	P = Fn12434(m, B, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 85042
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+104738, c)
	a = m.M
	b = -1
	goto a
}
func Fn12475(m *base.Module, l0 int32) {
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
	A = Fn12476(m, l0, e+12)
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
func Fn12545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+6989 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn12546(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
func Fn12621(m *base.Module, l0 int32) {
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
	A = Fn12622(m, l0, e+12)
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
func Fn12690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G12
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+66919)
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
		y = m.G12
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+57447)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G17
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
	C = m.G17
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
	if E != H+7061 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn12691(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G17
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
