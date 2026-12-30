//go:build !arm64 && !amd64

package p166

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p165"
	"unsafe"
)

func Fn248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn306(m *base.Module, l0 int32) {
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
	r = m.G15
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+94311, c)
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
	v = m.G15
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+37251)
	a = m.M
	goto a
}
func Fn321(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(c) {
		b = m.Env.X_PyLong_Copy(m, l0)
		a = m.M
		if b != 0 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = f & -4
			return b
		}
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = m.Env.PyLong_FromSize_t(m, d)
	a = m.M
	return e
}
func Fn363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn372(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn373(m, l0, h, s, b+12)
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
	w = Fn372(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn374(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn375(m, l0, B, b+12)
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
	Fn376(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn373(m, l0, g, l1, l2)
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
	x = Fn374(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn375(m, l0, l1, l2)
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
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn647(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn648(m, l0, h, s, b+12)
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
	w = Fn647(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn649(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn650(m, l0, B, b+12)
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
	Fn651(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn648(m, l0, g, l1, l2)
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
	x = Fn649(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn650(m, l0, l1, l2)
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
func Fn765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn911(m *base.Module, l0 int32) {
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
	r = m.G15
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+94311, c)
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
	v = m.G15
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+37251)
	a = m.M
	goto a
}
func Fn916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn972(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn973(m, l0, h, s, b+12)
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
	w = Fn972(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn974(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn975(m, l0, B, b+12)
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
	Fn976(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn973(m, l0, g, l1, l2)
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
	x = Fn974(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn975(m, l0, l1, l2)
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
func Fn1101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn1191(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn1315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1330(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn1331(m, l0, h, s, b+12)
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
	w = Fn1330(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn1332(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn1333(m, l0, B, b+12)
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
	Fn1334(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn1337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn1331(m, l0, g, l1, l2)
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
	x = Fn1332(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn1333(m, l0, l1, l2)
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
func Fn1524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn1557(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn1545(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn1558(m, l0, l1)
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
func Fn1565(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn1545(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn1566(m, l0, l1)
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
func Fn1598(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G22
	if o != y {
		goto e
	}
	z = Fn1601(m, l0, l1)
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
	E = Fn1545(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G25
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
func Fn1721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1732(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn1733(m, l0, h, s, b+12)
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
	w = Fn1732(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn1734(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn1735(m, l0, B, b+12)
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
	Fn1736(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn1739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn1733(m, l0, g, l1, l2)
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
	x = Fn1734(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn1735(m, l0, l1, l2)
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
func Fn1810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn1908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn1917(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn1918(m, l0, h, s, b+12)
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
	w = Fn1917(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn1919(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn1920(m, l0, B, b+12)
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
	Fn1921(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn1924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn1918(m, l0, g, l1, l2)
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
	x = Fn1919(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn1920(m, l0, l1, l2)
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
func Fn2053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn2055(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn2057(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn2056(m, l0, l1)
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
func Fn2179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2188(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn2189(m, l0, h, s, b+12)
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
	w = Fn2188(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn2190(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn2191(m, l0, B, b+12)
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
	Fn2192(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn2195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn2189(m, l0, g, l1, l2)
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
	x = Fn2190(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2191(m, l0, l1, l2)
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
func Fn2304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn2315(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn2317(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn2316(m, l0, l1)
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
func Fn2354(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn2317(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn2338(m, l0, l1)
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
func Fn2434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2443(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn2444(m, l0, h, s, b+12)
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
	w = Fn2443(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn2445(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn2446(m, l0, B, b+12)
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
	Fn2447(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn2450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn2444(m, l0, g, l1, l2)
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
	x = Fn2445(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2446(m, l0, l1, l2)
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
func Fn2526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2535(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn2536(m, l0, h, s, b+12)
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
	w = Fn2535(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn2537(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn2538(m, l0, B, b+12)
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
	Fn2539(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn2542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn2536(m, l0, g, l1, l2)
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
	x = Fn2537(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2538(m, l0, l1, l2)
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
func Fn2642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn2750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn2759(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn2760(m, l0, h, s, b+12)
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
	w = Fn2759(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn2761(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn2762(m, l0, B, b+12)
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
	Fn2763(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn2766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn2760(m, l0, g, l1, l2)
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
	x = Fn2761(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn2762(m, l0, l1, l2)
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
func Fn2839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn3055(m *base.Module, l0 int32) {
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
	r = m.G15
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+94311, c)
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
	v = m.G15
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+37251)
	a = m.M
	goto a
}
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3153(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
	w = m.G5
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
	Fn3161(m, n+78993, 419, n+811)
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
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3178(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn3179(m, l0, h, s, b+12)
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
	w = Fn3178(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn3180(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn3181(m, l0, B, b+12)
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
	Fn3182(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn3185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn3179(m, l0, g, l1, l2)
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
	x = Fn3180(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn3181(m, l0, l1, l2)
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
func Fn3272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn3355(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G22
	if o != y {
		goto e
	}
	z = Fn3356(m, l0, l1)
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
	E = Fn3284(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G25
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
func Fn3384(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn3284(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn3332(m, l0, l1)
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
func Fn3395(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G22
	if o != y {
		goto e
	}
	z = Fn3331(m, l0, l1)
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
	E = Fn3284(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G25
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
func Fn3452(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn3512(m *base.Module, l0 int32) {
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
	r = m.G15
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+94311, c)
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
	v = m.G15
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+37251)
	a = m.M
	goto a
}
func Fn3585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn3705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3714(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn3715(m, l0, h, s, b+12)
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
	w = Fn3714(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn3716(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn3717(m, l0, B, b+12)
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
	Fn3718(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn3721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn3715(m, l0, g, l1, l2)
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
	x = Fn3716(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn3717(m, l0, l1, l2)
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
func Fn3790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn3833(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G22
	if o != y {
		goto e
	}
	z = Fn3836(m, l0, l1)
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
	E = Fn3792(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G25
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
func Fn3834(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G22
	if o != y {
		goto e
	}
	z = Fn3837(m, l0, l1)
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
	E = Fn3792(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G25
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
func Fn3835(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G22
	if o != y {
		goto e
	}
	z = Fn3839(m, l0, l1)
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
	E = Fn3792(m, D)
	a = m.M
	l = E
	goto b
e:
	A = m.G25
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
func Fn3855(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn3792(m, D)
	a = m.M
	l = E
	goto b
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn3858(m, l0, l1)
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
func Fn3939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn3995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn4031(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn4016(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn4033(m, l0, l1)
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
func Fn4064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn4133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn4227(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn4176(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn4228(m, l0, l1)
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
func Fn4283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4295(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn4296(m, l0, h, s, b+12)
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
	w = Fn4295(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn4297(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn4298(m, l0, B, b+12)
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
	Fn4299(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn4302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn4296(m, l0, g, l1, l2)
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
	x = Fn4297(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn4298(m, l0, l1, l2)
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
func Fn4361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn4449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4458(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn4459(m, l0, h, s, b+12)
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
	w = Fn4458(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn4460(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn4461(m, l0, B, b+12)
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
	Fn4462(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn4465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn4459(m, l0, g, l1, l2)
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
	x = Fn4460(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn4461(m, l0, l1, l2)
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
func Fn4571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn4725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4734(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn4735(m, l0, h, s, b+12)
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
	w = Fn4734(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn4736(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn4737(m, l0, B, b+12)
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
	Fn4738(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn4741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn4735(m, l0, g, l1, l2)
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
	x = Fn4736(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn4737(m, l0, l1, l2)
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
func Fn4809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn4846(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4857(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, q, d, g, r, s, h, t, e, i, u, v, j, w, f, k int32
	var x, y, l, c, z, n, A, B, o, p int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	h = s
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		j = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	w = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		l = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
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
	Fn4827(m, b)
	a = m.M
	o = 0
	Fn4827(m, o)
	a = m.M
	p = m.G1
	Fn4841(m, p+79033, 613, p+890)
	a = m.M
	return o
}
func Fn4859(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32])))
	w = m.G24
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
	Fn4841(m, n+79033, 841, n+890)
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
func Fn4866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn4924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn4946(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G22
	if o != y {
		goto e
	}
	z = Fn4947(m, l0, l1)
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
	E = Fn4930(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G25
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
func Fn4950(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn4930(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn4957(m, l0, l1)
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
func Fn5036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 78734
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, w+102849, b)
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
func Fn5075(m *base.Module, l0 int32) {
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
	r = m.G15
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+94311, c)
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
	v = m.G15
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+37251)
	a = m.M
	goto a
}
func Fn5103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn5253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn5442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn5567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn5695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn5794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn5919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn6085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn6165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn6325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn6407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn6566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn6709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn6865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn6970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn7020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn7169(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn7160(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn7175(m, l0, l1)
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
func Fn7210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn7325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn7472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn7744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn7955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn8116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn8469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn8622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn8913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn9000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn9071(m *base.Module, l0 int32) {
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
	r = m.G15
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+94311, c)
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
	v = m.G15
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+37251)
	a = m.M
	goto a
}
func Fn9138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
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
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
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
func Fn9298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9309(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn9310(m, l0, h, s, b+12)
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
	w = Fn9309(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn9311(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn9312(m, l0, B, b+12)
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
	Fn9313(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn9553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9562(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn9563(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	if i != v {
		goto g
	}
	w = Fn9562(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn9564(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn9565(m, l0, B, b+12)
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
	Fn9566(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn9647(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn9634(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn9650(m, l0, l1)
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
func Fn9668(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn9634(m, D)
	a = m.M
	l = E
	goto b
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn9672(m, l0, l1)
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
func Fn9730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn9869(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G22
	if o != y {
		goto e
	}
	z = Fn9870(m, l0, l1)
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
	E = Fn9833(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G25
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
func Fn9997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10093(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn10094(m, l0, h, s, b+12)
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
	w = Fn10093(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn10095(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn10096(m, l0, B, b+12)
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
	Fn10097(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn10245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10353(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn10354(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[36])))
	if i != v {
		goto g
	}
	w = Fn10353(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn10355(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn10356(m, l0, B, b+12)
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
	Fn10357(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn10528(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G22
	if o != y {
		goto e
	}
	z = Fn10529(m, l0, l1)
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
	E = Fn10484(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G25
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
func Fn10652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10663(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn10664(m, l0, h, s, b+12)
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
	w = Fn10663(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn10665(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn10666(m, l0, B, b+12)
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
	Fn10667(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn10755(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn10743(m, D)
	a = m.M
	l = E
	goto b
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn10765(m, l0, l1)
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
func Fn10757(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G22
	if o != y {
		goto e
	}
	z = Fn10766(m, l0, l1)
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
	E = Fn10743(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G25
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
func Fn10907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn10995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11004(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn11005(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
	if i != v {
		goto g
	}
	w = Fn11004(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn11006(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn11007(m, l0, B, b+12)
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
	Fn11008(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn11274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11283(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn11284(m, l0, h, s, b+12)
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
	w = Fn11283(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn11285(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn11286(m, l0, B, b+12)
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
	Fn11287(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn11451(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G22
	if o != y {
		goto e
	}
	z = Fn11454(m, l0, l1)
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
	E = Fn11425(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G25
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
func Fn11458(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G22
	if o != y {
		goto e
	}
	z = Fn11465(m, l0, l1)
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
	E = Fn11425(m, D)
	a = m.M
	f = E
	goto a
e:
	A = m.G25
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
func Fn11478(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn11425(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn11470(m, l0, l1)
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
func Fn11618(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.G25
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
	E = Fn11425(m, D)
	a = m.M
	f = E
	goto a
e:
	B = m.G22
	if o != B {
		goto c
	}
	C = Fn11557(m, l0, l1)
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
func Fn11660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11670(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn11671(m, l0, h, s, b+12)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	if i != v {
		goto g
	}
	w = Fn11670(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn11672(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn11673(m, l0, B, b+12)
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
	Fn11674(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn11820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn11903(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn11904(m, l0, h, s, b+12)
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
	w = Fn11903(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn11905(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn11906(m, l0, B, b+12)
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
	Fn11907(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn11999(m *base.Module) int32 {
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
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	j = Fn12011(m, b+8, b+12, v, w, x, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))) = j
	if j == 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	f = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	l = Fn12011(m, b+4, b+12, z, A, B, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51]))) = l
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
func Fn12014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn12056(m *base.Module, l0 int32) {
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
	r = m.G15
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, q+94311, c)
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
	v = m.G15
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+37251)
	a = m.M
	goto a
}
func Fn12058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 83425
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, p+102849, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 83425
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, r+17427, b)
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
func Fn12075(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn12093(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn12094(m, l0, h, s, b+12)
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
	w = Fn12093(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn12095(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn12096(m, l0, B, b+12)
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
	Fn12097(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
func Fn12227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = l + 7178
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	s = m.G1
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+21582, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 12770
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, j+102458, b+16)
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
	h = p + 12838
	goto d
f:
	B = m.T0[o].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	f = B
	goto b
}
func Fn12238(m *base.Module, l0 int32) int32 {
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
	q = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+45484)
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
	t = Fn12239(m, l0, h, s, b+12)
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
	w = Fn12238(m, c)
	a = m.M
	g = w
h:
	if g != 0 {
		goto i
	}
	z = Fn12240(m, l0, b+12)
	a = m.M
	d = z
	goto b
f:
	B = m.G5
	C = Fn12241(m, l0, B, b+12)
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
	Fn12242(m, d, k, 1)
	a = m.M
	e = j
	goto a
}
