//go:build !arm64 && !amd64

package p151

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150"
	"unsafe"
)

func Fn235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, q, b, f, d, g, h, i, j, k, r, s, e, t, u, v int32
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
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = s & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = r + k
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
	t = m.G2
	c = t + 1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	y = m.G2
	c = y + 3
	goto a
d:
	v = m.G1
	w = m.G12
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+50862)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	u = m.G2
	c = u + 2
	goto a
j:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[1])))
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
		c = q + 70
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
	c = s + 71
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 73
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50862)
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
	c = t + 72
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
func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		c = q + 399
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
	c = s + 400
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 402
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50862)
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
	c = t + 401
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
func Fn1045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn1096(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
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
	G = m.G42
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
	H = m.G42
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7])))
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
	N = m.G13
	if d == N {
		goto k
	}
	O = m.G13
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
	w = m.Env.PyCMethod_New(m, T+668116, b, j, j)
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
	J = m.G42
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7]))) = c
	e = 0
	goto a
}
func Fn1137(m *base.Module) int32 {
	a := m.M
	var v, b, k, c, d, w, x, y, z, A, B, l, f, C, D, E int32
	var F, G, n, g, H, I, J, K, L, o, e, N, O, P, Q, R int32
	var S, p, q, r, i, s, j, t, u, h int32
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
	d = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	l = Fn1143(m, b+20, b+24, z, A, B, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))) = l
	if l == 0 {
		goto b
	}
	f = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	n = Fn1143(m, b+16, b+24, E, F, G, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = n
	if n == 0 {
		goto b
	}
	g = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	o = Fn1143(m, b+12, b+24, J, K, L, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = o
	if o == 0 {
		goto b
	}
	e = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	p = Fn1143(m, b+8, b+24, Q, R, S, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = p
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
func Fn1140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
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
		c = q + 548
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
	c = s + 549
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 551
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50862)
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
	c = t + 550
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
func Fn1143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, f, b, l, s, J, t, n, u, K, v, o, w, L, x, y int32
	var z, p, N, q, g, A, d, B, C, r, D, h, E, i, j, k int32
	var F, G, e, H, I int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(uint32(c)>>5) & 3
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
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = J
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
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = K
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
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = L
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
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	q = N<<1&-4 + 4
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
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		e = k
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
	goto a
c:
	B = 3
	C = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29])))
	if d != 0 {
		goto k
	}
	D = r
l:
	h = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30])))
	if l4 != 0 {
		goto m
	}
	E = r
n:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&B, int32(uint32(c)>>2)&B, int32(uint32(c)>>4)&1, f, int32(0), int32(uint32(c)>>7)&1023, D, h, h, y, h, h, l2, l3, l3, int32(uint32(c)>>17)&63, E, r)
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
	D = d
	goto l
m:
	E = l4
	goto n
}
func Fn1156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn1202(m *base.Module) int32 {
	a := m.M
	var n, b, c, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, f, e, H, I, g, d, J, K, L, h int32
	var i, N, j, k int32
	var O, l, P, Q int64
	n = m.G0
	b = n - 112
	m.G0 = b
	c = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	O = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	l = 32
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = base.I64_rotl(O, l)
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	P = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = P
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	Q = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = base.I64_rotl(Q, l)
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	f = m.Env.PyTuple_FromArray(m, b, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = f
	if f == 0 {
		goto a
	}
	e = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	g = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = g
	if g == 0 {
		goto a
	}
	d = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	h = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60]))) = j
	if j != 0 {
		k = 0
		goto b
	}
a:
	k = -1
b:
	m.G0 = b + 112
	return k
}
func Fn1214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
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
		c = q + 584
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
	c = s + 585
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 587
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50862)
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
	c = t + 586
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
func Fn1225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, f, b, l, s, J, t, n, u, K, v, o, w, L, x, y int32
	var z, p, N, q, g, A, d, B, C, r, D, h, E, i, j, k int32
	var F, G, e, H, I int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(uint32(c)>>5) & 3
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
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = J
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
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = K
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
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = L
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
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	q = N<<1&-4 + 4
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
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		e = k
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
	goto a
