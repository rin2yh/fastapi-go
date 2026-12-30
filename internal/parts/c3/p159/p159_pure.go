//go:build !arm64 && !amd64

package p159

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p158"
	"unsafe"
)

func Fn256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 5
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 6
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 8
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 7
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn355(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+23 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[1])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 40 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[1]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+872340+h<<2+3024))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn403(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, e, f, u, v, w, x, k, y, z, A, i, d, l, n int32
	var B, C, D, g, o, p, h, E, q, j, F, G, H, r, s, I int32
	var J, b int32
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch f + -128 {
	case 0:
		goto f
	case 1:
		i = f
		goto b
	case 2:
		goto g
	default:
	}
	if f != 8 {
		i = f
		goto b
	}
	u = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	b = u
a:
	m.G0 = c + 16
	return b
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	E = m.G1
	q = c + 8
	j = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	if j != F {
		goto h
	}
	r = 24
i:
	s = *(*int32)(unsafe.Add(a, uint32(h+r)))
	if s == 0 {
		goto d
	}
	I = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, q, -2147483646, 0)
	a = m.M
	b = I
	goto a
b:
	if i&1 == 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != 0 {
		goto c
	}
	k = 0
	y = Fn433(m, l0)
	a = m.M
	if y < k {
		b = k
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = A
	goto b
g:
	w = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, c, 1, 0)
	a = m.M
	b = w
	goto a
f:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 1)
	a = m.M
	b = v
	goto a
j:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if B&2 == 0 {
		goto l
	}
	C = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, 0)
	a = m.M
	g = C
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		b = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = g
	goto a
l:
	D = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	g = D
	goto m
d:
	J = m.Env.PyObject_VectorcallDict(m, h, q, int32(-2147483646), int32(0))
	a = m.M
	b = J
	goto a
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+85)))
	if G&8 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+28))
	r = H
	goto i
}
func Fn675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn673(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn763(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 685000
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+685000)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+56743, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = T | 768
	u = m.Env.PyType_Ready(m, d+685000)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G12
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+56782, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G15
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G15
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, q, b, f, d, g, h, i, j, k, r, s, e, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l2 == d {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
g:
	if l5 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = s & 655
	switch e + -3 {
	case 0:
		goto h
	case 1:
		c = r + 344
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if e == 130 {
		goto j
	}
	if e != 642 {
		goto e
	}
	t = m.G2
	c = t + 345
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 347
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 346
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, e, f, u, v, w, x, k, y, z, A, i, d, l, n int32
	var B, C, D, g, o, p, h, E, q, j, F, G, H, r, s, I int32
	var J, b int32
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch f + -128 {
	case 0:
		goto f
	case 1:
		i = f
		goto b
	case 2:
		goto g
	default:
	}
	if f != 8 {
		i = f
		goto b
	}
	u = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	b = u
a:
	m.G0 = c + 16
	return b
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	E = m.G1
	q = c + 8
	j = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	if j != F {
		goto h
	}
	r = 24
i:
	s = *(*int32)(unsafe.Add(a, uint32(h+r)))
	if s == 0 {
		goto d
	}
	I = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, q, -2147483646, 0)
	a = m.M
	b = I
	goto a
b:
	if i&1 == 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != 0 {
		goto c
	}
	k = 0
	y = Fn1019(m, l0)
	a = m.M
	if y < k {
		b = k
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = A
	goto b
g:
	w = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, c, 1, 0)
	a = m.M
	b = w
	goto a
f:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 1)
	a = m.M
	b = v
	goto a
j:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if B&2 == 0 {
		goto l
	}
	C = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, 0)
	a = m.M
	g = C
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		b = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = g
	goto a
l:
	D = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	g = D
	goto m
