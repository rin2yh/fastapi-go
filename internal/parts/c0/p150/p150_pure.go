//go:build !arm64 && !amd64

package p150

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149"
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
	m.Env.PyErr_SetString(m, x, v+50184)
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, r, s, d, e, t, f, g, u, v, w, h, x, i, j int32
	var y, z, k, l, A, n, B, o, C, p, D, E, F, G, H, I int32
	var J, K, L, N, O, b int32
	_ = L
	q = m.G0
	c = q - 16
	m.G0 = c
	r = m.G5
	if l0 == r {
		goto e
	}
	s = m.G5
	if l1 == s {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(e) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = t * (1 - e&3)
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
	N = m.G5
	O = m.Env.PyNumber_Subtract(m, N, l1)
	a = m.M
	b = O
	goto a
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto b
	}
	A = m.G41
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if A != n {
		b = n
		goto a
	}
	B = m.G41
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < o {
		goto b
	}
	C = m.G41
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	if p != 0 {
		goto b
	}
	D = m.G41
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	J = m.G10
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, I+123706, c)
	a = m.M
	b = 0
	goto a
d:
	x = m.G36
	i = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto c
	}
	y = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = y
	goto a
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if w&1 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = m.Env.PyLong_FromSsize_t(m, u*(1-d&3)-f)
	a = m.M
	b = v
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
}
func Fn932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn1032(m *base.Module, l0 int32) {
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
	if z != x+421 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 40 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+907492+g<<2+1324))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	O = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	l = 32
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = base.I64_rotl(O, l)
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	P = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = P
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	Q = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = base.I64_rotl(Q, l)
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	f = m.Env.PyTuple_FromArray(m, b, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = f
	if f == 0 {
		goto a
	}
	e = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	g = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = g
	if g == 0 {
		goto a
	}
	d = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	h = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38]))) = j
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
func Fn1210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[41])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[42])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[39])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[43])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn1211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn1360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[48])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn1732(m *base.Module, l0 int32) {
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
	if z != x+822 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[49])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+913364+g<<2+960))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn1773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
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
	b = 0
a:
	return b
}
func Fn1874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn1875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn2022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn2178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[56])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[60])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn2180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn2367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[64])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[61])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[62])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn2468(m *base.Module, l0 int32) {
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
	if z != x+1219 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[66])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+917812+g<<2+3460))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn2599(m *base.Module, l0 int32) {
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
	if z != x+1271 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[67])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+917812+g<<2)+uint32(_consts[68]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn2604(m *base.Module, l0 int32) {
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
	if z != x+1273 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[69])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[69]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+917812+g<<2)+uint32(_consts[70]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn2814(m *base.Module, l0 int32) {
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
	if z != x+1357 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[71])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+917812+g<<2)+uint32(_consts[72]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn2829(m *base.Module, l0 int32) {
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
	if z != x+1363 {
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
	*(*int32)(unsafe.Add(a, uint32(t+917812+g<<2)+uint32(_consts[74]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn3104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn3106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[81])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[84])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn3521(m *base.Module, l0 int32) {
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
	if z != x+2064 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[85])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[85]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+926020+g<<2+2024))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn3551(m *base.Module, l0 int32) {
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
	if z != x+2076 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[86])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[86]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+926020+g<<2+2240))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn3586(m *base.Module, l0 int32) {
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
	if z != x+2090 {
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
	*(*int32)(unsafe.Add(a, uint32(t+926020+g<<2+2492))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn3591(m *base.Module, l0 int32) {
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
	if z != x+2092 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[88])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+926020+g<<2+2528))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn3730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[89])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[90])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[93])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn3783(m *base.Module, l0 int32) {
	a := m.M
	var n, c, e, f, o, g, d, b, h, i, j, p, q, r, s, t int32
	var u, v, w, k, l int32
	_ = t
	n = m.G0
	c = n - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if f&1073741824 == 0 {
		goto d
	}
	m.Env.PyErr_SetObject(m, e, l0)
	a = m.M
a:
	m.G0 = c + 16
	return
d:
	if -1 < f {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if o&64 == 0 {
		goto b
	}
	g = 0
	d = m.Env.PyTuple_New(m, g)
	a = m.M
	if d == g {
		goto a
	}
	b = m.Env.PyObject_Call(m, l0, d, int32(0))
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if p&64 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	q = m.G1
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+114090, c)
	a = m.M
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
e:
	m.Env.PyErr_SetObject(m, l0, b)
	a = m.M
	goto f
b:
	u = m.G1
	v = m.G10
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+49744)
	a = m.M
	goto a
}
func Fn3988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[97])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[94])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[98])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn3990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn4401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[102])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[100])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[103])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn4590(m *base.Module, l0 int32) {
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
	if z != x+2740 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[104])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+932916+g<<2+2480))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn4776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn4899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn4958(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[111])))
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
	w = m.Env.PyCMethod_New(m, T+734072, b, j, j)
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[111]))) = c
	e = 0
	goto a
}
func Fn5020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn5096(m *base.Module, l0 int32) {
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
	if z != x+3118 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[113]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+936884+g<<2+1900))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn5106(m *base.Module, l0 int32) {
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
	if z != x+3122 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[114])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+936884+g<<2+1972))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn5126(m *base.Module, l0 int32) {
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
	if z != x+3130 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[115])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+936884+g<<2+2116))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[116])))
	E = m.Env.PyObject_SetItem(m, b, D, l5)
	a = m.M
	if E < g {
		goto d
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[120])))
	K = m.Env.PyObject_SetItem(m, b, J, l6)
	a = m.M
	if K <= -1 {
		goto d
	}
	e = b
	goto a
}
func Fn5343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn5492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[123])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[122])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[125])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn5595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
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
	b = 0
