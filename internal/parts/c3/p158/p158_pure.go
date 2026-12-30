//go:build !arm64 && !amd64

package p158

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p157"
	"unsafe"
)

func Fn260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	b = m.Env.X_PyObject_GC_New(m, p)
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 195
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 196
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 198
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 197
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn846(m, k)
	a = m.M
	Fn846(m, j)
	a = m.M
	Fn846(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+94289, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 340
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 341
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 343
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 342
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn1065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn1192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 529
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 530
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 532
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 531
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn1493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn1713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 861
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 862
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 864
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 863
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn1894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	b = m.Env.X_PyObject_GC_New(m, p)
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 964
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 965
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 967
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 966
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn2009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn2271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn2430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, q, f, d, g, h, i, j, r, s, t, e, u, v int32
	var w, x, y, k, l, z, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q + 708144
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 1
f:
	if l3 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	r = m.G2
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	e = t & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = r + 1291
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	u = m.G2
	c = u + 1292
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	z = m.G2
	c = z + 1294
	goto a
d:
	w = m.G1
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	v = m.G2
	c = v + 1293
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn2480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn2523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 1344
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 1345
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1347
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 1346
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn2574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn2602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, x, y, z, f, j, A, B, g, k, C, D, E, F, d, h int32
	var l, n, G, H, I, J, e, i, o, p, K, q, r, s, L, t int32
	var u, N, v, w, O, P, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = m.G12
	if b != x {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(l1) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(z+l1<<2)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
	return f
a:
	return c
b:
	P = Fn2609(m, l0, l1)
	a = m.M
	c = P
	goto a
d:
	A = m.G29
	if b != A {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(B) <= uint32(l1) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+16))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	return g
e:
	C = m.G9
	if b != C {
		goto f
	}
	D = m.G9
	E = *(*int32)(unsafe.Add(a, uint32(D)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if d != 0 {
		goto g
	}
	return 0
f:
	G = m.G33
	if b != G {
		goto h
	}
	H = m.G33
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto i
	}
	return 0
g:
	h = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		c = h
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return h
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	q = K & 96
	if q == 32 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto c
	}
	L = Fn2608(m, l0, s, l1)
	a = m.M
	return L
i:
	i = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = i
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return i
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		N = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return N
	}
j:
	if q != 32 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 0 {
		goto b
	}
	O = Fn2608(m, l0, w, l1)
	a = m.M
	return O
}
func Fn2635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 1401
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 1402
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1404
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 1403
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn2654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn2681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, x, y, z, f, j, A, B, g, k, C, D, E, F, d, h int32
	var l, n, G, H, I, J, e, i, o, p, K, q, r, s, L, t int32
	var u, N, v, w, O, P, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = m.G12
	if b != x {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(l1) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(z+l1<<2)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
	return f
a:
	return c
b:
	P = Fn2687(m, l0, l1)
	a = m.M
	c = P
	goto a
d:
	A = m.G29
	if b != A {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(B) <= uint32(l1) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+16))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	return g
e:
	C = m.G9
	if b != C {
		goto f
	}
	D = m.G9
	E = *(*int32)(unsafe.Add(a, uint32(D)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if d != 0 {
		goto g
	}
	return 0
f:
	G = m.G33
	if b != G {
		goto h
	}
	H = m.G33
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto i
	}
	return 0
g:
	h = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		c = h
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return h
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	q = K & 96
	if q == 32 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto c
	}
	L = Fn2686(m, l0, s, l1)
	a = m.M
	return L
i:
	i = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = i
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return i
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		N = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return N
	}
j:
	if q != 32 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 0 {
		goto b
	}
	O = Fn2686(m, l0, w, l1)
	a = m.M
	return O
}
func Fn2803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn3017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn3081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, q, f, d, g, h, i, j, r, s, t, e, u, v int32
	var w, x, y, k, l, z, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q + 719472
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 1
f:
	if l3 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	r = m.G2
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11])))
	e = t & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = r + 1675
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	u = m.G2
	c = u + 1676
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	z = m.G2
	c = z + 1678
	goto a
d:
	w = m.G1
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	v = m.G2
	c = v + 1677
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn3242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn3385(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, x, e, c, f, Q, y, z, A, B, g, R, C, D, S, p int32
	var E, q, T, b, h, U, V, r, i, d, j, F, G, W, k, H int32
	var l, n, o, X, I, Y, J, Z, K, aa, s, t, L, u, v, ab int32
	var N, O, w int32
	_ = S
	P = m.G0
	x = 16
	e = P - x
	m.G0 = e
	c = e + 17
	f = l0
d:
	Q = m.G1
	y = 100
	z = base.I32_div_s(f, y)
	A = f - z*y
	B = A >> 31
	g = A ^ B - B
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q+319376+g<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+-3))) = uint16(R)
	C = c + -2
	if 198 < uint32(f+99) {
		c = C
		f = z
		goto d
	}
	D = c + -3
	S = base.B2i32(uint32(g) < 10)
	if uint32(g) < 10 {
		goto e
	}
	p = D
