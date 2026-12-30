//go:build !arm64 && !amd64

package p130

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p129"
	"unsafe"
)

func Fn253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, H)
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
d:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	f = E
	goto a
b:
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
c:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = d
		goto a
	}
	D = e
	E = d
	goto d
f:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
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
		D = b
		E = i
		goto d
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, J, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
e:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, G, e, c, int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		d = k
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		d = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto c
}
func Fn306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+6 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn307(m, l0, 0)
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
func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn310(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn311(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+95334, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn312(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn364(m *base.Module, l0 int32) {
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
	A = Fn365(m, l0, e+12)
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
func Fn427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+56 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn428(m, l0, 0)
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
func Fn430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn431(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn432(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+95334, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn433(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn499(m *base.Module, l0 int32) {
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
	A = Fn500(m, l0, e+12)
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
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+125 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn567(m, l0, 0)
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
func Fn572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn571(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+95334, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+217 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn757(m, l0, 0)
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
func Fn834(m *base.Module, l0 int32) {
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
	A = Fn835(m, l0, e+12)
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
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+312 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn911(m, l0, 0)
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
func Fn989(m *base.Module, l0 int32) {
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
	A = Fn990(m, l0, e+12)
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
func Fn1063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+402 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1064(m, l0, 0)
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
func Fn1129(m *base.Module) int32 {
	a := m.M
	var e, h, i, t, J, o, c, u, v, w, p, K, q, f, x, d int32
	var y, r, z, s, A, j, B, k, l, n, C, D, b, E, F, g int32
	var L, G, H, I int32
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		return -1
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	o = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto e
	}
	g = 0
b:
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[13]))) = g
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if g != 0 {
		goto f
	}
	I = -1
g:
	return I
e:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < u {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = u + 1
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	v = m.Env.PyDict_SetDefault(m, e, c, c)
	a = m.M
	if v != 0 {
		goto i
	}
	b = 0
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		g = b
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		g = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = b
	goto b
i:
	w = 0
	if i == w {
		d = w
		goto c
	}
	p = 0
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	q = K<<1&-4 + 4
	f = m.Env.PyBytes_FromStringAndSize(m, p, q)
	a = m.M
	if f == p {
		b = p
		goto a
	}
	x = m.Env.PyBytes_AsString(m, f)
	a = m.M
	if x != 0 {
		goto j
	}
	l = f
	n = 0
k:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		b = n
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = n
	goto a
c:
	y = 1
	r = 0
	z = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	if d != 0 {
		goto l
	}
	A = s
m:
	j = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	if i != 0 {
		goto n
	}
	B = s
o:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, y, r, r, y, r, int32(3), A, j, j, v, j, j, J, t, t, int32(26), B, s)
	a = m.M
	if k == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
p:
	if d == 0 {
		b = k
		goto a
	}
	l = d
	n = k
	goto k
j:
	if q == 0 {
		d = f
		goto c
	}
	base.MemoryFill(m, x, int32(0), q)
	d = f
	goto c
l:
	A = d
	goto m
n:
	B = i
	goto o
f:
	I = 0
	goto g
}
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+497 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1177(m, l0, 0)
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
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, F, G, k, l, n, e, o, p, f, g, d, H, q, I int32
	var h, r, s, t, i, u, J, v, w, K, x, L, y, z, A, j int32
	var N, B, O, P, C, D, Q, R, S, T, b int32
	_ = S
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = m.G20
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
	T = Fn1182(m, l0, l1, l2, l3)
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
	P = Fn1181(m, B, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 15433
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+95283, c)
	a = m.M
	b = -1
	goto a
}
func Fn1193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, H)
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
d:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	f = E
	goto a
b:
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
c:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = d
		goto a
	}
	D = e
	E = d
	goto d
f:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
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
		D = b
		E = i
		goto d
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, J, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
e:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, G, e, c, int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		d = k
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		d = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto c
}
func Fn1286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+531 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1287(m, l0, 0)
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
func Fn1289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn1290(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn1291(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+95334, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn1292(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn1377(m *base.Module, l0 int32) int32 {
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
	y = m.G21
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
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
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
	F = Fn1313(m, b, c+8, -2147483647)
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
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+600 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1443(m, l0, 0)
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
func Fn1594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+704 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1595(m, l0, 0)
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
func Fn1665(m *base.Module, l0 int32) {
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
	A = Fn1666(m, l0, e+12)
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
func Fn1728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+792 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn1729(m, l0, 0)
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
func Fn1868(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, c, x, j, g, k, e, b, l, y, z, n, h, A, o, i int32
	var B, C, D, p, q, E, F, r, G, d, s, t, u, v, f int32
	w = m.G0
	c = w - 16
	m.G0 = c
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(x)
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = m.G21
	if y != z {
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
	A = m.G1
	o = c + 8
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	if i != B {
		goto i
	}
	p = 24
j:
	q = *(*int32)(unsafe.Add(a, uint32(h+p)))
	if q == 0 {
		goto c
	}
	E = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, o, -2147483646, 0)
	a = m.M
	d = E
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto e
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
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
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	G = Fn1802(m, b, c+8, -2147483647, r)
	a = m.M
	d = G
	goto d
c:
	F = m.Env.PyObject_VectorcallDict(m, h, o, int32(-2147483646), int32(0))
	a = m.M
	d = F
	goto d
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+85)))
	if C&8 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+28))
	p = D
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		f = e
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		f = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = e
	goto a
}
func Fn2062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+921 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2063(m, l0, 0)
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
func Fn2263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+1163 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2264(m, l0, 0)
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
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, H)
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
d:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	f = E
	goto a
b:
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
c:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = d
		goto a
	}
	D = e
	E = d
	goto d
f:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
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
		D = b
		E = i
		goto d
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, J, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
e:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, G, e, c, int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		d = k
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		d = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto c
}
func Fn2415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+1209 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2416(m, l0, 0)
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
func Fn2489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+1281 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2490(m, l0, 0)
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
func Fn2620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+1327 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2621(m, l0, 0)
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
func Fn2705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+1400 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2706(m, l0, 0)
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
func Fn2772(m *base.Module, l0 int32) {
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
	A = Fn2773(m, l0, e+12)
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
func Fn2825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+1437 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2826(m, l0, 0)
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
func Fn2881(m *base.Module, l0 int32) {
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
	A = Fn2882(m, l0, e+12)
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
func Fn2956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+1501 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn2957(m, l0, 0)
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
func Fn2992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, g, j, C, k, l, c, D, E, n, o, p, q, b, r, s int32
	var F, d, G, H, I, J, K, h, t, u, e, v, w, x, y, z int32
	var A, f int32
	var B int64
	_ = D
	i = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	if j < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != 20 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32]))) = l
	c = *(*int32)(unsafe.Add(a, uint32(k+836948+l<<2)+1976))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	D = m.Env.PyObject_Init(m, c, g)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	b = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