a:
	return b
}
func Fn5690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, e, j, z, A, B, C, k, D, l, E, F, b, n int32
	var o, G, H, d, p, i, q, r, s, t, f, g, u, v, w, h int32
	_ = B
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if e != 0 {
		goto d
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 66589
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, j+76954, c)
	a = m.M
a:
	w = m.G1
	Fn5495(m, w+114383, 166, w+1056)
	a = m.M
	h = 0
b:
	m.G0 = c + 16
	return h
d:
	C = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if l == 0 {
		goto e
	}
	E = m.T0[l].(func(*base.Module, int32, int32) int32)(m, e, k)
	a = m.M
	b = E
f:
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
g:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = m.Env.PyObject_VectorcallMethod(m, H, c+8, int32(-2147483647), o)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto c
	}
	i = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		r = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto c
	}
	r = q
h:
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if d == 0 {
		goto a
	}
	t = 0
	f = Fn5660(m, d, 1, t)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == t {
		goto i
	}
	if 1073741823 < g {
		h = f
		goto b
	}
	u = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		h = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = f
	goto b
e:
	F = m.Env.PyObject_GetAttr(m, e, k)
	a = m.M
	b = F
	goto f
i:
	if 1073741823 < g {
		goto a
	}
	v = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn5749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	E = m.Env.PyObject_SetItem(m, b, D, l5)
	a = m.M
	if E < g {
		goto d
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[132])))
	K = m.Env.PyObject_SetItem(m, b, J, l6)
	a = m.M
	if K <= -1 {
		goto d
	}
	e = b
	goto a
}
func Fn5750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn5945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[135])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[136])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[134])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn5946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn6068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn6072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	E = m.Env.PyObject_SetItem(m, b, D, l5)
	a = m.M
	if E < g {
		goto d
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[140])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[142])))
	K = m.Env.PyObject_SetItem(m, b, J, l6)
	a = m.M
	if K <= -1 {
		goto d
	}
	e = b
	goto a
}
func Fn6128(m *base.Module, l0 int32) {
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
	if z != x+3822 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[143])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[143]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+943716+g<<2+812))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6135(m *base.Module, l0 int32) {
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
	if z != x+3824 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[144])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[144]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+943716+g<<2+848))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6140(m *base.Module, l0 int32) {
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
	if z != x+3826 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[145])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[145]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+943716+g<<2+884))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[149])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[146])))
	E = m.Env.PyObject_SetItem(m, b, D, l5)
	a = m.M
	if E < g {
		goto d
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[147])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[150])))
	K = m.Env.PyObject_SetItem(m, b, J, l6)
	a = m.M
	if K <= -1 {
		goto d
	}
	e = b
	goto a
}
func Fn6234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn6317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[152])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[155])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn6583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn6681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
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
	b = 0