d:
	J = m.Env.PyObject_VectorcallDict(m, h, q, int32(-2147483646), int32(0))
	a = m.M
	b = J
	goto a
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+85)))
	if G&8 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+28))
	r = H
	goto i
}
func Fn1098(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 690648
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+690648)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+56743, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))) = T | 768
	u = m.Env.PyType_Ready(m, d+690648)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G12
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+56782, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G15
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G15
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn1163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn1161(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn1212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 535
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 536
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 538
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 537
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1611(m *base.Module) int32 {
	a := m.M
	var p, b, h, q, i, r, j, s, t, u, v, w, x, e, y, k int32
	var z, l, A, B, C, D, E, F, f, G, n, H, o, I, J, K int32
	var L, N, O, c, g, d int32
	_, _, _, _, _, _ = r, w, z, E, H, N
	p = m.G0
	b = p - 48
	m.G0 = b
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	r = m.Env.PyObject_GetOptionalAttr(m, q, i, b+44)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = j
		y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
		z = m.Env.PyObject_GetOptionalAttr(m, y, k, b+44)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+44))
		if l != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = l
			G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
			n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
			H = m.Env.PyObject_GetOptionalAttr(m, G, n, b+44)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if o != 0 {
				c = m.G1
				g = m.G11
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = o
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = c + 887112
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = c + 886980
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = c + 886884
				d = 0
			} else {
				I = m.Env.PyErr_Occurred(m)
				a = m.M
				if I != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
					J = m.G1
					K = m.G13
					L = *(*int32)(unsafe.Add(a, uint32(K)))
					N = m.Env.PyErr_Format(m, L, J+67487, b+32)
					a = m.M
				}
				O = m.G1
				*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[23]))) = 0
				d = -1
			}
		} else {
			A = m.Env.PyErr_Occurred(m)
			a = m.M
			if A != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
				B = m.G1
				C = m.G13
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				E = m.Env.PyErr_Format(m, D, B+67487, b+16)
				a = m.M
			}
			F = m.G1
			*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[18]))) = 0
			d = -1
		}
	} else {
		s = m.Env.PyErr_Occurred(m)
		a = m.M
		if s != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			t = m.G1
			u = m.G13
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			w = m.Env.PyErr_Format(m, v, t+67487, b)
			a = m.M
		}
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16]))) = 0
		d = -1
	}
	m.G0 = b + 48
	return d
}
func Fn1890(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+942 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 40 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+887492+h<<2+2796))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn1967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn1965(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn2084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, q, b, f, d, g, h, i, j, k, r, s, e, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l2 == d {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
g:
	if l5 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = s & 655
	switch e + -3 {
	case 0:
		goto h
	case 1:
		c = r + 1101
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if e == 130 {
		goto j
	}
	if e != 642 {
		goto e
	}
	t = m.G2
	c = t + 1102
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 1104
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 1103
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn2340(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 712216
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+712216)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[30])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+56743, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = T | 768
	u = m.Env.PyType_Ready(m, d+712216)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G12
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+56782, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G15
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G15
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn2437(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 713704
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+713704)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+56743, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = T | 768
	u = m.Env.PyType_Ready(m, d+713704)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G12
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+56782, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G15
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G15
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn2660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto i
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
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn2757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn2755(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn3067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 1683
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 1684
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 1686
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 1685
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn3315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	Q = m.Env.PyNumber_InPlaceOr(m, l0, l1)
	a = m.M
	b = Q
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15740
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto i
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
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn3342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, i, e, B, j, C, k, D, E, d, l, n, F, c, o int32
	var p, G, H, f, q, r, s, t, u, v, w, x, y, I, J, K int32
	var g, z, h int32
	_ = K
	A = m.G0
	b = A - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if e != 0 {
		goto f
	}
	x = 1964
g:
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 47858
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, y+57119, b)
	a = m.M
	g = x
b:
	z = m.G1
	Fn3081(m, z+65540, g, z+843)
	a = m.M
	h = 0
c:
	m.G0 = b + 16
	return h
f:
	B = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int32)(unsafe.Add(a, uint32(C)+72))
	if k == 0 {
		goto h
	}
	D = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e, j)
	a = m.M
	d = D