g:
	F = m.G2
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	h = Fn2963(m, G, F+1503, H, b, I, J, K)
	a = m.M
	if h == 0 {
		e = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		f = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u == 0 {
		z = h
		A = b
		goto d
	}
	f = h
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f = z
	goto a
b:
	v = m.G1
	Fn2863(m, v+30837, 511, v+2139)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		f = 0
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	y = 0
	if x != 0 {
		f = y
		goto a
	}
	z = y
	A = e
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(g)+152))
	n = m.T0[E].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
	o = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		e = o
		goto b
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	e = q
	goto b
}
func Fn3076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+1587 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3077(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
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
func Fn3177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	I = Fn3178(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[39])))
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
func Fn3287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+1702 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3288(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[40])))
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
func Fn3318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, H)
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
d:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	f = E
	goto a
b:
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
c:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = d
		goto a
	}
	D = e
	E = d
	goto d
f:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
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
		D = b
		E = i
		goto d
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, J, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
e:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, G, e, c, int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		d = k
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		d = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto c
}
func Fn3424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+1746 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3425(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[42])))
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
func Fn3542(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+1832 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+842660+g<<2+868))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn3575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+1834 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3576(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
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
func Fn3693(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+1923 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+843620+g<<2+816))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn3698(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+1925 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[46]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+843620+g<<2+852))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn3731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+1927 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3732(m, l0, 0)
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
func Fn3762(m *base.Module) int32 {
	a := m.M
	var t, b, j, d, e, u, v, w, x, y, z, A, k, c, B, C int32
	var D, E, F, G, H, I, J, l, f, K, L, N, O, P, n, o int32
	var p, h, q, i, r, s, g int32
	t = m.G0
	b = t - 48
	m.G0 = b
	j = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		g = j
		goto a
	}
	e = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	k = Fn3774(m, b+12, b+16, y, z, A, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))) = k
	if k == 0 {
		goto b
	}
	c = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	l = Fn3774(m, b+8, b+16, H, I, J, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = l
	if l == 0 {
		goto b
	}
	f = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	n = Fn3774(m, b+4, b+16, N, O, P, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67]))) = n
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		g = 0
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	h = 0
	if p == h {
		s = h
		goto c
	}
	g = h