c:
	B = 3
	C = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[62])))
	if d != 0 {
		goto k
	}
	D = r
l:
	h = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[63])))
	if l4 != 0 {
		goto m
	}
	E = r
n:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&B, int32(uint32(c)>>2)&B, int32(uint32(c)>>4)&1, f, int32(0), int32(uint32(c)>>7)&1023, D, h, h, y, h, h, l2, l3, l3, int32(uint32(c)>>17)&511, E, r)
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
	D = d
	goto l
m:
	E = l4
	goto n
}
func Fn1285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn1474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn1555(m *base.Module) int32 {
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
	G = m.G42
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
	H = m.G42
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
	N = m.G13
	if d == N {
		goto k
	}
	O = m.G13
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
	w = m.Env.PyCMethod_New(m, T+675076, b, j, j)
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
	J = m.G42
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
func Fn1793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn1956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn2110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn2191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[69])))
	if d != 0 {
		goto k
	}
	E = r
l:
	h = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[70])))
	if l4 != 0 {
		goto m
	}
	F = r
n:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&B, int32(uint32(c)>>2)&C, int32(uint32(c)>>(uint(B)%32))&C, f, int32(0), int32(uint32(c)>>6)&1023, E, h, h, y, h, h, l2, l3, l3, int32(uint32(c)>>16)&255, F, r)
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
func Fn2241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn2849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn3118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
	if d != 0 {
		goto k
	}
	E = r
l:
	h = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	if l4 != 0 {
		goto m
	}
	F = r
n:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&B, int32(uint32(c)>>2)&C, int32(uint32(c)>>(uint(B)%32))&C, f, int32(0), int32(uint32(c)>>6)&1023, E, h, h, y, h, h, l2, l3, l3, int32(uint32(c)>>16)&255, F, r)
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
func Fn3190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn3252(m *base.Module) int32 {
	a := m.M
	var e, f, i, u, K, o, p, b, v, w, x, y, q, L, r, g int32
	var z, d, s, A, t, B, j, C, k, l, n, D, E, c, F, G int32
	var h, N, H, I, J int32
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		return -1
	}
	f = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b != 0 {
		goto e
	}
	h = 0
b:
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[80]))) = h
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if h != 0 {
		goto f
	}
	J = -1
g:
	return J
e:
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	x = m.Env.PyDict_SetDefault(m, e, b, b)
	a = m.M
	if x != 0 {
		goto j
	}
	c = 0
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		h = c
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = c
	goto b
j:
	y = 0
	if i == y {
		d = y
		goto c
	}
	q = 0
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	r = L<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, q, r)
	a = m.M
	if g == q {
		c = q
		goto a
	}
	z = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if z != 0 {
		goto k
	}
	l = g
	n = 0
l:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		c = n
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = n
	goto a
c:
	s = 0
	A = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	if d != 0 {
		goto m
	}
	B = t
n:
	j = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	if i != 0 {
		goto o
	}
	C = t
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, int32(1), s, s, int32(2), s, int32(131), B, j, j, x, j, j, K, u, u, int32(7), C, t)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		c = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if r == 0 {
		d = g
		goto c
	}
	base.MemoryFill(m, z, int32(0), r)
	d = g
	goto c
m:
	B = d
	goto n
o:
	C = i
	goto p
f:
	J = 0
	goto g
}
func Fn3257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, q, f, d, g, h, i, j, r, s, t, e, u, v int32
	var w, x, y, k, l, z, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q + 711504
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = 0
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	e = t & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = r + 1960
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
	c = u + 1961
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	z = m.G2
	c = z + 1963
	goto a