i:
	if d != 0 {
		goto j
	}
	g = 1964
	goto b
h:
	E = m.Env.PyObject_GetAttr(m, e, j)
	a = m.M
	d = E
	goto i
j:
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
	F = m.G5
	if d == F {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if c != 0 {
		goto k
	}
	x = 1965
	goto g
a:
	u = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
		h = u
		goto c
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = v + 1
	h = w
	goto c
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
l:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	f = m.Env.PyObject_VectorcallMethod(m, H, b+8, int32(-2147483647), p)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if f == 0 {
		g = 1965
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn3351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, i, e, B, j, C, k, D, E, d, l, n, F, c, o int32
	var p, G, H, f, q, r, s, t, u, v, w, x, y, I, J, K int32
	var g, z, h int32
	_ = K
	A = m.G0
	b = A - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if e != 0 {
		goto f
	}
	x = 2090
g:
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 47858
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, y+57119, b)
	a = m.M
	g = x
b:
	z = m.G1
	Fn3081(m, z+65540, g, z+843)
	a = m.M
	h = 0
c:
	m.G0 = b + 16
	return h
f:
	B = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int32)(unsafe.Add(a, uint32(C)+72))
	if k == 0 {
		goto h
	}
	D = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e, j)
	a = m.M
	d = D
i:
	if d != 0 {
		goto j
	}
	g = 2090
	goto b
h:
	E = m.Env.PyObject_GetAttr(m, e, j)
	a = m.M
	d = E
	goto i
j:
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
	F = m.G5
	if d == F {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if c != 0 {
		goto k
	}
	x = 2091
	goto g
a:
	u = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
		h = u
		goto c
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = v + 1
	h = w
	goto c
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
l:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	f = m.Env.PyObject_VectorcallMethod(m, H, b+8, int32(-2147483647), p)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if f == 0 {
		g = 2091
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn3489(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 729568
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[41]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+729568)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[42])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+56743, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))) = T | 768
	u = m.Env.PyType_Ready(m, d+729568)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G12
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+56782, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G15
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G15
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn3553(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, f, j, k, w, x, y, z, e, l, A, B, C, D int32
	var n, o, E, g, c, d, p, q, r, F, G, H, I, J, K, L int32
	var N, s, t, h, i int32
	_ = J
	u = m.G0
	b = u - 32
	m.G0 = b
	v = m.G5
	if l1 == v {
		goto i
	}
	f = l1
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if k&1073741824 == 0 {
		goto k
	}
	if f == 0 {
		h = l0
		i = j
		goto b
	}
	w = m.G1
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+50114)
	a = m.M
a:
	m.G0 = b + 32
	return
i:
	f = 0
	goto j
b:
	m.Env.PyErr_SetObject(m, i, h)
	a = m.M
	goto a
k:
	if -1 < k {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if z&64 == 0 {
		goto d
	}
	if f == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if l&1073741824 == 0 {
		n = l
		goto e
	}
	if e != l0 {
		goto m
	}
	h = l1
	i = l0
	goto b
f:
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
n:
	m.Env.PyErr_SetObject(m, l0, d)
	a = m.M
	goto f
d:
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+37950)
	a = m.M
	goto a
c:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto g
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if F&64 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	G = m.G1
	H = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, G+96148, b)
	a = m.M
	goto f
h:
	if g == 0 {
		goto a
	}
	c = g
	goto c
e:
	if n&67108864 == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		c = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	c = l1
	goto c
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+84))
	n = D
	goto e
l:
	B = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	g = B
	goto h