f:
	E = e + x - p
	if -1 < l0 {
		b = E
		h = p
		goto g
	}
	if uint32(g) < 10 {
		goto h
	}
	q = c + -4
i:
	T = 45
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(T)
	b = E + 1
	h = q
g:
	if b != 1 {
		goto j
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	V = m.Env.PyUnicode_FromOrdinal(m, U)
	a = m.M
	w = V
a:
	m.G0 = e + 16
	return w
e:
	p = C
	goto f
h:
	q = D
	goto i
j:
	r = 0
	if r < b {
		goto k
	}
	i = r
l:
	d = m.Env.PyUnicode_New(m, i, int32(127))
	a = m.M
	if d == 0 {
		w = r
		goto a
	}
	j = i - b
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F&32 == 0 {
		goto m
	}
	if F&64 != 0 {
		goto n
	}
	G = 28
o:
	k = d + G
p:
	if j < 1 {
		goto b
	}
	if j == 0 {
		goto b
	}
	base.MemoryFill(m, k, int32(32), j)
b:
	if b < 1 {
		goto c
	}
	H = b & 3
	if uint32(b) < 4 {
		t = 0
		goto q
	}
	l = 0
r:
	n = k + j + l
	o = h + l
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(X)
	I = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o+I))))
	*(*uint8)(unsafe.Add(a, uint32(n+I))) = uint8(Y)
	J = 2
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o+J))))
	*(*uint8)(unsafe.Add(a, uint32(n+J))) = uint8(Z)
	K = 3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o+K))))
	*(*uint8)(unsafe.Add(a, uint32(n+K))) = uint8(aa)
	s = l + 4
	if b&2147483644 != s {
		l = s
		goto r
	}
	if H == 0 {
		goto c
	}
	t = s
q:
	L = H
	u = h + t
	v = k + (t + i - b)
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ab)
	N = 1
	O = L + -1
	if O != 0 {
		L = O
		u = u + N
		v = v + N
		goto s
	}
c:
	w = d
	goto a
k:
	i = b
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(d)+28))
	k = W
	goto p
n:
	G = 20
	goto o
}
func Fn3476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn3603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn3760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn3788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn3787(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn3965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn4020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, w, b, j, k, x, l, c, d, n, o, p, y, z, A, B int32
	var C, D, E, F, g, q, h, G, H, r, I, s, t, e, J, K int32
	var L, f, u, v int32
	_ = C
	i = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if k&1073741824 == i {
		goto g
	}
	g = i
	q = j
	h = l0
h:
	if l1 == 0 {
		goto i
	}
	G = m.G5
	if l1 != G {
		goto j
	}
	e = 0
b:
	m.Env.PyException_SetCause(m, h, e)
	a = m.M
i:
	m.Env.PyErr_SetObject(m, q, h)
	a = m.M
c:
	if g == 0 {
		goto a
	}
	f = g
k:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = b + 16
	return
g:
	if -1 < k {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if x&64 == 0 {
		goto d
	}
	l = 0
	c = m.Env.PyTuple_New(m, l)
	a = m.M
	if c == l {
		goto a
	}
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if y&64 == 0 {
		goto l
	}
	g = d
	q = l0
	h = d
	goto h
d:
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+37251)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	z = m.G1
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, z+94311, b)
	a = m.M
	f = d
	goto k
m:
	J = m.G1
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.Env.PyErr_SetString(m, L, J+37203)
	a = m.M
	goto c
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if -1 < r {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if I&64 == 0 {
		goto f
	}
	s = m.Env.PyObject_CallObject(m, l1, int32(0))
	a = m.M
	if s != 0 {
		e = s
		goto b
	}
	goto c
f:
	if r&1073741824 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	e = l1
	goto b
}
func Fn4053(m *base.Module) int32 {
	a := m.M
	var v, b, k, c, e, w, x, y, z, A, l, f, B, C, D, E int32
	var F, n, g, G, H, I, J, K, o, d, L, N, O, P, Q, R int32
	var p, q, r, i, s, j, t, u, h int32
	v = m.G0
	b = v - 32
	m.G0 = b
	k = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		h = k
		goto a
	}
	e = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	l = Fn4062(m, b+20, b+24, y, z, A, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))) = l
	if l == 0 {
		goto b
	}
	f = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	n = Fn4062(m, b+16, b+24, D, E, F, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))) = n
	if n == 0 {
		goto b
	}
	g = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	o = Fn4062(m, b+12, b+24, I, J, K, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = o
	if o == 0 {
		goto b
	}
	d = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	p = Fn4062(m, b+8, b+24, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = p
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		h = 0
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	i = 0
	if r == i {
		u = i
		goto c
	}
	h = i
a:
	m.G0 = b + 32
	return h
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = u
	goto a
b:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		h = k
		goto a
	}
	j = -1
	t = s + j
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		h = j
		goto a
	}
	u = j
	goto c
}
func Fn4062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, t, f, b, n, u, K, v, o, w, L, x, p, y, N, z int32
	var A, B, q, O, r, g, C, d, h, D, s, E, i, F, j, k int32
	var l, G, H, e, I, J int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 3
	f = int32(uint32(c)>>(uint(t)%32)) & t
	b = m.Env.PyTuple_New(m, f)
	a = m.M
	if b == 0 {
		return 0
	}
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		v = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = K
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if f == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		x = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = L
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	if f == 2 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		z = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = N
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
b:
	A = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if A != 0 {
		goto h
	}
	e = 0
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
h:
	B = 0
	if l4 == B {
		d = B
		goto c
	}
	q = 0
	O = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	r = O<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, q, r)
	a = m.M
	if g == q {
		e = q
		goto a
	}
	C = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if C != 0 {
		goto i
	}
	k = g
	l = 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		e = l
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto a
c:
	h = 1
	D = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	if d != 0 {
		goto k
	}
	E = s