a:
	m.G0 = b + 48
	return g
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = s
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		g = j
		goto a
	}
	i = -1
	r = q + i
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		g = i
		goto a
	}
	s = i
	goto c
}
func Fn3857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+2011 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3858(m, l0, 0)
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
func Fn3914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, F, G, k, l, n, e, o, p, f, g, d, H, q, I int32
	var h, r, s, t, i, u, J, v, w, K, x, L, y, z, A, j int32
	var N, B, O, P, C, D, Q, R, S, T, b int32
	_ = S
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = m.G20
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
	T = Fn3919(m, l0, l1, l2, l3)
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
	P = Fn3918(m, B, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 45122
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+95283, c)
	a = m.M
	b = -1
	goto a
}
func Fn3977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+2108 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3978(m, l0, 0)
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
func Fn4035(m *base.Module, l0 int32) {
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
	A = Fn4036(m, l0, e+12)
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
func Fn4091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+2149 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4092(m, l0, 0)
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
func Fn4267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+2224 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4268(m, l0, 0)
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
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+2329 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4400(m, l0, 0)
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
func Fn4524(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+2374 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[73])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[73]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+850452+g<<2+1904))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn4556(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+2386 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+850452+g<<2+2120))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn4620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+2400 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4621(m, l0, 0)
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
func Fn4738(m *base.Module, l0 int32) {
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
	A = Fn4739(m, l0, e+12)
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
func Fn4793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+2541 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4794(m, l0, 0)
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
func Fn4834(m *base.Module) int32 {
	a := m.M
	var r, b, c, s, t, e, f, u, g, v, w, h, d, x, y, i int32
	var z, j, A, k, l, B, n, C, D, o, E, F, p, q int32
	r = m.G0
	b = r - 16
	m.G0 = b
	c = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	e = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))) = g
	if g == 0 {
		goto a
	}
	v = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = m.G1
	h = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82]))) = h
	if h == 0 {
		goto a
	}
	d = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	i = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))) = i
	if i == 0 {
		goto a
	}
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	j = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	k = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	n = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89]))) = n
	if n == 0 {
		goto a
	}
	C = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	D = m.G1
	o = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[90]))) = o
	if o == 0 {
		goto a
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	F = m.G1
	p = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[91]))) = p
	if p != 0 {
		q = 0
		goto b
	}
a:
	q = -1
