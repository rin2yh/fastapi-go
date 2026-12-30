//go:build !arm64 && !amd64

package p168

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p167"
	"unsafe"
)

func Fn273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn282(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn283(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	if i != v {
		goto g
	}
	w = Fn282(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn284(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn285(m, l0, B, b+12)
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
	Fn286(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G22
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+46668)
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
	o = Fn283(m, l0, g, l1, l2)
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
	x = Fn284(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn285(m, l0, l1, l2)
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
func Fn404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn558(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn559(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	if i != v {
		goto g
	}
	w = Fn558(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn560(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn561(m, l0, B, b+12)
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
	Fn562(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G22
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+46668)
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
	o = Fn559(m, l0, g, l1, l2)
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
	x = Fn560(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn561(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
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
func Fn674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn823(m *base.Module, l0 int32) {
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
	r = m.G12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+96148, c)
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
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+37950)
	a = m.M
	goto a
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn884(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn885(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if i != v {
		goto g
	}
	w = Fn884(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn886(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn887(m, l0, B, b+12)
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
	Fn888(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G22
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+46668)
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
	o = Fn885(m, l0, g, l1, l2)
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
	x = Fn886(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn887(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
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
func Fn1014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn1104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, s, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, s, l0, c)
			}
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
			}
			if l1 == 1 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				g = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
				}
				if l1 == 2 {
				} else {
					h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					i = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < i {
					} else {
						*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
					}
					if l1 == 3 {
					} else {
						j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						k = *(*int32)(unsafe.Add(a, uint32(j)))
						if 1073741823 < k {
						} else {
							*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
						}
						if l1 == 4 {
						} else {
							l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
							n = *(*int32)(unsafe.Add(a, uint32(l)))
							if 1073741823 < n {
							} else {
								*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
							}
							if l1 == 5 {
							} else {
								o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								p = *(*int32)(unsafe.Add(a, uint32(o)))
								if 1073741823 < p {
								} else {
									*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
								}
								if l1 == 6 {
								} else {
									q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
									r = *(*int32)(unsafe.Add(a, uint32(q)))
									if 1073741823 < r {
									} else {
										*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn1114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn1228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1243(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn1244(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	if i != v {
		goto g
	}
	w = Fn1243(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn1245(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn1246(m, l0, B, b+12)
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
	Fn1247(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn1250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G22
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+46668)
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
	o = Fn1244(m, l0, g, l1, l2)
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
	x = Fn1245(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn1246(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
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
func Fn1438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn1471(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G28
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
	E = Fn1459(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn1472(m, l0, l1)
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
func Fn1479(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G28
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
	return int32(uint32(e) >> 31)
a:
	return f
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto d
c:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	E = Fn1459(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn1480(m, l0, l1)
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
func Fn1512(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G29
	if o != y {
		goto e
	}
	z = Fn1515(m, l0, l1)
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
	E = Fn1459(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G28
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
func Fn1635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1646(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn1647(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	if i != v {
		goto g
	}
	w = Fn1646(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn1648(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn1649(m, l0, B, b+12)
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
	Fn1650(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn1653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G22
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+46668)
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
	o = Fn1647(m, l0, g, l1, l2)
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
	x = Fn1648(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn1649(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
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
func Fn1725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn1823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1832(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn1833(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	if i != v {
		goto g
	}
	w = Fn1832(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn1834(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn1835(m, l0, B, b+12)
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
	Fn1836(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn1839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G22
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+46668)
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
	o = Fn1833(m, l0, g, l1, l2)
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
	x = Fn1834(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn1835(m, l0, l1, l2)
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
func Fn1966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn1969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn1971(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G28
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
	E = Fn1973(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn1972(m, l0, l1)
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
func Fn2095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2104(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn2105(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	if i != v {
		goto g
	}
	w = Fn2104(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn2106(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn2107(m, l0, B, b+12)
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
	Fn2108(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn2111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G22
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+46668)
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
	o = Fn2105(m, l0, g, l1, l2)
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
	x = Fn2106(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2107(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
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
func Fn2221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn2232(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G28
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
	E = Fn2234(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn2233(m, l0, l1)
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
func Fn2271(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G28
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
	return int32(uint32(e) >> 31)
a:
	return f
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto d
c:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	E = Fn2234(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn2255(m, l0, l1)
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
func Fn2351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2360(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn2361(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	if i != v {
		goto g
	}
	w = Fn2360(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn2362(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn2363(m, l0, B, b+12)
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
	Fn2364(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn2367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G22
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+46668)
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
	o = Fn2361(m, l0, g, l1, l2)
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
	x = Fn2362(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2363(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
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
func Fn2444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2453(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn2454(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	if i != v {
		goto g
	}
	w = Fn2453(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn2455(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn2456(m, l0, B, b+12)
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
	Fn2457(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn2460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G22
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+46668)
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
	o = Fn2454(m, l0, g, l1, l2)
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
	x = Fn2455(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2456(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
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
func Fn2539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, t, u, g, h, d, e, v, i, j, k, l, f, w, x int32
	var n, o, p, y, z, A, q, r, B, C, D, c int32
	_, _ = A, D
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if u&16 == 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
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
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	n = m.Env.PyObject_RichCompareBool(m, x, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 40302
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, p+104738, b+16)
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 40302
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, r+17749, b)
	a = m.M
	c = -1
	goto a
g:
	q = f + 4
	if q != l2 {
		f = q
		goto f
	}
	c = l
	goto a
}
func Fn2561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn2669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2678(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn2679(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	if i != v {
		goto g
	}
	w = Fn2678(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn2680(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn2681(m, l0, B, b+12)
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
	Fn2682(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn2685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G22
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+46668)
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
	o = Fn2679(m, l0, g, l1, l2)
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
	x = Fn2680(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2681(m, l0, l1, l2)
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
func Fn2756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn2759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn2926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn2975(m *base.Module, l0 int32) {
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
	r = m.G12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+96148, c)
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
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+37950)
	a = m.M
	goto a
}
func Fn3006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, t, u, g, h, d, e, v, i, j, k, l, f, w, x int32
	var n, o, p, y, z, A, q, r, B, C, D, c int32
	_, _ = A, D
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if u&16 == 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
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
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	n = m.Env.PyObject_RichCompareBool(m, x, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 80351
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, p+104738, b+16)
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 80351
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, r+17749, b)
	a = m.M
	c = -1
	goto a
g:
	q = f + 4
	if q != l2 {
		f = q
		goto f
	}
	c = l
	goto a
}
func Fn3085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3098(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn3099(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
	if i != v {
		goto g
	}
	w = Fn3098(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn3100(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn3101(m, l0, B, b+12)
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
	Fn3102(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn3105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G22
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+46668)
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
	o = Fn3099(m, l0, g, l1, l2)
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
	x = Fn3100(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn3101(m, l0, l1, l2)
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
func Fn3193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn3276(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G29
	if o != y {
		goto e
	}
	z = Fn3277(m, l0, l1)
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
	E = Fn3205(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G28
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
func Fn3305(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G28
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
	E = Fn3205(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn3253(m, l0, l1)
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
func Fn3316(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G29
	if o != y {
		goto e
	}
	z = Fn3252(m, l0, l1)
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
	E = Fn3205(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G28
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
func Fn3373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, s, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, s, l0, c)
			}
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
			}
			if l1 == 1 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				g = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
				}
				if l1 == 2 {
				} else {
					h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					i = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < i {
					} else {
						*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
					}
					if l1 == 3 {
					} else {
						j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						k = *(*int32)(unsafe.Add(a, uint32(j)))
						if 1073741823 < k {
						} else {
							*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
						}
						if l1 == 4 {
						} else {
							l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
							n = *(*int32)(unsafe.Add(a, uint32(l)))
							if 1073741823 < n {
							} else {
								*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
							}
							if l1 == 5 {
							} else {
								o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								p = *(*int32)(unsafe.Add(a, uint32(o)))
								if 1073741823 < p {
								} else {
									*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
								}
								if l1 == 6 {
								} else {
									q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
									r = *(*int32)(unsafe.Add(a, uint32(q)))
									if 1073741823 < r {
									} else {
										*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn3385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn3433(m *base.Module, l0 int32) {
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
	r = m.G12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+96148, c)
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
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+37950)
	a = m.M
	goto a
}
func Fn3506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn3626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3635(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn3636(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	if i != v {
		goto g
	}
	w = Fn3635(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn3637(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn3638(m, l0, B, b+12)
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
	Fn3639(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn3642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G22
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+46668)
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
	o = Fn3636(m, l0, g, l1, l2)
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
	x = Fn3637(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn3638(m, l0, l1, l2)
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
func Fn3712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn3755(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G29
	if o != y {
		goto e
	}
	z = Fn3758(m, l0, l1)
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
	E = Fn3714(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G28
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
func Fn3756(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G29
	if o != y {
		goto e
	}
	z = Fn3759(m, l0, l1)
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
	E = Fn3714(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G28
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
func Fn3757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, n, o, y, z, A, b, f, p, g, q, r, s, t, c, u int32
	var h, i, j, B, C, k, v, D, E, l, F, G, d, w, e int32
	x = m.G5
	if l1 == x {
		goto d
	}
	n = 1
	if l0 == l1 {
		l = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G29
	if o != y {
		goto e
	}
	z = Fn3761(m, l0, l1)
	a = m.M
	return z
a:
	return base.B2i32(e < 1)
c:
	if d != 0 {
		goto f
	}
	return 1
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto c
b:
	return l
d:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	E = Fn3714(m, D)
	a = m.M
	l = E
	goto b
e:
	A = m.G28
	if o != A {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto h
	}
	c = int32(uint32(b) >> 3)
i:
	if c == 0 {
		l = n
		goto b
	}
	if c == 1 {
		goto g
	}
	u = c<<2 + 8
	h = l0 + u
	i = l1 + u
	j = c
j:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	k = B - C
	if uint32(j) < 2 {
		d = k
		goto c
	}
	v = -4
	if k == 0 {
		h = h + v
		i = i + v
		j = j + -1
		goto j
	}
	d = k
	goto c
h:
	p = 3
	g = b & p
	q = f & p
	if !(uint32(g) <= uint32(q)) {
		e = -1
		goto a
	}
	if !(uint32(q) <= uint32(g)) {
		e = 1
		goto a
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(f)>>(uint(r)%32))) * (1 - g)
	if t != 0 {
		e = t
		goto a
	}
	c = s
	goto i
f:
	if b&2 != 0 {
		goto k
	}
	w = d
l:
	e = w
	goto a
k:
	w = 0 - d
	goto l
}
func Fn3777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, n, o, y, b, f, p, g, q, r, s, t, c, u, h, i int32
	var j, z, A, k, v, B, C, D, E, l, F, G, d, w, e int32
	x = m.G5
	if l0 == x {
		goto c
	}
	n = 1
	if l0 == l1 {
		l = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = m.G28
	if o != y {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto f
	}
	c = int32(uint32(b) >> 3)
g:
	if c == 0 {
		l = n
		goto b
	}
	if c == 1 {
		goto h
	}
	u = c<<2 + 8
	h = l0 + u
	i = l1 + u
	j = c
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	k = z - A
	if uint32(j) < 2 {
		d = k
		goto d
	}
	v = -4
	if k == 0 {
		h = h + v
		i = i + v
		j = j + -1
		goto i
	}
	d = k
d:
	if d != 0 {
		goto j
	}
	return 1
a:
	return base.B2i32(e < 1)
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto d
b:
	return l
c:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	E = Fn3714(m, D)
	a = m.M
	l = E
	goto b
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn3780(m, l0, l1)
	a = m.M
	return C
f:
	p = 3
	g = b & p
	q = f & p
	if !(uint32(g) <= uint32(q)) {
		e = -1
		goto a
	}
	if !(uint32(q) <= uint32(g)) {
		e = 1
		goto a
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(f)>>(uint(r)%32))) * (1 - g)
	if t != 0 {
		e = t
		goto a
	}
	c = s
	goto g
j:
	if b&2 != 0 {
		goto k
	}
	w = d
l:
	e = w
	goto a
k:
	w = 0 - d
	goto l
}
func Fn3861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+104738, b+16)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17749, b)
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
func Fn3953(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G28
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
	E = Fn3938(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn3955(m, l0, l1)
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
func Fn3986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4149(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G28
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
	E = Fn4098(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn4150(m, l0, l1)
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
func Fn4205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4217(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn4218(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	if i != v {
		goto g
	}
	w = Fn4217(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn4219(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn4220(m, l0, B, b+12)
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
	Fn4221(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn4372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4381(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn4382(m, l0, h, s, b+12)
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
	w = Fn4381(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn4383(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn4384(m, l0, B, b+12)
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
	Fn4385(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn4649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4658(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn4659(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
	if i != v {
		goto g
	}
	w = Fn4658(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn4660(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn4661(m, l0, B, b+12)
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
	Fn4662(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn4771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, s, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, s, l0, c)
			}
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
			}
			if l1 == 1 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				g = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
				}
				if l1 == 2 {
				} else {
					h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					i = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < i {
					} else {
						*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
					}
					if l1 == 3 {
					} else {
						j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						k = *(*int32)(unsafe.Add(a, uint32(j)))
						if 1073741823 < k {
						} else {
							*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
						}
						if l1 == 4 {
						} else {
							l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
							n = *(*int32)(unsafe.Add(a, uint32(l)))
							if 1073741823 < n {
							} else {
								*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
							}
							if l1 == 5 {
							} else {
								o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								p = *(*int32)(unsafe.Add(a, uint32(o)))
								if 1073741823 < p {
								} else {
									*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
								}
								if l1 == 6 {
								} else {
									q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
									r = *(*int32)(unsafe.Add(a, uint32(q)))
									if 1073741823 < r {
									} else {
										*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn4784(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, e, f, p, q, g, r, h, s, t, c, u, v, w, x int32
	var d, i, j, k, l, n int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	r = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h {
		goto e
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(s))) = h + 1
e:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto b
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	w = m.G10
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
	Fn4766(m, n+80650, 841, n+922)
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
func Fn4791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4871(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G29
	if o != y {
		goto e
	}
	z = Fn4872(m, l0, l1)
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
	E = Fn4855(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G28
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
func Fn4875(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G28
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
	return int32(uint32(e) >> 31)
a:
	return f
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto d
c:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	E = Fn4855(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn4882(m, l0, l1)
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
func Fn4961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, t, u, g, h, d, e, v, i, j, k, l, f, w, x int32
	var n, o, p, y, z, A, q, r, B, C, D, c int32
	_, _ = A, D
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if u&16 == 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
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
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	n = m.Env.PyObject_RichCompareBool(m, x, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 80351
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, p+104738, b+16)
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 80351
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, r+17749, b)
	a = m.M
	c = -1
	goto a
g:
	q = f + 4
	if q != l2 {
		f = q
		goto f
	}
	c = l
	goto a
}
func Fn4999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, b, e, z, f, l, n, g, h, o, i, A, p, B, d, q int32
	var r, s, j, k, t, C, u, v, w, D, E, F, x, c int32
	_ = F
	y = m.G0
	b = y - 16
	m.G0 = b
	e = -1
	z = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if z == 0 {
		c = e
		goto a
	}
	f = l3 << 2
	l = l1 + f
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto e
	}
	j = 1
c:
	if l3 == 0 {
		goto b
	}
	if j == 0 {
		goto b
	}
	k = l1
	t = f
f:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(C)))
	v = m.Env.PyDict_Contains(m, l0, u)
	a = m.M
	if v == 0 {
		goto g
	}
	if v != 1 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 80351
	D = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, w+104738, b)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	return c
e:
	g = 0
	h = l + 4
	o = n
	i = l2 + f
h:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	p = m.Env.PyDict_GetItemRef(m, l0, A, b+12)
	a = m.M
	if p == 0 {
		d = g
		goto d
	}
	if -1 < p {
		goto i
	}
	c = -1
	goto a
j:
	j = q
	goto c
d:
	q = base.B2i32(d < l4)
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		j = q
		goto c
	}
	s = 4
	if d < l4 {
		g = d
		h = h + s
		o = r
		i = i + s
		goto h
	}
	goto j
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	d = g + 1
	goto d
b:
	c = 0
	goto a
g:
	x = t + -4
	if x != 0 {
		k = k + 4
		t = x
		goto f
	}
	goto b
	goto b
}
func Fn5000(m *base.Module, l0 int32) {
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
	r = m.G12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+96148, c)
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
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+37950)
	a = m.M
	goto a
}
func Fn5028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn5495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn5627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn5803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn6194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn6528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7530(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G28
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
	return int32(uint32(e) >> 31)
a:
	return f
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto d
c:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	E = Fn7521(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn7536(m, l0, l1)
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
func Fn7571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn8108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn8835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, t, u, g, h, d, e, v, i, j, k, l, f, w, x int32
	var n, o, p, y, z, A, q, r, B, C, D, c int32
	_, _ = A, D
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if u&16 == 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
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
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	n = m.Env.PyObject_RichCompareBool(m, x, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 85042
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, p+104738, b+16)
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 85042
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, r+17749, b)
	a = m.M
	c = -1
	goto a
g:
	q = f + 4
	if q != l2 {
		f = q
		goto f
	}
	c = l
	goto a
}
func Fn9090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn9439(m *base.Module, l0 int32) {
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
	r = m.G12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+96148, c)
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
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+37950)
	a = m.M
	goto a
}
func Fn9506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9677(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn9678(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	if i != v {
		goto g
	}
	w = Fn9677(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn9679(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn9680(m, l0, B, b+12)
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
	Fn9681(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn9922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9931(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn9932(m, l0, h, s, b+12)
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
	w = Fn9931(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn9933(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn9934(m, l0, B, b+12)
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
	Fn9935(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn9997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn10017(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G28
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
	E = Fn10004(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn10020(m, l0, l1)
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
func Fn10038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, n, o, y, b, f, p, g, q, r, s, t, c, u, h, i int32
	var j, z, A, k, v, B, C, D, E, l, F, G, d, w, e int32
	x = m.G5
	if l0 == x {
		goto c
	}
	n = 1
	if l0 == l1 {
		l = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = m.G28
	if o != y {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto f
	}
	c = int32(uint32(b) >> 3)
g:
	if c == 0 {
		l = n
		goto b
	}
	if c == 1 {
		goto h
	}
	u = c<<2 + 8
	h = l0 + u
	i = l1 + u
	j = c
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	k = z - A
	if uint32(j) < 2 {
		d = k
		goto d
	}
	v = -4
	if k == 0 {
		h = h + v
		i = i + v
		j = j + -1
		goto i
	}
	d = k
d:
	if d != 0 {
		goto j
	}
	return 1
a:
	return base.B2i32(e < 1)
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto d
b:
	return l
c:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	E = Fn10004(m, D)
	a = m.M
	l = E
	goto b
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn10042(m, l0, l1)
	a = m.M
	return C
f:
	p = 3
	g = b & p
	q = f & p
	if !(uint32(g) <= uint32(q)) {
		e = -1
		goto a
	}
	if !(uint32(q) <= uint32(g)) {
		e = 1
		goto a
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(f)>>(uint(r)%32))) * (1 - g)
	if t != 0 {
		e = t
		goto a
	}
	c = s
	goto g
j:
	if b&2 != 0 {
		goto k
	}
	w = d
l:
	e = w
	goto a
k:
	w = 0 - d
	goto l
}
func Fn10100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn10239(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G29
	if o != y {
		goto e
	}
	z = Fn10240(m, l0, l1)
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
	E = Fn10203(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G28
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
func Fn10367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10463(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn10464(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	if i != v {
		goto g
	}
	w = Fn10463(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn10465(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn10466(m, l0, B, b+12)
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
	Fn10467(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn10616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10724(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn10725(m, l0, h, s, b+12)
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
	w = Fn10724(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn10726(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn10727(m, l0, B, b+12)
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
	Fn10728(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn10844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn10900(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G29
	if o != y {
		goto e
	}
	z = Fn10901(m, l0, l1)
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
	E = Fn10856(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G28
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
func Fn11024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11035(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn11036(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32])))
	if i != v {
		goto g
	}
	w = Fn11035(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn11037(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn11038(m, l0, B, b+12)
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
	Fn11039(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn11128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, n, o, y, b, f, p, g, q, r, s, t, c, u, h, i int32
	var j, z, A, k, v, B, C, D, E, l, F, G, d, w, e int32
	x = m.G5
	if l0 == x {
		goto c
	}
	n = 1
	if l0 == l1 {
		l = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = m.G28
	if o != y {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto f
	}
	c = int32(uint32(b) >> 3)
g:
	if c == 0 {
		l = n
		goto b
	}
	if c == 1 {
		goto h
	}
	u = c<<2 + 8
	h = l0 + u
	i = l1 + u
	j = c
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	k = z - A
	if uint32(j) < 2 {
		d = k
		goto d
	}
	v = -4
	if k == 0 {
		h = h + v
		i = i + v
		j = j + -1
		goto i
	}
	d = k
d:
	if d != 0 {
		goto j
	}
	return 1
a:
	return base.B2i32(e < 1)
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto d
b:
	return l
c:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	E = Fn11116(m, D)
	a = m.M
	l = E
	goto b
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn11138(m, l0, l1)
	a = m.M
	return C
f:
	p = 3
	g = b & p
	q = f & p
	if !(uint32(g) <= uint32(q)) {
		e = -1
		goto a
	}
	if !(uint32(q) <= uint32(g)) {
		e = 1
		goto a
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(f)>>(uint(r)%32))) * (1 - g)
	if t != 0 {
		e = t
		goto a
	}
	c = s
	goto g
j:
	if b&2 != 0 {
		goto k
	}
	w = d
l:
	e = w
	goto a
k:
	w = 0 - d
	goto l
}
func Fn11130(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G29
	if o != y {
		goto e
	}
	z = Fn11139(m, l0, l1)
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
	E = Fn11116(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G28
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
func Fn11263(m *base.Module) int32 {
	a := m.M
	var r, b, i, c, e, s, t, u, v, w, j, d, x, y, z, A int32
	var B, C, k, l, n, g, o, h, p, q, f int32
	r = m.G0
	b = r - 16
	m.G0 = b
	i = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		f = i
		goto a
	}
	e = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	j = Fn11279(m, b+4, b+8, u, v, w, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))) = j
	if j == 0 {
		goto b
	}
	d = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	k = Fn11279(m, b, b+8, A, B, C, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))) = k
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		f = 0
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	g = 0
	if n == g {
		q = g
		goto c
	}
	f = g
a:
	m.G0 = b + 16
	return f
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = q
	goto a
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		f = i
		goto a
	}
	h = -1
	p = o + h
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		f = h
		goto a
	}
	q = h
	goto c
}
func Fn11280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	g = m.Env.PyObject_VisitManagedDict(m, l0, l1, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto d
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto e
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto f
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto h
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto i
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u == 0 {
		goto j
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
j:
	b = 0
a:
	return b
}
func Fn11368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11377(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn11378(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	if i != v {
		goto g
	}
	w = Fn11377(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn11379(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn11380(m, l0, B, b+12)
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
	Fn11381(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn11467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	g = m.Env.PyObject_VisitManagedDict(m, l0, l1, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto d
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto e
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto f
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto h
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto i
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u == 0 {
		goto j
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
j:
	b = 0
a:
	return b
}
func Fn11497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn11648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11657(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn11658(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45])))
	if i != v {
		goto g
	}
	w = Fn11657(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn11659(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn11660(m, l0, B, b+12)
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
	Fn11661(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn11755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	g = m.Env.PyObject_VisitManagedDict(m, l0, l1, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto d
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto e
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto f
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto h
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto i
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u == 0 {
		goto j
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
j:
	b = 0
a:
	return b
}
func Fn11826(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G29
	if o != y {
		goto e
	}
	z = Fn11829(m, l0, l1)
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
	E = Fn11800(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G28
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
func Fn11833(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G29
	if o != y {
		goto e
	}
	z = Fn11840(m, l0, l1)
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
	E = Fn11800(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G28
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
func Fn11853(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G28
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
	E = Fn11800(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn11845(m, l0, l1)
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
func Fn11854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, n, o, y, z, A, b, f, p, g, q, r, s, t, c, u int32
	var h, i, j, B, C, k, v, D, E, l, F, G, d, w, e int32
	x = m.G5
	if l1 == x {
		goto d
	}
	n = 1
	if l0 == l1 {
		l = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G29
	if o != y {
		goto e
	}
	z = Fn11802(m, l0, l1)
	a = m.M
	return z
a:
	return int32(uint32(e^-1) >> 31)
c:
	if d != 0 {
		goto f
	}
	return 1
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto c
b:
	return l
d:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	E = Fn11800(m, D)
	a = m.M
	l = E
	goto b
e:
	A = m.G28
	if o != A {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto h
	}
	c = int32(uint32(b) >> 3)
i:
	if c == 0 {
		l = n
		goto b
	}
	if c == 1 {
		goto g
	}
	u = c<<2 + 8
	h = l0 + u
	i = l1 + u
	j = c
j:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	k = B - C
	if uint32(j) < 2 {
		d = k
		goto c
	}
	v = -4
	if k == 0 {
		h = h + v
		i = i + v
		j = j + -1
		goto j
	}
	d = k
	goto c
h:
	p = 3
	g = b & p
	q = f & p
	if !(uint32(g) <= uint32(q)) {
		e = -1
		goto a
	}
	if !(uint32(q) <= uint32(g)) {
		e = 1
		goto a
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(f)>>(uint(r)%32))) * (1 - g)
	if t != 0 {
		e = t
		goto a
	}
	c = s
	goto i
f:
	if b&2 != 0 {
		goto k
	}
	w = d
l:
	e = w
	goto a
k:
	w = 0 - d
	goto l
}
func Fn11993(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G28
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
	return int32(uint32(e) >> 31)
a:
	return f
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto d
c:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	E = Fn11800(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G29
	if o != B {
		goto c
	}
	C = Fn11932(m, l0, l1)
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
func Fn12035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn12045(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn12046(m, l0, h, s, b+12)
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
	w = Fn12045(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn12047(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn12048(m, l0, B, b+12)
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
	Fn12049(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn12091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	g = m.Env.PyObject_VisitManagedDict(m, l0, l1, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto d
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto e
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto f
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto h
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto i
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u == 0 {
		goto j
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
j:
	b = 0
a:
	return b
}
func Fn12118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
}
func Fn12196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn12214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	g = m.Env.PyObject_VisitManagedDict(m, l0, l1, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto d
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto e
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto f
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto h
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto i
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u == 0 {
		goto j
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
j:
	b = 0
a:
	return b
}
func Fn12243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, d, v, w, e, i, j, f, k, g, x, l, y, n, o int32
	var p, h, q, z, r, s, A, B, C, D, t, c int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = -1
	v = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if w < 0 {
		goto b
	}
	e = l4 << 2
	i = l1 + e
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	f = i + 4
	k = j
	g = l3 + e
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, x, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
f:
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = f + n
		k = o
		g = g + n
		goto e
	}
d:
	p = m.Env.PyDict_Size(m, l2)
	a = m.M
	if p < 1 {
		goto g
	}
	if l4 != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	c = -1
	goto a
g:
	if p != -1 {
		c = 0
		goto a
	}
	goto b
h:
	h = l1
	q = e
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(z)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	A = m.G1
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+104738, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	t = q + -4
	if t != 0 {
		h = h + 4
		q = t
		goto i
	}
	goto c
	goto c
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn12279(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn12280(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	if i != v {
		goto g
	}
	w = Fn12279(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn12281(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn12282(m, l0, B, b+12)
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
	Fn12283(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn12327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	g = m.Env.PyObject_VisitManagedDict(m, l0, l1, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto d
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto e
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto f
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto h
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto i
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u == 0 {
		goto j
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
j:
	b = 0
a:
	return b
}
func Fn12376(m *base.Module) int32 {
	a := m.M
	var s, b, i, c, d, t, u, v, w, x, j, k, f, y, z, A int32
	var B, l, n, o, g, p, h, q, r, e int32
	s = m.G0
	b = s - 16
	m.G0 = b
	i = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		e = i
		goto a
	}
	d = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	j = Fn12388(m, b+8, b+12, v, w, x, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = j
	if j == 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	f = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	l = Fn12388(m, b+4, b+12, z, A, B, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))) = l
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		e = 0
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	g = 0
	if o == g {
		r = g
		goto c
	}
	e = g
a:
	m.G0 = b + 16
	return e
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = r
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		e = i
		goto a
	}
	h = -1
	q = p + h
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		e = h
		goto a
	}
	r = h
	goto c
}
func Fn12391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn12403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	g = m.Env.PyObject_VisitManagedDict(m, l0, l1, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto d
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto e
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto f
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto h
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto i
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u == 0 {
		goto j
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
j:
	b = 0
a:
	return b
}
func Fn12433(m *base.Module, l0 int32) {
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
	r = m.G12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+96148, c)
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
	v = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+37950)
	a = m.M
	goto a
}
func Fn12435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, t, u, g, h, d, e, v, i, j, k, l, f, w, x int32
	var n, o, p, y, z, A, q, r, B, C, D, c int32
	_, _ = A, D
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if u&16 == 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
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
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	n = m.Env.PyObject_RichCompareBool(m, x, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 85042
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, p+104738, b+16)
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 85042
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, r+17749, b)
	a = m.M
	c = -1
	goto a
g:
	q = f + 4
	if q != l2 {
		f = q
		goto f
	}
	c = l
	goto a
}
func Fn12452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, s, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, s, l0, c)
			}
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
			}
			if l1 == 1 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				g = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
				}
				if l1 == 2 {
				} else {
					h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					i = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < i {
					} else {
						*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
					}
					if l1 == 3 {
					} else {
						j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						k = *(*int32)(unsafe.Add(a, uint32(j)))
						if 1073741823 < k {
						} else {
							*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
						}
						if l1 == 4 {
						} else {
							l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
							n = *(*int32)(unsafe.Add(a, uint32(l)))
							if 1073741823 < n {
							} else {
								*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
							}
							if l1 == 5 {
							} else {
								o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								p = *(*int32)(unsafe.Add(a, uint32(o)))
								if 1073741823 < p {
								} else {
									*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
								}
								if l1 == 6 {
								} else {
									q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
									r = *(*int32)(unsafe.Add(a, uint32(q)))
									if 1073741823 < r {
									} else {
										*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn12460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn12470(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn12471(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58])))
	if i != v {
		goto g
	}
	w = Fn12470(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn12472(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn12473(m, l0, B, b+12)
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
	Fn12474(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn12523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	g = m.Env.PyObject_VisitManagedDict(m, l0, l1, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto d
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto e
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto f
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto h
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto i
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u == 0 {
		goto j
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
j:
	b = 0
a:
	return b
}
func Fn12605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7409
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21910, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 13092
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+104347, b+16)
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
	h = p + 13160
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn12616(m *base.Module, l0 int32) int32 {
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
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+46668)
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
	t = Fn12617(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	if i != v {
		goto g
	}
	w = Fn12616(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn12618(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn12619(m, l0, B, b+12)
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
	Fn12620(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn12668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	g = m.Env.PyObject_VisitManagedDict(m, l0, l1, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto d
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto e
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
		goto f
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto h
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto i
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u == 0 {
		goto j
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
j:
	b = 0
a:
	return b
}