m:
	A = m.Env.PyObject_IsSubclass(m, e, l0)
	a = m.M
	switch A + 1 {
	case 0:
		goto a
	case 1:
		goto p
	default:
		h = l1
		i = e
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	E = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	g = E
	goto h
}
func Fn3710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn3709(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn3853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, q, b, f, d, g, h, i, j, k, r, s, e, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l2 == d {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
g:
	if l5 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = s & 655
	switch e + -3 {
	case 0:
		goto h
	case 1:
		c = r + 2052
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if e == 130 {
		goto j
	}
	if e != 642 {
		goto e
	}
	t = m.G2
	c = t + 2053
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 2055
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 2054
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn4132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto i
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
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn4133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	Q = m.Env.PyNumber_And(m, l0, l1)
	a = m.M
	b = Q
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 38
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto i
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
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j <= 1073741823 {
		goto k
	}
	b = l1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	b = l0
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i&f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	b = l1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	b = l1
	goto a
}
func Fn4185(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 738316
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+738316)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[48])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+56743, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))) = T | 768
	u = m.Env.PyType_Ready(m, d+738316)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G12
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+56782, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G15
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G15
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn4358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, q, b, f, d, g, h, i, j, k, r, s, e, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l2 == d {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
g:
	if l5 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = s & 655
	switch e + -3 {
	case 0:
		goto h
	case 1:
		c = r + 2300
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if e == 130 {
		goto j
	}
	if e != 642 {
		goto e
	}
	t = m.G2
	c = t + 2301
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 2303
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 2302
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn4493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn4492(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn4556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	Q = m.Env.PyNumber_And(m, l0, l1)
	a = m.M
	b = Q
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 38
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto i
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
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j <= 1073741823 {
		goto k
	}
	b = l1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	b = l0
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i&f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	b = l1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	b = l1
	goto a
}
func Fn4643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, q, b, f, d, g, h, i, j, k, r, s, e, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l2 == d {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
g:
	if l5 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = s & 655
	switch e + -3 {
	case 0:
		goto h
	case 1:
		c = r + 2463
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if e == 130 {
		goto j
	}
	if e != 642 {
		goto e
	}
	t = m.G2
	c = t + 2464
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 2466
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 2465
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 2672
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 2673
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 2675
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 2674
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5038(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn5039(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+66883, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn5357(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 755904
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+755904)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[56])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+56743, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = T | 768
	u = m.Env.PyType_Ready(m, d+755904)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G12
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+56782, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G15
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G15
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn5379(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn5380(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+66883, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn5457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn5455(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn5505(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn5506(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+66883, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn5589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn5587(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn5618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 3019
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 3020
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 3022
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 3021
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn5769(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn5844(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, f, j, k, w, x, y, z, e, l, A, B, C, D int32
	var n, o, E, g, c, d, p, q, r, F, G, H, I, J, K, L int32
	var N, s, t, h, i int32
	_ = J
	u = m.G0
	b = u - 32
	m.G0 = b
	v = m.G5
	if l1 == v {
		goto i
	}
	f = l1
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if k&1073741824 == 0 {
		goto k
	}
	if f == 0 {
		h = l0
		i = j
		goto b
	}
	w = m.G1
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+50114)
	a = m.M
a:
	m.G0 = b + 32
	return
i:
	f = 0
	goto j
b:
	m.Env.PyErr_SetObject(m, i, h)
	a = m.M
	goto a
k:
	if -1 < k {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if z&64 == 0 {
		goto d
	}
	if f == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if l&1073741824 == 0 {
		n = l
		goto e
	}
	if e != l0 {
		goto m
	}
	h = l1
	i = l0
	goto b
f:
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
n:
	m.Env.PyErr_SetObject(m, l0, d)
	a = m.M
	goto f
d:
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+37950)
	a = m.M
	goto a
c:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto g
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if F&64 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	G = m.G1
	H = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, G+96148, b)
	a = m.M
	goto f
h:
	if g == 0 {
		goto a
	}
	c = g
	goto c
e:
	if n&67108864 == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		c = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	c = l1
	goto c
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+84))
	n = D
	goto e
l:
	B = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	g = B
	goto h
m:
	A = m.Env.PyObject_IsSubclass(m, e, l0)
	a = m.M
	switch A + 1 {
	case 0:
		goto a
	case 1:
		goto p
	default:
		h = l1
		i = e
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	E = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	g = E
	goto h
}
func Fn6021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn6019(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn6281(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn6284(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn6285(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+66883, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn6419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, b, N, j, k, l, O, n, o, p, P, q, r, s, t int32
	var u, g, v, w, Q, h, f, d, x, R, y, z, A, B, C, D int32
	var i, E, F, e, G, H, I, J, c int32
	var S int64
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[61])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = m.Env.PyObject_HasAttrWithError(m, b, N)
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
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = m.Env.PyObject_HasAttrWithError(m, b, O)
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
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = m.Env.PyObject_HasAttrWithError(m, b, P)
	a = m.M
	if q != 0 {
		goto q
	}
	r = 6
r:
	if q == -1 {
		goto s
	}
	s = r
t:
	switch s {
	default:
		c = b
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
a:
	return c
g:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(3))
	a = m.M
	if d != 0 {
		goto u
	}
	e = 0
f:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		c = e
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		c = e
		goto a
	}
	I = f
	J = e
	goto g
h:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q != 0 {
		c = 0
		goto a
	}
	goto b
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		c = 0
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	g = 0
	if u == g {
		I = b
		J = g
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
	r = 0
	goto r
s:
	s = 5
	goto t
u:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(x))) = S
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
x:
	i = m.Env.PyImport_ImportModuleLevelObject(m, l0, L, f, d, int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		e = i
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		e = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
	goto f
}
func Fn6476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn6475(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn6514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto i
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
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn6519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 3531
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 3532
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 3534
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 3533
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn6653(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+3553 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[63])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 36 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[63]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+931060+h<<2+1316))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn6770(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn6773(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn6774(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+66883, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn6930(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn6933(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn6934(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+66883, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn6985(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+3785 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[64])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+933988+h<<2+908))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn7062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 3861
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 3862
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 3864
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 3863
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn7074(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn7231(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn7234(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn7235(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+66883, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn7387(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn7440(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+4043 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[66])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[66]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+936804+h<<2+1036))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn7562(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 791536
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+791536)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+56743, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = T | 768
	u = m.Env.PyType_Ready(m, d+791536)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G12
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+56782, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[67])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[67])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G15
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G15
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn7578(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn7581(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn7582(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+66883, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn7678(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 793224
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+793224)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[73])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+56743, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))) = T | 768
	u = m.Env.PyType_Ready(m, d+793224)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G12
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+56782, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[72])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[72])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G15
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G15
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn7694(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn7697(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn7698(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+66883, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn7826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto i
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
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn8007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn8005(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn8095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 4467
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 4468
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 4470
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 4469
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn8103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto i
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
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn8164(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, r, b, s, t, k, u, v, c, w, i, x, y, z, A, B int32
	var C, d, D, E, F, l, n, o, G, H, f, I, J, K, L, j int32
	var N, e, O, P, Q, p, q, g int32
	h = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if s == h {
		goto f
	}
	Fn8124(m, l0)
	a = m.M
	g = h
c:
	m.G0 = b + 16
	return g
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k == 0 {
		goto g
	}
	u = m.G5
	v = Fn8125(m, l0, k, u, b+8)
	a = m.M
	j = v
e:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(N)
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch j {
	case 0:
		goto h
	case 1:
		g = e
		goto c
	default:
	}
a:
	g = 0
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto i
	}
	w = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[79])))
	if i != x {
		goto j
	}
	y = Fn8164(m, c)
	a = m.M
	f = y
d:
	if f != 0 {
		goto k
	}
	I = Fn8126(m, l0, b+8)
	a = m.M
	j = I
	goto e
i:
	K = m.G5
	L = Fn8127(m, l0, K, b+8, 0)
	a = m.M
	j = L
	goto e
j:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[80])))
	if i != A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	B = m.G5
	C = Fn8123(m, c, B, b+12)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch C {
	case 0:
		goto m
	case 1:
		f = d
		goto d
	default:
	}
b:
	f = 0
	goto d
l:
	G = *(*int32)(unsafe.Add(a, uint32(i)+112))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	f = H
	goto d
m:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	l = 0
	Fn8131(m, d, base.B2i32(E == F), l)
	a = m.M
	if d == l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
k:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	g = f
	goto c
h:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[78])))
	Fn8131(m, e, base.B2i32(P == Q), 1)
	a = m.M
	if e == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn8243(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+4491 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[81])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[81]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+941972+h<<2+2656))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn8434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, u, d, v, e, f, g, w, h, i, x, y, j, z int32
	var k, l, A, B, n, o, C, p, D, q, E, r, F, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = O
	s = m.G0
	c = s - 16
	m.G0 = c
	t = m.G5
	if l0 == t {
		goto e
	}
	u = m.G5
	if l1 == u {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = v * (1 - d&3)
	if e != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	P = m.G5
	Q = m.Env.PyNumber_Add(m, P, l1)
	a = m.M
	b = Q
	goto a
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto b
	}
	C = m.G37
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if C != p {
		b = p
		goto a
	}
	D = m.G37
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < q {
		goto b
	}
	E = m.G37
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	if r != 0 {
		goto b
	}
	F = m.G37
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+104678, c)
	a = m.M
	b = 0
	goto a
d:
	z = m.G28
	k = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto c
	}
	A = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = A
	goto a
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y&1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = w * (1 - g&3)
	if h != 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	b = l1
	goto a
j:
	x = m.Env.PyLong_FromSsize_t(m, h+e)
	a = m.M
	b = x
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
}
func Fn8472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[82])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 4689
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 4690
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 4692
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 4691
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn8491(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn8494(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn8495(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+66883, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn8543(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+4695 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[83])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[83]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+945652+h<<2+2504))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn8559(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+4701 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[84])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+945652+h<<2+2612))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn8579(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+4709 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[85])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[85]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+945652+h<<2+2756))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn8625(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+4727 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[86])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+945652+h<<2+3080))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn8680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn8678(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn8842(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn8845(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn8846(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+66883, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn9044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto i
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
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn9176(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+5062 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[87])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[87]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+951316+h<<2+1084))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn9356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 5247
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 5248
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 5250
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 5249
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn9429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn9427(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn9486(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 826020
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+826020)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[90])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+56743, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))) = T | 768
	u = m.Env.PyType_Ready(m, d+826020)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G12
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+56782, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G15
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G15
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn9647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 5392
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 5393
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 5395
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 5394
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn9675(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn9729(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+5404 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[95])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+956852+h<<2+2420))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn9735(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+5406 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[96])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+956852+h<<2+2456))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn9843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	Q = m.Env.PyNumber_And(m, l0, l1)
	a = m.M
	b = Q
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 38
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto i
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
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j <= 1073741823 {
		goto k
	}
	b = l1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	b = l0
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i&f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	b = l1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	b = l1
	goto a
}
func Fn9909(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 832536
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+832536)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[98])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+56743, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))) = T | 768
	u = m.Env.PyType_Ready(m, d+832536)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G12
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+56782, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G15
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G15
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn9929(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn9998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, g, c, o, h, p, i, j, E, q, F, d, r, s int32
	var k, l, t, G, u, v, H, I, J, K, w, e, L, x, y, z int32
	var n, N, A, B, O, P, Q, R, S, T, f int32
	_, _ = K, S
	C = m.G0
	b = C - 48
	m.G0 = b
	D = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if D == 0 {
		goto a
	}
	g = l3 << 2
	c = l1 + g
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto d
	}
	h = c + 4
	p = o
	i = l2 + g
	j = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = m.Env.PyDict_GetItemRef(m, l0, E, b+44)
	a = m.M
	if q == 0 {
		d = j
		goto f
	}
	if q <= -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	d = j + 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto g
	}
	s = 4
	if d < l4 {
		h = h + s
		p = r
		i = i + s
		j = d
		goto e
	}