l:
	i = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[33])))
	if l4 != 0 {
		goto m
	}
	F = s
n:
	j = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&h, int32(uint32(c)>>(uint(h)%32))&h, int32(uint32(c)>>2)&h, f, int32(0), int32(uint32(c)>>5)&1023, E, i, i, A, i, i, l2, l3, l3, int32(uint32(c)>>15)&63, F, s)
	a = m.M
	if j == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = 0
o:
	if d == 0 {
		e = j
		goto a
	}
	k = d
	l = j
	goto j
i:
	if r == 0 {
		d = g
		goto c
	}
	base.MemoryFill(m, C, int32(0), r)
	d = g
	goto c
k:
	E = d
	goto l
m:
	F = l4
	goto n
}
func Fn4075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn4145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn4175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, w, b, j, k, x, l, c, d, n, o, p, y, z, A, B int32
	var C, D, E, F, g, q, h, G, H, r, I, s, t, e, J, K int32
	var L, f, u, v int32
	_ = C
	i = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if k&1073741824 == i {
		goto g
	}
	g = i
	q = j
	h = l0
h:
	if l1 == 0 {
		goto i
	}
	G = m.G5
	if l1 != G {
		goto j
	}
	e = 0
b:
	m.Env.PyException_SetCause(m, h, e)
	a = m.M
i:
	m.Env.PyErr_SetObject(m, q, h)
	a = m.M
c:
	if g == 0 {
		goto a
	}
	f = g
k:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = b + 16
	return
g:
	if -1 < k {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if x&64 == 0 {
		goto d
	}
	l = 0
	c = m.Env.PyTuple_New(m, l)
	a = m.M
	if c == l {
		goto a
	}
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if y&64 == 0 {
		goto l
	}
	g = d
	q = l0
	h = d
	goto h
d:
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+37251)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	z = m.G1
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, z+94311, b)
	a = m.M
	f = d
	goto k
m:
	J = m.G1
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.Env.PyErr_SetString(m, L, J+37203)
	a = m.M
	goto c
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if -1 < r {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if I&64 == 0 {
		goto f
	}
	s = m.Env.PyObject_CallObject(m, l1, int32(0))
	a = m.M
	if s != 0 {
		e = s
		goto b
	}
	goto c
f:
	if r&1073741824 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	e = l1
	goto b
}
func Fn4261(m *base.Module) int32 {
	a := m.M
	var v, b, c, w, x, y, g, h, z, i, j, A, k, d, B, C int32
	var l, e, n, D, E, o, p, q, r, s, f, F, t, u int32
	var G, H, I, J, K int64
	v = m.G0
	b = v - 16
	m.G0 = b
	c = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	y = m.G5
	g = m.Env.PySlice_New(m, w, x, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40]))) = k
	if k == 0 {
		goto a
	}
	d = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	G = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	n = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))) = n
	if n == 0 {
		goto a
	}
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = m.G1
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[47]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	J = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[51]))) = s
	if s == 0 {
		goto a
	}
	f = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	K = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))) = t
	if t != 0 {
		u = 0
		goto b
	}
a:
	u = -1
b:
	m.G0 = b + 16
	return u
}
func Fn4274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, x, y, z, f, j, A, B, g, k, C, D, E, F, d, h int32
	var l, n, G, H, I, J, e, i, o, p, K, q, r, s, L, t int32
	var u, N, v, w, O, P, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = m.G12
	if b != x {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(l1) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(z+l1<<2)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
	return f
a:
	return c
b:
	P = Fn4289(m, l0, l1)
	a = m.M
	c = P
	goto a
d:
	A = m.G29
	if b != A {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(B) <= uint32(l1) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+16))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	return g
