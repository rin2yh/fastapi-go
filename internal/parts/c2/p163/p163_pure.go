//go:build !arm64 && !amd64

package p163

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162"
	"unsafe"
)

func Fn244(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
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
	Fn231(m, k)
	a = m.M
	Fn231(m, j)
	a = m.M
	Fn231(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn270(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn271(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn272(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, b int32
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
	b = 0
a:
	return b
}
func Fn360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn368(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_lt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G22
	if a == n {
		goto c
	}
	o = m.G21
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G22
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn477(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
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
	Fn470(m, k)
	a = m.M
	Fn470(m, j)
	a = m.M
	Fn470(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn637(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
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
	Fn628(m, k)
	a = m.M
	Fn628(m, j)
	a = m.M
	Fn628(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn740(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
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
	Fn731(m, k)
	a = m.M
	Fn731(m, j)
	a = m.M
	Fn731(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn862(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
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
	Fn852(m, k)
	a = m.M
	Fn852(m, j)
	a = m.M
	Fn852(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn890(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn891(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn892(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn1069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn1090(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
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
	Fn1082(m, k)
	a = m.M
	Fn1082(m, j)
	a = m.M
	Fn1082(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn1149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn1228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn1245(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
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
	Fn1237(m, k)
	a = m.M
	Fn1237(m, j)
	a = m.M
	Fn1237(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn1311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn1335(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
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
	Fn1322(m, k)
	a = m.M
	Fn1322(m, j)
	a = m.M
	Fn1322(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn1373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn1367(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn1368(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn1369(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn1418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, b int32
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
	b = 0
a:
	return b
}
func Fn1458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn1550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn1594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn1588(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn1589(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn1590(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn1659(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_lt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G22
	if a == n {
		goto c
	}
	o = m.G21
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G22
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn1669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn1694(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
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
	Fn1684(m, k)
	a = m.M
	Fn1684(m, j)
	a = m.M
	Fn1684(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G9
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G15
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G9
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn1729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn1723(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn1724(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn1725(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn1796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn1819(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_lt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G22
	if a == n {
		goto c
	}
	o = m.G21
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G22
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn1833(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_le(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G22
	if a == n {
		goto c
	}
	o = m.G21
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G22
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn1950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn1968(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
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
	Fn1957(m, k)
	a = m.M
	Fn1957(m, j)
	a = m.M
	Fn1957(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn1999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn1993(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn1994(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn1995(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn2072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn2105(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17])))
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
	Fn2095(m, k)
	a = m.M
	Fn2095(m, j)
	a = m.M
	Fn2095(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn2231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn2344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn2443(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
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
	Fn2427(m, k)
	a = m.M
	Fn2427(m, j)
	a = m.M
	Fn2427(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn2475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn2469(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn2470(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2471(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn2574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn2706(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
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
	Fn2690(m, k)
	a = m.M
	Fn2690(m, j)
	a = m.M
	Fn2690(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn2745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn2739(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn2740(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2741(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn2800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, b int32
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
	b = 0
a:
	return b
}
func Fn2840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn3038(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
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
	Fn3028(m, k)
	a = m.M
	Fn3028(m, j)
	a = m.M
	Fn3028(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn3066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn3060(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn3061(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn3062(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn3123(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_lt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G22
	if a == n {
		goto c
	}
	o = m.G21
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G22
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn3133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn3178(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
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
	Fn3168(m, k)
	a = m.M
	Fn3168(m, j)
	a = m.M
	Fn3168(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn3206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn3200(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn3201(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn3202(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn3277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn3364(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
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
	Fn3355(m, k)
	a = m.M
	Fn3355(m, j)
	a = m.M
	Fn3355(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn3406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn3400(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn3401(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn3402(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn3466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn3475(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_le(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G22
	if a == n {
		goto c
	}
	o = m.G21
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G22
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn3488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_lt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G22
	if a == n {
		goto c
	}
	o = m.G21
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G22
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn3534(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_le(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G22
	if a == n {
		goto c
	}
	o = m.G21
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G22
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn3746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, r, d, s, c, g, h, t, u, v, i, b, w, x, y, j int32
	var k, l, z, e, n, o, p, q int32
	f = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = m.Env.X_PyDict_GetItem_KnownHash(m, r, d, s)
	a = m.M
	if c == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	b = c
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = m.G28
	if w != x {
		goto b
	}
	y = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, b)
	a = m.M
	if y == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j <= 1073741823 {
		goto g
	}
	return b
c:
	Fn3683(m, p)
	a = m.M
	q = m.G1
	Fn3695(m, q+98016, 461, q+4120)
	a = m.M
	return 0
f:
	h = m.Env.PyErr_Occurred(m)
	a = m.M
	if h == 0 {
		goto h
	}
	t = m.G13
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_GivenExceptionMatches(m, h, u)
	a = m.M
	if v == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h:
	i = Fn3697(m, d)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
i:
	p = 0
	goto c
d:
	if 1073741823 < e {
		goto e
	}
	o = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	return n
b:
	l = m.Env.PySequence_List(m, b)
	a = m.M
	if l == 0 {
		p = b
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	e = z
	n = l
	goto d
g:
	k = j + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	e = k
	n = b
	goto d
}
func Fn3759(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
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
	Fn3749(m, k)
	a = m.M
	Fn3749(m, j)
	a = m.M
	Fn3749(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn3786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn3780(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn3781(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn3782(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn3853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn3968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn4052(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[32])))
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
	Fn4045(m, k)
	a = m.M
	Fn4045(m, j)
	a = m.M
	Fn4045(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn4102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn4127(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[33])))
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
	Fn4119(m, k)
	a = m.M
	Fn4119(m, j)
	a = m.M
	Fn4119(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn4158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn4152(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn4153(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn4154(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn4219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn4256(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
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
	Fn4244(m, k)
	a = m.M
	Fn4244(m, j)
	a = m.M
	Fn4244(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn4288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn4282(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn4283(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn4284(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn4372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn4436(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[37])))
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
	Fn4428(m, k)
	a = m.M
	Fn4428(m, j)
	a = m.M
	Fn4428(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn4490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn4553(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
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
	Fn4545(m, k)
	a = m.M
	Fn4545(m, j)
	a = m.M
	Fn4545(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn4606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn4646(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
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
	Fn4632(m, k)
	a = m.M
	Fn4632(m, j)
	a = m.M
	Fn4632(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn4675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn4669(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn4670(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn4671(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn4768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn4884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn4924(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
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
	Fn4894(m, k)
	a = m.M
	Fn4894(m, j)
	a = m.M
	Fn4894(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn4966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn4960(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn4961(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn4962(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn5150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn5478(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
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
	Fn5468(m, k)
	a = m.M
	Fn5468(m, j)
	a = m.M
	Fn5468(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn5513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn5507(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn5508(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn5509(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn5587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn5631(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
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
	Fn5618(m, k)
	a = m.M
	Fn5618(m, j)
	a = m.M
	Fn5618(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn5729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn5777(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[46])))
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
	Fn5764(m, k)
	a = m.M
	Fn5764(m, j)
	a = m.M
	Fn5764(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn5808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn5802(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn5803(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn5804(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn5895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn5982(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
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
	Fn5973(m, k)
	a = m.M
	Fn5973(m, j)
	a = m.M
	Fn5973(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn6012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn6006(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn6007(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn6008(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn6080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn6116(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[50])))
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
	Fn6104(m, k)
	a = m.M
	Fn6104(m, j)
	a = m.M
	Fn6104(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn6148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn6142(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn6143(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn6144(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn6234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn6333(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[52])))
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
	Fn6326(m, k)
	a = m.M
	Fn6326(m, j)
	a = m.M
	Fn6326(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn6392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn6464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn6496(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53])))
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
	Fn6487(m, k)
	a = m.M
	Fn6487(m, j)
	a = m.M
	Fn6487(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn6554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn6580(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[54])))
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
	Fn6571(m, k)
	a = m.M
	Fn6571(m, j)
	a = m.M
	Fn6571(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn6649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn6720(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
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
	Fn6709(m, k)
	a = m.M
	Fn6709(m, j)
	a = m.M
	Fn6709(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn6746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn6740(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn6741(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn6742(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn6821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn6852(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_lt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G22
	if a == n {
		goto c
	}
	o = m.G21
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G22
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn6859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_le(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G22
	if a == n {
		goto c
	}
	o = m.G21
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G22
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn6911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn6982(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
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
	Fn6975(m, k)
	a = m.M
	Fn6975(m, j)
	a = m.M
	Fn6975(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn6990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn7073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn7143(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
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
	Fn7125(m, k)
	a = m.M
	Fn7125(m, j)
	a = m.M
	Fn7125(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn7165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn7178(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn7179(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn7180(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn7291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn7338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_le(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G22
	if a == n {
		goto c
	}
	o = m.G21
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G22
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn7362(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[60])))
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
	Fn7354(m, k)
	a = m.M
	Fn7354(m, j)
	a = m.M
	Fn7354(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn7378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7446(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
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
	Fn7438(m, k)
	a = m.M
	Fn7438(m, j)
	a = m.M
	Fn7438(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn7463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn7535(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[62])))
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
	Fn7518(m, k)
	a = m.M
	Fn7518(m, j)
	a = m.M
	Fn7518(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn7559(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var d, h, i, j, k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto b
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[64])))
	w = m.G21
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto b
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
a:
	l = m.G1
	Fn7562(m, l+93165, 1687, l+2283)
	a = m.M
	return 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn7566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn7576(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn7577(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn7578(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn7696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn7795(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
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
	Fn7782(m, k)
	a = m.M
	Fn7782(m, j)
	a = m.M
	Fn7782(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn7813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn7825(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn7826(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn7827(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn7917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn7986(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[68])))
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
	Fn7968(m, k)
	a = m.M
	Fn7968(m, j)
	a = m.M
	Fn7968(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn7995(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, f, p, q, r, d, g, s, t, h, u, e, i, v, w int32
	var j, c, x, k, y, z, l, n int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	o = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f {
		goto b
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = f + 1
b:
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	u = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69])))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		j = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69])))
	j = w
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	x = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k {
		goto e
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = k + 1
e:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	return c
a:
	Fn7968(m, b)
	a = m.M
	l = 0
	Fn7968(m, l)
	a = m.M
	n = m.G1
	Fn8000(m, n+93507, 273, n+3548)
	a = m.M
	return l
}
func Fn8006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn8016(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn8017(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn8018(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn8145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn8207(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, d, i, g, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, e int32
	var x, y, z, A, B, b, f float64
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = m.G24
	if d != i {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(g) {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = base.F64_convert_i32_s(j * (1 - g&3))
b:
	w = m.Env.PyFloat_FromDouble(m, f)
	a = m.M
	e = w
c:
	m.G0 = c + 16
	return e
a:
	if base.F64_ne(b, float64(-1)) != 0 {
		f = b
		goto b
	}
	v = m.Env.PyErr_Occurred(m)
	a = m.M
	if v == 0 {
		f = float64(-1)
		goto b
	}
	e = 0
	goto c
e:
	B = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	b = B
	goto a
d:
	k = m.G26
	if d != k {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if l&64 == 0 {
		goto g
	}
	n = m.Env.PyUnicode_AsUTF8AndSize(m, l0, c+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = Fn8209(m, l0, n, o)
	a = m.M
	b = x
	goto a
f:
	p = m.G30
	if d != p {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = Fn8209(m, l0, l0+16, q)
	a = m.M
	b = z
	goto a
g:
	y = Fn8210(m, l0)
	a = m.M
	b = y
	goto a
h:
	r = m.G31
	if d == r {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		A = Fn8209(m, l0, s, t)
		a = m.M
		b = A
		goto a
	}
	u = m.Env.PyNumber_Float(m, l0)
	a = m.M
	e = u
	goto c
}
func Fn8377(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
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
	Fn8367(m, k)
	a = m.M
	Fn8367(m, j)
	a = m.M
	Fn8367(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn8393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn8571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_lt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G22
	if a == n {
		goto c
	}
	o = m.G21
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G22
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn8595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn8660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8725(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72])))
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
	Fn8712(m, k)
	a = m.M
	Fn8712(m, j)
	a = m.M
	Fn8712(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn8738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn8748(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn8749(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn8750(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn8840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn8874(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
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
	Fn8862(m, k)
	a = m.M
	Fn8862(m, j)
	a = m.M
	Fn8862(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn8894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn8912(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn8913(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn8914(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn8998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn9092(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, d, i, g, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, e int32
	var x, y, z, A, B, b, f float64
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = m.G24
	if d != i {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(g) {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = base.F64_convert_i32_s(j * (1 - g&3))
b:
	w = m.Env.PyFloat_FromDouble(m, f)
	a = m.M
	e = w
c:
	m.G0 = c + 16
	return e
a:
	if base.F64_ne(b, float64(-1)) != 0 {
		f = b
		goto b
	}
	v = m.Env.PyErr_Occurred(m)
	a = m.M
	if v == 0 {
		f = float64(-1)
		goto b
	}
	e = 0
	goto c
e:
	B = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	b = B
	goto a
d:
	k = m.G26
	if d != k {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if l&64 == 0 {
		goto g
	}
	n = m.Env.PyUnicode_AsUTF8AndSize(m, l0, c+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = Fn9095(m, l0, n, o)
	a = m.M
	b = x
	goto a
f:
	p = m.G30
	if d != p {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = Fn9095(m, l0, l0+16, q)
	a = m.M
	b = z
	goto a
g:
	y = Fn9096(m, l0)
	a = m.M
	b = y
	goto a
h:
	r = m.G31
	if d == r {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		A = Fn9095(m, l0, s, t)
		a = m.M
		b = A
		goto a
	}
	u = m.Env.PyNumber_Float(m, l0)
	a = m.M
	e = u
	goto c
}
func Fn9176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn9186(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn9187(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn9188(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn9254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn9283(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[77])))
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
	Fn9267(m, k)
	a = m.M
	Fn9267(m, j)
	a = m.M
	Fn9267(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn9295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn9307(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn9308(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn9309(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn9415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn9497(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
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
	Fn9478(m, k)
	a = m.M
	Fn9478(m, j)
	a = m.M
	Fn9478(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn9518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn9531(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn9532(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn9533(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn9649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn9696(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_le(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G22
	if a == n {
		goto c
	}
	o = m.G21
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G22
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn9719(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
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
	Fn9712(m, k)
	a = m.M
	Fn9712(m, j)
	a = m.M
	Fn9712(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn9734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn9815(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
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
	Fn9801(m, k)
	a = m.M
	Fn9801(m, j)
	a = m.M
	Fn9801(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn9839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn9849(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn9850(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn9851(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn9951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn10011(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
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
	Fn10004(m, k)
	a = m.M
	Fn10004(m, j)
	a = m.M
	Fn10004(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn10024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10067(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, d, i, g, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, e int32
	var x, y, z, A, B, b, f float64
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = m.G24
	if d != i {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(g) {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = base.F64_convert_i32_s(j * (1 - g&3))
b:
	w = m.Env.PyFloat_FromDouble(m, f)
	a = m.M
	e = w
c:
	m.G0 = c + 16
	return e
a:
	if base.F64_ne(b, float64(-1)) != 0 {
		f = b
		goto b
	}
	v = m.Env.PyErr_Occurred(m)
	a = m.M
	if v == 0 {
		f = float64(-1)
		goto b
	}
	e = 0
	goto c
e:
	B = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	b = B
	goto a
d:
	k = m.G26
	if d != k {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if l&64 == 0 {
		goto g
	}
	n = m.Env.PyUnicode_AsUTF8AndSize(m, l0, c+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = Fn10079(m, l0, n, o)
	a = m.M
	b = x
	goto a
f:
	p = m.G30
	if d != p {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = Fn10079(m, l0, l0+16, q)
	a = m.M
	b = z
	goto a
g:
	y = Fn10080(m, l0)
	a = m.M
	b = y
	goto a
h:
	r = m.G31
	if d == r {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		A = Fn10079(m, l0, s, t)
		a = m.M
		b = A
		goto a
	}
	u = m.Env.PyNumber_Float(m, l0)
	a = m.M
	e = u
	goto c
}
func Fn10077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn10126(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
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
	Fn10115(m, k)
	a = m.M
	Fn10115(m, j)
	a = m.M
	Fn10115(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn10139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn10266(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[86])))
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
	Fn10253(m, k)
	a = m.M
	Fn10253(m, j)
	a = m.M
	Fn10253(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+107609, c)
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
func Fn10285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn10295(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn10296(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn10297(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn10389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn10469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn10479(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn10480(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn10481(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn10567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn10622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn10633(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn10634(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn10635(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn10706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn10775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn10787(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn10788(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn10789(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn10894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn11010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn11119(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, c, z, d, A, B, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	j = m.G5
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto a
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = m.Env.PyDict_SetItem(m, b, n, p)
	a = m.M
	if q < 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	t = m.G5
	u = m.Env.PyDict_SetItem(m, b, s, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	z = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d {
		goto c
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	return c
b:
	g = m.G1
	Fn11121(m, g+93320, 959, g+2982)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn11125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, g, c, o, d, p, q, h, r, s, t, u, v int32
	var w, i, e, x, j, y, z, A, B, f int32
	_, _ = v, A
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = l + 8621
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+27175, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g != 4 {
		i = l0
		e = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
	e = d + -1
e:
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 14649
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+122305, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto c
	}
	h = p + 14717
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+54409)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	o = Fn11135(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn11136(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn11137(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn11258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+122609, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21691, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
