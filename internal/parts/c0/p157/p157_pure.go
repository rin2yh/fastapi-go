//go:build !arm64 && !amd64

package p157

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156"
	"unsafe"
)

func Fn244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn292(m *base.Module) int32 {
	a := m.M
	var r, b, i, c, d, s, t, u, v, w, x, j, e, y, z, A int32
	var B, C, D, k, l, n, g, o, h, p, q, f int32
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
	d = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	j = Fn306(m, b+4, b+8, v, w, x, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = j
	if j == 0 {
		goto b
	}
	e = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	k = Fn306(m, b, b+8, B, C, D, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = k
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
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, d, l, n, o, b, p, q, c, e, g, h, i, r, s int32
	var t, u, v, f int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G36
	if j != k {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&1 == 0 {
		goto c
	}
	l = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	return l
b:
	return f
a:
	u = m.G5
	v = m.Env.PyNumber_Power(m, l0, l1, u)
	a = m.M
	f = v
	goto b
c:
	if d&2 != 0 {
		goto a
	}
	if 15 < uint32(d) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = n
e:
	if b < 0 {
		goto f
	}
	if 30 < uint32(b) {
		goto g
	}
	p = m.Env.PyLong_FromLong(m, int32(1)<<(uint(b)%32))
	a = m.M
	return p
d:
	o = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = o
	goto e
f:
	if b != -1 {
		goto a
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i == 0 {
		goto a
	}
	r = m.G11
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_GivenExceptionMatches(m, i, s)
	a = m.M
	if t != 0 {
		goto h
	}
	return 0
g:
	if !(63 < uint32(b)) {
		q = m.Env.PyLong_FromUnsignedLongLong(m, int64(1)<<(uint(base.I64_extend_i32_u(b))%64))
		a = m.M
		return q
	}
	c = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if c == 0 {
		return 0
	}
	e = m.Env.PyNumber_Lshift(m, c, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		f = e
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return e
h:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn1232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1356(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	var u, v, w, x int64
	c = m.Env.PyList_New(m, int32(8))
	a = m.M
	if c == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(c)+12))
		u = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
		v = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
		w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
		x = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b))) = x
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < g {
		} else {
			*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
		}
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
		}
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < n {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
		}
		o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < p {
		} else {
			*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
		}
		q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < r {
		} else {
			*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
		}
		s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		t = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < t {
		} else {
			*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
		}
	}
	return c
}
func Fn1377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn1395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn1663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn1908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn2031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn2103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn2208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn2233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn2404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn2820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn2840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn3137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn3180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn3273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn3308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn3363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3429(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, l, n, d, o, p, q, r, s, t, u, v, e, w int32
	var x, y, z, A, B, C, c, D, f, E, F, g, h, i int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	l = m.G5
	n = m.Env.PyDict_SetItem(m, b, k, l)
	a = m.M
	if n < 0 {
		goto a
	}
	d = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	q = m.Env.PyDict_SetItem(m, b, o, p)
	a = m.M
	if q < 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	e = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	B = m.G30
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	D = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f {
		goto c
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(E))) = f + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	return c
b:
	i = m.G1
	Fn3437(m, i+103739, 311, i+1025)
	a = m.M
	return 0
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3431(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, h, v, w, x int32
	var y, z, A, B, d, i, j, k, l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	t = m.G5
	u = m.Env.PyDict_SetItem(m, b, s, t)
	a = m.M
	if u < 0 {
		goto b
	}
	h = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	A = m.G30
	B = m.Env.PyDict_SetItem(m, b, z, A)
	a = m.M
	if B < 0 {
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
	n = m.G1
	Fn3437(m, n+103739, 484, n+1025)
	a = m.M
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto a
	}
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
}
func Fn3446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn3468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn3562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn3582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn3602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn3750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn3840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn3899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn4024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn4182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn4438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn4639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn4805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn4839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn4926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn5054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn5212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn5373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn5419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn5526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn5635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, e, g, s, t, u, v, h, w, i, x, y, b, z int32
	var j, A, k, B, C, c, l, n, o, p, f int32
	_ = u
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if e != 0 {
		goto b
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 66589
	s = m.G15
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, g+76954, d)
	a = m.M
