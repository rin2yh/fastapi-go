//go:build !arm64 && !amd64

package p165

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164"
	"unsafe"
)

func Fn267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G24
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
	y = m.G24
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
	z = m.G24
	a = base.B2i32(l2 == z)
	goto a
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn317(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn318(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn318(m, l0, i, b, l2)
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
func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G24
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
	y = m.G24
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
	z = m.G24
	a = base.B2i32(l2 == z)
	goto a
}
func Fn454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn509(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn510(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn510(m, l0, i, b, l2)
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
func Fn559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, e, i, f, j, s, g, k, b, t, u, l, v, c, n, o int32
	var w, h, p, q, x, y, z, A, B, C, D, d int32
	_ = B
	r = m.G0
	e = r - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j == 0 {
		goto d
	}
	if l3 != 0 {
		goto e
	}
	s = m.G5
	if l4 != 0 {
		goto f
	}
	k = s
	b = 0
g:
	t = m.G5
	if l2 == 0 {
		l = t
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = u
h:
	v = m.G5
	c = m.Env.PySlice_New(m, k, l, v)
	a = m.M
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	if c == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		d = h
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = h
a:
	m.G0 = e + 16
	return d
e:
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, C)
	a = m.M
	d = D
	goto a
c:
	d = 0
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	y = m.G1
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, y+65605, e)
	a = m.M
	goto c
f:
	g = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if g == 0 {
		goto c
	}
	k = g
	b = g
	goto g
}
func Fn612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn619(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn620(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn620(m, l0, i, b, l2)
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
func Fn768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G24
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
	y = m.G24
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
	z = m.G24
	a = base.B2i32(l2 == z)
	goto a
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn821(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn822(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn822(m, l0, i, b, l2)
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
func Fn882(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, i, j, k, l int32
	_ = l
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15659
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = m.G15
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+124702, b)
	a = m.M
	m.G0 = b + c
	return
}
func Fn912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn919(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn920(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn920(m, l0, i, b, l2)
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
func Fn999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn1017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G24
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
	y = m.G24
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
	z = m.G24
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1063(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1064(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1064(m, l0, i, b, l2)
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
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1161(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1162(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1162(m, l0, i, b, l2)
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
func Fn1230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn1237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1238(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1239(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1239(m, l0, i, b, l2)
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
func Fn1307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn1313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1314(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1315(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1315(m, l0, i, b, l2)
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
func Fn1388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn1400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1401(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1402(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1402(m, l0, i, b, l2)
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
func Fn1492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn1504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1505(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1506(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1506(m, l0, i, b, l2)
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
func Fn1617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn1637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G24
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
	y = m.G24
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
	z = m.G24
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1668(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1669(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1669(m, l0, i, b, l2)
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
func Fn1766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn1773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1774(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1775(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1775(m, l0, i, b, l2)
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
func Fn1839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn1853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1854(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1855(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1855(m, l0, i, b, l2)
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
func Fn1920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn1932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn1933(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1934(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1934(m, l0, i, b, l2)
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
func Fn2000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn2012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2013(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2014(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2014(m, l0, i, b, l2)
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
func Fn2094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn2114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G24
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
	y = m.G24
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
	z = m.G24
	a = base.B2i32(l2 == z)
	goto a
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2162(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2163(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2163(m, l0, i, b, l2)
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
func Fn2235(m *base.Module) int32 {
	a := m.M
	var r, b, i, c, d, s, t, u, v, w, x, y, j, e, z, A int32
	var B, C, D, E, k, l, n, g, o, h, p, q, f int32
	r = m.G0
	b = r - 32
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	j = Fn2243(m, b+16, b+20, w, x, y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = j
	if j == 0 {
		goto b
	}
	e = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	k = Fn2243(m, b+12, b+20, C, D, E, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))) = k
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
	m.G0 = b + 32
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
func Fn2248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn2254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2255(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2256(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2256(m, l0, i, b, l2)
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
func Fn2317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn2335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G24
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
	y = m.G24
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
	z = m.G24
	a = base.B2i32(l2 == z)
	goto a
}
func Fn2365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2366(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2367(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2367(m, l0, i, b, l2)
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
func Fn2424(m *base.Module) int32 {
	a := m.M
	var n, b, e, o, f, p, q, g, h, i, d, r, j, c, s, t int32
	var u, v, w, k, l int32
	var x, y int64
	n = m.G0
	b = n - 32
	m.G0 = b
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))) = f
	if f == 0 {
		goto a
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = m.G1
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	x = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	i = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	y = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	j = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = j
	if j == 0 {
		goto a
	}
	c = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	k = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = k
	if k != 0 {
		l = 0
		goto b
	}
a:
	l = -1
b:
	m.G0 = b + 32
	return l
}
func Fn2450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn2470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G24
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
	y = m.G24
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
	z = m.G24
	a = base.B2i32(l2 == z)
	goto a
}
func Fn2500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2501(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2502(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2502(m, l0, i, b, l2)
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
func Fn2627(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, k, z, l, n, o, d, p, q, f, A, r, g, s int32
	var t, c, e, u, v, h, w, B, i, j int32
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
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
	Fn2620(m, h)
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn2654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2655(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2656(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2656(m, l0, i, b, l2)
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
func Fn2722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn2740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G24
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
	y = m.G24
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
	z = m.G24
	a = base.B2i32(l2 == z)
	goto a
}
func Fn2775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2776(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2777(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2777(m, l0, i, b, l2)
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
func Fn2860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn2869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G9
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 54673
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn2870(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 54701
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn2871(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn2872(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn2872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < i {
					} else {
						j = i + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = j
						if j != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn2888(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn2881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G24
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
	y = m.G24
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
	z = m.G24
	a = base.B2i32(l2 == z)
	goto a
}
func Fn2928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2929(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2930(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2930(m, l0, i, b, l2)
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
func Fn2989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn2995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2996(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2997(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2997(m, l0, i, b, l2)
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
func Fn3040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn3046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3047(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3048(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3048(m, l0, i, b, l2)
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
func Fn3102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn3108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3109(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3110(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3110(m, l0, i, b, l2)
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
func Fn3194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn3274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3275(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3276(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3276(m, l0, i, b, l2)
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
func Fn3468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn3543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3544(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3545(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3545(m, l0, i, b, l2)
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
func Fn3788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn3830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3831(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3832(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3832(m, l0, i, b, l2)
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
func Fn3928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn3977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3978(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3979(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3979(m, l0, i, b, l2)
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
func Fn4125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn4170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4171(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4172(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4172(m, l0, i, b, l2)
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
func Fn4437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn4443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4444(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4445(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4445(m, l0, i, b, l2)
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
func Fn4509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn4557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4558(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4559(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4559(m, l0, i, b, l2)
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
func Fn4657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn4669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4670(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4671(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4671(m, l0, i, b, l2)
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
func Fn4741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn4747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4748(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4749(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4749(m, l0, i, b, l2)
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
func Fn4798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn4804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4805(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4806(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4806(m, l0, i, b, l2)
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
func Fn4879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn4922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4923(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4924(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4924(m, l0, i, b, l2)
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
func Fn4965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, t, g, u, v, b, h, w, x, i, j, k, l, n, o int32
	var y, z, p, d, q, A, B, c, r, e int32
	s = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if g == 0 {
		goto d
	}
	u = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	b = u
e:
	h = 0
	if b == h {
		d = h
		goto b
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	i = m.Env.PySequence_Contains(m, b, x)
	a = m.M
	if 0 <= i {
		goto f
	}
	d = b
b:
	Fn4855(m, d)
	a = m.M
	q = m.G1
	Fn4873(m, q+16410, 205, q+2233)
	a = m.M
	return 0
d:
	v = m.Env.PyObject_GetAttr(m, l1, f)
	a = m.M
	b = v
	goto e
a:
	return e
g:
	A = m.G18
	B = m.G17
	if p != 0 {
		goto h
	}
	c = A
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	e = c
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if i == 1 {
		goto j
	}
	l = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		e = l
		goto a
	}
	o = m.G17
	*(*int32)(unsafe.Add(a, uint32(o))) = n + 1
	return o
j:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	p = m.Env.PyObject_HasAttrWithError(m, l1, z)
	a = m.M
	if p != -1 {
		goto g
	}
	d = 0
	goto b
h:
	c = B
	goto i
}
func Fn5011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn5071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5072(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5073(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5073(m, l0, i, b, l2)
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn5193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5194(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5195(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5195(m, l0, i, b, l2)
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
func Fn5304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn5310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5311(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5312(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5312(m, l0, i, b, l2)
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
func Fn5398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn5470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5471(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5472(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5472(m, l0, i, b, l2)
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
func Fn5581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn5588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5589(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5590(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5590(m, l0, i, b, l2)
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
func Fn5689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn5849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5850(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5851(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5851(m, l0, i, b, l2)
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
func Fn6167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn6173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6174(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6175(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6175(m, l0, i, b, l2)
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
func Fn6200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, g, h, p, q, c, r, s, b, d, i, j, e, k, l, n int32
	var f int32
	o = m.G0
	g = o - 16
	m.G0 = g
	h = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	c = Fn6156(m, q, g+12)
	a = m.M
	if c == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	b = Fn6157(m, c, s)
	a = m.M
	if b == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	if d == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto d
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	if e == 1073741823 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		f = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = b
b:
	m.G0 = g + 16
	return f
a:
	n = m.G1
	Fn6161(m, n+51602, 11, n+1927)
	a = m.M
	f = 0
	goto b
e:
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
func Fn6201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, g, h, p, q, c, r, s, b, d, i, j, e, k, l, n int32
	var f int32
	o = m.G0
	g = o - 16
	m.G0 = g
	h = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	c = Fn6156(m, q, g+12)
	a = m.M
	if c == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	b = Fn6157(m, c, s)
	a = m.M
	if b == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	if d == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto d
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	if e == 1073741823 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		f = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = b
b:
	m.G0 = g + 16
	return f
a:
	n = m.G1
	Fn6161(m, n+46612, 18, n+1927)
	a = m.M
	f = 0
	goto b
e:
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
func Fn6236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn6284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6285(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6286(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6286(m, l0, i, b, l2)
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
func Fn6386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn6430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6431(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6432(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6432(m, l0, i, b, l2)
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
func Fn6531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn6597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6598(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6599(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6599(m, l0, i, b, l2)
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
func Fn6644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+13808)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G27
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G27
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn6735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn6776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6777(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6778(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6778(m, l0, i, b, l2)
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
func Fn6871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn6935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6936(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6937(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6937(m, l0, i, b, l2)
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
func Fn7017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn7023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7024(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7025(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7025(m, l0, i, b, l2)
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
func Fn7087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn7093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7094(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7095(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7095(m, l0, i, b, l2)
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
func Fn7162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn7168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7169(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7170(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7170(m, l0, i, b, l2)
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
func Fn7244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn7256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7257(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7258(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7258(m, l0, i, b, l2)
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
func Fn7336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn7348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7349(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7350(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7350(m, l0, i, b, l2)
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
func Fn7468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn7525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7526(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7527(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7527(m, l0, i, b, l2)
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
func Fn7627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+13808)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G27
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G27
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn7650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn7662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7663(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7664(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7664(m, l0, i, b, l2)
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
func Fn7729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn7736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7737(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7738(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7738(m, l0, i, b, l2)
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
func Fn7812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn7818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7819(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7820(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7820(m, l0, i, b, l2)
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
func Fn7904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn7990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7991(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7992(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7992(m, l0, i, b, l2)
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
func Fn8117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn8129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn8130(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8131(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8131(m, l0, i, b, l2)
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
func Fn8162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 56308
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, t+124762, b)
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
func Fn8202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn8208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn8209(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8210(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8210(m, l0, i, b, l2)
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
func Fn8305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn8395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn8396(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8397(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8397(m, l0, i, b, l2)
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
func Fn8552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn8621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn8622(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8623(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8623(m, l0, i, b, l2)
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
func Fn8745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn8839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn8840(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8841(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8841(m, l0, i, b, l2)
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
func Fn8905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+13808)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G27
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G27
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn9132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn9154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn9155(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9156(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9156(m, l0, i, b, l2)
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
func Fn9334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn9340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn9341(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9342(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9342(m, l0, i, b, l2)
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
func Fn9399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn9405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn9406(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9407(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9407(m, l0, i, b, l2)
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
func Fn9452(m *base.Module) int32 {
	a := m.M
	var n, b, f, o, g, c, p, q, r, h, e, s, i, d, t, u int32
	var j, v, w, k, l int32
	var x, y int64
	n = m.G0
	b = n - 16
	m.G0 = b
	f = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	h = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = h
	if h == 0 {
		goto a
	}
	e = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	x = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	i = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	y = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	j = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))) = j
	if j == 0 {
		goto a
	}
	v = m.G18
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49]))) = k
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
func Fn9477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn9541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn9542(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9543(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9543(m, l0, i, b, l2)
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
func Fn9633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn9702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn9703(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9704(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9704(m, l0, i, b, l2)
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
func Fn9915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn9957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn9958(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9959(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9959(m, l0, i, b, l2)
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
func Fn10034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn10119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn10120(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10121(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10121(m, l0, i, b, l2)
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
func Fn10257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn10348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn10349(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10350(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10350(m, l0, i, b, l2)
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
func Fn10473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn10481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn10482(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10483(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10483(m, l0, i, b, l2)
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
func Fn10578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn10620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn10650(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10651(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10651(m, l0, i, b, l2)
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
func Fn10749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+13808)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G27
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G27
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn10763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn10769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn10770(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10771(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10771(m, l0, i, b, l2)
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
func Fn10878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn10904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn10905(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10906(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10906(m, l0, i, b, l2)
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
func Fn11012(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, e, f, o, p, g, q, c, r, h, s, i, t, u, d int32
	var v, j, w, x, k, l int32
	b = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if b == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	q = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c < 1073741824 {
		goto e
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
b:
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
c:
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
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
	Fn10989(m, b)
	a = m.M
	k = 0
	Fn10989(m, k)
	a = m.M
	l = m.G1
	Fn11015(m, l+94642, 31, l+2158)
	a = m.M
	return k
g:
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = c + 2
	if 1073741821 < c {
		goto c
	}
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(t))) = c + 3
	goto c
e:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 1
	if c != 1073741823 {
		goto g
	}
	goto b
	goto b
}
func Fn11024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn11089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn11090(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn11091(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn11091(m, l0, i, b, l2)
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
func Fn11208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn11268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn11269(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn11270(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn11270(m, l0, i, b, l2)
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
func Fn11361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn11409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn11410(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn11411(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn11411(m, l0, i, b, l2)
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
func Fn11514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8915
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27528, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G15
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+124458, b+16)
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
	h = q + 14843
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
func Fn11597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn11598(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn11599(m, l0, l0, l1, l2)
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
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+8891, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn11599(m, l0, i, b, l2)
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
func Fn11694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G34
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+13808)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G27
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G27
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
