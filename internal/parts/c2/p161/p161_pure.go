//go:build !arm64 && !amd64

package p161

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160"
	"unsafe"
)

func Fn263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, s, l, g, b, t, u, v, d, h, n, i, o, w int32
	var p, j, q, x, r, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= e) {
		return 0
	}
	f = l1 + 16
	k = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == s {
		goto d
	}
	l = k + -1
	if l != 0 {
		f = f + 4
		k = l
		goto c
	}
	g = 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+g<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v&64 == 0 {
		goto a
	}
	d = 1
	if l0 == b {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n < 1 {
		goto a
	}
	i = h + 16
	o = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == b {
		c = d
		goto b
	}
	p = o + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	o = p
	goto g
d:
	return 1
b:
	return c
h:
	c = 0
	goto b
a:
	r = g + 1
	if r != e {
		g = r
		goto e
	}
	goto h
f:
	j = l0
i:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != b {
		j = q
		goto i
	}
	c = d
	goto b
j:
	x = m.G15
	if b == x {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn1040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn1120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn1279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn1378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn1521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1688(m *base.Module) int32 {
	a := m.M
	var n, b, e, o, f, p, q, g, h, i, d, r, j, c, s, t int32
	var u, v, w, k, l int32
	var x, y int64
	n = m.G0
	b = n - 32
	m.G0 = b
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))) = f
	if f == 0 {
		goto a
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = m.G1
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	x = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	i = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	y = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	j = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = j
	if j == 0 {
		goto a
	}
	c = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	k = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = k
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
func Fn1714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn1734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn1906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn1986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn2004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn2145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn2253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn2304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn2366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn2461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn2727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn2732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn3048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn3052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn3192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn3211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn3385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn3389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn3434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3435(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3436(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3436(m, l0, i, b, l2)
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
func Fn3701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn3707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3708(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3709(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3709(m, l0, i, b, l2)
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
func Fn3773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn3791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn3821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3822(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3823(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3823(m, l0, i, b, l2)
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
func Fn3921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn3933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn3934(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3935(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3935(m, l0, i, b, l2)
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
func Fn4005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn4011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4012(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4013(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4013(m, l0, i, b, l2)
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
func Fn4062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn4068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4069(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4070(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4070(m, l0, i, b, l2)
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
func Fn4143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn4164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn4186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4187(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4188(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4188(m, l0, i, b, l2)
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
func Fn4229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, t, g, u, v, b, h, w, x, i, j, k, l, n, o int32
	var y, z, p, d, q, A, B, c, r, e int32
	s = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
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
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	i = m.Env.PySequence_Contains(m, b, x)
	a = m.M
	if 0 <= i {
		goto f
	}
	d = b
b:
	Fn4119(m, d)
	a = m.M
	q = m.G1
	Fn4137(m, q+16311, 205, q+2021)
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
	A = m.G22
	B = m.G21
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
	l = m.G21
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		e = l
		goto a
	}
	o = m.G21
	*(*int32)(unsafe.Add(a, uint32(o))) = n + 1
	return o
j:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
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
func Fn4275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn4293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn4335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4336(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4337(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4337(m, l0, i, b, l2)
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
func Fn4451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn4457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4458(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4459(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4459(m, l0, i, b, l2)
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
func Fn4568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn4574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4575(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4576(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4576(m, l0, i, b, l2)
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
func Fn4627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn4662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn4680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn4734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4735(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4736(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4736(m, l0, i, b, l2)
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
func Fn4845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn4852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn4853(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4854(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4854(m, l0, i, b, l2)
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
func Fn4953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn4971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn5113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5114(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5115(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5115(m, l0, i, b, l2)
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
func Fn5431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn5437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5438(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5439(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5439(m, l0, i, b, l2)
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
func Fn5464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, g, h, p, q, c, r, s, b, d, i, j, e, k, l, n int32
	var f int32
	o = m.G0
	g = o - 16
	m.G0 = g
	h = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	c = Fn5420(m, q, g+12)
	a = m.M
	if c == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	b = Fn5421(m, c, s)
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
	Fn5425(m, n+51369, 11, n+1715)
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
func Fn5465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, g, h, p, q, c, r, s, b, d, i, j, e, k, l, n int32
	var f int32
	o = m.G0
	g = o - 16
	m.G0 = g
	h = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	c = Fn5420(m, q, g+12)
	a = m.M
	if c == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	b = Fn5421(m, c, s)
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
	Fn5425(m, n+46260, 18, n+1715)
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
func Fn5493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn5500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn5548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5549(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5550(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5550(m, l0, i, b, l2)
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
func Fn5650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn5694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5695(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5696(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5696(m, l0, i, b, l2)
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
func Fn5795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn5813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn5861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn5862(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5863(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5863(m, l0, i, b, l2)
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
func Fn5999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn6017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn6040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6041(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6042(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6042(m, l0, i, b, l2)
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
func Fn6135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn6154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn6199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6200(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6201(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6201(m, l0, i, b, l2)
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
func Fn6281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn6287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6288(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6289(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6289(m, l0, i, b, l2)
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
func Fn6351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn6357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6358(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6359(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6359(m, l0, i, b, l2)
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
func Fn6426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn6432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6433(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6434(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6434(m, l0, i, b, l2)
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
func Fn6508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn6520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6521(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6522(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6522(m, l0, i, b, l2)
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
func Fn6600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn6612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6613(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6614(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6614(m, l0, i, b, l2)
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
func Fn6732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn6751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn6789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6790(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6791(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6791(m, l0, i, b, l2)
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
func Fn6914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn6926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn6927(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6928(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6928(m, l0, i, b, l2)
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
func Fn6993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn7000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7001(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7002(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7002(m, l0, i, b, l2)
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
func Fn7076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn7082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7083(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7084(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7084(m, l0, i, b, l2)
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
func Fn7168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn7189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn7254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7255(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7256(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7256(m, l0, i, b, l2)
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
func Fn7381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn7393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7394(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7395(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7395(m, l0, i, b, l2)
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
func Fn7426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 55929
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, t+122609, b)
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
func Fn7466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn7472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7473(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7474(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7474(m, l0, i, b, l2)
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
func Fn7569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn7588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn7659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7660(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7661(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7661(m, l0, i, b, l2)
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
func Fn7816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn7836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn7885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn7886(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7887(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7887(m, l0, i, b, l2)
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
func Fn8009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn8027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn8103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn8104(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8105(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8105(m, l0, i, b, l2)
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
func Fn8396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn8418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn8419(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8420(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8420(m, l0, i, b, l2)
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
func Fn8598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn8604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn8605(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8606(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8606(m, l0, i, b, l2)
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
func Fn8663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn8669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn8670(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8671(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8671(m, l0, i, b, l2)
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
func Fn8708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn8741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn8759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn8805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn8806(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8807(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8807(m, l0, i, b, l2)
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
func Fn8897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn8923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn8966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn8967(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8968(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8968(m, l0, i, b, l2)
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
func Fn9179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn9198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn9221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn9222(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9223(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9223(m, l0, i, b, l2)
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
func Fn9298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn9318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn9383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn9384(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9385(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9385(m, l0, i, b, l2)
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
func Fn9521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn9542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn9612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn9613(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9614(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9614(m, l0, i, b, l2)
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
func Fn9737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn9745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn9746(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9747(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9747(m, l0, i, b, l2)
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
func Fn9834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn9842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn9884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn9914(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9915(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9915(m, l0, i, b, l2)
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
func Fn10027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn10033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn10034(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10035(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10035(m, l0, i, b, l2)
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
func Fn10142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn10168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn10169(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10170(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10170(m, l0, i, b, l2)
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
func Fn10288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn10306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn10353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn10354(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10355(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10355(m, l0, i, b, l2)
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
func Fn10472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn10492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn10532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn10533(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10534(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10534(m, l0, i, b, l2)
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
func Fn10625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn10644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn10673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn10674(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10675(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10675(m, l0, i, b, l2)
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
func Fn10778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn10798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn10861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn10862(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10863(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10863(m, l0, i, b, l2)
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
func Fn11013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn11020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn11021(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn11022(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn11022(m, l0, i, b, l2)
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
func Fn11118(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, c, D, d, E, F, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	j = m.G5
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto a
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	o = m.G5
	p = m.Env.PyDict_SetItem(m, b, n, o)
	a = m.M
	if p < 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[25])))
	B = m.G5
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
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d {
		goto c
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(E))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	return c
b:
	g = m.G1
	Fn11121(m, g+93320, 945, g+2982)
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
func Fn11128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = n + 8621
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G10
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+27175, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 8639
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G10
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+122305, b+16)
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
	h = q + 14717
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
func Fn11148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G15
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
	y = m.G15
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
	z = m.G15
	a = base.B2i32(l2 == z)
	goto a
}
func Fn11224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn11225(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn11226(m, l0, l0, l1, l2)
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
	y = m.Env.PyErr_Format(m, x, v+8597, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn11226(m, l0, i, b, l2)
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