g:
	if l4 <= d {
		f = 0
		goto b
	}
d:
	if l6 == 0 {
		goto h
	}
	k = 0
	if l3 == k {
		f = k
		goto b
	}
	l = l1
	t = g
i:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto j
	}
	if v != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+104738, b+16)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 48
	return f
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	L = m.Env.PyDict_Next(m, l0, b+44, b+40, e)
	a = m.M
	if L == e {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto l
	}
	z = y
	n = c + 4
m:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N == x {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		z = A
		n = n + 4
		goto m
	}
l:
	B = Fn9996(m, x, l1, c, b+36, l5)
	a = m.M
	if B == 1 {
		goto c
	}
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = m.G1
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+104789, b)
	a = m.M
	goto a
j:
	w = t + -4
	if w != 0 {
		l = l + 4
		t = w
		goto i
	}
	f = k
	goto b
c:
	T = m.Env.PyDict_Next(m, l0, b+44, b+40, int32(0))
	a = m.M
	if T != 0 {
		goto k
	}
	goto a
	goto a
}
func Fn10086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, q, b, f, d, g, h, i, j, k, r, s, e, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l2 == d {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
g:
	if l5 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = s & 655
	switch e + -3 {
	case 0:
		goto h
	case 1:
		c = r + 5631
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if e == 130 {
		goto j
	}
	if e != 642 {
		goto e
	}
	t = m.G2
	c = t + 5632
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 5634
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 5633
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, f, j, k, w, x, y, z, e, l, A, B, C, D int32
	var n, o, E, g, c, d, p, q, r, F, G, H, I, J, K, L int32
	var N, s, t, h, i int32
	_ = J
	u = m.G0
	b = u - 32
	m.G0 = b
	v = m.G5
	if l1 == v {
		goto i
	}
	f = l1
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if k&1073741824 == 0 {
		goto k
	}
	if f == 0 {
		h = l0
		i = j
		goto b
	}
	w = m.G1
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+50114)
	a = m.M
a:
	m.G0 = b + 32
	return
i:
	f = 0
	goto j
b:
	m.Env.PyErr_SetObject(m, i, h)
	a = m.M
	goto a
k:
	if -1 < k {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if z&64 == 0 {
		goto d
	}
	if f == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if l&1073741824 == 0 {
		n = l
		goto e
	}
	if e != l0 {
		goto m
	}
	h = l1
	i = l0
	goto b
f:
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
n:
	m.Env.PyErr_SetObject(m, l0, d)
	a = m.M
	goto f
d:
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+37950)
	a = m.M
	goto a
c:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto g
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if F&64 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	G = m.G1
	H = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, G+96148, b)
	a = m.M
	goto f
