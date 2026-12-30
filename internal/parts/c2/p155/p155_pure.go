//go:build !arm64 && !amd64

package p155

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154"
	"unsafe"
)

func Fn235(m *base.Module) int32 {
	a := m.M
	var t, b, g, u, h, c, v, w, x, y, i, e, z, A, j, f int32
	var B, C, k, l, D, n, d, E, F, G, o, p, H, q, I, J int32
	var r, s int32
	t = m.G0
	b = t - 16
	m.G0 = b
	g = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	h = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1]))) = h
	if h == 0 {
		goto a
	}
	c = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	i = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = i
	if i == 0 {
		goto a
	}
	e = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = j
	if j == 0 {
		goto a
	}
	f = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	k = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))) = n
	if n == 0 {
		goto a
	}
	d = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	o = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15]))) = q
	if q == 0 {
		goto a
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = m.G1
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[16]))) = r
	if r != 0 {
		s = 0
		goto b
	}
a:
	s = -1
b:
	m.G0 = b + 16
	return s
}
func Fn252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[17])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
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
		c = q + 91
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
	c = s + 92
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 94
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 93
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
func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[25])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[23])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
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
		c = q + 130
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
	c = s + 131
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 133
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 132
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
func Fn560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[29])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[32])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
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
		c = q + 173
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
	c = s + 174
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 176
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 175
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
func Fn642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[36])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[33])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[37])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[41])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[38])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[43])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[47])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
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
		c = q + 352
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
	c = s + 353
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 355
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 354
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
func Fn1022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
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
		c = q + 450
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
	c = s + 451
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 453
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 452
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
func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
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
		c = q + 490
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
	c = s + 491
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 493
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 492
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
func Fn1173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[50])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[51])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		c = q + 534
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
	c = s + 535
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 537
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 536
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
func Fn1251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[55])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[59])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn1252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		c = q + 577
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
	c = s + 578
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 580
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 579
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
func Fn1340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[63])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[60])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[61])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn1505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		c = q + 727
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
	c = s + 728
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 730
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 729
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
func Fn1569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[66])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[67])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[70])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn1570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		c = q + 763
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
	c = s + 764
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 766
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 765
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
func Fn1698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
		c = q + 826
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
	c = s + 827
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 829
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 828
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
func Fn1840(m *base.Module) int32 {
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
	G = m.G43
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
	H = m.G43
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
	N = m.G14
	if d == N {
		goto k
	}
	O = m.G14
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
	w = m.Env.PyCMethod_New(m, T+757172, b, j, j)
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
	J = m.G43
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
func Fn1898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		c = q + 943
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
	c = s + 944
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 946
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 945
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
func Fn1972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
		c = q + 985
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
	c = s + 986
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 988
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 987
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
func Fn2041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn2194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn2261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn2297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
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
		c = q + 1167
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
	c = s + 1168
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1170
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 1169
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
func Fn2312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn2374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn2540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn2718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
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
		c = q + 1394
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
	c = s + 1395
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1397
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 1396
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
func Fn2809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn3044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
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
		c = q + 1609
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
	c = s + 1610
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1612
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 1611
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
func Fn3096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn3179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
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
		c = q + 1675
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
	c = s + 1676
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1678
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 1677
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
func Fn3243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn3341(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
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
	G = m.G43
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
	H = m.G43
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[85]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[86]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[87])))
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
	N = m.G14
	if d == N {
		goto k
	}
	O = m.G14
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
	w = m.Env.PyCMethod_New(m, T+778820, b, j, j)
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
	J = m.G43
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[87]))) = c
	e = 0
	goto a
}
func Fn3377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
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
		c = q + 1782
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
	c = s + 1783
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1785
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 1784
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
func Fn3436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn3585(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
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
	G = m.G43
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
	H = m.G43
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[91]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[93])))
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
	N = m.G14
	if d == N {
		goto k
	}
	O = m.G14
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
	w = m.Env.PyCMethod_New(m, T+782844, b, j, j)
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
	J = m.G43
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[93]))) = c
	e = 0
	goto a
}
func Fn3694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		c = q + 1964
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
	c = s + 1965
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1967
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 1966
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
func Fn3709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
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
		c = q + 1998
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
	c = s + 1999
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2001
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 2000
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
func Fn3823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn3889(m *base.Module) int32 {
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
	G = m.G43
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
	H = m.G43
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
	N = m.G14
	if d == N {
		goto k
	}
	O = m.G14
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
	w = m.Env.PyCMethod_New(m, T+785796, b, j, j)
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
	J = m.G43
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
func Fn3935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn3996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, i, u, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	i = c + 8
	if l4 != 0 {
		goto b
	}
	u = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[104])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto b
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
c:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
e:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto c
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto e
	}
	e = 0
	goto a
b:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), l4)
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[101])))
	E = m.Env.PyObject_SetItem(m, b, D, l5)
	a = m.M
	if E < g {
		goto d
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[102])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto d
	}
	if l6 != 0 {
		goto k
	}
	e = b
	goto a
d:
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[105])))
	K = m.Env.PyObject_SetItem(m, b, J, l6)
	a = m.M
	if K <= -1 {
		goto d
	}
	e = b
	goto a
}
func Fn4013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn4055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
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
		c = q + 2144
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
	c = s + 2145
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2147
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 2146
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
func Fn4070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn4132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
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
		c = q + 2184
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
	c = s + 2185
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2187
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 2186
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
func Fn4188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn4337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn4441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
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
		c = q + 2345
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
	c = s + 2346
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2348
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 2347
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
func Fn4459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn4520(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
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
	G = m.G43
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
	H = m.G43
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[111]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[112]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[113])))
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
	N = m.G14
	if d == N {
		goto k
	}
	O = m.G14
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
	w = m.Env.PyCMethod_New(m, T+794332, b, j, j)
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
	J = m.G43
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[113]))) = c
	e = 0
	goto a
}
func Fn4558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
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
		c = q + 2393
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
	c = s + 2394
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2396
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 2395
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
func Fn4576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn4653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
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
		c = q + 2436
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
	c = s + 2437
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2439
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 2438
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
func Fn4736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn4836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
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
		c = q + 2538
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
	c = s + 2539
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2541
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 2540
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
func Fn4854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn5115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn5313(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, g, j, B, k, l, c, C, D, n, o, p, q, b, r, E int32
	var d, F, G, H, I, J, h, s, t, e, u, v, w, x, y, z int32
	var f int32
	var A int64
	_ = C
	i = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	if j < 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if B != 16 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118]))) = l
	c = *(*int32)(unsafe.Add(a, uint32(k+940308+l<<2)+uint32(_consts[124])))
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	C = m.Env.PyObject_Init(m, c, g)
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
	E = m.G2
	d = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	h = Fn5289(m, F, E+2630, G, b, H, I, J)
	a = m.M
	if h == 0 {
		e = b
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		f = h
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t == 0 {
		y = h
		z = b
		goto d
	}
	f = h
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	f = y
	goto a
b:
	u = m.G1
	Fn4944(m, u+34370, 1572, u+3579)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		f = 0
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	x = 0
	if w != 0 {
		f = x
		goto a
	}
	y = x
	z = e
	goto d
c:
	D = *(*int32)(unsafe.Add(a, uint32(g)+152))
	n = m.T0[D].(func(*base.Module, int32, int32) int32)(m, g, 0)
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
func Fn5423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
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
		c = q + 2947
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
	c = s + 2948
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2950
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 2949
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
func Fn5439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn5550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn5696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn5863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn5989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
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
		c = q + 3256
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
	c = s + 3257
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3259
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 3258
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
func Fn6042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn6100(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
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
	G = m.G43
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
	H = m.G43
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[130]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[131])))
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
	N = m.G14
	if d == N {
		goto k
	}
	O = m.G14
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
	w = m.Env.PyCMethod_New(m, T+819560, b, j, j)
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
	J = m.G43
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[131]))) = c
	e = 0
	goto a
}
func Fn6123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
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
		c = q + 3320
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
	c = s + 3321
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3323
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 3322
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
func Fn6201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn6289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn6340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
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
		c = q + 3440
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
	c = s + 3441
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3443
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 3442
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
func Fn6359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn6417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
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
		c = q + 3481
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
	c = s + 3482
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3484
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 3483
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
func Fn6434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn6498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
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
		c = q + 3520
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
	c = s + 3521
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3523
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 3522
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
func Fn6522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn6584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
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
		c = q + 3565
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
	c = s + 3566
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3568
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 3567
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
func Fn6614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn6676(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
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
	G = m.G43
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
	H = m.G43
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[141])))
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
	N = m.G14
	if d == N {
		goto k
	}
	O = m.G14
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
	w = m.Env.PyCMethod_New(m, T+827572, b, j, j)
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
	J = m.G43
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[141]))) = c
	e = 0
	goto a
}
func Fn6791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn6928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn6984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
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
		c = q + 3770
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
	c = s + 3771
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3773
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 3772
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
func Fn7002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn7067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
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
		c = q + 3809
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
	c = s + 3810
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3812
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 3811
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
func Fn7084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn7148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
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
		c = q + 3848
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
	c = s + 3849
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3851
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 3850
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
func Fn7256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn7369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, i, u, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[147])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	i = c + 8
	if l4 != 0 {
		goto b
	}
	u = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[148])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto b
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
c:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
e:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto c
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto e
	}
	e = 0
	goto a
b:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), l4)
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[145])))
	E = m.Env.PyObject_SetItem(m, b, D, l5)
	a = m.M
	if E < g {
		goto d
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto d
	}
	if l6 != 0 {
		goto k
	}
	e = b
	goto a
d:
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[149])))
	K = m.Env.PyObject_SetItem(m, b, J, l6)
	a = m.M
	if K <= -1 {
		goto d
	}
	e = b
	goto a
}
func Fn7395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn7452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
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
		c = q + 4014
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
	c = s + 4015
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 4017
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 4016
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
func Fn7474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn7541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, i, u, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[153])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	i = c + 8
	if l4 != 0 {
		goto b
	}
	u = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto b
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
c:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
e:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto c
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto e
	}
	e = 0
	goto a
b:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), l4)
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	E = m.Env.PyObject_SetItem(m, b, D, l5)
	a = m.M
	if E < g {
		goto d
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[152])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto d
	}
	if l6 != 0 {
		goto k
	}
	e = b
	goto a
d:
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[155])))
	K = m.Env.PyObject_SetItem(m, b, J, l6)
	a = m.M
	if K <= -1 {
		goto d
	}
	e = b
	goto a
}
func Fn7661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn7887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn8105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn8420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn8588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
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
		c = q + 4722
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
	c = s + 4723
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 4725
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 4724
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
func Fn8606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn8671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn8807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn8968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn9172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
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
		c = q + 5060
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
	c = s + 5061
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5063
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 5062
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
func Fn9223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn9385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn9501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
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
		c = q + 5248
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
	c = s + 5249
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5251
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 5250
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
func Fn9614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn9725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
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
		c = q + 5377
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
	c = s + 5378
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5380
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 5379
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
func Fn9747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn9915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn10018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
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
		c = q + 5530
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
	c = s + 5531
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5533
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 5532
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
func Fn10035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn10170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn10275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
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
		c = q + 5635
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
	c = s + 5636
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5638
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 5637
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
func Fn10355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn10420(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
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
	G = m.G43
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
	H = m.G43
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[165]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[166])))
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
	N = m.G14
	if d == N {
		goto k
	}
	O = m.G14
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
	w = m.Env.PyCMethod_New(m, T+885108, b, j, j)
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
	J = m.G43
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[166]))) = c
	e = 0
	goto a
}
func Fn10461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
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
		c = q + 5732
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
	c = s + 5733
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5735
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 5734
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
func Fn10534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn10612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168])))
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
		c = q + 5818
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
	c = s + 5819
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5821
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 5820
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
func Fn10675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn10760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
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
		c = q + 5909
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
	c = s + 5910
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5912
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 5911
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
func Fn10863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn11006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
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
		c = q + 6043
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
	c = s + 6044
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 6046
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47825)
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
	c = t + 6045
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
func Fn11022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
func Fn11226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+47825)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 14717
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+122305, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+122305, b+32)
	a = m.M
	goto b
}
