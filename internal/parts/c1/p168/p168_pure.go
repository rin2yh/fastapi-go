//go:build !arm64 && !amd64

package p168

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p167"
	"unsafe"
)

func Fn287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn297(m, l0, g, l1, l2)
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
	x = Fn298(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn299(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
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
func Fn365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn633(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn634(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	if i != v {
		goto g
	}
	w = Fn633(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn635(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn636(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn637(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn634(m, l0, g, l1, l2)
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
	x = Fn635(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn636(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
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
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn793(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn794(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	if i != v {
		goto g
	}
	w = Fn793(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn795(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn796(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn797(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn794(m, l0, g, l1, l2)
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
	x = Fn795(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn796(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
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
func Fn932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn1195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn1335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1344(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn1345(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if i != v {
		goto g
	}
	w = Fn1344(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn1346(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn1347(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn1348(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn1351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn1345(m, l0, g, l1, l2)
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
	x = Fn1346(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn1347(m, l0, l1, l2)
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
func Fn1414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn1465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn1544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn1775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn1845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn1918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1927(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn1928(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if i != v {
		goto g
	}
	w = Fn1927(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn1929(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn1930(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn1931(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn1934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn1928(m, l0, g, l1, l2)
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
	x = Fn1929(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn1930(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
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
func Fn2005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn2075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2084(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn2085(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	if i != v {
		goto g
	}
	w = Fn2084(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn2086(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn2087(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn2088(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn2091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn2085(m, l0, g, l1, l2)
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
	x = Fn2086(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2087(m, l0, l1, l2)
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
func Fn2186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn2269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2279(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn2280(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	if i != v {
		goto g
	}
	w = Fn2279(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn2281(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn2282(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn2283(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn2286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn2280(m, l0, g, l1, l2)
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
	x = Fn2281(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2282(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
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
func Fn2364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn2457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2466(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn2467(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	if i != v {
		goto g
	}
	w = Fn2466(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn2468(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn2469(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn2470(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn2473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn2467(m, l0, g, l1, l2)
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
	x = Fn2468(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2469(m, l0, l1, l2)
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
func Fn2550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn2595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2604(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn2605(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	if i != v {
		goto g
	}
	w = Fn2604(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn2606(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn2607(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn2608(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn2611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn2605(m, l0, g, l1, l2)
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
	x = Fn2606(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2607(m, l0, l1, l2)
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
func Fn2700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn2843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn2929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2938(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn2939(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	if i != v {
		goto g
	}
	w = Fn2938(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn2940(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn2941(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn2942(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn2945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn2939(m, l0, g, l1, l2)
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
	x = Fn2940(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2941(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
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
func Fn3015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn3065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3074(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn3075(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	if i != v {
		goto g
	}
	w = Fn3074(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn3076(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn3077(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn3078(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn3081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn3075(m, l0, g, l1, l2)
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
	x = Fn3076(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn3077(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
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
func Fn3155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn3236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn3402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3411(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn3412(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	if i != v {
		goto g
	}
	w = Fn3411(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn3413(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn3414(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn3415(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn3418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn3412(m, l0, g, l1, l2)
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
	x = Fn3413(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn3414(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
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
func Fn3504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn3556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3567(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn3568(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	if i != v {
		goto g
	}
	w = Fn3567(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn3569(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn3570(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn3571(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn3574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn3568(m, l0, g, l1, l2)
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
	x = Fn3569(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn3570(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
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
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn3726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn4055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn4171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn4347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn4501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4512(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn4513(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25])))
	if i != v {
		goto g
	}
	w = Fn4512(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn4514(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn4515(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn4516(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn4519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn4513(m, l0, g, l1, l2)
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
	x = Fn4514(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn4515(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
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
func Fn4588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn4662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn5082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn5175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn5310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn5393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn5526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn5611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5623(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn5624(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	if i != v {
		goto g
	}
	w = Fn5623(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn5625(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn5626(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn5627(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn5630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn5624(m, l0, g, l1, l2)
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
	x = Fn5625(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn5626(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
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
func Fn5690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn5724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5733(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn5734(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	if i != v {
		goto g
	}
	w = Fn5733(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn5735(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn5736(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn5737(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn5740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn5734(m, l0, g, l1, l2)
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
	x = Fn5735(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn5736(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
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
func Fn5826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn5885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn5985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn6109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn6261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn7013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn7160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn7315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn7461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn7562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7666(m *base.Module, l0 int32) {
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
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+96686, c)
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
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47931)
	a = m.M
	goto a
}
func Fn7670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn7706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7715(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn7716(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	if i != v {
		goto g
	}
	w = Fn7715(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn7717(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn7718(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn7719(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn7722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn7716(m, l0, g, l1, l2)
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
	x = Fn7717(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn7718(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32])))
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
func Fn7784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn7836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn8045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn8165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn8449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8459(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn8460(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[33])))
	if i != v {
		goto g
	}
	w = Fn8459(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn8461(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn8462(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn8463(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn8466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn8460(m, l0, g, l1, l2)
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
	x = Fn8461(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn8462(m, l0, l1, l2)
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
func Fn8527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn8589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8599(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn8600(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35])))
	if i != v {
		goto g
	}
	w = Fn8599(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn8601(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn8602(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn8603(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn8606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn8600(m, l0, g, l1, l2)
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
	x = Fn8601(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn8602(m, l0, l1, l2)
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
func Fn8698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn8717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, g, o, y, z, A, b, h, p, i, q, r, s, t, c, u int32
	var j, k, l, B, C, n, v, D, E, F, G, d, w, e, f int32
	x = m.G5
	if l1 == x {
		goto d
	}
	g = 0
	if l0 == l1 {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G25
	if o != y {
		goto e
	}
	z = Fn8720(m, l0, l1)
	a = m.M
	return z
a:
	return f
b:
	return int32(uint32(e) >> 31)
c:
	if d == 0 {
		f = g
		goto a
	}
	if b&2 != 0 {
		goto f
	}
	w = d
g:
	e = w
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto c
d:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	E = Fn8694(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G27
	if o != A {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		goto i
	}
	c = int32(uint32(b) >> 3)
j:
	if c == 0 {
		f = g
		goto a
	}
	if c == 1 {
		goto h
	}
	u = c<<2 + 8
	j = l0 + u
	k = l1 + u
	l = c
k:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	n = B - C
	if uint32(l) < 2 {
		d = n
		goto c
	}
	v = -4
	if n == 0 {
		j = j + v
		k = k + v
		l = l + -1
		goto k
	}
	d = n
	goto c
i:
	p = 3
	i = b & p
	q = h & p
	if !(uint32(i) <= uint32(q)) {
		e = -1
		goto b
	}
	if !(uint32(q) <= uint32(i)) {
		e = 1
		goto b
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(h)>>(uint(r)%32))) * (1 - i)
	if t != 0 {
		e = t
		goto b
	}
	c = s
	goto j
f:
	w = 0 - d
	goto g
}
func Fn8748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, g, o, y, z, A, b, h, p, i, q, r, s, t, c, u int32
	var j, k, l, B, C, n, v, D, E, F, G, d, w, e, f int32
	x = m.G5
	if l1 == x {
		goto d
	}
	g = 0
	if l0 == l1 {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G25
	if o != y {
		goto e
	}
	z = Fn8737(m, l0, l1)
	a = m.M
	return z
a:
	return f
b:
	return base.B2i32(0 < e)
c:
	if d == 0 {
		f = g
		goto a
	}
	if b&2 != 0 {
		goto f
	}
	w = d
g:
	e = w
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto c
d:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	E = Fn8694(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G27
	if o != A {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		goto i
	}
	c = int32(uint32(b) >> 3)
j:
	if c == 0 {
		f = g
		goto a
	}
	if c == 1 {
		goto h
	}
	u = c<<2 + 8
	j = l0 + u
	k = l1 + u
	l = c
k:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	n = B - C
	if uint32(l) < 2 {
		d = n
		goto c
	}
	v = -4
	if n == 0 {
		j = j + v
		k = k + v
		l = l + -1
		goto k
	}
	d = n
	goto c
i:
	p = 3
	i = b & p
	q = h & p
	if !(uint32(i) <= uint32(q)) {
		e = -1
		goto b
	}
	if !(uint32(q) <= uint32(i)) {
		e = 1
		goto b
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(h)>>(uint(r)%32))) * (1 - i)
	if t != 0 {
		e = t
		goto b
	}
	c = s
	goto j
f:
	w = 0 - d
	goto g
}
func Fn8865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8877(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn8878(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	if i != v {
		goto g
	}
	w = Fn8877(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn8879(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn8880(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn8881(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn8884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn8878(m, l0, g, l1, l2)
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
	x = Fn8879(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn8880(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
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
func Fn9028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn9089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, g, o, y, b, h, p, i, q, r, s, t, c, u, j, k int32
	var l, z, A, n, v, B, C, D, E, F, G, d, w, e, f int32
	x = m.G5
	if l0 == x {
		goto c
	}
	g = 0
	if l0 == l1 {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = m.G27
	if o != y {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		goto f
	}
	c = int32(uint32(b) >> 3)
g:
	if c == 0 {
		f = g
		goto a
	}
	if c == 1 {
		goto h
	}
	u = c<<2 + 8
	j = l0 + u
	k = l1 + u
	l = c
i:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	n = z - A
	if uint32(l) < 2 {
		d = n
		goto d
	}
	v = -4
	if n == 0 {
		j = j + v
		k = k + v
		l = l + -1
		goto i
	}
	d = n
d:
	if d == 0 {
		f = g
		goto a
	}
	if b&2 != 0 {
		goto j
	}
	w = d
k:
	e = w
b:
	return base.B2i32(0 < e)
a:
	return f
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto d
c:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	E = Fn9087(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G25
	if o != B {
		goto c
	}
	C = Fn9093(m, l0, l1)
	a = m.M
	return C
f:
	p = 3
	i = b & p
	q = h & p
	if !(uint32(i) <= uint32(q)) {
		e = -1
		goto b
	}
	if !(uint32(q) <= uint32(i)) {
		e = 1
		goto b
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(h)>>(uint(r)%32))) * (1 - i)
	if t != 0 {
		e = t
		goto b
	}
	c = s
	goto g
j:
	w = 0 - d
	goto k
}
func Fn9209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9219(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn9220(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	if i != v {
		goto g
	}
	w = Fn9219(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn9221(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn9222(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn9223(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn9226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn9220(m, l0, g, l1, l2)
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
	x = Fn9221(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn9222(m, l0, l1, l2)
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
func Fn9361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn9466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn9548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9561(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn9562(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[41])))
	if i != v {
		goto g
	}
	w = Fn9561(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn9563(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn9564(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn9565(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn9568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn9562(m, l0, g, l1, l2)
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
	x = Fn9563(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn9564(m, l0, l1, l2)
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
func Fn9629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn9668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, g, o, y, z, A, b, h, p, i, q, r, s, t, c, u int32
	var j, k, l, B, C, n, v, D, E, F, G, d, w, e, f int32
	x = m.G5
	if l1 == x {
		goto d
	}
	g = 0
	if l0 == l1 {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G25
	if o != y {
		goto e
	}
	z = Fn9645(m, l0, l1)
	a = m.M
	return z
a:
	return f
b:
	return int32(uint32(e) >> 31)
c:
	if d == 0 {
		f = g
		goto a
	}
	if b&2 != 0 {
		goto f
	}
	w = d
g:
	e = w
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto c
d:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	E = Fn9650(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G27
	if o != A {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		goto i
	}
	c = int32(uint32(b) >> 3)
j:
	if c == 0 {
		f = g
		goto a
	}
	if c == 1 {
		goto h
	}
	u = c<<2 + 8
	j = l0 + u
	k = l1 + u
	l = c
k:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	n = B - C
	if uint32(l) < 2 {
		d = n
		goto c
	}
	v = -4
	if n == 0 {
		j = j + v
		k = k + v
		l = l + -1
		goto k
	}
	d = n
	goto c
i:
	p = 3
	i = b & p
	q = h & p
	if !(uint32(i) <= uint32(q)) {
		e = -1
		goto b
	}
	if !(uint32(q) <= uint32(i)) {
		e = 1
		goto b
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(h)>>(uint(r)%32))) * (1 - i)
	if t != 0 {
		e = t
		goto b
	}
	c = s
	goto j
f:
	w = 0 - d
	goto g
}
func Fn9720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9729(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn9730(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[43])))
	if i != v {
		goto g
	}
	w = Fn9729(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn9731(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn9732(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn9733(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn9736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn9730(m, l0, g, l1, l2)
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
	x = Fn9731(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn9732(m, l0, l1, l2)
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
func Fn9808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn9821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, g, o, y, b, h, p, i, q, r, s, t, c, u, j, k int32
	var l, z, A, n, v, B, C, D, E, F, G, d, w, e, f int32
	x = m.G5
	if l0 == x {
		goto c
	}
	g = 0
	if l0 == l1 {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = m.G27
	if o != y {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		goto f
	}
	c = int32(uint32(b) >> 3)
g:
	if c == 0 {
		f = g
		goto a
	}
	if c == 1 {
		goto h
	}
	u = c<<2 + 8
	j = l0 + u
	k = l1 + u
	l = c
i:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	n = z - A
	if uint32(l) < 2 {
		d = n
		goto d
	}
	v = -4
	if n == 0 {
		j = j + v
		k = k + v
		l = l + -1
		goto i
	}
	d = n
d:
	if d == 0 {
		f = g
		goto a
	}
	if b&2 != 0 {
		goto j
	}
	w = d
k:
	e = w
b:
	return base.B2i32(0 < e)
a:
	return f
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto d
c:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	E = Fn9813(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G25
	if o != B {
		goto c
	}
	C = Fn9822(m, l0, l1)
	a = m.M
	return C
f:
	p = 3
	i = b & p
	q = h & p
	if !(uint32(i) <= uint32(q)) {
		e = -1
		goto b
	}
	if !(uint32(q) <= uint32(i)) {
		e = 1
		goto b
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(h)>>(uint(r)%32))) * (1 - i)
	if t != 0 {
		e = t
		goto b
	}
	c = s
	goto g
j:
	w = 0 - d
	goto k
}
func Fn9848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn9941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn10024(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, f, p, q, r, e, g, s, t, h, c, u, v, w, x int32
	var d, i, j, k, l, n int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	o = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f {
		goto d
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = f + 1
d:
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = t
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto b
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45])))
	w = m.G14
	x = m.Env.PyDict_SetItem(m, c, v, w)
	a = m.M
	if x < 0 {
		goto b
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	return d
a:
	n = m.G1
	Fn10030(m, n+87481, 1395, n+1036)
	a = m.M
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10049(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn10050(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
	if i != v {
		goto g
	}
	w = Fn10049(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn10051(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn10052(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn10053(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn10056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn10050(m, l0, g, l1, l2)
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
	x = Fn10051(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn10052(m, l0, l1, l2)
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
func Fn10139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn10152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, g, o, y, b, h, p, i, q, r, s, t, c, u, j, k int32
	var l, z, A, n, v, B, C, D, E, F, G, d, w, e, f int32
	x = m.G5
	if l0 == x {
		goto c
	}
	g = 0
	if l0 == l1 {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = m.G27
	if o != y {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		goto f
	}
	c = int32(uint32(b) >> 3)
g:
	if c == 0 {
		f = g
		goto a
	}
	if c == 1 {
		goto h
	}
	u = c<<2 + 8
	j = l0 + u
	k = l1 + u
	l = c
i:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	n = z - A
	if uint32(l) < 2 {
		d = n
		goto d
	}
	v = -4
	if n == 0 {
		j = j + v
		k = k + v
		l = l + -1
		goto i
	}
	d = n
d:
	if d == 0 {
		f = g
		goto a
	}
	if b&2 != 0 {
		goto j
	}
	w = d
k:
	e = w
b:
	return base.B2i32(0 < e)
a:
	return f
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto d
c:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	E = Fn10150(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G25
	if o != B {
		goto c
	}
	C = Fn10155(m, l0, l1)
	a = m.M
	return C
f:
	p = 3
	i = b & p
	q = h & p
	if !(uint32(i) <= uint32(q)) {
		e = -1
		goto b
	}
	if !(uint32(q) <= uint32(i)) {
		e = 1
		goto b
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(h)>>(uint(r)%32))) * (1 - i)
	if t != 0 {
		e = t
		goto b
	}
	c = s
	goto g
j:
	w = 0 - d
	goto k
}
func Fn10160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, g, o, y, z, A, b, h, p, i, q, r, s, t, c, u int32
	var j, k, l, B, C, n, v, D, E, F, G, d, w, e, f int32
	x = m.G5
	if l1 == x {
		goto d
	}
	g = 0
	if l0 == l1 {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G25
	if o != y {
		goto e
	}
	z = Fn10163(m, l0, l1)
	a = m.M
	return z
a:
	return f
b:
	return base.B2i32(0 < e)
c:
	if d == 0 {
		f = g
		goto a
	}
	if b&2 != 0 {
		goto f
	}
	w = d
g:
	e = w
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto c
d:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	E = Fn10150(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G27
	if o != A {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		goto i
	}
	c = int32(uint32(b) >> 3)
j:
	if c == 0 {
		f = g
		goto a
	}
	if c == 1 {
		goto h
	}
	u = c<<2 + 8
	j = l0 + u
	k = l1 + u
	l = c
k:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	n = B - C
	if uint32(l) < 2 {
		d = n
		goto c
	}
	v = -4
	if n == 0 {
		j = j + v
		k = k + v
		l = l + -1
		goto k
	}
	d = n
	goto c
i:
	p = 3
	i = b & p
	q = h & p
	if !(uint32(i) <= uint32(q)) {
		e = -1
		goto b
	}
	if !(uint32(q) <= uint32(i)) {
		e = 1
		goto b
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(h)>>(uint(r)%32))) * (1 - i)
	if t != 0 {
		e = t
		goto b
	}
	c = s
	goto j
f:
	w = 0 - d
	goto g
}
func Fn10162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, g, o, y, z, A, b, h, p, i, q, r, s, t, c, u int32
	var j, k, l, B, C, n, v, D, E, F, G, d, w, e, f int32
	x = m.G5
	if l1 == x {
		goto d
	}
	g = 0
	if l0 == l1 {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G25
	if o != y {
		goto e
	}
	z = Fn10164(m, l0, l1)
	a = m.M
	return z
a:
	return f
b:
	return int32(uint32(e) >> 31)
c:
	if d == 0 {
		f = g
		goto a
	}
	if b&2 != 0 {
		goto f
	}
	w = d
g:
	e = w
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto c
d:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	E = Fn10150(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G27
	if o != A {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		goto i
	}
	c = int32(uint32(b) >> 3)
j:
	if c == 0 {
		f = g
		goto a
	}
	if c == 1 {
		goto h
	}
	u = c<<2 + 8
	j = l0 + u
	k = l1 + u
	l = c
k:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	n = B - C
	if uint32(l) < 2 {
		d = n
		goto c
	}
	v = -4
	if n == 0 {
		j = j + v
		k = k + v
		l = l + -1
		goto k
	}
	d = n
	goto c
i:
	p = 3
	i = b & p
	q = h & p
	if !(uint32(i) <= uint32(q)) {
		e = -1
		goto b
	}
	if !(uint32(q) <= uint32(i)) {
		e = 1
		goto b
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(h)>>(uint(r)%32))) * (1 - i)
	if t != 0 {
		e = t
		goto b
	}
	c = s
	goto j
f:
	w = 0 - d
	goto g
}
func Fn10307(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, q, d, g, r, s, h, t, e, i, u, v, j, w, f, k int32
	var x, y, l, c, z, n, A, B, o, p int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	h = s
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(t)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		j = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	j = v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		l = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	z = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < n {
		goto e
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = n + 1
e:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	return c
a:
	Fn10285(m, b)
	a = m.M
	o = 0
	Fn10285(m, o)
	a = m.M
	p = m.G1
	Fn10311(m, p+87788, 238, p+2132)
	a = m.M
	return o
}
func Fn10316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10325(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn10326(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	if i != v {
		goto g
	}
	w = Fn10325(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn10327(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn10328(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn10329(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn10332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G34
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+58079)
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
	o = Fn10326(m, l0, g, l1, l2)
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
	x = Fn10327(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn10328(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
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
func Fn10407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+107041, b+16)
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
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+23322, b)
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
func Fn10491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10687(m *base.Module, l0 int32) {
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
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+96686, c)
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
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47931)
	a = m.M
	goto a
}
func Fn10745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10755(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn10756(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[51])))
	if i != v {
		goto g
	}
	w = Fn10755(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn10757(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn10758(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn10759(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn11113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11166(m *base.Module, l0 int32) {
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
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+96686, c)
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
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47931)
	a = m.M
	goto a
}
func Fn11206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11469(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn11470(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	if i != v {
		goto g
	}
	w = Fn11469(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn11471(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn11472(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn11473(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn11602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11812(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, b, n, o, p, q, r, h, s, t, c, u, i, v, w int32
	var x, y, g, z, A, B, C, d, j, k, e int32
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if n == f {
		goto c
	}
	p = m.G1
	q = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+58079)
	a = m.M
	e = f
a:
	m.G0 = b + 16
	return e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto d
	}
	s = m.G5
	t = Fn11813(m, l0, h, s, b+12)
	a = m.M
	d = t
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 1 {
		goto e
	}
	e = k
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	u = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53])))
	if i != v {
		goto g
	}
	w = Fn11812(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn11814(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn11815(m, l0, B, b+12)
	a = m.M
	d = C
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+112))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	g = y
	goto h
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	e = g
	goto a
e:
	Fn11816(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn12069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, g, o, y, z, A, b, h, p, i, q, r, s, t, c, u int32
	var j, k, l, B, C, n, v, D, E, F, G, d, w, e, f int32
	x = m.G5
	if l1 == x {
		goto d
	}
	g = 0
	if l0 == l1 {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G25
	if o != y {
		goto e
	}
	z = Fn12019(m, l0, l1)
	a = m.M
	return z
a:
	return f
b:
	return int32(uint32(e) >> 31)
c:
	if d == 0 {
		f = g
		goto a
	}
	if b&2 != 0 {
		goto f
	}
	w = d
g:
	e = w
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto c
d:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	E = Fn12014(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G27
	if o != A {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		goto i
	}
	c = int32(uint32(b) >> 3)
j:
	if c == 0 {
		f = g
		goto a
	}
	if c == 1 {
		goto h
	}
	u = c<<2 + 8
	j = l0 + u
	k = l1 + u
	l = c
k:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	n = B - C
	if uint32(l) < 2 {
		d = n
		goto c
	}
	v = -4
	if n == 0 {
		j = j + v
		k = k + v
		l = l + -1
		goto k
	}
	d = n
	goto c
i:
	p = 3
	i = b & p
	q = h & p
	if !(uint32(i) <= uint32(q)) {
		e = -1
		goto b
	}
	if !(uint32(q) <= uint32(i)) {
		e = 1
		goto b
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(h)>>(uint(r)%32))) * (1 - i)
	if t != 0 {
		e = t
		goto b
	}
	c = s
	goto j
f:
	w = 0 - d
	goto g
}
func Fn12270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn12329(m *base.Module, l0 int32) {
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
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+96686, c)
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
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+47931)
	a = m.M
	goto a
}
func Fn12372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn12481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 10443
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+29050, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 16443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+106576, b+16)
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
	h = p + 16511
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