b:
	m.G0 = b + 16
	return q
}
func Fn4877(m *base.Module, l0 int32) {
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
	A = Fn4878(m, l0, e+12)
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
func Fn4956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+2611 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4957(m, l0, 0)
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
func Fn5055(m *base.Module, l0 int32) float64 {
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
	u = m.G20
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
	O = Fn5047(m, l0, w, x)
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
	Q = Fn5047(m, l0, l0+16, z)
	a = m.M
	b = Q
	goto a
f:
	P = Fn5048(m, l0)
	a = m.M
	b = P
	goto a
g:
	A = m.G36
	if f == A {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		R = Fn5047(m, l0, B, C)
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
	D = m.G33
	if k == D {
		e = d
		goto b
	}
	E = m.G33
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
	J = m.G10
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, I+94754, c)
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
	N = m.G33
	o = Fn4845(m, N, c+12, -2147483647)
	a = m.M
	if o != 0 {
		e = o
		goto b
	}
	b = float64(-1)
	goto a
}
func Fn5154(m *base.Module, l0 int32) {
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
	A = Fn5155(m, l0, e+12)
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
func Fn5291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+2762 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5292(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[93])))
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
func Fn5294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn5295(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn5296(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+95334, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn5297(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn5495(m *base.Module, l0 int32) {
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
	A = Fn5496(m, l0, e+12)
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
func Fn5532(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+2953 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[94]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+858884+g<<2+1592))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn5570(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+2967 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 32 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+858884+g<<2+1844))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn5576(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+2969 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[96])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 32 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+858884+g<<2+1880))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn5624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+2977 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5625(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[97])))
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
func Fn5775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+3118 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5776(m, l0, 0)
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
func Fn5778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn5781(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn5782(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+95334, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn5783(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn5836(m *base.Module, l0 int32) {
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
	A = Fn5837(m, l0, e+12)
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
func Fn5891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+3156 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5892(m, l0, 0)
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
func Fn6003(m *base.Module, l0 int32) {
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
	A = Fn6004(m, l0, e+12)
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
func Fn6068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+3233 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6069(m, l0, 0)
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
func Fn6151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+3307 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6152(m, l0, 0)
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
func Fn6244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+3344 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6245(m, l0, 0)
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
func Fn6322(m *base.Module, l0 int32) {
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
	A = Fn6323(m, l0, e+12)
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
func Fn6394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+3397 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6395(m, l0, 0)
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
func Fn6398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn6402(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn6403(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+95334, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn6404(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn6597(m *base.Module, l0 int32) {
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
	A = Fn6598(m, l0, e+12)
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
func Fn6663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+3538 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6664(m, l0, 0)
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
func Fn6791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+3633 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6792(m, l0, 0)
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
func Fn6828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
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
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+21428)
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
func Fn6866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+3668 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6867(m, l0, 0)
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
func Fn6869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, F, G, k, l, n, e, o, p, f, g, d, H, q, I int32
	var h, r, s, t, i, u, J, v, w, K, x, L, y, z, A, j int32
	var N, B, O, P, C, D, Q, R, S, T, b int32
	_ = S
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = m.G20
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
	T = Fn6872(m, l0, l1, l2, l3)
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
	P = Fn6871(m, B, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 57657
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+95283, c)
	a = m.M
	b = -1
	goto a
}
func Fn6896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[108])))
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
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+21428)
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
func Fn6938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+3701 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6939(m, l0, 0)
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
func Fn7001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[110])))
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
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+21428)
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
func Fn7026(m *base.Module, l0 int32) {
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
	A = Fn7027(m, l0, e+12)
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
func Fn7193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+3792 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7194(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[111])))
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
func Fn7196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn7197(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn7198(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+95334, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn7199(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn7418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+4029 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7419(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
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
func Fn7511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+4077 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7512(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[113])))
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
func Fn7592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+4123 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7593(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[114])))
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
func Fn7689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+4179 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7690(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[115])))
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
func Fn7692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn7693(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn7694(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+95334, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn7695(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn7716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[116])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, H)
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
d:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	f = E
	goto a
b:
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
c:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = d
		goto a
	}
	D = e
	E = d
	goto d
f:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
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
		D = b
		E = i
		goto d
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, J, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
e:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, G, e, c, int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		d = k
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		d = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto c
}
func Fn7739(m *base.Module, l0 int32) {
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
	A = Fn7740(m, l0, e+12)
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
func Fn7814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+4240 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7815(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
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
func Fn7900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+4311 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7901(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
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
func Fn7978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+4358 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7979(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[119])))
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
func Fn8081(m *base.Module, l0 int32) {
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
	A = Fn8082(m, l0, e+12)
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
func Fn8121(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+4408 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[120])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 32 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+897540+g<<2+3928))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn8126(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+4410 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[121])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 32 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+897540+g<<2+3964))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn8212(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+4442 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[122])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 32 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+897540+g<<2)+uint32(_consts[123]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn8245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+4444 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8246(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[124])))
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
func Fn8567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+4720 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8568(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[125])))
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
func Fn8570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn8575(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn8576(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+95334, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn8577(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn8683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+4767 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8684(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[126])))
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
func Fn8784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+4817 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8785(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[127])))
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
func Fn8871(m *base.Module, l0 int32) {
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
	A = Fn8872(m, l0, e+12)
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
func Fn8931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+4864 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8932(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[128])))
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
func Fn9057(m *base.Module, l0 int32) {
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
	A = Fn9058(m, l0, e+12)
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
func Fn9123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G10
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+63785)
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
		y = m.G10
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+56084)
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
	if E != H+4959 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9124(m, l0, 0)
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
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129])))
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
func Fn9187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, b, G, j, k, l, H, n, o, p, q, r, g, s, t int32
	var I, h, f, d, J, u, v, w, x, i, y, z, e, A, B, C int32
	var D, c int32
	var K int64
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[130])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = m.Env.PyObject_HasAttrWithError(m, b, G)
	a = m.M
	if j != 0 {
		goto i
	}
	k = 6
