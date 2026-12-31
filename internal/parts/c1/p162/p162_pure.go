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
func Fn388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63949)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn389(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10660)
	a = m.M
	return 0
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
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
func Fn411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn413(m, e, l2, f, b+12, l7)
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
	G = Fn414(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn415(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, g, k, C, l, n, c, D, E, o, p, q, r, b, s, t int32
	var F, d, G, H, I, J, K, h, u, v, e, w, x, y, z, A int32
	var B, f int32
	var i int64
	_ = D
	j = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	if k < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != 24 {
		goto c
	}
	l = m.G1
	n = k + -1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2]))) = n
	c = *(*int32)(unsafe.Add(a, uint32(l+909892+n<<2)+3052))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	D = m.Env.PyObject_Init(m, c, g)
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
g:
	F = m.G2
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	h = Fn467(m, G, F+29, H, b, I, J, K)
	a = m.M
	if h == 0 {
		e = b
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		f = h
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		A = h
		B = b
		goto d
	}
	f = h
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	f = A
	goto a
b:
	w = m.G1
	Fn277(m, w+35210, 636, w+2009)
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
	A = z
	B = e
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(g)+152))
	o = m.T0[E].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	if o != 0 {
		b = o
		goto e
	}
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = p
		goto b
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = r
	goto b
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
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
func Fn840(m *base.Module, l0 int32) {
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
	if z != x+288 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 36 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+914564+g<<2)+uint32(_consts[11]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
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
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
func Fn927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn928(m, e, l2, f, b+12, l7)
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
	G = Fn929(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn930(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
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
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
	H = m.Env.PyErr_Format(m, G, E+72129, f)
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
func Fn1372(m *base.Module, l0 int32) {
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
	if z != x+624 {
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
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 44 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+921204+g<<2+980))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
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
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
func Fn1408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn1410(m, e, l2, f, b+12, l7)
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
	G = Fn1411(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn1412(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn1458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[16])))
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
func Fn1507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
func Fn1585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
func Fn1702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
func Fn1705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn1706(m, e, l2, f, b+12, l7)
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
	G = Fn1707(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn1708(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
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
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
func Fn1879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
func Fn1882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn1883(m, e, l2, f, b+12, l7)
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
	G = Fn1884(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn1885(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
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
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
func Fn2320(m *base.Module, l0 int32) {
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
	if z != x+1105 {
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
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 44 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+928852+g<<2+1704))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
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
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
func Fn2356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn2360(m, e, l2, f, b+12, l7)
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
	G = Fn2361(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn2362(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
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
func Fn2503(m *base.Module, l0 int32) {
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
	if z != x+1224 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 36 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+930676+g<<2+464))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn2508(m *base.Module, l0 int32) {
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
	if z != x+1226 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 36 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+930676+g<<2+500))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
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
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
func Fn2694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn2696(m, e, l2, f, b+12, l7)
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
	G = Fn2697(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn2698(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn2832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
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
func Fn2885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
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
		m.Env.PyErr_SetString(m, z, x+68519)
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
func Fn2888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn2889(m, e, l2, f, b+12, l7)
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
	G = Fn2890(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn2891(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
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
func Fn3010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn3011(m, e, l2, f, b+12, l7)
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
	G = Fn3012(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn3013(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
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
func Fn3102(m *base.Module, l0 int32) {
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
	if z != x+1559 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 40 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+935364+g<<2+1356))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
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
func Fn3713(m *base.Module) int32 {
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
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	o = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto e
	}
	g = 0
b:
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[39]))) = g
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
	s = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[37])))
	if d != 0 {
		goto l
	}
	A = s
m:
	j = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 17915
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn3891(m *base.Module, l0 int32) {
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
	if z != x+1994 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[40]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+941508+g<<2+2384))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn3906(m *base.Module, l0 int32) {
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
	if z != x+2000 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[41]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+941508+g<<2+2492))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn3972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn3974(m, e, l2, f, b+12, l7)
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
	G = Fn3975(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn3976(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn4042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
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
func Fn4139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn4140(m, e, l2, f, b+12, l7)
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
	G = Fn4141(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn4142(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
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
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[43])))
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
func Fn4722(m *base.Module, l0 int32) int32 {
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
	z = m.G32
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
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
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
	G = Fn4655(m, b, c+8, -2147483647, r)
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
func Fn4786(m *base.Module, l0 int32) {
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
	if z != x+2510 {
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
	if C != 36 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+948100+g<<2+3788))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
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
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	k = Fn5173(m, b+16, b+20, y, z, A, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = k
	if k == 0 {
		goto b
	}
	e = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	l = Fn5173(m, b+12, b+20, E, F, G, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = l
	if l == 0 {
		goto b
	}
	f = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	n = Fn5173(m, b+8, b+20, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62]))) = n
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
func Fn5169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[63])))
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
func Fn5850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, g, j, C, k, l, c, D, E, n, o, p, q, b, r, s int32
	var F, d, G, H, I, J, K, h, t, u, e, v, w, x, y, z int32
	var A, f int32
	var B int64
	_ = D
	i = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	if j < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != 20 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65]))) = l
	c = *(*int32)(unsafe.Add(a, uint32(k+958964+l<<2)+1976))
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
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	h = Fn5821(m, G, F+3136, H, b, I, J, K)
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
	Fn5720(m, v+35967, 511, v+1906)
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
func Fn6098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[73])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[71])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[72])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[75])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn6232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[78])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[76])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[77])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn6320(m *base.Module, l0 int32) int32 {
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
	z = m.G32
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
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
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
	G = Fn6235(m, b, c+8, -2147483647, r)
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
func Fn6531(m *base.Module, l0 int32) {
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
	if z != x+3460 {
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
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 44 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[81]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+963572+g<<2)+uint32(_consts[82]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6551(m *base.Module, l0 int32) {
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
	if z != x+3468 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[83])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[83]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+963572+g<<2)+uint32(_consts[84]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6566(m *base.Module, l0 int32) {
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
	if z != x+3474 {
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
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
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[85])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 48 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[85]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+963572+g<<2)+uint32(_consts[86]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6571(m *base.Module, l0 int32) {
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
	if z != x+3476 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[87]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+963572+g<<2)+uint32(_consts[88]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6586(m *base.Module, l0 int32) {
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
	if z != x+3482 {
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
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 44 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[89]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+963572+g<<2)+uint32(_consts[90]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6601(m *base.Module, l0 int32) {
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
	if z != x+3488 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[91])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[91]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+963572+g<<2)+uint32(_consts[92]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6611(m *base.Module, l0 int32) {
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
	if z != x+3492 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[93])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[93]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+963572+g<<2)+uint32(_consts[94]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn6688(m, e, l2, f, b+12, l7)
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
	G = Fn6689(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn6690(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn6717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, x, e, y, i, z, A, B, C, j, f, D, k, E, F int32
	var b, l, n, G, H, I, o, p, g, q, r, s, d, J, t, u int32
	var h, v int32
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
	i = 249
	if l2 == 0 {
		d = i
		goto a
	}
	z = m.G1
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	m.Env.PyErr_SetString(m, B, z+68759)
	a = m.M
	d = i
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if J != 0 {
		goto f
	}
	h = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	v = h
d:
	m.G0 = c + 16
	return v
e:
	C = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[95])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if k == 0 {
		goto g
	}
	E = m.T0[k].(func(*base.Module, int32, int32) int32)(m, f, j)
	a = m.M
	b = E
h:
	l = 255
	if b == 0 {
		d = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
i:
	K = *(*int64)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = K
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	o = m.Env.PyObject_VectorcallMethod(m, I, c, int32(-2147483644), int32(0))
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto b
	}
	g = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		r = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q
j:
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	if o != 0 {
		h = o
		goto c
	}
	d = l
	goto a
g:
	F = m.Env.PyObject_GetAttr(m, f, j)
	a = m.M
	b = F
	goto h
f:
	t = 0
	Fn6696(m, t)
	a = m.M
	u = m.G1
	Fn6255(m, u+83034, d, u+2714)
	a = m.M
	h = t
	goto c
}
func Fn6772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, h, l, C, n, o, b, D, E, p, q, r, s, c, j, t int32
	var F, e, G, H, I, J, K, i, u, v, f, w, x, y, z, A int32
	var B, g int32
	var d int64
	_ = D
	k = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	if l < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if C != 48 {
		goto c
	}
	n = m.G1
	o = l + -1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98]))) = o
	b = *(*int32)(unsafe.Add(a, uint32(n+963572+o<<2)+uint32(_consts[104])))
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
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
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
	Fn6255(m, w+44532, 665, w+2714)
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
func Fn6999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[105])))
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
func Fn7004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[107])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[110])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn7152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[113])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[112])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[115])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn7208(m *base.Module, l0 int32) {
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
	if z != x+4081 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[116])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+974132+g<<2+760))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn7220(m *base.Module, l0 int32) {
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
	if z != x+4085 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[117])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+974132+g<<2+832))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn7225(m *base.Module, l0 int32) {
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
	if z != x+4087 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[118])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[118]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+974132+g<<2+868))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn7303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[121])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[119])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[123])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn7377(m *base.Module, l0 int32) {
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
	if z != x+4179 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+975092+g<<2+816))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn7382(m *base.Module, l0 int32) {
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
	if z != x+4181 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[125])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[125]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+975092+g<<2+852))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn7454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[128])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[129])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[127])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[130])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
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
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 52389
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn7621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[134])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[131])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[132])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[135])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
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
func Fn7826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[136])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[137])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[140])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn8161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[143])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[141])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[142])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn8222(m *base.Module, l0 int32) {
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
	if z != x+4634 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[146])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[146]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+981924+g<<2+2528))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn8254(m *base.Module, l0 int32) {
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
	if z != x+4646 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[147])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[147]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+981924+g<<2+2744))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn8516(m *base.Module, l0 int32) {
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
	A = Fn8517(m, l0, e+12)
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
func Fn8613(m *base.Module) int32 {
	a := m.M
	var r, b, c, s, t, e, f, u, g, v, w, h, d, x, y, i int32
	var z, j, A, k, l, B, n, C, D, o, E, F, p, q int32
	r = m.G0
	b = r - 16
	m.G0 = b
	c = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	e = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152]))) = g
	if g == 0 {
		goto a
	}
	v = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = m.G1
	h = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[153]))) = h
	if h == 0 {
		goto a
	}
	d = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	i = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156]))) = i
	if i == 0 {
		goto a
	}
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	j = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	k = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	n = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160]))) = n
	if n == 0 {
		goto a
	}
	C = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	D = m.G1
	o = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[161]))) = o
	if o == 0 {
		goto a
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	F = m.G1
	p = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[162]))) = p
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
func Fn8628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[166])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[163])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[164])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[167])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn8656(m *base.Module, l0 int32) {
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
	A = Fn8657(m, l0, e+12)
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
func Fn8835(m *base.Module, l0 int32) float64 {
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
	O = Fn8827(m, l0, w, x)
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
	Q = Fn8827(m, l0, l0+16, z)
	a = m.M
	b = Q
	goto a
f:
	P = Fn8828(m, l0)
	a = m.M
	b = P
	goto a
g:
	A = m.G38
	if f == A {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		R = Fn8827(m, l0, B, C)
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
	L = m.Env.PyErr_Format(m, K, I+107166, c)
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
	o = Fn8624(m, N, c+12, -2147483647)
	a = m.M
	if o != 0 {
		e = o
		goto b
	}
	b = float64(-1)
	goto a
}
func Fn8907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[170])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[171])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[168])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[169])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[172])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn8934(m *base.Module, l0 int32) {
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
	A = Fn8935(m, l0, e+12)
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
func Fn8999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+60))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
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
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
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
	b = 0