e:
	C = m.G9
	if b != C {
		goto f
	}
	D = m.G9
	E = *(*int32)(unsafe.Add(a, uint32(D)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if d != 0 {
		goto g
	}
	return 0
f:
	G = m.G33
	if b != G {
		goto h
	}
	H = m.G33
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto i
	}
	return 0
g:
	h = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		c = h
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return h
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	q = K & 96
	if q == 32 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto c
	}
	L = Fn4288(m, l0, s, l1)
	a = m.M
	return L
i:
	i = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = i
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return i
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		N = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return N
	}
j:
	if q != 32 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 0 {
		goto b
	}
	O = Fn4288(m, l0, w, l1)
	a = m.M
	return O
}
func Fn4331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn4539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn4569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn4568(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn4779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn4891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn4940(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, w, b, j, k, x, l, c, d, n, o, p, y, z, A, B int32
	var C, D, E, F, g, q, h, G, H, r, I, s, t, e, J, K int32
	var L, f, u, v int32
	_ = C
	i = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if k&1073741824 == i {
		goto g
	}
	g = i
	q = j
	h = l0
h:
	if l1 == 0 {
		goto i
	}
	G = m.G5
	if l1 != G {
		goto j
	}
	e = 0
b:
	m.Env.PyException_SetCause(m, h, e)
	a = m.M
i:
	m.Env.PyErr_SetObject(m, q, h)
	a = m.M
c:
	if g == 0 {
		goto a
	}
	f = g
k:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = b + 16
	return
g:
	if -1 < k {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if x&64 == 0 {
		goto d
	}
	l = 0
	c = m.Env.PyTuple_New(m, l)
	a = m.M
	if c == l {
		goto a
	}
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if y&64 == 0 {
		goto l
	}
	g = d
	q = l0
	h = d
	goto h
d:
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+37251)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	z = m.G1
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, z+94311, b)
	a = m.M
	f = d
	goto k
m:
	J = m.G1
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.Env.PyErr_SetString(m, L, J+37203)
	a = m.M
	goto c
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if -1 < r {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if I&64 == 0 {
		goto f
	}
	s = m.Env.PyObject_CallObject(m, l1, int32(0))
	a = m.M
	if s != 0 {
		e = s
		goto b
	}
	goto c
f:
	if r&1073741824 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	e = l1
	goto b
}
func Fn5033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, t, f, b, n, u, K, v, o, w, L, x, p, y, N, z int32
	var A, B, q, O, r, g, C, d, h, D, s, E, i, F, j, k int32
	var l, G, H, e, I, J int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 3
	f = int32(uint32(c)>>(uint(t)%32)) & t
	b = m.Env.PyTuple_New(m, f)
	a = m.M
	if b == 0 {
		return 0
	}
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		v = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = K
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if f == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		x = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = L
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	if f == 2 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		z = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = N
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
b:
	A = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if A != 0 {
		goto h
	}
	e = 0
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
h:
	B = 0
	if l4 == B {
		d = B
		goto c
	}
	q = 0
	O = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	r = O<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, q, r)
	a = m.M
	if g == q {
		e = q
		goto a
	}
	C = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if C != 0 {
		goto i
	}
	k = g
	l = 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		e = l
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto a
c:
	h = 1
	D = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
	if d != 0 {
		goto k
	}
	E = s
l:
	i = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[56])))
	if l4 != 0 {
		goto m
	}
	F = s
n:
	j = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&h, int32(uint32(c)>>(uint(h)%32))&h, int32(uint32(c)>>2)&h, f, int32(0), int32(uint32(c)>>5)&1023, E, i, i, A, i, i, l2, l3, l3, int32(uint32(c)>>15)&63, F, s)
	a = m.M
	if j == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = 0
o:
	if d == 0 {
		e = j
		goto a
	}
	k = d
	l = j
	goto j
i:
	if r == 0 {
		d = g
		goto c
	}
	base.MemoryFill(m, C, int32(0), r)
	d = g
	goto c
k:
	E = d
	goto l
m:
	F = l4
	goto n
}
func Fn5047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn5175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn5347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, b int32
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
	b = 0