j:
	if j == -1 {
		goto k
	}
	l = k
l:
	switch l {
	default:
	case 1, 2, 3, 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = m.Env.PyObject_HasAttrWithError(m, b, H)
	a = m.M
	if n != 0 {
		goto m
	}
	o = 6
n:
	if n == -1 {
		goto o
	}
	p = o
p:
	switch p {
	default:
		c = b
	case 1, 2, 3, 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	}
a:
	return c
g:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = D
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto q
	}
	e = 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		c = e
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		c = e
		goto a
	}
	C = f
	D = e
	goto g
h:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I != 0 {
		c = 0
		goto a
	}
	goto b
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		c = 0
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	g = 0
	if r == g {
		C = b
		D = g
		goto g
	}
	c = g
	goto a
i:
	k = 0
	goto j
k:
	l = 5
	goto l
m:
	o = 0
	goto n
o:
	p = 5
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(J))) = K
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
s:
	i = m.Env.PyImport_ImportModuleLevelObject(m, l0, F, f, d, int32(0))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		e = i
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		e = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
	goto c
}
func Fn9191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[131])))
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
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+21428)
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
func Fn9371(m *base.Module, l0 int32) {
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
	A = Fn9372(m, l0, e+12)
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
func Fn9600(m *base.Module, l0 int32) {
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
	A = Fn9601(m, l0, e+12)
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
func Fn9629(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+5255 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[132])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 36 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[132]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+919188+g<<2+872))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn9639(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+5259 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[133])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 36 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+919188+g<<2+944))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn9802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[134])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, H)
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
d:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	f = E
	goto a
b:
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
c:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = d
		goto a
	}
	D = e
	E = d
	goto d
f:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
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
		D = b
		E = i
		goto d
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, J, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
e:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, G, e, c, int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		d = k
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		d = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto c
}
func Fn9881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, b, G, j, k, l, H, n, o, p, q, r, g, s, t int32
	var I, h, f, d, J, u, v, w, x, i, y, z, e, A, B, C int32
	var D, c int32
	var K int64
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[135])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = m.Env.PyObject_HasAttrWithError(m, b, G)
	a = m.M
	if j != 0 {
		goto i
	}
	k = 6
j:
	if j == -1 {
		goto k
	}
	l = k
l:
	switch l {
	default:
	case 1, 2, 3, 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = m.Env.PyObject_HasAttrWithError(m, b, H)
	a = m.M
	if n != 0 {
		goto m
	}
	o = 6
n:
	if n == -1 {
		goto o
	}
	p = o
p:
	switch p {
	default:
		c = b
	case 1, 2, 3, 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	}
a:
	return c
g:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = D
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto q
	}
	e = 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		c = e
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		c = e
		goto a
	}
	C = f
	D = e
	goto g
h:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I != 0 {
		c = 0
		goto a
	}
	goto b
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		c = 0
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	g = 0
	if r == g {
		C = b
		D = g
		goto g
	}
	c = g
	goto a
i:
	k = 0
	goto j
k:
	l = 5
	goto l
m:
	o = 0
	goto n
o:
	p = 5
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(J))) = K
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
s:
	i = m.Env.PyImport_ImportModuleLevelObject(m, l0, F, f, d, int32(0))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		e = i
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		e = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
	goto c
}
func Fn9962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[136])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, H)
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
d:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	f = E
	goto a