d:
	w = m.G1
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+50862)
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
	c = v + 1962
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
func Fn3319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn3361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, q, f, d, g, h, i, j, r, s, t, e, u, v int32
	var w, x, y, k, l, z, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q + 713152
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[84])))
	e = t & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = r + 2024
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
	c = u + 2025
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	z = m.G2
	c = z + 2027
	goto a
d:
	w = m.G1
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+50862)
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
	c = v + 2026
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
func Fn3374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn3614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn3681(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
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
	G = m.G42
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
	H = m.G42
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[87]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[89])))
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
	N = m.G13
	if d == N {
		goto k
	}
	O = m.G13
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
	w = m.Env.PyCMethod_New(m, T+720628, b, j, j)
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
	J = m.G42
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[89]))) = c
	e = 0
	goto a
}
func Fn3691(m *base.Module, l0 int32) int32 {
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
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q+314784+g<<1))))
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
func Fn3744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, q, f, d, g, h, i, j, r, s, t, e, u, v int32
	var w, x, y, k, l, z, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q + 721056
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = 0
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	e = t & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = r + 2271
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
	c = u + 2272
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	z = m.G2
	c = z + 2274
	goto a
d:
	w = m.G1
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+50862)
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
	c = v + 2273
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
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn3903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn4196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn4490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn4865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn5066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn5153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn5185(m *base.Module, l0 int32, l1 int32) {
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50422)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	z = m.G1
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, z+115525, b)
	a = m.M
	f = d
	goto k
m:
	J = m.G1
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.Env.PyErr_SetString(m, L, J+50374)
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
func Fn5440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn5648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn5865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn5985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	if d != 0 {
		goto k
	}
	E = r
l:
	h = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[93])))
	if l4 != 0 {
		goto m
	}
	F = r
n:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&B, int32(uint32(c)>>2)&C, int32(uint32(c)>>(uint(B)%32))&C, f, int32(0), int32(uint32(c)>>6)&1023, E, h, h, y, h, h, l2, l3, l3, int32(uint32(c)>>16)&255, F, r)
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
func Fn6101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn6182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
	if d != 0 {
		goto k
	}
	E = r
l:
	h = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[95])))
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
func Fn6241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn6394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn6484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn6684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn6926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn7237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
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
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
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
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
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
func Fn7292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn7349(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, p, d, q, r, s, t, f, g, h, i, u, v, j, b int32
	var k, l, n, w, x, y, z, A, B, e int32
	_ = B
	o = m.G0
	c = o - 16
	m.G0 = c
	p = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	if d != q {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if r != 0 {
		goto e
	}
	s = Fn7133(m, l0)
	a = m.M
	if s != 0 {
		goto a
	}
e:
	t = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	if f == 0 {
		goto f
	}
	g = m.G1
	h = f + -1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97]))) = h
	i = *(*int32)(unsafe.Add(a, uint32(g+966500+h<<2+2812)))
	m.Env.X_Py_NewReference(m, i)
	a = m.M
	b = i
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	e = b
b:
	m.G0 = c + 16
	return e
a:
	e = 0
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n == 0 {
		goto c
	}
	w = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	e = w
	goto b
f:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[98])))
	j = m.Env.X_PyObject_GC_New(m, v)
	a = m.M
	if j == 0 {
		goto a
	}
	b = j
	goto g
c:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	y = m.G1
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, y+30588, c)
	a = m.M
	goto a
}
func Fn7389(m *base.Module, l0 int32) int32 {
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
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q+409040+g<<1))))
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
func Fn7525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn7708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn7876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn8092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn8160(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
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
	G = m.G42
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
	H = m.G42
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[103])))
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
	N = m.G13
	if d == N {
		goto k
	}
	O = m.G13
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
	w = m.Env.PyCMethod_New(m, T+804936, b, j, j)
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
	J = m.G42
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[103]))) = c
	e = 0
	goto a
}
func Fn8268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn8503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn8667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn8715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, x, y, z, f, j, A, B, g, k, C, D, E, F, d, h int32
	var l, n, G, H, I, J, e, i, o, p, K, q, r, s, L, t int32
	var u, N, v, w, O, P, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = m.G20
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
	P = Fn8723(m, l0, l1)
	a = m.M
	c = P
	goto a