a:
	return b
}
func Fn5356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn5500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn5529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn5527(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn5631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn5660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn5658(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn5691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, f, b, l, s, K, t, n, u, L, v, o, w, N, x, y int32
	var z, p, O, q, g, A, d, B, C, D, r, E, h, F, i, j int32
	var k, G, H, e, I, J int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(uint32(c)>>4) & 3
	b = m.Env.PyTuple_New(m, f)
	a = m.M
	if b == 0 {
		return 0
	}
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < s {
		t = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = K
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if f == 1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		v = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = L
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	if f == 2 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		x = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = N
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
b:
	y = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if y != 0 {
		goto h
	}
	e = 0
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
h:
	z = 0
	if l4 == z {
		d = z
		goto c
	}
	p = 0
	O = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	q = O<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, p, q)
	a = m.M
	if g == p {
		e = p
		goto a
	}
	A = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if A != 0 {
		goto i
	}
	j = g
	k = 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		e = k
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
	goto a
c:
	B = 3
	C = 1
	D = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	if d != 0 {
		goto k
	}
	E = r
l:
	h = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	if l4 != 0 {
		goto m
	}
	F = r
n:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&B, int32(uint32(c)>>2)&C, int32(uint32(c)>>(uint(B)%32))&C, f, int32(0), int32(uint32(c)>>6)&1023, E, h, h, y, h, h, l2, l3, l3, int32(uint32(c)>>16)&127, F, r)
	a = m.M
	if i == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
o:
	if d == 0 {
		e = i
		goto a
	}
	j = d
	k = i
	goto j
i:
	if q == 0 {
		d = g
		goto c
	}
	base.MemoryFill(m, A, int32(0), q)
	d = g
	goto c
k:
	E = d
	goto l
m:
	F = l4
	goto n
}
func Fn5706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn5882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn5912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn5910(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn6059(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G39
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G39
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[61]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[62]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[63])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G19
	if d == N {
		goto k
	}
	O = m.G19
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+761064, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G39
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[63]))) = c
	e = 0
	goto a
}
func Fn6096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn6229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn6336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn6366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn6365(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn6483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn6637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn6789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn6937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn7119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn7167(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, z, A, B, f, l, C, D, E, g, n, F, G, H, I, J int32
	var h, d, i, o, p, K, L, N, O, j, e, k, q, r, P, s int32
	var t, u, Q, v, w, R, x, y, S, T, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = m.G12
	if c != z {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	return f
a:
	return b
d:
	D = m.G29
	if c != D {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < n {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = n + 1
	return g
e:
	C = Fn7172(m, l0, 0)
	a = m.M
	return C
f:
	G = m.G9
	if c != G {
		goto h
	}
	H = m.G9
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = 0
	d = m.Env.PyLong_FromSsize_t(m, h)
	a = m.M
	if d == h {
		b = h
		goto a
	}
	i = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		b = i
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		b = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return i
g:
	F = Fn7172(m, l0, 0)
	a = m.M
	return F
h:
	K = m.G33
	if c != K {
		goto i
	}
	L = m.G33
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j = 0
	e = m.Env.PyLong_FromSsize_t(m, j)
	a = m.M
	if e == j {
		b = j
		goto a
	}
	k = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		b = k
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return k
i:
	P = *(*int32)(unsafe.Add(a, uint32(c)+84))
	s = P & 96
	if s == 32 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u != 0 {
		Q = Fn7173(m, l0, u, 0)
		a = m.M
		return Q
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if v == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 0 {
		R = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, 0)
		a = m.M
		return R
	}
j:
	if s != 32 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y != 0 {
		S = Fn7173(m, l0, y, 0)
		a = m.M
		return S
	}
c:
	T = Fn7172(m, l0, 0)
	a = m.M
	b = T
	goto a
}
func Fn7174(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G39
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G39
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G19
	if d == N {
		goto k
	}
	O = m.G19
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+778912, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G39
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[68]))) = c
	e = 0
	goto a
}
func Fn7270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn7315(m *base.Module) int32 {
	a := m.M
	var s, b, i, e, c, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, j, d, K, L, N, O, k, P, Q, R int32
	var S, l, n, o, g, p, h, q, r, f int32
	s = m.G0
	b = s - 80
	m.G0 = b
	i = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		f = i
		goto a
	}
	c = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	j = Fn7324(m, b+12, b+16, H, I, J, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = j
	if j == 0 {
		goto b
	}
	d = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	l = Fn7324(m, b+8, b+16, Q, R, S, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))) = l
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		f = 0
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	g = 0
	if o == g {
		r = g
		goto c
	}
	f = g
a:
	m.G0 = b + 80
	return f
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = r
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		f = i
		goto a
	}
	h = -1
	q = p + h
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		f = h
		goto a
	}
	r = h
	goto c
}
func Fn7386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn7524(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, s, c, b, t, u, k, v, w, f, x, l, y, z, A, d int32
	var B, C, D, n, o, p, E, F, g, G, H, I, J, j, K, e int32
	var L, N, O, q, r, h int32
	i = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if t == i {
		goto f
	}
	Fn7487(m, b)
	a = m.M
	h = i
c:
	m.G0 = c + 16
	return h
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k == 0 {
		goto g
	}
	v = m.G5
	w = Fn7488(m, b, k, v, c+8)
	a = m.M
	j = w
d:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(K)
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j {
	case 0:
		goto h
	case 1:
		h = e
		goto c
	default:
	}
a:
	h = 0
	goto c
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f == 0 {
		goto i
	}
	x = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[95])))
	if l != y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	z = m.G5
	A = Fn7486(m, f, z, c+12)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch A {
	case 0:
		goto k
	case 1:
		g = d
		goto e
	default:
	}
b:
	g = 0
e:
	if g != 0 {
		goto l
	}
	G = Fn7489(m, b, c+8)
	a = m.M
	j = G
	goto d