b:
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
c:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = d
		goto a
	}
	D = e
	E = d
	goto d
f:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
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
		D = b
		E = i
		goto d
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, J, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
e:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, G, e, c, int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		d = k
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		d = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto c
}
func Fn10220(m *base.Module, l0 int32) {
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
	A = Fn10221(m, l0, e+12)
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
func Fn10415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[137])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, H)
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
d:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	f = E
	goto a
b:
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
c:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = d
		goto a
	}
	D = e
	E = d
	goto d
f:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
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
		D = b
		E = i
		goto d
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, J, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
e:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, G, e, c, int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		d = k
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		d = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto c
}
func Fn10697(m *base.Module, l0 int32) {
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
	A = Fn10698(m, l0, e+12)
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
func Fn10779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn10780(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn10781(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+95334, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn10782(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn10830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, w, c, d, e, h, i, f, j, k, x, l, y, g, n int32
	var z, o, p, A, q, B, C, D, E, r, F, G, H, I, J, K int32
	var s, t, L, N, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G17
	w = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138])))
	if b == v {
		goto a
	}
	if b == c {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d != 0 {
		goto e
	}
	e = b
f:
	if e == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if h != c {
		e = h
		goto f
	}
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p&8 == 0 {
		goto b
	}
	if p&32 != 0 {
		q = 0
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = A
h:
	B = *(*int32)(unsafe.Add(a, uint32(o)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = m.G1
	E = m.Env.Py_EnterRecursiveCall(m, D+12646)
	a = m.M
	if E == 0 {
		goto i
	}
	return 0
c:
	return u
b:
	if b != c {
		goto j
	}
	s = 24
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	if t == 0 {
		goto d
	}
	L = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, -2147483647, 0)
	a = m.M
	return L
g:
	y = m.G18
	if c == y {
		goto a
	}
	g = b
l:
	if g == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+128))
	z = m.G17
	if n != z {
		g = n
		goto l
	}
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i < 1 {
		goto b
	}
	f = d + 16
	j = i
m:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == c {
		goto a
	}
	x = m.G17
	if k == x {
		goto a
	}
	l = j + -1
	if l == 0 {
		goto b
	}
	f = f + 4
	j = l
	goto m
i:
	r = m.T0[B].(func(*base.Module, int32, int32) int32)(m, q, C)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if r != 0 {
		u = r
		goto c
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F != 0 {
		return 0
	}
	G = m.G1
	H = m.G14
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	m.Env.PyErr_SetString(m, I, G+45831)
	a = m.M
	return 0
d:
	N = m.Env.PyObject_VectorcallDict(m, l0, l1, int32(-2147483647), int32(0))
	a = m.M
	u = N
	goto c
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if J&8 == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = K
	goto k
}
func Fn10918(m *base.Module, l0 int32) {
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
	A = Fn10919(m, l0, e+12)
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
func Fn11053(m *base.Module, l0 int32) {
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
	A = Fn11054(m, l0, e+12)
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
func Fn11323(m *base.Module, l0 int32) {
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
	A = Fn11324(m, l0, e+12)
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
func Fn11393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn11394(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn11395(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+95334, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn11396(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn11726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, F, G, k, l, n, e, o, p, f, g, d, H, q, I int32
	var h, r, s, t, i, u, J, v, w, K, x, L, y, z, A, j int32
	var N, B, O, P, C, D, Q, R, S, T, b int32
	_ = S
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = m.G20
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
	T = Fn11732(m, l0, l1, l2, l3)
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
	P = Fn11731(m, B, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 38819
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+95283, c)
	a = m.M
	b = -1
	goto a
}
func Fn11739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[139])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, H)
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
d:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	f = E
	goto a
b:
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
c:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = d
		goto a
	}
	D = e
	E = d
	goto d
f:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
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
		D = b
		E = i
		goto d
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, J, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
e:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, G, e, c, int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		d = k
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		d = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto c
}
func Fn11799(m *base.Module, l0 int32) {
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
	A = Fn11800(m, l0, e+12)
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
func Fn11892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn11896(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn11897(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+95334, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn11898(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