d:
	A = m.G21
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
	G = m.G28
	if b != G {
		goto h
	}
	H = m.G28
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
	L = Fn8722(m, l0, s, l1)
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
	O = Fn8722(m, l0, w, l1)
	a = m.M
	return O
}
func Fn8812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn8966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn9090(m *base.Module) int32 {
	a := m.M
	var e, f, i, u, K, o, p, b, v, w, x, y, q, L, r, g int32
	var z, d, s, A, t, B, j, C, k, l, n, D, E, c, F, G int32
	var h, N, H, I, J int32
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		return -1
	}
	f = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b != 0 {
		goto e
	}
	h = 0
b:
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[111]))) = h
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if h != 0 {
		goto f
	}
	J = -1
g:
	return J
e:
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	x = m.Env.PyDict_SetDefault(m, e, b, b)
	a = m.M
	if x != 0 {
		goto j
	}
	c = 0
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		h = c
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = c
	goto b
j:
	y = 0
	if i == y {
		d = y
		goto c
	}
	q = 0
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	r = L<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, q, r)
	a = m.M
	if g == q {
		c = q
		goto a
	}
	z = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if z != 0 {
		goto k
	}
	l = g
	n = 0
l:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		c = n
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = n
	goto a
c:
	s = 0
	A = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[109])))
	if d != 0 {
		goto m
	}
	B = t
n:
	j = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[110])))
	if i != 0 {
		goto o
	}
	C = t
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, int32(1), s, s, int32(2), s, int32(3), B, j, j, x, j, j, K, u, u, int32(51), C, t)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		c = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if r == 0 {
		d = g
		goto c
	}
	base.MemoryFill(m, z, int32(0), r)
	d = g
	goto c
m:
	B = d
	goto n
o:
	C = i
	goto p
f:
	J = 0
	goto g
}
func Fn9097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, q, f, d, g, h, i, j, r, s, t, e, u, v int32
	var w, x, y, k, l, z, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q + 819360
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113])))
	e = t & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = r + 5645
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
	c = u + 5646
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	z = m.G2
	c = z + 5648
	goto a
d:
	w = m.G1
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+50862)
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
	c = v + 5647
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
func Fn9111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn9208(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, d, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, c, W, e, X, Y, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.Env.PyDict_SetItem(m, b, p, r)
	a = m.M
	if s < 0 {
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = m.Env.PyDict_SetItem(m, b, u, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	A = m.G30
	B = m.Env.PyDict_SetItem(m, b, z, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[118])))
	E = m.G30
	F = m.Env.PyDict_SetItem(m, b, D, E)
	a = m.M
	if F < 0 {
		goto a
	}
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	I = m.Env.PyDict_SetItem(m, b, G, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[121])))
	L = m.G5
	N = m.Env.PyDict_SetItem(m, b, K, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[122])))
	Q = m.G5
	R = m.Env.PyDict_SetItem(m, b, P, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[123])))
	U = m.G5
	V = m.Env.PyDict_SetItem(m, b, T, U)
	a = m.M
	if V < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	W = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e {
		goto c
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	return c
b:
	h = m.G1
	Fn9193(m, h+105029, 1795, h+967)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn9332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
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
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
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
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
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
func Fn9466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn9750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn9907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn10037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn10118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn10198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn10417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn10550(m *base.Module) int32 {
	a := m.M
	var e, f, i, u, K, o, p, b, v, w, x, y, q, L, r, g int32
	var z, d, s, A, t, B, j, C, k, l, n, D, E, c, F, G int32
	var h, N, H, I, J int32
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		return -1
	}
	f = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b != 0 {
		goto e
	}
	h = 0
b:
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[131]))) = h
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if h != 0 {
		goto f
	}
	J = -1