h:
	if g == 0 {
		goto a
	}
	c = g
	goto c
e:
	if n&67108864 == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		c = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	c = l1
	goto c
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+84))
	n = D
	goto e
l:
	B = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	g = B
	goto h
m:
	A = m.Env.PyObject_IsSubclass(m, e, l0)
	a = m.M
	switch A + 1 {
	case 0:
		goto a
	case 1:
		goto p
	default:
		h = l1
		i = e
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	E = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	g = E
	goto h
}
func Fn10441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto i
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
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn10461(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn10693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, q, b, f, d, g, h, i, j, k, r, s, e, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l2 == d {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
g:
	if l5 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = s & 655
	switch e + -3 {
	case 0:
		goto h
	case 1:
		c = r + 5981
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if e == 130 {
		goto j
	}
	if e != 642 {
		goto e
	}
	t = m.G2
	c = t + 5982
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 5984
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 5983
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10722(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn11033(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn11358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 6334
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 6335
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 6337
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 6336
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn11375(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn11636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 6511
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 6512
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 6514
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 6513
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn11655(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn11710(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+6523 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[106])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[106]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+975684+h<<2)+uint32(_consts[107]))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn11870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	Q = m.Env.PyNumber_And(m, l0, l1)
	a = m.M
	b = Q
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 38
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto i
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
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j <= 1073741823 {
		goto k
	}
	b = l1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	b = l0
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i&f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	b = l1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	b = l1
	goto a
}
func Fn11889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, u, v, d, w, e, f, g, x, h, i, y, z, j int32
	var A, k, l, B, C, n, o, D, p, E, q, F, r, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G28
	if t != u {
		goto e
	}
	v = m.G5
	if l1 == v {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = w * (1 - d&3)
	if e != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f <= 1073741823 {
		goto h
	}
	b = l0
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_And(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(C)+48))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if o == 0 {
		goto b
	}
	D = m.G37
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != p {
		b = p
		goto a
	}
	E = m.G37
	q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < q {
		goto b
	}
	F = m.G37
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = r
	if r != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 38
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+104678, c)
	a = m.M
	b = 0
	goto a
d:
	A = m.G28
	k = *(*int32)(unsafe.Add(a, uint32(A)+48))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if l == 0 {
		goto c
	}
	B = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = B
	goto a
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if z&1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j <= 1073741823 {
		goto i
	}
	b = l1
	goto a
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = x * (1 - g&3)
	if h != 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto k
	}
	b = l1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	b = l0
	goto a
j:
	y = m.Env.PyLong_FromSsize_t(m, h&e)
	a = m.M
	b = y
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	b = l1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	b = l1
	goto a
}
func Fn12043(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn12190(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 864712
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[108]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+864712)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[109])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+56743, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112]))) = T | 768
	u = m.Env.PyType_Ready(m, d+864712)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G12
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+56782, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G15
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G15
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn12193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, q, b, f, d, g, h, i, j, k, r, s, e, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l2 == d {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
g:
	if l5 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = s & 655
	switch e + -3 {
	case 0:
		goto h
	case 1:
		c = r + 6834
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if e == 130 {
		goto j
	}
	if e != 642 {
		goto e
	}
	t = m.G2
	c = t + 6835
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 6837
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 6836
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn12277(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn12436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, n, I, J, K, o, p, q, L, h, f, r, c, s, d int32
	var N, i, t, O, P, u, Q, e, v, w, x, y, g, z, A, B int32
	var R, C, D, E, j, k, l, F, G int32
	H = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[114])))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = m.G32
	if I != J {
		goto b
	}
	K = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, b)
	a = m.M
	if K == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o <= 1073741823 {
		goto k
	}
	c = b