a:
	return b
}
func Fn6762(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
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
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[160]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[161])))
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
	w = m.Env.PyCMethod_New(m, T+768232, b, j, j)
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[161]))) = c
	e = 0
	goto a
}
func Fn6829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn6995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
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
	b = 0
a:
	return b
}
func Fn7200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn7201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[163])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[164])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[165])))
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
func Fn7370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn7371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn7554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn7735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[176])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[177])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[174])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[175])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[178])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn7736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn7837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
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
	b = 0
a:
	return b
}
func Fn7953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[181])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[179])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[180])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[183])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn8020(m *base.Module, l0 int32) {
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
	if z != x+4983 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[184])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[184]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+956708+g<<2+1448))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn8050(m *base.Module, l0 int32) {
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
	if z != x+4995 {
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
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[185])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[185]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+956708+g<<2+1664))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn8191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn8251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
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
	b = 0
a:
	return b
}
func Fn8331(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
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
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[189]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[190]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[191])))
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
	w = m.Env.PyCMethod_New(m, T+796316, b, j, j)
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[191]))) = c
	e = 0
	goto a
}
func Fn8487(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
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
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[195]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[196])))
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
	w = m.Env.PyCMethod_New(m, T+798232, b, j, j)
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[196]))) = c
	e = 0
	goto a
}
func Fn8506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn8622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[200])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[201])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[198])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[199])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[202])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[204])))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.Env.PyDict_SetItem(m, b, p, r)
	a = m.M
	if s < 0 {
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[205])))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = m.Env.PyDict_SetItem(m, b, u, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	A = m.G30
	B = m.Env.PyDict_SetItem(m, b, z, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[207])))
	E = m.G31
	F = m.Env.PyDict_SetItem(m, b, D, E)
	a = m.M
	if F < 0 {
		goto a
	}
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	I = m.Env.PyDict_SetItem(m, b, G, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[210])))
	L = m.G5
	N = m.Env.PyDict_SetItem(m, b, K, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[211])))
	Q = m.G5
	R = m.Env.PyDict_SetItem(m, b, P, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[212])))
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
	Fn8947(m, h+103706, 1759, h+967)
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[204])))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.Env.PyDict_SetItem(m, b, p, r)
	a = m.M
	if s < 0 {
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[205])))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = m.Env.PyDict_SetItem(m, b, u, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	A = m.G30
	B = m.Env.PyDict_SetItem(m, b, z, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[207])))
	E = m.G30
	F = m.Env.PyDict_SetItem(m, b, D, E)
	a = m.M
	if F < 0 {
		goto a
	}
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	I = m.Env.PyDict_SetItem(m, b, G, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[210])))
	L = m.G5
	N = m.Env.PyDict_SetItem(m, b, K, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[211])))
	Q = m.G5
	R = m.Env.PyDict_SetItem(m, b, P, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[212])))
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
	Fn8947(m, h+103706, 1795, h+967)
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
func Fn9486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn9640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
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
	b = 0