i:
	I = m.G5
	J = Fn7490(m, b, I, c+8, 0)
	a = m.M
	j = J
	goto d
j:
	E = *(*int32)(unsafe.Add(a, uint32(l)+112))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	g = F
	goto e
k:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	n = 0
	Fn7494(m, d, base.B2i32(C == D), n)
	a = m.M
	if d == n {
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
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(H)
	h = g
	goto c
h:
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[94])))
	Fn7494(m, e, base.B2i32(N == O), 1)
	a = m.M
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn7612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn7643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn7641(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn7662(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G39
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G39
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[98]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[100])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G19
	if d == N {
		goto k
	}
	O = m.G19
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+787388, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G39
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[100]))) = c
	e = 0
	goto a
}
func Fn7854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, b int32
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
	b = 0
a:
	return b
}
func Fn7925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn8284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn8314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn8312(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn8540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn8621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, t, f, b, n, u, K, v, o, w, L, x, p, y, N, z int32
	var A, B, q, O, r, g, C, d, h, D, s, E, i, F, j, k int32
	var l, G, H, e, I, J int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 3
	f = int32(uint32(c)>>(uint(t)%32)) & t
	b = m.Env.PyTuple_New(m, f)
	a = m.M
	if b == 0 {
		return 0
	}
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		v = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = K
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if f == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		x = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = L
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	if f == 2 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		z = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = N
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
b:
	A = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if A != 0 {
		goto h
	}
	e = 0
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
h:
	B = 0
	if l4 == B {
		d = B
		goto c
	}
	q = 0
	O = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	r = O<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, q, r)
	a = m.M
	if g == q {
		e = q
		goto a
	}
	C = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if C != 0 {
		goto i
	}
	k = g
	l = 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		e = l
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto a
c:
	h = 1
	D = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[101])))
	if d != 0 {
		goto k
	}
	E = s
l:
	i = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[102])))
	if l4 != 0 {
		goto m
	}
	F = s
n:
	j = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&h, int32(uint32(c)>>(uint(h)%32))&h, int32(uint32(c)>>2)&h, f, int32(0), int32(uint32(c)>>5)&1023, E, i, i, A, i, i, l2, l3, l3, int32(uint32(c)>>15)&255, F, s)
	a = m.M
	if j == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = 0
o:
	if d == 0 {
		e = j
		goto a
	}
	k = d
	l = j
	goto j
i:
	if r == 0 {
		d = g
		goto c
	}
	base.MemoryFill(m, C, int32(0), r)
	d = g
	goto c
k:
	E = d
	goto l
m:
	F = l4
	goto n
}
func Fn8633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn8775(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, s, c, b, t, u, k, v, w, f, x, l, y, z, A, d int32
	var B, C, D, n, o, p, E, F, g, G, H, I, J, j, K, e int32
	var L, N, O, q, r, h int32
	i = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if t == i {
		goto f
	}
	Fn8738(m, b)
	a = m.M
	h = i
c:
	m.G0 = c + 16
	return h
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k == 0 {
		goto g
	}
	v = m.G5
	w = Fn8739(m, b, k, v, c+8)
	a = m.M
	j = w
d:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(K)
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j {
	case 0:
		goto h
	case 1:
		h = e
		goto c
	default:
	}
a:
	h = 0
	goto c
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f == 0 {
		goto i
	}
	x = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104])))
	if l != y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	z = m.G5
	A = Fn8737(m, f, z, c+12)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch A {
	case 0:
		goto k
	case 1:
		g = d
		goto e
	default:
	}
b:
	g = 0
e:
	if g != 0 {
		goto l
	}
	G = Fn8740(m, b, c+8)
	a = m.M
	j = G
	goto d
i:
	I = m.G5
	J = Fn8741(m, b, I, c+8, 0)
	a = m.M
	j = J
	goto d
j:
	E = *(*int32)(unsafe.Add(a, uint32(l)+112))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	g = F
	goto e
k:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[103])))
	n = 0
	Fn8745(m, d, base.B2i32(C == D), n)
	a = m.M
	if d == n {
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
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(H)
	h = g
	goto c
h:
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[103])))
	Fn8745(m, e, base.B2i32(N == O), 1)
	a = m.M
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn8883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn9031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn9061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn9059(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn9160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn9208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, w, b, j, k, x, l, c, d, n, o, p, y, z, A, B int32
	var C, D, E, F, g, q, h, G, H, r, I, s, t, e, J, K int32
	var L, f, u, v int32
	_ = C
	i = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if k&1073741824 == i {
		goto g
	}
	g = i
	q = j
	h = l0
h:
	if l1 == 0 {
		goto i
	}
	G = m.G5
	if l1 != G {
		goto j
	}
	e = 0
b:
	m.Env.PyException_SetCause(m, h, e)
	a = m.M
i:
	m.Env.PyErr_SetObject(m, q, h)
	a = m.M
c:
	if g == 0 {
		goto a
	}
	f = g
k:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = b + 16
	return
g:
	if -1 < k {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if x&64 == 0 {
		goto d
	}
	l = 0
	c = m.Env.PyTuple_New(m, l)
	a = m.M
	if c == l {
		goto a
	}
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if y&64 == 0 {
		goto l
	}
	g = d
	q = l0
	h = d
	goto h
d:
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+37251)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	z = m.G1
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, z+94311, b)
	a = m.M
	f = d
	goto k
