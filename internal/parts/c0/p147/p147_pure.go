//go:build !arm64 && !amd64

package p147

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146"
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
	m.Env.PyErr_SetString(m, x, v+49830)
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
		c = q + 69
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
	c = s + 70
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 72
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 71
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
func Fn495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		c = q + 397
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
	c = s + 398
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 400
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 399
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
func Fn1042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		c = q + 545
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
	c = s + 546
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 548
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 547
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
func Fn1140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if d != 0 {
		goto k
	}
	D = r
l:
	h = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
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
func Fn1153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn1199(m *base.Module) int32 {
	a := m.M
	var n, b, c, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, f, e, H, I, g, d, J, K, L, h int32
	var i, N, j, k int32
	var O, l, P, Q int64
	n = m.G0
	b = n - 112
	m.G0 = b
	c = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	O = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	l = 32
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = base.I64_rotl(O, l)
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	P = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = P
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	Q = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = base.I64_rotl(Q, l)
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	f = m.Env.PyTuple_FromArray(m, b, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = f
	if f == 0 {
		goto a
	}
	e = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	g = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = g
	if g == 0 {
		goto a
	}
	d = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	h = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35]))) = j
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
func Fn1211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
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
		c = q + 581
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
	c = s + 582
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 584
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 583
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
func Fn1281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn1469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn1550(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[40]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[41])))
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
	w = m.Env.PyCMethod_New(m, T+654516, b, j, j)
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[41]))) = c
	e = 0
	goto a
}
func Fn1787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn1875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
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
		c = q + 980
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
	c = s + 981
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 983
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 982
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
func Fn1949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn2022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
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
		c = q + 1057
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
	c = s + 1058
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1060
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 1059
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
func Fn2102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn2180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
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
		c = q + 1151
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
	c = s + 1152
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1154
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 1153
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
func Fn2232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn2839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn3106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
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
		c = q + 1868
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
	c = s + 1869
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1871
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 1870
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
func Fn3108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
	if d != 0 {
		goto k
	}
	E = r
l:
	h = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[47])))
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
func Fn3179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn3307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn3362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn3601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn3668(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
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
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[52])))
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
	w = m.Env.PyCMethod_New(m, T+699796, b, j, j)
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[52]))) = c
	e = 0
	goto a
}
func Fn3749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn3898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn3990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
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
		c = q + 2383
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
	c = s + 2384
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2386
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 2385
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
func Fn4181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn4638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn4776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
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
		c = q + 2993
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
	c = s + 2994
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2996
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 2995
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
func Fn4838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn4899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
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
		c = q + 3063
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
	c = s + 3064
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3066
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 3065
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
func Fn4925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn4957(m *base.Module, l0 int32, l1 int32) {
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
	m.Env.PyErr_SetString(m, F, D+49390)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	z = m.G1
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, z+113464, b)
	a = m.M
	f = d
	goto k
m:
	J = m.G1
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.Env.PyErr_SetString(m, L, J+49342)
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
func Fn5020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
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
		c = q + 3108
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
	c = s + 3109
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3111
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 3110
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
func Fn5211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn5343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	d = 0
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
		c = q + 3363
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
	c = s + 3364
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3366
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 3365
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
func Fn5418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn5634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn5750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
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
		c = q + 3611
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
	c = s + 3612
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3614
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 3613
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
func Fn5754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	if d != 0 {
		goto k
	}
	E = r
l:
	h = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[60])))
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
func Fn5869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn5946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
		c = q + 3747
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
	c = s + 3748
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3750
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 3749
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
func Fn5950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[62])))
	if d != 0 {
		goto k
	}
	E = r