c:
	o = 0
d:
	Fn5460(m, o)
	a = m.M
	p = m.G1
	Fn5495(m, p+93503, 148, p+1056)
	a = m.M
	f = 0
a:
	m.G0 = d + 16
	return f
b:
	v = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if i == 0 {
		goto e
	}
	x = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	b = x
f:
	if b == 0 {
		goto c
	}
	z = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(A)+72))
	if k == 0 {
		goto g
	}
	B = m.T0[k].(func(*base.Module, int32, int32) int32)(m, b, j)
	a = m.M
	c = B
h:
	if c == 0 {
		o = b
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		f = c
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	goto a
e:
	y = m.Env.PyObject_GetAttr(m, e, h)
	a = m.M
	b = y
	goto f
g:
	C = m.Env.PyObject_GetAttr(m, b, j)
	a = m.M
	c = C
	goto h
}
func Fn5762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn5783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn5870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn5976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn6009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn6104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn6161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn6251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn6350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn6377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn6440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn6450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn6616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn6691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn6864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn6930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn7015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn7056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7112(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, p, d, q, r, s, t, f, g, h, i, u, v, j, b int32
	var k, l, n, w, x, y, z, A, B, e int32
	_ = B
	o = m.G0
	c = o - 16
	m.G0 = c
	p = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	if d != q {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if r != 0 {
		goto e
	}
	s = Fn6896(m, l0)
	a = m.M
	if s != 0 {
		goto a
	}
e:
	t = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[20])))
	if f == 0 {
		goto f
	}
	g = m.G1
	h = f + -1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = h
	i = *(*int32)(unsafe.Add(a, uint32(g+948980+h<<2+2812)))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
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
	B = m.Env.PyErr_Format(m, A, y+30232, c)
	a = m.M
	goto a
}
func Fn7215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn7238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn7288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn7403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn7445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	b = 0
a:
	return b
}
func Fn7470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn7585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn7637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn7770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn7852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn7988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn8159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, e, g, s, t, u, v, h, w, i, x, y, b, z int32
	var j, A, k, B, C, c, l, n, o, p, f int32
	_ = u
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if e != 0 {
		goto b
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 66589
	s = m.G15
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, g+76954, d)
	a = m.M
c:
	o = 0
d:
	Fn7923(m, o)
	a = m.M
	p = m.G1
	Fn7957(m, p+115011, 305, p+1478)
	a = m.M
	f = 0
a:
	m.G0 = d + 16
	return f
b:
	v = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if i == 0 {
		goto e
	}
	x = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	b = x
f:
	if b == 0 {
		goto c
	}
	z = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[23])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(A)+72))
	if k == 0 {
		goto g
	}
	B = m.T0[k].(func(*base.Module, int32, int32) int32)(m, b, j)
	a = m.M
	c = B
h:
	if c == 0 {
		o = b
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		f = c
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	goto a
e:
	y = m.Env.PyObject_GetAttr(m, e, h)
	a = m.M
	b = y
	goto f
g:
	C = m.Env.PyObject_GetAttr(m, b, j)
	a = m.M
	c = C
	goto h
}
func Fn8203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn8226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn8359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn8381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn8513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn8534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn8634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn8653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn8857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn8966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn8971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn9075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn9145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn9175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn9494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn9583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn9605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn9780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn9861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn9942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn10028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn10051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn10134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn10315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn10378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn10466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn10487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn10645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn10666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn10801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn10806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn11121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn11126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn11310(m *base.Module) int32 {
	a := m.M
	var n, b, f, o, g, d, p, q, h, c, r, s, t, i, e, u int32
	var v, j, w, x, k, l int32
	n = m.G0
	b = n - 16
	m.G0 = b
	f = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	g = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))) = g
	if g == 0 {
		goto a
	}
	d = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	h = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = h
	if h == 0 {
		goto a
	}
	c = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	i = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = i
	if i == 0 {
		goto a
	}
	e = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	j = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = j
	if j == 0 {
		goto a
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = m.G1
	k = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34]))) = k
	if k != 0 {
		l = 0
		goto b
	}
a:
	l = -1