g:
	return J
e:
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	x = m.Env.PyDict_SetDefault(m, e, b, b)
	a = m.M
	if x != 0 {
		goto j
	}
	c = 0
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		h = c
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = c
	goto b
j:
	y = 0
	if i == y {
		d = y
		goto c
	}
	q = 0
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	r = L<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, q, r)
	a = m.M
	if g == q {
		c = q
		goto a
	}
	z = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if z != 0 {
		goto k
	}
	l = g
	n = 0
l:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		c = n
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = n
	goto a
c:
	s = 0
	A = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[129])))
	if d != 0 {
		goto m
	}
	B = t
n:
	j = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[130])))
	if i != 0 {
		goto o
	}
	C = t
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, int32(1), s, s, int32(2), s, int32(3), B, j, j, x, j, j, K, u, u, int32(12), C, t)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		c = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if r == 0 {
		d = g
		goto c
	}
	base.MemoryFill(m, z, int32(0), r)
	d = g
	goto c
m:
	B = d
	goto n
o:
	C = i
	goto p
f:
	J = 0
	goto g
}
func Fn10557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, q, f, d, g, h, i, j, r, s, t, e, u, v int32
	var w, x, y, k, l, z, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q + 846912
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	e = t & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = r + 6560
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
	c = u + 6561
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	z = m.G2
	c = z + 6563
	goto a
d:
	w = m.G1
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+50862)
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
	c = v + 6562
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
func Fn10572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn10637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn10789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn10869(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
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
	G = m.G42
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
	H = m.G42
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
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
	N = m.G13
	if d == N {
		goto k
	}
	O = m.G13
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
	w = m.Env.PyCMethod_New(m, T+851568, b, j, j)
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
	J = m.G42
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[138]))) = c
	e = 0
	goto a
}
func Fn10951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn11173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn11264(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, z, A, B, f, l, C, D, E, g, n, F, G, H, I, J int32
	var h, d, i, o, p, K, L, N, O, j, e, k, q, r, P, s int32
	var t, u, Q, v, w, R, x, y, S, T, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = m.G20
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
	D = m.G21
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
	C = Fn11267(m, l0, 0)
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
	F = Fn11267(m, l0, 0)
	a = m.M
	return F
h:
	K = m.G28
	if c != K {
		goto i
	}
	L = m.G28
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
		Q = Fn11268(m, l0, u, 0)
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
		S = Fn11268(m, l0, y, 0)
		a = m.M
		return S
	}
c:
	T = Fn11267(m, l0, 0)
	a = m.M
	b = T
	goto a
}
func Fn11400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn11687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn11856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn12074(m *base.Module, l0 int32) int32 {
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
func Fn12095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn12239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, b, q, f, d, g, h, i, j, r, s, t, e, u, v int32
	var w, x, y, k, l, z, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q + 875040
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = 0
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[140])))
	e = t & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = r + 7585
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
	c = u + 7586
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	z = m.G2
	c = z + 7588
	goto a
d:
	w = m.G1
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+50862)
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
	c = v + 7587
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
func Fn12301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn12420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn12494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[141])))
	if d != 0 {
		goto k
	}
	E = r
l:
	h = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[142])))
	if l4 != 0 {
		goto m
	}
	F = r
n:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&B, int32(uint32(c)>>2)&C, int32(uint32(c)>>(uint(B)%32))&C, f, int32(0), int32(uint32(c)>>6)&1023, E, h, h, y, h, h, l2, l3, l3, int32(uint32(c)>>16)&511, F, r)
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
func Fn12508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn12617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn12678(m *base.Module) int32 {
	a := m.M
	var v, b, e, w, f, g, h, i, x, j, k, y, l, c, z, A int32
	var B, C, n, d, D, E, o, F, G, p, q, r, s, H, t, u int32
	var I, J int64
	v = m.G0
	b = v - 16
	m.G0 = b
	e = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	h = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150]))) = l
	if l == 0 {
		goto a
	}
	c = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	n = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))) = n
	if n == 0 {
		goto a
	}
	d = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158]))) = o
	if o == 0 {
		goto a
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = m.G1
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[159]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	J = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[161]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163]))) = t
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
func Fn12795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn12992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn13021(m *base.Module, l0 int32, l1 int32) {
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50422)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	z = m.G1
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, z+115525, b)
	a = m.M
	f = d
	goto k
m:
	J = m.G1
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.Env.PyErr_SetString(m, L, J+50374)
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
func Fn13068(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, z, A, B, f, l, C, D, E, g, n, F, G, H, I, J int32
	var h, d, i, o, p, K, L, N, O, j, e, k, q, r, P, s int32
	var t, u, Q, v, w, R, x, y, S, T, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = m.G20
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
	D = m.G21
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
	C = Fn13071(m, l0, 0)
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
	F = Fn13071(m, l0, 0)
	a = m.M
	return F
h:
	K = m.G28
	if c != K {
		goto i
	}
	L = m.G28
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
		Q = Fn13072(m, l0, u, 0)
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
		S = Fn13072(m, l0, y, 0)
		a = m.M
		return S
	}
c:
	T = Fn13071(m, l0, 0)
	a = m.M
	b = T
	goto a
}
func Fn13104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn13187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn13218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+125306, b+16)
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
	B = Fn13216(m, x, l1, c, b+36, l5)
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
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+125357, b)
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
func Fn13259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn13365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn13395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+125306, b+16)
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
	B = Fn13393(m, x, l1, c, b+36, l5)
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
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+125357, b)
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
func Fn13557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn13585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+125306, b+16)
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
	B = Fn13584(m, x, l1, c, b+36, l5)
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
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+125357, b)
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
func Fn13641(m *base.Module, l0 int32) int32 {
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
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q+617280+g<<1))))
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
func Fn13688(m *base.Module) int32 {
	a := m.M
	var v, b, c, w, x, e, f, y, g, h, z, i, j, A, k, l int32
	var B, n, o, C, p, d, D, E, q, r, s, F, G, t, u int32
	var H int64
	v = m.G0
	b = v - 16
	m.G0 = b
	c = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	e = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	i = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	k = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	n = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	p = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176]))) = p
	if p == 0 {
		goto a
	}
	d = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	q = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	s = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[181]))) = s
	if s == 0 {
		goto a
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = m.G1
	t = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[182]))) = t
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
func Fn13725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn13755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+125306, b+16)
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
	B = Fn13753(m, x, l1, c, b+36, l5)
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
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+125357, b)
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
func Fn13838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn13936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn14296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn14325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+125306, b+16)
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
	B = Fn14323(m, x, l1, c, b+36, l5)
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
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+125357, b)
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
func Fn14395(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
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
	G = m.G42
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
	H = m.G42
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[185]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[186]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[187])))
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
	N = m.G13
	if d == N {
		goto k
	}
	O = m.G13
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
	w = m.Env.PyCMethod_New(m, T+909288, b, j, j)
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
	J = m.G42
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[187]))) = c
	e = 0
	goto a
}
func Fn14495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn14527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+125306, b+16)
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
	B = Fn14525(m, x, l1, c, b+36, l5)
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
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+125357, b)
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
func Fn14583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+50862)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21346
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30786, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 21278
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+124883, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11119
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+124883, b+32)
	a = m.M
	goto b
}
func Fn14610(m *base.Module, l0 int32, l1 int32) {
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
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50422)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	z = m.G1
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, z+115525, b)
	a = m.M
	f = d
	goto k
m:
	J = m.G1
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.Env.PyErr_SetString(m, L, J+50374)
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