a:
	return b
}
func Fn9075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn9076(m, e, l2, f, b+12, l7)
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
	G = Fn9077(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn9078(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn9254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[175])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[176])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[174])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[177])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn9276(m *base.Module, l0 int32) {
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
	A = Fn9277(m, l0, e+12)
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
func Fn9314(m *base.Module, l0 int32) {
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
	if z != x+5293 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+991300+g<<2+1592))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn9352(m *base.Module, l0 int32) {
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
	if z != x+5307 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[179])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 32 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[179]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+991300+g<<2+1844))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn9358(m *base.Module, l0 int32) {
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
	if z != x+5309 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[180])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 32 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[180]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+991300+g<<2+1880))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn9560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn9563(m, e, l2, f, b+12, l7)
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
	G = Fn9564(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn9565(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn9618(m *base.Module, l0 int32) {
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
	A = Fn9619(m, l0, e+12)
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
func Fn9786(m *base.Module, l0 int32) {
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
	A = Fn9787(m, l0, e+12)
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
func Fn10070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[183])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[184])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[181])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[182])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[185])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn10106(m *base.Module, l0 int32) {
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
	A = Fn10107(m, l0, e+12)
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
func Fn10183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn10187(m, e, l2, f, b+12, l7)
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
	G = Fn10188(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn10189(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn10192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	H = m.Env.PyErr_Format(m, G, E+72129, f)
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
	Fn10049(m, b)
	a = m.M
	goto a
}
func Fn10351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[189])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[186])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[187])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[190])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn10382(m *base.Module, l0 int32) {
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
	A = Fn10383(m, l0, e+12)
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
func Fn10614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[191])))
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
	m.Env.PyErr_SetString(m, O, L+25552)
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
func Fn10655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = Fn10658(m, l0, l1, l2, l3)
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
	P = Fn10657(m, B, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 70807
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, D+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn10682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[192])))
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
	m.Env.PyErr_SetString(m, O, L+25552)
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
func Fn10787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[193])))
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
	m.Env.PyErr_SetString(m, O, L+25552)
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
func Fn10812(m *base.Module, l0 int32) {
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
	A = Fn10813(m, l0, e+12)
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
func Fn10983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn10984(m, e, l2, f, b+12, l7)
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
	G = Fn10985(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn10986(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn11155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[196])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[194])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[195])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[198])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn11249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[201])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[202])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[199])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[200])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[203])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn11479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn11480(m, e, l2, f, b+12, l7)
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
	G = Fn11481(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn11482(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn11503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[204])))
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
func Fn11526(m *base.Module, l0 int32) {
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
	A = Fn11527(m, l0, e+12)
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
func Fn11648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[207])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[208])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[205])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[206])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[209])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn11723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[212])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[213])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[210])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[211])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[214])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn11841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[218])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[215])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[216])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[219])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn11869(m *base.Module, l0 int32) {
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
	A = Fn11870(m, l0, e+12)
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
func Fn11910(m *base.Module, l0 int32) {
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
	if z != x+6755 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[220])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 32 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[220]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+1029956+g<<2+3928))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn11915(m *base.Module, l0 int32) {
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
	if z != x+6757 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[221])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 32 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[221]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+1029956+g<<2+3964))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn12001(m *base.Module, l0 int32) {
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
	if z != x+6789 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[222])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 32 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[222]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+1029956+g<<2)+uint32(_consts[223]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn12359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	y = Fn12364(m, e, l2, f, b+12, l7)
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
	G = Fn12365(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+107785, b)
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
	H = Fn12366(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn12408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[226])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[227])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[224])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[225])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[228])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
