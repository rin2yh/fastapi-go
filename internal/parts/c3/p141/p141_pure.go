//go:build !arm64 && !amd64

package p141

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140"
	"unsafe"
)

func Fn237(m *base.Module) int32 {
	a := m.M
	var o, b, e, p, f, g, q, h, c, r, s, t, u, v, i, d int32
	var w, x, y, j, k, z, l, n int32
	var A int64
	o = m.G0
	b = o - 32
	m.G0 = b
	e = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	h = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))) = h
	if h == 0 {
		goto a
	}
	c = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	i = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	A = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = A
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	j = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16]))) = l
	if l != 0 {
		n = 0
		goto b
	}
a:
	n = -1
b:
	m.G0 = b + 32
	return n
}
func Fn273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	B = m.G13
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+89339, b)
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
func Fn372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	B = m.G13
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+89339, b)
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
func Fn1236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn1256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn1535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn1603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn1709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn1858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	B = m.G13
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+89339, b)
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
func Fn2063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn2072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn2152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn2244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn2297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn2531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn2658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn2780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn2815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn3020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn3130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn3200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn3360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn3386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn3506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn3594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn3800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn3834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn3923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn3946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn4102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn4182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn4196(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn4230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn4325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn4360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	B = m.G13
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+89339, b)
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
func Fn4429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn4450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn4491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	B = m.G13
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+89339, b)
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
func Fn4557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn4566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn4679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn4742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn4956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn5027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn5343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn5497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn5649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn5797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn5979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn6095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn6130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn6210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn6246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn6359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn6500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn6709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn6756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6829(m *base.Module) int32 {
	a := m.M
	var s, b, i, c, d, t, u, v, w, x, j, k, f, y, z, A int32
	var B, l, n, o, g, p, h, q, r, e int32
	var C int64
	s = m.G0
	b = s - 32
	m.G0 = b
	i = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		e = i
		goto a
	}
	d = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	C = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(C, int64(32))
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	j = Fn6836(m, b+16, b+20, v, w, x, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))) = j
	if j == 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	f = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	l = Fn6836(m, b+12, b+20, z, A, B, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = l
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
	m.G0 = b + 32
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
func Fn6840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn6846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn6847(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6848(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6848(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn6849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn6966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn7096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn7097(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7098(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7098(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn7099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn7244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn7245(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7246(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7246(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn7247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn7373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn7374(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7375(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7375(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn7376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, u, g, v, d, j, k, w, x, y, l, c, b, n, o, h int32
	var z, p, q, r, s, e, f, t int32
	i = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = m.Env.X_PyDict_GetItem_KnownHash(m, u, g, v)
	a = m.M
	if d == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	c = d
b:
	b = m.Env.PySequence_List(m, c)
	a = m.M
	if b != 0 {
		goto g
	}
	e = c
	f = 0
a:
	Fn7327(m, e)
	a = m.M
	Fn7327(m, f)
	a = m.M
	t = m.G1
	Fn7350(m, t+17171, 480, t+2462)
	a = m.M
	return 0
c:
	s = 0
	e = s
	f = s
	goto a
f:
	k = m.Env.PyErr_Occurred(m)
	a = m.M
	if k == 0 {
		goto h
	}
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_GivenExceptionMatches(m, k, x)
	a = m.M
	if y == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h:
	l = Fn7352(m, g)
	a = m.M
	if l == 0 {
		goto c
	}
	c = l
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	h = 0
	z = m.Env.PyList_Sort(m, b)
	a = m.M
	if z < h {
		e = h
		f = b
		goto a
	}
	p = m.Env.PyList_AsTuple(m, b)
	a = m.M
	if p == 0 {
		e = h
		f = b
		goto a
	}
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
	return p
}
func Fn7516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn7518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn7596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn7597(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7598(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7598(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn7599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7757(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, k, z, l, n, o, d, p, q, f, A, r, g, s int32
	var t, c, e, u, v, h, w, B, i, j int32
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	k = 0
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z != 0 {
		goto g
	}
	l = k
h:
	c = k
	e = l
a:
	if e == 1 {
		j = c
		goto b
	}
	if e != -1 {
		goto i
	}
	return 0
b:
	return j
i:
	h = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if c != 0 {
		i = c
		goto c
	}
	if h == 0 {
		i = c
		goto c
	}
	w = 0
	B = m.Env.PyImport_ImportModuleLevelObject(m, l0, y, h, w, w)
	a = m.M
	i = B
c:
	Fn7749(m, h)
	a = m.M
	j = i
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto j
	}
	return 0
f:
	n = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch n + 2 {
	case 0:
		goto d
	case 1:
		j = b
		goto b
	default:
	}
	o = 0
	d = m.Env.PyUnicode_Substring(m, l0, o, n)
	a = m.M
	if d == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	f = m.Env.PyImport_GetModule(m, d)
	a = m.M
	if f != 0 {
		g = 1
		goto k
	}
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto l
	}
	r = 0
m:
	g = r
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		c = f
		e = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		c = f
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = f
	e = g
	goto a
g:
	l = -1
	goto h
l:
	r = -1
	goto m
j:
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn7771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn7789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn7812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn7813(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7814(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7814(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn7815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn7986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn7987(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7988(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7988(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn7989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn8221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn8222(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8223(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8223(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn8224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn8322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn8362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn8363(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8364(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8364(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn8365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn8472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn8473(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8474(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8474(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn8475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn8580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn8656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn8657(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8658(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8658(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn8659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn8872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn8931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn8932(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8933(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8933(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn8934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn9136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn9137(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9138(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9138(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn9139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn9232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn9305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn9306(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9307(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9307(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn9308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn9492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn9592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn9593(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9594(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9594(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn9595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn9897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn9927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn9928(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9929(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9929(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn9930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10031(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, k, z, l, n, o, d, p, q, f, A, r, g, s int32
	var t, c, e, u, v, h, w, B, i, j int32
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	k = 0
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z != 0 {
		goto g
	}
	l = k
h:
	c = k
	e = l
a:
	if e == 1 {
		j = c
		goto b
	}
	if e != -1 {
		goto i
	}
	return 0
b:
	return j
i:
	h = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if c != 0 {
		i = c
		goto c
	}
	if h == 0 {
		i = c
		goto c
	}
	w = 0
	B = m.Env.PyImport_ImportModuleLevelObject(m, l0, y, h, w, w)
	a = m.M
	i = B
c:
	Fn10024(m, h)
	a = m.M
	j = i
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto j
	}
	return 0
f:
	n = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch n + 2 {
	case 0:
		goto d
	case 1:
		j = b
		goto b
	default:
	}
	o = 0
	d = m.Env.PyUnicode_Substring(m, l0, o, n)
	a = m.M
	if d == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	f = m.Env.PyImport_GetModule(m, d)
	a = m.M
	if f != 0 {
		g = 1
		goto k
	}
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto l
	}
	r = 0
m:
	g = r
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		c = f
		e = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		c = f
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = f
	e = g
	goto a
g:
	l = -1
	goto h
l:
	r = -1
	goto m
j:
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn10050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn10051(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10052(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10052(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn10053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10099(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, k, z, l, n, o, d, p, q, f, A, r, g, s int32
	var t, c, e, u, v, h, w, B, i, j int32
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[32])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	k = 0
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z != 0 {
		goto g
	}
	l = k
h:
	c = k
	e = l
a:
	if e == 1 {
		j = c
		goto b
	}
	if e != -1 {
		goto i
	}
	return 0
b:
	return j
i:
	h = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if c != 0 {
		i = c
		goto c
	}
	if h == 0 {
		i = c
		goto c
	}
	w = 0
	B = m.Env.PyImport_ImportModuleLevelObject(m, l0, y, h, w, w)
	a = m.M
	i = B
c:
	Fn10090(m, h)
	a = m.M
	j = i
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto j
	}
	return 0
f:
	n = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch n + 2 {
	case 0:
		goto d
	case 1:
		j = b
		goto b
	default:
	}
	o = 0
	d = m.Env.PyUnicode_Substring(m, l0, o, n)
	a = m.M
	if d == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	f = m.Env.PyImport_GetModule(m, d)
	a = m.M
	if f != 0 {
		g = 1
		goto k
	}
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto l
	}
	r = 0
m:
	g = r
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		c = f
		e = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		c = f
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = f
	e = g
	goto a
g:
	l = -1
	goto h
l:
	r = -1
	goto m
j:
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn10131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn10162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn10163(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10164(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10164(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn10165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn10232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn10238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn10239(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10240(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10240(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn10241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn10321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn10357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn10358(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10359(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10359(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn10360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 6294
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G13
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+18618, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 6312
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G13
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+88948, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 10930
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn10465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, o, p, f, g, q, h, x, i, r, y, s, j, t int32
	var k, l, u, v, n, w, z, a int32
	if l1 == 0 {
		goto b
	}
	c = 1
	if l0 == l1 {
		a = c
		goto a
	}
	if l0 == l2 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if d != 0 {
		goto c
	}
	e = l0
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if o != l1 {
		e = o
		goto d
	}
	a = c
a:
	return a
b:
	s = 1
	if l0 == l2 {
		a = s
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if 1 <= t {
		goto g
	}
	return 0
e:
	x = m.G18
	if l1 == x {
		a = c
		goto a
	}
	i = l0
h:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)+128))
	if r != l2 {
		i = r
		goto h
	}
	a = c
	goto a
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if !(1 <= p) {
		return 0
	}
	f = d + 16
	g = p + -1
j:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	h = base.B2i32(q == l1) | base.B2i32(q == l2)
	if h != 0 {
		a = h
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g + -1
		goto j
	}
	a = h
	goto a
i:
	y = m.G18
	return base.B2i32(l2 == y)
f:
	n = l0
k:
	if n == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)+128))
	if w != l2 {
		n = w
		goto k
	}
	a = s
	goto a
g:
	k = j + 16
	l = t + -1
m:
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = base.B2i32(u == l2)
	if u == l2 {
		a = v
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto m
	}
	a = v
	goto a
l:
	z = m.G18
	a = base.B2i32(l2 == z)
	goto a
}
func Fn10501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn10502(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10503(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+6270, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10503(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