m:
	J = m.G1
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.Env.PyErr_SetString(m, L, J+37203)
	a = m.M
	goto c
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if -1 < r {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if I&64 == 0 {
		goto f
	}
	s = m.Env.PyObject_CallObject(m, l1, int32(0))
	a = m.M
	if s != 0 {
		e = s
		goto b
	}
	goto c
f:
	if r&1073741824 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	e = l1
	goto b
}
func Fn9225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, c, j, C, g, D, e, k, l, E, F, G, n, b, H, I int32
	var h, i, o, p, q, r, f, d, s, t, J, K, u, v, w, x int32
	var y, z, A int32
	B = m.G0
	c = B - 16
	m.G0 = c
	j = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = m.Env.X_PyDict_GetItem_KnownHash(m, C, g, D)
	a = m.M
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		b = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	b = e
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = m.G28
	if H == I {
		goto g
	}
	f = b
	d = 0
	s = c + 12
	t = -2147483647
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	u = Fn9127(m, f, s, t)
	a = m.M
	if d == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if u != 0 {
		A = u
		goto i
	}
d:
	z = m.G1
	Fn9135(m, z+56518, 312, z+2760)
	a = m.M
	A = 0
i:
	m.G0 = c + 16
	return A
f:
	l = m.Env.PyErr_Occurred(m)
	a = m.M
	if l == 0 {
		goto j
	}
	E = m.G17
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_GivenExceptionMatches(m, l, F)
	a = m.M
	if G == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
j:
	n = Fn9137(m, g)
	a = m.M
	if n == 0 {
		goto d
	}
	b = n
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o + 1
k:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
l:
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
	f = h
	d = i
	s = c + 8
	t = 2
	goto h
}
func Fn9374(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, B, i, j, c, k, l, C, n, o, d, p, q, D int32
	var r, s, e, t, u, E, v, w, f, x, y, F, z, A int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
	} else {
		B = m.G5
		*(*int32)(unsafe.Add(a, uint32(B))) = h + 1
	}
	if b == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < l {
	} else {
		C = m.G5
		*(*int32)(unsafe.Add(a, uint32(C))) = l + 1
	}
	if c == 0 {
	} else {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
	} else {
		D = m.G5
		*(*int32)(unsafe.Add(a, uint32(D))) = q + 1
	}
	if d == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
	} else {
		E = m.G5
		*(*int32)(unsafe.Add(a, uint32(E))) = u + 1
	}
	if e == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = w
			if w != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
	} else {
		F = m.G5
		*(*int32)(unsafe.Add(a, uint32(F))) = y + 1
	}
	if f == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	return 0
}
func Fn9383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn9599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn9628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn9626(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn9758(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, B, i, j, c, k, l, C, n, o, d, p, q, D int32
	var r, s, e, t, u, E, v, w, f, x, y, F, z, A int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
	} else {
		B = m.G5
		*(*int32)(unsafe.Add(a, uint32(B))) = h + 1
	}
	if b == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < l {
	} else {
		C = m.G5
		*(*int32)(unsafe.Add(a, uint32(C))) = l + 1
	}
	if c == 0 {
	} else {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
	} else {
		D = m.G5
		*(*int32)(unsafe.Add(a, uint32(D))) = q + 1
	}
	if d == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
	} else {
		E = m.G5
		*(*int32)(unsafe.Add(a, uint32(E))) = u + 1
	}
	if e == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = w
			if w != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
	} else {
		F = m.G5
		*(*int32)(unsafe.Add(a, uint32(F))) = y + 1
	}
	if f == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	return 0
}
func Fn9773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn9805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn9803(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn9923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, D, E, k, F, l, g, n, o, p, G, H, I, J, d, h int32
	var q, r, K, s, t, u, e, i, v, w, x, y, L, z, A, N int32
	var f, j, B, C, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.G12
	if c != D {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(E) <= uint32(l1) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = F + l1<<2
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = l2
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		b = n
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	return 0
a:
	return b
b:
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto g
	}
	return -1
e:
	G = m.G9
	if c != G {
		goto h
	}
	H = m.G9
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if d != 0 {
		goto i
	}
	return -1
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)+84))
	s = K & 96
	if s == 32 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u == 0 {
		goto c
	}
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
i:
	h = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, l2)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		b = h
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		b = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return h
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if x == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if y == 0 {
		goto d
	}
	L = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	return L