b:
	m.G0 = b + 16
	return l
}
func Fn11331(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, c, o, f, p, g, q, r, s, e, h, t, u, i, d int32
	var v, j, w, x, k, l int32
	b = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if b == 0 {
		goto a
	}
	n = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c < 1073741824 {
		goto d
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
b:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
c:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	i = u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	v = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j {
		goto f
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = j + 1
f:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	return d
a:
	Fn11306(m, b)
	a = m.M
	k = 0
	Fn11306(m, k)
	a = m.M
	l = m.G1
	Fn11333(m, l+103842, 206, l+1119)
	a = m.M
	return k
g:
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 2
	if 1073741821 < c {
		goto c
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = c + 3
	goto c
d:
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 1
	if c != 1073741823 {
		goto g
	}
	goto b
	goto b
}
func Fn11340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn11362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn11420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn11533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn11555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn11705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn11707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn11989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn12011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn12072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, b, d, w, x, e, i, j, f, k, g, y, l, z, n, o int32
	var p, h, q, A, r, s, t, B, C, D, u, c int32
	_ = D
	v = m.G0
	b = v - 16
	m.G0 = b
	d = -1
	w = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if w == 0 {
		c = d
		goto a
	}
	x = m.Env.PyDict_Update(m, l2, l0)
	a = m.M
	if x < 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_Pop(m, l2, y, b+12)
	a = m.M
	if l == 0 {
		goto f
	}
	if l <= -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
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
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(A)))
	s = m.Env.PyDict_Contains(m, l0, r)
	a = m.M
	if s == 0 {
		goto j
	}
	if s != 1 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 90921
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, t+123828, b)
	a = m.M
	c = d
	goto a
c:
	c = 0
	goto a
j:
	u = q + -4
	if u != 0 {
		h = h + 4
		q = u
		goto i
	}
	goto c
	goto c
}
func Fn12102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn12123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn12241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn12310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn12351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn12452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn12474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn12719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn12835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn12921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn12993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn13093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn13210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn13229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn13452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn13464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn13465(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn13466(m, l0, l0, l1, l2)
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
	w = m.G10
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+11048, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn13466(m, l0, i, b, l2)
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
func Fn13567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn13577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn13578(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn13579(m, l0, l0, l1, l2)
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
	w = m.G10
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+11048, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn13579(m, l0, i, b, l2)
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
func Fn13663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn13675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn13676(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn13677(m, l0, l0, l1, l2)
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
	w = m.G10
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+11048, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn13677(m, l0, i, b, l2)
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
func Fn13813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn13835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G14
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
	y = m.G14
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
	z = m.G14
	a = base.B2i32(l2 == z)
	goto a
}
func Fn14034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn14035(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn14036(m, l0, l0, l1, l2)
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
	w = m.G10
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+11048, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn14036(m, l0, i, b, l2)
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
func Fn14084(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, p, d, q, r, s, t, f, g, h, i, u, v, j, b int32
	var k, l, n, w, x, y, z, A, B, e int32
	_ = B
	o = m.G0
	c = o - 16
	m.G0 = c
	p = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	if d != q {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if r != 0 {
		goto e
	}
	s = Fn13867(m, l0)
	a = m.M
	if s != 0 {
		goto a
	}
e:
	t = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36])))
	if f == 0 {
		goto f
	}
	g = m.G1
	h = f + -1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))) = h
	i = *(*int32)(unsafe.Add(a, uint32(g+1001828+h<<2+3248)))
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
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
	B = m.Env.PyErr_Format(m, A, y+30232, c)
	a = m.M
	goto a
}
func Fn14221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn14233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn14234(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn14235(m, l0, l0, l1, l2)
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
	w = m.G10
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+11048, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn14235(m, l0, i, b, l2)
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
func Fn14314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 11072
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+30424, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 11090
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+123405, b+16)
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
	h = q + 21048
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
func Fn14321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn14322(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn14323(m, l0, l0, l1, l2)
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
	w = m.G10
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+11048, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn14323(m, l0, i, b, l2)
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
func Fn14358(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, k, z, l, n, o, d, p, q, f, A, r, g, s int32
	var t, c, e, u, v, h, w, B, i, j int32
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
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
	Fn14299(m, h)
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