l:
	h = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[63])))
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
func Fn6008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn6068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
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
		c = q + 3818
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
	c = s + 3819
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3821
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 3820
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
func Fn6160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn6234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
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
		c = q + 3919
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
	c = s + 3920
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3922
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 3921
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
func Fn6250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn6449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn6583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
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
		c = q + 4134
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
	c = s + 4135
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 4137
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 4136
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
func Fn6690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn6829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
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
		c = q + 4267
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
	c = s + 4268
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 4270
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 4269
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
func Fn7055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn7200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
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
		c = q + 4537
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
	c = s + 4538
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 4540
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 4539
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
func Fn7287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn7371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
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
		c = q + 4630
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
	c = s + 4631
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 4633
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 4632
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
func Fn7469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn7554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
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
		c = q + 4741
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
	c = s + 4742
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 4744
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 4743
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
func Fn7636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn7736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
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
		c = q + 4844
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
	c = s + 4845
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 4847
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 4846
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
func Fn7851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn7919(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[75]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[76])))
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
	w = m.Env.PyCMethod_New(m, T+780008, b, j, j)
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[76]))) = c
	e = 0
	goto a
}
func Fn8097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn8191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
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
		c = q + 5147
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
	c = s + 5148
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5150
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 5149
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
func Fn8260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn8423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn8471(m *base.Module, l0 int32, l1 int32) int32 {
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
	P = Fn8479(m, l0, l1)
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
	L = Fn8478(m, l0, s, l1)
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
	O = Fn8478(m, l0, w, l1)
	a = m.M
	return O
}
func Fn8506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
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
		c = q + 5297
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
	c = s + 5298
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5300
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 5299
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
func Fn8567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn8720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn8865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn8961(m *base.Module, l0 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.Env.PyDict_SetItem(m, b, p, r)
	a = m.M
	if s < 0 {
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[81])))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = m.Env.PyDict_SetItem(m, b, u, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	A = m.G30
	B = m.Env.PyDict_SetItem(m, b, z, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[83])))
	E = m.G31
	F = m.Env.PyDict_SetItem(m, b, D, E)
	a = m.M
	if F < 0 {
		goto a
	}
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	I = m.Env.PyDict_SetItem(m, b, G, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[86])))
	L = m.G5
	N = m.Env.PyDict_SetItem(m, b, K, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[87])))
	Q = m.G5
	R = m.Env.PyDict_SetItem(m, b, P, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88])))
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
	Fn8947(m, h+103099, 1759, h+918)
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
func Fn8962(m *base.Module, l0 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.Env.PyDict_SetItem(m, b, p, r)
	a = m.M
	if s < 0 {
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[81])))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = m.Env.PyDict_SetItem(m, b, u, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	A = m.G30
	B = m.Env.PyDict_SetItem(m, b, z, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[83])))
	E = m.G30
	F = m.Env.PyDict_SetItem(m, b, D, E)
	a = m.M
	if F < 0 {
		goto a
	}
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	I = m.Env.PyDict_SetItem(m, b, G, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[86])))
	L = m.G5
	N = m.Env.PyDict_SetItem(m, b, K, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[87])))
	Q = m.G5
	R = m.Env.PyDict_SetItem(m, b, P, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88])))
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
	Fn8947(m, h+103099, 1795, h+918)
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
func Fn9219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn9486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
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
		c = q + 5921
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
	c = s + 5922
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5924
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 5923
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
func Fn9503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn9659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn9772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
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
		c = q + 6077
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
	c = s + 6078
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 6080
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 6079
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
func Fn9789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn9853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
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
		c = q + 6115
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
	c = s + 6116
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 6118
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 6117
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
func Fn9870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn9933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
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
		c = q + 6154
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
	c = s + 6155
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 6157
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 6156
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
func Fn9950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn10168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn10323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn10368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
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
		c = q + 6430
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
	c = s + 6431
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 6433
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 6432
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
func Fn10388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn10454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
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
		c = q + 6479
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
	c = s + 6480
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 6482
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 6481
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
func Fn10539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn10619(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[98]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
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
	w = m.Env.PyCMethod_New(m, T+826432, b, j, j)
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[99]))) = c
	e = 0
	goto a
}
func Fn10637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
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
		c = q + 6586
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
	c = s + 6587
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 6589
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 6588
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
func Fn10700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn10787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101])))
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
		c = q + 6665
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
	c = s + 6666
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 6668
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 6667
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
func Fn10921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn11012(m *base.Module, l0 int32) int32 {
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
	C = Fn11015(m, l0, 0)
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
	F = Fn11015(m, l0, 0)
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
		Q = Fn11016(m, l0, u, 0)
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
		S = Fn11016(m, l0, y, 0)
		a = m.M
		return S
	}
c:
	T = Fn11015(m, l0, 0)
	a = m.M
	b = T
	goto a
}
func Fn11148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn11434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn11525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[102])))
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
		c = q + 7122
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
	c = s + 7123
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 7125
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 7124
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
func Fn11602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn11819(m *base.Module, l0 int32) int32 {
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
func Fn11840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn12045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn12093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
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
		c = q + 7479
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
	c = s + 7480
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 7482
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 7481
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
func Fn12163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn12230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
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
		c = q + 7559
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
	c = s + 7560
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 7562
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49830)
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
	c = t + 7561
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
func Fn12237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[105])))
	if d != 0 {
		goto k
	}
	E = r
l:
	h = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[106])))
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
func Fn12251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn12360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn12421(m *base.Module) int32 {
	a := m.M
	var v, b, e, w, f, g, h, i, x, j, k, y, l, c, z, A int32
	var B, C, n, d, D, E, o, F, G, p, q, r, s, H, t, u int32
	var I, J int64
	v = m.G0
	b = v - 16
	m.G0 = b
	e = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	h = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114]))) = l
	if l == 0 {
		goto a
	}
	c = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	n = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = n
	if n == 0 {
		goto a
	}
	d = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = o
	if o == 0 {
		goto a
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = m.G1
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[123]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	J = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[125]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[127]))) = t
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
func Fn12537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn12734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn12763(m *base.Module, l0 int32, l1 int32) {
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
	m.Env.PyErr_SetString(m, F, D+49390)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	z = m.G1
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, z+113464, b)
	a = m.M
	f = d
	goto k
m:
	J = m.G1
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.Env.PyErr_SetString(m, L, J+49342)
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
func Fn12810(m *base.Module, l0 int32) int32 {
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
	C = Fn12813(m, l0, 0)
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
	F = Fn12813(m, l0, 0)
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
		Q = Fn12814(m, l0, u, 0)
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
		S = Fn12814(m, l0, y, 0)
		a = m.M
		return S
	}
c:
	T = Fn12813(m, l0, 0)
	a = m.M
	b = T
	goto a
}
func Fn12846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn12929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn13001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn13107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn13298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn13429(m *base.Module) int32 {
	a := m.M
	var v, b, c, w, x, e, f, y, g, h, z, i, j, A, k, l int32
	var B, n, o, C, p, d, D, E, q, r, s, F, G, t, u int32
	var H int64
	v = m.G0
	b = v - 16
	m.G0 = b
	c = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	e = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	i = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	k = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	n = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	p = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140]))) = p
	if p == 0 {
		goto a
	}
	d = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	q = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	s = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145]))) = s
	if s == 0 {
		goto a
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = m.G1
	t = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146]))) = t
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
func Fn13466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn13579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn13677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn14036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+49830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 20814
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30134, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20746
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122457, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 10920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122457, b+32)
	a = m.M
	goto b
}
func Fn14135(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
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
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[149]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[150]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[151])))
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
	w = m.Env.PyCMethod_New(m, T+883912, b, j, j)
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[151]))) = c
	e = 0
	goto a
}