a:
	return b
}
func Fn9772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn9853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn9930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[219])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[216])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[217])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[220])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn9933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn10014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[223])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[224])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[221])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[222])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[225])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn10367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[228])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[229])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[226])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[227])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[230])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn10368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[229])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn10451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[233])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[234])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[231])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[232])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[235])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn10454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[234])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn10619(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[236])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[237])))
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
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[238]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[239]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[240])))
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
	w = m.Env.PyCMethod_New(m, T+835760, b, j, j)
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
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[240]))) = c
	e = 0
	goto a
}
func Fn10635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[243])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[244])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[241])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[242])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[245])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn10637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[244])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn10787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[246])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn10790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[249])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[246])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[247])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[248])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[250])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn11326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[253])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[254])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[251])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[252])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[255])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn11525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[256])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn11690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[259])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[260])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[257])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[258])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[261])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn12091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[264])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[265])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[262])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[263])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[266])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn12093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[265])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn12229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[269])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[270])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[267])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[268])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[271])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn12230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[270])))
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
	m.Env.PyErr_SetString(m, w, u+50184)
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
func Fn12343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[272])))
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
		c = q + 7623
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
	c = s + 7624
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 7626
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50184)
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
	c = t + 7625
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
func Fn12439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[275])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[276])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[273])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[274])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[277])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn12706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[278])))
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
		c = q + 7833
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
	c = s + 7834
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 7836
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50184)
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
	c = t + 7835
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
func Fn12823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[279])))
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
		c = q + 7895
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
	c = s + 7896
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 7898
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50184)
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
	c = t + 7897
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
func Fn12910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[280])))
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
		c = q + 7931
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
	c = s + 7932
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 7934
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50184)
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
	c = t + 7933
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
func Fn12987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[281])))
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
		c = q + 7970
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
	c = s + 7971
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 7973
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50184)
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
	c = t + 7972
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
func Fn13081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[284])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[285])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[282])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[283])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[286])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn13082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[285])))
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
		c = q + 8010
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
	c = s + 8011
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 8013
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50184)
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
	c = t + 8012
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
func Fn13196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[289])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[290])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[287])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[288])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[291])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn13439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[294])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[295])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[292])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[293])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[296])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn13440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[295])))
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
		c = q + 8210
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
	c = s + 8211
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 8213
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50184)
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
	c = t + 8212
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
func Fn13554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[299])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[300])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[297])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[298])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[301])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn13556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[300])))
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
		c = q + 8268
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
	c = s + 8269
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 8271
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50184)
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
	c = t + 8270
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
func Fn13648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[304])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[305])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[302])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[303])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[306])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn13650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[305])))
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
		c = q + 8311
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
	c = s + 8312
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 8314
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50184)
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
	c = t + 8313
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
	m.Env.PyErr_SetString(m, H, F+50184)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21048
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30424, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+123405, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+123405, b+32)
	a = m.M
	goto b
}
func Fn13801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[309])))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[310])))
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[307])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[308])))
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[311])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn13937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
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
	b = 0
a:
	return b
}
func Fn13952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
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
	b = 0
a:
	return b
}
func Fn14017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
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
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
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
	m.Env.PyErr_SetString(m, H, F+50184)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21048
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30424, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+123405, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+123405, b+32)
	a = m.M
	goto b
}
func Fn14208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[312])))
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
		c = q + 8688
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
	c = s + 8689
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 8691
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50184)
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
	c = t + 8690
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
func Fn14235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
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
	m.Env.PyErr_SetString(m, H, F+50184)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21048
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30424, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+123405, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+123405, b+32)
	a = m.M
	goto b
}
func Fn14306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[313])))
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
		c = q + 8735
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
	c = s + 8736
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 8738
	goto a
d:
	u = m.G1
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+50184)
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
	c = t + 8737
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
func Fn14323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, d, l, n, o, p, q, f, r, s, t, g, u, v int32
	var w, x, h, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j, K, L, N, c int32
	_, _, _ = w, E, N
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l&15 + -1 {
	case 0:
		goto d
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
	m.Env.PyErr_SetString(m, H, F+50184)
	a = m.M
b:
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 21048
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+30424, b)
	a = m.M
	goto b
g:
	if l3 == 0 {
		goto h
	}
	x = m.Env.PyDict_Size(m, l3)
	a = m.M
	if x != 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = z
	goto a
f:
	if l3 == 0 {
		goto j
	}
	q = m.Env.PyDict_Size(m, l3)
	a = m.M
	if q != 0 {
		goto c
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto k
	}
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	c = r
	goto a
e:
	p = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	c = p
	goto a
d:
	if l3 == 0 {
		goto l
	}
	n = m.Env.PyDict_Size(m, l3)
	a = m.M
	if n != 0 {
		goto c
	}
l:
	o = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = o
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 20980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, g+123405, b+16)
	a = m.M
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, i+123405, b+32)
	a = m.M
	goto b
}