j:
	i = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, l2)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		b = i
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		b = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return i
d:
	if s != 32 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if z == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto b
	}
	N = Fn9924(m, l0, A, l1, l2)
	a = m.M
	return N
g:
	j = m.Env.PyObject_SetItem(m, l0, f, l2)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		b = j
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = j
	goto a
}
func Fn9976(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G39
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G39
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[111]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[112])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G19
	if d == N {
		goto k
	}
	O = m.G19
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+825816, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G39
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[112]))) = c
	e = 0
	goto a
}
func Fn10008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn10123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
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
	D = *(*int32)(unsafe.Add(a, uint32(l0)+72))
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
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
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
	b = 0
a:
	return b
}
func Fn10149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn10259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn10443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn10473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn10471(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn10565(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G39
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G39
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[117])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G19
	if d == N {
		goto k
	}
	O = m.G19
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+834640, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G39
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[117]))) = c
	e = 0
	goto a
}
func Fn10718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn10906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, t, f, b, n, u, K, v, o, w, L, x, p, y, N, z int32
	var A, B, q, O, r, g, C, d, h, D, s, E, i, F, j, k int32
	var l, G, H, e, I, J int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 3
	f = int32(uint32(c)>>(uint(t)%32)) & t
	b = m.Env.PyTuple_New(m, f)
	a = m.M
	if b == 0 {
		return 0
	}
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		v = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = K
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if f == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		x = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = L
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	if f == 2 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		z = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = N
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
b:
	A = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if A != 0 {
		goto h
	}
	e = 0
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
h:
	B = 0
	if l4 == B {
		d = B
		goto c
	}
	q = 0
	O = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	r = O<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, q, r)
	a = m.M
	if g == q {
		e = q
		goto a
	}
	C = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if C != 0 {
		goto i
	}
	k = g
	l = 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		e = l
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto a
c:
	h = 1
	D = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[118])))
	if d != 0 {
		goto k
	}
	E = s
l:
	i = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[119])))
	if l4 != 0 {
		goto m
	}
	F = s
n:
	j = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&h, int32(uint32(c)>>(uint(h)%32))&h, int32(uint32(c)>>2)&h, f, int32(0), int32(uint32(c)>>5)&1023, E, i, i, A, i, i, l2, l3, l3, int32(uint32(c)>>15)&127, F, s)
	a = m.M
	if j == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = 0
o:
	if d == 0 {
		e = j
		goto a
	}
	k = d
	l = j
	goto j
i:
	if r == 0 {
		d = g
		goto c
	}
	base.MemoryFill(m, C, int32(0), r)
	d = g
	goto c
k:
	E = d
	goto l
m:
	F = l4
	goto n
}
func Fn10923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn11092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn11124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn11122(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn11226(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G39
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G39
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[124])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G19
	if d == N {
		goto k
	}
	O = m.G19
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+843664, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G39
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[124]))) = c
	e = 0
	goto a
}
func Fn11379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn11625(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G39
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G39
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[128]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[129])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G19
	if d == N {
		goto k
	}
	O = m.G19
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+849812, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G39
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[129]))) = c
	e = 0
	goto a
}
func Fn11640(m *base.Module) int32 {
	a := m.M
	var v, b, e, w, f, c, x, y, z, g, h, A, i, d, B, j int32
	var k, C, l, n, D, o, E, F, p, q, G, r, s, H, t, u int32
	var I int64
	v = m.G0
	b = v - 16
	m.G0 = b
	e = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131]))) = f
	if f == 0 {
		goto a
	}
	c = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	g = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	I = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	j = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144]))) = o
	if o == 0 {
		goto a
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = m.G1
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[145]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[147]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149]))) = t
	if t != 0 {
		u = 0
		goto b
	}
a:
	u = -1
b:
	m.G0 = b + 16
	return u
}
func Fn11714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn11743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn11741(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn11837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn11868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+102849, b+16)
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
	B = Fn11866(m, x, l1, c, b+36, l5)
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
	Q = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+102900, b)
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
func Fn11949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn12025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn12144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
func Fn12209(m *base.Module) int32 {
	a := m.M
	var x, b, y, d, z, e, f, A, g, c, B, h, i, C, j, k int32
	var D, l, E, n, F, o, G, H, p, q, r, s, t, I, u, v int32
	var w int32
	var J int64
	x = m.G0
	b = x - 16
	m.G0 = b
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	d = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	e = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	J = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	h = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160]))) = l
	if l == 0 {
		goto a
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	n = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162]))) = o
	if o == 0 {
		goto a
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[163]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[165]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[166])))
	u = m.G5
	v = m.Env.PySlice_New(m, u, I, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[167]))) = v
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
func Fn12288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	case 7:
		goto g
	}
	F = m.G1
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+38636)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 12838
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+21582, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+102458, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7196
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+102458, b+32)
	a = m.M
	goto b
}