a:
	s = 0
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == s {
		D = s
		E = c
		goto c
	}
	N = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[115])))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		u = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[115])))
	u = P
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	e = m.Env.PyNumber_Add(m, c, d)
	a = m.M
	if e != 0 {
		goto m
	}
	j = d
	k = c
	l = 0
d:
	Fn12373(m, j)
	a = m.M
	Fn12373(m, k)
	a = m.M
	Fn12373(m, l)
	a = m.M
	F = m.G1
	Fn12383(m, F+88153, 34, F+2714)
	a = m.M
	G = 0
n:
	return G
c:
	j = D
	k = E
	l = 0
	goto d
e:
	D = C
	E = 0
	goto c
f:
	if 1073741823 < h {
		c = f
		goto a
	}
	r = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
b:
	q = m.Env.PySequence_List(m, b)
	a = m.M
	if q == 0 {
		C = b
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	h = L
	f = q
	goto f
k:
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	h = p
	f = b
	goto f
m:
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
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	g = m.Env.PySequence_List(m, e)
	a = m.M
	if g == 0 {
		z = 0
		j = z
		k = z
		l = e
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	R = m.Env.PyList_Sort(m, g)
	a = m.M
	if -1 < R {
		G = g
		goto n
	}
	C = g
	goto e
}
func Fn12450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 6979
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 6980
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 6982
	goto a
e:
	v = m.G1
	w = m.G19
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+39335)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 6981
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn12468(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn12614(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
