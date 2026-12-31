//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p59"
	"math"
	"unsafe"
)

func Fn60(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, e, B, f, C, k, g, D, h, b, l, n, o, p, i, q int32
	var r, s, j, t, u, E, c, v, w, x, d, F, y, z int32
	if l0&3 == 0 {
		b = l0
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A != 0 {
		goto d
	}
	v = l0 - l0
e:
	w = v + 1
	if l1 < w {
		goto f
	}
	x = w
g:
	d = Fn3308(m, l0, x, 0, 16913575, 0)
	a = m.M
	if d == 0 {
		return -1
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+8)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	return F
b:
	v = c - l0
	goto e
a:
	l = b + -5
	n = b + -4
h:
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto h
	}
	s = p
	j = i
i:
	t = 1
	u = s + t
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if E != 0 {
		s = u
		j = j + t
		goto i
	}
	c = u
	goto b
d:
	e = l0 + 1
	if e&3 == 0 {
		b = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if B == 0 {
		c = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		b = f
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C == 0 {
		c = f
		goto b
	}
	k = 3
	g = l0 + k
	if g&k == 0 {
		b = g
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if D == 0 {
		c = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		c = h
		goto b
	}
	b = h
	goto a
f:
	x = l1
	goto g
}
func Fn61(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var o, a, E, g, F, h, G, p, i, H, j, c, q, r, s, t int32
	var k, u, v, w, l, x, y, I, d, z, A, B, e, n, C, D int32
	var f int32
	o = -1
	a = Fn3380(m, l0, 0)
	b = m.M
	if a == 0 {
		f = o
		goto c
	}
	if a&3 == 0 {
		c = a
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if E != 0 {
		goto d
	}
	z = a - a
e:
	A = z + 1
	if l1 < A {
		goto f
	}
	B = A
g:
	e = Fn3308(m, a, B, 0, 16913575, 0)
	b = m.M
	if e == 0 {
		f = o
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(e+8)))
	C = *(*int32)(unsafe.Add(b, uint32(e)))
	if 1073741823 < C {
		f = n
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(b, uint32(e))) = D
	if D != 0 {
		f = n
		goto c
	}
	Fn2323(m, e)
	b = m.M
	f = n
c:
	return f
b:
	z = d - a
	goto e
a:
	q = c + -5
	r = c + -4
h:
	s = 4
	t = q + s
	k = r + s
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = k
		goto h
	}
	w = t
	l = k
i:
	x = 1
	y = w + x
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if I != 0 {
		w = y
		l = l + x
		goto i
	}
	d = y
	goto b
d:
	g = a + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if F == 0 {
		d = g
		goto b
	}
	h = a + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if G == 0 {
		d = h
		goto b
	}
	p = 3
	i = a + p
	if i&p == 0 {
		c = i
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if H == 0 {
		d = i
		goto b
	}
	j = a + 4
	if j&3 != 0 {
		d = j
		goto b
	}
	c = j
	goto a
f:
	B = l1
	goto g
}
func Fn62(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, i, d, j, k, x, y, b, l, f, g, n, o, p, q int32
	var r, z, A, s, c, t, B, u, C, v, D, w, E, F int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = 16
	i = 4
	d = *(*int32)(unsafe.Add(a, uint32(e+i)))
	j = *(*int32)(unsafe.Add(a, uint32(d+i)))
	k = j + h
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(x) < uint32(k) {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+12)))
	n = d
	o = j
	p = k
	q = y
b:
	*(*int32)(unsafe.Add(a, uint32(n+4))) = p
	r = q + o
	if r != 0 {
		goto c
	}
d:
	z = Fn4493(m)
	a = m.M
	c = z
e:
	if c == 0 {
		return -1
	}
	t = 4
	*(*int32)(unsafe.Add(a, uint32(c+t))) = l3
	B = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	u = B + l1<<2
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 28
	D = *(*int32)(unsafe.Add(a, uint32(C+v)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	w = 8
	E = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	*(*int32)(unsafe.Add(a, uint32(c+w))) = E
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(F+v))) = c
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = s
f:
	c = r
	goto e
a:
	b = Fn2579(m, 8208)
	a = m.M
	if b == 0 {
		goto d
	}
	l = 8
	*(*int32)(unsafe.Add(a, uint32(b+l))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	f = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = f
	*(*int32)(unsafe.Add(a, uint32(d+l))) = b
	g = (b+23)&-8 - f
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	n = b
	o = g
	p = g + h
	q = f
	goto b
}
func Fn70(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, b, i, d, j, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != f {
		b = c
		goto a
	}
	g = Fn64(m, l0)
	a = m.M
	if g < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = h
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(i+b<<2)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != l1 {
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b + 1
	e = d
c:
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	return 0
}
func Fn76(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, j, c, g, d, h, i, e int32
	f = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b+-1 < f {
		e = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = b<<2 + j + -4
	g = b
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(h+-4) < 3 {
		goto c
	}
	if h != 0 {
		e = d
		goto a
	}
c:
	i = g + -1
	if 0 < i {
		c = c + -4
		g = i
		goto b
	}
	e = d
a:
	return e
}
func Fn77(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, b, i, d, j, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != f {
		b = c
		goto a
	}
	g = Fn64(m, l0)
	a = m.M
	if g < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = h
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(i+b<<2)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 3 {
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b + 1
	e = d
c:
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	return 0
}
func Fn105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, h, i, r, s, d, j, t, u, v, k, b, w, x, l, n int32
	var o, p, q, y, z, c, g, e int32
	f = 0
	h = 17003215
	i = Fn9540(m, h)
	a = m.M
	if -1 < i {
		goto d
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, s, 16876201)
	a = m.M
	b = r
e:
	if b == 0 {
		e = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = *(*int32)(unsafe.Add(a, uint32(w+8)))
	l = Fn1701(m, x, b)
	a = m.M
	if l < 0 {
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
	Fn2323(m, b)
	a = m.M
b:
	if -1 < l {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		e = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		e = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return e
d:
	d = 0
	j = Fn3308(m, h, i, 1, d, d)
	a = m.M
	if j == d {
		k = d
		goto g
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn3312(m, u, j, t)
	a = m.M
	k = v
g:
	b = k
	goto e
f:
	if b != 0 {
		goto h
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, z, 16822687)
	a = m.M
	g = y
c:
	e = g
	goto a
h:
	c = Fn5197(m, l5, 24)
	a = m.M
	if c == 0 {
		g = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	g = c
	goto c
}
func Fn130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, n, o, b, p, q, e, r, f, s, c, g, h, i, j int32
	var t, k int32
	_ = t
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l != 22 {
		goto a
	}
	d = 4
	n = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	o = *(*int32)(unsafe.Add(a, uint32(n+d)))
	if o == 19579228 {
		k = l1
		goto b
	}
a:
	b = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	r = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	g = -5
	if e == g {
		goto c
	}
	h = e + 1
d:
	i = -5
	if f == i {
		goto e
	}
	j = f + 1
f:
	t = Fn89(m, l0, p, q, h, r, j, 16869932, b)
	a = m.M
	m.G0 = c + 16
	k = b
b:
	return k
c:
	h = g
	goto d
e:
	j = i
	goto f
}
func Fn132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, n, o, b, p, q, e, r, f, s, c, g, h, i, j int32
	var t, k int32
	_ = t
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l != 22 {
		goto a
	}
	d = 4
	n = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	o = *(*int32)(unsafe.Add(a, uint32(n+d)))
	if o != 19579228 {
		k = l1
		goto b
	}
a:
	b = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	r = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	g = -5
	if e == g {
		goto c
	}
	h = e + 1
d:
	i = -5
	if f == i {
		goto e
	}
	j = f + 1
f:
	t = Fn89(m, l0, p, q, h, r, j, 16869977, b)
	a = m.M
	m.G0 = c + 16
	k = b
b:
	return k
c:
	h = g
	goto d
e:
	j = i
	goto f
}
func Fn135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, C, D, E, F, b, t, u, G, e, H, I, v, k, J int32
	var w, K, L, c, x, l, n, y, N, f, O, P, Q, z, A, R int32
	var o, g, p, q, r, h, B, i, j int32
	_, _ = J, R
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = d + 16
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+64))))
	if C&32 == 0 {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if D != 60 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if E != 62 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+18))))
	if F != 0 {
		goto a
	}
	return 0
e:
	o = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if g == 0 {
		i = o
		j = g
		goto b
	}
	if g != o&255 {
		i = o
		j = g
		goto b
	}
	p = d + 17
	q = 16980147
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if h == 0 {
		i = r
		j = h
		goto b
	}
	B = 1
	if h == r&255 {
		p = p + B
		q = q + B
		goto f
	}
	i = r
	j = h
b:
	return j - i&255
a:
	b = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = 17030679
	G = m.G0
	e = G - 16
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H == b {
		goto g
	}
	I = Fn4469(m)
	a = m.M
	if I != 0 {
		goto d
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	k = 0
	J = Fn89(m, l0, t, k, k, k, -1, u, b)
	a = m.M
d:
	m.G0 = e + 16
	return -1
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if w != 0 {
		c = w
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(K+(v+-1)<<2)))
	c = L
i:
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if x != -1 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != y {
		goto k
	}
	f = 0
c:
	O = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	P = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+20)))
	z = O + 1
	if z != 0 {
		goto l
	}
	A = -1
m:
	R = Fn89(m, l0, t, P, f, Q, A, u, b)
	a = m.M
	goto d
j:
	f = x + 1
	goto c
k:
	if y == 0 {
		f = n - 0
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l+2708)))
	f = n - N
	goto c
l:
	A = z
	goto m
}
func Fn158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, g, b, e, h int32
	var i int64
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0+92)))
		if f == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l1)))
			if c == 0 {
			} else {
				d = l0 + 100
				g = *(*int32)(unsafe.Add(a, uint32(d)))
				b = *(*int32)(unsafe.Add(a, uint32(l1+c<<2+4)))
				e = *(*int32)(unsafe.Add(a, uint32(b+32)))
				if e < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(d))) = e
					h = *(*int32)(unsafe.Add(a, uint32(b+36)))
					*(*int32)(unsafe.Add(a, uint32(l0+104))) = h
					i = *(*int64)(unsafe.Add(a, uint32(b+40)))
					*(*int64)(unsafe.Add(a, uint32(l0+108))) = i
				}
			}
		}
	}
	return l1
}
func Fn189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, u, j, v, k, l, w, d, x, y, n, f, z, o, A int32
	var B, c, p, g, h, q, C, e, D, E, F, r, s, G, i int32
	_, _ = z, G
	t = m.G0
	b = t - 16
	m.G0 = b
	if l3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
b:
	m.G0 = b + 16
	return i
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if l1 <= u {
		i = l3
		goto b
	}
	j = l0 + 60
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	v = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = 16842889
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x == v {
		goto e
	}
	y = Fn4469(m)
	a = m.M
	if y != 0 {
		goto c
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	f = 0
	z = Fn89(m, l0, k, f, f, f, -1, l, b)
	a = m.M
c:
	m.G0 = d + 16
	i = 0
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if o != 0 {
		c = o
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+(n+-1)<<2)))
	c = B
g:
	p = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if p != -1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g+4)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != q {
		goto i
	}
	e = 0
a:
	D = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	E = *(*int32)(unsafe.Add(a, uint32(c+12)))
	F = *(*int32)(unsafe.Add(a, uint32(c+20)))
	r = D + 1
	if r != 0 {
		goto j
	}
	s = -1
k:
	G = Fn89(m, l0, k, E, e, F, s, l, b)
	a = m.M
	goto c
h:
	e = p + 1
	goto a
i:
	if q == 0 {
		e = h - 0
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g+2708)))
	e = h - C
	goto a
j:
	s = r
	goto k
}
func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var v, w, e, c, x, f, y, z, l, n, d, o, A, p, B, g int32
	var b, C, D, q, r, s, E, F, h, i, j, G, t, k, u int32
	_ = D
	v = 0
	w = m.G0
	e = 16
	c = w - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	x = m.G0
	f = x - e
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	z = Fn5582(m, y, 16901738, 16963141, c)
	a = m.M
	m.G0 = f + e
	if z < 0 {
		u = v
		goto e
	}
	l = 0
	n = base.B2i32(l2 == 257)
	if l3 == l {
		p = l
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = int32(uint32(d)>>8)&2 | int32(uint32(d)>>7)&16 | int32(uint32(d)>>17)&32 | int32(uint32(d)>>6)&320
	if d&2048 == 0 {
		p = o
		goto a
	}
	A = Fn482(m, l0, n, 0)
	a = m.M
	g = o
	b = A
f:
	if b != 0 {
		goto g
	}
	C = Fn4469(m)
	a = m.M
	if C == 0 {
		goto h
	}
	Fn490(m, l1)
	a = m.M
	k = 0
b:
	u = k
e:
	m.G0 = c + 16
	return u
a:
	B = Fn477(m, l0, n, 0)
	a = m.M
	g = p
	b = B
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g & 32
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+2284))) = l1
	if l5 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < r {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = r + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+2288))) = l5
	s = 15
	if l3 == 0 {
		h = s
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if E&4 == 0 {
		h = s
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	h = F
d:
	i = 0
	j = Fn81(m, b, l2, g, h, i, b, l4)
	a = m.M
	if j == i {
		t = i
		goto j
	}
	G = Fn83(m, j)
	a = m.M
	Fn82(m, j)
	a = m.M
	t = G
j:
	Fn461(m, b)
	a = m.M
	k = t
	goto b
h:
	D = Fn4493(m)
	a = m.M
	k = 0
	goto b
}
func Fn446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var p, q, e, c, r, f, s, t, d, g, b, u, v, w, x, k int32
	var l, h, n, y, i, j, o int32
	_ = v
	p = 0
	q = m.G0
	e = 16
	c = q - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 19619644
	r = m.G0
	f = r - e
	m.G0 = f
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	t = Fn5582(m, s, 16901738, 16963338, c)
	a = m.M
	m.G0 = f + e
	if t < 0 {
		o = p
		goto e
	}
	if l6 != 0 {
		goto f
	}
	g = 0
g:
	b = Fn466(m, l0, l2, l4, l5)
	a = m.M
	if b != 0 {
		goto h
	}
	u = Fn4469(m)
	a = m.M
	if u == 0 {
		goto i
	}
	Fn490(m, l1)
	a = m.M
	j = 0
b:
	o = j
e:
	m.G0 = c + 16
	return o
f:
	d = *(*int32)(unsafe.Add(a, uint32(l6)))
	g = int32(uint32(d)>>8)&2 | int32(uint32(d)>>7)&16 | int32(uint32(d)>>17)&32 | int32(uint32(d)>>6)&320
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g & 32
	if l5 != 0 {
		goto a
	}
	if l4 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if w == 0 {
		goto a
	}
	x = Fn3444(m, l1, 16978997)
	a = m.M
	if x != 0 {
		goto j
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b+2284))) = l1
	l = Fn3310(m, 16942191)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+2288))) = l
	if l == 0 {
		goto c
	}
	h = Fn81(m, b, l3, g, 15, l7, b, l8)
	a = m.M
	if h == 0 {
		goto c
	}
	n = Fn83(m, h)
	a = m.M
	Fn82(m, h)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if y == 0 {
		i = n
		goto d
	}
	i = n
d:
	Fn461(m, b)
	a = m.M
	j = i
	goto b
i:
	v = Fn4493(m)
	a = m.M
	j = 0
	goto b
c:
	i = 0
	goto d
}
func Fn447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var u, v, h, c, w, i, x, y, f, j, b, z, A, B, C, o int32
	var p, k, d, D, q, l, E, g, r, s, e, n, t int32
	_ = A
	u = 0
	v = m.G0
	h = 16
	c = v - h
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 19619644
	w = m.G0
	i = w - h
	m.G0 = i
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	y = Fn5582(m, x, 16901738, 16963338, c)
	a = m.M
	m.G0 = i + h
	if y < 0 {
		t = u
		goto e
	}
	if l6 != 0 {
		goto f
	}
	j = 0
g:
	b = Fn466(m, l0, l2, l4, l5)
	a = m.M
	if b != 0 {
		goto h
	}
	z = Fn4469(m)
	a = m.M
	if z == 0 {
		goto i
	}
	Fn490(m, l1)
	a = m.M
	n = 0
d:
	t = n
e:
	m.G0 = c + 16
	return t
f:
	f = *(*int32)(unsafe.Add(a, uint32(l6)))
	j = int32(uint32(f)>>8)&2 | int32(uint32(f)>>7)&16 | int32(uint32(f)>>17)&32 | int32(uint32(f)>>6)&320
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j & 32
	if l5 != 0 {
		goto c
	}
	if l4 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if B == 0 {
		goto c
	}
	C = Fn3444(m, l1, 16978997)
	a = m.M
	if C != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b+2284))) = l1
	p = Fn3310(m, 16942191)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+2288))) = p
	if p == 0 {
		goto a
	}
	k = Fn81(m, b, l3, j, 15, l7, b, l9)
	a = m.M
	if k == 0 {
		goto a
	}
	d = Fn83(m, k)
	a = m.M
	Fn82(m, k)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if D == 0 {
		e = d
		goto b
	}
	if l8 == 0 {
		e = d
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if q == 0 {
		e = d
		goto b
	}
	if d == 0 {
		e = d
		goto b
	}
	l = Fn3310(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l8))) = l
	if l == 0 {
		goto a
	}
	E = Fn5198(m, l9, l)
	a = m.M
	if -1 < E {
		e = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l8)))
	if g == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto a
	}
	Fn2323(m, g)
	a = m.M
a:
	e = 0
b:
	Fn461(m, b)
	a = m.M
	n = e
	goto d
i:
	A = Fn4493(m)
	a = m.M
	n = 0
	goto d
}
func Fn453(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, f, g, d, h, i, j, k, l int32
	if l1 == -1 {
		goto a
	}
	c = l0 + 4
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	b = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(b) < uint32(f) {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != l1&255 {
		goto c
	}
	d = l0 + 476
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h + -1
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	l = Fn9480(m, k)
	a = m.M
	Fn5228(m, l, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	j = Fn9480(m, i)
	a = m.M
	Fn5228(m, j, 1, 16849211, 16846863, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn488(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c int32
	var d int64
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if f == 0 {
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	Fn2582(m, b)
	a = m.M
a:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = d
	return c
}
func Fn500(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, k, l, n, b, h, i, c, j, d int32
	if l0 != 0 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	g = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g == e {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if k != 0 {
		d = e
		goto a
	}
d:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	b = Fn3310(m, 16896653)
	a = m.M
	if b == l {
		goto b
	}
	Fn4458(m, f, n, b)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	return 0
a:
	return d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	d = c
	goto a
}
func Fn510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, G, b, h, H, I, J, k, l, c, K, n, o, L, p, N int32
	var q, r, O, s, t, u, P, d, v, w, x, e, f, i, y, z int32
	var Q, R, A, S, B, T, C, U, D, g, E, F int32
	_ = O
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 19611248 {
		goto g
	}
	if j != 19614240 {
		goto h
	}
g:
	G = m.G0
	b = G - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 19614240 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if H&536870912 != 0 {
		goto a
	}
	I = Fn2866(m, h, 19614240)
	a = m.M
	if I != 0 {
		goto a
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	i = -1
e:
	m.G0 = b + 16
	return i
h:
	y = Fn506(m, l0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	if y == 0 {
		goto i
	}
	return 1
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if J != 19646544 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if k != -1 {
		u = k
		goto f
	}
j:
	l = Fn2347(m, l1)
	a = m.M
	if l != -1 {
		u = l
		goto f
	}
	c = Fn4477(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	if K == n {
		goto k
	}
	Fn4456(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	i = -1
	goto e
f:
	P = Fn1934(m, l0, l1, u, b+12)
	a = m.M
	if P != -3 {
		goto l
	}
	e = 0
	f = -1
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	i = f
	goto e
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o != 19614240 {
		goto m
	}
	q = 17017318
	r = n
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	O = Fn4454(m, r, q, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
m:
	L = Fn2866(m, o, 19614240)
	a = m.M
	if L != 0 {
		goto o
	}
	p = 17017359
p:
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	q = p
	r = N
	goto n
o:
	p = 17017318
	goto p
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		v = 0
		e = v
		f = v
		goto c
	}
	w = 1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		e = d
		f = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	e = d
	f = w
	goto c
i:
	z = 0
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(R+88)))
	if A == z {
		B = z
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = S
q:
	T = Fn4470(m, B, Q)
	a = m.M
	if T == 0 {
		return -1
	}
	C = 0
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	D = U + 88
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	if g == C {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	return 0
}
func Fn519(m *base.Module, l0 int32) {
	a := m.M
	var b, g, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b+4)))
		c = *(*int32)(unsafe.Add(a, uint32(g+80)))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c+4)))
			if d == 0 {
			} else {
				m.T0[d].(func(*base.Module, int32, int32))(m, b, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn530(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, e, a, c, f, j, g, h, i int32
	if l0+-1 < 0 {
		goto a
	}
	d = l0<<2 + -4
	e = l0
	a = l1 + d
	c = l2 + d
b:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if j+-1 <= f {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	return
a:
	return
c:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(a))) = g
	h = -4
	i = e + -1
	if g < i {
		e = i
		a = a + h
		c = c + h
		goto b
	}
	goto a
	goto a
}
func Fn535(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b+4)))
		c = *(*int32)(unsafe.Add(a, uint32(g+80)))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c+4)))
			if d == 0 {
			} else {
				m.T0[d].(func(*base.Module, int32, int32))(m, b, l0)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn538(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, e, s, t, u, l, g, h, n, o, p, i, q, v int32
	var r, j, k, b int32
	f = 0
	if l0 == f {
		b = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if d == 0 {
		b = f
		goto a
	}
	e = 1
	s = *(*int32)(unsafe.Add(a, uint32(d+132)))
	if s != 0 {
		b = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+64)))
	if t != 0 {
		b = e
		goto a
	}
	if c == 19579228 {
		b = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if u != 0 {
		b = e
		goto a
	}
	l = 19579228
	g = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if g != 0 {
		goto d
	}
	h = c
e:
	if h != l {
		goto f
	}
	k = 1
c:
	b = base.B2i32(k != 0)
a:
	return b
b:
	k = j
	goto c
d:
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if p < 1 {
		j = o
		goto b
	}
	i = g + 16
	q = p
g:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v == l {
		goto h
	}
	r = q + -1
	if r == 0 {
		j = o
		goto b
	}
	i = i + 4
	q = r
	goto g
i:
	j = 0
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if n != 0 {
		h = n
		goto e
	}
	goto i
h:
	k = 1
	goto c
}
func Fn576(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, o, c, p, f, g, h, i, d, j, k, e, l, n int32
	a = Fn509(m, l0)
	b = m.M
	if a == 0 {
		return 0
	}
	o = *(*int32)(unsafe.Add(b, uint32(a+4)))
	if o == 19610276 {
		return a
	}
	c = *(*int32)(unsafe.Add(b, uint32(a+8)))
	if 15 < uint32(c) {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(a+12)))
	f = c & 3
	g = p * (1 - f)
	if uint32(g+-1025) < 4294966266 {
		h = f
		goto a
	}
	e = g<<4 + 19674560
b:
	l = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, a)
	b = m.M
c:
	return e
a:
	i = int32(uint32(c) >> 3)
	d = Fn1781(m, i)
	b = m.M
	if d != 0 {
		goto e
	}
	e = 0
	goto b
d:
	h = c & 3
	goto a
e:
	*(*int32)(unsafe.Add(b, uint32(d+8))) = h | c&-8
	j = i << 2
	if j == 0 {
		goto f
	}
	k = 12
	base.MemoryCopy(m, d+k, a+k, j)
f:
	e = d
	goto b
}
func Fn579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, d, n, e, o, f, p, g, h, i int32
	if 16 < uint32(l1) {
		goto b
	}
	if int32(1)<<(uint(l1)%32)&66820 != 0 {
		goto c
	}
b:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, k, 16981084)
	a = m.M
	return j
c:
	b = Fn509(m, l0)
	a = m.M
	if b == 0 {
		return 0
	}
	l = m.G0
	c = l - 16
	m.G0 = c
	if l1 != 10 {
		goto d
	}
	d = 0
	n = Fn1827(m, b, c+12, d, d, d)
	a = m.M
	f = n
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	if f == -1 {
		goto f
	}
	g = p
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return g
d:
	e = 0
	o = Fn1828(m, b, l1, 1, c+12, e, e, e)
	a = m.M
	f = o
	goto e
f:
	g = 0
	goto g
}
func Fn592(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, d, p, c, e, q, f, g, r, s, t, h, i, j, b int32
	var k, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(n+112)))
	d = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if d != 0 {
	} else {
		p = 0
		c = *(*int32)(unsafe.Add(a, _consts[5]))
		e = *(*int32)(unsafe.Add(a, uint32(c+88)))
		if e == p {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(e+4)))
			if q == 0 {
			} else {
				f = *(*int32)(unsafe.Add(a, _consts[11]))
				g = *(*int32)(unsafe.Add(a, uint32(c+88)))
				if g != 0 {
					s = *(*int32)(unsafe.Add(a, uint32(g+4)))
					t = Fn4470(m, s, f)
					a = m.M
					h = t
				} else {
					r = Fn4470(m, 0, f)
					a = m.M
					h = r
				}
				if h == 0 {
				} else {
					i = 0
					j = c + 88
					b = *(*int32)(unsafe.Add(a, uint32(j)))
					*(*int32)(unsafe.Add(a, uint32(j))) = i
					if b == i {
					} else {
						k = *(*int32)(unsafe.Add(a, uint32(b)))
						if 1073741823 < k {
						} else {
							l = k + -1
							*(*int32)(unsafe.Add(a, uint32(b))) = l
							if l != 0 {
							} else {
								Fn2323(m, b)
								a = m.M
							}
						}
					}
				}
			}
		}
	}
	return d
}
func Fn605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, d, e, i, j, k, t, u, b, l, v, n, w, x, y, c int32
	var o, p, f, h, g, q, r int32
	s = m.G0
	d = s - 16
	m.G0 = d
	e = d + 12
	if l1 != 0 {
		goto e
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if k == i {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if t != 0 {
		f = -1
		goto a
	}
f:
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, j, u, 16896653)
	a = m.M
	h = -1
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
b:
	m.G0 = d + 16
	return h
a:
	h = f
	goto d
e:
	b = Fn3310(m, l1)
	a = m.M
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		h = -1
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19611248 {
		goto g
	}
	if l != 19614240 {
		goto h
	}
g:
	v = Fn1954(m, l0, b, e)
	a = m.M
	c = v
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		f = c
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		f = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = c
	goto a
h:
	n = Fn506(m, l0, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		c = 1
		goto c
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = Fn4474(m, x)
	a = m.M
	if y == 0 {
		c = -1
		goto c
	}
	Fn4479(m)
	a = m.M
	c = w
	goto c
}
func Fn635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, i, j, b, c, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f != 19571784 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 19571784 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	i = *(*int32)(unsafe.Add(a, uint32(h+52)))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return j
b:
	b = 19571624
	c = 19571608
	if l1 != c {
		goto c
	}
	d = c
d:
	if l0 != 19571608 {
		goto e
	}
	e = d
f:
	return e
c:
	d = b
	goto d
e:
	e = b
	goto f
}
func Fn636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d != 19571784 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 19571784 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	g = *(*int32)(unsafe.Add(a, uint32(f+56)))
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return h
b:
	b = 19571608
	if base.B2i32(l0 == b)^base.B2i32(l1 != b) != 0 {
		goto c
	}
	c = b
d:
	return c
c:
	c = 19571624
	goto d
}
func Fn637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, i, j, b, c, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f != 19571784 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 19571784 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	i = *(*int32)(unsafe.Add(a, uint32(h+60)))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return j
b:
	b = 19571608
	if l1 != b {
		goto c
	}
	c = b
d:
	d = 19571608
	if l0 != d {
		goto e
	}
	e = d
f:
	return e
c:
	c = 19571624
	goto d
e:
	e = c
	goto f
}
func Fn683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = Fn2865(m, l0, l1, l2)
	a = m.M
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, _consts[13]))
		*(*int32)(unsafe.Add(a, uint32(b+28))) = c
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b+24))) = d
		e = 16
		f = c + e
		*(*int32)(unsafe.Add(a, uint32(b+20))) = f
		*(*int32)(unsafe.Add(a, uint32(b+e))) = f
		g = 8
		h = *(*int32)(unsafe.Add(a, uint32(c+g)))
		*(*int32)(unsafe.Add(a, uint32(b+g))) = d
		*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	}
	return b
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, p, q, r, c, s, t, u, g, h, v, l, w, n, i, x int32
	var b, d, j, y, z, o, A, B, C, D, E, e, k int32
	if uint32(l2) < 2 {
		goto d
	}
	f = 0
	p = Fn4626(m, 16940060, l2, f, 1)
	a = m.M
	if p == f {
		k = f
		goto b
	}
d:
	if 1 <= l2 {
		goto e
	}
	i = 0
c:
	x = m.G0
	b = x - 48
	m.G0 = b
	d = Fn2952(m, l0)
	a = m.M
	if d != 0 {
		goto f
	}
	e = 0
a:
	m.G0 = b + 48
	k = e
b:
	return k
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = m.G0
	c = r - 16
	m.G0 = c
	s = Fn1789(m, q, c+12)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == 0 {
		g = s
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, u, 16788227)
	a = m.M
	g = -1
g:
	m.G0 = c + 16
	if g != -1 {
		i = g
		goto c
	}
	h = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if l == h {
		n = h
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = w
h:
	if n != 0 {
		k = h
		goto b
	}
	i = -1
	goto c
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(b))) = y
		z = Fn5125(m, 17018115, b)
		a = m.M
		e = z
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if !(2 < i) {
		A = Fn3348(m, o, j, 0)
		a = m.M
		B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16983260
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
		C = Fn5125(m, 17018106, b+16)
		a = m.M
		e = C
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = Fn5125(m, 17018122, b+32)
	a = m.M
	e = E
	goto a
}
func Fn718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, f, d, e int32
	c = base.B2i32(l0 == 19573120)
	a = Fn803(m, l1, c)
	b = m.M
	if c == 0 {
		if a != 0 {
			f = Fn903(m, l0, a)
			b = m.M
			d = *(*int32)(unsafe.Add(b, uint32(a)))
			if 1073741823 < d {
			} else {
				e = d + -1
				*(*int32)(unsafe.Add(b, uint32(a))) = e
				if e != 0 {
				} else {
					Fn2323(m, a)
					b = m.M
				}
			}
			return f
		}
		return a
	}
	return a
}
func Fn769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, c, D, h, i, j, k, E, e, f, l, F, d, n int32
	var o, G, p, b, q, H, r, I, s, g, J, t, u, K, v, L int32
	var w, x, y, z int32
	if l1 != 0 {
		goto g
	}
	Fn4503(m, 16937622, 714)
	a = m.M
c:
	p = -1
h:
	b = p
d:
	if b != -1 {
		goto i
	}
	q = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if r == q {
		s = q
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = I
j:
	if s == 0 {
		goto k
	}
	return 0
a:
	return 19619644
e:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	goto a
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	w = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if b < w {
		goto l
	}
	x = w
m:
	y = v
	z = x
	goto e
k:
	u = l0 + 8
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if K <= -1 {
		goto a
	}
	v = u
	goto f
i:
	g = l0 + 8
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J <= -1 {
		goto a
	}
	t = -1
	if t <= b {
		v = g
		goto f
	}
	y = g
	z = t
	goto e
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&1 == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, C, 16928100)
		a = m.M
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(c)) {
		D = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		b = D * (1 - c&3)
		goto d
	}
	h = 3
	i = int32(uint32(c) >> (uint(h) % 32))
	j = c & h
	k = i<<2 + l1
	E = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = E
	f = k + 4
	l = i + -1
n:
	if 3 < uint32(e) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	d = F | e<<30
	n = l + -1
	if 0 < n {
		e = d
		f = f + -4
		l = n
		goto n
	}
	if d < 0 {
		goto o
	}
	b = d * (1 - j)
	goto d
b:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, G, 16800745)
	a = m.M
	goto c
o:
	if uint32(j) < 2 {
		goto b
	}
	o = -2147483648
	if d == o {
		p = o
		goto h
	}
	goto b
l:
	x = b
	goto m
}
func Fn792(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, d int32
	_ = i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+87))))
	if f&8 != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		d = j
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		h = *(*int32)(unsafe.Add(a, _consts[9]))
		i = Fn4454(m, h, 16920993, b)
		a = m.M
		d = -1
	}
	m.G0 = b + 16
	return d
}
func Fn793(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, d int32
	_ = j
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+87))))
	if f&8 != 0 {
		d = l0 + 16
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[9]))
		j = Fn4454(m, i, 16920993, b)
		a = m.M
		d = h
	}
	m.G0 = b + 16
	return d
}
func Fn795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.M
	var h, i, j, k, b, l, c, d, e, n, o, p, q, r, f, a int32
	if l3 == 0 {
		return l4
	}
	if l1 < l3 {
		a = -1
		goto a
	}
	h = 0
	i = -1
	j = Fn796(m, l0, l1+i, l2, l3, i, 1)
	g = m.M
	if j < h {
		goto c
	}
	k = l4
d:
	b = k + j
	if b != -1 {
		a = b
		goto a
	}
	l = l1 - l3
	c = 0
	if l3 == c {
		f = c
		goto b
	}
	d = l0 + l
	e = l2
	n = l3
e:
	o = int32(*(*uint8)(unsafe.Add(g, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(g, uint32(e))))
	if o != p {
		goto f
	}
	q = 1
	r = n + -1
	if r != 0 {
		d = d + q
		e = e + q
		n = r
		goto e
	}
	f = c
b:
	if f != 0 {
		a = b
		goto a
	}
	a = l4 + l
a:
	return a
c:
	k = h
	goto d
f:
	f = o - p
	goto b
}
func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	f := m.M
	var e, a, c, b, d int32
	if l1 == 0 {
		goto a
	}
	if l3 != 1 {
		goto c
	}
	if l1 != 0 {
		e = int32(*(*uint8)(unsafe.Add(f, uint32(l2))))
		base.MemoryFill(m, l0, e, l1)
		return
	}
a:
	return
c:
	if l2 == l0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	base.MemoryCopy(m, l0, l2, l3)
b:
	if l1 <= l3 {
		goto a
	}
	a = l3
d:
	c = l1 - a
	if a < c {
		goto e
	}
	b = c
f:
	if b == 0 {
		goto g
	}
	base.MemoryCopy(m, l0+a, l0, b)
g:
	d = b + a
	if d < l1 {
		a = d
		goto d
	}
	goto a
e:
	b = a
	goto f
}
func Fn848(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = Fn803(m, l1, 0)
	b = m.M
	if l0 != 19575216 {
		if a != 0 {
			e = Fn903(m, l0, a)
			b = m.M
			c = *(*int32)(unsafe.Add(b, uint32(a)))
			if 1073741823 < c {
			} else {
				d = c + -1
				*(*int32)(unsafe.Add(b, uint32(a))) = d
				if d != 0 {
				} else {
					Fn2323(m, a)
					b = m.M
				}
			}
			return e
		}
		return a
	}
	return a
}
func Fn886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, c, B, h, i, j, k, C, e, f, l, D, d, n int32
	var o, E, p, b, q, F, r, G, s, t, u, v, w, x, H, g int32
	if l1 != 0 {
		goto f
	}
	Fn4503(m, 16937622, 714)
	a = m.M
d:
	p = -1
g:
	b = p
e:
	if b != -1 {
		goto h
	}
	q = 0
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if r == q {
		s = q
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = G
i:
	if s == 0 {
		goto j
	}
	return 0
a:
	return 19619644
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	goto a
j:
	x = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H == x {
		goto a
	}
	g = x
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t == 0 {
		goto a
	}
	u = 0
	if b < u {
		g = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if b < v {
		goto k
	}
	w = v
l:
	g = w
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&1 == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, A, 16928100)
		a = m.M
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(c)) {
		B = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		b = B * (1 - c&3)
		goto e
	}
	h = 3
	i = int32(uint32(c) >> (uint(h) % 32))
	j = c & h
	k = i<<2 + l1
	C = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = C
	f = k + 4
	l = i + -1
m:
	if 3 < uint32(e) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	d = D | e<<30
	n = l + -1
	if 0 < n {
		e = d
		f = f + -4
		l = n
		goto m
	}
	if d < 0 {
		goto n
	}
	b = d * (1 - j)
	goto e
c:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, E, 16800745)
	a = m.M
	goto d
n:
	if uint32(j) < 2 {
		goto c
	}
	o = -2147483648
	if d == o {
		p = o
		goto g
	}
	goto c
k:
	w = b
	goto l
}
func Fn917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, p, q, g, r, s, e, t, u, f, h, d, i, j, c int32
	var k, l, v, n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l1 != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		q = *(*int32)(unsafe.Add(a, uint32(p+64)))
		g = base.B2i32(q != 0)
	} else {
		g = 0
	}
	if g != 0 {
		v = Fn910(m, l0, l1, l2, l3)
		a = m.M
		n = v
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		s = *(*int32)(unsafe.Add(a, uint32(r+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = s
		e = 0
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		u = m.G0
		f = u - 16
		m.G0 = f
		h = l0 + 88
		d = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = e
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
		if d == e {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					Fn2323(m, d)
					a = m.M
				}
			}
		}
		c = Fn3324(m, 16904163, b)
		a = m.M
		if c == 0 {
		} else {
			Fn4458(m, l0, t, c)
			a = m.M
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < k {
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = l
				if l != 0 {
				} else {
					Fn2323(m, c)
					a = m.M
				}
			}
		}
		m.G0 = f + 16
		n = e
	}
	m.G0 = b + 16
	return n
}
func Fn926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, d, e, c, f, g, n, o, h, i, b, j, p int32
	if l0 != 0 {
		d = 19576388
		e = 0
		c = *(*int32)(unsafe.Add(a, _consts[14]))
		f = *(*int32)(unsafe.Add(a, _consts[15]))
		if c&4 == e {
			i = f
		} else {
			g = *(*int32)(unsafe.Add(a, _consts[16]))
			n = *(*int32)(unsafe.Add(a, uint32(g+16)))
			o = *(*int32)(unsafe.Add(a, uint32(g+12)))
			h = n + o
			i = f + h<<2 + (h+3)&-4 + 4
		}
		b = Fn4589(m, i, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = d
			j = *(*int32)(unsafe.Add(a, _consts[17]))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, _consts[17])) = j + 1
			}
			Fn2386(m, b)
			a = m.M
			p = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
			if p&4 == 0 {
			} else {
				Fn2054(m, b, d)
				a = m.M
			}
		}
		if b != 0 {
			*(*int64)(unsafe.Add(a, uint32(b+24))) = 0
			*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
			*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
			*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
			*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
			return b
		}
		return 0
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, l, 16840984)
	a = m.M
	return k
}
func Fn932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b != 19576388 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, d, 16797524)
	a = m.M
	return -1
b:
	if l1 == 0 {
		e = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, e, 16841023)
		a = m.M
		return -1
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	return 0
}
func Fn939(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, d, e, f, j, c, g, k, l, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	if d != 0 {
		e = 17031393
	} else {
		e = 17038680
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if d != 0 {
		f = d
	} else {
		f = 16965554
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	j = m.G0
	c = j - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	g = c + 12
	Fn3245(m, g)
	a = m.M
	k = Fn3325(m, g, 16978686, b)
	a = m.M
	if -1 < k {
		l = Fn3264(m, c+12)
		a = m.M
		h = l
	} else {
		Fn3249(m, c+12)
		a = m.M
		h = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return h
}
func Fn952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f int32
	if l1 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
		}
	}
	d = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, d, b, i, j, k, e, c, l, n int32
	_, _ = g, k
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19578504 {
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		if l1 < e {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0+124)))
			if c == 0 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(c)))
				if l <= l1 {
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(c+l1<<2+4)))
					*(*int32)(unsafe.Add(a, uint32(l2))) = n
				}
			}
		}
		return 0
	}
	g = 0
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1576
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = Fn4459(m, i, j, 16855515, b)
	a = m.M
	m.G0 = b + d
	return -1
}
func Fn1012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, h, e, i, f, j, b, c int32
	g = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	if 0 < g {
		b = 16925058
		goto a
	}
	d = 16924788
	h = *(*int32)(unsafe.Add(a, uint32(l1+72)))
	if 0 < h {
		b = d
		goto a
	}
	e = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	if i < e {
		c = e
		goto b
	}
	f = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	if j < f {
		c = f
		goto b
	}
	b = d
a:
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
c:
	c = 0
b:
	return c
}
func Fn1059(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c != 19579228 {
		f = *(*int32)(unsafe.Add(a, uint32(c+160)))
		m.T0[f].(func(*base.Module, int32))(m, l0)
		a = m.M
		return
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if 99 < uint32(d) {
		Fn2592(m, l0)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = l0
	return
}
func Fn1112(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, j, k, d, e, l, n, o, c, f, p, q, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = *(*int32)(unsafe.Add(a, uint32(i+20)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	d = 12
	e = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	l = *(*int32)(unsafe.Add(a, uint32(e+4)))
	n = *(*int32)(unsafe.Add(a, uint32(l+d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	o = m.G0
	c = o - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	f = c + d
	Fn3245(m, f)
	a = m.M
	p = Fn3325(m, f, 16978577, b)
	a = m.M
	if -1 < p {
		q = Fn3264(m, c+12)
		a = m.M
		g = q
	} else {
		Fn3249(m, c+12)
		a = m.M
		g = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return g
}
func Fn1140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, i, c, j, v, e, k, l, d, n, w, x, o, y, p int32
	var z, q, A, B, C, D, r, E, F, G, s, h, H, b, f, I int32
	var J, K, g int32
	t = 0
	u = m.G0
	i = 16
	c = u - i
	m.G0 = c
	j = 19712964
	v = m.G0
	e = v - i
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if l == t {
		goto c
	}
	d = l
d:
	n = int32(*(*int8)(unsafe.Add(a, uint32(d+38))))
	if 2 < n {
		goto e
	}
	if n == 1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+28)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	o = x & -2
	y = *(*int32)(unsafe.Add(a, uint32(o+120)))
	if uint32(o+y<<1+128) <= uint32(w) {
		goto b
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if p != 0 {
		d = p
		goto d
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	q = z + 3844
f:
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	B = Fn510(m, A, j, e+12)
	a = m.M
	if B != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4462(m, C, j)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	r = 12
	E = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = *(*int32)(unsafe.Add(a, uint32(F+r)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	s = 17018011
	h = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	f = Fn5126(m, s, h)
	a = m.M
	if f < h {
		g = h
		goto a
	}
	if f != 0 {
		goto h
	}
	g = 19619644
a:
	m.G0 = b + 16
	m.G0 = c + 16
	return g
b:
	q = d + 16
	goto f
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	if f == 1 {
		J = Fn5127(m, b+8, b+4)
		a = m.M
		g = J
		goto a
	}
	K = Fn5128(m, b+8, b+4, 0, f)
	a = m.M
	g = K
	goto a
}
func Fn1146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, d, e, s, t, u, f, v, J, w, g, h, K, i, j int32
	var x, k, l, y, z, A, n, B, L, C, o, p, N, q, O, b int32
	var D, P, E, F, G, Q, H, R, S, T, U, V, I int32
	_ = V
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19581728 {
		goto f
	}
	r = 19581728
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto g
	}
	e = c
h:
	if e != r {
		goto i
	}
	h = 1
c:
	if h == 0 {
		i = l0
		goto j
	}
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = K
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19581728 {
		goto k
	}
	x = 19581728
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto l
	}
	l = j
m:
	if l != x {
		goto n
	}
	p = 1
d:
	if p == 0 {
		q = l1
		goto o
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	q = N
o:
	O = m.G0
	b = O - 16
	m.G0 = b
	D = Fn540(m, i, q, 60)
	a = m.M
	if D != 19620436 {
		I = D
		goto p
	}
	P = 0
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, _consts[21])) = F
	if F != 0 {
		goto e
	}
	Fn2323(m, 19620436)
	a = m.M
e:
	G = 4
	Q = *(*int32)(unsafe.Add(a, uint32(q+G)))
	H = 12
	R = *(*int32)(unsafe.Add(a, uint32(Q+H)))
	S = *(*int32)(unsafe.Add(a, uint32(i+G)))
	T = *(*int32)(unsafe.Add(a, uint32(S+H)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16777680
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	V = Fn4454(m, U, 17025835, b)
	a = m.M
	I = P
p:
	m.G0 = b + 16
	return I
a:
	h = g
	goto c
g:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if u < 1 {
		g = t
		goto a
	}
	f = d + 16
	v = u
q:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J == r {
		goto r
	}
	w = v + -1
	if w == 0 {
		g = t
		goto a
	}
	f = f + 4
	v = w
	goto q
s:
	g = 0
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if s != 0 {
		e = s
		goto h
	}
	goto s
r:
	h = 1
	goto c
b:
	p = o
	goto d
l:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if A < 1 {
		o = z
		goto b
	}
	n = k + 16
	B = A
t:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if L == x {
		goto u
	}
	C = B + -1
	if C == 0 {
		o = z
		goto b
	}
	n = n + 4
	B = C
	goto t
v:
	o = 0
	goto b
n:
	y = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if y != 0 {
		l = y
		goto m
	}
	goto v
u:
	p = 1
	goto d
}
func Fn1163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = l0 + 24
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, i, j, k, d, e, f, b int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Fn2357(m, g)
	a = m.M
	switch h + 1 {
	case 0:
		b = c
		goto a
	case 1:
		goto b
	default:
	}
c:
	return 19571608
a:
	return b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = Fn2357(m, k)
	a = m.M
	if d != 0 {
		goto e
	}
	e = 19571624
f:
	if d == -1 {
		goto g
	}
	f = e
h:
	b = f
	goto a
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = Fn2357(m, i)
	a = m.M
	switch j + 1 {
	case 0:
		b = c
		goto a
	case 1:
		goto d
	default:
		goto c
	}
e:
	e = 19571608
	goto f
g:
	f = 0
	goto h
}
func Fn1166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	b = 0
a:
	return b
}
func Fn1180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, B, c, C, i, j, k, l, D, f, g, n, E, d, o int32
	var p, F, q, b, h, G, r, H, s, I, t, J, u, v, w, x int32
	var y, e int32
	if l1 != 0 {
		goto e
	}
	Fn4503(m, 16937622, 714)
	a = m.M
c:
	q = -1
f:
	b = q
d:
	if b != -1 {
		goto g
	}
	h = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if r == h {
		s = h
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = H
h:
	if s != 0 {
		e = h
		goto a
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if I == -1 {
		e = 19619644
		goto a
	}
	t = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = Fn581(m, J)
	a = m.M
	if u < t {
		e = t
		goto a
	}
	v = -1
	w = u + v
	if b < w {
		goto i
	}
	x = w
j:
	if b < -1 {
		goto k
	}
	y = x
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	e = 19619644
a:
	return e
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&1 == 0 {
		B = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, B, 16928100)
		a = m.M
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(c)) {
		C = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		b = C * (1 - c&3)
		goto d
	}
	i = 3
	j = int32(uint32(c) >> (uint(i) % 32))
	k = c & i
	l = j<<2 + l1
	D = *(*int32)(unsafe.Add(a, uint32(l+8)))
	f = D
	g = l + 4
	n = j + -1
m:
	if 3 < uint32(f) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	d = E | f<<30
	o = n + -1
	if 0 < o {
		f = d
		g = g + -4
		n = o
		goto m
	}
	if d < 0 {
		goto n
	}
	b = d * (1 - k)
	goto d
b:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, F, 16800745)
	a = m.M
	goto c
n:
	if uint32(k) < 2 {
		goto b
	}
	p = -2147483648
	if d == p {
		q = p
		goto f
	}
	goto b
i:
	x = b
	goto j
k:
	y = v
	goto l
}
func Fn1189(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	}
	d = l0 + 12
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn1226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var e, f, a, c, g, h, d, i, j int32
	_ = e
	e = 0
	f = m.G0
	a = f - 32
	m.G0 = a
	c = 16
	*(*int32)(unsafe.Add(b, uint32(a+c))) = l4
	*(*int32)(unsafe.Add(b, uint32(a+20))) = l5
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	g = *(*int32)(unsafe.Add(b, _consts[22]))
	h = m.G0
	d = h - c
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a
	i = *(*int32)(unsafe.Add(b, _consts[5]))
	j = Fn910(m, i, g, 16811068, a)
	b = m.M
	m.G0 = d + c
	m.G0 = a + 32
	return j
}
func Fn1233(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, d int32
	c = -552
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	e = Fn5336(m)
	a = m.M
	f = Fn2967(m, l0, b, 1, base.B2i32(l0 == e))
	a = m.M
	if 0 <= f {
		goto d
	}
	return -1
a:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if g != 378 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+148)))
	if h != 379 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+200))) = 380
b:
	d = c + 8
	if d != 0 {
		c = d
		goto c
	}
	goto a
	goto a
}
func Fn1250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, d, b, e, f int32
	if l1 != 0 {
		c = Fn590(m, l1)
		a = m.M
		if c != 0 {
			d = l0 + 12
			b = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = c
			if b == 0 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < e {
				} else {
					f = e + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = f
					if f != 0 {
					} else {
						Fn2323(m, b)
						a = m.M
					}
				}
			}
			return 0
		}
		return -1
	}
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, g, 16926473)
	a = m.M
	return -1
}
func Fn1257(m *base.Module, l0 int32) {
	a := m.M
	var k, i, l, j, L, n, o, N, O, P, p, Q, R, q, b, r int32
	var s, t, c, u, v, w, d, x, y, z, e, A, B, C, f, D int32
	var E, F, g, G, H, I, h, J, K, S, T int32
	k = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	if i == 0 {
	} else {
		l = -4
		j = l0 + l
		L = *(*int32)(unsafe.Add(a, uint32(j)))
		n = L & l
		*(*int32)(unsafe.Add(a, uint32(n))) = i
		o = i + 4
		N = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = N&3 | n
		O = 0
		*(*int32)(unsafe.Add(a, uint32(k))) = O
		P = *(*int32)(unsafe.Add(a, _consts[0]))
		p = P + 3824
		Q = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = Q + -1
		R = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = R & 1
	}
	q = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(q)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			if s != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	t = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = v
			if v != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	w = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(w))) = 0
		x = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = y
			if y != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	z = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = B
			if B != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	C = l0 + 20
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = E
			if E != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	F = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(F)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = H
			if H != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	I = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(I))) = 0
		J = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = K
			if K != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+160)))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1269(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, e, f, k, l, n, d, o, g, p, c, h, q, r, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	f = 4
	k = *(*int32)(unsafe.Add(a, uint32(e+f)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if l&f != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(e+8)))
		d = n
	} else {
		Fn4503(m, 16937735, 96)
		a = m.M
		d = -1
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if 1 < d {
		g = 16835006
	} else {
		g = 17038680
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	p = m.G0
	c = p - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	h = c + 12
	Fn3245(m, h)
	a = m.M
	q = Fn3325(m, h, 17007895, b)
	a = m.M
	if -1 < q {
		r = Fn3264(m, c+12)
		a = m.M
		i = r
	} else {
		Fn3249(m, c+12)
		a = m.M
		i = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return i
}
func Fn1292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, t, u, h, v, e, b, i, w, f, j, k, x, y, z, A int32
	var l, B, C, D, c, n, o, d, p, E, q, F, r, s int32
	_ = D
	if l1 != 0 {
		goto f
	}
	g = l0 + 52
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t != -1 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4467(m, u, 16865336)
	a = m.M
	return -1
c:
	return s
d:
	s = 0
	goto c
f:
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	v = m.G0
	e = v - 16
	m.G0 = e
	b = Fn509(m, l1)
	a = m.M
	if b != 0 {
		goto h
	}
	d = -1
b:
	m.G0 = e + 16
	if d != -1 {
		goto i
	}
	p = 0
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(E+88)))
	if q == p {
		r = p
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = F
j:
	if r != 0 {
		s = -1
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = d
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	goto d
h:
	i = Fn1792(m, b)
	a = m.M
	if i != -1 {
		c = i
		goto e
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if j == w {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if k == 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = Fn4470(m, k, y)
	a = m.M
	if z == x {
		goto a
	}
	Fn4460(m, f)
	a = m.M
	if h != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if A&3 == 2 {
		goto l
	}
	l = 2147483647
m:
	c = l
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		d = c
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		d = c
		goto b
	}
	Fn2323(m, b)
	a = m.M
	d = c
	goto b
a:
	c = -1
	goto e
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	D = Fn4459(m, f, h, 16846570, e)
	a = m.M
	goto a
l:
	l = -2147483648
	goto m
}
func Fn1329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	b = 0
a:
	return b
}
func Fn1399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, b, j, e, k, l, n, c, g, f int32
	h = 0
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16911362
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = m.G0
	e = j - d
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	l = Fn5582(m, k, 16941637, 16823176, b)
	a = m.M
	m.G0 = e + d
	if l < 0 {
		f = h
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		c = n & -2
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
			f = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
			f = c
		}
	}
	m.G0 = b + 16
	return f
}
func Fn1403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, b, j, e, k, l, n, c, g, f int32
	h = 0
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16911336
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = m.G0
	e = j - d
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	l = Fn5582(m, k, 16941637, 16823176, b)
	a = m.M
	m.G0 = e + d
	if l < 0 {
		f = h
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		c = n & -2
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
			f = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
			f = c
		}
	}
	m.G0 = b + 16
	return f
}
func Fn1415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, b, j, e, k, l, n, c, g, f int32
	h = 0
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16911370
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = m.G0
	e = j - d
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	l = Fn5582(m, k, 16941637, 16823176, b)
	a = m.M
	m.G0 = e + d
	if l < 0 {
		f = h
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		c = n & -2
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
			f = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
			f = c
		}
	}
	m.G0 = b + 16
	return f
}
func Fn1431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, c, h, i, j, k, l, e int32
	f = *(*int32)(unsafe.Add(a, _consts[24]))
	if f == 0 {
		goto b
	}
	b = 0
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	i = Fn5582(m, h, 16871310, b, b)
	a = m.M
	m.G0 = c + d
	if !(0 <= i) {
		return -1
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[25]))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[24]))
	if k == 0 {
		e = -1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, l, 16871399)
	a = m.M
	return -1
a:
	return e
c:
	*(*int32)(unsafe.Add(a, _consts[26])) = l1
	*(*int32)(unsafe.Add(a, _consts[25])) = l0
	e = 0
	goto a
}
func Fn1452(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c != 19603868 {
		f = *(*int32)(unsafe.Add(a, uint32(c+160)))
		m.T0[f].(func(*base.Module, int32))(m, l0)
		a = m.M
		return
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if 99 < uint32(d) {
		Fn2592(m, l0)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = l0
	return
}
func Fn1458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, f, j, k, l, n, c, d, e, o, p, g, q, h int32
	_ = n
	if l3 == 0 {
		goto b
	}
	i = m.G0
	b = i - 16
	m.G0 = b
	f = 1
	if l3 == 0 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if j == 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16800183
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = Fn4454(m, l, 16804549, b)
	a = m.M
	c = k
a:
	m.G0 = b + 16
	if c == 0 {
		return 0
	}
b:
	d = l2 & 2147483647
	if uint32(d) < 2 {
		goto c
	}
	e = 0
	o = Fn4626(m, 16800183, d, e, 1)
	a = m.M
	if o == e {
		h = e
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = p
f:
	q = Fn1457(m, l0, g)
	a = m.M
	h = q
d:
	return h
c:
	if d != 0 {
		goto e
	}
	g = 0
	goto f
}
func Fn1467(m *base.Module, l0 int32, l1 int32) float64 {
	i := m.M
	var a, b, c, d, e, f, g, h int64
	var j float64
	if l1 != 0 {
		j = *(*float64)(unsafe.Add(i, uint32(l0)))
		return j
	}
	a = *(*int64)(unsafe.Add(i, uint32(l0)))
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	return base.F64_reinterpret_i64(a<<(uint(b)%64) | a&c<<(uint(d)%64) | (a&e<<(uint(f)%64) | a&g<<(uint(h)%64)) | (int64(uint64(a)>>(uint(h)%64))&g | int64(uint64(a)>>(uint(f)%64))&e | (int64(uint64(a)>>(uint(d)%64))&c | int64(uint64(a)>>(uint(b)%64)))))
}
func Fn1496(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, d, n, g, h, o, p, q, i, r, s, j, b, k int32
	var l, t, u int32
	e = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
	} else {
		f = -4
		d = l0 + f
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		g = n & f
		*(*int32)(unsafe.Add(a, uint32(g))) = c
		h = c + 4
		o = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = o&3 | g
		p = 0
		*(*int32)(unsafe.Add(a, uint32(e))) = p
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		i = q + 3824
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = r + -1
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = s & 1
	}
	j = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+160)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, e, b int32
	c = 19620436
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d == 19604592 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if f&536870912 == 0 {
		b = c
		goto a
	}
b:
	g = Fn1532(m, l0, l1)
	a = m.M
	if g < 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 1
c:
	b = l0
a:
	return b
}
func Fn1540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, j, b, c, l, n, o, d, e, k, f int32
	g = 0
	h = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = Fn1534(m, i, l1, h, g)
	a = m.M
	if j == -2 {
		f = g
		goto b
	}
	if -1 < j {
		e = h
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if b != 0 {
		goto d
	}
	e = 0
c:
	if e != 0 {
		goto e
	}
	k = 19571624
f:
	f = k
b:
	return f
d:
	c = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if c == 19614240 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if l&536870912 != 0 {
		goto a
	}
	n = Fn2866(m, c, 19614240)
	a = m.M
	if n != 0 {
		goto a
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	d = -1
g:
	if d < 0 {
		f = 0
		goto b
	}
	e = d
	goto c
a:
	o = Fn1989(m, b, l1)
	a = m.M
	d = o
	goto g
e:
	k = 19571608
	goto f
}
func Fn1552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, l, g, n, b, c, h, o, i, p, j, k, q int32
	d = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != -1 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	g = l & -2
	n = *(*int32)(unsafe.Add(a, uint32(f+28)))
	b = Fn989(m, g, n-g+-128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	if -1 < b {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	return 19619644
a:
	if 0 < c {
		k = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	i = o & -2
	p = *(*int32)(unsafe.Add(a, uint32(h+28)))
	j = Fn989(m, i, p-i+-128)
	a = m.M
	if 0 <= j {
		k = j
		goto b
	}
	return 19619644
b:
	q = Fn1784(m, k)
	a = m.M
	return q
}
func Fn1559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, b, j, e, k, l, n, o, c, g, f int32
	h = 0
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16911378
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = m.G0
	e = j - d
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	l = Fn5582(m, k, 16941637, 16823176, b)
	a = m.M
	m.G0 = e + d
	if l < 0 {
		f = h
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		o = *(*int32)(unsafe.Add(a, uint32(n)))
		c = o & -2
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
			f = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
			f = c
		}
	}
	m.G0 = b + 16
	return f
}
func Fn1575(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e int32
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if uint32(b) < 2 {
	} else {
		c = d + b&4095<<3
		e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
		if e != l0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 0
		}
		*(*int32)(unsafe.Add(a, uint32(l0+72))) = 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0+68))) = l1
	return
}
func Fn1611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, b, j, e, k, l, c, g, f int32
	h = 0
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16943129
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = m.G0
	e = j - d
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	l = Fn5582(m, k, 16941637, 16823176, b)
	a = m.M
	m.G0 = e + d
	if l < 0 {
		f = h
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
			f = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
			f = c
		}
	}
	m.G0 = b + 16
	return f
}
func Fn1617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, f, u, v, i, w, c, d, x, y, j, b, k, l, n, o int32
	var p, g, q, z, r, A, h, e, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if t != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f == 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	i = 0
d:
	if i != 0 {
		goto a
	}
b:
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if d == w {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = y + -1
	Fn2386(m, d)
	a = m.M
	b = d
f:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(l+3836)))
	o = n + 4
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	q = b + -4
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p | z&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k
	r = l + 3824
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	h = b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = h
	if h == 0 {
		return 0
	}
a:
	e = Fn1581(m, l0)
	a = m.M
	if e != 0 {
		goto h
	}
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(f+4)))
	v = *(*int32)(unsafe.Add(a, uint32(u+64)))
	i = base.B2i32(v != 0)
	goto d
e:
	j = Fn4588(m, 19611248)
	a = m.M
	if j != 0 {
		b = j
		goto f
	}
	Fn1928(m, 19614452)
	a = m.M
	h = 0
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
i:
	return e
}
func Fn1644(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, d, e, f, k, c, g, l, n, h int32
	var o, p int64
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(j+12)))
	e = Fn9547(m, d, 46)
	a = m.M
	if e != 0 {
		f = e + 1
	} else {
		f = d
	}
	o = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	p = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	k = m.G0
	c = k - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	g = c + 12
	Fn3245(m, g)
	a = m.M
	l = Fn3325(m, g, 17017920, b)
	a = m.M
	if -1 < l {
		n = Fn3264(m, c+12)
		a = m.M
		h = n
	} else {
		Fn3249(m, c+12)
		a = m.M
		h = 0
	}
	m.G0 = c + 48
	m.G0 = b + 32
	return h
}
func Fn1651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, c, g, j, h, k, b, d, l, n, o, e int32
	var p, q int64
	f = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	p = *(*int64)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int64)(unsafe.Add(a, uint32(l0+12)))
	g = 16
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(c+g))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	h = 17019381
	k = m.G0
	b = k - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn5126(m, h, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			l = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
			if d != 1 {
				o = Fn5128(m, b+8, b+4, 0, d)
				a = m.M
				e = o
			} else {
				n = Fn5127(m, b+8, b+4)
				a = m.M
				e = n
			}
		} else {
			e = 19619644
		}
	}
	m.G0 = b + 16
	m.G0 = c + 32
	return e
}
func Fn1665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, x, p, y, i, z, q, A, b, B, f, g, C, D int32
	var d, E, r, h, s, t, c, F, u, v, j, k, w, e, G int32
	_, _ = E, F
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	o = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if o == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == 0 {
		goto c
	}
	i = 1
d:
	if i != 0 {
		goto e
	}
	return 19620436
b:
	G = Fn1784(m, 0)
	a = m.M
	return G
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	q = Fn581(m, z)
	a = m.M
	if q != -1 {
		goto f
	}
	return 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(n+56)))
	if p == 0 {
		i = 0
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	i = base.B2i32(y != 0)
	goto d
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = q - A
	if b < 0 {
		goto b
	}
	if 1029 < uint32(b+5) {
		goto g
	}
	e = b<<4 + 19674560
a:
	return e
g:
	if 2147483646 < uint32(b+1073741823) {
		goto h
	}
	B = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	if g == B {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = D + -1
	Fn2386(m, g)
	a = m.M
	h = g
j:
	s = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ s - s
	t = 8
	*(*int32)(unsafe.Add(a, uint32(h+t))) = int32(uint32(b)>>30)&2 | t
	e = h
	goto a
h:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto k
	}
	F = Fn4493(m)
	a = m.M
	e = 0
	goto a
i:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		E = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	r = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = r + 1
l:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto j
k:
	u = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	v = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = v + 1
m:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	j = c + 12
	k = b ^ u - u
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = k & 1073741823
	w = int32(uint32(k) >> 30)
	if w != 0 {
		j = j + 4
		k = w
		goto n
	}
	e = c
	goto a
}
func Fn1674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, i, j, k, l, f, c, n, g, o, h, p, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if b == 0 {
		goto a
	}
	e = 4
	i = *(*int32)(unsafe.Add(a, uint32(b+e)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&e == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if k < 1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	f = Fn1675(m, l0, l, l3)
	a = m.M
	if f != 0 {
		d = f
		goto b
	}
	c = 0
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	g = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if g == c {
		h = c
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = o
c:
	if h != 0 {
		d = c
		goto b
	}
a:
	p = Fn1673(m, l1, 0, l2, l3)
	a = m.M
	d = p
b:
	return d
}
func Fn1694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, c, b, h, i, j, k, l, n, o, p, q int32
	_, _, _ = f, j, l
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if e&2 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if uint32(l1) < uint32(k) {
			p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
			q = *(*int32)(unsafe.Add(a, uint32(p+l1<<2)))
			return q
		}
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[35]))
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4458(m, o, n, 19697728)
		a = m.M
		return 0
	}
	f = 0
	g = m.G0
	c = 16
	b = g - c
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 415
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = Fn4459(m, h, i, 16855515, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn1705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, o, d, b, p, q, r, e, f, g, c, h, i, j int32
	var s int32
	_, _ = n, r
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if l&2 != 0 {
		e = 0
		if l1 < e {
			c = e
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			if l1 < f {
				g = l1
			} else {
				g = f
			}
			c = g
		}
		if l2 < c {
			j = c
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			if l2 < h {
				i = l2
			} else {
				i = h
			}
			j = i
		}
		s = Fn1703(m, l0, c, j)
		a = m.M
		return s
	}
	n = 0
	o = m.G0
	d = 16
	b = o - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 768
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = Fn4459(m, p, q, 16855515, b)
	a = m.M
	m.G0 = b + d
	return 0
}
func Fn1719(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, j, k, d, b, l, n, o, e, c, f, g int32
	_, _ = j, o
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&2 != 0 {
		goto c
	}
b:
	j = 0
	k = m.G0
	d = 16
	b = k - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3235
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = Fn4459(m, l, n, 16855515, b)
	a = m.M
	m.G0 = b + d
	return -1
c:
	e = 0
	c = Fn1720(m, l0, e, e)
	a = m.M
	if c == 0 {
		return -1
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	return 0
}
func Fn1736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, c, k, g, h, i, j, d int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b+-1 < e {
		d = e
		goto a
	}
	f = b
	c = b<<2 + -4
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = *(*int32)(unsafe.Add(a, uint32(k+c)))
	if g == 0 {
		goto c
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		d = h
		goto a
	}
c:
	i = 0
	j = f + -1
	if i < j {
		f = j
		c = c + -4
		goto b
	}
	d = i
a:
	return d
}
func Fn1765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, u, i, f, v, c, d, b, j, k, l, e, n, w, o, x int32
	var p, q, r, y, g, s, t int32
	_ = x
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	i = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(u <= f) {
		*(*int32)(unsafe.Add(a, uint32(i))) = f + 1
		v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(v+f<<2))) = l1
		return 19619644
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = d + 1
	if c < b {
		goto a
	}
	if c < 33 {
		goto e
	}
	if b < c>>1 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(y+d<<2))) = l1
	g = 0
c:
	s = g
f:
	if s < 0 {
		goto g
	}
	t = 19619644
h:
	return t
a:
	j = -4
	k = (d + b>>3 + 7) & j
	if k-b < 1 {
		goto i
	}
	l = k
j:
	if b != 0 {
		goto k
	}
	e = 0
l:
	if 536870911 < uint32(e) {
		goto m
	}
	n = l0 + 12
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	o = Fn2581(m, w, e<<2)
	a = m.M
	if o != 0 {
		goto n
	}
m:
	if c <= b {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	goto b
i:
	l = d&j + 4
	goto j
k:
	e = l
	goto l
o:
	x = Fn4493(m)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		g = -1
		goto c
	}
	q = -1
	r = p + q
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		g = q
		goto c
	}
	Fn2323(m, l1)
	a = m.M
	s = -1
	goto f
g:
	t = 0
	goto h
}
func Fn1776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, B, c, C, g, h, i, j, D, e, f, k, E, d, l int32
	var n, F, o, b, p, G, q, H, r, s, t, u, v, w, x, y int32
	if l1 != 0 {
		goto g
	}
	Fn4503(m, 16937622, 714)
	a = m.M
c:
	o = -1
h:
	b = o
d:
	if b != -1 {
		goto i
	}
	p = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if q == p {
		r = p
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = H
j:
	if r == 0 {
		goto k
	}
	return 0
a:
	return 19619644
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if b < w {
		goto l
	}
	x = w
m:
	y = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u == 0 {
		goto a
	}
	v = u
	goto f
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if s == 0 {
		goto a
	}
	t = -1
	if t <= b {
		v = s
		goto f
	}
	y = t
	goto e
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&1 == 0 {
		B = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, B, 16928100)
		a = m.M
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(c)) {
		C = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		b = C * (1 - c&3)
		goto d
	}
	g = 3
	h = int32(uint32(c) >> (uint(g) % 32))
	i = c & g
	j = h<<2 + l1
	D = *(*int32)(unsafe.Add(a, uint32(j+8)))
	e = D
	f = j + 4
	k = h + -1
n:
	if 3 < uint32(e) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	d = E | e<<30
	l = k + -1
	if 0 < l {
		e = d
		f = f + -4
		k = l
		goto n
	}
	if d < 0 {
		goto o
	}
	b = d * (1 - i)
	goto d
b:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, F, 16800745)
	a = m.M
	goto c
o:
	if uint32(i) < 2 {
		goto b
	}
	n = -2147483648
	if d == n {
		o = n
		goto h
	}
	goto b
l:
	x = b
	goto m
}
func Fn1779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, B, c, C, g, h, i, j, D, e, f, k, E, d, l int32
	var n, F, o, b, p, G, q, H, r, s, t, u, v, I, w, x int32
	var y int32
	if l1 != 0 {
		goto g
	}
	Fn4503(m, 16937622, 714)
	a = m.M
c:
	o = -1
h:
	b = o
d:
	if b != -1 {
		goto i
	}
	p = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if q == p {
		r = p
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = H
j:
	if r == 0 {
		goto k
	}
	return 0
a:
	return 19619644
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	goto a
f:
	I = *(*int32)(unsafe.Add(a, uint32(v+8)))
	w = I + -1
	if b < w {
		goto l
	}
	x = w
m:
	y = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u == 0 {
		goto a
	}
	v = u
	goto f
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if s == 0 {
		goto a
	}
	t = -1
	if t <= b {
		v = s
		goto f
	}
	y = t
	goto e
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&1 == 0 {
		B = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, B, 16928100)
		a = m.M
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(c)) {
		C = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		b = C * (1 - c&3)
		goto d
	}
	g = 3
	h = int32(uint32(c) >> (uint(g) % 32))
	i = c & g
	j = h<<2 + l1
	D = *(*int32)(unsafe.Add(a, uint32(j+8)))
	e = D
	f = j + 4
	k = h + -1
n:
	if 3 < uint32(e) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	d = E | e<<30
	l = k + -1
	if 0 < l {
		e = d
		f = f + -4
		k = l
		goto n
	}
	if d < 0 {
		goto o
	}
	b = d * (1 - i)
	goto d
b:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, F, 16800745)
	a = m.M
	goto c
o:
	if uint32(i) < 2 {
		goto b
	}
	n = -2147483648
	if d == n {
		o = n
		goto h
	}
	goto b
l:
	x = b
	goto m
}
func Fn1796(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, c int32
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&1 != 0 {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
		c = base.B2i32(i&3 == 0)
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = *(*int32)(unsafe.Add(a, _consts[9]))
		h = Fn4454(m, g, 16954318, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn1797(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, c int32
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&1 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		c = base.B2i32(i&3 == 2)
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = *(*int32)(unsafe.Add(a, _consts[9]))
		h = Fn4454(m, g, 16954318, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn1798(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, c int32
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&1 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		c = base.B2i32(i&3 == 1)
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = *(*int32)(unsafe.Add(a, _consts[9]))
		h = Fn4454(m, g, 16954318, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn1800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, c int32
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&1 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1 - i&3
		c = 0
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = *(*int32)(unsafe.Add(a, _consts[9]))
		h = Fn4454(m, g, 16954299, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn1804(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, f, c, g, h, d, a, k, i, j int32
	b = l0 + 8
	f = *(*int32)(unsafe.Add(e, uint32(b)))
	c = int32(uint32(f) >> 3)
	if c == 0 {
		goto a
	}
	g = 3
	h = c << 2
	d = c<<(uint(g)%32) | f&g
	a = 0
b:
	k = *(*int32)(unsafe.Add(e, uint32(b+h+a)))
	if k != 0 {
		goto c
	}
	i = a + -4
	if h+i != 0 {
		d = d + -8
		a = i
		goto b
	}
	j = 1
d:
	*(*int32)(unsafe.Add(e, uint32(b))) = j
a:
	return l0
c:
	if a == 0 {
		goto a
	}
	j = d
	goto d
}
func Fn1826(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var g, a, b, h, c, i, e, j, f int32
	g = m.G0
	a = g - 16
	m.G0 = a
	if l1 != 10 {
		c = 0
		i = Fn1828(m, l0, l1, 1, a+12, c, c, c)
		d = m.M
		e = i
	} else {
		b = 0
		h = Fn1827(m, l0, a+12, b, b, b)
		d = m.M
		e = h
	}
	j = *(*int32)(unsafe.Add(d, uint32(a)+12))
	m.G0 = a + 16
	if e == -1 {
		f = 0
	} else {
		f = j
	}
	return f
}
func Fn1830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var h, a, c, i, d, j, e, k, f, g int32
	h = m.G0
	a = h - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	if l3 != 10 {
		d = 0
		j = Fn1828(m, l2, l3, l4, d, d, l0, a+12)
		b = m.M
		e = j
	} else {
		c = 0
		i = Fn1827(m, l2, c, c, l0, a+12)
		b = m.M
		e = i
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+12))
	m.G0 = a + 16
	f = 0
	if e < f {
		g = f
	} else {
		g = k
	}
	return g
}
func Fn1842(m *base.Module, l0 int32) {
	a := m.M
	var e, l, f, c, g, d, n, h, i, o, p, q, j, r, s, t int32
	var b, k, u int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e&4 == 0 {
		goto b
	}
	l = Fn4585(m, l0)
	a = m.M
	if l == 0 {
		goto a
	}
	f = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto a
	}
	g = -4
	d = l0 + g
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	h = n & g
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	i = c + 4
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o&3 | h
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	j = q + 3824
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r + -1
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s & 1
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < t {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
c:
	return
b:
	if 15 < uint32(e) {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if !(99 < uint32(k)) {
		u = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		*(*int32)(unsafe.Add(a, uint32(l0))) = u
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = k + 1
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = l0
		return
	}
d:
	Fn2592(m, l0)
	a = m.M
	return
}
func Fn1875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, e, g, h, c int32
	f = m.G0
	b = f - 16
	m.G0 = b
	d = -1
	e = Fn1806(m, l0, b+12, 4, 19)
	a = m.M
	if e < 0 {
		c = d
	} else {
		if uint32(e) < 5 {
			h = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(l1))) = h
			c = 0
		} else {
			g = *(*int32)(unsafe.Add(a, _consts[1]))
			Fn4467(m, g, 16801268)
			a = m.M
			c = d
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, e, f, h, c int32
	var i int64
	g = m.G0
	b = g - 16
	m.G0 = b
	d = -1
	e = 8
	f = Fn1806(m, l0, b+e, e, 19)
	a = m.M
	if f < 0 {
		c = d
	} else {
		if uint32(f) < 9 {
			i = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l1))) = i
			c = 0
		} else {
			h = *(*int32)(unsafe.Add(a, _consts[1]))
			Fn4467(m, h, 16801141)
			a = m.M
			c = d
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1877(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, e, g, h, c int32
	f = m.G0
	b = f - 16
	m.G0 = b
	d = -1
	e = Fn1806(m, l0, b+12, 4, 31)
	a = m.M
	if e < 0 {
		c = d
	} else {
		if uint32(e) < 5 {
			h = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(l1))) = h
			c = 0
		} else {
			g = *(*int32)(unsafe.Add(a, _consts[1]))
			Fn4467(m, g, 16801222)
			a = m.M
			c = d
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, e, f, h, c int32
	var i int64
	g = m.G0
	b = g - 16
	m.G0 = b
	d = -1
	e = 8
	f = Fn1806(m, l0, b+e, e, 31)
	a = m.M
	if f < 0 {
		c = d
	} else {
		if uint32(f) < 9 {
			i = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l1))) = i
			c = 0
		} else {
			h = *(*int32)(unsafe.Add(a, _consts[1]))
			Fn4467(m, h, 16801095)
			a = m.M
			c = d
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, p, q, r, s, t, d, e, u, v, i, c, w, j, f int32
	var b, k, l, n, o int32
	_, _ = s, w
	g = 0
	if !(g < l1) {
		h = 0
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, p, 16884337)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l2))) = h
		return h
	}
	if l1 < 536870909 {
		goto c
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, r, 16845704)
	a = m.M
	b = q
a:
	if b == 0 {
		n = g
		o = 0
		goto d
	}
	if l0 == 0 {
		goto e
	}
	k = b + 8
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 2 - l&3 | l&-8
e:
	n = b + 12
	o = b
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	return o
c:
	s = base.B2i32(1 < uint32(l1))
	if 1 < uint32(l1) {
		goto b
	}
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if e == t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = v + -1
	Fn2386(m, e)
	a = m.M
	f = e
f:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l1<<3 | base.B2i32(l1 == 0)
	b = f
	goto a
b:
	if 1 < uint32(l1) {
		goto g
	}
	i = 1
h:
	c = Fn2589(m, i<<2+12)
	a = m.M
	if c == 0 {
		w = Fn4493(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	j = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = j + 1
i:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto f
g:
	i = l1
	goto h
}
func Fn1884(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, f, d, g, h, e, a, k, i, j, l int32
	c = l0 + 8
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	d = int32(uint32(f) >> 3)
	if d == 0 {
		goto a
	}
	g = 3
	h = d << 2
	e = d<<(uint(g)%32) | f&g
	a = 0
b:
	k = *(*int32)(unsafe.Add(b, uint32(c+h+a)))
	if k != 0 {
		goto c
	}
	i = a + -4
	if h+i != 0 {
		e = e + -8
		a = i
		goto b
	}
	j = 1
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = j
a:
	l = Fn1803(m, l0)
	b = m.M
	return l
c:
	if a == 0 {
		goto a
	}
	j = e
	goto d
}
func Fn1891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, h, i, j, k, l, e, n, f, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = 19620436
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&1 == 0 {
		c = d
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
		if k&1 == 0 {
			c = d
		} else {
			l = Fn1851(m, l0, l1, b+12)
			a = m.M
			e = 0
			n = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if l < e {
				f = e
			} else {
				f = n
			}
			c = f
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, c, g, a, e, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = Fn1934(m, l0, l1, l2, c+12)
	b = m.M
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if a != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(a)))
		if e < 1073741824 {
			*(*int32)(unsafe.Add(b, uint32(a))) = e + 1
			d = a
		} else {
			d = a | 1
		}
	} else {
		d = 1
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	m.G0 = c + 16
	return g
}
func Fn1937(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, c, t, J, K, u, v, w, x, i, L, N, b, j, k, O int32
	var y, P, z, Q, A, B, R, S, e, f, l, T, C, U, g, n int32
	var D, E, V, h, o, F, G, W, p, q, r, d, H, X, Y, Z int32
	var s int32
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	t = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+6))))
	if K != 0 {
		s = t
		goto c
	}
e:
	u = c + 12
	v = c + 8
	w = 4
	x = c + w
	i = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	if i == 19614240 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if L&536870912 != 0 {
		goto b
	}
	N = Fn2866(m, i, 19614240)
	a = m.M
	if N != 0 {
		goto b
	}
	H = 0
f:
	if H == 0 {
		s = t
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if Z&16 != 0 {
		goto e
	}
	s = 0
c:
	m.G0 = c + 16
	return s
b:
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if j == 0 {
		goto g
	}
	k = 0
	if b < k {
		d = k
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if O <= b {
		d = k
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	z = j + 4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	A = 2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(z+Q<<(uint(A)%32)+b))))
	R = *(*int32)(unsafe.Add(a, uint32(int32(int64(y)+int64(int32(1)<<(uint(P)%32)))+B<<3+20)))
	S = *(*int32)(unsafe.Add(a, uint32(z+B<<(uint(A)%32))))
	p = b
	q = S
	r = R
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = p + 1
	if v == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = r
h:
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = q
i:
	d = 1
a:
	H = d
	goto f
g:
	e = 0
	if b < e {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	l = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if l <= b {
		d = e
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	C = int32(int64(f)+int64(int32(1)<<(uint(T)%32))) + 20
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	if U == 0 {
		goto j
	}
	g = C + b<<3
	n = b
k:
	D = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if D != 0 {
		goto l
	}
	E = n + 1
	if l != E {
		g = g + 8
		n = E
		goto k
	}
	d = e
	goto a
j:
	h = C + b*12
	o = b
m:
	F = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if F != 0 {
		goto n
	}
	G = o + 1
	if l != G {
		h = h + 12
		o = G
		goto m
	}
	d = e
	goto a
l:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	p = n
	q = D
	r = V
	goto d
n:
	W = *(*int32)(unsafe.Add(a, uint32(h+4)))
	p = o
	q = F
	r = W
	goto d
}
func Fn1981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, l, g, b, H, f, j, I, J, K, L, k, N, n, o, d int32
	var O, p, q, P, r, Q, s, t, R, u, v, w, x, S, c, y int32
	var z, A, B, h, C, D, T, U, e, V, E, F, W, i int32
	_ = R
	G = m.G0
	l = 16
	g = G - l
	m.G0 = g
	b = g + 12
	H = m.G0
	f = H - l
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if I&32 != 0 {
		goto g
	}
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
h:
	if j == 19614240 {
		goto i
	}
	J = Fn2866(m, j, 19614240)
	a = m.M
	if J == 0 {
		goto j
	}
i:
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, K, 16855102)
	a = m.M
	c = -1
a:
	m.G0 = f + 16
	if c != 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < y {
		i = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + 1
	i = l2
b:
	m.G0 = g + 16
	return i
k:
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = W
	goto b
g:
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if L != 0 {
		goto m
	}
	k = 0
	if b == k {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c = k
	goto a
j:
	Fn4503(m, 16937485, 3288)
	a = m.M
	c = -1
	goto a
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N != 19646544 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if n != -1 {
		x = n
		goto f
	}
n:
	o = Fn2347(m, l1)
	a = m.M
	if o != -1 {
		x = o
		goto f
	}
	d = Fn4477(m)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	if O == p {
		goto o
	}
	Fn4456(m, d)
	a = m.M
c:
	w = -1
	if b == 0 {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c = w
	goto a
f:
	S = Fn1978(m, l0, l1, x, b)
	a = m.M
	c = S
	goto a
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q != 19614240 {
		goto p
	}
	s = 17017318
	t = p
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	R = Fn4454(m, t, s, f)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
	goto c
p:
	P = Fn2866(m, q, 19614240)
	a = m.M
	if P != 0 {
		goto r
	}
	r = 17017359
s:
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	s = r
	t = Q
	goto q
r:
	r = 17017318
	goto s
l:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = A + 88
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = z
	if h == z {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	e = Fn903(m, U, l1)
	a = m.M
	if e == T {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Fn4458(m, A, V, e)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	i = 0
	goto b
}
func Fn1996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, q, i, d, e, j, k, l, f, n, r, o, g, h, s, t int32
	var u, p, b, v, w, x, y int32
	_, _ = t, x
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+87))))
	if q&32 != 0 {
		goto c
	}
	if c == 19614240 {
		goto d
	}
	i = 19614240
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto e
	}
	e = c
f:
	if e != i {
		goto g
	}
	h = 1
b:
	if h == 0 {
		goto h
	}
d:
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, s, 16789825)
	a = m.M
	return -1
c:
	y = Fn1997(m, l0, l1, l2)
	a = m.M
	return y
h:
	t = 0
	u = m.G0
	p = 16
	b = u - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4161
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn4459(m, v, w, 16855515, b)
	a = m.M
	m.G0 = b + p
	return -1
a:
	h = g
	goto b
e:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l < 1 {
		g = k
		goto a
	}
	f = d + 16
	n = l
i:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == i {
		goto j
	}
	o = n + -1
	if o == 0 {
		g = k
		goto a
	}
	f = f + 4
	n = o
	goto i
k:
	g = 0
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto f
	}
	goto k
j:
	h = 1
	goto b
}
func Fn2039(m *base.Module, l0 int32) {
	a := m.M
	var b, i, c, d, e, f, g, j, h, k int32
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = -1
	b = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, _consts[0]))
		d = *(*int32)(unsafe.Add(a, uint32(c+3836)))
		e = d + 4
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(f))) = b
		g = l0 + -4
		j = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = f | j&3
		h = c + 3824
		k = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = k + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		*(*int32)(unsafe.Add(a, uint32(e))) = b
	}
	return
}
func Fn2128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	b = 0
a:
	return b
}
func Fn2138(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, d, k, s, t, l, h, u, f, e, v, b, g, w, i, n int32
	var x, y, z, o, p, j, q, A, B, c int32
	_, _, _, _ = x, y, A, B
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k+85))))
	if s&8 == r {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(k+28)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	if l != 0 {
		goto d
	}
c:
	h = 0
	u = Fn889(m, d, l0, h, h, h)
	a = m.M
	return u
d:
	f = 0
	e = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, f, f)
	a = m.M
	v = m.G0
	b = v - 64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if e != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if w != 0 {
		c = 0
		goto a
	}
f:
	i = 0
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	if l0 == i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	x = Fn4459(m, d, n, 16854222, b+16)
	a = m.M
	c = i
a:
	m.G0 = b + 64
	return c
e:
	if g == 0 {
		c = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if z == 0 {
		c = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if l0 == j {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	A = Fn4489(m, d, q, 16794399, b+48)
	a = m.M
	c = j
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	y = Fn4459(m, d, n, 16854176, b)
	a = m.M
	c = i
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	B = Fn4489(m, d, q, 16794356, b+32)
	a = m.M
	c = j
	goto a
}
func Fn2193(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if b&1 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if d&1 == 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, e, 16795957)
	a = m.M
	return -1
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if f == 0 {
		g = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, g, 16874523)
		a = m.M
		return -1
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	return i
}
func Fn2198(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, b, c, e, i, j, f int32
	d = 4
	g = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if h&d == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
		goto a
	}
	if 1 <= b {
		goto b
	}
	return 1
a:
	return 0
b:
	c = l0 + 16
	e = b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if j != 19636064 {
		goto a
	}
	f = e + -1
	if f != 0 {
		c = c + 4
		e = f
		goto c
	}
	return 1
}
func Fn2203(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, i, d, b, e, j, k, f, l, g int32
	c = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 1 <= d {
		goto b
	}
	return 1
a:
	return 0
b:
	b = l0 + 16
	e = d
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j+4)))
	f = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if f == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+132)))
	if l == 0 {
		goto a
	}
	g = e + -1
	if g != 0 {
		b = b + 4
		e = g
		goto c
	}
	return 1
}
func Fn2223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if d&1 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if f&1 == 0 {
		goto b
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, h, 16795957)
	a = m.M
	return g
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if b == 0 {
		return 19619644
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
c:
	return b
}
func Fn2299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if g < 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h == 0 {
		goto a
	}
c:
	d = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	if d != 0 {
		b = d
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
		goto d
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto b
	}
d:
	b = 0
b:
	return b
}
func Fn2308(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, d, n, g, h, o, p, q, i, r, s, j, b, k int32
	var l, t, u int32
	e = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
	} else {
		f = -4
		d = l0 + f
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		g = n & f
		*(*int32)(unsafe.Add(a, uint32(g))) = c
		h = c + 4
		o = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = o&3 | g
		p = 0
		*(*int32)(unsafe.Add(a, uint32(e))) = p
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		i = q + 3824
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = r + -1
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = s & 1
	}
	j = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+160)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn2314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, t, c, u, d, e, v, w, i, b, j, k, l, n, o, f int32
	var p, x, q, y, g, r, s int32
	h = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	if c == h {
		goto a
	}
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if e == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = w + -1
	Fn2386(m, e)
	a = m.M
	b = e
c:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(k+3836)))
	n = l + 4
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	p = b + -4
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o | x&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	q = k + 3824
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	g = b
d:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	if g == 0 {
		goto e
	}
	return c
a:
	return 0
b:
	i = Fn4588(m, 19611248)
	a = m.M
	if i != 0 {
		b = i
		goto c
	}
	Fn1928(m, 19614452)
	a = m.M
	g = 0
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
}
func Fn2319(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, a int32
	b = 1
	if uint32(l0) < 256 {
		a = b
	} else {
		if l0 == -842150451 {
			a = b
		} else {
			if l0 == -572662307 {
				a = b
			} else {
				if l0 == -33686019 {
					a = b
				} else {
					if 4294967039 < uint32(l0) {
						a = b
					} else {
						c = *(*int32)(unsafe.Add(d, uint32(l0+4)))
						if uint32(c) < 256 {
							a = b
						} else {
							if c == -842150451 {
								a = b
							} else {
								if c == -572662307 {
									a = b
								} else {
									if c == -33686019 {
										a = b
									} else {
										a = base.B2i32(4294967039 < uint32(c))
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn2326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f, g int32
	_ = g
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = l1
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < b {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		c = *(*int32)(unsafe.Add(a, _consts[36]))
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, _consts[37]))
			g = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0, 0, f)
			a = m.M
		}
		return l0
	}
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	e = Fn1228(m, d)
	a = m.M
	return e
}
func Fn2327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, c, f, g int32
	_ = g
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = l1
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < b {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		c = *(*int32)(unsafe.Add(a, _consts[36]))
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, _consts[37]))
			g = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0, 0, f)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = l2
		return l0
	}
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	e = Fn1228(m, d)
	a = m.M
	return e
}
func Fn2328(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, c, d, h, i int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b = Fn2589(m, e)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		d = *(*int32)(unsafe.Add(a, _consts[36]))
		if d == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, _consts[37]))
			i = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 0, h)
			a = m.M
		}
		return b
	}
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	g = Fn1228(m, f)
	a = m.M
	return g
}
func Fn2330(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, f, g, h, e, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if c == 0 {
		goto a
	}
	d = b + 85
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f&64 == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-4))))
	if g&1 != 0 {
		goto a
	}
b:
	m.T0[c].(func(*base.Module, int32))(m, l0)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h&64 == 0 {
		goto a
	}
	e = l0 + -4
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i | 1
a:
	return
}
func Fn2348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, i, d, j, k, e, l, b, n, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if c == 0 {
		d = Fn9540(m, l1)
		a = m.M
		if -1 < d {
			e = 0
			l = Fn3308(m, l1, d, 1, e, e)
			a = m.M
			b = l
		} else {
			j = 0
			k = *(*int32)(unsafe.Add(a, _consts[1]))
			Fn4467(m, k, 16876201)
			a = m.M
			b = j
		}
		if b != 0 {
			n = Fn2349(m, l0, b)
			a = m.M
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = g
				if g != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			return n
		}
		return 0
	}
	i = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return i
}
func Fn2351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, d, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn2352(m, l0, l1, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			if e != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return g
}
func Fn2360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, d, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn2340(m, l0, l1, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			if e != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return g
}
func Fn2411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, g, h, i, d, j, e, f int32
	_ = h
	c = *(*int32)(unsafe.Add(a, _consts[36]))
	if c == 0 {
		goto a
	}
	b = 0
	g = *(*int32)(unsafe.Add(a, _consts[37]))
	h = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, 2, g)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	d = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if d == b {
		e = b
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = j
b:
	if e != 0 {
		f = -1
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, _consts[37])) = l1
	*(*int32)(unsafe.Add(a, _consts[36])) = l0
	f = 0
c:
	return f
}
func Fn2440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, d, g, h, i, j, k, l int32
	var n, o int64
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n + 1
	c = *(*int32)(unsafe.Add(a, _consts[38]))
	if c == e {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = f + 8
		g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		if g != 0 {
		} else {
			h = 1
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(h)
			i = *(*int32)(unsafe.Add(a, uint32(l0)))
			o = *(*int64)(unsafe.Add(a, uint32(i)))
			j = 0
			k = *(*int32)(unsafe.Add(a, _consts[39]))
			m.T0[c].(func(*base.Module, int32, int64, int32))(m, l1, o, k)
			a = m.M
			l = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*uint8)(unsafe.Add(a, uint32(l+8))) = uint8(j)
		}
	}
	return
}
func Fn2450(m *base.Module, l0 int32) {
	a := m.M
	var f, c, d, g, h, i, e, n, j, b, o, k, l int32
	_ = o
	f = 10000
	c = 0
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
	g = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if d == 0 {
		goto e
	}
	h = c + -1
	if uint32(c) < 2 {
		goto f
	}
	i = Fn9226(m)
	a = m.M
	if i != 0 {
		goto g
	}
a:
	if uint32(h) < 100 {
		goto h
	}
	k = 100
i:
	l = f + -1
	if l != 0 {
		f = l
		c = k
		goto b
	}
	Fn2427(m, 21, 17037361, 0)
	a = m.M
e:
	return
c:
	g = d
	goto d
f:
	e = 0
	n = m.G0
	j = 16
	b = n - j
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(e)
	o = Fn9178(m, 19551288, e, b, e)
	a = m.M
	m.G0 = b + j
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[40])) = i
	goto a
h:
	k = h
	goto i
}
func Fn2508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	if 37 < uint32(l0) {
		goto a
	}
	b = l0
b:
	c = b * 20
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	switch d + -30 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[44]))
	if l1 < f {
		b = 30
		goto b
	}
	goto a
c:
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	if e < l1 {
		b = 31
		goto b
	}
	goto a
	goto a
}
func Fn2514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0+10))))
	b = d + l1*e
	f = d + (l2+e+-1)*l1
	if uint32(f) < uint32(b) {
	} else {
		c = 0
		for {
			*(*int32)(unsafe.Add(a, uint32(b+c))) = d + l1*(e+1) + c
			g = c + l1
			if uint32(b+g) <= uint32(f) {
				c = g
				continue
			}
			break
			break
		}
	}
	h = l0 + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	return
}
func Fn2538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, d, i, j, h, k, l, e, n int32
	b = *(*int32)(unsafe.Add(a, _consts[46]))
	if 512 < uint32(l1) {
		e = 0
		n = Fn2438(m, b, l1, e, e, e)
		a = m.M
		return n
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+(l1+3)&-4+196)))
	g = f + 16
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(g))) = j
		h = f + 24
		k = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
		l = k + 1
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(l)
		return c
	}
	d = 0
	i = Fn2438(m, b, l1, d, d, d)
	a = m.M
	return i
}
func Fn2542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, d, i, j, h, k, l, e, n int32
	b = *(*int32)(unsafe.Add(a, _consts[46]))
	if 512 < uint32(l1) {
		e = 0
		n = Fn2438(m, b, l1, e, e, e)
		a = m.M
		return n
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+(l1+3)&-4+196)))
	g = f + 16
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(g))) = j
		h = f + 24
		k = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
		l = k + 1
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(l)
		return c
	}
	d = 0
	i = Fn2438(m, b, l1, d, d, d)
	a = m.M
	return i
}
func Fn2546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, d, i, j, h, k, l, e, n int32
	b = *(*int32)(unsafe.Add(a, _consts[46]))
	if 512 < uint32(l1) {
		e = 0
		n = Fn2438(m, b, l1, e, e, e)
		a = m.M
		return n
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+(l1+3)&-4+196)))
	g = f + 16
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(g))) = j
		h = f + 24
		k = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
		l = k + 1
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(l)
		return c
	}
	d = 0
	i = Fn2438(m, b, l1, d, d, d)
	a = m.M
	return i
}
func Fn2583(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, h, g, i, d, j, e, f int32
	c = 0
	a = c
	for {
		h = *(*int32)(unsafe.Add(b, uint32(l0+a)))
		if h != 0 {
			a = a + 4
			continue
		}
		break
		break
	}
	g = (a + 0) >> 2
	if 536870910 < uint32(g) {
		f = c
	} else {
		i = *(*int32)(unsafe.Add(b, _consts[47]))
		d = g<<2 + 4
		j = *(*int32)(unsafe.Add(b, _consts[48]))
		e = m.T0[j].(func(*base.Module, int32, int32) int32)(m, i, d)
		b = m.M
		if e == 0 {
			f = c
		} else {
			if d == 0 {
			} else {
				base.MemoryCopy(m, e, l0, d)
			}
			f = e
		}
	}
	return f
}
func Fn2608(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, d int32
	_ = h
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19631904 {
		Fn519(m, l0+8)
		a = m.M
		d = 0
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		g = *(*int32)(unsafe.Add(a, _consts[9]))
		h = Fn4454(m, g, 16921022, b)
		a = m.M
		d = -1
	}
	m.G0 = b + 16
	return d
}
func Fn2639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, G, v, H, I, J, K, L, N, O, P, n, o, p, q, Q int32
	var f, R, d, S, g, w, x, y, z, c, r, T, b, U, j, k int32
	var V, W, h, X, A, l, B, C, e, Y, D, E, s, t, F, i int32
	_, _ = X, Y
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 19610276 {
		goto d
	}
	if u != 19571784 {
		goto e
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	v = Fn2344(m, G, 19674560, 4)
	a = m.M
	switch v + 1 {
	case 0:
		c = v
		goto a
	default:
	case 2:
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = Fn2344(m, l1, L, 1)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	P = Fn2344(m, O, l1, 0)
	a = m.M
	n = N
	o = P
g:
	p = -1
	if n == p {
		c = p
		goto a
	}
	if o == -1 {
		c = p
		goto a
	}
	q = 0
	if n == q {
		c = q
		goto a
	}
	if o == 0 {
		c = q
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = Fn545(m, l1, Q)
	a = m.M
	if f != 0 {
		goto h
	}
	r = -1
i:
	if r != -1 {
		goto j
	}
	return 0
e:
	b = Fn595(m, l0, l1, 1)
	a = m.M
	if b != -1 {
		goto k
	}
	return 0
j:
	T = Fn1784(m, r)
	a = m.M
	return T
a:
	r = c
	goto i
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = Fn2344(m, H, l1, 1)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	K = Fn2344(m, l1, J, 0)
	a = m.M
	n = I
	o = K
	goto g
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = Fn552(m, f, R)
	a = m.M
	if d != 0 {
		goto l
	}
	g = -1
m:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	if d == 0 {
		c = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		c = g
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		c = g
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = g
	goto a
l:
	S = Fn2344(m, d, 19674560, 2)
	a = m.M
	g = S
	goto m
k:
	if 1029 < uint32(b+5) {
		goto n
	}
	i = b<<4 + 19674560
b:
	return i
n:
	if 2147483646 < uint32(b+1073741823) {
		goto o
	}
	U = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	if k == U {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = W + -1
	Fn2386(m, k)
	a = m.M
	l = k
q:
	B = b >> 31
	*(*int32)(unsafe.Add(a, uint32(l+12))) = b ^ B - B
	C = 8
	*(*int32)(unsafe.Add(a, uint32(l+C))) = int32(uint32(b)>>30)&2 | C
	i = l
	goto b
o:
	e = Fn2589(m, 20)
	a = m.M
	if e != 0 {
		goto r
	}
	Y = Fn4493(m)
	a = m.M
	i = 0
	goto b
p:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		X = Fn4493(m)
		a = m.M
		i = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	A = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = A + 1
s:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	l = h
	goto q
r:
	D = b >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	E = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = E + 1
t:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(b)>>30)&2 | 16
	s = e + 12
	t = b ^ D - D
u:
	*(*int32)(unsafe.Add(a, uint32(s))) = t & 1073741823
	F = int32(uint32(t) >> 30)
	if F != 0 {
		s = s + 4
		t = F
		goto u
	}
	i = e
	goto b
}
func Fn2650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	b = 0
a:
	return b
}
func Fn2680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, f, j, k, l, n, c, d, e, o, p, g, q, h int32
	_ = n
	if l3 == 0 {
		goto b
	}
	i = m.G0
	b = i - 16
	m.G0 = b
	f = 1
	if l3 == 0 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if j == 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16793657
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = Fn4454(m, l, 16804549, b)
	a = m.M
	c = k
a:
	m.G0 = b + 16
	if c == 0 {
		return 0
	}
b:
	d = l2 & 2147483647
	if uint32(d) < 2 {
		goto c
	}
	e = 0
	o = Fn4626(m, 16793657, d, e, 1)
	a = m.M
	if o == e {
		h = e
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = p
f:
	q = Fn2679(m, l0, g)
	a = m.M
	h = q
d:
	return h
c:
	if d != 0 {
		goto e
	}
	g = 0
	goto f
}
func Fn2683(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, d, e, p, q, r, f, s, C, t, g, h, u, v, i int32
	var j, w, x, y, k, z, D, A, l, n, E, F, B, b, G, H int32
	var I, J int32
	_, _ = E, I
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19634640 {
		goto a
	}
	if c == 19635216 {
		goto a
	}
	o = 19634640
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto f
	}
	e = c
g:
	if e != o {
		goto h
	}
	h = 1
d:
	if h != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = 19635216
	i = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if i != 0 {
		goto i
	}
	j = u
j:
	if j != v {
		goto k
	}
	n = 1
e:
	if n == 0 {
		E = 0
		F = m.G0
		B = 16
		b = F - B
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937459
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3042
		G = *(*int32)(unsafe.Add(a, _consts[5]))
		H = *(*int32)(unsafe.Add(a, _consts[8]))
		I = Fn4459(m, G, H, 16855515, b)
		a = m.M
		m.G0 = b + B
		return -1
	}
a:
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	return J
b:
	h = g
	goto d
f:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if r < 1 {
		g = q
		goto b
	}
	f = d + 16
	s = r
l:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C == o {
		goto m
	}
	t = s + -1
	if t == 0 {
		g = q
		goto b
	}
	f = f + 4
	s = t
	goto l
n:
	g = 0
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if p != 0 {
		e = p
		goto g
	}
	goto n
m:
	h = 1
	goto d
c:
	n = l
	goto e
i:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if y < 1 {
		l = x
		goto c
	}
	k = i + 16
	z = y
o:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if D == v {
		goto p
	}
	A = z + -1
	if A == 0 {
		l = x
		goto c
	}
	k = k + 4
	z = A
	goto o
q:
	l = 0
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if w != 0 {
		j = w
		goto j
	}
	goto q
p:
	n = 1
	goto e
}
func Fn2744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, i, j, e, y, f, g, z, A, k, d, l, n, o, p int32
	var q, h, r, B, s, C, t, u, v, w, x int32
	if l1 != 0 {
		goto c
	}
	b = 19619644
d:
	if l0 != 0 {
		goto e
	}
	c = 19619644
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
h:
	if l2 != 0 {
		goto i
	}
	e = 19619644
j:
	y = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	if g == y {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))) = A + -1
	Fn2386(m, g)
	a = m.M
	d = g
l:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = b
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
m:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
	p = o + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	h = d + -8
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	r = d + -4
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q | B&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = e
	s = n + 3824
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	x = d
n:
	return x
c:
	b = l1
	goto d
e:
	c = l0
	goto f
i:
	e = l2
	goto j
o:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	x = 0
	goto n
k:
	k = Fn4588(m, 19636064)
	a = m.M
	if k == 0 {
		goto o
	}
	d = k
	goto l
}
func Fn2756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	b = 0
a:
	return b
}
func Fn2789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, d, g, h, u, v, i, j, b, k, w, l, n, c, x int32
	var o, p, q, r, s, y, t, z int32
	e = 0
	f = 19636824
	d = *(*int32)(unsafe.Add(a, _consts[51]))
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	if d&4 == e {
		j = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[53]))
	u = *(*int32)(unsafe.Add(a, uint32(h+16)))
	v = *(*int32)(unsafe.Add(a, uint32(h+12)))
	i = u + v
	j = g + i<<2 + (i+3)&-4 + 4
c:
	b = Fn4589(m, j, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != e))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	k = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = k + 1
d:
	Fn2386(m, b)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if w&4 == 0 {
		goto a
	}
	Fn2054(m, b, f)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	c = b + -8
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == 0 {
		goto g
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
g:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	s = b + -4
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r | y&3
	t = o + 3824
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	goto b
}
func Fn2794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, b, i, j, k, l, n, o, p int32
	_, _ = g, k
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&c == 0 {
		g = 0
		h = m.G0
		d = 16
		b = h - d
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937735
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 107
		i = *(*int32)(unsafe.Add(a, _consts[5]))
		j = *(*int32)(unsafe.Add(a, _consts[8]))
		k = Fn4459(m, i, j, 16855515, b)
		a = m.M
		m.G0 = b + d
		return 0
	}
	if l1 < 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < l {
		goto b
	}
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, o, 16906327)
	a = m.M
	return n
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2+16)))
	return p
}
func Fn2797(m *base.Module, l0 int32) {
	a := m.M
	var i, c, b, j, d, e, f, g, k, l, h, n, o int32
	i = 0
	c = -4
	b = l0 + c
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	d = j & c
	e = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	g = f + 4
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k&3 | d
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + 3824
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n + -1
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o & 1
	return
}
func Fn2811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var e, a, b, f, g, h, i, j, c int32
	e = 0
	a = *(*int32)(unsafe.Add(d, uint32(l0+8)))
	if a+-1 < e {
		c = e
		goto a
	}
	b = a<<2 + l0 + 12
	f = a
b:
	g = *(*int32)(unsafe.Add(d, uint32(b)))
	if g == 0 {
		goto c
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	d = m.M
	if h != 0 {
		c = h
		goto a
	}
c:
	i = 0
	j = f + -1
	if i < j {
		b = b + -4
		f = j
		goto b
	}
	c = i
a:
	return c
}
func Fn2816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, f, i, j, k, l, c, d, e, n, g, o, p int32
	_ = l
	if l3 == 0 {
		goto c
	}
	h = m.G0
	b = h - 16
	m.G0 = b
	f = 1
	if l3 == 0 {
		c = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if i == 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16901327
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = Fn4454(m, k, 16804549, b)
	a = m.M
	c = j
a:
	m.G0 = b + 16
	if c == 0 {
		return 0
	}
c:
	d = l2 & 2147483647
	if uint32(d) < 2 {
		goto d
	}
	e = 0
	n = Fn4626(m, 16901327, d, e, 1)
	a = m.M
	if n == e {
		g = e
		goto b
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = Fn2815(m, l0, o)
	a = m.M
	return p
b:
	return g
d:
	if d != 0 {
		goto e
	}
	g = 19731580
	goto b
}
func Fn2833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, c, B, h, i, j, k, C, e, f, l, D, d, n int32
	var o, E, p, b, q, F, r, G, s, t, u, v, w, x, H, g int32
	if l1 != 0 {
		goto f
	}
	Fn4503(m, 16937622, 714)
	a = m.M
d:
	p = -1
g:
	b = p
e:
	if b != -1 {
		goto h
	}
	q = 0
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if r == q {
		s = q
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = G
i:
	if s == 0 {
		goto j
	}
	return 0
a:
	return 19619644
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	goto a
j:
	x = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H == x {
		goto a
	}
	g = x
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t == 0 {
		goto a
	}
	u = 0
	if b < u {
		g = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if b < v {
		goto k
	}
	w = v
l:
	g = w
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&1 == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, A, 16928100)
		a = m.M
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(c)) {
		B = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		b = B * (1 - c&3)
		goto e
	}
	h = 3
	i = int32(uint32(c) >> (uint(h) % 32))
	j = c & h
	k = i<<2 + l1
	C = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = C
	f = k + 4
	l = i + -1
m:
	if 3 < uint32(e) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	d = D | e<<30
	n = l + -1
	if 0 < n {
		e = d
		f = f + -4
		l = n
		goto m
	}
	if d < 0 {
		goto n
	}
	b = d * (1 - j)
	goto e
c:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, E, 16800745)
	a = m.M
	goto d
n:
	if uint32(j) < 2 {
		goto c
	}
	o = -2147483648
	if d == o {
		p = o
		goto g
	}
	goto c
k:
	w = b
	goto l
}
func Fn2840(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, l, d, b, e, f, n, c, g, o, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if i&2 == 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	d = l + -1
	b = k + d*28
	e = b + 91548
	if 10 < uint32(d) {
		goto b
	}
	f = b + 97240
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if n == l0 {
		goto d
	}
	c = f
e:
	if c == 0 {
		h = j
		goto f
	}
	g = c + 20
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	h = base.B2i32(o != 0)
f:
	return h
a:
	g = l0 + 180
	goto g
b:
	f = e
	goto c
d:
	c = e
	goto e
}
func Fn2847(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	for {
		d = l0 + c
		b = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
		*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))) = 0
		if b == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < e {
			} else {
				f = e + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = f
				if f != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = 0
		g = c + 12
		if g != 49152 {
			c = g
			continue
		}
		break
		break
	}
	return
}
func Fn2855(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, d, f, g int32
	e = 0
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if c == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+c&4095<<2)+uint32(_consts[59]))) = 0
	}
	if l1 == 0 {
	} else {
		d = l0 + 206
		f = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
		g = f + 1
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
		*(*int32)(unsafe.Add(a, uint32(b+l1&4095<<2)+uint32(_consts[59]))) = l0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+192))) = l1
	return
}
func Fn2860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, e, c, l, f, d, g, n, o, h, p, i, j int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if k&2 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+440)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		j = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	return b
a:
	return j
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = Fn9540(m, c)
	a = m.M
	f = Fn9531(m, c, 46, l+1)
	a = m.M
	if f != 0 {
		goto c
	}
	d = c
d:
	g = Fn9540(m, d)
	a = m.M
	if -1 < g {
		goto e
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, o, 16876201)
	a = m.M
	i = n
f:
	j = i
	goto a
c:
	d = f + 1
	goto d
e:
	h = 0
	p = Fn3308(m, d, g, 1, h, h)
	a = m.M
	i = p
	goto f
}
func Fn2886(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, d int32
	_ = i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+86))))
	if f&128 != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(c+16)))
		d = l0 + j
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[9]))
		i = Fn4454(m, h, 16972574, b)
		a = m.M
		d = g
	}
	m.G0 = b + 16
	return d
}
func Fn2895(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, e, c, l, f, d, g, n, o, h, p, i, j int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if k&2 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+432)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		j = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	return b
a:
	return j
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = Fn9540(m, c)
	a = m.M
	f = Fn9531(m, c, 46, l+1)
	a = m.M
	if f != 0 {
		goto c
	}
	d = c
d:
	g = Fn9540(m, d)
	a = m.M
	if -1 < g {
		goto e
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, o, 16876201)
	a = m.M
	i = n
f:
	j = i
	goto a
c:
	d = f + 1
	goto d
e:
	h = 0
	p = Fn3308(m, d, g, 1, h, h)
	a = m.M
	i = p
	goto f
}
func Fn2896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, e, c, l, f, d, g, n, o, h, p, i, j int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if k&2 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+432)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		j = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	return b
a:
	return j
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = Fn9540(m, c)
	a = m.M
	f = Fn9531(m, c, 46, l+1)
	a = m.M
	if f != 0 {
		goto c
	}
	d = c
d:
	g = Fn9540(m, d)
	a = m.M
	if -1 < g {
		goto e
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, o, 16876201)
	a = m.M
	i = n
f:
	j = i
	goto a
c:
	d = f + 1
	goto d
e:
	h = 0
	p = Fn3308(m, d, g, 1, h, h)
	a = m.M
	i = p
	goto f
}
func Fn2897(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, e, c, l, f, d, g, n, o, h, p, i, j int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if k&2 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+440)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		j = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	return b
a:
	return j
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = Fn9540(m, c)
	a = m.M
	f = Fn9531(m, c, 46, l+1)
	a = m.M
	if f != 0 {
		goto c
	}
	d = c
d:
	g = Fn9540(m, d)
	a = m.M
	if -1 < g {
		goto e
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, o, 16876201)
	a = m.M
	i = n
f:
	j = i
	goto a
c:
	d = f + 1
	goto d
e:
	h = 0
	p = Fn3308(m, d, g, 1, h, h)
	a = m.M
	i = p
	goto f
}
func Fn2902(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, c, d, h, i, j, k, e int32
	_ = k
	f = m.G0
	b = f - 16
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if g&2 != 0 {
		goto a
	}
	d = 16893528
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = Fn4454(m, j, d, b)
	a = m.M
	e = i
c:
	m.G0 = b + 16
	return e
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if c != 0 {
		e = c
		goto c
	}
	d = 16899772
	goto b
}
func Fn2909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, i, b, q, r, j, k, f, l, c, s, t, u, n, o int32
	var d, p, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h < 1 {
		goto c
	}
	e = l0 + 16
	i = h
d:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if q&2 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+456)))
	if r == l1 {
		g = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+168)))
	k = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if k < 1 {
		goto f
	}
	f = j + 16
	l = k
g:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c+85))))
	if s&2 == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+456)))
	if t == l1 {
		d = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+168)))
	n = Fn2909(m, u, l1)
	a = m.M
	if n != 0 {
		d = n
		goto b
	}
h:
	o = l + -1
	if o != 0 {
		f = f + 4
		l = o
		goto g
	}
f:
	d = 0
b:
	if d != 0 {
		g = d
		goto a
	}
e:
	p = i + -1
	if p != 0 {
		e = e + 4
		i = p
		goto d
	}
c:
	g = 0
a:
	return g
}
func Fn2915(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, d int32
	_ = i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+86))))
	if f&128 != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(c+16)))
		d = l0 + j
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[9]))
		i = Fn4454(m, h, 16972574, b)
		a = m.M
		d = g
	}
	m.G0 = b + 16
	return d
}
func Fn2941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto a
	}
	if b != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if e == 0 {
		goto b
	}
	c = 16804581
c:
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, f, c)
	a = m.M
	d = -1
d:
	return d
a:
	switch b + -1 {
	case 0, 2:
		d = 0
		goto d
	default:
		c = 16804710
		goto c
	}
b:
	return 0
}
func Fn2985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, e, f, u, g, b, h, i, c, j, k, v, l, n int32
	var w, o, x, d, p, q, y, z, A, B, C int32
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if s&16 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if t != 9 {
		goto a
	}
	e = 19699560
	if l1 != e {
		goto c
	}
	p = 1
d:
	if p != 0 {
		q = 0
		y = Fn2343(m, l0, l1, q, q)
		a = m.M
		return y
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	C = Fn2982(m, l0, z, A, B, l1, 0)
	a = m.M
	return C
c:
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if u != g {
		d = f
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[61]))
	h = 2
	i = 7
	c = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	j = int32(uint32(c)>>(uint(h)%32)) & i
	if int32(uint32(b)>>(uint(h)%32))&i != j {
		d = f
		goto b
	}
	if c&32 == 0 {
		goto e
	}
	if c&64 != 0 {
		goto f
	}
	k = 28
g:
	l = l1 + k
h:
	if b&32 == 0 {
		goto i
	}
	if b&64 != 0 {
		goto j
	}
	n = 28
k:
	o = e + n
l:
	x = Fn9530(m, l, o, j*g)
	a = m.M
	d = base.B2i32(x == 0)
b:
	p = d
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	l = v
	goto h
f:
	k = 20
	goto g
i:
	w = *(*int32)(unsafe.Add(a, _consts[62]))
	o = w
	goto l
j:
	n = 20
	goto k
}
func Fn2986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	b = 0
a:
	return b
}
func Fn2994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, e, h, g, i, q, c, j, k, d, r, l, f int32
	_ = q
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	b = Fn2359(m, l0, 19702248)
	a = m.M
	if b == 1 {
		f = n
		goto a
	}
	p = m.G0
	e = p - 32
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g = h + 1
	if g < 6 {
		c = e
		goto b
	}
	i = Fn2579(m, g<<2)
	a = m.M
	if i != 0 {
		c = i
		goto b
	}
	q = Fn4493(m)
	a = m.M
	d = 0
c:
	m.G0 = e + 32
	if b&1 != 0 {
		f = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	l = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		f = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = d
a:
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	j = h << 2
	if j == 0 {
		goto d
	}
	base.MemoryCopy(m, c+4, l1+16, j)
d:
	k = Fn890(m, o, b&-2, c, g, l2)
	a = m.M
	if c == e {
		d = k
		goto c
	}
	Fn2582(m, c)
	a = m.M
	d = k
	goto c
}
func Fn2996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, r, s, h, i, j, t, u, v, d, c, f, k, l, n, o int32
	var e, g, p, q int32
	b = Fn2997(m, l0)
	a = m.M
	if b == 0 {
		return 0
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if s&2 != 0 {
		return b
	}
	if b != 0 {
		goto e
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if j == h {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if t != 0 {
		e = h
		goto a
	}
f:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, i, v, 16896653)
	a = m.M
	g = u
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	return g
a:
	g = e
	goto b
e:
	d = 0
	c = Fn1692(m, d)
	a = m.M
	if c == d {
		e = d
		goto a
	}
	f = Fn1709(m, c, b)
	a = m.M
	if f != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = d
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		e = d
		goto a
	}
	Fn2323(m, c)
	a = m.M
	g = 0
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	e = c
	goto a
}
func Fn3015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, x, h, e, i, j, y, k, l, b, z, d, A, n, B int32
	var C, D, E, F, c, o, p, q, r, s, f, t, G, u, H, g int32
	_ = F
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if v&2 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	h = x + -1
	e = w + h*28
	i = e + 91548
	if 10 < uint32(h) {
		goto c
	}
	j = e + 97240
d:
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	if y == l0 {
		goto e
	}
	k = j
f:
	l = k + 16
g:
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b != 0 {
		goto h
	}
	return 19619644
b:
	l = l0 + 132
	goto g
c:
	j = i
	goto d
e:
	k = i
	goto f
h:
	z = m.G0
	d = z - 16
	m.G0 = d
	A = Fn600(m, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if A == 0 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if B&6 == 0 {
		goto j
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = Fn4454(m, E, 16833339, d)
	a = m.M
	g = D
a:
	m.G0 = d + 16
	return g
j:
	c = Fn4588(m, 19581728)
	a = m.M
	if c == 0 {
		g = 0
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
k:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	f = c + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	t = c + -4
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | G&3
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	u = p + 3824
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	g = c
	goto a
}
func Fn3043(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, f, d, n, g, o, h, p, i, q, r, c, j, s, t int32
	var k, e int32
	l = m.G0
	b = l - 16
	m.G0 = b
	f = Fn2873(m, l0, 19702932, 0)
	a = m.M
	if f != 0 {
		e = f
	} else {
		d = 0
		n = *(*int32)(unsafe.Add(a, _consts[5]))
		g = *(*int32)(unsafe.Add(a, uint32(n+88)))
		if g == d {
			h = d
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(g+4)))
			h = o
		}
		if h != 0 {
			e = d
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			i = 12
			q = *(*int32)(unsafe.Add(a, uint32(p+i)))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			r = m.G0
			c = r - 48
			m.G0 = c
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
			j = c + i
			Fn3245(m, j)
			a = m.M
			s = Fn3325(m, j, 16978498, b)
			a = m.M
			if -1 < s {
				t = Fn3264(m, c+12)
				a = m.M
				k = t
			} else {
				Fn3249(m, c+12)
				a = m.M
				k = 0
			}
			m.G0 = c + 48
			e = k
		}
	}
	m.G0 = b + 16
	return e
}
func Fn3065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, l, b, n, D, h, o, E, F, G, H, e, I, g, p, q int32
	var c, d, J, K, r, L, N, O, P, Q, R, s, t, i, u, v int32
	var w, j, k, S, T, x, y, f, z, U, V, W, A, B int32
	C = m.G0
	l = 16
	b = C - l
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	n = 2
	D = m.G0
	h = D - l
	m.G0 = h
	o = 4
	E = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if F&o != 0 {
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, H, 16900653)
	a = m.M
	f = G
a:
	m.G0 = h + 16
	if f != 0 {
		goto c
	}
	B = 0
d:
	m.G0 = b + 16
	return B
c:
	z = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, U, V)
	a = m.M
	if W < z {
		goto e
	}
	A = 19619644
f:
	B = A
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	I = Fn4626(m, 16940782, e, n, n)
	a = m.M
	if I == 0 {
		f = 0
		goto a
	}
	g = 1
	if e < g {
		f = g
		goto a
	}
	p = e & 3
	if uint32(e) < 4 {
		u = 0
		v = b
		goto g
	}
	q = 0
	c = l1 + 28
	d = b
h:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	r = 4
	L = *(*int32)(unsafe.Add(a, uint32(d+r)))
	N = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	O = *(*int32)(unsafe.Add(a, uint32(d+8)))
	P = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	s = 16
	t = d + s
	i = q + r
	if e&2147483644 != i {
		q = i
		c = c + s
		d = t
		goto h
	}
	if p == 0 {
		f = g
		goto a
	}
	u = i
	v = t
g:
	w = p
	j = u<<2 + l1 + 16
	k = v
i:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	x = 4
	y = w + -1
	if y != 0 {
		w = y
		j = j + x
		k = k + x
		goto i
	}
	f = g
	goto a
e:
	A = z
	goto f
}
func Fn3161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, e, k, l, b, i, j, f, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g < 1073741824 {
		j = g
		f = d
		goto b
	}
	c = d
a:
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
	c = f
	goto a
c:
	h = 19619644
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
		c = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if k == 19605664 {
		goto d
	}
	Fn4503(m, 16937876, 405)
	a = m.M
	b = 0
e:
	if b == 0 {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i
	f = b
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(e+52)))
	b = l
	goto e
}
func Fn3162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = l0 + 28
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn3163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if b == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	return b
a:
	return g
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if e == 0 {
		return 19642484
	}
	c = Fn888(m, e)
	a = m.M
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = c
	g = c
	goto a
}
func Fn3164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if b == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	return b
a:
	return g
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
		return 19642484
	}
	c = Fn888(m, e)
	a = m.M
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = c
	g = c
	goto a
}
func Fn3165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if b == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	return b
a:
	return g
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
		return 19642484
	}
	c = Fn888(m, e)
	a = m.M
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = c
	g = c
	goto a
}
func Fn3181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	return b
a:
	return g
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == 0 {
		return 19619644
	}
	c = Fn888(m, e)
	a = m.M
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = c
	g = c
	goto a
}
func Fn3192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, i, t, f, b, e, j, k, g, h, l, n, o, p, q int32
	var c, r int32
	var u int64
	s = m.G0
	d = s - 16
	m.G0 = d
	if l2 == 2 {
		goto b
	}
	i = 2
	t = Fn4626(m, 16940431, l2, i, i)
	a = m.M
	if t != 0 {
		goto b
	}
	r = 0
e:
	m.G0 = d + 16
	return r
b:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	f = 0
	b = Fn4798(m, 16879333)
	a = m.M
	if b == f {
		c = f
		goto a
	}
	e = Fn2348(m, b, 16785646)
	a = m.M
	if e != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		c = f
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	g = 0
	if k == g {
		q = g
		goto c
	}
	c = g
a:
	r = c
	goto e
c:
	Fn2323(m, b)
	a = m.M
	c = q
	goto a
f:
	h = Fn899(m, e, d+4, 3, 0)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = h
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		c = h
		goto a
	}
	q = h
	goto c
}
func Fn3203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, i, t, f, b, e, j, k, g, h, l, n, o, p, q int32
	var c, r int32
	var u int64
	s = m.G0
	d = s - 16
	m.G0 = d
	if l2 == 2 {
		goto b
	}
	i = 2
	t = Fn4626(m, 16940431, l2, i, i)
	a = m.M
	if t != 0 {
		goto b
	}
	r = 0
e:
	m.G0 = d + 16
	return r
b:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	f = 0
	b = Fn4798(m, 16879333)
	a = m.M
	if b == f {
		c = f
		goto a
	}
	e = Fn2348(m, b, 16785674)
	a = m.M
	if e != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		c = f
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	g = 0
	if k == g {
		q = g
		goto c
	}
	c = g
a:
	r = c
	goto e
c:
	Fn2323(m, b)
	a = m.M
	c = q
	goto a
f:
	h = Fn899(m, e, d+4, 3, 0)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = h
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		c = h
		goto a
	}
	q = h
	goto c
}
func Fn3273(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, e, d, f, a int32
	c = -1
	if 1114111 < uint32(l0) {
		a = c
	} else {
		e = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[63]))))
		d = int32(*(*uint16)(unsafe.Add(b, uint32(e<<8|l0&127<<1)+uint32(_consts[64]))))
		if uint32((d+-16)&65535) < 65526 {
			a = c
		} else {
			f = int32(*(*uint8)(unsafe.Add(b, uint32(d<<4)+uint32(_consts[65]))))
			a = f
		}
	}
	return a
}
func Fn3275(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, c, d, h, i, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[63]))))
		g = int32(*(*uint16)(unsafe.Add(a, uint32(f<<8|l0&127<<1)+uint32(_consts[64]))))
		b = g
	}
	c = 4
	d = b << (uint(c) % 32)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))))
	if h&c == 0 {
		e = -1
	} else {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))))
		e = i
	}
	return e
}
func Fn3303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, d, b, i, j, k, e, l, n, o, p, f, c, q, r int32
	var s, t int32
	_, _, _, _ = g, k, o, s
	if l0 == 0 {
		g = 0
		h = m.G0
		d = 16
		b = h - d
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937790
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1814
		i = *(*int32)(unsafe.Add(a, _consts[5]))
		j = *(*int32)(unsafe.Add(a, _consts[8]))
		k = Fn4459(m, i, j, 16855515, b)
		a = m.M
		m.G0 = b + d
		return -1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto a
	}
	if l1 < 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+4)))
	n = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if n&268435456 != 0 {
		goto b
	}
a:
	o = 0
	p = m.G0
	f = 16
	c = p - f
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16937790
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1820
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = Fn4459(m, q, r, 16855515, c)
	a = m.M
	m.G0 = c + f
	return -1
b:
	t = Fn3304(m, l0, l1)
	a = m.M
	return t
}
func Fn3307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	if -1 < l1 {
		if l0 == 0 {
			if l1 != 0 {
				f = 0
				g = *(*int32)(unsafe.Add(a, _consts[8]))
				Fn4467(m, g, 16884097)
				a = m.M
				return f
			}
			return 19697544
		}
		b = 0
		e = Fn3308(m, l0, l1, 1, b, b)
		a = m.M
		return e
	}
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, d, 16884045)
	a = m.M
	return c
}
func Fn3324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, c, d, w, j, e, k, l, h, b, i, n, o, x, p, y int32
	var z, q, r, s, t, A, f, u int32
	var g int64
	v = m.G0
	c = v - 48
	m.G0 = c
	d = c + 12
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 127
	w = Fn3325(m, c+12, l0, l1)
	a = m.M
	if -1 < w {
		goto e
	}
	j = c + 12
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
a:
	u = 0
f:
	m.G0 = c + 48
	return u
e:
	h = c + 12
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if i != 0 {
		goto g
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	x = Fn3290(m)
	a = m.M
	f = x
c:
	u = f
	goto f
g:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+45))))
	if y != p {
		f = b
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if z != i {
		goto h
	}
	t = b
i:
	A = Fn3295(m, t)
	a = m.M
	f = A
	goto c
h:
	q = Fn3296(m, b, i)
	a = m.M
	if q != 0 {
		t = q
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	f = 0
	goto c
}
func Fn3330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, c, d, w, j, e, k, l, h, b, i, n, o, x, p, y int32
	var z, q, r, s, t, A, f, u int32
	var g int64
	v = m.G0
	c = v - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	d = c + 12
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 127
	w = Fn3325(m, c+12, l0, l1)
	a = m.M
	if -1 < w {
		goto e
	}
	j = c + 12
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
a:
	u = 0
f:
	m.G0 = c + 48
	return u
e:
	h = c + 12
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if i != 0 {
		goto g
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	x = Fn3290(m)
	a = m.M
	f = x
c:
	u = f
	goto f
g:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+45))))
	if y != p {
		f = b
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if z != i {
		goto h
	}
	t = b
i:
	A = Fn3295(m, t)
	a = m.M
	f = A
	goto c
h:
	q = Fn3296(m, b, i)
	a = m.M
	if q != 0 {
		t = q
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	f = 0
	goto c
}
func Fn3355(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, e, s, t, u, v, k, w, x, d, l, y, z, A, B, C int32
	var D, E, n, j, f, F, b, g, G, H, I, J, K, L, o, h int32
	var N, i, O, p, q, P, Q, R, S, T, U, c int32
	_, _ = O, R
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	if s != r {
		t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
		u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
		v = Fn3356(m, l0, t, u)
		a = m.M
		return v
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	if k != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
		x = Fn3357(m, l0, k, w)
		a = m.M
		return x
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	l = 1
	if d == 0 {
		j = l
		goto c
	}
	y = Fn9553(m, d, 17219112)
	a = m.M
	if y == 0 {
		j = l
		goto c
	}
	z = Fn9553(m, d, 17219140)
	a = m.M
	if z != 0 {
		goto d
	}
	f = 2
b:
	F = m.G0
	b = F - 48
	m.G0 = b
	g = Fn3334(m, l0, b+44)
	a = m.M
	if g != 0 {
		goto e
	}
	c = 0
a:
	m.G0 = b + 48
	return c
c:
	f = j
	goto b
d:
	A = Fn9553(m, d, 17219204)
	a = m.M
	if A == 0 {
		f = 3
		goto b
	}
	B = Fn9553(m, d, 17219236)
	a = m.M
	if B == 0 {
		f = 4
		goto b
	}
	C = Fn9553(m, d, 17219264)
	a = m.M
	if C == 0 {
		f = 5
		goto b
	}
	D = Fn9553(m, d, 17219332)
	a = m.M
	if D == 0 {
		f = 6
		goto b
	}
	E = Fn9553(m, d, 17219388)
	a = m.M
	if E != 0 {
		goto f
	}
	n = 7
g:
	j = n
	goto c
f:
	n = 8
	goto g
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = Fn9555(m, g)
	a = m.M
	if G != H {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, J, 16842662)
		a = m.M
		Fn2582(m, g)
		a = m.M
		c = I
		goto a
	}
	K = Fn5826(m, g, b+40, b+36, b+32, 0, f)
	a = m.M
	Fn2582(m, g)
	a = m.M
	switch K + 3 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	case 3:
		goto j
	}
	R = Fn4493(m)
	a = m.M
	c = 0
	goto a
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T = Fn772(m, S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2578(m, U)
	a = m.M
	c = T
	goto a
h:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, Q, 16844067)
	a = m.M
	c = P
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = 16905258
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 1
	h = 0
	N = *(*int32)(unsafe.Add(a, _consts[73]))
	i = Fn909(m, N, 16811062, b)
	a = m.M
	if i == h {
		c = h
		goto a
	}
	O = Fn4126(m, i)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		c = h
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		c = h
		goto a
	}
	Fn2323(m, i)
	a = m.M
	c = h
	goto a
}
func Fn3367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, q, r, s, e, i, j, k, t, f, b, u, v, w, x int32
	var y, c, l, z, n, g, h, d, A int32
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&16 != 0 {
		goto d
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	e = Fn3310(m, 16861263)
	a = m.M
	if e == q {
		goto b
	}
	Fn4458(m, s, r, e)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k&64 == 0 {
		goto e
	}
	if k&32 == 0 {
		goto f
	}
	f = l0 + 20
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < b {
		goto h
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, v, 16883995)
	a = m.M
	d = u
a:
	return d
e:
	A = Fn3363(m, l0, l1, 128)
	a = m.M
	return A
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = t
	goto g
h:
	if f == 0 {
		goto i
	}
	if b == 1 {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		d = w*24 + 19690980
		goto a
	}
i:
	if b == 0 {
		d = 19690960
		goto a
	}
	if !(uint32(b) < 2147483631) {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, y, 16905618)
		a = m.M
		d = x
		goto a
	}
	c = Fn2589(m, b+17)
	a = m.M
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	l = *(*int32)(unsafe.Add(a, _consts[74]))
	if 1073741823 < l {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = l + 1
k:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b+16))) = uint8(z)
	g = c
l:
	if f == 0 {
		h = g
		goto c
	}
	if b == 0 {
		h = g
		goto c
	}
	base.MemoryCopy(m, g+16, f, b)
	d = g
	goto a
c:
	d = h
	goto a
j:
	n = Fn4493(m)
	a = m.M
	if n != 0 {
		g = n
		goto l
	}
	h = 0
	goto c
}
func Fn3382(m *base.Module, l0 int32) int32 {
	b := m.M
	var y, e, a, z, f, A, g, B, n, h, C, i, c, o, p, q int32
	var r, j, s, t, u, k, v, w, D, d, x, E, F, G, l int32
	y = m.G0
	e = y - 16
	m.G0 = e
	a = Fn3380(m, l0, e+12)
	b = m.M
	if a != 0 {
		goto d
	}
	l = 0
c:
	m.G0 = e + 16
	return l
d:
	if a&3 == 0 {
		c = a
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if z != 0 {
		goto e
	}
	x = a - a
f:
	E = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if x == E {
		l = a
		goto c
	}
	F = 0
	G = *(*int32)(unsafe.Add(b, _consts[2]))
	Fn4467(m, G, 16842662)
	b = m.M
	l = F
	goto c
b:
	x = d - a
	goto f
a:
	o = c + -5
	p = c + -4
g:
	q = 4
	r = o + q
	j = p + q
	s = *(*int32)(unsafe.Add(b, uint32(j)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = j
		goto g
	}
	u = r
	k = j
h:
	v = 1
	w = u + v
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if D != 0 {
		u = w
		k = k + v
		goto h
	}
	d = w
	goto b
e:
	f = a + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if A == 0 {
		d = f
		goto b
	}
	g = a + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		d = g
		goto b
	}
	n = 3
	h = a + n
	if h&n == 0 {
		c = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C == 0 {
		d = h
		goto b
	}
	i = a + 4
	if i&3 != 0 {
		d = i
		goto b
	}
	c = i
	goto a
}
func Fn3412(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, q, r, s, e, i, j, k, t, f, b, u, v, w, x int32
	var y, c, l, z, n, g, h, d, A int32
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&16 != 0 {
		goto d
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	e = Fn3310(m, 16861263)
	a = m.M
	if e == q {
		goto b
	}
	Fn4458(m, s, r, e)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k&64 == 0 {
		goto e
	}
	if k&32 == 0 {
		goto f
	}
	f = l0 + 20
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < b {
		goto h
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, v, 16883995)
	a = m.M
	d = u
a:
	return d
e:
	A = Fn3363(m, l0, 0, 128)
	a = m.M
	return A
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = t
	goto g
h:
	if f == 0 {
		goto i
	}
	if b == 1 {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		d = w*24 + 19690980
		goto a
	}
i:
	if b == 0 {
		d = 19690960
		goto a
	}
	if !(uint32(b) < 2147483631) {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, y, 16905618)
		a = m.M
		d = x
		goto a
	}
	c = Fn2589(m, b+17)
	a = m.M
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	l = *(*int32)(unsafe.Add(a, _consts[74]))
	if 1073741823 < l {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = l + 1
k:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b+16))) = uint8(z)
	g = c
l:
	if f == 0 {
		h = g
		goto c
	}
	if b == 0 {
		h = g
		goto c
	}
	base.MemoryCopy(m, g+16, f, b)
	d = g
	goto a
c:
	d = h
	goto a
j:
	n = Fn4493(m)
	a = m.M
	if n != 0 {
		g = n
		goto l
	}
	h = 0
	goto c
}
func Fn3420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, b, f, g, h, i, j, k, d int32
	_ = j
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if g&c != 0 {
		k = Fn3421(m, l0, l1, l2)
		a = m.M
		d = k
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[9]))
		j = Fn4454(m, i, 16951421, b)
		a = m.M
		d = h
	}
	m.G0 = b + 16
	return d
}
func Fn3447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, r, J, d, K, e, L, s, f, N, h, b, t, u, v, w int32
	var i, x, y, z, j, A, B, O, c, C, k, P, D, l, n, o int32
	var E, F, G, H, I, p, q int32
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if r&64 == g {
		q = g
		goto c
	}
	if l1&3 == 0 {
		b = l1
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if J != 0 {
		goto e
	}
	C = l1 - l1
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if C != k {
		q = g
		goto c
	}
	if r&32 == 0 {
		goto g
	}
	D = l0 + 20
h:
	l = 0
	if k == l {
		p = l
		goto d
	}
	n = D
	o = l1
	E = k
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if F != G {
		goto j
	}
	H = 1
	I = E + -1
	if I != 0 {
		n = n + H
		o = o + H
		E = I
		goto i
	}
	p = l
d:
	q = base.B2i32(p == 0)
c:
	return q
b:
	C = c - l1
	goto f
a:
	t = b + -5
	u = b + -4
k:
	v = 4
	w = t + v
	i = u + v
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = i
		goto k
	}
	z = w
	j = i
l:
	A = 1
	B = z + A
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if O != 0 {
		z = B
		j = j + A
		goto l
	}
	c = B
	goto b
e:
	d = l1 + 1
	if d&3 == 0 {
		b = d
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if K == 0 {
		c = d
		goto b
	}
	e = l1 + 2
	if e&3 == 0 {
		b = e
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if L == 0 {
		c = e
		goto b
	}
	s = 3
	f = l1 + s
	if f&s == 0 {
		b = f
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if N == 0 {
		c = f
		goto b
	}
	h = l1 + 4
	if h&3 != 0 {
		c = h
		goto b
	}
	b = h
	goto a
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	D = P
	goto h
j:
	p = F - G
	goto d
}
func Fn3474(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, h, e, i, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != -1 {
		g = c
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		if b&32 == 0 {
			h = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			e = h
		} else {
			if b&64 != 0 {
				d = 20
			} else {
				d = 28
			}
			e = l0 + d
		}
		i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		f = Fn5202(m, e, i*(int32(uint32(b)>>2)&7))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
		g = f
	}
	return g
}
func Fn3482(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, h, e, i, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != -1 {
		g = c
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		if b&32 == 0 {
			h = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			e = h
		} else {
			if b&64 != 0 {
				d = 20
			} else {
				d = 28
			}
			e = l0 + d
		}
		i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		f = Fn5202(m, e, i*(int32(uint32(b)>>2)&7))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
		g = f
	}
	return g
}
func Fn3485(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h int32
	var b int64
	c = Fn5336(m)
	a = m.M
	d = Fn2967(m, l1, 19647344, 1, base.B2i32(l1 == c))
	a = m.M
	if d < 0 {
		goto a
	}
	e = Fn5336(m)
	a = m.M
	f = Fn2967(m, l1, 19648080, 1, base.B2i32(l1 == e))
	a = m.M
	if f < 0 {
		goto a
	}
	g = Fn5336(m)
	a = m.M
	h = Fn2967(m, l1, 19648292, 1, base.B2i32(l1 == g))
	a = m.M
	if !(h < 0) {
		b = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = b
		return
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16819141
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16819359
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn3501(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, b, f, g, h, i, j, d int32
	_ = i
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if g&c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		d = int32(uint32(j)>>2) & 7
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		h = *(*int32)(unsafe.Add(a, _consts[9]))
		i = Fn4454(m, h, 16954429, b)
		a = m.M
		d = -1
	}
	m.G0 = b + 16
	return d
}
func Fn3565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, T, U, b, V, W, X, n, Y, o, Z, p, c, d, aa, ab int32
	var ac, q, g, j, ad, r, s, t, u, v, e, w, x, ae, y, z int32
	var A, af, B, ag, k, f, C, D, ah, E, F, G, H, I, J, K int32
	var h, L, N, ai, O, l, P, aj, Q, R, i int32
	_ = Y
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&16 != 0 {
		goto e
	}
	U = m.G0
	b = U - 16
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	if l1 != 19619644 {
		goto f
	}
	n = 16896318
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(b))) = 16781565
	Y = Fn4454(m, V, 16823403, b)
	a = m.M
	m.G0 = b + 16
	return 0
e:
	o = 0
	Z = Fn3435(m, l0, l1, o, 2147483647, -1)
	a = m.M
	if Z == o {
		goto h
	}
	p = 8
	c = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	if c != 0 {
		goto d
	}
	if d < d {
		goto d
	}
	aa = Fn3457(m, l0)
	a = m.M
	f = aa
a:
	return f
f:
	W = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	n = X
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C != 19646544 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D <= 1073741823 {
		goto j
	}
	i = l0
b:
	return i
d:
	if c < 0 {
		goto k
	}
	if -1 < d {
		goto l
	}
k:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, ac, 16906276)
	a = m.M
	f = ab
	goto a
l:
	q = 19697544
	if d < c {
		k = q
		goto c
	}
	if d <= c {
		k = q
		goto c
	}
	g = d - c
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if j&64 == 0 {
		goto m
	}
	if j&32 == 0 {
		goto n
	}
	r = l0 + 20
o:
	s = r + c
	if g != 1 {
		goto p
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	u = t & 255
	if t < 0 {
		goto q
	}
	v = u*24 + 19724404
r:
	f = v
	goto a
c:
	f = k
	goto a
m:
	z = l0 + 28
	A = int32(uint32(j)>>2) & 7
	if j&32 != 0 {
		B = z
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	B = af
s:
	ag = Fn3316(m, A, B+A*c, g)
	a = m.M
	k = ag
	goto c
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	r = ad
	goto o
p:
	e = Fn3297(m, g, 127)
	a = m.M
	if e != 0 {
		goto t
	}
	f = 0
	goto a
q:
	v = u<<5 + 19723380
	goto r
t:
	w = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if w&32 == 0 {
		goto u
	}
	if w&64 != 0 {
		goto v
	}
	x = 28
w:
	y = e + x
x:
	if g == 0 {
		k = e
		goto c
	}
	base.MemoryCopy(m, y, s, g)
	f = e
	goto a
u:
	ae = *(*int32)(unsafe.Add(a, uint32(e+28)))
	y = ae
	goto x
v:
	x = 20
	goto w
i:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if ah&16 != 0 {
		goto y
	}
	Fn4503(m, 16937790, 2441)
	a = m.M
	i = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D + 1
	i = l0
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if F&64 != 0 {
		K = 127
		goto z
	}
	G = 2
	H = int32(uint32(F)>>(uint(G)%32)) & 7
	if H == G {
		goto A
	}
	I = 1114111
B:
	if H == 1 {
		goto C
	}
	J = I
D:
	K = J
z:
	h = Fn3297(m, E, K)
	a = m.M
	if h != 0 {
		goto E
	}
	i = 0
	goto b
A:
	I = 65535
	goto B
C:
	J = 255
	goto D
E:
	L = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if L&32 == 0 {
		goto F
	}
	if L&64 != 0 {
		goto G
	}
	N = 28
H:
	O = h + N
I:
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if l&32 == 0 {
		goto J
	}
	if l&64 != 0 {
		goto K
	}
	P = 28
L:
	Q = l0 + P
M:
	R = int32(uint32(l)>>2) & 7 * E
	if R == 0 {
		goto N
	}
	base.MemoryCopy(m, O, Q, R)
N:
	i = h
	goto b
F:
	ai = *(*int32)(unsafe.Add(a, uint32(h+28)))
	O = ai
	goto I
G:
	N = 20
	goto H
J:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	Q = aj
	goto M
K:
	P = 20
	goto L
}
func Fn3566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, V, W, b, X, Y, Z, p, aa, q, ab, e, r, f, ac, j int32
	var ad, n, ae, af, s, g, k, ag, t, u, v, w, x, c, y, z int32
	var ah, A, B, C, ai, D, aj, l, d, E, F, ak, G, H, I, J int32
	var K, L, N, h, O, P, al, Q, o, R, am, S, T, i int32
	_ = aa
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&16 != 0 {
		goto d
	}
	W = m.G0
	b = W - 16
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	if l1 != 19619644 {
		goto e
	}
	p = 16896318
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(b))) = 16781544
	aa = Fn4454(m, X, 16823403, b)
	a = m.M
	m.G0 = b + 16
	return 0
d:
	q = 0
	ab = Fn3435(m, l0, l1, q, 2147483647, 1)
	a = m.M
	if ab == q {
		goto g
	}
	e = 0
	r = 8
	f = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	j = f - ac
	if j < f {
		goto h
	}
	ad = Fn3457(m, l0)
	a = m.M
	d = ad
a:
	return d
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	p = Z
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E != 19646544 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F <= 1073741823 {
		goto j
	}
	i = l0
b:
	return i
h:
	if j < f {
		goto k
	}
	n = f
l:
	if !(-1 < n) {
		ae = 0
		af = *(*int32)(unsafe.Add(a, _consts[35]))
		Fn4467(m, af, 16906276)
		a = m.M
		d = ae
		goto a
	}
	s = 19697544
	if j < e {
		l = s
		goto c
	}
	if f <= e {
		l = s
		goto c
	}
	g = n - e
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k&64 == 0 {
		goto m
	}
	if k&32 == 0 {
		goto n
	}
	t = l0 + 20
o:
	u = t + e
	if g != 1 {
		goto p
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	w = v & 255
	if v < 0 {
		goto q
	}
	x = w*24 + 19724404
r:
	d = x
	goto a
k:
	n = j
	goto l
c:
	d = l
	goto a
m:
	B = l0 + 28
	C = int32(uint32(k)>>2) & 7
	if k&32 != 0 {
		D = B
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	D = ai
s:
	aj = Fn3316(m, C, D+C*e, g)
	a = m.M
	l = aj
	goto c
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	t = ag
	goto o
p:
	c = Fn3297(m, g, 127)
	a = m.M
	if c != 0 {
		goto t
	}
	d = 0
	goto a
q:
	x = w<<5 + 19723380
	goto r
t:
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if y&32 == 0 {
		goto u
	}
	if y&64 != 0 {
		goto v
	}
	z = 28
w:
	A = c + z
x:
	if g == 0 {
		l = c
		goto c
	}
	base.MemoryCopy(m, A, u, g)
	d = c
	goto a
u:
	ah = *(*int32)(unsafe.Add(a, uint32(c+28)))
	A = ah
	goto x
v:
	z = 20
	goto w
i:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if ak&16 != 0 {
		goto y
	}
	Fn4503(m, 16937790, 2441)
	a = m.M
	i = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 1
	i = l0
	goto b
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if H&64 != 0 {
		N = 127
		goto z
	}
	I = 2
	J = int32(uint32(H)>>(uint(I)%32)) & 7
	if J == I {
		goto A
	}
	K = 1114111
B:
	if J == 1 {
		goto C
	}
	L = K
D:
	N = L
z:
	h = Fn3297(m, G, N)
	a = m.M
	if h != 0 {
		goto E
	}
	i = 0
	goto b
A:
	K = 65535
	goto B
C:
	L = 255
	goto D
E:
	O = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if O&32 == 0 {
		goto F
	}
	if O&64 != 0 {
		goto G
	}
	P = 28
H:
	Q = h + P
I:
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if o&32 == 0 {
		goto J
	}
	if o&64 != 0 {
		goto K
	}
	R = 28
L:
	S = l0 + R
M:
	T = int32(uint32(o)>>2) & 7 * G
	if T == 0 {
		goto N
	}
	base.MemoryCopy(m, Q, S, T)
N:
	i = h
	goto b
F:
	al = *(*int32)(unsafe.Add(a, uint32(h+28)))
	Q = al
	goto I
G:
	P = 20
	goto H
J:
	am = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	S = am
	goto M
K:
	R = 20
	goto L
}
func Fn3601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, c, B, h, i, j, k, C, e, f, l, D, d, n int32
	var o, E, p, b, q, F, r, G, s, t, u, v, w, x, H, g int32
	if l1 != 0 {
		goto f
	}
	Fn4503(m, 16937622, 714)
	a = m.M
d:
	p = -1
g:
	b = p
e:
	if b != -1 {
		goto h
	}
	q = 0
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if r == q {
		s = q
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = G
i:
	if s == 0 {
		goto j
	}
	return 0
a:
	return 19619644
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	goto a
j:
	x = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H == x {
		goto a
	}
	g = x
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t == 0 {
		goto a
	}
	u = 0
	if b < u {
		g = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if b < v {
		goto k
	}
	w = v
l:
	g = w
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&1 == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, A, 16928100)
		a = m.M
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(c)) {
		B = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		b = B * (1 - c&3)
		goto e
	}
	h = 3
	i = int32(uint32(c) >> (uint(h) % 32))
	j = c & h
	k = i<<2 + l1
	C = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = C
	f = k + 4
	l = i + -1
m:
	if 3 < uint32(e) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	d = D | e<<30
	n = l + -1
	if 0 < n {
		e = d
		f = f + -4
		l = n
		goto m
	}
	if d < 0 {
		goto n
	}
	b = d * (1 - j)
	goto e
c:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, E, 16800745)
	a = m.M
	goto d
n:
	if uint32(j) < 2 {
		goto c
	}
	o = -2147483648
	if d == o {
		p = o
		goto g
	}
	goto c
k:
	w = b
	goto l
}
func Fn3631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, b, E, g, o, F, G, H, I, J, h, p, K, j, q, L int32
	var N, O, P, e, Q, i, r, s, c, d, R, S, t, T, U, V int32
	var W, X, Y, u, v, k, w, x, y, l, n, Z, aa, z, A, f int32
	var B, C int32
	_ = J
	D = m.G0
	b = D - 16
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	E = m.G0
	g = E - 16
	m.G0 = g
	o = 1
	if l2 == 0 {
		h = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if F == 19611248 {
		goto d
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	h = 0
b:
	m.G0 = g + 16
	if h != 0 {
		goto c
	}
	C = -1
e:
	m.G0 = b + 16
	return C
c:
	p = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	K = m.G0
	j = K - 16
	m.G0 = j
	q = 4
	L = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&q != 0 {
		goto f
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, P, 16900653)
	a = m.M
	f = O
a:
	m.G0 = j + 16
	if f != 0 {
		goto g
	}
	B = -1
h:
	C = B
	goto e
d:
	G = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if G == 0 {
		h = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 16882307
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = Fn4454(m, I, 16804505, g)
	a = m.M
	h = H
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Q = Fn4626(m, 16940613, e, 1, 2)
	a = m.M
	if Q == 0 {
		f = 0
		goto a
	}
	i = 1
	if e < i {
		f = i
		goto a
	}
	r = e & 3
	if uint32(e) < 4 {
		w = 0
		x = b
		goto i
	}
	s = 0
	c = l1 + 28
	d = b
j:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	t = 4
	T = *(*int32)(unsafe.Add(a, uint32(d+t)))
	U = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	V = *(*int32)(unsafe.Add(a, uint32(d+8)))
	W = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	u = 16
	v = d + u
	k = s + t
	if e&2147483644 != k {
		s = k
		c = c + u
		d = v
		goto j
	}
	if r == 0 {
		f = i
		goto a
	}
	w = k
	x = v
i:
	y = r
	l = w<<2 + l1 + 16
	n = x
k:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	z = 4
	A = y + -1
	if A != 0 {
		y = A
		l = l + z
		n = n + z
		goto k
	}
	f = i
	goto a
g:
	B = 0
	goto h
}
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, A, n, b, B, h, o, C, D, E, F, e, G, g, p, q int32
	var c, d, H, I, r, J, K, L, N, O, P, s, t, i, u, v int32
	var w, j, k, Q, R, x, y, f, S, T, U, z int32
	l = 0
	A = m.G0
	n = 16
	b = A - n
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	B = m.G0
	h = B - n
	m.G0 = h
	o = 4
	C = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&o != 0 {
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, F, 16900653)
	a = m.M
	f = E
a:
	m.G0 = h + 16
	if f == 0 {
		z = l
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = Fn3633(m, l0, S, T)
	a = m.M
	z = U
c:
	m.G0 = b + 16
	return z
b:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G = Fn4626(m, 16940247, e, 1, 2)
	a = m.M
	if G == 0 {
		f = 0
		goto a
	}
	g = 1
	if e < g {
		f = g
		goto a
	}
	p = e & 3
	if uint32(e) < 4 {
		u = 0
		v = b
		goto d
	}
	q = 0
	c = l1 + 28
	d = b
e:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	r = 4
	J = *(*int32)(unsafe.Add(a, uint32(d+r)))
	K = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	N = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	O = *(*int32)(unsafe.Add(a, uint32(d+12)))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	s = 16
	t = d + s
	i = q + r
	if e&2147483644 != i {
		q = i
		c = c + s
		d = t
		goto e
	}
	if p == 0 {
		f = g
		goto a
	}
	u = i
	v = t
d:
	w = p
	j = u<<2 + l1 + 16
	k = v
f:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	x = 4
	y = w + -1
	if y != 0 {
		w = y
		j = j + x
		k = k + x
		goto f
	}
	f = g
	goto a
}
func Fn3721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))))
		if e&1 != 0 {
			h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = h + 1
			return 19619644
		}
		f = 0
		g = *(*int32)(unsafe.Add(a, _consts[77]))
		Fn4467(m, g, 16922469)
		a = m.M
		return f
	}
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn4467(m, d, 16841522)
	a = m.M
	return c
}
func Fn3755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var g, h, d, i, j, s, t, c, k, e, f, l, n, o, p, q int32
	var u, v, r, b int32
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(s) < uint32(j) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = t
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	u = Fn4493(m)
	a = m.M
	b = u
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 14
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
f:
	return b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
g:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var g, h, d, i, j, s, t, c, k, e, f, l, n, o, p, q int32
	var u, v, r, b int32
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(s) < uint32(j) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = t
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	u = Fn4493(m)
	a = m.M
	b = u
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 15
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
f:
	return b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
g:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16875504)
		a = m.M
		return s
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var g, h, d, i, j, s, t, c, k, e, f, l, n, o, p, q int32
	var u, v, r, b int32
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l8+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(s) < uint32(j) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = t
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	u = Fn4493(m)
	a = m.M
	b = u
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 18
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l7
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
f:
	return b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l8+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l8+4))) = r
g:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var g, h, d, i, j, s, t, c, k, e, f, l, n, o, p, q int32
	var u, v, r, b int32
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l8+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(s) < uint32(j) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = t
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	u = Fn4493(m)
	a = m.M
	b = u
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 19
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l7
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
f:
	return b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l8+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l8+4))) = r
g:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16786530)
		a = m.M
		return s
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 20
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var g, h, d, i, j, s, t, c, k, e, f, l, n, o, p, q int32
	var u, v, r, b int32
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l8+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(s) < uint32(j) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = t
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	u = Fn4493(m)
	a = m.M
	b = u
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 22
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l7
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
f:
	return b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l8+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l8+4))) = r
g:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16835916)
		a = m.M
		return s
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	c = w
e:
	if c == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	*(*int32)(unsafe.Add(a, uint32(c+44))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+40))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+36))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
	return c
c:
	x = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
f:
	c = q
	goto e
a:
	b = Fn2579(m, 8208)
	a = m.M
	if b == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(b+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = b
	f = (b+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	l = b
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16850769)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16849652)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 9
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16849732)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 10
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16848629)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 12
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16793272)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	c = w
e:
	if c == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 13
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
	return c
c:
	x = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
f:
	c = q
	goto e
a:
	b = Fn2579(m, 8208)
	a = m.M
	if b == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(b+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = b
	f = (b+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	l = b
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16866965)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	c = w
e:
	if c == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 15
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
	return c
c:
	x = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
f:
	c = q
	goto e
a:
	b = Fn2579(m, 8208)
	a = m.M
	if b == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(b+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = b
	f = (b+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	l = b
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16791637)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 22
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l1 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16785433)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 27
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, u, g, d, h, i, j, v, w, c, k, e, f, l, n, o int32
	var p, q, x, y, r, b, s int32
	if l1 == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, u, 16901563)
		a = m.M
		return t
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(v) < uint32(j) {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = w
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	x = Fn4493(m)
	a = m.M
	b = x
e:
	if b == 0 {
		return 0
	}
	s = 28
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+s))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	y = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var g, d, h, i, j, s, t, c, k, e, f, l, n, o, p, q int32
	var u, v, r, b int32
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(s) < uint32(j) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = t
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	u = Fn4493(m)
	a = m.M
	b = u
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 29
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
f:
	return b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
g:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, u, v, g, h, d, i, j, w, x, b, k, e, f, l int32
	var n, o, p, q, y, z, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16863310)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, v, 16863355)
		a = m.M
		return u
	}
	g = 16
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l4+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(w) < uint32(j) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = x
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	y = Fn4493(m)
	a = m.M
	c = y
e:
	if c == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l1
	return c
c:
	z = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = r
f:
	c = q
	goto e
a:
	b = Fn2579(m, 8208)
	a = m.M
	if b == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(b+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = b
	f = (b+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	l = b
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var g, h, d, i, j, s, t, c, k, e, f, l, n, o, p, q int32
	var u, v, r, b int32
	g = 32
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(s) < uint32(j) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = t
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	u = Fn4493(m)
	a = m.M
	b = u
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
f:
	return b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
g:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16875858)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 32
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l1 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16919598)
		a = m.M
		return s
	}
	g = 24
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	c = w
e:
	if c == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l5
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l1
	return c
c:
	x = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	c = q
	goto e
a:
	b = Fn2579(m, 8208)
	a = m.M
	if b == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(b+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = b
	f = (b+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	l = b
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16822687)
		a = m.M
		return s
	}
	g = 24
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	c = w
e:
	if c == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l5
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l1
	return c
c:
	x = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	c = q
	goto e
a:
	b = Fn2579(m, 8208)
	a = m.M
	if b == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(b+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = b
	f = (b+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	l = b
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16888376)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	c = w
e:
	if c == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
	return c
c:
	x = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
f:
	c = q
	goto e
a:
	b = Fn2579(m, 8208)
	a = m.M
	if b == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(b+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = b
	f = (b+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	l = b
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16853199)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	c = w
e:
	if c == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
	return c
c:
	x = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
f:
	c = q
	goto e
a:
	b = Fn2579(m, 8208)
	a = m.M
	if b == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(b+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	e = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = b
	f = (b+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	l = b
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var g, d, h, i, j, t, u, c, k, e, f, l, n, o, p, q int32
	var v, w, r, b, s int32
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(t) < uint32(j) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = u
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	v = Fn4493(m)
	a = m.M
	b = v
e:
	if b == 0 {
		goto f
	}
	s = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+s))) = l0
f:
	return b
c:
	w = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
g:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16936839)
		a = m.M
		return s
	}
	g = 32
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16901353)
		a = m.M
		return s
	}
	g = 32
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, e, i, u, v, f, w, c, g, x, y, z, A, j, k, d int32
	var B, l, C, n, h, o, p, D, b, q, r, s int32
	_ = C
	t = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	i = e + 41388
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[78]))))
	if u == 4 {
		goto d
	}
	v = Fn5066(m, i, 1589, i)
	a = m.M
	if v < 0 {
		s = t
		goto e
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	w = m.G0
	c = w - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if g == 19634640 {
		goto b
	}
	if g == 19635216 {
		goto b
	}
	x = Fn2866(m, g, 19634640)
	a = m.M
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	z = Fn2866(m, y, 19635216)
	a = m.M
	if z != 0 {
		goto b
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	b = -1
a:
	m.G0 = c + 16
	if b == 1 {
		goto f
	}
	q = 19571624
g:
	if b == -1 {
		goto h
	}
	r = q
i:
	s = r
e:
	return s
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A != 19646544 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if j != -1 {
		p = j
		goto c
	}
j:
	k = Fn2347(m, l1)
	a = m.M
	if k != -1 {
		p = k
		goto c
	}
	d = Fn4477(m)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if B == l {
		goto k
	}
	Fn4456(m, d)
	a = m.M
	b = -1
	goto a
c:
	D = Fn2663(m, f, l1, p, c+12)
	a = m.M
	b = D
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	C = Fn4454(m, l, 17017394, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		b = -1
		goto a
	}
	h = -1
	o = n + h
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		b = h
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = h
	goto a
f:
	q = 19571608
	goto g
h:
	r = 0
	goto i
}
func Fn3860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, e, i, f, j, g, b, c int32
	switch l1 + -1 {
	default:
	case 1:
		goto c
	case 2:
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+296)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h < 1073741824 {
		g = h
		b = d
		goto a
	}
	c = d
b:
	return c
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
	c = b
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= j {
		c = f
		goto b
	}
	g = j
	b = f
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i < 1073741824 {
		g = i
		b = e
		goto a
	}
	c = e
	goto b
}
func Fn3918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, A, B, i, j, C, b, k, p, q, r, D, s, E, c, t int32
	var l, u, F, d, G, v, e, w, f, g, H, h, I, n, x, J int32
	var o, y int32
	_, _, _ = E, G, H
	z = l1
	A = l2
	B = l3
	i = l0 + 24
	j = l0 + 40
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	b = C + 1
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if b < p {
		goto d
	}
	q = b
e:
	r = q + p
	D = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	s = Fn2580(m, r, D)
	a = m.M
	if s != 0 {
		f = s
		g = r
		goto a
	}
	E = Fn4493(m)
	a = m.M
	h = -1
b:
	if h < 0 {
		y = 0
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	n = 1
	x = I + n
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	o = J + x*3
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(o+2))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(o+n))) = uint8(A)
	y = n
f:
	return y
g:
	H = Fn4493(m)
	a = m.M
	h = -1
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = g
	h = 0
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if b < c {
		f = k
		g = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	l = t * c
	u = c << 1
	if b < u {
		d = u
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	d = F + b
h:
	if -1 < l {
		goto i
	}
	G = Fn4493(m)
	a = m.M
	h = -1
	goto b
d:
	q = 0
	goto e
i:
	v = d * t
	e = Fn2581(m, k, v)
	a = m.M
	if e == 0 {
		goto g
	}
	w = v - l
	if w == 0 {
		f = e
		g = d
		goto a
	}
	base.MemoryFill(m, e+l, int32(0), w)
	f = e
	g = d
	goto a
}
func Fn3956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, c, e, f, G, o, H, d, I, g, h, J, K, p, b, q int32
	var j, r, s, t, i, L, N, k, u, v, w, x, y, z, l, A int32
	var O, B, P, n, C, D, Q, E int32
	F = m.G0
	c = F - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19571608
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	o = 3
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	I = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	if h == I {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))) = K + -1
	Fn2386(m, h)
	a = m.M
	b = h
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	q = o
	j = b + 16
	r = 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + 4
	t = 1
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	if r&t != 0 {
		k = t
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(i+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+85))))
	k = int32(uint32(N&64) >> 6)
g:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	v = q + -1
	if v != 0 {
		q = v
		j = j + 4
		r = k
		goto f
	}
	if k == 0 {
		n = b
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	l = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	A = b + -4
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | O&3
	B = w + 3824
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	n = b
a:
	m.G0 = d + 16
	E = n
i:
	m.G0 = c + 16
	return E
c:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
k:
	Q = Fn2800(m, f, e)
	a = m.M
	E = Q
	goto i
b:
	n = 0
	goto a
d:
	p = Fn4590(m, 19637168, o)
	a = m.M
	if p != 0 {
		b = p
		goto e
	}
	goto b
	goto b
}
func Fn3968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, g, p, K, L, q, r, d, h, N, s, t, u, v, w, O int32
	var l, n, x, P, i, y, z, j, A, B, k, o, Q, C, R, D int32
	var E, b, S, T, F, c, f, G, U, H, V, e, I int32
	J = m.G0
	g = J - 16
	m.G0 = g
	p = g + 12
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	if l1 != 0 {
		goto g
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	k = -1
e:
	if k != -1 {
		goto h
	}
	o = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if C == o {
		D = o
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = R
i:
	if D != 0 {
		I = o
		goto j
	}
h:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E != 0 {
		goto k
	}
	b = k
l:
	if uint32(b) < 1114112 {
		goto m
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, T, 17019090)
	a = m.M
	e = S
a:
	I = e
j:
	m.G0 = g + 16
	return I
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = *(*int32)(unsafe.Add(a, uint32(K+84)))
	q = L & 16777216
	if q != 0 {
		d = l1
		goto f
	}
	r = Fn509(m, l1)
	a = m.M
	if r != 0 {
		d = r
		goto f
	}
	k = -1
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(h) {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+12)))
	j = N * (1 - h&3)
b:
	if q != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	k = j
	goto e
n:
	s = 3
	t = int32(uint32(h) >> (uint(s) % 32))
	u = h & s
	v = 1 - u
	w = t<<2 + d
	O = *(*int32)(unsafe.Add(a, uint32(w+8)))
	l = O
	n = w + 4
	x = t + -1
o:
	if 4 <= uint32(l) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	i = P | l<<30
	y = x + -1
	if 0 < y {
		l = i
		n = n + -4
		x = y
		goto o
	}
	if i < 0 {
		goto p
	}
	j = i * v
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	j = -1
	goto b
p:
	if uint32(u) < 2 {
		goto d
	}
	z = -2147483648
	if i == z {
		j = z
		goto b
	}
	goto d
k:
	b = E>>31 ^ 2147483647
	goto l
m:
	if 255 < uint32(b) {
		goto q
	}
	if uint32(b) < 128 {
		goto r
	}
	F = b<<5 + 19723380
s:
	e = F
	goto a
q:
	c = Fn3297(m, 1, b)
	a = m.M
	if c != 0 {
		goto t
	}
	e = 0
	goto a
r:
	F = b*24 + 19724404
	goto s
t:
	f = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if f&28 != 8 {
		goto u
	}
	if f&32 == 0 {
		goto v
	}
	if f&64 != 0 {
		goto w
	}
	G = 28
x:
	*(*uint16)(unsafe.Add(a, uint32(c+G))) = uint16(b)
	e = c
	goto a
u:
	if f&32 == 0 {
		goto y
	}
	if f&64 != 0 {
		goto z
	}
	H = 28
A:
	*(*int32)(unsafe.Add(a, uint32(c+H))) = b
	e = c
	goto a
v:
	U = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(b)
	e = c
	goto a
w:
	G = 20
	goto x
y:
	V = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(V))) = b
	e = c
	goto a
z:
	H = 20
	goto A
}
func Fn3975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, d, c, i, j, k, b, l, n, o, e, p, f, q int32
	_ = p
	if uint32(l2+-1) < 2 {
		goto b
	}
	g = Fn4626(m, 16800486, l2, 1, 2)
	a = m.M
	if g == 0 {
		return 0
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		f = 0
		goto a
	}
	d = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	i = *(*int32)(unsafe.Add(a, uint32(c+d)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&16 != 0 {
		f = c
		goto a
	}
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if c != 19619644 {
		goto c
	}
	e = 16896318
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(b))) = 16800486
	p = Fn4454(m, l, 16823403, b)
	a = m.M
	m.G0 = b + 16
	return 0
a:
	q = Fn537(m, h, f)
	a = m.M
	return q
c:
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	o = *(*int32)(unsafe.Add(a, uint32(n+12)))
	e = o
	goto d
}
func Fn3988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, e, b, f, p, q, g, r, h, d, s, i, c, j, t int32
	var k, l int32
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	e = *(*int32)(unsafe.Add(a, uint32(o+56)))
	if e == n {
		goto a
	}
	b = e
d:
	f = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < f {
		goto b
	}
	if f != 1 {
		goto e
	}
	d = b
c:
	if d != 0 {
		s = Fn4084(m)
		a = m.M
		return s
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	c = Fn4086(m, i)
	a = m.M
	if c != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if j != 0 {
		goto g
	}
	return 19619644
a:
	d = 0
	goto c
b:
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h != 0 {
		b = h
		goto d
	}
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(b+28)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	g = q & -2
	r = *(*int32)(unsafe.Add(a, uint32(g+120)))
	if uint32(p) < uint32(g+r<<1+128) {
		goto b
	}
	d = b
	goto c
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
h:
	return c
g:
	t = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if t != 0 {
		goto i
	}
	k = 19619644
j:
	return k
i:
	k = 0
	goto j
}
func Fn4006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, o, p, b, q, r, s, t, u, v, h, w, i, d int32
	var e, j, k, l, n int32
	c = m.G0
	f = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	g = l1 << 13
	if uint32(f+g) < uint32(c) {
		n = 0
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if o != 0 {
		k = 1
		l = f
		goto c
	}
	p = m.G0
	b = p - 48
	m.G0 = b
	q = Fn9342(m)
	a = m.M
	r = Fn9333(m, q, b)
	a = m.M
	if r != 0 {
		goto a
	}
	s = Fn9327(m, b, b+40)
	a = m.M
	t = Fn9328(m, b, b+36, b+44)
	a = m.M
	u = Fn9326(m, b)
	a = m.M
	if s|t|u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = w + h
	e = v + h
d:
	*(*int32)(unsafe.Add(a, uint32(l0+792))) = d + 8192
	*(*int32)(unsafe.Add(a, uint32(l0+784))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+800))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+796))) = d
	*(*int32)(unsafe.Add(a, uint32(l0+788))) = d + 16384
	m.G0 = b + 48
	j = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	k = base.B2i32(uint32(c) <= uint32(j+g))
	l = j
c:
	n = k & base.B2i32(uint32(l+-16384) <= uint32(c))
b:
	m.G0 = c
	return n
a:
	i = (b + 4127) & -4096
	d = i + -4000000
	e = i
	goto d
}
func Fn4052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, n, d, e, o, h, i, j, p, k, f, q, b, l, r, s int32
	var c, t, u, v, w, x int32
	_, _, _ = o, r, x
	g = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if g == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if n != 0 {
		goto d
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	o = base.B2i32(l2 < d-e)
	if l2 < d-e {
		goto e
	}
	h = 19583344
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if l2 < d-e {
		goto g
	}
	j = 16894860
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1+72)))
	k = 16
	f = *(*int32)(unsafe.Add(a, uint32(p+l2<<2+k)))
	q = m.G0
	b = q - k
	m.G0 = b
	if f == 0 {
		goto a
	}
	l = Fn3381(m, f)
	a = m.M
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	r = Fn4459(m, l0, i, j, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[82]))
	if i != s {
		goto a
	}
	c = Fn4477(m)
	a = m.M
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[82]))
	v = Fn4470(m, c, u)
	a = m.M
	if v == t {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if w != 0 {
		goto b
	}
	x = Fn2355(m, c, 19717060, f)
	a = m.M
b:
	Fn4456(m, c)
	a = m.M
a:
	m.G0 = b + 16
d:
	return
e:
	h = 19583348
	goto f
g:
	j = 16888243
	goto h
}
func Fn4060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, s, b, t, u, i, j, v, k, w, e, x, y, l, z, A int32
	var f, n, d, o, p, c, q, r, g int32
	h = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+108)))
	if u != 0 {
		g = h
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, uint32(l2+4)))
		v = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
		if v&32 != 0 {
			e = i
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j+52)))
			if k == 0 {
				e = i
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(k+12)))
				e = base.B2i32(w != 0)
			}
		}
		if e != 0 {
			g = h
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l2+4)))
			y = *(*int32)(unsafe.Add(a, uint32(x+12)))
			*(*int32)(unsafe.Add(a, uint32(b))) = y
			l = 0
			z = *(*int32)(unsafe.Add(a, _consts[9]))
			A = m.G0
			f = A - 16
			m.G0 = f
			n = l0 + 88
			d = *(*int32)(unsafe.Add(a, uint32(n)))
			*(*int32)(unsafe.Add(a, uint32(n))) = l
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
			if d == l {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < o {
				} else {
					p = o + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = p
					if p != 0 {
					} else {
						Fn2323(m, d)
						a = m.M
					}
				}
			}
			c = Fn3324(m, 16826369, b)
			a = m.M
			if c == 0 {
			} else {
				Fn4458(m, l0, z, c)
				a = m.M
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < q {
				} else {
					r = q + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = r
					if r != 0 {
					} else {
						Fn2323(m, c)
						a = m.M
					}
				}
			}
			m.G0 = f + 16
			g = -1
		}
	}
	m.G0 = b + 16
	return g
}
func Fn4078(m *base.Module) int32 {
	b := m.M
	var g, h, c, a, d, i, j, e, k, f int32
	g = 0
	h = *(*int32)(unsafe.Add(b, _consts[5]))
	c = *(*int32)(unsafe.Add(b, uint32(h+56)))
	if c == g {
		goto a
	}
	a = c
c:
	d = int32(*(*int8)(unsafe.Add(b, uint32(a+38))))
	if 2 < d {
		goto b
	}
	if d != 1 {
		goto d
	}
	return a
a:
	return 0
b:
	f = *(*int32)(unsafe.Add(b, uint32(a+4)))
	if f != 0 {
		a = f
		goto c
	}
	goto a
d:
	i = *(*int32)(unsafe.Add(b, uint32(a+28)))
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	e = j & -2
	k = *(*int32)(unsafe.Add(b, uint32(e+120)))
	if uint32(i) < uint32(e+k<<1+128) {
		goto b
	}
	return a
}
func Fn4080(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, e, i, f, j, k, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if c == 0 {
		goto b
	}
	b = c
c:
	d = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < d {
		goto d
	}
	if d == 1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = h & -2
	i = *(*int32)(unsafe.Add(a, uint32(e+120)))
	if uint32(e+i<<1+128) <= uint32(g) {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if f != 0 {
		b = f
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = *(*int32)(unsafe.Add(a, uint32(j+3844)))
	return k
a:
	l = *(*int32)(unsafe.Add(a, uint32(b+16)))
	return l
}
func Fn4085(m *base.Module) int32 {
	a := m.M
	var c, i, e, b, f, j, k, g, l, h, n, d int32
	c = 0
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	e = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if e == c {
		d = c
		goto a
	}
	b = e
c:
	f = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < f {
		goto d
	}
	if f == 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+28)))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	g = k & -2
	l = *(*int32)(unsafe.Add(a, uint32(g+120)))
	if uint32(g+l<<1+128) <= uint32(j) {
		goto b
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h != 0 {
		b = h
		goto c
	}
	d = c
a:
	return d
b:
	n = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = n
	goto a
}
func Fn4099(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, f, p, g, q, h, r, s, e, i, d, j, k, c, l int32
	var n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != 0 {
		goto c
	}
e:
	switch l2 + -1 {
	case 0:
		g = 16831897
		goto d
	case 1:
		goto f
	default:
	}
c:
	m.G0 = b + 16
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	h = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = m.G0
	e = s - 16
	m.G0 = e
	i = l0 + 88
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if d == h {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	c = Fn3324(m, g, b)
	a = m.M
	if c == 0 {
		goto b
	}
	Fn4458(m, l0, r, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	m.G0 = e + 16
	goto c
f:
	g = 16831808
	goto d
}
func Fn4110(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = Fn4105(m, l0)
	a = m.M
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(b+16)))
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		return c
	}
	return 0
}
func Fn4111(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = Fn4105(m, l0)
	a = m.M
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(b+20)))
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		return c
	}
	return 0
}
func Fn4116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = Fn4105(m, l1)
	a = m.M
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(b+16)))
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		g = Fn4117(m, l0, c, l1, l2)
		a = m.M
		return g
	}
	return 0
}
func Fn4118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = Fn4105(m, l1)
	a = m.M
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(b+20)))
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		g = Fn4119(m, l0, c, l1, l2)
		a = m.M
		return g
	}
	return 0
}
func Fn4121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, t, d, c, u, v, h, i, j, k, f, l, n, o, p, w int32
	var x, y, b, g, q, r, s, z int32
	_ = y
	e = 0
	t = m.G0
	d = t - 32
	m.G0 = d
	c = Fn4105(m, l1)
	a = m.M
	if c == e {
		b = e
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(c+4)))
		if u != 19637168 {
			v = Fn2340(m, c, 19705204, d+28)
			a = m.M
			if -1 < v {
				j = *(*int32)(unsafe.Add(a, uint32(d)+28))
				if j != 0 {
					k = Fn2345(m, j)
					a = m.M
					f = *(*int32)(unsafe.Add(a, uint32(d)+28))
					l = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < l {
					} else {
						n = l + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = n
						if n != 0 {
						} else {
							Fn2323(m, f)
							a = m.M
						}
					}
					if k <= 0 {
						o = *(*int32)(unsafe.Add(a, uint32(c)))
						if 1073741823 < o {
						} else {
							p = o + -1
							*(*int32)(unsafe.Add(a, uint32(c))) = p
							if p != 0 {
							} else {
								Fn2323(m, c)
								a = m.M
							}
						}
						if k != 0 {
							b = 0
						} else {
							w = 0
							x = *(*int32)(unsafe.Add(a, _consts[83]))
							*(*int32)(unsafe.Add(a, uint32(d)+20)) = 17020987
							*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
							y = Fn4454(m, x, 16822567, d+16)
							a = m.M
							b = w
						}
					} else {
						b = c
					}
				} else {
					b = c
				}
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < h {
					b = e
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = i
					if i != 0 {
						b = e
					} else {
						Fn2323(m, c)
						a = m.M
						b = e
					}
				}
			}
		} else {
			b = c
		}
	}
	m.G0 = d + 32
	if b != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b+16)))
		q = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < q {
		} else {
			*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			if s != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		z = Fn4117(m, l0, g, l1, l2)
		a = m.M
		return z
	}
	return 0
}
func Fn4122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, t, d, c, u, v, h, i, j, k, f, l, n, o, p, w int32
	var x, y, b, g, q, r, s, z int32
	_ = y
	e = 0
	t = m.G0
	d = t - 32
	m.G0 = d
	c = Fn4105(m, l1)
	a = m.M
	if c == e {
		b = e
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(c+4)))
		if u != 19637168 {
			v = Fn2340(m, c, 19705204, d+28)
			a = m.M
			if -1 < v {
				j = *(*int32)(unsafe.Add(a, uint32(d)+28))
				if j != 0 {
					k = Fn2345(m, j)
					a = m.M
					f = *(*int32)(unsafe.Add(a, uint32(d)+28))
					l = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < l {
					} else {
						n = l + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = n
						if n != 0 {
						} else {
							Fn2323(m, f)
							a = m.M
						}
					}
					if k <= 0 {
						o = *(*int32)(unsafe.Add(a, uint32(c)))
						if 1073741823 < o {
						} else {
							p = o + -1
							*(*int32)(unsafe.Add(a, uint32(c))) = p
							if p != 0 {
							} else {
								Fn2323(m, c)
								a = m.M
							}
						}
						if k != 0 {
							b = 0
						} else {
							w = 0
							x = *(*int32)(unsafe.Add(a, _consts[83]))
							*(*int32)(unsafe.Add(a, uint32(d)+20)) = 17021003
							*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
							y = Fn4454(m, x, 16822567, d+16)
							a = m.M
							b = w
						}
					} else {
						b = c
					}
				} else {
					b = c
				}
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < h {
					b = e
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = i
					if i != 0 {
						b = e
					} else {
						Fn2323(m, c)
						a = m.M
						b = e
					}
				}
			}
		} else {
			b = c
		}
	}
	m.G0 = d + 32
	if b != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b+20)))
		q = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < q {
		} else {
			*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			if s != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		z = Fn4119(m, l0, g, l1, l2)
		a = m.M
		return z
	}
	return 0
}
func Fn4153(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, e, f, g, b int32
	_ = g
	d = m.G0
	a = d - 16
	m.G0 = a
	switch l0 + -1 {
	case 0:
		b = 38
	default:
		*(*int32)(unsafe.Add(c, uint32(a))) = l0
		e = 0
		f = *(*int32)(unsafe.Add(c, _consts[8]))
		g = Fn4454(m, f, 16902994, a)
		c = m.M
		b = e
	case 3:
		b = 39
	}
	m.G0 = a + 16
	return b
}
func Fn4159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, v, d, w, x, y, k, l, g, z, h, e, A, n, b int32
	var o, i, B, C, p, D, q, r, f, j, s, t int32
	var E, F, G, H, I int64
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	d = Fn4236(m, v, l2, 1)
	a = m.M
	if d != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		x = *(*int32)(unsafe.Add(a, uint32(w+728)))
		y = Fn4234(m, x, d)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = l
			if l != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
		g = y
	} else {
		g = -1
	}
	if 0 <= g {
		z = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		h = *(*int32)(unsafe.Add(a, uint32(z+28)))
		E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
		F = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(c))) = F
		e = -1
		A = m.G0
		n = 16
		b = A - n
		m.G0 = b
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 429496729644
		o = h + 8
		G = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(b))) = G
		i = h + n
		B = *(*int32)(unsafe.Add(a, uint32(i)))
		C = Fn4148(m, b, B+1)
		a = m.M
		if C == e {
			j = e
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(o))) = p
			D = *(*int32)(unsafe.Add(a, uint32(b)+4))
			*(*int32)(unsafe.Add(a, uint32(h+12))) = D
			q = *(*int32)(unsafe.Add(a, uint32(i)))
			r = q + 1
			*(*int32)(unsafe.Add(a, uint32(i))) = r
			if r == 0 {
				j = e
			} else {
				f = p + q*44
				*(*int32)(unsafe.Add(a, uint32(f))) = 81
				*(*int32)(unsafe.Add(a, uint32(f+4))) = g
				H = *(*int64)(unsafe.Add(a, uint32(c)))
				*(*int64)(unsafe.Add(a, uint32(f+8))) = H
				I = *(*int64)(unsafe.Add(a, uint32(c)+8))
				*(*int64)(unsafe.Add(a, uint32(f+16))) = I
				j = 0
			}
		}
		m.G0 = b + 16
		if j == -1 {
			s = e
		} else {
			s = 0
		}
		t = s
	} else {
		t = -1
	}
	m.G0 = c + 16
	return t
}
func Fn4178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var I, r, e, i, J, c, K, s, t, j, u, L, k, v, l, w int32
	var N, f, n, x, y, z, A, b, O, o, g, P, B, d, C, p int32
	var Q, R, D, S, E, F, h, q, G, H int32
	var T, U, V, W, X int64
	I = m.G0
	r = 16
	e = I - r
	m.G0 = e
	i = -1
	J = m.G0
	c = J - r
	m.G0 = c
	K = Fn1954(m, l3, l4, c+12)
	a = m.M
	if K < 0 {
		b = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	j = Fn1812(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j == 0 {
		b = i
		goto a
	}
	u = -1
	L = Fn1964(m, l3, l4, j)
	a = m.M
	if u < L {
		f = t
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		b = u
		goto a
	}
	l = -1
	w = v + l
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w == 0 {
		z = k
		A = l
		goto c
	}
	b = l
a:
	m.G0 = c + 16
	if b == -1 {
		H = i
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	o = *(*int32)(unsafe.Add(a, uint32(O+28)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = U
	g = -1
	P = m.G0
	B = 16
	d = P - B
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	C = o + 8
	V = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	p = o + B
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	R = Fn4148(m, d, Q+1)
	a = m.M
	if R == g {
		q = g
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = S
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	F = E + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F == 0 {
		q = g
		goto d
	}
	h = D + E*44
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	*(*int32)(unsafe.Add(a, uint32(h+4))) = b
	W = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(h+8))) = W
	X = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = X
	q = 0
d:
	m.G0 = d + 16
	if q == -1 {
		goto g
	}
	G = 0
h:
	H = G
f:
	m.G0 = e + 16
	return H
c:
	Fn2323(m, z)
	a = m.M
	b = A
	goto a
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x <= 1073741823 {
		goto i
	}
	b = f
	goto a
e:
	N = Fn1790(m, s)
	a = m.M
	f = N
	goto b
i:
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	if y != 0 {
		b = f
		goto a
	}
	z = n
	A = f
	goto c
g:
	G = g
	goto h
}
func Fn4235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, y, f, z, b, k, A, l, n, g, o, B, h, p, i int32
	var q, C, e, j, r, s, t, u, c, v, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	d = Fn4236(m, x, l1, 1)
	a = m.M
	if d == 0 {
		return -1
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	f = *(*int32)(unsafe.Add(a, uint32(y+728)))
	z = m.G0
	b = z - 16
	m.G0 = b
	k = -1
	A = Fn1954(m, f, d, b+12)
	a = m.M
	if A < 0 {
		c = k
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f+8)))
	g = Fn1812(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g == 0 {
		c = k
		goto a
	}
	o = -1
	B = Fn1964(m, f, d, g)
	a = m.M
	if o < B {
		e = n
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		c = o
		goto a
	}
	i = -1
	q = p + i
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	if q == 0 {
		t = h
		u = i
		goto c
	}
	c = i
a:
	m.G0 = b + 16
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	return c
c:
	Fn2323(m, t)
	a = m.M
	c = u
	goto a
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if r <= 1073741823 {
		goto f
	}
	c = e
	goto a
e:
	C = Fn1790(m, l)
	a = m.M
	e = C
	goto b
f:
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	if s != 0 {
		c = e
		goto a
	}
	t = j
	u = e
	goto c
}
func Fn4246(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, e, a, b, h, f, g int32
	d = *(*int32)(unsafe.Add(c, uint32(l0+48)))
	e = *(*int32)(unsafe.Add(c, uint32(d+36)))
	if !(1 <= e) {
		return 0
	}
	a = d + 48
	b = e + -1
a:
	h = *(*int32)(unsafe.Add(c, uint32(a)))
	f = h + -3
	g = base.B2i32(uint32(f) < 9) & int32(base.Ui32(int32(423))>>(uint(f&65535)%32))
	if g != 0 {
		goto b
	}
	if b != 0 {
		a = a + 32
		b = b + -1
		goto a
	}
b:
	return g
}
func Fn4247(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, f, h, e, c, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if b == 0 {
		e = d
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
			e = d
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
			h = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			e = h
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	c = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if c == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	return
}
func Fn4263(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d = c + 32
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	f = c + 28
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(e+36))) = g
	return b
}
func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ac, g, d, ad, y, z, A, B, C, ae, D, E, F, h, af, ag int32
	var s, ah, ai, t, u, aj, G, ak, al, c, am, an, b, H, ao, v int32
	var I, i, ap, j, aq, ar, as, at, J, au, k, av, l, aw, ax, ay int32
	var az, K, aA, aB, aC, aD, aE, f, aF, L, aG, aH, aI, aJ, n, N int32
	var e, w, aK, O, P, aL, x, aM, aN, aO, aP, aQ, aR, aS, aT, Q int32
	var R, S, T, o, U, V, p, W, X, q, Y, Z, r, aa, ab int32
	var aU, aV, aW, aX, aY int64
	_, _ = ad, aC
	ac = m.G0
	g = ac - 16
	m.G0 = g
	d = Fn2580(m, 1, 68)
	a = m.M
	if d != 0 {
		goto n
	}
	ad = Fn4493(m)
	a = m.M
o:
	c = 0
p:
	m.G0 = g + 16
	if c == 0 {
		return 0
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = m.G0
	b = an - 80
	m.G0 = b
	H = -1
	ao = Fn4182(m, c, l0)
	a = m.M
	if ao == H {
		f = H
		goto a
	}
	v = -1
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch I + v {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	aC = Fn4454(m, aB, 16903061, b)
	a = m.M
	f = v
a:
	m.G0 = b + 80
	if f < 0 {
		L = 0
		goto t
	}
	aF = Fn4274(m, c, base.B2i32(am != 3))
	a = m.M
	L = aF
t:
	aG = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aG == 0 {
		goto u
	}
	aH = Fn4477(m)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+56))))
	if aI != 1 {
		e = 0
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+48)))
	n = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		e = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	e = n
j:
	w = c + 48
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn4239(m, aK)
	a = m.M
	O = c + 52
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	aL = *(*int32)(unsafe.Add(a, uint32(P+8)))
	x = aL + -1
	if x < 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(P+12)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+x<<2)))
	aO = Fn928(m, aN, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	aQ = Fn515(m, aP, x)
	a = m.M
	if -1 < aQ {
		goto w
	}
	Fn4471(m, 16867495, 0)
	a = m.M
w:
	if e == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	aT = Fn5008(m, aS, e)
	a = m.M
	if -1 < aT {
		goto d
	}
	Fn4471(m, 16912141, 0)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	Fn4456(m, aH)
	a = m.M
u:
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if T == 0 {
		goto x
	}
	Fn5525(m, T)
	a = m.M
x:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto e
	}
	Fn2323(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(c+64)))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	Fn2323(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	Fn2323(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if r == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto h
	}
	Fn2323(m, r)
	a = m.M
h:
	Fn2582(m, c)
	a = m.M
	return L
n:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 64424509440
	y = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+44))) = y
	if y == 0 {
		goto b
	}
	z = 0
	A = Fn1692(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+52))) = A
	if A == z {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	C = d + 8
	ae = Fn4559(m, l0, l1, C)
	a = m.M
	if ae == 0 {
		goto b
	}
	if l5 == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < D {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = D + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d+64))) = l5
	E = 8
	F = d + E
	if l2 != 0 {
		goto z
	}
	h = g + E
A:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	s = af | ag
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	aU = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d+28))) = aU
	if l3 != -1 {
		t = l3
		goto B
	}
	ah = Fn5356(m)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(ah+140)))
	t = ai
B:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d+56))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = t
	aj = Fn3912(m, l0, l4, l1, t, s, u, 1, l5)
	a = m.M
	if aj == u {
		goto b
	}
	G = Fn5524(m, l0, l1, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+4))) = G
	if G != 0 {
		c = d
		goto p
	}
	ak = Fn4469(m)
	a = m.M
	if ak != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, al, 16903467)
	a = m.M
b:
	Fn4279(m, d)
	a = m.M
	goto o
z:
	h = l2
	goto A
i:
	f = 0
	goto a
s:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = Fn4149(m, c, aD)
	a = m.M
	if aE == -1 {
		f = v
		goto a
	}
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if av < 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(l+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
C:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	K = -1
	aA = Fn4176(m, c, b+32, k, 1)
	a = m.M
	if aA != K {
		goto i
	}
	f = K
	goto a
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if ap < 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(j+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
D:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	J = -1
	au = Fn4176(m, c, b+16, i, 0)
	a = m.M
	if au != J {
		goto i
	}
	f = J
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967297
	goto D
l:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967297
	goto C
v:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	if e == Q {
		goto c
	}
	goto d
	goto d
}
func Fn4314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, w, i, c, x, g, j, y, z, A, B, C, D, k, d, e int32
	var E, F, G, H, b, l, n, o, p, q, I, r, s, t, J, K int32
	var L, N, O, P, f, u int32
	var v int64
	h = 0
	w = m.G0
	i = 16
	c = w - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	x = m.G0
	g = x - i
	m.G0 = g
	if l1 == h {
		goto b
	}
	j = 4
	y = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&j == 0 {
		goto b
	}
	if l2 == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+84)))
	if B&536870912 == 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	C = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	D = Fn4610(m, l1+16, C, l2, 0, 16848275, 19656308, g+12)
	a = m.M
	k = D
g:
	m.G0 = g + 16
	if k == 0 {
		u = h
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if F&16 != 0 {
		goto i
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, H, 16835437)
	a = m.M
	f = G
a:
	u = f
h:
	m.G0 = c + 16
	return u
b:
	Fn4503(m, 16938006, 1435)
	a = m.M
	k = 0
	goto g
i:
	b = Fn4588(m, 19655544)
	a = m.M
	if b == 0 {
		f = 0
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	if e == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
e:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = v
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	*(*int64)(unsafe.Add(a, uint32(b+32))) = v
	o = Fn2347(m, d)
	a = m.M
	if o != -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = -1
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p < 1073741824 {
		goto l
	}
	f = 0
	goto a
k:
	I = Fn5201(m, b)
	a = m.M
	r = I ^ o
	s = -2
	if uint32(r) < uint32(s) {
		goto m
	}
	t = s
n:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = t
	J = Fn4585(m, d)
	a = m.M
	if J == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if K != 19637168 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	if L != 0 {
		goto c
	}
o:
	if e == 0 {
		goto d
	}
	N = Fn4585(m, e)
	a = m.M
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if O != 19637168 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	if P == 0 {
		goto d
	}
c:
	Fn4583(m, b)
	a = m.M
d:
	f = b
	goto a
l:
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		f = 0
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = 0
	goto a
m:
	t = r
	goto n
}
func Fn4317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	b = 0
a:
	return b
}
func Fn4334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, o, p, q, r, s, b, t, u, v, w, x, y, z, A int32
	var B, C, g, h, i, e, f, D, E, F, j, G, H, c, k, l int32
	_, _, _, _ = r, z, C, F
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 19655884 {
		s = m.G0
		b = s - 48
		m.G0 = b
		t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if t == 19655544 {
			v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			if v == 19655884 {
				x = *(*int32)(unsafe.Add(a, uint32(l1+20)))
				if x == 0 {
					A = *(*int32)(unsafe.Add(a, uint32(l1+12)))
					if l0 == A {
						g = *(*int32)(unsafe.Add(a, _consts[5]))
						h = *(*int32)(unsafe.Add(a, uint32(g+136)))
						if h != 0 {
							f = h
						} else {
							i = 0
							e = Fn4287(m)
							a = m.M
							if e == i {
								f = i
							} else {
								*(*int32)(unsafe.Add(a, uint32(g+136))) = e
								f = e
							}
						}
						D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
						if f == D {
							*(*int32)(unsafe.Add(a, uint32(l1+20))) = 1
							j = *(*int32)(unsafe.Add(a, uint32(l1+16)))
							if j != 0 {
								H = Fn4300(m, l0, j)
								a = m.M
								c = H
							} else {
								G = Fn4302(m, l0)
								a = m.M
								c = G
							}
						} else {
							*(*int32)(unsafe.Add(a, uint32(b))) = l1
							E = *(*int32)(unsafe.Add(a, _consts[2]))
							F = Fn4454(m, E, 16784015, b)
							a = m.M
							c = -1
						}
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
						B = *(*int32)(unsafe.Add(a, _consts[2]))
						C = Fn4454(m, B, 16848315, b+16)
						a = m.M
						c = -1
					}
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
					y = *(*int32)(unsafe.Add(a, _consts[77]))
					z = Fn4454(m, y, 16911892, b+32)
					a = m.M
					c = -1
				}
			} else {
				w = *(*int32)(unsafe.Add(a, _consts[9]))
				Fn4467(m, w, 16926814)
				a = m.M
				c = -1
			}
		} else {
			u = *(*int32)(unsafe.Add(a, _consts[9]))
			Fn4467(m, u, 16926775)
			a = m.M
			c = -1
		}
		m.G0 = b + 48
		if c != 0 {
			k = 0
		} else {
			k = 19619644
		}
		l = k
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[9]))
		r = Fn4454(m, q, 16959496, d)
		a = m.M
		l = p
	}
	m.G0 = d + 16
	return l
}
func Fn4356(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, d, o, C, p, q, r, s, D, e, E, i, j, t, u, v int32
	var b, f, k, g, w, F, x, c, l, y, z, G, n, h, H, A int32
	var I int64
	_ = H
	B = m.G0
	d = B - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	C = *(*int32)(unsafe.Add(a, uint32(o+3720)))
	p = C + 952
	if p == 0 {
		goto h
	}
	q = o + 5524
	if q != 0 {
		goto i
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
j:
	m.G0 = d + 16
	return
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	r = 4
	s = *(*int32)(unsafe.Add(a, uint32(l2+r)))
	D = *(*int32)(unsafe.Add(a, uint32(s+84)))
	e = *(*int32)(unsafe.Add(a, uint32(d+8+int32(uint32(D)>>7)&r)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E == 0 {
		goto a
	}
	i = e + 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j != 0 {
		goto k
	}
	t = 1
l:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(t)
	if j == 0 {
		goto a
	}
	Fn5082(m, i)
	a = m.M
a:
	u = e + 12
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		goto b
	}
	b = v
c:
	f = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if k == 19619644 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g < 1 {
		goto e
	}
	if 1073741824 <= uint32(g) {
		goto d
	}
	if g == 1073741823 {
		goto m
	}
	w = g
n:
	*(*int32)(unsafe.Add(a, uint32(k))) = w
d:
	F = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if F == s {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if x != 0 {
		b = x
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
p:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G == 0 {
		goto f
	}
	n = e + 8
	h = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	H = base.B2i32(h == 1)
	if h == 1 {
		goto q
	}
	A = h
r:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(A)
	if h == 1 {
		goto f
	}
	Fn5083(m, n)
	a = m.M
f:
	goto j
k:
	t = j
	goto l
o:
	I = *(*int64)(unsafe.Add(a, uint32(b+20)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto p
e:
	c = *(*int32)(unsafe.Add(a, uint32(b+4)))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = c
t:
	if c == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
u:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	Fn2578(m, b)
	a = m.M
	if c != 0 {
		b = c
		goto c
	}
	goto b
m:
	w = 1073741824
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	goto t
q:
	A = 0
	goto r
}
func Fn4363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, c int32
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&8 != 0 {
		i = Fn4364(m, l0, l1, 8, 1756, l2)
		a = m.M
		c = i
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		g = *(*int32)(unsafe.Add(a, _consts[9]))
		h = Fn4454(m, g, 16959418, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn4373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, g, p, c, h, q, r, b, e, i, d, s, t, f, j, k int32
	var l, n int32
	o = m.G0
	g = o - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	p = m.G0
	c = p - 48
	m.G0 = c
	h = c + 12
	Fn3245(m, h)
	a = m.M
	q = Fn3325(m, h, l3, l4)
	a = m.M
	if -1 < q {
		goto c
	}
	Fn3249(m, c+12)
	a = m.M
	b = 0
d:
	m.G0 = c + 48
	if b == 0 {
		goto a
	}
	e = Fn4461(m, l0)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i != -5524 {
		goto e
	}
	Fn4479(m)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	f = t
b:
	Fn4458(m, l0, f, b)
	a = m.M
	Fn4486(m, l0, e)
	a = m.M
	if l1 == 0 {
		goto g
	}
	j = Fn4461(m, l0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
h:
	Fn1185(m, j, l1)
	a = m.M
	Fn4451(m, l0, j)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	m.G0 = g + 16
	return
c:
	r = Fn3264(m, c+12)
	a = m.M
	b = r
	goto d
e:
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	if d == 0 {
		goto f
	}
	if e == 0 {
		f = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if s != d {
		f = d
		goto b
	}
	Fn4451(m, l0, e)
	a = m.M
	f = d
	goto b
}
func Fn4376(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1+20)))
		if d == 0 {
		} else {
			m.T0[d].(func(*base.Module, int32))(m, c)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	}
	e = l1 + 4
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, g, d, e int64
	var f, h int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	c = -1
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	if l3 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = l3
	}
	if l1 == 0 {
		e = c
	} else {
		if l1 != 0 {
			g = *(*int64)(unsafe.Add(a, uint32(l1+3648)))
			d = g
		} else {
			h = *(*int32)(unsafe.Add(a, _consts[77]))
			Fn4467(m, h, 16931478)
			a = m.M
			d = -1
		}
		e = d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l4
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = e
	return
}
func Fn4395(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if d == 0 {
		} else {
			m.T0[d].(func(*base.Module, int32))(m, c)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	}
	e = l0 + 4
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, i, e, f int64
	var g, b, h, j int32
	c = 0
	g = 8
	b = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	d = -1
	h = l2 + g
	*(*int64)(unsafe.Add(a, uint32(h))) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.B2i32(l1 == 19571608)
	if b == 0 {
		f = d
	} else {
		if b != 0 {
			i = *(*int64)(unsafe.Add(a, uint32(b+3648)))
			e = i
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[77]))
			Fn4467(m, j, 16931478)
			a = m.M
			e = -1
		}
		f = e
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1773
	*(*int64)(unsafe.Add(a, uint32(h))) = f
	return 0
}
func Fn4456(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, b, d, e int32
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	c = g + 88
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	if b == f {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4478(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, e, b, f, d, g, c, h int32
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	e = j + 88
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if b != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(b+4)))
		g = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < g {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		c = *(*int32)(unsafe.Add(a, uint32(b+20)))
		if c == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		return
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	return
}
func Fn4481(m *base.Module) int32 {
	a := m.M
	var f, g, c, b, d, e int32
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	g = *(*int32)(unsafe.Add(a, uint32(f+92)))
	c = g
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if d != 0 {
		c = d
		goto a
	}
	return 0
b:
	if b == 19619644 {
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	return b
}
func Fn4488(m *base.Module) {
	a := m.M
	var h, c, i, d, e, b, j, f, g int32
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	i = *(*int32)(unsafe.Add(a, uint32(c+92)))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == h {
	} else {
		if d == 19619644 {
		} else {
			e = c + 88
			b = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = 0
			j = *(*int32)(unsafe.Add(a, uint32(b+4)))
			Fn4458(m, c, j, b)
			a = m.M
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = g
				if g != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
		}
	}
	return
}
func Fn4492(m *base.Module) int32 {
	a := m.M
	var h, i, j, c, d, k, l, e, n, b, f, g int32
	_ = h
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	c = 16861263
	d = Fn9540(m, c)
	a = m.M
	if -1 < d {
		e = 0
		n = Fn3308(m, c, d, 1, e, e)
		a = m.M
		b = n
	} else {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, l, 16876201)
		a = m.M
		b = k
	}
	if b == 0 {
	} else {
		Fn4458(m, j, i, b)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, k, G, n, H, I, J, e, l, p, q, f, r, s, K int32
	var t, u, L, g, o, h, N, O, P, Q, v, R, S, T, U, V int32
	var W, c, X, Y, b, Z, aa, ab, ac, d, ad, ae, i, w, x, j int32
	var y, z, af, A, B, C, D int32
	if l1 != 0 {
		goto i
	}
	E = 0
	F = m.G0
	k = F - 64
	m.G0 = k
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, _consts[40]))
	if n == E {
		goto j
	}
	if n != 27 {
		goto k
	}
	H = Fn7545(m)
	a = m.M
	if H != 0 {
		goto a
	}
k:
	I = Fn5862(m, n)
	a = m.M
	e = I
l:
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	l = Fn5125(m, 17017967, k)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	if l == 0 {
		goto a
	}
	f = Fn901(m, l0, l, 0)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	if s != 0 {
		goto e
	}
	Fn2323(m, l)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn4458(m, G, K, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
a:
	m.G0 = k + 64
	return 0
i:
	L = 0
	g = *(*int32)(unsafe.Add(a, _consts[40]))
	o = Fn9540(m, l1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	if N == L {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	Q = Fn3308(m, l1, o, O, P, 0)
	a = m.M
	c = Q
f:
	if c == 0 {
		goto c
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = g
	Y = m.G0
	b = Y - 64
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	if g == X {
		goto n
	}
	if g != 27 {
		goto o
	}
	aa = Fn7545(m)
	a = m.M
	if aa != 0 {
		goto b
	}
o:
	ab = Fn5862(m, g)
	a = m.M
	d = ab
p:
	if d == 0 {
		goto b
	}
	if c == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	ad = Fn5125(m, 17017972, b+16)
	a = m.M
	i = ad
r:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	if i == 0 {
		goto b
	}
	j = Fn901(m, l0, i, 0)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	if j == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn4458(m, Z, af, j)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		goto b
	}
	Fn2323(m, j)
	a = m.M
b:
	m.G0 = b + 64
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	return 0
j:
	J = Fn3310(m, 16839811)
	a = m.M
	e = J
	goto l
m:
	v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	if v != 0 {
		R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
		S = Fn3339(m, l1, o, v, R)
		a = m.M
		c = S
		goto f
	}
	T = Fn5310(m, h)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(T+76)))
	V = Fn3358(m, U)
	a = m.M
	W = Fn3371(m, l1, o, V, 0)
	a = m.M
	c = W
	goto f
n:
	ac = Fn3310(m, 16839811)
	a = m.M
	d = ac
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ae = Fn5125(m, 17017967, b)
	a = m.M
	i = ae
	goto r
}
func Fn4498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, x, i, y, l, e, z, f, n, o, g, A, h, p, q int32
	var c, r, B, s, C, D, E, d, t, u, b, F, v, w int32
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	x = m.G0
	i = x - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l1
	y = *(*int32)(unsafe.Add(a, _consts[85]))
	l = Fn616(m, l0, y)
	a = m.M
	if l < j {
		b = j
	} else {
		if l != 0 {
			if l1 != 0 {
				c = Fn1927(m)
				a = m.M
				if c == 0 {
					b = j
				} else {
					if l2 != 0 {
						r = l2
					} else {
						r = 19619644
					}
					B = Fn2031(m, c, 16898845, r)
					a = m.M
					if B < 0 {
						d = 0
					} else {
						if l3 != 0 {
							s = l3
						} else {
							s = 19619644
						}
						C = Fn2031(m, c, 16875198, s)
						a = m.M
						if C < 0 {
							d = 0
						} else {
							D = Fn2031(m, c, 16866944, 19619644)
							a = m.M
							if D < 0 {
								d = 0
							} else {
								E = Fn895(m, l0, i+12, 1, c)
								a = m.M
								d = E
							}
						}
					}
					t = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < t {
						b = d
					} else {
						u = t + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = u
						if u != 0 {
							b = d
						} else {
							Fn2323(m, c)
							a = m.M
							b = d
						}
					}
				}
			} else {
				g = 0
				A = *(*int32)(unsafe.Add(a, _consts[9]))
				h = Fn3310(m, 16789347)
				a = m.M
				if h == g {
					b = g
				} else {
					Fn4458(m, k, A, h)
					a = m.M
					p = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < p {
						b = g
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(h))) = q
						if q != 0 {
							b = g
						} else {
							Fn2323(m, h)
							a = m.M
							b = g
						}
					}
				}
			}
		} else {
			e = 0
			z = *(*int32)(unsafe.Add(a, _consts[9]))
			f = Fn3310(m, 16838686)
			a = m.M
			if f == e {
				b = e
			} else {
				Fn4458(m, k, z, f)
				a = m.M
				n = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < n {
					b = e
				} else {
					o = n + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = o
					if o != 0 {
						b = e
					} else {
						Fn2323(m, f)
						a = m.M
						b = e
					}
				}
			}
		}
	}
	m.G0 = i + 16
	if b == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(b+4)))
		Fn4458(m, k, F, b)
		a = m.M
		v = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = w
			if w != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, z, i, A, n, e, B, f, o, p, g, C, h, q int32
	var r, c, s, D, t, E, u, F, G, d, v, w, b, H, x, y int32
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, _consts[85]))
	z = m.G0
	i = z - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	A = *(*int32)(unsafe.Add(a, _consts[85]))
	n = Fn616(m, l, A)
	a = m.M
	if n < j {
		b = j
	} else {
		if n != 0 {
			if l0 != 0 {
				c = Fn1927(m)
				a = m.M
				if c == 0 {
					b = j
				} else {
					if l1 != 0 {
						s = l1
					} else {
						s = 19619644
					}
					D = Fn2031(m, c, 16898845, s)
					a = m.M
					if D < 0 {
						d = 0
					} else {
						if l2 != 0 {
							t = l2
						} else {
							t = 19619644
						}
						E = Fn2031(m, c, 16875198, t)
						a = m.M
						if E < 0 {
							d = 0
						} else {
							if l3 != 0 {
								u = l3
							} else {
								u = 19619644
							}
							F = Fn2031(m, c, 16866944, u)
							a = m.M
							if F < 0 {
								d = 0
							} else {
								G = Fn895(m, l, i+12, 1, c)
								a = m.M
								d = G
							}
						}
					}
					v = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < v {
						b = d
					} else {
						w = v + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = w
						if w != 0 {
							b = d
						} else {
							Fn2323(m, c)
							a = m.M
							b = d
						}
					}
				}
			} else {
				g = 0
				C = *(*int32)(unsafe.Add(a, _consts[9]))
				h = Fn3310(m, 16789347)
				a = m.M
				if h == g {
					b = g
				} else {
					Fn4458(m, k, C, h)
					a = m.M
					q = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < q {
						b = g
					} else {
						r = q + -1
						*(*int32)(unsafe.Add(a, uint32(h))) = r
						if r != 0 {
							b = g
						} else {
							Fn2323(m, h)
							a = m.M
							b = g
						}
					}
				}
			}
		} else {
			e = 0
			B = *(*int32)(unsafe.Add(a, _consts[9]))
			f = Fn3310(m, 16838686)
			a = m.M
			if f == e {
				b = e
			} else {
				Fn4458(m, k, B, f)
				a = m.M
				o = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < o {
					b = e
				} else {
					p = o + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = p
					if p != 0 {
						b = e
					} else {
						Fn2323(m, f)
						a = m.M
						b = e
					}
				}
			}
		}
	}
	m.G0 = i + 16
	if b == 0 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(b+4)))
		Fn4458(m, k, H, b)
		a = m.M
		x = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = y
			if y != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, y, i, z, n, e, A, f, o, p, g, B, h, q int32
	var r, c, s, C, t, D, E, F, d, u, v, b, G, w, x int32
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, _consts[85]))
	y = m.G0
	i = y - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	z = *(*int32)(unsafe.Add(a, _consts[85]))
	n = Fn616(m, l, z)
	a = m.M
	if n < j {
		b = j
	} else {
		if n != 0 {
			if l0 != 0 {
				c = Fn1927(m)
				a = m.M
				if c == 0 {
					b = j
				} else {
					if l1 != 0 {
						s = l1
					} else {
						s = 19619644
					}
					C = Fn2031(m, c, 16898845, s)
					a = m.M
					if C < 0 {
						d = 0
					} else {
						if l2 != 0 {
							t = l2
						} else {
							t = 19619644
						}
						D = Fn2031(m, c, 16875198, t)
						a = m.M
						if D < 0 {
							d = 0
						} else {
							E = Fn2031(m, c, 16866944, 19619644)
							a = m.M
							if E < 0 {
								d = 0
							} else {
								F = Fn895(m, l, i+12, 1, c)
								a = m.M
								d = F
							}
						}
					}
					u = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < u {
						b = d
					} else {
						v = u + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = v
						if v != 0 {
							b = d
						} else {
							Fn2323(m, c)
							a = m.M
							b = d
						}
					}
				}
			} else {
				g = 0
				B = *(*int32)(unsafe.Add(a, _consts[9]))
				h = Fn3310(m, 16789347)
				a = m.M
				if h == g {
					b = g
				} else {
					Fn4458(m, k, B, h)
					a = m.M
					q = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < q {
						b = g
					} else {
						r = q + -1
						*(*int32)(unsafe.Add(a, uint32(h))) = r
						if r != 0 {
							b = g
						} else {
							Fn2323(m, h)
							a = m.M
							b = g
						}
					}
				}
			}
		} else {
			e = 0
			A = *(*int32)(unsafe.Add(a, _consts[9]))
			f = Fn3310(m, 16838686)
			a = m.M
			if f == e {
				b = e
			} else {
				Fn4458(m, k, A, f)
				a = m.M
				o = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < o {
					b = e
				} else {
					p = o + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = p
					if p != 0 {
						b = e
					} else {
						Fn2323(m, f)
						a = m.M
						b = e
					}
				}
			}
		}
	}
	m.G0 = i + 16
	if b == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(b+4)))
		Fn4458(m, k, G, b)
		a = m.M
		w = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = x
			if x != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, s, t, g, d, h, i, j, k, q, u, v, l, e, n, r int32
	var o, w, f, b, c int32
	p = 4
	s = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&p == 0 {
		c = l1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = l1 - g
	if d < 0 {
		c = d
		goto a
	}
	if g < 1 {
		c = d
		goto a
	}
	h = l0 + 16
	i = d
	j = g + -1
c:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	q = 4
	u = *(*int32)(unsafe.Add(a, uint32(k+q)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&q == 0 {
		b = i
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = i - l
	if e < 0 {
		b = e
		goto b
	}
	if l < 1 {
		b = e
		goto b
	}
	n = k + 16
	r = e
	o = l + -1
d:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	f = Fn4538(m, w, r)
	a = m.M
	if f < 0 {
		b = f
		goto b
	}
	if o != 0 {
		n = n + 4
		r = f
		o = o + -1
		goto d
	}
	b = f
b:
	if b < 0 {
		c = b
		goto a
	}
	if j != 0 {
		h = h + 4
		i = b
		j = j + -1
		goto c
	}
	c = b
a:
	return c
}
func Fn4552(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, e, c, q, f, r, s, b, t, g, h, i, u, v, j int32
	var d, k, l int32
	var n int64
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	e = p + 88
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = q & -2
	r = *(*int32)(unsafe.Add(a, uint32(f+40)))
	s = *(*int32)(unsafe.Add(a, uint32(f+48)))
	b = Fn4590(m, 19605132, r+s)
	a = m.M
	if b == 0 {
		goto c
	}
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(t)
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	*(*int32)(unsafe.Add(a, uint32(b+36))) = g
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b+28))) = n
	*(*int64)(unsafe.Add(a, uint32(b+16))) = n
c:
	if b != 0 {
		goto d
	}
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		Fn2323(m, c)
		a = m.M
		return b
	}
a:
	return b
d:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	j = v + 88
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	if d == u {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = b
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
	goto a
}
func Fn4560(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	b = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = b
	c = l0 + 40
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = c
	d = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = d
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	e = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = b
	*(*int32)(unsafe.Add(a, uint32(e))) = e
	return
}
func Fn4569(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, j, e, f, k, g, l, h, i, n int32
	b = l0 + 3788
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == b {
	} else {
		d = l0 + 3776
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		e = -4
		f = j & e
		*(*int32)(unsafe.Add(a, uint32(f))) = c
		k = *(*int32)(unsafe.Add(a, uint32(l0+3792)))
		g = c + 4
		l = *(*int32)(unsafe.Add(a, uint32(g)))
		h = 3
		*(*int32)(unsafe.Add(a, uint32(g))) = l&h | f
		i = k & e
		*(*int32)(unsafe.Add(a, uint32(i))) = l0 + 3772
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = n&h | i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+3792))) = b
	return
}
func Fn4584(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, i, f, g, j, k, l, h, n, o int32
	d = l0 + -8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		e = -4
		c = l0 + e
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		f = i & e
		*(*int32)(unsafe.Add(a, uint32(f))) = b
		g = b + 4
		j = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = j&3 | f
		k = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = k
		l = *(*int32)(unsafe.Add(a, _consts[0]))
		h = l + 3824
		n = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = n + -1
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o & 1
	}
	return
}
func Fn4602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, k, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	c = 4
	f = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if g&c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		k = Fn4600(m, l0, l0+16, j, l1, b+12, 0)
		a = m.M
		d = k
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, i, 16900702)
		a = m.M
		d = h
	}
	m.G0 = b + 16
	return d
}
func Fn4603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, k, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	c = 4
	f = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if g&c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		k = Fn4600(m, l0, l0+16, j, l1, b+12, 0)
		a = m.M
		d = k
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, i, 16900702)
		a = m.M
		d = h
	}
	m.G0 = b + 16
	return d
}
func Fn4607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, b, e, i, f, j, k, l, g, n, o, p int32
	_ = l
	if l0 != 0 {
	} else {
		c = 4
		d = l1 + c
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		if h < 1 {
		} else {
			b = c
			e = 0
			for {
				i = *(*int32)(unsafe.Add(a, uint32(l1)))
				f = i + b
				j = *(*int32)(unsafe.Add(a, uint32(f+-4)))
				k = *(*int32)(unsafe.Add(a, uint32(f)))
				l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, 0, j)
				a = m.M
				g = e + 1
				n = *(*int32)(unsafe.Add(a, uint32(d)))
				if g < n {
					b = b + 8
					e = g
					continue
				}
				break
				break
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		Fn2582(m, p)
		a = m.M
	}
	return l0
}
func Fn4641(m *base.Module) int32 {
	a := m.M
	var e, c, f, g, h, i, b, j, k, l, n, d, o, p, q int32
	_, _, _ = g, l, p
	e = m.G0
	c = e - 16
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if f != 0 {
	} else {
		g = 0
		h = 1
		*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(h)
		i = m.G0
		b = i - 32
		m.G0 = b
		j = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
		if j != 0 {
		} else {
			k = 1
			*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(k)
			*(*int32)(unsafe.Add(a, uint32(b+16))) = 16980930
			*(*int32)(unsafe.Add(a, uint32(b))) = 16982798
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16980213
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16939955
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16980974
			l = Fn5146(m, 19926480, 73, 16823214, b)
			a = m.M
		}
		m.G0 = b + 32
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16944292
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19926480
		*(*int32)(unsafe.Add(a, uint32(c))) = 16982804
		n = m.G0
		d = n - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
		o = *(*int32)(unsafe.Add(a, uint32(d)+12))
		p = Fn9516(m, 19947808, 300, 16823383, o)
		a = m.M
		q = 0
		*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(q)
		m.G0 = d + 16
	}
	m.G0 = c + 16
	return 19947808
}
func Fn4665(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, l, D, E, n, F, G, H, I, J, K, o, L, N, c int32
	var i, b, j, p, d, q, r, s, O, t, P, k, f, Q, u, g int32
	var R, v, w, h, S, T, U, V, x, W, X, Y, Z, y, aa, ab int32
	var z, ac, A, e int32
	_, _ = Q, R
	B = Fn5698(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[89]))
	if base.B2i32(B == C) == 0 {
		goto a
	}
	l = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	E = *(*int32)(unsafe.Add(a, _consts[90]))
	if D != E {
		goto a
	}
	n = l0 + 12
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F & -3
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	H = Fn5698(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[89]))
	if base.B2i32(H == I) == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[90]))
	if G != J {
		goto a
	}
	K = Fn7546(m, l0)
	a = m.M
	if !(-1 < K) {
		o = l0 + 12
		L = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = L | 2
		return -1
	}
a:
	N = m.G0
	c = N - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = i + 20
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j != 0 {
		goto d
	}
	p = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	d = i + 16
	if j == 0 {
		goto f
	}
	Fn5082(m, b)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 0 {
		goto g
	}
	r = 12
	s = q + r
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = O | 4
	t = l0 + r
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = P & -5
	k = 0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Q = base.B2i32(f == 1)
	if f == 1 {
		goto h
	}
	u = f
i:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	if f == 1 {
		e = k
		goto b
	}
	Fn5083(m, b)
	a = m.M
	e = k
b:
	m.G0 = c + 16
	return e
d:
	p = j
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	R = base.B2i32(g == 1)
	if g == 1 {
		goto j
	}
	v = g
k:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	if g == 1 {
		goto l
	}
	Fn5083(m, b)
	a = m.M
l:
	w = 12
	h = l0 + w
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S & -5
	T = Fn4664(m, d, c+w)
	a = m.M
	if T == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U | 4
	e = -1
	goto b
h:
	u = k
	goto i
j:
	v = 0
	goto k
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V < 1 {
		goto n
	}
	x = l0 + 12
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = W | 4
n:
	X = Fn5362(m)
	a = m.M
	if X == 0 {
		goto c
	}
	Y = Fn5336(m)
	a = m.M
	if i != Y {
		goto c
	}
	Z = Fn4664(m, 19667108, c+12)
	a = m.M
	if Z == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	y = l0 + 12
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aa | 4
	e = -1
	goto b
c:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	e = A
	goto b
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab < 1 {
		goto c
	}
	z = l0 + 12
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ac | 4
	goto c
}
func Fn4669(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, b, g, j, h, e, i, c int32
	d = 0
	f = l0 + 104
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	g = l0 + 12
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j & -9
	if b == d {
		c = d
	} else {
		Fn4458(m, l0, b, 0)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
			c = -1
		} else {
			e = -1
			i = h + e
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
				c = e
			} else {
				Fn2323(m, b)
				a = m.M
				c = e
			}
		}
	}
	return c
}
func Fn4688(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, b, w, j, x, f, y, g, e, k, c, z, l, h, n, Q int32
	var o, A, p, q, B, R, r, d, s, t, C, D, E, S, F, G int32
	var T, H, I, J, U, u, K, L, i, v, N, V, W, X, Y, Z int32
	var aa, O int32
	P = m.G0
	b = P - 16
	m.G0 = b
	w = 12
	j = l0 + w
	x = b + w
	f = l0 + 76
	y = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= y {
		goto e
	}
	v = 1
b:
	if v == 0 {
		goto f
	}
	N = 0
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4458(m, W, V, N)
	a = m.M
	O = N
g:
	m.G0 = b + 16
	return O
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, X, Y)
	a = m.M
	O = aa
	goto g
e:
	g = l0 + 44
	e = y
h:
	k = e & 255 << 2
	c = *(*int32)(unsafe.Add(a, uint32(j+k)))
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if z != 19658056 {
		goto i
	}
	l = g + k
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	n = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if Q <= n {
		goto a
	}
	o = c + 16
	A = *(*int32)(unsafe.Add(a, uint32(o+h<<2)))
	if A != 0 {
		goto j
	}
	p = e + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(p)
	q = 2
	*(*int32)(unsafe.Add(a, uint32(l))) = h + q
	B = base.I32_extend8_s(p) << (uint(q) % 32)
	*(*int32)(unsafe.Add(a, uint32(g+B))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(o+n<<(uint(q)%32))))
	*(*int32)(unsafe.Add(a, uint32(j+B))) = R
	i = p
c:
	if 0 <= base.I32_extend8_s(i) {
		e = i
		goto h
	}
	v = 1
	goto b
a:
	L = e + -1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(L)
	i = L
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	u = e + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(u)
	K = base.I32_extend8_s(u) << 2
	*(*int32)(unsafe.Add(a, uint32(g+K))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+K))) = C
	i = u
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 2
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = U
	v = 0
	goto b
i:
	r = g + k
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if z != 19657844 {
		goto l
	}
	if 31 < d {
		goto a
	}
	s = c + d<<2 + 8
	t = d + 1
m:
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if C != 0 {
		goto k
	}
	D = t + 1
	if D == 33 {
		goto a
	}
	s = s + 4
	t = D
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = A
	H = o + n<<2
	I = h
	J = l
	goto d
l:
	E = d + 1
	S = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if S <= E {
		goto a
	}
	F = c + 16
	G = 2
	T = *(*int32)(unsafe.Add(a, uint32(F+d<<(uint(G)%32))))
	*(*int32)(unsafe.Add(a, uint32(x))) = T
	H = F + E<<(uint(G)%32)
	I = d
	J = r
	goto d
}
func Fn4698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, h, i, e, c, f, g, a int32
	b = 19620436
	h = *(*int32)(unsafe.Add(d, uint32(l0+4)))
	if h != 19657632 {
		a = b
	} else {
		if uint32(l2+-4) < 4294967294 {
			a = b
		} else {
			i = *(*int32)(unsafe.Add(d, uint32(l1+4)))
			if i != 19657632 {
				a = b
			} else {
				e = 0
				c = Fn4682(m, l0, l1)
				d = m.M
				if c < e {
					a = e
				} else {
					if l2 == 3 {
						f = base.B2i32(c == 0)
					} else {
						f = c
					}
					if f != 0 {
						g = 19571608
					} else {
						g = 19571624
					}
					a = g
				}
			}
		}
	}
	return a
}
func Fn4701(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, d, o, h, i, p, q, r, j, s, t, e, b, k int32
	var l, n, u, v int32
	f = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
	} else {
		g = -4
		d = l0 + g
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		h = o & g
		*(*int32)(unsafe.Add(a, uint32(h))) = c
		i = c + 4
		p = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = p&3 | h
		q = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = q
		r = *(*int32)(unsafe.Add(a, _consts[0]))
		j = r + 3824
		s = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = s + -1
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = t & 1
	}
	e = 8
	for {
		b = *(*int32)(unsafe.Add(a, uint32(l0+e)))
		if b == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < k {
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = l
				if l != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
		}
		n = e + 4
		if n != 136 {
			e = n
			continue
		}
		break
		break
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(u+160)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn4702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, c int32
	b = 0
b:
	d = l0 + b
	e = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		c = h
		goto a
	}
d:
	i = b + 8
	if i != 128 {
		b = i
		goto b
	}
	c = 0
a:
	return c
}
func Fn4704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var e, a, b, f, g, h, i, j, c int32
	e = 0
	a = *(*int32)(unsafe.Add(d, uint32(l0+8)))
	if a+-1 < e {
		c = e
		goto a
	}
	b = a<<2 + l0 + 12
	f = a
b:
	g = *(*int32)(unsafe.Add(d, uint32(b)))
	if g == 0 {
		goto c
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	d = m.M
	if h != 0 {
		c = h
		goto a
	}
c:
	i = 0
	j = f + -1
	if i < j {
		b = b + -4
		f = j
		goto b
	}
	c = i
a:
	return c
}
func Fn4706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var e, a, b, f, g, h, i, j, c int32
	e = 0
	a = *(*int32)(unsafe.Add(d, uint32(l0+8)))
	if a+-1 < e {
		c = e
		goto a
	}
	b = a<<2 + l0 + 12
	f = a
b:
	g = *(*int32)(unsafe.Add(d, uint32(b)))
	if g == 0 {
		goto c
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	d = m.M
	if h != 0 {
		c = h
		goto a
	}
c:
	i = 0
	j = f + -1
	if i < j {
		b = b + -4
		f = j
		goto b
	}
	c = i
a:
	return c
}
func Fn4710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, k, e, G, j, H, b, f, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, I, g, z, J, A, B, K, L, C, c, D int32
	var d, h, E, N, O, P, i int32
	F = m.G0
	k = 16
	e = F - k
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	if G != 0 {
		goto g
	}
	d = 1
b:
	switch d {
	default:
		i = 0
	case 1:
		goto h
	case 2:
		goto i
	}
c:
	m.G0 = e + 16
	return i
h:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4458(m, P, O, l1)
	a = m.M
	i = N
	goto c
i:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		i = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	i = h
	goto c
g:
	j = Fn2347(m, l1)
	a = m.M
	if j == -1 {
		d = 0
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = H
	f = 0
j:
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l != 19658056 {
		goto k
	}
	n = 1
	o = *(*int32)(unsafe.Add(a, uint32(b+12)))
	p = n << (uint(int32(uint32(j)>>(uint(f)%32))) % 32)
	if o&p == 0 {
		c = n
		goto a
	}
	q = b + base.I32_popcnt(o&int32(int64(p)+int64(int32(-1))))<<3
	r = *(*int32)(unsafe.Add(a, uint32(q+20)))
	s = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if s == 0 {
		D = r
		goto d
	}
	t = 0
	u = Fn2344(m, l1, s, 2)
	a = m.M
	if u < t {
		c = t
		goto a
	}
	v = 1
	if u == v {
		C = r
		goto e
	}
	c = v
a:
	d = c
	goto b
d:
	b = D
	f = f + 5
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = C
	c = 2
	goto a
k:
	if l != 19657844 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(f)%32))&31<<2+8)))
	if w != 0 {
		D = w
		goto d
	}
	d = 1
	goto b
l:
	x = 1
	y = b + 8
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if I < x {
		c = x
		goto a
	}
	g = b + 20
	z = 0
m:
	J = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	A = Fn2344(m, l1, J, 2)
	a = m.M
	if 0 <= A {
		goto n
	}
	d = 0
	goto b
f:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	C = L
	goto e
n:
	if A == 1 {
		goto f
	}
	B = z + 2
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if B < K {
		g = g + 8
		z = B
		goto m
	}
	c = 1
	goto a
	goto f
}
func Fn4711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, r, b, s, U, n, t, V, W, X, Y, h, Z, l, u, v int32
	var e, f, aa, ab, w, ac, ad, ae, af, ag, ah, x, y, o, z, A int32
	var B, p, q, ai, aj, C, D, i, E, ak, F, al, j, G, g, H int32
	var am, c, an, I, J, K, k, L, N, O, P, Q, R, ao, ap, d int32
	var S int32
	T = m.G0
	r = 16
	b = T - r
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	s = 2
	U = m.G0
	n = U - r
	m.G0 = n
	t = 4
	V = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&t != 0 {
		goto d
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, Y, 16900653)
	a = m.M
	i = X
b:
	m.G0 = n + 16
	if i != 0 {
		goto e
	}
	S = 0
f:
	m.G0 = b + 16
	return S
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = 0
	al = m.G0
	j = al - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	G = Fn2347(m, E)
	a = m.M
	if G == -1 {
		d = F
		goto a
	}
	g = 0
	H = l0 + 8
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	c = Fn4671(m, am, g, G, E, ak, j+12)
	a = m.M
	if c == g {
		d = g
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if c != an {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K <= 1073741823 {
		goto h
	}
	d = l0
a:
	m.G0 = j + 16
	S = d
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Z = Fn4626(m, 16794619, h, s, s)
	a = m.M
	if Z == 0 {
		i = 0
		goto b
	}
	l = 1
	if h < l {
		i = l
		goto b
	}
	u = h & 3
	if uint32(h) < 4 {
		z = 0
		A = b
		goto i
	}
	v = 0
	e = l1 + 28
	f = b
j:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	w = 4
	ac = *(*int32)(unsafe.Add(a, uint32(f+w)))
	ad = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f+8)))
	af = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	x = 16
	y = f + x
	o = v + w
	if h&2147483644 != o {
		v = o
		e = e + x
		f = y
		goto j
	}
	if u == 0 {
		i = l
		goto b
	}
	z = o
	A = y
i:
	B = u
	p = z<<2 + l1 + 16
	q = A
k:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	C = 4
	D = B + -1
	if D != 0 {
		B = D
		p = p + C
		q = q + C
		goto k
	}
	i = l
	goto b
g:
	k = Fn4588(m, 19657632)
	a = m.M
	if k != 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		d = g
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		d = g
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = g
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = K + 1
	d = l0
	goto a
l:
	O = k + 8
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	P = 16
	Q = k + P
	R = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	Fn4583(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	ao = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + base.B2i32(ap != R)
	d = k
	goto a
}
func Fn4725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, c, j, e, b, k, l, f, g, n, h int32
	d = l0 + 4
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto a
	}
	c = 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = j + c<<2
c:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	l = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, k, l, l2)
	a = m.M
	if f == 0 {
		e = b
		goto c
	}
	h = f
e:
	return h
a:
	h = 0
	goto e
d:
	g = c + 1
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(g) < uint32(n) {
		c = g
		goto b
	}
	goto a
	goto a
}
func Fn4751(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, d, i, j, e, k, l, f, g, b int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if h != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if d < 1 {
			b = c
		} else {
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[0]))
			e = *(*int32)(unsafe.Add(a, uint32(j+3852)))
			if e == i {
				b = c
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(e+8)))
				if k <= d {
					b = c
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(e+12)))
					f = *(*int32)(unsafe.Add(a, uint32(l+d<<2)))
					if f == 19619644 {
						g = 0
					} else {
						g = f
					}
					b = g
				}
			}
		}
	}
	return b
}
func Fn4763(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, b, e, f, h, i, j, d int32
	_ = j
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+3864)))
	if f < c {
		d = c
		goto a
	}
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	if base.B2i32(h&256 != 0) == 0 {
		d = c
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	i = *(*int32)(unsafe.Add(a, _consts[85]))
	j = Fn4454(m, i, 16807907, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
}
func Fn4800(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, c, g, w, k, l, e, n, o, f, p, q, r, s, x int32
	var y, t, z, b, h, u, v, d int32
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[92]))
	c = Fn3310(m, 16999838)
	a = m.M
	if c != 0 {
		g = 0
		w = *(*int32)(unsafe.Add(a, _consts[93]))
		if j != 0 {
			k = j
		} else {
			k = w
		}
		l = 0
		e = Fn3700(m, c, k, 1, l, l)
		a = m.M
		if e != 0 {
			n = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < n {
				f = g
			} else {
				o = n + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = o
				if o != 0 {
					f = g
				} else {
					Fn2323(m, e)
					a = m.M
					f = g
				}
			}
		} else {
			f = -1
		}
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = q
			if q != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
		r = f
	} else {
		r = -1
	}
	if r != 0 {
		d = i
	} else {
		s = Fn9540(m, l0)
		a = m.M
		if -1 < s {
			t = 0
			z = Fn3308(m, l0, s, 1, t, t)
			a = m.M
			b = z
		} else {
			x = 0
			y = *(*int32)(unsafe.Add(a, _consts[1]))
			Fn4467(m, y, 16876201)
			a = m.M
			b = x
		}
		if b == 0 {
			d = i
		} else {
			h = Fn4799(m, b)
			a = m.M
			u = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < u {
				d = h
			} else {
				v = u + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = v
				if v != 0 {
					d = h
				} else {
					Fn2323(m, b)
					a = m.M
					d = h
				}
			}
		}
	}
	return d
}
func Fn4819(m *base.Module, l0 int32) {
	a := m.M
	var h, i, n, b, o, p, d, q, j, e, k, r, c, s, t, f int32
	var u, l, g int32
	h = 16874983
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	n = m.G0
	b = n - 16
	m.G0 = b
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = h
		Fn5579(m, 17033524, b)
		a = m.M
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+3840)))
	p = Fn2031(m, o, h, 19619644)
	a = m.M
	m.G0 = b + 16
	if -1 < p>>31 {
	} else {
		d = 0
		q = m.G0
		j = 16
		e = q - j
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
		Fn4472(m, 16874946, d, d)
		a = m.M
		m.G0 = e + j
	}
	k = 16820496
	r = m.G0
	c = r - 16
	m.G0 = c
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		Fn5579(m, 17033524, c)
		a = m.M
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+3840)))
	t = Fn2031(m, s, k, 19619644)
	a = m.M
	m.G0 = c + 16
	if -1 < t>>31 {
	} else {
		f = 0
		u = m.G0
		l = 16
		g = u - l
		m.G0 = g
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
		Fn4472(m, 16820340, f, f)
		a = m.M
		m.G0 = g + l
	}
	Fn4818(m, l0)
	a = m.M
	return
}
func Fn4828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, v, g, w, h, i, x, y, j, z, k, A, l, B, n, c int32
	var o, p, C, D, q, r, E, b, F, s, G, d, H, I, e, J int32
	var t, u int32
	f = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	g = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if g == f {
		h = f
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(g+4)))
		h = w
	}
	if h == 0 {
	} else {
		i = 0
		x = *(*int32)(unsafe.Add(a, _consts[95]))
		y = *(*int32)(unsafe.Add(a, _consts[5]))
		j = *(*int32)(unsafe.Add(a, uint32(y+88)))
		if j == i {
			k = i
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(j+4)))
			k = z
		}
		A = Fn4470(m, k, x)
		a = m.M
		if A == 0 {
			C = 0
			D = *(*int32)(unsafe.Add(a, _consts[5]))
			Fn5378(m, D, C)
			a = m.M
		} else {
			l = 0
			B = *(*int32)(unsafe.Add(a, _consts[5]))
			n = B + 88
			c = *(*int32)(unsafe.Add(a, uint32(n)))
			*(*int32)(unsafe.Add(a, uint32(n))) = l
			if c == l {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < o {
				} else {
					p = o + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = p
					if p != 0 {
					} else {
						Fn2323(m, c)
						a = m.M
					}
				}
			}
		}
	}
	if l2 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(l2))) = r
			if r != 0 {
			} else {
				Fn2323(m, l2)
				a = m.M
			}
		}
	}
	Fn5277(m, l1)
	a = m.M
	E = 0
	b = *(*int32)(unsafe.Add(a, _consts[5]))
	if b == E {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(b+120)))
		if F == 0 {
		} else {
			Fn4341(m, b)
			a = m.M
		}
		s = b + 16
		G = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = G & -17
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b+32))) = d
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		*(*int32)(unsafe.Add(a, _consts[5])) = d
		H = *(*int32)(unsafe.Add(a, uint32(b+8)))
		Fn4654(m, H, b, d)
		a = m.M
	}
	if l0 == 0 {
	} else {
		Fn5299(m, l0)
		a = m.M
	}
	I = m.G0
	e = I - 16
	m.G0 = e
	if l1 == 0 {
		Fn5245(m, 16890179, 17018182)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		J = *(*int32)(unsafe.Add(a, _consts[5]))
		if l1 == J {
			*(*int32)(unsafe.Add(a, uint32(e))) = l1
			Fn5249(m, 16890179, 16788511, e)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			t = 0
			Fn5280(m, l1, t, t)
			a = m.M
			u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
			if l1 != u+114856 {
				Fn2578(m, l1)
				a = m.M
			} else {
				base.MemoryCopy(m, l1, int32(17459824), int32(840))
				*(*int32)(unsafe.Add(a, uint32(u+3700))) = l1
			}
			m.G0 = e + 16
			return
		}
	}
}
func Fn4838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, w, b, x, y, z, j, A, k, l, n, B, c, C, g int32
	var D, E, F, h, o, G, d, p, q, i, H, f, r, s, e, t int32
	_ = A
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&16 != 0 {
		goto e
	}
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	if l1 != 19619644 {
		goto f
	}
	j = 16896318
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(b))) = 16864903
	A = Fn4454(m, x, 16823403, b)
	a = m.M
	m.G0 = b + 16
	return 0
e:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = Fn4786(m, l1)
	a = m.M
	if n < k {
		t = k
		goto d
	}
	if n != 0 {
		goto h
	}
	return 19619644
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+12)))
	j = z
	goto g
d:
	return t
h:
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l+8)))
	g = *(*int32)(unsafe.Add(a, uint32(C+3848)))
	if g != 0 {
		goto i
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn4466(m, l, E, 16820272)
	a = m.M
	e = D
a:
	m.G0 = c + 16
	t = e
	goto d
i:
	F = Fn510(m, g, l1, c+12)
	a = m.M
	if F < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if o == 19619052 {
		e = h
		goto a
	}
	G = Fn2866(m, o, 19619052)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G != 0 {
		e = d
		goto a
	}
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	i = Fn2262(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if i == 0 {
		goto b
	}
	H = Fn512(m, g, l1, i)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 0 {
		e = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	e = 0
	goto a
}
func Fn4840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, i, j, b, k, l, n, d, o, p, e, f int32
	_ = o
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&16 != 0 {
		p = Fn4787(m, l1, c+12)
		a = m.M
		if p != 0 {
			e = 19571624
		} else {
			e = 19571608
		}
		f = e
	} else {
		j = m.G0
		b = j - 16
		m.G0 = b
		k = *(*int32)(unsafe.Add(a, _consts[9]))
		if l1 != 19619644 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			n = *(*int32)(unsafe.Add(a, uint32(l+12)))
			d = n
		} else {
			d = 16896318
		}
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16835469
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
		*(*int32)(unsafe.Add(a, uint32(b))) = 16864915
		o = Fn4454(m, k, 16823403, b)
		a = m.M
		m.G0 = b + 16
		f = 0
	}
	m.G0 = c + 32
	return f
}
func Fn4845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, d, e, k, l, n, f, o, w, p, g, h, q, x, y int32
	var z, r, s, i, A, t, B, u, b, C, v int32
	_ = y
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 19619052 {
		goto c
	}
	j = 19619052
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto f
	}
	e = c
g:
	if e != j {
		goto h
	}
	h = 1
d:
	if h != 0 {
		goto c
	}
	b = 0
a:
	C = Fn1784(m, b)
	a = m.M
	v = C
i:
	return v
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 19619052 {
		goto e
	}
	x = Fn2866(m, q, 19619052)
	a = m.M
	if x != 0 {
		goto e
	}
	y = Fn4492(m)
	a = m.M
	r = 0
j:
	if r == 0 {
		goto k
	}
	b = 0
	goto a
b:
	h = g
	goto d
f:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if n < 1 {
		g = l
		goto b
	}
	f = d + 16
	o = n
l:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == j {
		goto m
	}
	p = o + -1
	if p == 0 {
		g = l
		goto b
	}
	f = f + 4
	o = p
	goto l
n:
	g = 0
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if k != 0 {
		e = k
		goto g
	}
	goto n
m:
	h = 1
	goto d
k:
	s = Fn2275(m, l1)
	a = m.M
	if s != -1 {
		b = s
		goto a
	}
	i = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if t == i {
		u = i
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = B
o:
	if u != 0 {
		v = i
		goto i
	}
	b = -1
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	r = z
	goto j
}
func Fn4846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, d, e, k, l, n, f, o, w, p, g, h, q, x, y int32
	var z, r, s, i, A, t, B, u, b, C, v int32
	_ = y
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 19619052 {
		goto c
	}
	j = 19619052
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto f
	}
	e = c
g:
	if e != j {
		goto h
	}
	h = 1
d:
	if h != 0 {
		goto c
	}
	b = 0
a:
	C = Fn1784(m, b)
	a = m.M
	v = C
i:
	return v
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 19619052 {
		goto e
	}
	x = Fn2866(m, q, 19619052)
	a = m.M
	if x != 0 {
		goto e
	}
	y = Fn4492(m)
	a = m.M
	r = 0
j:
	if r == 0 {
		goto k
	}
	b = 0
	goto a
b:
	h = g
	goto d
f:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if n < 1 {
		g = l
		goto b
	}
	f = d + 16
	o = n
l:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == j {
		goto m
	}
	p = o + -1
	if p == 0 {
		g = l
		goto b
	}
	f = f + 4
	o = p
	goto l
n:
	g = 0
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if k != 0 {
		e = k
		goto g
	}
	goto n
m:
	h = 1
	goto d
k:
	s = Fn2275(m, l1)
	a = m.M
	if s != -1 {
		b = s
		goto a
	}
	i = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if t == i {
		u = i
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = B
o:
	if u != 0 {
		v = i
		goto i
	}
	b = -1
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	r = z
	goto j
}
func Fn4854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = Fn3357(m, l1, 16873669, 0)
	a = m.M
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
		}
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 17255992
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		return d
	}
	return -1
}
func Fn4874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, f, d, g, b, p, q, e, h, r, c, i, j, s, t, k int32
	var u int32
	var l, n int64
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o < 1 {
		goto c
	}
	f = 0
	d = f
	g = f
d:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	q = *(*int32)(unsafe.Add(a, uint32(p+d)))
	if b != 2147483647 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16786615
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 0 {
		goto f
	}
	k = g + 1
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k < u {
		d = d + 4
		g = k
		goto d
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
f:
	return
e:
	if !(-1 < b) {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16984490
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16786615
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	e = Fn2583(m, q)
	a = m.M
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16786615
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	h = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	c = Fn2577(m, r, b<<2+h)
	a = m.M
	if c == 0 {
		Fn2578(m, e)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16786615
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	if b <= b {
		goto b
	}
	i = (b - b) << 2
	if i == 0 {
		goto b
	}
	j = c + b<<2
	base.MemoryCopy(m, j+4, j, i)
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = c
	*(*int32)(unsafe.Add(a, uint32(c+b<<2))) = e
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	goto a
}
func Fn4876(m *base.Module) {
	a := m.M
	var f, c, b, d, g, h, e, i, j int32
	f = *(*int32)(unsafe.Add(a, _consts[96]))
	if f < 1 {
	} else {
		c = 0
		b = c
		d = c
		for {
			g = *(*int32)(unsafe.Add(a, _consts[97]))
			h = *(*int32)(unsafe.Add(a, uint32(g+b)))
			Fn9580(m, h)
			a = m.M
			e = d + 1
			i = *(*int32)(unsafe.Add(a, _consts[96]))
			if e < i {
				b = b + 4
				d = e
				continue
			}
			break
			break
		}
	}
	j = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn9580(m, j)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[96])) = 0
	return
}
func Fn4893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, u, b, e, v, c, w, x, y, z, A, B, C, D, E, g int32
	var F, d, i, G, j, H, k, f, l, I, J, n, K, o, L, N int32
	var p, q, O, P, Q int32
	var r, R, S, s, T, U, V, t int64
	h = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	e = b + 16
	v = m.G0
	c = v - 80
	m.G0 = c
	w = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if w == h {
		goto e
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = r
f:
	A = *(*int32)(unsafe.Add(a, _consts[99]))
	if A == 0 {
		goto g
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(e))) = s
a:
	m.G0 = c + 80
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E == 0 {
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
i:
	m.G0 = b + 32
	return
e:
	x = 0
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[98])) = uint8(y)
	Fn5269(m, c+64, 19665168)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if z == x {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	goto a
g:
	Fn5188(m, c+24, l1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if B == 0 {
		Fn5217(m, e, c+24, 0)
		a = m.M
		goto a
	}
	if b == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(l1+96)))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
		D = *(*int32)(unsafe.Add(a, uint32(l1+100)))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
		Fn5217(m, e, c+24, c+8)
		a = m.M
		goto a
	}
	Fn5217(m, e, c+24, b)
	a = m.M
	goto a
h:
	g = l1 + 96
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if G == 0 {
		goto j
	}
	j = Fn2575(m, i<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	if j == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H < 1 {
		goto c
	}
	k = 0
	f = k
	l = k
l:
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	J = *(*int32)(unsafe.Add(a, uint32(I+f)))
	n = Fn5823(m, J, d+4)
	a = m.M
	if n != 0 {
		goto m
	}
	Fn4869(m, d+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16785363
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == -2 {
		goto n
	}
	o = 16929571
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
b:
	m.G0 = d + 16
	goto i
d:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16785363
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	P = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	Q = Fn4870(m, g, d+8)
	a = m.M
	if -1 < Q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16785363
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
c:
	Fn4869(m, g)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	goto d
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(L+f))) = n
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N + p
	q = l + p
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if q < O {
		f = f + 4
		l = q
		goto l
	}
	goto c
n:
	o = 16804358
	goto o
}
func Fn4894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, u, b, e, v, c, w, x, y, z, A, B, C, D, E, g int32
	var F, d, h, G, i, H, j, f, k, I, J, l, K, n, L, N int32
	var o, p, O, P, Q int32
	var q, R, S, r, T, U, V, s int64
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	e = b + 16
	v = m.G0
	c = v - 80
	m.G0 = c
	w = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if w == t {
		goto e
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = q
f:
	A = *(*int32)(unsafe.Add(a, _consts[99]))
	if A == 0 {
		goto g
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
a:
	m.G0 = c + 80
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E == 0 {
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
i:
	m.G0 = b + 32
	return
e:
	x = 0
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[98])) = uint8(y)
	Fn5269(m, c+64, 19665168)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if z == x {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	goto a
g:
	Fn5188(m, c+24, l1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if B == 0 {
		Fn5217(m, e, c+24, 0)
		a = m.M
		goto a
	}
	if b == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(l1+96)))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
		D = *(*int32)(unsafe.Add(a, uint32(l1+100)))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
		Fn5217(m, e, c+24, c+8)
		a = m.M
		goto a
	}
	Fn5217(m, e, c+24, b)
	a = m.M
	goto a
h:
	g = l1 + 96
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if G == 0 {
		goto j
	}
	i = Fn2575(m, h<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	if i == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H < 1 {
		goto c
	}
	j = 0
	f = j
	k = j
l:
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	J = *(*int32)(unsafe.Add(a, uint32(I+f)))
	l = Fn5823(m, J, d+4)
	a = m.M
	if l != 0 {
		goto m
	}
	Fn4869(m, d+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16785363
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == -2 {
		goto n
	}
	n = 16929571
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
b:
	m.G0 = d + 16
	goto i
d:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16785363
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	P = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	Q = Fn4870(m, g, d+8)
	a = m.M
	if -1 < Q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16785363
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
c:
	Fn4869(m, g)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	goto d
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(L+f))) = l
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N + o
	p = k + o
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if p < O {
		f = f + 4
		k = p
		goto l
	}
	goto c
n:
	n = 16804358
	goto o
}
func Fn4897(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, r, e, d, o, B, i, C, D, E, F, G, s, H, I, J int32
	var j, f, K, k, b, l, p, t, g, L, u, v, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, w, c, n, q, x, h, aa int32
	var y, z, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = A, O, P, Q, R, S, T, U, V, W, X, Y, ac, ad, ae, af
	_, _, _, _, _ = ag, ah, ai, aj, ak
	A = 0
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	e = *(*int32)(unsafe.Add(a, _consts[100]))
	if l0 != 0 {
		goto i
	}
	d = e
j:
	o = 0
	B = *(*int32)(unsafe.Add(a, _consts[101]))
	if B != 0 {
		goto c
	}
	i = Fn9306(m, 16955642)
	a = m.M
	if i == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch C + -48 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
c:
	F = Fn9306(m, 16957456)
	a = m.M
	if F != 0 {
		j = o
		goto d
	}
	G = Fn9306(m, 16957465)
	a = m.M
	if G == 0 {
		goto m
	}
	f = 1
g:
	K = m.G0
	k = K - 16
	m.G0 = k
	b = 17259232
a:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l == 35 {
		goto n
	}
	if l == 125 {
		goto o
	}
	if l != 0 {
		goto h
	}
	m.G0 = k + 16
	if l0 == 0 {
		goto p
	}
	Y = Fn9501(m, 17036496, 38, 1, r)
	a = m.M
	return
i:
	d = r
	goto j
d:
	f = j
	goto g
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if E != 0 {
		goto c
	}
	f = 1
	goto g
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if D == 0 {
		j = o
		goto d
	}
	goto c
m:
	s = Fn9306(m, 16964758)
	a = m.M
	if s == 0 {
		goto q
	}
	H = Fn9534(m, s, 16938482)
	a = m.M
	if H == 0 {
		j = o
		goto d
	}
q:
	I = Fn9480(m, d)
	a = m.M
	J = Fn9266(m, I)
	a = m.M
	j = J
	goto d
h:
	X = Fn9492(m, base.I32_extend8_s(l), d)
	a = m.M
	b = b + 1
	goto a
o:
	if f == 0 {
		goto r
	}
	W = Fn9501(m, 16868112, 4, 1, d)
	a = m.M
r:
	b = b + 1
	goto a
n:
	p = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	t = p & 255
	if t == 0 {
		goto h
	}
	g = b + 2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if L != 123 {
		goto s
	}
	u = p + -66
	v = u & 255
	if 49 < uint32(v) {
		goto e
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(563263486166025))>>(uint(base.I64_extend_i32_u(u)&255)%64)))&1 == 0 {
		goto e
	}
	if f == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[102])))
	O = Fn9493(m, N, d)
	a = m.M
e:
	b = b + 3
	goto a
s:
	switch t + -68 {
	case 0:
		goto t
	default:
	case 4:
		goto u
	case 12:
		goto v
	}
	U = Fn9492(m, 35, d)
	a = m.M
	V = Fn9492(m, p, d)
	a = m.M
	b = g
	goto a
u:
	T = Fn9501(m, 16945936, 22, 1, d)
	a = m.M
	b = g
	goto a
t:
	S = Fn9492(m, 58, d)
	a = m.M
	b = g
	goto a
v:
	if f == 0 {
		goto w
	}
	P = Fn9501(m, 16868068, 7, 1, d)
	a = m.M
w:
	if l1 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	Q = Fn9489(m, d, 16812967, k)
	a = m.M
x:
	if f == 0 {
		b = g
		goto a
	}
	R = Fn9501(m, 16868112, 4, 1, d)
	a = m.M
	b = g
	goto a
p:
	Z = m.G0
	w = Z - 16
	m.G0 = w
	c = 17259344
b:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n == 35 {
		goto y
	}
	if n == 125 {
		goto z
	}
	if n == 0 {
		m.G0 = w + 16
		return
	}
A:
	ak = Fn9492(m, base.I32_extend8_s(n), e)
	a = m.M
	c = c + 1
	goto b
z:
	if f == 0 {
		goto B
	}
	aj = Fn9501(m, 16868112, 4, 1, e)
	a = m.M
B:
	c = c + 1
	goto b
y:
	q = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	x = q & 255
	if x == 0 {
		goto A
	}
	h = c + 2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aa != 123 {
		goto C
	}
	y = q + -66
	z = y & 255
	if 49 < uint32(z) {
		goto f
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(563263486166025))>>(uint(base.I64_extend_i32_u(y)&255)%64)))&1 == 0 {
		goto f
	}
	if f == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[102])))
	ac = Fn9493(m, ab, e)
	a = m.M
f:
	c = c + 3
	goto b
C:
	switch x + -68 {
	case 0:
		goto D
	default:
	case 4:
		goto E
	case 12:
		goto F
	}
	ah = Fn9492(m, 35, e)
	a = m.M
	ai = Fn9492(m, q, e)
	a = m.M
	c = h
	goto b
E:
	ag = Fn9501(m, 16945936, 22, 1, e)
	a = m.M
	c = h
	goto b
D:
	af = Fn9492(m, 58, e)
	a = m.M
	c = h
	goto b
F:
	if f == 0 {
		goto G
	}
	ad = Fn9501(m, 16868068, 7, 1, e)
	a = m.M
G:
	if f == 0 {
		c = h
		goto b
	}
	ae = Fn9501(m, 16868112, 4, 1, e)
	a = m.M
	c = h
	goto b
}
func Fn4931(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, d, c, l, e, f, g, n, h, o, i, p, j, q, r int32
	_ = r
	k = m.G0
	b = k - 16
	m.G0 = b
	d = b + 12
	c = Fn3310(m, l1)
	a = m.M
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	g = -1
d:
	if g < 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 0 {
		goto a
	}
e:
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	i = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if i == h {
		j = h
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = p
f:
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = Fn4454(m, q, 16834735, b)
	a = m.M
a:
	m.G0 = b + 16
	return
c:
	l = Fn1954(m, l0, c, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	g = l
	goto d
}
func Fn4957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, b, i, j, k, c, l, d, n, e, o, p, q, r int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn1789(m, g, b+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, k, 16876685)
		a = m.M
	}
	m.G0 = b + 16
	c = 0
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	d = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if d == c {
		e = c
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(d+4)))
		e = n
	}
	if e == 0 {
		o = base.I32_div_s(i, int32(2))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(f+o<<1+128))))
		if uint32((p+23)&255) <= 20 {
			q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
			r = Fn899(m, q, l1, l2, l3)
			a = m.M
			return r
		}
		return 19659080
	}
	return 0
}
func Fn5058(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, b, e, a, h, f, g int32
	_ = h
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if d&1 == 0 {
		goto a
	}
	b = d
c:
	if b&2 == 0 {
		goto d
	}
	Fn5157(m, l0, 1905, l0)
	c = m.M
	return 0
b:
	return g
a:
	g = -1
	goto b
d:
	e = 0
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	h = base.B2i32(a == b&255)
	if a == b&255 {
		goto e
	}
	f = a
f:
	*(*uint8)(unsafe.Add(c, uint32(l0))) = uint8(f)
	if a == b&255 {
		g = e
		goto b
	}
	if a&1 != 0 {
		b = a
		goto c
	}
	goto a
e:
	f = e
	goto f
}
func Fn5059(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, c, j, q, b, r, e, f, k, l int32
	var n, g, d, h, o, i, s, t int64
	p = m.G0
	c = p - 16
	m.G0 = c
	if l1 != 0 {
		goto c
	}
	l = 0
d:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.G0 = c + 16
	return
c:
	j = c + 8
	q = m.G0
	b = q - 16
	m.G0 = b
	r = Fn9177(m, 19551284, b)
	a = m.M
	if r != 0 {
		goto e
	}
	n = 9223372036854775807
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(g+9223372036) < 18446744073 {
		goto f
	}
	d = g>>63 ^ n
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = base.I64_extend_i32_s(e)
	if e < 1 {
		goto h
	}
	if d <= h^9223372036854775807 {
		goto a
	}
	i = n
b:
	*(*int64)(unsafe.Add(a, uint32(j))) = i
i:
	m.G0 = b + 16
	s = *(*int64)(unsafe.Add(a, uint32(c)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	f = base.B2i32(t < s)
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = f
	if l2 != 0 {
		goto j
	}
	k = f
k:
	l = k
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto i
f:
	d = g * 1000000000
	goto g
a:
	i = d + h
	goto b
h:
	if e == 0 {
		goto a
	}
	o = int64(-9223372036854775807 - 1)
	if d < o-h {
		i = o
		goto b
	}
	goto a
j:
	k = f | 2
	goto k
}
func Fn5064(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, c, e, h, d, i, j int32
	_ = i
	f = m.G0
	b = f - 16
	m.G0 = b
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch g {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
d:
	h = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	d = 1
	i = Fn5156(m, l0, b+15, d, -1, 0, d)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j != d {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 0 {
		goto e
	}
	e = 2
f:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	if c != 0 {
		goto a
	}
	goto d
e:
	e = c
	goto f
}
func Fn5083(m *base.Module, l0 int32) {
	a := m.M
	var d, c, b, f, e, g, h int32
	_ = f
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d&1 == 0 {
		goto a
	}
	c = d
b:
	if c&2 == 0 {
		goto c
	}
	Fn5157(m, l0, 1905, l0)
	a = m.M
d:
	return
a:
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = Fn9480(m, g)
	a = m.M
	Fn5228(m, h, 1, 16871547, 16930547, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto a
c:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = base.B2i32(b == c&255)
	if b == c&255 {
		goto f
	}
	e = b
g:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	if b == c&255 {
		goto d
	}
	if b&1 != 0 {
		c = b
		goto b
	}
	goto e
f:
	e = 0
	goto g
}
func Fn5093(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, c, h, d, e int32
	var f int64
	g = m.G0
	a = g - 48
	m.G0 = a
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = f
	c = Fn5094(m, 2, a+12)
	b = m.M
	if c != 0 {
		h = int32(*(*int16)(unsafe.Add(b, uint32(c))))
		d = h
	} else {
		d = -1
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+32))
	if e == 0 {
	} else {
		Fn2582(m, e)
		b = m.M
	}
	m.G0 = a + 48
	return d
}
func Fn5095(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, c, h, d, e int32
	var f int64
	g = m.G0
	a = g - 48
	m.G0 = a
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = f
	c = Fn5094(m, 4, a+12)
	b = m.M
	if c != 0 {
		h = *(*int32)(unsafe.Add(b, uint32(c)))
		d = h
	} else {
		d = -1
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+32))
	if e == 0 {
	} else {
		Fn2582(m, e)
		b = m.M
	}
	m.G0 = a + 48
	return d
}
func Fn5146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var i, c, j, k, a, d, e, f, g, l, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	if 2147483646 < uint32(l1) {
		g = -666
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = m.G0
	a = k - 144
	m.G0 = a
	if l1 != 0 {
		goto b
	}
	d = a + 142
c:
	*(*int32)(unsafe.Add(b, uint32(a)+132)) = d
	e = 0
	*(*int32)(unsafe.Add(b, uint32(a)+136)) = l1 - base.B2i32(l1 != e)
	base.MemoryFill(m, a, e, int32(128))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 4611
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = a + 132
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 143
	f = Fn9572(m, a, l2, j)
	b = m.M
	m.G0 = a + 144
	if l1 == 0 {
		h = f
		goto d
	}
	g = f
a:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+l1+-1))) = uint8(l)
	h = g
d:
	m.G0 = c + 16
	return h
b:
	d = l0
	goto c
}
func Fn5166(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, e, f, g, c, d, b int32
	if l0 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn9580(m, h)
	a = m.M
	i = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = i
a:
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn9580(m, k)
	a = m.M
	e = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = e
	if j == e {
		goto a
	}
	f = 0
	g = Fn9555(m, l0)
	a = m.M
	if 536870910 < uint32(g) {
		b = f
		goto b
	}
	c = g<<2 + 4
	d = Fn9577(m, c)
	a = m.M
	if d == 0 {
		b = f
		goto b
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, d, l0, c)
d:
	b = d
b:
	*(*int32)(unsafe.Add(a, _consts[103])) = b
	if b != 0 {
		goto a
	}
	Fn5245(m, 16897003, 16779072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5167(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, e, f, g, c, d, b int32
	if l0 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn9580(m, h)
	a = m.M
	i = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = i
a:
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn9580(m, k)
	a = m.M
	e = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = e
	if j == e {
		goto a
	}
	f = 0
	g = Fn9555(m, l0)
	a = m.M
	if 536870910 < uint32(g) {
		b = f
		goto b
	}
	c = g<<2 + 4
	d = Fn9577(m, c)
	a = m.M
	if d == 0 {
		b = f
		goto b
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, d, l0, c)
d:
	b = d
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	if b != 0 {
		goto a
	}
	Fn5245(m, 16898850, 16779072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5189(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if b == -1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == -1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d == -1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if e == -1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0+32))) = e
	}
	return
}
func Fn5191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, c, f, i, b, j, k, l, g, n, o, p, d int32
	var q int64
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, _consts[40])) = e
	f = c + 12
	i = m.G0
	b = i - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	Fn9520(m, b, 0)
	a = m.M
	q = Fn9522(m, b, 10, 1, 2147483648)
	a = m.M
	if f == e {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+4))
		k = *(*int32)(unsafe.Add(a, uint32(b)+40))
		l = *(*int32)(unsafe.Add(a, uint32(b)+104))
		*(*int32)(unsafe.Add(a, uint32(f))) = l0 + (j - k) + l
	}
	m.G0 = b + 128
	g = -1
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if o != 0 {
		d = g
	} else {
		p = *(*int32)(unsafe.Add(a, _consts[40]))
		if p == 68 {
			d = g
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_wrap_i64(q)
			d = 0
		}
	}
	m.G0 = c + 16
	return d
}
func Fn5196(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
	} else {
		b = d
		for {
			e = *(*int32)(unsafe.Add(a, uint32(b+8)))
			Fn2582(m, b)
			a = m.M
			if e != 0 {
				b = e
				continue
			}
			break
			break
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
	} else {
		g = f + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = g
		if g != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	Fn2582(m, l0)
	a = m.M
	return
}
func Fn5213(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, u, e, k, A, B, l, v, n, o, C, w, D, x, b, p int32
	var E, f, c, F, G, q, g, r, s, t, h, y, i, j, z int32
	if l0 != 0 {
		goto c
	}
	d = 16965623
	Fn9261(m)
	a = m.M
	u = Fn9533(m, d, 61)
	a = m.M
	if u != d {
		goto f
	}
	p = 0
g:
	if p == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if E != 0 {
		return 0
	}
c:
	f = 0
	c = Fn9404(m, f, f)
	a = m.M
	if c == f {
		z = f
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if F != 67 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if G != 0 {
		goto e
	}
	return 1
f:
	e = 0
	k = u - d
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[105]))))
	if A != 0 {
		b = e
		goto a
	}
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[106]))
	if l == B {
		b = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == 0 {
		b = e
		goto a
	}
	n = v
	o = l + 4
h:
	C = Fn9542(m, d, n, k)
	a = m.M
	if C != 0 {
		goto i
	}
	w = n + k
	D = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if D == 61 {
		goto j
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x != 0 {
		n = x
		o = o + 4
		goto h
	}
	b = e
a:
	p = b
	goto g
j:
	b = w + 1
	goto a
d:
	return z
e:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g == 0 {
		i = q
		j = g
		goto b
	}
	if g != q&255 {
		i = q
		j = g
		goto b
	}
	r = c + 1
	s = 16945010
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if h == 0 {
		i = t
		j = h
		goto b
	}
	y = 1
	if h == t&255 {
		r = r + y
		s = s + y
		goto k
	}
	i = t
	j = h
b:
	z = base.B2i32(j-i&255 == 0)
	goto d
}
func Fn5244(m *base.Module) int32 {
	a := m.M
	var d, f, b, g, c, h, i, j, k, e, l, n, o int32
	var p, q int64
	d = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	Fn5240(m, b+28, b+44, 17278400, 2)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g == d {
		o = *(*int32)(unsafe.Add(a, uint32(b)+44))
		m.G0 = b + 48
		return o
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	c = b + 8
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	switch h + -1 {
	case 0:
		j = *(*int32)(unsafe.Add(a, _consts[7]))
		k = Fn9480(m, j)
		a = m.M
		e = 1
		l = *(*int32)(unsafe.Add(a, uint32(c)+4))
		n = *(*int32)(unsafe.Add(a, uint32(c)+8))
		Fn5228(m, k, e, l, n, e)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	case 1:
		i = *(*int32)(unsafe.Add(a, uint32(c)+12))
		Fn9315(m, i)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	default:
		Fn5229(m, 16806656)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn5264(m *base.Module, l0 int32) {
	a := m.M
	var b, i, d, e, c, f, g int32
	var h int64
	b = Fn3310(m, 16889859)
	a = m.M
	if b != 0 {
		i = Fn4799(m, b)
		a = m.M
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		c = i
	} else {
		c = 0
	}
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16899630
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16889826
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn5265(m *base.Module, l0 int32) {
	a := m.M
	var q, b, h, c, r, s, i, d, j, k, l, e, o, f, g, t int32
	var p, n, u int32
	q = m.G0
	b = q - 16
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	h = 0
	c = Fn9404(m, h, h)
	a = m.M
	if c == h {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r != 67 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if s == 0 {
		goto d
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d == 0 {
		f = i
		g = d
		goto b
	}
	if d != i&255 {
		f = i
		g = d
		goto b
	}
	j = c + 1
	k = 16945010
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if e == 0 {
		f = l
		g = e
		goto b
	}
	o = 1
	if e == l&255 {
		j = j + o
		k = k + o
		goto e
	}
	f = l
	g = e
b:
	if g-f&255 != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17036749
	t = m.G0
	p = 16
	n = t - p
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn5620(m, 19721924, u, 16835002, b)
	a = m.M
	m.G0 = n + p
a:
	m.G0 = b + 16
	return
}
func Fn5274(m *base.Module) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, d, n, o, p int32
	var q, r int64
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5272(m, b+28, g, b+44)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h == e {
		p = *(*int32)(unsafe.Add(a, uint32(b)+44))
		m.G0 = b + 48
		return p
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 8
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	switch i + -1 {
	case 0:
		k = *(*int32)(unsafe.Add(a, _consts[7]))
		l = Fn9480(m, k)
		a = m.M
		d = 1
		n = *(*int32)(unsafe.Add(a, uint32(c)+4))
		o = *(*int32)(unsafe.Add(a, uint32(c)+8))
		Fn5228(m, l, d, n, o, d)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	case 1:
		j = *(*int32)(unsafe.Add(a, uint32(c)+12))
		Fn9315(m, j)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	default:
		Fn5229(m, 16806656)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn5313(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	if l0 == 0 {
		d = *(*int32)(unsafe.Add(a, _consts[7]))
		e = Fn9480(m, d)
		a = m.M
		Fn5228(m, e, 1, 16788538, 17018182, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = b
		*(*int32)(unsafe.Add(a, _consts[5])) = b
		Fn5280(m, l0, 1, b)
		a = m.M
		c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if l0 != c+114856 {
			Fn2578(m, l0)
			a = m.M
			return
		}
		base.MemoryCopy(m, l0, int32(17459824), int32(840))
		*(*int32)(unsafe.Add(a, uint32(c+3700))) = l0
		return
	}
}
func Fn5353(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, c, d, g, h, i int32
	if l1 == 1918 {
		goto a
	}
	b = l1
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[108])))
	if b == e {
		goto c
	}
	f = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == f {
		goto d
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))))
	if d == 255 {
		goto e
	}
	g = d + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))) = uint8(g)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[110]))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))) = b
c:
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	i = Fn9480(m, h)
	a = m.M
	Fn5228(m, i, 1, 16794878, 16841581, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = 0
	goto b
}
func Fn5354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[110])))
	if l1 == d {
		goto a
	}
	e = 0
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == e {
		goto b
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))))
	if c == 255 {
		goto c
	}
	f = c + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = uint8(f)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[110]))) = l1
a:
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = Fn9480(m, g)
	a = m.M
	Fn5228(m, h, 1, 16794878, 16841581, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, e, d, u, v, w, x, h, y, z, A, B, C, D, c, E int32
	var i, F, G, H, b, j, I, J, k, K, f, l, n, L, o, N int32
	var g, p, q, r, s int32
	_ = F
	t = 0
	e = Fn9540(m, l1)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	if u == t {
		h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
		if h == 0 {
			A = Fn5310(m, d)
			a = m.M
			B = *(*int32)(unsafe.Add(a, uint32(A+76)))
			C = Fn3358(m, B)
			a = m.M
			D = Fn3371(m, l1, e, C, 0)
			a = m.M
			c = D
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
			z = Fn3339(m, l1, e, h, y)
			a = m.M
			c = z
		}
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
		w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
		x = Fn3308(m, l1, e, v, w, 0)
		a = m.M
		c = x
	}
	if c != 0 {
		i = Fn5377(m, l0, c, l2)
		a = m.M
		if i != -1 {
		} else {
			F = 0
			G = *(*int32)(unsafe.Add(a, _consts[5]))
			Fn5378(m, G, 1)
			a = m.M
			H = m.G0
			b = H - 16
			m.G0 = b
			j = *(*int32)(unsafe.Add(a, _consts[5]))
			I = Fn4461(m, j)
			a = m.M
			J = Fn5572(m, 19721924, b+8)
			a = m.M
			if -1 < J {
			} else {
				Fn4479(m)
				a = m.M
			}
			k = *(*int32)(unsafe.Add(a, uint32(b)+8))
			if k == 0 {
			} else {
				K = Fn1434(m, k)
				a = m.M
				if -1 < K {
				} else {
					Fn4479(m)
					a = m.M
				}
				f = *(*int32)(unsafe.Add(a, uint32(b)+8))
				l = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < l {
				} else {
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = n
					if n != 0 {
					} else {
						Fn2323(m, f)
						a = m.M
					}
				}
			}
			L = Fn5572(m, 19721980, b+12)
			a = m.M
			if -1 < L {
			} else {
				Fn4479(m)
				a = m.M
			}
			o = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if o == 0 {
			} else {
				N = Fn1434(m, o)
				a = m.M
				if -1 < N {
				} else {
					Fn4479(m)
					a = m.M
				}
				g = *(*int32)(unsafe.Add(a, uint32(b)+12))
				p = *(*int32)(unsafe.Add(a, uint32(g)))
				if 1073741823 < p {
				} else {
					q = p + -1
					*(*int32)(unsafe.Add(a, uint32(g))) = q
					if q != 0 {
					} else {
						Fn2323(m, g)
						a = m.M
					}
				}
			}
			Fn4451(m, j, I)
			a = m.M
			m.G0 = b + 16
		}
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = s
			if s != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
		return i
	}
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5378(m, E, 1)
	a = m.M
	return -1
}
func Fn5388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, c, j, k, l, n, e, o, p, q, r, s, t, b, u int32
	var f, g, v, h int32
	i = 0
	d = Fn9540(m, l1)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if j == i {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	n = Fn3308(m, l1, d, k, l, 0)
	a = m.M
	b = n
a:
	if b == 0 {
		goto d
	}
	u = Fn5376(m, l0, b, l2, l3)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	if u != 0 {
		h = 0
		goto e
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5378(m, v, 1)
	a = m.M
	h = -1
e:
	return h
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	if e != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
		p = Fn3339(m, l1, d, e, o)
		a = m.M
		b = p
		goto a
	}
	q = Fn5310(m, c)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(q+76)))
	s = Fn3358(m, r)
	a = m.M
	t = Fn3371(m, l1, d, s, 0)
	a = m.M
	b = t
	goto a
}
func Fn5389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, B, C, k, l, b, n, D, E, f, F, c, g, o, p, i int32
	var d, q, r, G, H, s, t, h, u, v, I, j, w, x, y, z int32
	var A int32
	e = Fn3310(m, 16942191)
	a = m.M
	if e != 0 {
		goto g
	}
	b = 0
h:
	if b == 0 {
		return 0
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if n == 19619052 {
		goto c
	}
	D = Fn2866(m, n, 19619052)
	a = m.M
	if D != 0 {
		goto c
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	f = 0
i:
	F = m.G0
	c = F - 16
	m.G0 = c
	g = Fn5195(m)
	a = m.M
	if g != 0 {
		goto j
	}
	y = 0
k:
	m.G0 = c + 16
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	return y
g:
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = Fn4747(m, B, e)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto e
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	b = C
	goto h
c:
	E = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f = E
	goto i
j:
	if l1 != 0 {
		goto l
	}
	p = 19697344
m:
	i = p
	d = 0
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	if f == q {
		s = 0
		goto o
	}
	r = 0
	G = Fn2030(m, f, 16943086, c+12)
	a = m.M
	if G < r {
		j = r
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = H
o:
	t = Fn445(m, l0, i, 257, l2, g, s)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
a:
	if t != 0 {
		goto p
	}
	j = 0
f:
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	Fn5196(m, g)
	a = m.M
	y = j
	goto k
l:
	o = Fn3310(m, l0)
	a = m.M
	if o != 0 {
		i = l1
		d = o
		goto n
	}
	Fn4479(m)
	a = m.M
	p = l1
	goto m
p:
	I = Fn5381(m, t, i, f, f, l2, g, d, 0)
	a = m.M
	j = I
	goto f
}
func Fn5414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, c, k, l, n, o, f, p, q, r, s, t, u, b, e int32
	var v, g, h, w, i int32
	j = 0
	d = Fn9540(m, l1)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if k == j {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	o = Fn3308(m, l1, d, l, n, 0)
	a = m.M
	b = o
a:
	if b == 0 {
		goto d
	}
	e = 0
	v = Fn5376(m, l0, b, e, e)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	if v != 0 {
		i = e
		goto e
	}
d:
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5378(m, w, 1)
	a = m.M
	i = -1
e:
	return i
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	if f != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
		q = Fn3339(m, l1, d, f, p)
		a = m.M
		b = q
		goto a
	}
	r = Fn5310(m, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(r+76)))
	t = Fn3358(m, s)
	a = m.M
	u = Fn3371(m, l1, d, t, 0)
	a = m.M
	b = u
	goto a
}
func Fn5415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, c, k, l, n, o, e, p, q, r, s, t, u, b, f int32
	var v, g, h, w, i int32
	j = 0
	d = Fn9540(m, l1)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if k == j {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	o = Fn3308(m, l1, d, l, n, 0)
	a = m.M
	b = o
a:
	if b == 0 {
		goto d
	}
	f = 0
	v = Fn5376(m, l0, b, l2, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	if v != 0 {
		i = f
		goto e
	}
d:
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5378(m, w, 1)
	a = m.M
	i = -1
e:
	return i
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	if e != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
		q = Fn3339(m, l1, d, e, p)
		a = m.M
		b = q
		goto a
	}
	r = Fn5310(m, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(r+76)))
	t = Fn3358(m, s)
	a = m.M
	u = Fn3371(m, l1, d, t, 0)
	a = m.M
	b = u
	goto a
}
func Fn5424(m *base.Module, l0 int64, l1 int64) int64 {
	var b, c, a int64
	if l1 < 1 {
		goto c
	}
	b = 9223372036854775807
	if l0 <= l1^b {
		goto a
	}
	a = b
b:
	return a
a:
	a = l1 + l0
	goto b
c:
	if l1 == 0 {
		goto a
	}
	c = int64(-9223372036854775807 - 1)
	if l0 < c-l1 {
		a = c
		goto b
	}
	goto a
	goto a
}
func Fn5457(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var d, i, b, e, j, k, f, l, g, n, o, h int32
	var c, p int64
	_ = o
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[40])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l0
	c = *(*int64)(unsafe.Add(a, uint32(b+8)))
	if uint64(c+-67908586878892801) < 18310926899920143615 {
		goto a
	}
	e = 0
	Fn9375(m, c, e, l1+32, l1+36, e, l1+40)
	a = m.M
	p = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	j = Fn9373(m, c+p, l1)
	a = m.M
	if -1 < j {
		f = l1
		goto b
	}
a:
	k = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = 61
	f = k
b:
	if f != 0 {
		h = d
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[40]))
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 28
d:
	g = 0
	n = *(*int32)(unsafe.Add(a, _consts[111]))
	o = Fn4495(m, n, g, g)
	a = m.M
	h = -1
c:
	m.G0 = b + 16
	return h
}
func Fn5458(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, i, d, j, k, e int32
	var l int64
	_ = k
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l0
	l = *(*int64)(unsafe.Add(a, uint32(b+8)))
	g = Fn9373(m, l, l1)
	a = m.M
	if -1 < g {
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 19553046
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 0
		c = l1
	} else {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[40])) = 61
		c = h
	}
	if c != 0 {
		e = 0
	} else {
		i = *(*int32)(unsafe.Add(a, _consts[40]))
		if i != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[40])) = 28
		}
		d = 0
		j = *(*int32)(unsafe.Add(a, _consts[111]))
		k = Fn4495(m, j, d, d)
		a = m.M
		e = -1
	}
	m.G0 = b + 16
	return e
}
func Fn5469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, c, i, j int32
	if l0&-2 != 19641952 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1&-2+4)))
	e = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if -1 < e {
		goto a
	}
	f = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(f)
	if l3 != 0 {
		goto b
	}
	b = -58
c:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(b)
	return
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[112]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(h)
	c = l2 + 2
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i&7<<1)+uint32(_consts[113]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	return
b:
	b = -57
	goto c
}
func Fn5512(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, f, g int32
	var e int64
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0+68))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 3
	c = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(b)
	*(*uint16)(unsafe.Add(a, uint32(l0+72))) = uint16(b)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = e
	*(*int64)(unsafe.Add(a, uint32(l0+52))) = e
	d = l0 + 65
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	g = f&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(g)
	return
}
func Fn5513(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, f, g int32
	var e int64
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0+68))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l2
	c = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(b)
	*(*uint16)(unsafe.Add(a, uint32(l0+72))) = uint16(b)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = e
	*(*int64)(unsafe.Add(a, uint32(l0+52))) = e
	d = l0 + 65
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	g = f&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(g)
	return
}
func Fn5538(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, c, i, n, o, p, d, j, k, l, q, e, f, r, s int32
	var t, g int32
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = h
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if c == 0 {
		return 1
	}
	i = c + -1
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if o&2 != 0 {
		goto d
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	e = -1
a:
	if e < 0 {
		g = h
		goto b
	}
	f = 1
	if c == f {
		g = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	s = *(*int32)(unsafe.Add(a, uint32(r+12)))
	t = *(*int32)(unsafe.Add(a, uint32(s+c<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = t
	g = f
b:
	return g
d:
	if b != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = Fn1703(m, b, 0, p)
	a = m.M
	if d != 0 {
		goto f
	}
	e = -1
	goto a
c:
	e = j
	goto a
e:
	q = Fn1708(m, b, i, c, 0)
	a = m.M
	e = q
	goto a
f:
	j = Fn1708(m, b, i, c, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
	e = j
	goto a
}
func Fn5552(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, h, c, i, j, k, d, l, n int32
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(f+56)))
	b = g + -1
	if 2 < uint32(b) {
		c = 16862323
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[114])))
		c = h
	}
	Fn4467(m, e, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	k = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	d = 1
	l = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Fn4518(m, i, j, k+d, l, n+d)
	a = m.M
	return
}
func Fn5575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, y, d, f, z, A, B, C, D, i, j, c, E, k int32
	var l, F, n, G, o, p, H, q, r, s, I, e, g, J, K, L int32
	var t, u, N, h, v int32
	_ = H
	if l0 == 0 {
		v = -1
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, uint32(w+3840)))
	if b != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn4467(m, x, 16899179)
	a = m.M
	return -1
c:
	return v
f:
	if l1 != 0 {
		goto g
	}
	y = m.G0
	d = y - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if z&32 != 0 {
		goto h
	}
	if f == 19614240 {
		goto i
	}
	A = Fn2866(m, f, 19614240)
	a = m.M
	if A == 0 {
		goto j
	}
i:
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, B, 16855102)
	a = m.M
	e = -1
a:
	m.G0 = d + 16
	return e >> 31
g:
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if J&32 != 0 {
		goto k
	}
	if g == 19614240 {
		goto l
	}
	K = Fn2866(m, g, 19614240)
	a = m.M
	if K == 0 {
		goto m
	}
l:
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, L, 16789825)
	a = m.M
	h = -1
d:
	v = h
	goto c
h:
	C = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if C != 0 {
		goto n
	}
	e = 0
	goto a
j:
	Fn4503(m, 16937485, 3288)
	a = m.M
	e = -1
	goto a
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if D != 19646544 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != -1 {
		s = i
		goto e
	}
o:
	j = Fn2347(m, l0)
	a = m.M
	if j != -1 {
		s = j
		goto e
	}
	c = Fn4477(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c+4)))
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	if E == k {
		goto p
	}
	Fn4456(m, c)
	a = m.M
b:
	e = -1
	goto a
e:
	I = Fn1978(m, b, l0, s, 0)
	a = m.M
	e = I
	goto a
p:
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l != 19614240 {
		goto q
	}
	o = 17017318
	p = k
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	H = Fn4454(m, p, o, d)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
q:
	F = Fn2866(m, l, 19614240)
	a = m.M
	if F != 0 {
		goto s
	}
	n = 17017359
t:
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	o = n
	p = G
	goto r
s:
	n = 17017318
	goto t
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
v:
	N = Fn1946(m, b, l0, l1)
	a = m.M
	h = N
	goto d
m:
	Fn4503(m, 16937485, 2799)
	a = m.M
	h = -1
	goto d
}
func Fn5602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l2))) = c + 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0+l1<<2+16))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn5640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, c, i, d, e, j, k, l, f int32
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	d = Fn3305(m, i, -1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d == 0 {
		f = g
	} else {
		e = b + 12
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		k = Fn3312(m, c, j, 1)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(e))) = k
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		f = l
	}
	m.G0 = b + 16
	return f
}
func Fn5662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, d, c, j, k, l, b, n, o, p, g, q, r, h, s int32
	var e, t, u int32
	_ = q
	if l2 == 2 {
		goto a
	}
	f = 2
	i = Fn4626(m, 16881023, l2, f, f)
	a = m.M
	if i == 0 {
		return 0
	}
a:
	d = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	j = *(*int32)(unsafe.Add(a, uint32(c+d)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if k&d != 0 {
		goto b
	}
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	if c != 19619644 {
		goto c
	}
	g = 16896318
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16901327
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(b))) = 16881023
	q = Fn4454(m, n, 16823403, b)
	a = m.M
	m.G0 = b + 16
	return 0
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 0
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	e = s + 48
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	u = Fn901(m, r, c, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	return u
c:
	o = *(*int32)(unsafe.Add(a, uint32(c+4)))
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	g = p
	goto d
}
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, e, d, i, j, k, l, b, w, x, n, y, z, A, f, o int32
	var p, g, h, c, q, r, B, s, t, u int32
	v = m.G0
	e = v - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		k = l1
		goto d
	}
b:
	d = 0
	i = 1
	j = Fn4625(m, l1, l2, d, l3, 19850496, i, i, d, d, e+12)
	a = m.M
	if j == d {
		u = d
		goto e
	}
	k = j
d:
	l = 19619644
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	if b == l {
		goto f
	}
	if b != 0 {
		goto g
	}
f:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	n = x + 3884
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	g = w
	h = n
	c = y
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	s = 0
h:
	if s < 0 {
		goto i
	}
	t = l
j:
	u = t
e:
	m.G0 = e + 16
	return u
k:
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, B, 16904054)
	a = m.M
	s = -1
	goto h
g:
	z = Fn2373(m, b)
	a = m.M
	if z == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	f = A + 3884
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		g = b
		h = f
		c = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
	g = b
	h = f
	c = o
	goto c
i:
	t = 0
	goto j
}
func Fn5688(m *base.Module) {
	a := m.M
	var f, g, h, d, i, e, b, j, c int32
	_ = i
	f = *(*int32)(unsafe.Add(a, _consts[115]))
	if f != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[115])) = 1
		g = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
		if g != 0 {
		} else {
			h = 1
			*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(h)
		}
		d = 19666336
		*(*int32)(unsafe.Add(a, _consts[117])) = 0
		i = Fn9332(m, d, 19551288)
		a = m.M
		e = 28
		b = *(*int32)(unsafe.Add(a, _consts[118]))
		if b < 0 {
			c = e
		} else {
			if b&2147483646 == 2 {
				c = e
			} else {
				j = *(*int32)(unsafe.Add(a, _consts[117]))
				*(*int32)(unsafe.Add(a, _consts[117])) = j&-2147483648 | b
				c = 0
			}
		}
		if c != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[119])) = d
		}
	}
	return
}
func Fn5690(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var E, b, F, t, G, d, H, i, u, I, e, J, j int32
	var c, v, k, g, l, w, n, x, o, h, p, y, q, r, z, A int64
	var f, s, B, C, D, K int64
	E = m.G0
	b = E - 16
	m.G0 = b
	if uint64(l0+-9223372036854776) < 18428297329635842065 {
		goto g
	}
	c = l0 * 1000
h:
	F = *(*int32)(unsafe.Add(a, _consts[119]))
	if F == 0 {
		goto i
	}
	t = b + 8
	G = m.G0
	d = G - 16
	m.G0 = d
	H = Fn9177(m, 19551284, d)
	a = m.M
	if H != 0 {
		goto j
	}
	v = 9223372036854775807
	k = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(k+9223372036) < 18446744073 {
		goto k
	}
	g = k>>63 ^ v
l:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = base.I64_extend_i32_s(i)
	if i < 1 {
		goto m
	}
	if g <= l^9223372036854775807 {
		goto b
	}
	n = v
d:
	*(*int64)(unsafe.Add(a, uint32(t))) = n
n:
	m.G0 = d + 16
o:
	r = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if c < 1 {
		goto p
	}
	z = 9223372036854775807
	if r <= c^z {
		goto a
	}
	f = z
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	s = 1000000000
	B = base.I64_div_s(f, s)
	C = f - B*s
	D = C >> 63
	*(*int64)(unsafe.Add(a, uint32(l1))) = D + B
	K = D&s + C
	*(*uint32)(unsafe.Add(a, uint32(l1+8))) = uint32(K)
	m.G0 = b + 16
	return
g:
	c = l0>>63 ^ 9223372036854775807
	goto h
i:
	u = b + 8
	I = m.G0
	e = I - 16
	m.G0 = e
	J = Fn9177(m, 19551288, e)
	a = m.M
	if J != 0 {
		goto q
	}
	x = 9223372036854775807
	o = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(o+9223372036) < 18446744073 {
		goto r
	}
	h = o>>63 ^ x
s:
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = base.I64_extend_i32_s(j)
	if j < 1 {
		goto t
	}
	if h <= p^9223372036854775807 {
		goto c
	}
	q = x
f:
	*(*int64)(unsafe.Add(a, uint32(u))) = q
u:
	m.G0 = e + 16
	goto o
j:
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	goto n
k:
	g = k * 1000000000
	goto l
b:
	n = g + l
	goto d
m:
	if i == 0 {
		goto b
	}
	w = int64(-9223372036854775807 - 1)
	if g < w-l {
		n = w
		goto d
	}
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	goto u
r:
	h = o * 1000000000
	goto s
c:
	q = h + p
	goto f
t:
	if j == 0 {
		goto c
	}
	y = int64(-9223372036854775807 - 1)
	if h < y-p {
		q = y
		goto f
	}
	goto c
a:
	f = c + r
	goto e
p:
	if c == 0 {
		goto a
	}
	A = int64(-9223372036854775807 - 1)
	if r < A-c {
		f = A
		goto e
	}
	goto a
	goto a
}
func Fn5701(m *base.Module) int32 {
	a := m.M
	var n, c, o, p, q, r, g, b, h, s, t, i, j, u, k, d int32
	var v, w, x, e, y, l, z, f int32
	_, _, _, _, _, _ = p, r, u, w, x, z
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	if o == 19951440 {
		goto b
	}
	p = Fn9334(m, 19951440)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, _consts[121]))
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 19950368
c:
	r = Fn9369(m, 19950880)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[122]))
	b = g
d:
	h = b << 2
	s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	if s != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123]))) = 4601
	t = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = b
	j = t
f:
	u = Fn9366(m, 19950880)
	a = m.M
	if j != 0 {
		f = -1
		goto a
	}
	k = -1
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d <= k {
		goto g
	}
	f = d
a:
	m.G0 = c + 16
	return f
h:
	j = 6
	goto f
e:
	i = (b + 1) & 127
	if i != g {
		b = i
		goto d
	}
	goto h
g:
	v = *(*int32)(unsafe.Add(a, _consts[120]))
	if v == 19951440 {
		goto i
	}
	w = Fn9334(m, 19951440)
	a = m.M
i:
	x = Fn9369(m, 19950880)
	a = m.M
	Fn9336(m)
	a = m.M
	e = 19951440
j:
	y = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(y+d<<2))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l != 19951440 {
		e = l
		goto j
	}
	Fn9336(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[123]))) = 0
	z = Fn9366(m, 19950880)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = 48
	f = k
	goto a
}
func Fn5711(m *base.Module) int32 {
	a := m.M
	var g, h, i, e, j, f, b, k, c, d, l int32
	_ = j
	g = *(*int32)(unsafe.Add(a, _consts[115]))
	if g != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[115])) = 1
		h = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
		if h != 0 {
		} else {
			i = 1
			*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(i)
		}
		e = 19666336
		*(*int32)(unsafe.Add(a, _consts[117])) = 0
		j = Fn9332(m, e, 19551288)
		a = m.M
		f = 28
		b = *(*int32)(unsafe.Add(a, _consts[118]))
		if b < 0 {
			c = f
		} else {
			if b&2147483646 == 2 {
				c = f
			} else {
				k = *(*int32)(unsafe.Add(a, _consts[117]))
				*(*int32)(unsafe.Add(a, _consts[117])) = k&-2147483648 | b
				c = 0
			}
		}
		if c != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[119])) = e
		}
	}
	d = Fn2575(m, 1)
	a = m.M
	if d == 0 {
	} else {
		l = 0
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
	}
	return d
}
func Fn5717(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, e, g, c, h, l, i, d, n, o, j, p, q, f int32
	var b int64
	_ = p
	k = m.G0
	e = k - 48
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	g = -1
	if uint32(l0) < 32768 {
		f = g
		goto a
	}
	c = e + 12
	h = 0
	l = m.G0
	i = 48
	d = l - i
	m.G0 = d
	b = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(c))) = b
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	Fn9370(m)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	Fn9371(m)
	a = m.M
	m.G0 = d + i
	j = e + 12
	p = base.B2i32(uint32(l0+-1073743872) < 3221225472)
	if uint32(l0+-1073743872) < 3221225472 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
c:
	if uint32(l0+-1073743872) < 3221225472 {
		f = g
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(q+3712))) = l0
	f = 0
a:
	m.G0 = e + 48
	return f
}
func Fn5737(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, n, a, c, d, g, h, i, o, e, j, k, l, p, q, r int32
	f = 0
	n = m.G0
	a = n - 16
	m.G0 = a
	*(*uint8)(unsafe.Add(b, uint32(a)+15)) = uint8(f)
	c = l1
	d = f
b:
	g = 9
	h = 10
	i = base.I32_div_u_s(c, h)
	o = c - i*h | 48
	*(*uint8)(unsafe.Add(b, uint32(a+5+d+g))) = uint8(o)
	e = d + -1
	if uint32(g) < uint32(c) {
		c = i
		d = e
		goto b
	}
	j = 0 - e
	k = 2147483647
	if uint32(j) < uint32(k) {
		goto c
	}
	l = k
a:
	p = 0
	*(*int32)(unsafe.Add(b, _consts[40])) = p
	q = Fn9189(m, l0, a+5+e+10, l)
	b = m.M
	if -1 < q {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, _consts[40]))
	if r == 27 {
		goto a
	}
d:
	m.G0 = a + 16
	return
c:
	l = j
	goto a
}
func Fn5778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	var h int64
	c = *(*int32)(unsafe.Add(a, _consts[126]))
	d = *(*int32)(unsafe.Add(a, _consts[127]))
	b = m.T0[d].(func(*base.Module, int32, int32) int32)(m, c, 8)
	a = m.M
	if b != 0 {
		h = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = h
		e = Fn4723(m, l3, l1, b)
		a = m.M
		if e <= -1 {
			f = *(*int32)(unsafe.Add(a, _consts[126]))
			g = *(*int32)(unsafe.Add(a, _consts[128]))
			m.T0[g].(func(*base.Module, int32, int32))(m, f, b)
			a = m.M
			return -1
		}
		return 0
	}
	return -1
}
func Fn5828(m *base.Module) int32 {
	a := m.M
	var j, b, e, f, g, d, k, l, c, n, o, h, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[129]))
	if e != 0 {
		g = e
		goto a
	}
	f = 19950300
	*(*int32)(unsafe.Add(a, _consts[129])) = f
	g = f
a:
	d = Fn9398(m, 14, g)
	a = m.M
	if d == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k != 0 {
		goto c
	}
b:
	l = Fn2583(m, 17480116)
	a = m.M
	i = l
d:
	m.G0 = b + 16
	return i
c:
	c = 0
	n = Fn5818(m, d, b+12, c, c, 2)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n < c {
		goto e
	}
	h = o
f:
	i = h
	goto d
e:
	h = c
	goto f
}
func Fn5831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, H, d, g, s, t, I, J, u, v, w, x, y, e, b, h int32
	var i, z, j, k, l, n, o, A, B, C, K, p, f, q, L, r int32
	var D, E, N, O, P, F, G int32
	c = 0
	H = m.G0
	d = H - 16
	m.G0 = d
	g = d + 12
	s = 1
	t = 2
	I = *(*int32)(unsafe.Add(a, _consts[130]))
	if I < 1 {
		goto d
	}
	J = Fn3396(m, l0, g, c, c, s, t)
	a = m.M
	f = J
a:
	if f != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, _consts[40])) = 28
	G = -1
g:
	m.G0 = d + 16
	return G
f:
	L = m.G0
	r = L - 16
	m.G0 = r
	D = Fn9258(m, q, r+12, 19949976, 19949980, 1)
	a = m.M
	E = -1
	if D != E {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 44
	F = E
i:
	m.G0 = r + 16
	Fn2578(m, q)
	a = m.M
	G = F
	goto g
b:
	f = p
	goto a
c:
	Fn2578(m, b)
	a = m.M
	p = -2
	goto b
j:
	K = Fn5827(m, l0, g, c, c, s, t)
	a = m.M
	p = K
	goto b
d:
	u = *(*int32)(unsafe.Add(a, _consts[131]))
	if u != -1 {
		w = u
		goto k
	}
	v = Fn5820(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[131])) = v
	w = v
k:
	if w == 0 {
		goto j
	}
	x = 1
	switch x {
	case 0:
		goto l
	case 1:
		y = x
	default:
		p = -3
		goto b
	}
m:
	e = Fn9555(m, l0)
	a = m.M
	b = Fn2575(m, e+1)
	a = m.M
	if b != 0 {
		goto n
	}
	f = -1
	goto a
l:
	y = 0
	goto m
n:
	if e == 0 {
		B = b
		goto o
	}
	if y != 0 {
		goto p
	}
	h = l0
	i = 0
q:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 127 < z {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b+i))) = uint8(z)
	j = i + 1
	if e != j {
		h = h + 4
		i = j
		goto q
	}
	A = j
r:
	B = b + A
o:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	f = C
	goto a
p:
	k = l0
	l = 0
s:
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if n < 128 {
		goto t
	}
	if n&2147483520 != 56448 {
		goto c
	}
t:
	*(*uint8)(unsafe.Add(a, uint32(b+l))) = uint8(n)
	o = l + 1
	if e != o {
		k = k + 4
		l = o
		goto s
	}
	A = o
	goto r
h:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[132]))
	P = Fn9241(m, D, O, l1, N)
	a = m.M
	F = P
	goto i
}
func Fn5855(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, f, o, c, g, e, p, h, b, i, q, r, j int32
	var k, l int64
	_ = r
	n = m.G0
	d = n - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5281(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	switch int32(5) {
	case 0:
		b = 6
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	case 6, 7, 8:
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	if f != 0 {
		goto g
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[40])) = 58
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 4
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Fn9200(m, l0, p&4095)
	a = m.M
	if h != 0 {
		goto h
	}
	b = 0
	goto a
d:
	g = Fn9199(m, l0, c+8)
	a = m.M
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = g
	goto b
c:
	b = 0
	goto a
i:
	k = *(*int64)(unsafe.Add(a, uint32(c)+16))
	l = k & 64
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if k&16386 == 0 {
		goto j
	}
	if l == 0 {
		goto k
	}
	b = e | 335544320
	goto a
j:
	if l == 0 {
		goto l
	}
	b = e | 268435456
	goto a
k:
	b = e | 67108864
	goto a
l:
	b = e | 134217728
	goto a
h:
	*(*int32)(unsafe.Add(a, _consts[40])) = h
	goto b
m:
	if -1 < b {
		j = b
		goto n
	}
	i = 0
	q = *(*int32)(unsafe.Add(a, _consts[111]))
	r = Fn4495(m, q, i, i)
	a = m.M
	j = -1
n:
	m.G0 = d + 16
	return j
g:
	Fn5299(m, f)
	a = m.M
	goto m
}
func Fn5856(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, d, n, c, f, e, o, g, b, h, p, q, i int32
	var j, k int64
	_ = q
	l = m.G0
	d = l - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	switch int32(2) {
	case 0:
		b = 3
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	case 6, 7, 8:
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	if -1 < b {
		goto g
	}
	h = 0
	p = *(*int32)(unsafe.Add(a, _consts[111]))
	q = Fn4495(m, p, h, h)
	a = m.M
	i = -1
h:
	m.G0 = d + 16
	return i
g:
	i = int32(uint32(b^-1)>>2) & 1
	goto h
f:
	*(*int32)(unsafe.Add(a, _consts[40])) = 58
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 4
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	g = Fn9200(m, l0, o&4095)
	a = m.M
	if g != 0 {
		goto i
	}
	b = 0
	goto a
d:
	f = Fn9199(m, l0, c+8)
	a = m.M
	if f == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = f
	goto b
c:
	b = 0
	goto a
j:
	j = *(*int64)(unsafe.Add(a, uint32(c)+16))
	k = j & 64
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if j&16386 == 0 {
		goto k
	}
	if k == 0 {
		goto l
	}
	b = e | 335544320
	goto a
k:
	if k == 0 {
		goto m
	}
	b = e | 268435456
	goto a
l:
	b = e | 67108864
	goto a
m:
	b = e | 134217728
	goto a
i:
	*(*int32)(unsafe.Add(a, _consts[40])) = g
	goto b
}
func Fn5890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, h, c, g, k, l, n, i, o, b, d, p, q, r, e int32
	f = 0
	j = m.G0
	h = 16
	c = j - h
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(g+3784)))
	l = *(*int32)(unsafe.Add(a, uint32(g+3768)))
	n = *(*int32)(unsafe.Add(a, uint32(g+3752)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	i = 17010718
	o = m.G0
	b = o - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = Fn5126(m, i, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
			if d != 1 {
				r = Fn5128(m, b+8, b+4, 0, d)
				a = m.M
				e = r
			} else {
				q = Fn5127(m, b+8, b+4)
				a = m.M
				e = q
			}
		} else {
			e = 19619644
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn5892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, h, c, g, k, l, n, i, o, b, d, p, q, r, e int32
	f = 0
	j = m.G0
	h = 16
	c = j - h
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(g+3780)))
	l = *(*int32)(unsafe.Add(a, uint32(g+3764)))
	n = *(*int32)(unsafe.Add(a, uint32(g+3748)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	i = 17010718
	o = m.G0
	b = o - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = Fn5126(m, i, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
			if d != 1 {
				r = Fn5128(m, b+8, b+4, 0, d)
				a = m.M
				e = r
			} else {
				q = Fn5127(m, b+8, b+4)
				a = m.M
				e = q
			}
		} else {
			e = 19619644
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn5932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, h, n, g, i, e, o, j, k, d, c, p, l int32
	_, _, _ = n, o, p
	b = l0 + 80
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f != 0 {
		goto c
	}
	h = 1
d:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	if f != 0 {
		n = Fn5057(m, b, -1, 1)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i + 1
e:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o = base.B2i32(e == 1)
	if e == 1 {
		goto f
	}
	j = e
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	if e == 1 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k&1 == 0 {
		goto b
	}
	d = k
h:
	if d&2 == 0 {
		goto i
	}
	Fn5157(m, b, 1905, b)
	a = m.M
a:
	return g
c:
	h = f
	goto d
f:
	j = 0
	goto g
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto b
i:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = base.B2i32(c == d&255)
	if c == d&255 {
		goto k
	}
	l = c
l:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	if c == d&255 {
		goto a
	}
	if c&1 != 0 {
		d = c
		goto h
	}
	goto j
k:
	l = 0
	goto l
}
func Fn5933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, h, n, g, i, e, o, j, k, d, c, p, l int32
	_, _, _ = n, o, p
	b = l0 + 80
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f != 0 {
		goto c
	}
	h = 1
d:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	if f != 0 {
		n = Fn5057(m, b, -1, 1)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i + 1
e:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o = base.B2i32(e == 1)
	if e == 1 {
		goto f
	}
	j = e
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	if e == 1 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k&1 == 0 {
		goto b
	}
	d = k
h:
	if d&2 == 0 {
		goto i
	}
	Fn5157(m, b, 1905, b)
	a = m.M
a:
	return g
c:
	h = f
	goto d
f:
	j = 0
	goto g
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto b
i:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = base.B2i32(c == d&255)
	if c == d&255 {
		goto k
	}
	l = c
l:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	if c == d&255 {
		goto a
	}
	if c&1 != 0 {
		d = c
		goto h
	}
	goto j
k:
	l = 0
	goto l
}
func Fn5937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, h, n, g, i, e, o, j, k, d, c, p, l int32
	_, _, _ = n, o, p
	b = l0 + 68
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f != 0 {
		goto c
	}
	h = 1
d:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	if f != 0 {
		n = Fn5057(m, b, -1, 1)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i + 1
e:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o = base.B2i32(e == 1)
	if e == 1 {
		goto f
	}
	j = e
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	if e == 1 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k&1 == 0 {
		goto b
	}
	d = k
h:
	if d&2 == 0 {
		goto i
	}
	Fn5157(m, b, 1905, b)
	a = m.M
a:
	return g
c:
	h = f
	goto d
f:
	j = 0
	goto g
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto b
i:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = base.B2i32(c == d&255)
	if c == d&255 {
		goto k
	}
	l = c
l:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	if c == d&255 {
		goto a
	}
	if c&1 != 0 {
		d = c
		goto h
	}
	goto j
k:
	l = 0
	goto l
}
func Fn5947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, C, b, D, d, n, o, E, h, i, F, G, p, q, r int32
	var k, s, t, c, H, I, J, K, u, v, w, x, l, y, L, z int32
	var N, j, A, e int32
	var B int64
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto d
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return e
d:
	if g == 0 {
		e = f
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(g+3648)))
	if 0 <= B {
		goto e
	}
	b = 0
f:
	if b == 0 {
		e = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g+3664)))
	d = Fn1784(m, D)
	a = m.M
	if d != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		e = f
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		e = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
e:
	C = Fn1811(m, B)
	a = m.M
	b = C
	goto f
g:
	E = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	if i == E {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134]))) = G + -1
	Fn2386(m, i)
	a = m.M
	c = i
i:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = d
	*(*int32)(unsafe.Add(a, uint32(c+16))) = b
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+85))))
	if I&64 != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+85))))
	if K&64 == 0 {
		j = c
		goto b
	}
j:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	l = c + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	y = c + -4
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | L&3
	z = u + 3824
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	A = c
k:
	e = A
	goto a
b:
	A = j
	goto k
h:
	p = Fn4590(m, 19637168, 2)
	a = m.M
	if p != 0 {
		c = p
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	k = 0
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		j = k
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		j = k
		goto b
	}
	Fn2323(m, d)
	a = m.M
	j = k
	goto b
}
func Fn5948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, l, C, b, D, d, n, o, E, e, f, F, G, p, q, r int32
	var j, s, t, c, H, I, J, K, u, v, w, x, k, y, L, z int32
	var N, g, A, h int32
	var B int64
	i = 0
	l = *(*int32)(unsafe.Add(a, _consts[90]))
	B = *(*int64)(unsafe.Add(a, uint32(l+3648)))
	if 0 <= B {
		goto d
	}
	b = 0
e:
	if b == 0 {
		h = i
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l+3664)))
	d = Fn1784(m, D)
	a = m.M
	if d != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		h = i
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		h = i
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return h
d:
	C = Fn1811(m, B)
	a = m.M
	b = C
	goto e
f:
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	if f == E {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134]))) = G + -1
	Fn2386(m, f)
	a = m.M
	c = f
h:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = d
	*(*int32)(unsafe.Add(a, uint32(c+16))) = b
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+85))))
	if I&64 != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+85))))
	if K&64 == 0 {
		g = c
		goto b
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	k = c + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	y = c + -4
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | L&3
	z = u + 3824
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	A = c
j:
	h = A
	goto a
b:
	A = g
	goto j
g:
	p = Fn4590(m, 19637168, 2)
	a = m.M
	if p != 0 {
		c = p
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	j = 0
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		g = j
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		g = j
		goto b
	}
	Fn2323(m, d)
	a = m.M
	g = j
	goto b
}
func Fn5965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, i, j, c, d int32
	var e, f, k, g int64
	_ = i
	b = Fn2575(m, 48)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+44))) = 0
		j = Fn524(m, l1, b, 284)
		a = m.M
		if -1 < j {
			c = 8
			d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
			e = 0
			*(*int64)(unsafe.Add(a, uint32(l2))) = e
			*(*int64)(unsafe.Add(a, uint32(l2)+16)) = e
			f = -1
			*(*int64)(unsafe.Add(a, uint32(l2+c))) = f
			*(*int32)(unsafe.Add(a, uint32(l2))) = b
			if d == 0 {
				g = f
			} else {
				k = Fn5294(m, d)
				a = m.M
				g = k
			}
			*(*int32)(unsafe.Add(a, uint32(l2+16))) = 2159
			*(*int64)(unsafe.Add(a, uint32(l2+8))) = g
			*(*int32)(unsafe.Add(a, uint32(l2+20))) = 2160
			return 0
		}
		Fn2578(m, b)
		a = m.M
		return -1
	}
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	i = Fn1228(m, h)
	a = m.M
	return -1
}
func Fn5969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b int32
	var d, e, f, g, h int64
	c = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = d
	e = *(*int64)(unsafe.Add(a, uint32(b)+8))
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	g = *(*int64)(unsafe.Add(a, uint32(b)+24))
	h = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = l0
	return c
}
func Fn6007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, D, E, o, F, c, p, G, f, g, H, I, q, r, s int32
	var i, t, u, b, J, K, L, N, v, w, x, y, j, z, O, A int32
	var P, h, d, k, B, C, e int32
	l = 0
	n = Fn9540(m, l1)
	a = m.M
	if -1 < n {
		goto d
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, E, 16876201)
	a = m.M
	c = D
e:
	if c == 0 {
		e = l
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 1
f:
	G = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	if g == G {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134]))) = I + -1
	Fn2386(m, g)
	a = m.M
	b = g
h:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+85))))
	if K&64 != 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+85))))
	if N&64 == 0 {
		h = b
		goto b
	}
i:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(v+3836)))
	x = w + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	z = b + -4
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y | O&3
	A = v + 3824
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	d = b
j:
	if d == 0 {
		e = l
		goto a
	}
	k = Fn6006(m, l0, d, 0)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		e = k
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		e = k
		goto a
	}
	Fn2323(m, d)
	a = m.M
	e = k
a:
	return e
d:
	o = 0
	F = Fn3308(m, l1, n, 1, o, o)
	a = m.M
	c = F
	goto e
b:
	d = h
	goto j
g:
	q = Fn4590(m, 19637168, 2)
	a = m.M
	if q != 0 {
		b = q
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < t {
		h = i
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	if u != 0 {
		h = i
		goto b
	}
	Fn2323(m, l2)
	a = m.M
	h = i
	goto b
}
func Fn6078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, P, c, d, Q, h, i, R, S, g, T, u, j, v, w, f int32
	var U, x, y, q, r, z, b, A, B, V, k, l, W, X, C, D int32
	var E, s, F, G, e, Y, Z, aa, ab, H, I, J, K, t, L, ac int32
	var N, ad, n, O, o int32
	_, _ = T, U
	p = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = Fn1785(m, P)
	a = m.M
	if c == 0 {
		o = p
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 1029 < uint32(d+5) {
		goto e
	}
	b = d<<4 + 19674560
b:
	if b != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		o = p
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		o = p
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
a:
	return o
f:
	V = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	if l == V {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134]))) = X + -1
	Fn2386(m, l)
	a = m.M
	e = l
h:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = b
	*(*int32)(unsafe.Add(a, uint32(e+16))) = c
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+85))))
	if Z&64 != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+85))))
	if ab&64 == 0 {
		n = e
		goto c
	}
i:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	t = e + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = t
	L = e + -4
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | ac&3
	N = H + 3824
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	O = e
j:
	o = O
	goto a
e:
	if 2147483646 < uint32(d+1073741823) {
		goto k
	}
	Q = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	if i == Q {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33]))) = S + -1
	Fn2386(m, i)
	a = m.M
	j = i
m:
	v = d >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = d ^ v - v
	w = 8
	*(*int32)(unsafe.Add(a, uint32(j+w))) = int32(uint32(d)>>30)&2 | w
	b = j
	goto b
k:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto n
	}
	U = Fn4493(m)
	a = m.M
	b = 0
	goto b
l:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		T = Fn4493(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	u = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < u {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = u + 1
o:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	j = g
	goto m
n:
	x = d >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	y = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = y + 1
p:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(d)>>30)&2 | 16
	q = f + 12
	r = d ^ x - x
q:
	*(*int32)(unsafe.Add(a, uint32(q))) = r & 1073741823
	z = int32(uint32(r) >> 30)
	if z != 0 {
		q = q + 4
		r = z
		goto q
	}
	b = f
	goto b
c:
	O = n
	goto j
g:
	C = Fn4590(m, 19637168, 2)
	a = m.M
	if C != 0 {
		e = C
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	s = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		n = s
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		n = s
		goto c
	}
	Fn2323(m, b)
	a = m.M
	n = s
	goto c
}
func Fn6101(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, h, e, y, i, j, z, A, B, k, C, D, b, l int32
	var n, E, o, p, f, q, F, r, G, s, H, I, t, J, K, u int32
	var v, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
	} else {
		h = -4
		e = l0 + h
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		i = y & h
		*(*int32)(unsafe.Add(a, uint32(i))) = d
		j = d + 4
		z = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = z&3 | i
		A = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		B = *(*int32)(unsafe.Add(a, _consts[0]))
		k = B + 3824
		C = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = C + -1
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = D & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(E+84)))
	p = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if f == 0 {
	} else {
		q = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		r = F & q
		*(*int32)(unsafe.Add(a, uint32(r))) = f
		G = 0
		*(*int32)(unsafe.Add(a, uint32(p))) = G
		s = f + 4
		H = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = H&3 | r
		I = *(*int32)(unsafe.Add(a, _consts[0]))
		t = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	u = K + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2592(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
	} else {
		x = w + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = x
		if x != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	return
}
func Fn6105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, c, B, h, i, j, k, C, e, f, l, D, d, n int32
	var o, E, p, b, q, F, r, G, s, t, u, v, w, x, H, g int32
	if l1 != 0 {
		goto f
	}
	Fn4503(m, 16937622, 714)
	a = m.M
d:
	p = -1
g:
	b = p
e:
	if b != -1 {
		goto h
	}
	q = 0
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if r == q {
		s = q
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = G
i:
	if s == 0 {
		goto j
	}
	return 0
a:
	return 19619644
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	goto a
j:
	x = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H == x {
		goto a
	}
	g = x
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t == 0 {
		goto a
	}
	u = 0
	if b < u {
		g = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if b < v {
		goto k
	}
	w = v
l:
	g = w
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&1 == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, A, 16928100)
		a = m.M
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(c)) {
		B = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		b = B * (1 - c&3)
		goto e
	}
	h = 3
	i = int32(uint32(c) >> (uint(h) % 32))
	j = c & h
	k = i<<2 + l1
	C = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = C
	f = k + 4
	l = i + -1
m:
	if 3 < uint32(e) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	d = D | e<<30
	n = l + -1
	if 0 < n {
		e = d
		f = f + -4
		l = n
		goto m
	}
	if d < 0 {
		goto n
	}
	b = d * (1 - j)
	goto e
c:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, E, 16800745)
	a = m.M
	goto d
n:
	if uint32(j) < 2 {
		goto c
	}
	o = -2147483648
	if d == o {
		p = o
		goto g
	}
	goto c
k:
	w = b
	goto l
}
func Fn6136(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, x, h, i, y, z, A, j, B, C, D, E int32
	var k, l, F, n, o, e, p, G, q, H, r, I, J, s, K, L int32
	var t, u, v, w int32
	_ = E
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
	} else {
		g = -4
		d = l0 + g
		x = *(*int32)(unsafe.Add(a, uint32(d)))
		h = x & g
		*(*int32)(unsafe.Add(a, uint32(h))) = c
		i = c + 4
		y = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = y&3 | h
		z = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = z
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		j = A + 3824
		B = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = B + -1
		C = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = C & 1
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+96)))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = l0 + 24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
	} else {
		Fn2582(m, l)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(F+84)))
	o = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
	} else {
		p = -4
		G = *(*int32)(unsafe.Add(a, uint32(l0+p)))
		q = G & p
		*(*int32)(unsafe.Add(a, uint32(q))) = e
		H = 0
		*(*int32)(unsafe.Add(a, uint32(o))) = H
		r = e + 4
		I = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = I&3 | q
		J = *(*int32)(unsafe.Add(a, _consts[0]))
		s = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = K + -1
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	t = L + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2592(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = w
		if w != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn6140(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, w, h, i, x, y, z, j, A, B, C, D int32
	var k, E, l, n, e, o, F, p, G, q, H, I, r, J, K, s int32
	var t, u, v int32
	_ = D
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
	} else {
		g = -4
		d = l0 + g
		w = *(*int32)(unsafe.Add(a, uint32(d)))
		h = w & g
		*(*int32)(unsafe.Add(a, uint32(h))) = c
		i = c + 4
		x = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = x&3 | h
		y = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = y
		z = *(*int32)(unsafe.Add(a, _consts[0]))
		j = z + 3824
		A = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = A + -1
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = B & 1
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+96)))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k == 0 {
	} else {
		Fn2582(m, k)
		a = m.M
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(E+84)))
	n = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if e == 0 {
	} else {
		o = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+o)))
		p = F & o
		*(*int32)(unsafe.Add(a, uint32(p))) = e
		G = 0
		*(*int32)(unsafe.Add(a, uint32(n))) = G
		q = e + 4
		H = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = H&3 | p
		I = *(*int32)(unsafe.Add(a, _consts[0]))
		r = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	s = K + 3752
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = t + -1
	}
	Fn2592(m, l0+(l<<17>>31-base.B2i32(l&24 != 0))<<3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
	} else {
		v = u + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = v
		if v != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn6193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, i, j, c, e, k, l, n, f, b, o, p, q, g, h int32
	d = Fn9540(m, l1)
	a = m.M
	if -1 < d {
		c = 0
		e = Fn3308(m, l1, d, 1, c, c)
		a = m.M
		if e == c {
			f = c
		} else {
			k = 0
			l = *(*int32)(unsafe.Add(a, _consts[0]))
			n = Fn3312(m, l, e, k)
			a = m.M
			f = n
		}
		b = f
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, j, 16876201)
		a = m.M
		b = i
	}
	if b != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		p = Fn903(m, o, b)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(b+8)))
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l3))) = q + l2
		return p
	}
	return 0
}
func Fn6211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, b, e, f, g, h, i, j, c int32
	_ = l
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	k = Fn2866(m, d, 19619052)
	a = m.M
	if k != 0 {
		goto b
	}
	l = Fn4492(m)
	a = m.M
	b = 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto d
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if g == 0 {
		goto e
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		c = h
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i == 0 {
		goto f
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		c = j
		goto a
	}
f:
	c = 0
a:
	return c
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = n
	goto c
}
func Fn6219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+44)))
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
	b = 0
a:
	return b
}
func Fn6264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, i, j, b, d, e, k, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if h&16 == 0 {
		goto a
	}
	c = 16923213
	i = Fn9540(m, c)
	a = m.M
	j = Fn3446(m, l1, c, i)
	a = m.M
	if j == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	return b
b:
	return f
a:
	e = 0
	k = Fn2343(m, l0, l1, e, e)
	a = m.M
	f = k
	goto b
}
func Fn6283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	n := m.M
	var h, i, a, b, f, j, k, g, c, d, e, l int32
	h = 3
	i = l2 >> (uint(h) % 32)
	a = i & l0
	b = *(*int32)(unsafe.Add(n, uint32(l1+a<<(uint(h)%32))))
	if b != 0 {
		goto b
	}
	d = b
	e = a
a:
	if d != 0 {
		goto c
	}
	l = 0
d:
	return l
b:
	if b == l2 {
		d = b
		e = a
		goto a
	}
	f = i
	j = a
e:
	k = f + j*5 + 1
	g = k & l0
	c = *(*int32)(unsafe.Add(n, uint32(l1+g<<3)))
	if c == 0 {
		d = c
		e = g
		goto a
	}
	if c != l2 {
		f = int32(uint32(f) >> 5)
		j = k
		goto e
	}
	d = c
	e = g
	goto a
c:
	l = l1 + e<<3 + 4
	goto d
}
func Fn6291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, c, l, C, n, D, E, b, F, g, o, e, G, H, I, p int32
	var J, q, h, r, i, s, K, L, N, t, O, P, f, Q, u, v int32
	var R, w, S, x, y, T, z, U, V, W, A, X, Y, Z, aa, j int32
	var ab, d, k int32
	_, _ = L, X
	B = m.G0
	c = B - 16
	m.G0 = c
	l = -1
	if l3 < 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	C = 150
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(C)
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	D = Fn6284(m, l0, c+7, 9, l2, l3, l1)
	a = m.M
	if D < n {
		k = l
		goto b
	}
	E = m.G0
	b = E - 48
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if F != 0 {
		d = 0
		goto a
	}
	g = -1
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = *(*int32)(unsafe.Add(a, uint32(o+4)))
	G = Fn6295(m, o, l1, e)
	a = m.M
	if G < 0 {
		d = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if H < 4 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if I != 0 {
		goto f
	}
	h = 1
	r = 0
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	s = i + h
	K = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if s <= K {
		f = i
		goto c
	}
	if i < h^1073741823 {
		goto h
	}
	L = Fn4493(m)
	a = m.M
	d = g
a:
	m.G0 = b + 48
	k = d
b:
	m.G0 = c + 16
	return k
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if V != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	W = 112
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(W)
	A = b + 16
	X = Fn5146(m, A|1, 29, 17035074, b)
	a = m.M
	Y = Fn9540(m, A)
	a = m.M
	j = Y
d:
	ab = Fn6267(m, l0, b+16, j)
	a = m.M
	d = ab >> 31
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	J = base.B2i32(p == -1)
	if p == -1 {
		goto j
	}
	q = 1
k:
	h = q
	r = J
	goto g
j:
	q = 10
	goto k
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	u = Q + 16
	if r == 0 {
		y = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = f
	v = u + f
	R = -2
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(v))) = -72340172838076674
	w = l0 + 36
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	x = S + 9
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	y = x
l:
	T = 148
	*(*uint8)(unsafe.Add(a, uint32(u+y))) = uint8(T)
	z = l0 + 36
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	d = 0
	goto a
h:
	N = base.I32_div_s(s, int32(2))
	t = N * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = t
	O = Fn817(m, l0+32, t)
	a = m.M
	if O < 0 {
		d = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	f = P
	goto c
i:
	if !(255 < e) {
		*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(e)
		Z = 113
		*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(Z)
		j = 2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+17)) = e
	aa = 114
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aa)
	j = 5
	goto d
}
func Fn6294(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, e, d int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn2340(m, l0, 19699560, b+12)
	a = m.M
	if g == 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		e = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < e {
			d = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
			d = c
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = h
	}
	m.G0 = b + 16
	return d
}
func Fn6340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, F, e, G, g, H, n, o, h, p, q, I, i, J, r int32
	var K, L, N, O, j, P, c, s, k, t, u, Q, R, v, w, b int32
	var x, S, y, f, T, z, A, B, C, D, U, E, V int32
	_ = O
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = 19861988
	F = m.G0
	e = F - 16
	m.G0 = e
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if G&2 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+448)))
	if g == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if H == l {
		j = g
		goto b
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(d+172)))
	o = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if o < 2 {
		goto a
	}
	h = n + 20
	p = o + -1
g:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q+85))))
	if I&2 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(q+448)))
	if i == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if J == l {
		j = i
		goto b
	}
c:
	r = p + -1
	if r != 0 {
		h = h + 4
		p = r
		goto g
	}
a:
	K = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = Fn4454(m, N, 16899538, e)
	a = m.M
	j = L
b:
	m.G0 = e + 16
	P = *(*int32)(unsafe.Add(a, uint32(j+12)))
	c = *(*int32)(unsafe.Add(a, uint32(P+68)))
	s = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+84)))
	t = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if k&4 == s {
		w = t
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+444)))
	Q = *(*int32)(unsafe.Add(a, uint32(u+16)))
	R = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = Q + R
	w = t + v<<2 + (v+3)&-4 + 4
h:
	b = Fn4589(m, w, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != s))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
i:
	Fn2386(m, b)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if S&4 == 0 {
		goto d
	}
	Fn2054(m, b, c)
	a = m.M
d:
	if b == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	f = b + -8
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T == 0 {
		goto k
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return b
k:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	D = b + -4
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | U&3
	E = z + 3824
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	goto e
}
func Fn6344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, i, j, b, d, e, k, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if h&16 == 0 {
		goto a
	}
	c = 16931703
	i = Fn9540(m, c)
	a = m.M
	j = Fn3446(m, l1, c, i)
	a = m.M
	if j == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	return b
b:
	return f
a:
	e = 0
	k = Fn2343(m, l0, l1, e, e)
	a = m.M
	f = k
	goto b
}
func Fn6348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, c, b, d, f, g, h, i int32
	e = m.G0
	c = e - 16
	m.G0 = c
	if l2 == 0 {
		goto a
	}
	if l3 != 1 {
		goto a
	}
	if l4 == 0 {
		goto b
	}
a:
	b = 0
	d = 1
	f = Fn4625(m, l2, l3, b, l4, 19863560, d, d, b, b, c+12)
	a = m.M
	if f == b {
		goto c
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	h = *(*int32)(unsafe.Add(a, uint32(g+12)))
	i = *(*int32)(unsafe.Add(a, uint32(h+8)))
	Fn4467(m, i, 16999187)
	a = m.M
c:
	m.G0 = c + 16
	return 0
}
func Fn6352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, F, e, G, g, H, n, o, h, p, q, I, i, J, r int32
	var K, L, N, O, j, P, c, s, k, t, u, Q, R, v, w, b int32
	var x, S, y, f, T, z, A, B, C, D, U, E, V int32
	_ = O
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = 19861988
	F = m.G0
	e = F - 16
	m.G0 = e
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if G&2 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+448)))
	if g == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if H == l {
		j = g
		goto b
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(d+172)))
	o = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if o < 2 {
		goto a
	}
	h = n + 20
	p = o + -1
g:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q+85))))
	if I&2 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(q+448)))
	if i == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if J == l {
		j = i
		goto b
	}
c:
	r = p + -1
	if r != 0 {
		h = h + 4
		p = r
		goto g
	}
a:
	K = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = Fn4454(m, N, 16899538, e)
	a = m.M
	j = L
b:
	m.G0 = e + 16
	P = *(*int32)(unsafe.Add(a, uint32(j+12)))
	c = *(*int32)(unsafe.Add(a, uint32(P+72)))
	s = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+84)))
	t = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if k&4 == s {
		w = t
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+444)))
	Q = *(*int32)(unsafe.Add(a, uint32(u+16)))
	R = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = Q + R
	w = t + v<<2 + (v+3)&-4 + 4
h:
	b = Fn4589(m, w, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != s))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
i:
	Fn2386(m, b)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if S&4 == 0 {
		goto d
	}
	Fn2054(m, b, c)
	a = m.M
d:
	if b == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	f = b + -8
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T == 0 {
		goto k
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return b
k:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	D = b + -4
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | U&3
	E = z + 3824
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	goto e
}
func Fn6358(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, d, w, n, o, p, x, i, q, r, e, j, y, g, s int32
	var z, A, t, B, C, u, D, E, F, G, f, k, c, H, I, J int32
	var K, v, h int32
	_ = F
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = Fn1927(m)
	a = m.M
	if b != 0 {
		goto h
	}
	e = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = e
	j = -1
	if e == 0 {
		h = j
		goto b
	}
	y = m.G0
	g = y - 16
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s == 19619052 {
		goto d
	}
	z = Fn2866(m, s, 19619052)
	a = m.M
	if z != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, A, 16899825)
	a = m.M
	f = -1
a:
	m.G0 = g + 16
	if f < 0 {
		h = j
		goto b
	}
	k = 0
	c = Fn2882(m, k, 19863844, k, l0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	if c == 0 {
		h = j
		goto b
	}
	H = Fn2836(m, c)
	a = m.M
	if H != 0 {
		goto e
	}
	I = Fn2928(m, c)
	a = m.M
	if 0 <= I {
		goto e
	}
	v = -1
j:
	h = v >> 31
b:
	return h
h:
	d = Fn3310(m, 17002182)
	a = m.M
	if d != 0 {
		goto k
	}
	i = 0
f:
	if b == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	e = i
	goto i
l:
	x = Fn4508(m, 16778151, 0, b)
	a = m.M
	i = x
	goto f
k:
	w = Fn2031(m, b, 16943370, d)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto g
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	p = 0
	if w < p {
		i = p
		goto f
	}
	goto l
d:
	if e != 0 {
		goto m
	}
	t = -1
	B = Fn4469(m)
	a = m.M
	if B != 0 {
		f = t
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, C, 16965334)
	a = m.M
	f = t
	goto a
m:
	u = Fn2277(m, l0)
	a = m.M
	if u == 0 {
		D = *(*int32)(unsafe.Add(a, _consts[8]))
		E = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(g))) = E
		F = Fn4454(m, D, 16940840, g)
		a = m.M
		f = -1
		goto a
	}
	G = Fn2031(m, u, 16778158, e)
	a = m.M
	f = G
	goto a
e:
	J = Fn2857(m, c)
	a = m.M
	K = Fn5134(m, l0, J, c)
	a = m.M
	v = K
	goto j
}
func Fn6369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, i, d, o, p, q, g, L, b, r, N, O, c, s, t, u int32
	var e, h, j, P, v, w, f, x, Q, R, y, z, A, S, B, T int32
	var C, k, l, D, U, V, E, F, G, W, H, I, X, Y, n, J int32
	_ = Y
	K = m.G0
	i = K - 16
	m.G0 = i
	if l1 == 0 {
		goto a
	}
	if l2 != 1 {
		goto a
	}
	if l3 == 0 {
		q = l1
		goto e
	}
a:
	d = 0
	o = 1
	p = Fn4625(m, l1, l2, d, l3, 19864312, o, o, d, d, i+12)
	a = m.M
	if p == d {
		J = d
		goto f
	}
	q = p
e:
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	L = m.G0
	b = L - 16
	m.G0 = b
	r = l0 + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if N != 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn5157(m, r, 2443, b+4)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if O != 0 {
		n = 19619644
		goto b
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c != s {
		k = c
		l = s
		goto c
	}
	t = c << 1
	u = 8
	if u < t {
		goto h
	}
	e = u
i:
	if e == c {
		k = c
		l = c
		goto c
	}
	h = Fn2580(m, e, 4)
	a = m.M
	if h == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	w = P - v
	if j < w {
		goto k
	}
	f = w
l:
	if f < 1 {
		y = j
		goto m
	}
	x = f << 2
	if x == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryCopy(m, h, Q+v<<2, x)
n:
	R = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	y = R
m:
	z = y - f
	if z < 1 {
		goto d
	}
	A = z << 2
	if A == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryCopy(m, h+f<<2, S, A)
d:
	B = l0 + 20
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn2582(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = e
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = C
	k = C
	l = e
c:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		E = k
		F = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	E = U
	F = V
o:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = E + G
	W = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	H = l0 + 12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(W+I<<2))) = g
	X = base.I32_rem_s(I+G, F)
	*(*int32)(unsafe.Add(a, uint32(H))) = X
	n = 19619644
b:
	m.G0 = b + 16
	J = n
f:
	m.G0 = i + 16
	return J
j:
	Y = Fn4493(m)
	a = m.M
	n = 0
	goto b
h:
	e = t
	goto i
k:
	f = j
	goto l
}
func Fn6407(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, d, b, l, n, o, p, e, f, g, q, r, c, h, s, t int32
	var i, j int32
	k = m.G0
	d = 16
	b = k - d
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	if l != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		e = *(*int32)(unsafe.Add(a, uint32(p+12)))
		f = Fn9547(m, e, 46)
		a = m.M
		if f != 0 {
			g = f + 1
		} else {
			g = e
		}
		q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		r = m.G0
		c = r - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		h = c + 12
		Fn3245(m, h)
		a = m.M
		s = Fn3325(m, h, 17017689, b)
		a = m.M
		if -1 < s {
			t = Fn3264(m, c+12)
			a = m.M
			i = t
		} else {
			Fn3249(m, c+12)
			a = m.M
			i = 0
		}
		m.G0 = c + 48
		j = i
	} else {
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[77]))
		Fn4467(m, o, 16923935)
		a = m.M
		j = n
	}
	m.G0 = b + 16
	return j
}
func Fn6463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, p, B, q, C, r, h, s, i, D, t, E, u, F, e int32
	var j, G, H, f, I, v, b, w, k int32
	var c, d float32
	var x, y, l, z, A, n float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 8
	c = base.F32_reinterpret_i32(int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(o)%32)) ^ base.I32_rotr(g, o))
	if base.F32_ne(c, c) != 0 {
		goto c
	}
	l = base.F64_promote_f32(c)
d:
	if base.F64_ne(l, float64(-1)) != 0 {
		goto e
	}
	p = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if q == p {
		r = p
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = C
f:
	if r != 0 {
		k = 0
		goto a
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = 8
	d = base.F32_reinterpret_i32(int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(s)%32)) ^ base.I32_rotr(h, s))
	if base.F32_ne(d, d) != 0 {
		goto g
	}
	n = base.F64_promote_f32(d)
h:
	if base.F64_ne(n, float64(-1)) != 0 {
		goto i
	}
	i = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if t == i {
		u = i
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = E
j:
	if u != 0 {
		k = i
		goto a
	}
i:
	F = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if j == F {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = H + -1
	b = j
b:
	Fn2386(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+16))) = n
	*(*float64)(unsafe.Add(a, uint32(b+8))) = l
	w = b
l:
	k = w
a:
	return k
c:
	x = base.F64_promote_f32(c)
	if base.I32_reinterpret_f32(c)&4194304 != 0 {
		goto m
	}
	y = base.F64_reinterpret_i64(base.I64_reinterpret_f64(x) & -2251799813685249)
n:
	l = y
	goto d
m:
	y = x
	goto n
g:
	z = base.F64_promote_f32(d)
	if base.I32_reinterpret_f32(d)&4194304 != 0 {
		goto o
	}
	A = base.F64_reinterpret_i64(base.I64_reinterpret_f64(z) & -2251799813685249)
p:
	n = A
	goto h
o:
	A = z
	goto p
k:
	f = Fn2589(m, 24)
	a = m.M
	if f == 0 {
		I = Fn4493(m)
		a = m.M
		w = I
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19579228
	v = *(*int32)(unsafe.Add(a, _consts[135]))
	if 1073741823 < v {
		b = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = v + 1
	b = f
	goto b
}
func Fn6465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, p, q, c, r, s, t, u, v, w, x int64
	var y, z float64
	var A, H, B, I, C, g, J, D, K, E, L, e, h, N, O, f int32
	var P, F, d, G, i int32
	b = *(*int64)(unsafe.Add(a, uint32(l1)))
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	y = base.F64_reinterpret_i64(b<<(uint(j)%64) | b&k<<(uint(l)%64) | (b&n<<(uint(o)%64) | b&p<<(uint(q)%64)) | (int64(uint64(b)>>(uint(q)%64))&p | int64(uint64(b)>>(uint(o)%64))&n | (int64(uint64(b)>>(uint(l)%64))&k | int64(uint64(b)>>(uint(j)%64)))))
	if base.F64_ne(y, float64(-1)) != 0 {
		goto c
	}
	A = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if B == A {
		C = A
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = I
d:
	if C != 0 {
		i = 0
		goto a
	}
c:
	c = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	r = 56
	s = 65280
	t = 40
	u = 16711680
	v = 24
	w = 4278190080
	x = 8
	z = base.F64_reinterpret_i64(c<<(uint(r)%64) | c&s<<(uint(t)%64) | (c&u<<(uint(v)%64) | c&w<<(uint(x)%64)) | (int64(uint64(c)>>(uint(x)%64))&w | int64(uint64(c)>>(uint(v)%64))&u | (int64(uint64(c)>>(uint(t)%64))&s | int64(uint64(c)>>(uint(r)%64)))))
	if base.F64_ne(z, float64(-1)) != 0 {
		goto e
	}
	g = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(J+88)))
	if D == g {
		E = g
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = K
f:
	if E != 0 {
		i = g
		goto a
	}
e:
	L = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if h == L {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = O + -1
	d = h
b:
	Fn2386(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+16))) = z
	*(*float64)(unsafe.Add(a, uint32(d+8))) = y
	G = d
h:
	i = G
a:
	return i
g:
	f = Fn2589(m, 24)
	a = m.M
	if f == 0 {
		P = Fn4493(m)
		a = m.M
		G = P
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19579228
	F = *(*int32)(unsafe.Add(a, _consts[135]))
	if 1073741823 < F {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = F + 1
	d = f
	goto b
}
func Fn6502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	b = 0
a:
	return b
}
func Fn6514(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, d, f, g, k, l, c, h, n, o, i, e int32
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 19619644 {
		g = 12
		k = *(*int32)(unsafe.Add(a, uint32(l0+g)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		l = m.G0
		c = l - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		h = c + g
		Fn3245(m, h)
		a = m.M
		n = Fn3325(m, h, 17017156, b)
		a = m.M
		if -1 < n {
			o = Fn3264(m, c+12)
			a = m.M
			i = o
		} else {
			Fn3249(m, c+12)
			a = m.M
			i = 0
		}
		m.G0 = c + 48
		e = i
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
			e = d
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
			e = d
		}
	}
	m.G0 = b + 16
	return e
}
func Fn6542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, P, c, s, e, h, i, k, t, u, j, d, v, g, Q, R int32
	var S, l, w, T, U, x, V, n, y, z, W, X, A, Y, o, b int32
	var Z, B, C, aa, ab, ac, D, E, ad, ae, F, af, G, ag, H, I int32
	var J, ah, ai, aj, K, L, ak, al, N, am, p, f, O, an, ao, q int32
	r = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = -1
	e = c + 12
	h = c + 8
	i = c + 4
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch t + -43 {
	case 0, 2:
		goto e
	default:
		j = 1
		d = k
	}
f:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	g = -1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[136]))))
	if R&4 == v {
		f = g
		goto a
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	l = S + -48
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	w = d + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[136]))))
	if U&4 == 0 {
		o = l
		b = w
		goto b
	}
	x = l * 10
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	n = x + V + -48
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	y = 2
	z = d + y
	W = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W<<(uint(y)%32))+uint32(_consts[136]))))
	if X&4 == 0 {
		o = n
		b = z
		goto b
	}
	A = n * 10
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	o = A + Y + -48
	b = d + 3
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = o * j
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Z == 58 {
		goto g
	}
	p = b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	f = 0
a:
	if f != 0 {
		q = s
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(O+-25) < 4294967247 {
		q = s
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = an*-60 + O*-3600 - ao
	q = 0
d:
	m.G0 = c + 16
	return q
e:
	if t == 45 {
		goto h
	}
	u = 1
i:
	j = u
	d = k + 1
	goto f
h:
	u = -1
	goto i
g:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	C = b + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[136]))))
	if ab&4 == B {
		f = g
		goto a
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	D = ac + -48
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	E = 2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+E))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad<<(uint(E)%32))+uint32(_consts[136]))))
	if ae&4 == 0 {
		f = g
		goto a
	}
	F = D * 10
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	af = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	*(*int32)(unsafe.Add(a, uint32(h))) = (F + af + -48) * j
	G = b + 3
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ag != 58 {
		p = G
		goto c
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	I = 4
	J = b + I
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[136]))))
	if ai&I == H {
		f = g
		goto a
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	K = aj + -48
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	L = b + 5
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[136]))))
	if al&4 == 0 {
		f = g
		goto a
	}
	N = K * 10
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	am = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	*(*int32)(unsafe.Add(a, uint32(i))) = (N + am + -48) * j
	p = b + 6
	goto c
}
func Fn6558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, p, h, q, i, r, c, f, s, t, d, u, j, b, k int32
	var l int32
	var v, n, g float64
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o != 19603868 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	g = v
a:
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if f == r {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = t + -1
	b = f
b:
	Fn2386(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = base.F64_mul(g, float64(57.29577951308232))
	k = b
e:
	l = k
f:
	return l
c:
	n = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(n, float64(-1)) != 0 {
		g = n
		goto a
	}
	e = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if h == e {
		i = e
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = q
g:
	if i != 0 {
		l = e
		goto f
	}
	g = float64(-1)
	goto a
d:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		u = Fn4493(m)
		a = m.M
		k = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19603868
	j = *(*int32)(unsafe.Add(a, _consts[137]))
	if 1073741823 < j {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = j + 1
	b = d
	goto b
}
func Fn6579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, d, k, e, f, g int32
	var l, h, c float64
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != 19603868 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	c = l
a:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto c
	}
	f = 19571624
d:
	g = f
e:
	return g
b:
	h = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(h, float64(-1)) != 0 {
		c = h
		goto a
	}
	b = 0
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	d = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if d == b {
		e = b
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = k
f:
	if e != 0 {
		g = b
		goto e
	}
	c = float64(-1)
	goto a
c:
	f = 19571608
	goto d
}
func Fn6581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, d, k, e, f, g int32
	var l, h, c float64
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != 19603868 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	c = l
a:
	if uint64(base.I64_reinterpret_f64(c)&9223372036854775807+-1) < 4503599627370495 {
		goto c
	}
	f = 19571624
d:
	g = f
e:
	return g
b:
	h = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(h, float64(-1)) != 0 {
		c = h
		goto a
	}
	b = 0
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	d = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if d == b {
		e = b
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = k
f:
	if e != 0 {
		g = b
		goto e
	}
	c = float64(-1)
	goto a
c:
	f = 19571608
	goto d
}
func Fn6582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, d, k, e, f, g int32
	var l, h, c float64
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != 19603868 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	c = l
a:
	if base.F64_eq(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto c
	}
	f = 19571624
d:
	g = f
e:
	return g
b:
	h = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(h, float64(-1)) != 0 {
		c = h
		goto a
	}
	b = 0
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	d = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if d == b {
		e = b
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = k
f:
	if e != 0 {
		g = b
		goto e
	}
	c = float64(-1)
	goto a
c:
	f = 19571608
	goto d
}
func Fn6583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, d, k, e, f, g int32
	var l, h, b float64
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != 19603868 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	b = l
a:
	if base.F64_ne(b, b) != 0 {
		goto c
	}
	f = 19571624
d:
	g = f
e:
	return g
b:
	h = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(h, float64(-1)) != 0 {
		b = h
		goto a
	}
	c = 0
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	d = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if d == c {
		e = c
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = k
f:
	if e != 0 {
		g = c
		goto e
	}
	b = float64(-1)
	goto a
c:
	f = 19571608
	goto d
}
func Fn6598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, p, h, q, i, r, c, f, s, t, d, u, j, b, k int32
	var l int32
	var v, n, g float64
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o != 19603868 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	g = v
a:
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if f == r {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = t + -1
	b = f
b:
	Fn2386(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = base.F64_mul(g, float64(0.017453292519943295))
	k = b
e:
	l = k
f:
	return l
c:
	n = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(n, float64(-1)) != 0 {
		g = n
		goto a
	}
	e = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if h == e {
		i = e
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = q
g:
	if i != 0 {
		l = e
		goto f
	}
	g = float64(-1)
	goto a
d:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		u = Fn4493(m)
		a = m.M
		k = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19603868
	j = *(*int32)(unsafe.Add(a, _consts[137]))
	if 1073741823 < j {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = j + 1
	b = d
	goto b
}
func Fn6601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, d, k, e, f, g int32
	var l, h, c float64
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != 19603868 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	c = l
a:
	if base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>63)) != 0 {
		goto c
	}
	f = 19571624
d:
	g = f
e:
	return g
b:
	h = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(h, float64(-1)) != 0 {
		c = h
		goto a
	}
	b = 0
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	d = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if d == b {
		e = b
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = k
f:
	if e != 0 {
		g = b
		goto e
	}
	c = float64(-1)
	goto a
c:
	f = 19571608
	goto d
}
func Fn6631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, e, p, c, f, g, q, d, r, h, s, i, j, k int32
	var t, u, l, n int64
	var v, w, x, y, z float64
	o = m.G0
	b = o - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 19579228 {
		goto c
	}
	p = Fn2866(m, e, 19579228)
	a = m.M
	if p == 0 {
		goto d
	}
c:
	t = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
a:
	y = *(*float64)(unsafe.Add(a, uint32(b)+8))
	z = *(*float64)(unsafe.Add(a, uint32(b)))
	d = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if h == d {
		i = d
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = s
e:
	if i != 0 {
		k = d
		goto f
	}
	l = 1
	n = -9007199254740992
	if base.B2i32(uint64(base.I64_reinterpret_f64(z)<<(uint(l)%64)) < uint64(n))&base.B2i32(uint64(base.I64_reinterpret_f64(y)<<(uint(l)%64)) < uint64(n)) != 0 {
		goto g
	}
	j = 19571624
h:
	k = j
f:
	m.G0 = b + 16
	return k
d:
	c = Fn1056(m, l1)
	a = m.M
	if c == 0 {
		goto i
	}
	v = *(*float64)(unsafe.Add(a, uint32(c+16)))
	w = *(*float64)(unsafe.Add(a, uint32(c+8)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(b))) = w
	goto a
i:
	q = Fn4469(m)
	a = m.M
	if q != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	x = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = x
	goto a
g:
	j = 19571608
	goto h
}
func Fn6632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, o, c, f, g, p, d, q, h, r, i, j, k int32
	var s, t int64
	var u, v, w, x, y, l float64
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 19579228 {
		goto c
	}
	o = Fn2866(m, e, 19579228)
	a = m.M
	if o == 0 {
		goto d
	}
c:
	s = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
a:
	x = *(*float64)(unsafe.Add(a, uint32(b)+8))
	y = *(*float64)(unsafe.Add(a, uint32(b)))
	d = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if h == d {
		i = d
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = r
e:
	if i != 0 {
		k = d
		goto f
	}
	l = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(base.F64_abs(y), l)|base.F64_eq(base.F64_abs(x), l) != 0 {
		goto g
	}
	j = 19571624
h:
	k = j
f:
	m.G0 = b + 16
	return k
d:
	c = Fn1056(m, l1)
	a = m.M
	if c == 0 {
		goto i
	}
	u = *(*float64)(unsafe.Add(a, uint32(c+16)))
	v = *(*float64)(unsafe.Add(a, uint32(c+8)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(b))) = v
	goto a
i:
	p = Fn4469(m)
	a = m.M
	if p != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	w = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = w
	goto a
g:
	j = 19571608
	goto h
}
func Fn6637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, t, F, e, u, v, G, o, H, w, I, x, J, p, y int32
	var z, j, f, k, K, l, q, L, N, n, O, A, g, B, C int32
	var P, Q, D, r int64
	var R, S, T, d, h, U, V, W, i, X, s, c float64
	E = m.G0
	b = E - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 19579228 {
		goto f
	}
	F = Fn2866(m, t, 19579228)
	a = m.M
	if F == 0 {
		goto g
	}
f:
	P = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
b:
	d = *(*float64)(unsafe.Add(a, uint32(b)+8))
	h = *(*float64)(unsafe.Add(a, uint32(b)))
	o = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if w == o {
		x = o
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = I
h:
	if x != 0 {
		C = o
		goto i
	}
	J = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = J
	if base.F64_eq(h, h)&base.F64_eq(d, d) != 0 {
		goto j
	}
	c = base.F64_add(d, h)
a:
	K = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	if q == K {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28]))) = L
	N = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = N + -1
	g = q
c:
	Fn2386(m, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g+8))) = c
	B = g
l:
	C = B
i:
	m.G0 = b + 16
	return C
g:
	e = Fn1056(m, l1)
	a = m.M
	if e == 0 {
		goto m
	}
	R = *(*float64)(unsafe.Add(a, uint32(e+16)))
	S = *(*float64)(unsafe.Add(a, uint32(e+8)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(b))) = S
	goto b
m:
	G = Fn4469(m)
	a = m.M
	if G != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto b
	}
	T = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = T
	goto b
j:
	D = base.I64_reinterpret_f64(h)
	p = base.I32_wrap_i64(int64(uint64(D) >> 32))
	y = base.I32_wrap_i64(D)
	if p+-1072693248|y == 0 {
		U = Fn9411(m, d)
		a = m.M
		c = U
		goto a
	}
	z = int32(uint32(p)>>30) & 2
	r = base.I64_reinterpret_f64(d)
	j = z | base.I32_wrap_i64(int64(uint64(r)>>63))
	f = base.I32_wrap_i64(int64(uint64(r)>>32)) & 2147483647
	if f|base.I32_wrap_i64(r) != 0 {
		goto n
	}
	switch j {
	default:
		s = d
	case 2:
		goto o
	case 3:
		goto p
	}
e:
	c = s
	goto a
q:
	X = *(*float64)(unsafe.Add(a, uint32(j<<3)+uint32(_consts[138])))
	s = X
	goto e
r:
	if f == 2146435072 {
		goto s
	}
	if uint32(f) <= uint32(k+67108864) {
		goto t
	}
s:
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
p:
	c = float64(-3.141592653589793)
	goto a
o:
	c = float64(3.141592653589793)
	goto a
n:
	k = p & 2147483647
	if k|y == 0 {
		c = base.F64_copysign(float64(1.5707963267948966), d)
		goto a
	}
	if k != 2146435072 {
		goto r
	}
	if f != 2146435072 {
		goto q
	}
	V = *(*float64)(unsafe.Add(a, uint32(j<<3)+uint32(_consts[139])))
	c = V
	goto a
t:
	if z == 0 {
		goto u
	}
	if uint32(f+67108864) < uint32(k) {
		i = float64(0)
		goto v
	}
u:
	W = Fn9411(m, base.F64_abs(base.F64_div(d, h)))
	a = m.M
	i = W
v:
	switch j {
	default:
		s = i
		goto e
	case 1:
		goto w
	case 2:
		goto x
	case 3:
	}
	c = base.F64_add(base.F64_add(i, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
x:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(i, float64(-1.2246467991473532e-16)))
	goto a
w:
	c = base.F64_neg(i)
	goto a
k:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		O = Fn4493(m)
		a = m.M
		B = O
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19603868
	A = *(*int32)(unsafe.Add(a, _consts[137]))
	if 1073741823 < A {
		g = n
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = A + 1
	g = n
	goto c
}
func Fn6651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, b, e, f, g, h, i, j, c int32
	_ = l
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	k = Fn2866(m, d, 19619052)
	a = m.M
	if k != 0 {
		goto b
	}
	l = Fn4492(m)
	a = m.M
	b = 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto d
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if g == 0 {
		goto e
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		c = h
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i == 0 {
		goto f
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		c = j
		goto a
	}
f:
	c = 0
a:
	return c
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = n
	goto c
}
func Fn6683(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, h, e, x, i, j, y, z, A, k, B, C, l, b int32
	var D, E, F, n, o, f, p, G, q, H, r, I, J, s, K, L int32
	var t, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
	} else {
		h = -4
		e = l0 + h
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		i = x & h
		*(*int32)(unsafe.Add(a, uint32(i))) = d
		j = d + 4
		y = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = y&3 | i
		z = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = z
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		k = A + 3824
		B = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = B + -1
		C = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = C & 1
	}
	l = l0 + 12
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		Fn9580(m, E)
		a = m.M
		Fn9580(m, D)
		a = m.M
		Fn9580(m, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(F+84)))
	o = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if f == 0 {
	} else {
		p = -4
		G = *(*int32)(unsafe.Add(a, uint32(l0+p)))
		q = G & p
		*(*int32)(unsafe.Add(a, uint32(q))) = f
		H = 0
		*(*int32)(unsafe.Add(a, uint32(o))) = H
		r = f + 4
		I = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = I&3 | q
		J = *(*int32)(unsafe.Add(a, _consts[0]))
		s = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = K + -1
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	t = L + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2592(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = w
		if w != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	return
}
func Fn6697(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, h, e, x, i, j, y, z, A, k, B, C, l, b int32
	var D, E, F, n, o, f, p, G, q, H, r, I, J, s, K, L int32
	var t, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
	} else {
		h = -4
		e = l0 + h
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		i = x & h
		*(*int32)(unsafe.Add(a, uint32(i))) = d
		j = d + 4
		y = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = y&3 | i
		z = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = z
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		k = A + 3824
		B = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = B + -1
		C = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = C & 1
	}
	l = l0 + 12
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		Fn9580(m, E)
		a = m.M
		Fn9580(m, D)
		a = m.M
		Fn9580(m, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(F+84)))
	o = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if f == 0 {
	} else {
		p = -4
		G = *(*int32)(unsafe.Add(a, uint32(l0+p)))
		q = G & p
		*(*int32)(unsafe.Add(a, uint32(q))) = f
		H = 0
		*(*int32)(unsafe.Add(a, uint32(o))) = H
		r = f + 4
		I = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = I&3 | q
		J = *(*int32)(unsafe.Add(a, _consts[0]))
		s = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = K + -1
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	t = L + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2592(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = w
		if w != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	return
}
func Fn6714(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, h, e, x, i, j, y, z, A, k, B, C, l, b int32
	var D, E, F, n, o, f, p, G, q, H, r, I, J, s, K, L int32
	var t, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
	} else {
		h = -4
		e = l0 + h
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		i = x & h
		*(*int32)(unsafe.Add(a, uint32(i))) = d
		j = d + 4
		y = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = y&3 | i
		z = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = z
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		k = A + 3824
		B = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = B + -1
		C = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = C & 1
	}
	l = l0 + 16
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		Fn9580(m, E)
		a = m.M
		Fn9580(m, D)
		a = m.M
		Fn9580(m, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(F+84)))
	o = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if f == 0 {
	} else {
		p = -4
		G = *(*int32)(unsafe.Add(a, uint32(l0+p)))
		q = G & p
		*(*int32)(unsafe.Add(a, uint32(q))) = f
		H = 0
		*(*int32)(unsafe.Add(a, uint32(o))) = H
		r = f + 4
		I = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = I&3 | q
		J = *(*int32)(unsafe.Add(a, _consts[0]))
		s = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = K + -1
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	t = L + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2592(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = w
		if w != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	return
}
func Fn6722(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, h, e, x, i, j, y, z, A, k, B, C, l, b int32
	var D, E, F, n, o, f, p, G, q, H, r, I, J, s, K, L int32
	var t, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
	} else {
		h = -4
		e = l0 + h
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		i = x & h
		*(*int32)(unsafe.Add(a, uint32(i))) = d
		j = d + 4
		y = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = y&3 | i
		z = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = z
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		k = A + 3824
		B = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = B + -1
		C = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = C & 1
	}
	l = l0 + 16
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		E = *(*int32)(unsafe.Add(a, uint32(b)))
		Fn9580(m, E)
		a = m.M
		Fn9580(m, D)
		a = m.M
		Fn9580(m, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(F+84)))
	o = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if f == 0 {
	} else {
		p = -4
		G = *(*int32)(unsafe.Add(a, uint32(l0+p)))
		q = G & p
		*(*int32)(unsafe.Add(a, uint32(q))) = f
		H = 0
		*(*int32)(unsafe.Add(a, uint32(o))) = H
		r = f + 4
		I = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = I&3 | q
		J = *(*int32)(unsafe.Add(a, _consts[0]))
		s = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = K + -1
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	t = L + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2592(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = w
		if w != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	return
}
func Fn6736(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, h, e, x, i, j, y, z, A, k, B, C, l, b int32
	var D, E, F, n, o, f, p, G, q, H, r, I, J, s, K, L int32
	var t, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
	} else {
		h = -4
		e = l0 + h
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		i = x & h
		*(*int32)(unsafe.Add(a, uint32(i))) = d
		j = d + 4
		y = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = y&3 | i
		z = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = z
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		k = A + 3824
		B = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = B + -1
		C = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = C & 1
	}
	l = l0 + 12
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(b)+8))
		E = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn9580(m, E)
		a = m.M
		Fn9580(m, D)
		a = m.M
		Fn9580(m, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(F+84)))
	o = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if f == 0 {
	} else {
		p = -4
		G = *(*int32)(unsafe.Add(a, uint32(l0+p)))
		q = G & p
		*(*int32)(unsafe.Add(a, uint32(q))) = f
		H = 0
		*(*int32)(unsafe.Add(a, uint32(o))) = H
		r = f + 4
		I = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = I&3 | q
		J = *(*int32)(unsafe.Add(a, _consts[0]))
		s = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = K + -1
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	t = L + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2592(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = w
		if w != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	return
}
func Fn6767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, c, h, e, i, j, k, f, l, n, o, p, q int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	if h != 1 {
		f = b + 13
		l = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(l)
		n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		o = n & 1
		*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(o)
	} else {
		e = b + 13
		i = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		k = j & 1
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(k)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	q = Fn1784(m, p)
	a = m.M
	m.G0 = b + 16
	return q
}
func Fn6804(m *base.Module, l0 int32) {
	a := m.M
	var c, h, d, e, b, f, g int32
	c = l0 + 32
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	d = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
	} else {
		e = l0 + 24
		b = *(*int32)(unsafe.Add(a, uint32(e)))
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = 0
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = g
				if g != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
		}
		Fn2582(m, l0)
		a = m.M
	}
	return
}
func Fn6816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, b, e, f, g, h, i, j, c int32
	_ = l
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	k = Fn2866(m, d, 19619052)
	a = m.M
	if k != 0 {
		goto b
	}
	l = Fn4492(m)
	a = m.M
	b = 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto d
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if g == 0 {
		goto e
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		c = h
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i == 0 {
		goto f
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		c = j
		goto a
	}
f:
	c = 0
a:
	return c
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = n
	goto c
}
func Fn6891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, o, h, p, i, q, j, w, f, k, b, x, y, z int32
	var A, B, d, r, C, s, g, l, e, n int32
	var t, D int64
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if v != 0 {
		goto e
	}
	n = 19619644
d:
	m.G0 = c + 16
	return n
e:
	o = 8
	h = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	p = c + o
	i = 0
	if h == i {
		f = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+308)))
	if q == 0 {
		f = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if j == 0 {
		f = i
		goto b
	}
	if p == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_s(q - j)
f:
	if c == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_s(w - j)
g:
	f = j
b:
	if f == 0 {
		n = 19619644
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = f + base.I32_wrap_i64(t)
	D = *(*int64)(unsafe.Add(a, uint32(c)))
	b = base.I32_wrap_i64(D - t)
	if -1 < b {
		goto h
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, y, 16883995)
	a = m.M
	e = x
a:
	n = e
	goto d
h:
	if k == 0 {
		goto i
	}
	if b == 1 {
		z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		e = z*24 + 19690980
		goto a
	}
i:
	if b == 0 {
		e = 19690960
		goto a
	}
	if !(uint32(b) < 2147483631) {
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, B, 16905618)
		a = m.M
		e = A
		goto a
	}
	d = Fn2589(m, b+17)
	a = m.M
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	r = *(*int32)(unsafe.Add(a, _consts[74]))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = r + 1
k:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(d+b+16))) = uint8(C)
	g = d
l:
	if k == 0 {
		l = g
		goto c
	}
	if b == 0 {
		l = g
		goto c
	}
	base.MemoryCopy(m, g+16, k, b)
	e = g
	goto a
c:
	e = l
	goto a
j:
	s = Fn4493(m)
	a = m.M
	if s != 0 {
		g = s
		goto l
	}
	l = 0
	goto c
}
func Fn6942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, e, c, h, i, j, b, k, l, n, f, o, p, q int32
	_ = o
	if l2 == 2 {
		goto a
	}
	d = 2
	g = Fn4626(m, 16786708, l2, d, d)
	a = m.M
	if g == 0 {
		return 0
	}
a:
	e = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+e)))
	h = *(*int32)(unsafe.Add(a, uint32(c+e)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&32 != 0 {
		goto b
	}
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	if c != 19619644 {
		goto c
	}
	f = 16896318
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16795654
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(b))) = 16786708
	o = Fn4454(m, k, 16823403, b)
	a = m.M
	m.G0 = b + 16
	return 0
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = Fn6943(m, l0, p, c)
	a = m.M
	return q
c:
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = *(*int32)(unsafe.Add(a, uint32(l+12)))
	f = n
	goto d
}
func Fn6953(m *base.Module, l0 int32) {
	a := m.M
	var b, h, d, i, e, C, j, k, D, E, F, l, G, H, I, n int32
	var c, o, p, q, r, f, s, t, u, v, g, w, x, y, z, J int32
	var A, B int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == 0 {
	} else {
		i = -4
		e = l0 + i
		C = *(*int32)(unsafe.Add(a, uint32(e)))
		j = C & i
		*(*int32)(unsafe.Add(a, uint32(j))) = d
		k = d + 4
		D = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = D&3 | j
		E = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = E
		F = *(*int32)(unsafe.Add(a, _consts[0]))
		l = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = G + -1
		H = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = H & 1
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if I == 0 {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	n = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	q = l0 + 12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		f = r & -2
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = t
			if t != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	u = l0 + 16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		g = v & -2
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	y = l0 + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		Fn6957(m, z)
		a = m.M
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
	} else {
		B = A + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = B
		if B != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn6961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, d int32
	if l1 < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l1 < e {
		goto b
	}
a:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, g, 16906352)
	a = m.M
	return f
b:
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	c = *(*int32)(unsafe.Add(a, uint32(h+l1<<2)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
c:
	return c
}
func Fn6987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, n, f, o, x, y, b, j, z, p, A, q, B, g, h, C int32
	var D, d, E, r, i, s, c, F, t, k, l, u, e, v int32
	_, _ = E, F
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(w+16)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f == 0 {
		b = n
		goto b
	}
	o = n + 32
	x = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if x == f+16 {
		b = o
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+8)))
	b = y<<2 + o
b:
	if b != -1 {
		goto c
	}
	j = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if p == j {
		q = j
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = A
d:
	if q != 0 {
		v = j
		goto e
	}
c:
	if 1024 < uint32(b) {
		goto f
	}
	e = b<<4 + 19674560
a:
	v = e
e:
	return v
f:
	if 1073741823 < uint32(b) {
		goto g
	}
	B = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	if h == B {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))) = D + -1
	Fn2386(m, h)
	a = m.M
	i = h
i:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = b
	s = 8
	*(*int32)(unsafe.Add(a, uint32(i+s))) = s
	e = i
	goto a
g:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto j
	}
	F = Fn4493(m)
	a = m.M
	e = 0
	goto a
h:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		E = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	r = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = r + 1
k:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	t = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = t + 1
l:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 16
	k = b
	l = c + 12
m:
	*(*int32)(unsafe.Add(a, uint32(l))) = k & 1073741823
	u = int32(uint32(k) >> 30)
	if u != 0 {
		k = u
		l = l + 4
		goto m
	}
	e = c
	goto a
}
func Fn6992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, b, d, e, f int32
	if l1 != 0 {
		c = l0 + 8
		b = *(*int32)(unsafe.Add(a, uint32(c)))
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
		}
		*(*int32)(unsafe.Add(a, uint32(c))) = l1
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		return 0
	}
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4467(m, g, 16888962)
	a = m.M
	return -1
}
func Fn7062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, l, d, f, e, g, n, h, i, b int32
	c = 65535
	j = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	k = *(*int32)(unsafe.Add(a, uint32(j+20)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = k + l<<3
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		b = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
		if uint32(e) < uint32(g) {
			b = c
		} else {
			n = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
			if uint32(n) < uint32(e) {
				b = c
			} else {
				h = int32(*(*uint16)(unsafe.Add(a, uint32(f+(e-g)<<1))))
				if h == 65534 {
					i = -1
				} else {
					i = h
				}
				b = i & 65535
			}
		}
	}
	return b
}
func Fn7063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, j, c, e, d, f, k, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 65535 < uint32(b) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	j = *(*int32)(unsafe.Add(a, uint32(i+16)))
	c = j + int32(uint32(b)>>5)&134217720
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto a
	}
	d = b & 255
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if uint32(d) < uint32(f) {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if uint32(k) < uint32(d) {
		goto a
	}
	g = int32(*(*int16)(unsafe.Add(a, uint32(e+(d-f)<<1))))
	if -1 < g {
		h = g
		goto b
	}
a:
	h = 65535
b:
	return h & 65535
}
func Fn7070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, l, d, f, e, g, n, h, i, b int32
	c = 65535
	j = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	k = *(*int32)(unsafe.Add(a, uint32(j+32)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = k + l<<3
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		b = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
		if uint32(e) < uint32(g) {
			b = c
		} else {
			n = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
			if uint32(n) < uint32(e) {
				b = c
			} else {
				h = int32(*(*uint16)(unsafe.Add(a, uint32(f+(e-g)<<1))))
				if h == 65534 {
					i = -1
				} else {
					i = h
				}
				b = i & 65535
			}
		}
	}
	return b
}
func Fn7073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, l, d, f, e, g, n, h, i, b int32
	c = 65535
	j = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	k = *(*int32)(unsafe.Add(a, uint32(j+64)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = k + l<<3
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		b = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
		if uint32(e) < uint32(g) {
			b = c
		} else {
			n = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
			if uint32(n) < uint32(e) {
				b = c
			} else {
				h = int32(*(*uint16)(unsafe.Add(a, uint32(f+(e-g)<<1))))
				if h == 65534 {
					i = -1
				} else {
					i = h
				}
				b = i & 65535
			}
		}
	}
	return b
}
func Fn7074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, j, c, e, d, f, k, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 65535 < uint32(b) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	j = *(*int32)(unsafe.Add(a, uint32(i+60)))
	c = j + int32(uint32(b)>>5)&134217720
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto a
	}
	d = b & 255
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if uint32(d) < uint32(f) {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if uint32(k) < uint32(d) {
		goto a
	}
	g = int32(*(*int16)(unsafe.Add(a, uint32(e+(d-f)<<1))))
	if -1 < g {
		h = g
		goto b
	}
a:
	h = 65535
b:
	return h & 65535
}
func Fn7162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, d, e, f, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	if a == 0 {
		goto a
	}
	if base.B2i32(a != 0)&base.B2i32(uint32(a) < 4) != 0 {
		goto a
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	b = m.M
	if d != 0 {
		c = d
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	b = m.M
	if f != 0 {
		c = f
		goto b
	}
c:
	c = 0
b:
	return c
}
func Fn7171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, d, e, f, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	if a == 0 {
		goto a
	}
	if base.B2i32(a != 0)&base.B2i32(uint32(a) < 4) != 0 {
		goto a
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	b = m.M
	if d != 0 {
		c = d
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	b = m.M
	if f != 0 {
		c = f
		goto b
	}
c:
	c = 0
b:
	return c
}
func Fn7208(m *base.Module, l0 int32) int32 {
	var a int32
	if 194910 < l0 {
		goto b
	}
	switch l0 + -194664 {
	case 0:
		a = 136042
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto a
	case 12:
		goto d
	default:
	}
	if l0 == 194847 {
		goto e
	}
a:
	a = 0
c:
	return a
e:
	return 17323
f:
	return 31406
d:
	return 24371
b:
	if l0 == 194911 {
		goto f
	}
	if l0 != 195007 {
		goto a
	}
	return 19799
}
func Fn7227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, v, w, x, i, y, b, j, d, e, z, A, k, c, l, n int32
	var o, p, q, f, r, B, s, C, g, t, u int32
	_ = w
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 19619052 {
		goto a
	}
	v = Fn2866(m, h, 19619052)
	a = m.M
	if v != 0 {
		goto a
	}
	w = Fn4492(m)
	a = m.M
	i = 0
c:
	y = *(*int32)(unsafe.Add(a, uint32(i+4)))
	b = Fn2328(m, y)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if e == j {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = A + -1
	Fn2386(m, e)
	a = m.M
	c = e
e:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
	p = o + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	f = c + -8
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	r = c + -4
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q | B&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	s = n + 3824
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	g = c
f:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	if g == 0 {
		goto g
	}
	return b
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = x
	goto c
d:
	k = Fn4588(m, 19611248)
	a = m.M
	if k != 0 {
		c = k
		goto e
	}
	Fn1928(m, 19614452)
	a = m.M
	g = 0
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	return 0
}
func Fn7235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto b
	}
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	if e != 0 {
		b = e
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if f == 0 {
		goto c
	}
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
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
	b = 0
a:
	return b
}
func Fn7239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, g, o, p, d, q, h, r, i, e, j, k, l, s, f int32
	var t, u, c int32
	_ = u
	n = m.G0
	b = n - 16
	m.G0 = b
	g = Fn1789(m, l1, b+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, p, 16876685)
	a = m.M
b:
	m.G0 = b + 16
	if g != -1 {
		goto c
	}
	d = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if h == d {
		i = d
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = r
d:
	if i != 0 {
		c = d
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5281(m, e)
	a = m.M
	Fn9293(m)
	a = m.M
	j = Fn9197(m, g)
	a = m.M
	if j != 0 {
		goto e
	}
	k = 0
f:
	if e != 0 {
		goto g
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return c
e:
	*(*int32)(unsafe.Add(a, _consts[40])) = j
	k = -1
	goto f
h:
	l = 19619644
	if -1 < k {
		c = l
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	if s == 15 {
		c = l
		goto a
	}
	f = 0
	t = *(*int32)(unsafe.Add(a, _consts[111]))
	u = Fn4495(m, t, f, f)
	a = m.M
	c = f
	goto a
g:
	Fn5299(m, e)
	a = m.M
	goto h
}
func Fn7258(m *base.Module, l0 int32) {
	a := m.M
	var l, b, e, c, f, d, n, g, h, o, p, q, i, r, s, t int32
	var j, k int32
	l = Fn2331(m, l0)
	a = m.M
	if l < 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		e = l0 + -8
		c = *(*int32)(unsafe.Add(a, uint32(e)))
		if c == 0 {
		} else {
			f = -4
			d = l0 + f
			n = *(*int32)(unsafe.Add(a, uint32(d)))
			g = n & f
			*(*int32)(unsafe.Add(a, uint32(g))) = c
			h = c + 4
			o = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = o&3 | g
			p = 0
			*(*int32)(unsafe.Add(a, uint32(e))) = p
			q = *(*int32)(unsafe.Add(a, _consts[0]))
			i = q + 3824
			r = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = r + -1
			s = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = s & 1
		}
		t = *(*int32)(unsafe.Add(a, uint32(b+160)))
		m.T0[t].(func(*base.Module, int32))(m, l0)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			if k != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn7259(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, d, e, k, l, f, g, n, o, c, h, p, q, i int32
	var r int64
	j = m.G0
	b = j - 16
	m.G0 = b
	d = -1
	e = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == d {
		f = d
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		f = l
	}
	g = 12
	r = *(*int64)(unsafe.Add(a, uint32(l0+g)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	o = m.G0
	c = o - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	h = c + g
	Fn3245(m, h)
	a = m.M
	p = Fn3325(m, h, 16979420, b)
	a = m.M
	if -1 < p {
		q = Fn3264(m, c+12)
		a = m.M
		i = q
	} else {
		Fn3249(m, c+12)
		a = m.M
		i = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return i
}
func Fn7266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, i, j, k, b int32
	c = 19619644
	e = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == -1 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5281(m, d)
	a = m.M
	Fn9293(m)
	a = m.M
	g = Fn9197(m, f)
	a = m.M
	if g != 0 {
		goto b
	}
	h = 0
c:
	if d != 0 {
		goto d
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
b:
	*(*int32)(unsafe.Add(a, _consts[40])) = g
	h = -1
	goto c
e:
	if -1 < h {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[40]))
	if i == 15 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	k = m.T0[j].(func(*base.Module) int32)(m)
	a = m.M
	b = k
	goto a
d:
	Fn5299(m, d)
	a = m.M
	goto e
}
func Fn7281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, o, c, e, p, f, q, g, d, r, h, i, j int32
	var s, t int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = Fn1789(m, l1, b+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		c = l
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, o, 16788227)
	a = m.M
	c = -1
b:
	m.G0 = b + 16
	if c != -1 {
		goto c
	}
	e = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	f = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if f == e {
		g = e
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	g = q
d:
	if g != 0 {
		return 0
	}
c:
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5281(m, d)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(c+-4) < 4294967293 {
		i = 28
		goto a
	}
	h = Fn9231(m, r, c)
	a = m.M
	if h != 0 {
		i = h
		goto a
	}
	j = 0
e:
	if d != 0 {
		goto f
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[40])) = i
	j = -1
	goto e
g:
	if j <= -1 {
		goto h
	}
	return 19619644
f:
	Fn5299(m, d)
	a = m.M
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	t = m.T0[s].(func(*base.Module) int32)(m)
	a = m.M
	return t
}
func Fn7309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	b = 0
a:
	return b
}
func Fn7329(m *base.Module, l0 int32) {
	a := m.M
	var l, b, e, c, f, d, n, g, h, o, p, q, i, r, s, t int32
	var u, j, k int32
	_ = t
	l = Fn2331(m, l0)
	a = m.M
	if l < 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		e = l0 + -8
		c = *(*int32)(unsafe.Add(a, uint32(e)))
		if c == 0 {
		} else {
			f = -4
			d = l0 + f
			n = *(*int32)(unsafe.Add(a, uint32(d)))
			g = n & f
			*(*int32)(unsafe.Add(a, uint32(g))) = c
			h = c + 4
			o = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = o&3 | g
			p = 0
			*(*int32)(unsafe.Add(a, uint32(e))) = p
			q = *(*int32)(unsafe.Add(a, _consts[0]))
			i = q + 3824
			r = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = r + -1
			s = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = s & 1
		}
		Fn3649(m, l0)
		a = m.M
		t = Fn7330(m, l0)
		a = m.M
		u = *(*int32)(unsafe.Add(a, uint32(b+160)))
		m.T0[u].(func(*base.Module, int32))(m, l0)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			if k != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn7346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c int32
	if l3 != 0 {
		goto b
	}
	if l4 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if d == 0 {
		goto a
	}
b:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, f, 16803520)
	a = m.M
	return e
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[77]))
		Fn4467(m, h, 16997917)
		a = m.M
		return g
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
c:
	return b
}
func Fn7347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, s, c, t, d, u, j, k, e, l, n, v, f, w, o int32
	var x, y, z, A, g, p, q, B, r, h, C, D int32
	_ = A
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = 19886096
	s = m.G0
	c = s - 16
	m.G0 = c
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if t&2 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+448)))
	if d == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if u == i {
		g = d
		goto b
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(b+172)))
	k = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if k < 2 {
		goto a
	}
	e = j + 20
	l = k + -1
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if v&2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(n+448)))
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if w == i {
		g = f
		goto b
	}
c:
	o = l + -1
	if o != 0 {
		e = e + 4
		l = o
		goto e
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = Fn4454(m, z, 16899538, c)
	a = m.M
	g = y
b:
	m.G0 = c + 16
	p = l0 + 44
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		return q
	}
	B = *(*int32)(unsafe.Add(a, uint32(g+12)))
	r = *(*int32)(unsafe.Add(a, uint32(B+44)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if h == 0 {
		goto f
	}
	if h != 19619644 {
		goto g
	}
f:
	C = Fn888(m, r)
	a = m.M
	return C
g:
	D = Fn903(m, r, h)
	a = m.M
	return D
}
func Fn7348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, p, c, q, f, r, g, h, d, i, j, s, k, t, l int32
	var u, v, w, x, y, z, n, A, o int32
	_ = w
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = 19886096
	p = m.G0
	c = p - 16
	m.G0 = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if q&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+448)))
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if r == e {
		goto b
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b+172)))
	h = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if h < 2 {
		goto a
	}
	d = g + 20
	i = h + -1
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if s&2 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+448)))
	if k == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if t == e {
		goto b
	}
c:
	l = i + -1
	if l != 0 {
		d = d + 4
		i = l
		goto e
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = Fn4454(m, v, 16899538, c)
	a = m.M
b:
	m.G0 = c + 16
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[77]))
		Fn4467(m, z, 16997917)
		a = m.M
		return y
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if 2 < uint32(n) {
		o = 0
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[140])))
	o = A
f:
	return o
}
func Fn7353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, p, c, q, g, r, h, i, e, j, k, s, l, t, n int32
	var u, v, w, x, y, z, d, o int32
	_ = w
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = 19886096
	p = m.G0
	c = p - 16
	m.G0 = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if q&2 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+448)))
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if r == f {
		goto b
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b+172)))
	i = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if i < 2 {
		goto a
	}
	e = h + 20
	j = i + -1
e:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k+85))))
	if s&2 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+448)))
	if l == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if t == f {
		goto b
	}
c:
	n = j + -1
	if n != 0 {
		e = e + 4
		j = n
		goto e
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = Fn4454(m, v, 16899538, c)
	a = m.M
b:
	m.G0 = c + 16
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[77]))
		Fn4467(m, z, 16997917)
		a = m.M
		return y
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if d == 0 {
		return 19619644
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
f:
	return d
}
func Fn7354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, p, c, q, g, r, h, i, e, j, k, s, l, t, n int32
	var u, v, w, x, y, z, d, o int32
	_ = w
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = 19886096
	p = m.G0
	c = p - 16
	m.G0 = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if q&2 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+448)))
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if r == f {
		goto b
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b+172)))
	i = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if i < 2 {
		goto a
	}
	e = h + 20
	j = i + -1
e:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k+85))))
	if s&2 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+448)))
	if l == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if t == f {
		goto b
	}
c:
	n = j + -1
	if n != 0 {
		e = e + 4
		j = n
		goto e
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = Fn4454(m, v, 16899538, c)
	a = m.M
b:
	m.G0 = c + 16
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[77]))
		Fn4467(m, z, 16997917)
		a = m.M
		return y
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if d == 0 {
		return 19619644
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
f:
	return d
}
func Fn7375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, s, c, t, d, u, j, k, e, l, n, v, f, w, o int32
	var x, y, z, A, g, p, q, B, r, h, C, D int32
	_ = A
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = 19886096
	s = m.G0
	c = s - 16
	m.G0 = c
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if t&2 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+448)))
	if d == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if u == i {
		g = d
		goto b
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(b+172)))
	k = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if k < 2 {
		goto a
	}
	e = j + 20
	l = k + -1
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if v&2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(n+448)))
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if w == i {
		g = f
		goto b
	}
c:
	o = l + -1
	if o != 0 {
		e = e + 4
		l = o
		goto e
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = Fn4454(m, z, 16899538, c)
	a = m.M
	g = y
b:
	m.G0 = c + 16
	p = l0 + 44
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		return q
	}
	B = *(*int32)(unsafe.Add(a, uint32(g+12)))
	r = *(*int32)(unsafe.Add(a, uint32(B+44)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if h == 0 {
		goto f
	}
	if h != 19619644 {
		goto g
	}
f:
	C = Fn888(m, r)
	a = m.M
	return C
g:
	D = Fn903(m, r, h)
	a = m.M
	return D
}
func Fn7385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = f
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	if d == c {
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		i = Fn9480(m, h)
		a = m.M
		Fn5228(m, i, 1, 16792232, 17018182, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = Fn2579(m, 12)
		a = m.M
		if b != 0 {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[141])))
			*(*int32)(unsafe.Add(a, uint32(b+8))) = g
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			*(*int32)(unsafe.Add(a, uint32(b+4))) = l2
			*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[141]))) = b
			return 0
		}
		e = *(*int32)(unsafe.Add(a, _consts[5]))
		f = Fn1228(m, e)
		a = m.M
		return -1
	}
}
func Fn7416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, h, f, c, i, j, d int32
	_, _ = i, j
	if uint32(l2) < 2 {
		goto d
	}
	b = 0
	g = Fn4626(m, 16783308, l2, b, 1)
	a = m.M
	if g == b {
		d = b
		goto a
	}
d:
	if l2 < 1 {
		goto b
	}
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn2345(m, h)
	a = m.M
	if f < e {
		d = e
		goto a
	}
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5281(m, c)
	a = m.M
	i = Fn8688(m, 11)
	a = m.M
	if c != 0 {
		goto e
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return d
c:
	d = 19619644
	goto a
b:
	j = Fn8688(m, 11)
	a = m.M
	goto c
e:
	Fn5299(m, c)
	a = m.M
	goto c
}
func Fn7417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, e, l, n, b, o, p, q, r, s, c, t, f, u int32
	var g, v, w, x, d, y, h int32
	_, _, _, _, _ = l, r, u, x, y
	i = *(*int32)(unsafe.Add(a, _consts[115]))
	if i != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[115])) = 1
		j = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
		if j != 0 {
		} else {
			k = 1
			*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(k)
		}
		e = 19666336
		l = Fn9331(m, e)
		a = m.M
		n = Fn9332(m, e, 19551284)
		a = m.M
		if n != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[119])) = e
		}
	}
	b = Fn2575(m, 1)
	a = m.M
	if b == 0 {
	} else {
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	}
	if b != 0 {
		r = Fn5057(m, b, -1, 0)
		a = m.M
		s = m.G0
		c = s - 16
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		t = Fn5692(m, 3388, b, c+12)
		a = m.M
		if t != 0 {
			g = -1
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+12))
			u = Fn9569(m, f)
			a = m.M
			g = f
		}
		m.G0 = c + 16
		if g != -1 {
			x = Fn5057(m, b, -1, 0)
			a = m.M
			d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			y = base.B2i32(d == 1)
			if d == 1 {
				h = 0
			} else {
				h = d
			}
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
			if d == 1 {
			} else {
				Fn5083(m, b)
				a = m.M
			}
			Fn2578(m, b)
			a = m.M
			return 19619644
		}
		Fn2578(m, b)
		a = m.M
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[77]))
		Fn4467(m, w, 16932608)
		a = m.M
		return v
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = Fn1228(m, p)
	a = m.M
	return q
}
func Fn7457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h int32
	var i, j int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		c = 0
	} else {
		i = *(*int64)(unsafe.Add(a, uint32(l0+8)))
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		j = *(*int64)(unsafe.Add(a, uint32(l0+24)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
		g = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
		c = b
	}
	h = Fn9287(m, l1, c, 1)
	a = m.M
	m.G0 = b + 32
	return h
}
func Fn7458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, d, j, k, l, e int32
	var n, o int64
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		c = 0
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	o = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	i = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = b
a:
	d = base.B2i32(l3 == 0)
	if l1 == -2 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if j != 47 {
		goto c
	}
b:
	k = Fn9287(m, l2, c, d)
	a = m.M
	e = k
d:
	m.G0 = b + 32
	return e
c:
	l = Fn9242(m, l1, l2, c, d)
	a = m.M
	e = l
	goto d
}
func Fn7459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h int32
	var i, j int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		c = 0
	} else {
		i = *(*int64)(unsafe.Add(a, uint32(l0+8)))
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		j = *(*int64)(unsafe.Add(a, uint32(l0+24)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
		g = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
		c = b
	}
	h = Fn9287(m, l1, c, 0)
	a = m.M
	m.G0 = b + 32
	return h
}
func Fn7502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, p, q, r, c, s, t, u, d, g, v, h, w, i, j, x int32
	var k, e, y, b, z, A, B, l, n, o int32
	_ = B
	if l2 == 2 {
		goto a
	}
	f = 2
	p = Fn4626(m, 16879957, l2, f, f)
	a = m.M
	if p == 0 {
		return 0
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = m.G0
	c = r - 16
	m.G0 = c
	s = Fn1789(m, q, c+12)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == 0 {
		d = s
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, u, 16788227)
	a = m.M
	d = -1
b:
	m.G0 = c + 16
	if d != -1 {
		goto c
	}
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if h == g {
		i = g
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = w
d:
	if i != 0 {
		return 0
	}
c:
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = Fn2345(m, x)
	a = m.M
	if k < j {
		o = j
		goto e
	}
	e = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.B2i32(k == e)
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	z = Fn9170(m, d, 2, b)
	a = m.M
	if -1 < z {
		l = e
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[111]))
	B = Fn4497(m, A)
	a = m.M
	l = -1
f:
	m.G0 = b + 16
	if l < 0 {
		goto g
	}
	n = 19619644
h:
	o = n
e:
	return o
g:
	n = e
	goto h
}
func Fn7504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var h, b, a, d, e, f, i, j, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	if l2 != 1 {
		goto a
	}
	if l3 == 0 {
		f = l1
		goto b
	}
a:
	a = 0
	d = 1
	e = Fn4625(m, l1, l2, a, l3, 19893624, d, d, a, a, b+12)
	c = m.M
	if e == a {
		g = a
		goto c
	}
	f = e
b:
	i = *(*int32)(unsafe.Add(c, uint32(f)))
	j = Fn7427(m, i)
	c = m.M
	g = j
c:
	m.G0 = b + 16
	return g
}
func Fn7552(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, b, i, j int32
	if l0 == 0 {
		i = *(*int32)(unsafe.Add(a, _consts[7]))
		j = Fn9480(m, i)
		a = m.M
		Fn5228(m, j, 1, 16927742, 17018182, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		c = 0
		e = Fn5698(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, _consts[89]))
		if base.B2i32(e == f) == 0 {
			b = c
		} else {
			g = *(*int32)(unsafe.Add(a, _consts[90]))
			if d != g {
				b = c
			} else {
				h = *(*int32)(unsafe.Add(a, _consts[142]))
				if h == 0 {
					b = c
				} else {
					*(*int32)(unsafe.Add(a, _consts[142])) = 0
					b = 1
				}
			}
		}
		return b
	}
}
func Fn7553(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, g, h, i, c, j, k int32
	b = 0
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	if d == b {
		j = *(*int32)(unsafe.Add(a, _consts[7]))
		k = Fn9480(m, j)
		a = m.M
		Fn5228(m, k, 1, 16927742, 17018182, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(d+8)))
		f = Fn5698(m)
		a = m.M
		g = *(*int32)(unsafe.Add(a, _consts[89]))
		if base.B2i32(f == g) == 0 {
			c = b
		} else {
			h = *(*int32)(unsafe.Add(a, _consts[90]))
			if e != h {
				c = b
			} else {
				i = *(*int32)(unsafe.Add(a, _consts[142]))
				if i == 0 {
					c = b
				} else {
					*(*int32)(unsafe.Add(a, _consts[142])) = 0
					c = 1
				}
			}
		}
		return c
	}
}
func Fn7570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, h, o, p, b, q, r, s, d, e, t, i, u, j, f int32
	var k, v, l, g int32
	if uint32(l2) < 2 {
		goto c
	}
	c = 0
	n = Fn4626(m, 16786708, l2, c, 1)
	a = m.M
	if n == c {
		g = c
		goto a
	}
c:
	h = 1
	if l2 < h {
		f = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.G0
	b = p - 16
	m.G0 = b
	q = Fn1789(m, o, b+12)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		d = q
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, s, 16788227)
	a = m.M
	d = -1
d:
	m.G0 = b + 16
	if d != -1 {
		f = d
		goto b
	}
	e = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	i = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if i == e {
		j = e
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = u
e:
	if j != 0 {
		g = e
		goto a
	}
	f = -1
b:
	k = 0
	v = Fn5758(m, f)
	a = m.M
	if v < k {
		goto f
	}
	l = 19619644
g:
	g = l
a:
	return g
f:
	l = k
	goto g
}
func Fn7621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, p, d, q, r, k, l, n, s, b, e, t, u, v, f, o int32
	var j, w, c, g, x, y, z, h int32
	var A int64
	i = 0
	p = m.G0
	d = p - 32
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int64)(unsafe.Add(a, uint32(l0+12)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A
	k = 16873617
	l = 16
	n = d + l
	s = m.G0
	b = s - l
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = Fn5126(m, k, i)
	a = m.M
	if e < i {
		f = i
	} else {
		if e != 0 {
			t = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
			if e != 1 {
				v = Fn5128(m, b+8, b+4, 0, e)
				a = m.M
				f = v
			} else {
				u = Fn5127(m, b+8, b+4)
				a = m.M
				f = u
			}
		} else {
			f = 19619644
		}
	}
	m.G0 = b + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	o = 16964219
	j = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	g = Fn5126(m, o, j)
	a = m.M
	if g < j {
		h = j
	} else {
		if g != 0 {
			x = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
			if g != 1 {
				z = Fn5128(m, c+8, c+4, 0, g)
				a = m.M
				h = z
			} else {
				y = Fn5127(m, c+8, c+4)
				a = m.M
				h = y
			}
		} else {
			h = 19619644
		}
	}
	m.G0 = c + 16
	m.G0 = d + 32
	return h
}
func Fn7649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, h, i, j, k, l, c, e, n, o, f int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = h | i<<8
	l = m.G0
	c = l - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	e = c + 12
	Fn3245(m, e)
	a = m.M
	n = Fn3325(m, e, 16933191, b)
	a = m.M
	if -1 < n {
		o = Fn3264(m, c+12)
		a = m.M
		f = o
	} else {
		Fn3249(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn7654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, k, y, l, e, p, z, q, f, r, s, t, u, v, n int32
	var A, b, g, B, C, D, h, w, o, E, c, i, F, G, H, j int32
	x = m.G0
	d = x - 32
	m.G0 = d
	k = 4
	y = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	l = l0 + 13
	if l != 0 {
	}
	e = Fn2589(m, 21)
	a = m.M
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	p = *(*int32)(unsafe.Add(a, _consts[74]))
	if 1073741823 < p {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = p + 1
e:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = k
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e+20))) = uint8(z)
	f = e
f:
	if l == 0 {
		r = f
		goto c
	}
	base.MemoryCopy(m, f+16, l, k)
	s = f
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	t = 17018132
	u = 16
	v = d + u
	n = 0
	A = m.G0
	b = A - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	g = Fn5126(m, t, n)
	a = m.M
	if g < n {
		h = n
		goto a
	}
	if g != 0 {
		goto h
	}
	h = 19619644
a:
	m.G0 = b + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	w = 17018061
	o = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	i = Fn5126(m, w, o)
	a = m.M
	if i < o {
		j = o
		goto b
	}
	if i != 0 {
		goto i
	}
	j = 19619644
b:
	m.G0 = c + 16
	m.G0 = d + 32
	return j
c:
	s = r
	goto g
d:
	q = Fn4493(m)
	a = m.M
	if q != 0 {
		f = q
		goto f
	}
	r = 0
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	if g == 1 {
		C = Fn5127(m, b+8, b+4)
		a = m.M
		h = C
		goto a
	}
	D = Fn5128(m, b+8, b+4, 0, g)
	a = m.M
	h = D
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	if i == 1 {
		G = Fn5127(m, c+8, c+4)
		a = m.M
		j = G
		goto b
	}
	H = Fn5128(m, c+8, c+4, 0, i)
	a = m.M
	j = H
	goto b
}
func Fn7752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, f, o, c, b, p, g, q, r, s, j, k, t, d, l int32
	var n, e int32
	h = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143])))
	if i != 0 {
		c = i
		goto b
	}
	f = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143]))) = f
	if f != 0 {
		c = f
		goto b
	}
	Fn4479(m)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143])))
	c = o
b:
	if c == 0 {
		e = h
		goto a
	}
	b = Fn3633(m, 19649256, l1, 0)
	a = m.M
	if b == 0 {
		e = h
		goto a
	}
	p = 19707652
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if q&32 != 0 {
		goto d
	}
	if g == 19614240 {
		goto e
	}
	r = Fn2866(m, g, 19614240)
	a = m.M
	if r == 0 {
		goto f
	}
e:
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, s, 16789825)
	a = m.M
	d = -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		e = d
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		e = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = d
a:
	return e
d:
	j = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = j + 1
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
h:
	t = Fn1946(m, c, p, b)
	a = m.M
	d = t
	goto c
f:
	Fn4503(m, 16937485, 2799)
	a = m.M
	d = -1
	goto c
}
func Fn7762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, i, c, s, g, j, t, u, v, w, x, y, k, z, d, A int32
	var b, l, B, C, D, E, F, G, H, I, n, J, e, h, o, p int32
	var f, q int32
	var K int64
	_ = G
	r = m.G0
	i = 16
	c = r - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	s = m.G0
	g = s - i
	m.G0 = g
	if l1 == 0 {
		goto b
	}
	j = 4
	t = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&j == 0 {
		goto b
	}
	if l2 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if w&536870912 == 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	y = Fn4610(m, l1+16, x, l2, 0, 16850079, 19901628, g+12)
	a = m.M
	k = y
e:
	m.G0 = g + 16
	if k != 0 {
		goto f
	}
	q = 0
g:
	m.G0 = c + 16
	return q
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = m.G0
	b = A - 16
	m.G0 = b
	if d == 19619644 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if l == 19896592 {
		goto c
	}
	B = Fn2866(m, l, 19896592)
	a = m.M
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = Fn4454(m, F, 17026917, b)
	a = m.M
	f = E
a:
	m.G0 = b + 16
	q = f
	goto g
b:
	Fn4503(m, 16938006, 1435)
	a = m.M
	k = 0
	goto e
c:
	H = Fn5431(m, z, b+8, b+4, 2)
	a = m.M
	if H == -1 {
		f = 0
		goto a
	}
	I = base.B2i32(d == 19619644)
	if d == 19619644 {
		goto h
	}
	n = 3520
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = Fn7704(m, l0, n, K, J, d)
	a = m.M
	if I == 0 {
		goto j
	}
	f = e
	goto a
h:
	n = 3519
	goto i
j:
	if e == 0 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	h = Fn920(m, 19712608, b+8, -2147483646, 0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		f = h
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = h
		goto a
	}
	Fn2323(m, e)
	a = m.M
	f = h
	goto a
}
func Fn7860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+32)))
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
	g = *(*int32)(unsafe.Add(a, _consts[145]))
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = h
a:
	return b
}
func Fn7872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, g, c, k, h, l, n, i, o, b, d, p, q, r, e int32
	f = 0
	j = m.G0
	g = 16
	c = j - g
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	l = *(*int32)(unsafe.Add(a, uint32(h+8)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l - k
	i = 17010668
	o = m.G0
	b = o - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = Fn5126(m, i, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
			if d != 1 {
				r = Fn5128(m, b+8, b+4, 0, d)
				a = m.M
				e = r
			} else {
				q = Fn5127(m, b+8, b+4)
				a = m.M
				e = q
			}
		} else {
			e = 19619644
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn7885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, v, w, i, x, b, c, j, k, d, y, z, A, l, n, B int32
	var e, f, C, D, E, o, p, F, g, q, r, s, t, u int32
	h = Fn9540(m, l2)
	a = m.M
	if -1 < h {
		goto f
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, w, 16876201)
	a = m.M
	b = v
g:
	if b == 0 {
		return -1
	}
	c = Fn1784(m, l3)
	a = m.M
	if c != 0 {
		goto h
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
	Fn2323(m, b)
	a = m.M
a:
	return -1
f:
	i = 0
	x = Fn3308(m, l2, h, 1, i, i)
	a = m.M
	b = x
	goto g
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if y&32 != 0 {
		goto i
	}
	if d == 19614240 {
		goto j
	}
	z = Fn2866(m, d, 19614240)
	a = m.M
	if z == 0 {
		goto k
	}
j:
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, A, 16789825)
	a = m.M
	e = -1
b:
	if 0 <= e {
		goto l
	}
	q = -1
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	return q
l:
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if C&32 != 0 {
		goto n
	}
	if f == 19614240 {
		goto o
	}
	D = Fn2866(m, f, 19614240)
	a = m.M
	if D == 0 {
		goto p
	}
o:
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, E, 16789825)
	a = m.M
	g = -1
e:
	q = g >> 31
	goto m
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
r:
	B = Fn1946(m, l0, b, c)
	a = m.M
	e = B
	goto b
k:
	Fn4503(m, 16937485, 2799)
	a = m.M
	e = -1
	goto b
n:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
t:
	F = Fn1946(m, l1, c, b)
	a = m.M
	g = F
	goto e
p:
	Fn4503(m, 16937485, 2799)
	a = m.M
	g = -1
	goto e
}
func Fn7909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, c, a, e, f, g, h int32
	d = m.G0
	c = d - 16
	m.G0 = c
	if l2 == 0 {
		goto a
	}
	if 1 < uint32(l3) {
		goto a
	}
	if l4 == 0 {
		goto b
	}
a:
	a = 0
	e = Fn4625(m, l2, l3, a, l4, 19905304, a, 1, a, a, c+12)
	b = m.M
	if e == a {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(b, uint32(l1+448)))
	g = *(*int32)(unsafe.Add(b, uint32(f+12)))
	h = *(*int32)(unsafe.Add(b, uint32(g+4)))
	Fn4467(m, h, 16891252)
	b = m.M
c:
	m.G0 = c + 16
	return 0
}
func Fn7911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, D, c, p, d, q, r, e, E, f, g, s, t, h, F, G int32
	var u, i, H, k, v, b, I, l, w, j, x, y, z, A, B, C int32
	var n int32
	o = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	p = Fn2340(m, l0, 19698688, c+12)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == o {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	m.G0 = c + 16
	if p < 0 {
		n = o
		goto d
	}
	if p != 0 {
		n = 19619644
		goto d
	}
	e = 0
	E = m.G0
	f = E - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0
	g = Fn920(m, 19712252, f+12, -2147483647, e)
	a = m.M
	if g != 0 {
		goto f
	}
	h = -1
c:
	m.G0 = f + 16
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	u = G + 88
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	H = Fn2355(m, l0, 19698688, 19571608)
	a = m.M
	if i == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	v = k + 88
	b = *(*int32)(unsafe.Add(a, uint32(v)))
	if b != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = i
e:
	B = 0
	if h|H < B {
		goto h
	}
	C = 19619644
i:
	n = C
d:
	return n
f:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		h = e
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		h = e
		goto c
	}
	Fn2323(m, g)
	a = m.M
	h = e
	goto c
a:
	goto e
g:
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if I == 0 {
		goto j
	}
	l = k + 88
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	Fn1187(m, b, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	if j == w {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	Fn2323(m, j)
	a = m.M
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(k+88))) = i
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
h:
	C = B
	goto i
}
func Fn7959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	b = 0
a:
	return b
}
func Fn7964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, b int32
	a = 0
	d = *(*int32)(unsafe.Add(c, uint32(l0+152)))
	b = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, a)
	c = m.M
	if b == a {
		return a
	}
	*(*int32)(unsafe.Add(c, uint32(b+8))) = 19690960
	return b
}
func Fn7968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, c, b, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if f < 1 {
		c = l0 + 8
		b = *(*int32)(unsafe.Add(a, uint32(c)))
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = 0
			d = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < d {
			} else {
				e = d + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = e
				if e != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
		}
		return 19619644
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[146]))
	Fn4467(m, h, 16923658)
	a = m.M
	return g
}
func Fn7988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, q, r, b, f, s, g, h, i, c, d, j, k, t, e int32
	var l, n int32
	if -1 < l1 {
		goto c
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, p, 16883995)
	a = m.M
	c = o
a:
	if c == 0 {
		return -1
	}
	d = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if j == 0 {
		goto d
	}
	k = 16
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, c+k, t+k, j)
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	return 0
c:
	if l1 == 0 {
		c = 19690960
		goto a
	}
	if !(uint32(l1) < 2147483631) {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, r, 16905618)
		a = m.M
		c = q
		goto a
	}
	b = Fn2589(m, l1+17)
	a = m.M
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19575216
	f = *(*int32)(unsafe.Add(a, _consts[74]))
	if 1073741823 < f {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = f + 1
f:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l1+16))) = uint8(s)
	h = b
g:
	i = h
h:
	c = i
	goto a
e:
	g = Fn4493(m)
	a = m.M
	if g != 0 {
		h = g
		goto g
	}
	i = 0
	goto h
}
func Fn8001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, c, b, d, f, g, h, i int32
	e = m.G0
	c = e - 16
	m.G0 = c
	if l2 == 0 {
		goto a
	}
	if l3 != 1 {
		goto a
	}
	if l4 == 0 {
		goto b
	}
a:
	b = 0
	d = 1
	f = Fn4625(m, l2, l3, b, l4, 19907672, d, d, b, b, c+12)
	a = m.M
	if f == b {
		goto c
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	h = *(*int32)(unsafe.Add(a, uint32(g+12)))
	i = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Fn4467(m, i, 16889865)
	a = m.M
c:
	m.G0 = c + 16
	return 0
}
func Fn8004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+112)))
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
	b = 0
a:
	return b
}
func Fn8037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < c {
		f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		g = Fn2349(m, f, 19708364)
		a = m.M
		return g
	}
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == d {
		Fn4467(m, b, 16798682)
		a = m.M
		return 0
	}
	Fn4467(m, b, 16930740)
	a = m.M
	return 0
}
func Fn8038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < c {
		f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		g = Fn2349(m, f, 19717060)
		a = m.M
		return g
	}
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == d {
		Fn4467(m, b, 16798682)
		a = m.M
		return 0
	}
	Fn4467(m, b, 16930740)
	a = m.M
	return 0
}
func Fn8039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < c {
		f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		g = Fn2349(m, f, 19716668)
		a = m.M
		return g
	}
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == d {
		Fn4467(m, b, 16798682)
		a = m.M
		return 0
	}
	Fn4467(m, b, 16930740)
	a = m.M
	return 0
}
func Fn8072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	b = 0
a:
	return b
}
func Fn8095(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
		}
		return b
	}
	e = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e < f {
		Fn4467(m, c, 16930704)
		a = m.M
		return b
	}
	Fn4467(m, c, 16798682)
	a = m.M
	return b
}
func Fn8134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
		}
		return b
	}
	e = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e < f {
		Fn4467(m, c, 16930704)
		a = m.M
		return b
	}
	Fn4467(m, c, 16798682)
	a = m.M
	return b
}
func Fn8142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, b, d, e, f, g, j, k, h int32
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if b == c {
		h = c
		goto a
	}
	d = 0
	e = Fn2579(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	if e == d {
		goto c
	}
	return b
a:
	return h
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = Fn1228(m, j)
	a = m.M
	h = k
	goto a
}
func Fn8145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, H, I, J, K, L, j, r, N, b, k, s, t, O, u int32
	var v, w, e, l, f, c, P, Q, x, y, z, n, h, A, i, B int32
	var R, o, S, p, g, C, D, T, E, U, V, W, X, q, d int32
	F = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if !(0 < F) {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, H, 16798682)
		a = m.M
		return G
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if I != 0 {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, K, 16902160)
		a = m.M
		return J
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if L != 2 {
		goto f
	}
	j = 0
	r = l0 + 28
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	b = Fn3265(m, N)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 1
	if b == j {
		e = j
		goto a
	}
	k = Fn3246(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	if k != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		e = j
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		e = j
		goto a
	}
	Fn2323(m, b)
	a = m.M
	l = 0
c:
	return l
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if -1 < c {
		goto h
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, Q, 16884468)
	a = m.M
	d = P
b:
	return d
a:
	l = e
	goto c
g:
	O = Fn3255(m, k, b)
	a = m.M
	if O == 0 {
		goto i
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		e = u
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		e = u
		goto a
	}
	Fn2323(m, b)
	a = m.M
	l = 0
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	e = b
	goto a
h:
	switch int32(3) {
	case 0:
		goto j
	case 1:
		goto k
	default:
	case 3:
		goto l
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, X, 16921526)
	a = m.M
	q = W
d:
	d = q
	goto b
l:
	V = Fn3318(m, f, c)
	a = m.M
	d = V
	goto b
k:
	U = Fn3317(m, f, c)
	a = m.M
	d = U
	goto b
j:
	switch c {
	case 0:
		q = 19697544
		goto d
	case 1:
		goto m
	default:
	}
	n = f + c
	h = f
n:
	A = 127
	if uint32(n) <= uint32(h) {
		p = A
		goto e
	}
	if h&3 == 0 {
		goto o
	}
	o = h
p:
	S = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if -1 < S {
		h = o + 1
		goto n
	}
q:
	p = 255
e:
	g = Fn3297(m, c, p)
	a = m.M
	if g != 0 {
		goto r
	}
	d = 0
	goto b
m:
	x = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	y = x & 255
	if x < 0 {
		goto s
	}
	z = y*24 + 19724404
t:
	d = z
	goto b
s:
	z = y<<5 + 19723380
	goto t
o:
	i = h
u:
	B = i + 4
	if uint32(n) < uint32(B) {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R&-2139062144 == 0 {
		i = B
		goto u
	}
	goto q
v:
	if i == n {
		p = A
		goto e
	}
	o = i
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if C&32 == 0 {
		goto w
	}
	if C&64 != 0 {
		goto x
	}
	D = 28
y:
	E = g + D
z:
	if c == 0 {
		q = g
		goto d
	}
	base.MemoryCopy(m, E, f, c)
	d = g
	goto b
w:
	T = *(*int32)(unsafe.Add(a, uint32(g+28)))
	E = T
	goto z
x:
	D = 20
	goto y
}
func Fn8159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, i int32
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if 0 < c {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
		if f == 0 {
			b = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			if b != 0 {
				i = Fn2349(m, b, 19717372)
				a = m.M
				return i
			}
			return 19619644
		}
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, h, 16902160)
		a = m.M
		return g
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, e, 16798682)
	a = m.M
	return d
}
func Fn8167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, e, i, j, y, z, k, l, b, n, A, f, o, p int32
	var q, B, r, C, d, D, s, t, u, v, w, E, x, F int32
	g = 0
	h = 4
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	e = *(*int32)(unsafe.Add(a, uint32(c+84)))
	i = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if e&h == g {
		l = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+444)))
	y = *(*int32)(unsafe.Add(a, uint32(j+16)))
	z = *(*int32)(unsafe.Add(a, uint32(j+12)))
	k = y + z
	l = i + k<<2 + (k+3)&-4 + 4
c:
	b = Fn4589(m, l, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != g))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
d:
	Fn2386(m, b)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if A&4 == 0 {
		goto a
	}
	Fn2054(m, b, c)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = p
	q = 12
	B = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	*(*int32)(unsafe.Add(a, uint32(b+q))) = B
	r = 20
	C = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	*(*int32)(unsafe.Add(a, uint32(b+r))) = C
	d = b + -8
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D == p {
		goto f
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
f:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	w = b + -4
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | E&3
	x = s + 3824
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	goto b
}
func Fn8178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	b = 0
a:
	return b
}
func Fn8181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, h, c, f, g, e int32
	b = Fn591(m, l1)
	a = m.M
	if b == 0 {
		return 0
	}
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if c != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		e = d
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		e = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	e = c
	goto a
}
func Fn8183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	b = 0
a:
	return b
}
func Fn8188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	b = 0
a:
	return b
}
func Fn8193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	b = 0
a:
	return b
}
func Fn8194(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, c, C, t, k, l, u, g, n, D, v, E, h int32
	var i, F, G, e, H, w, j, x, y, d, I, z, A, o, p, B int32
	var f int32
	_, _, _ = C, H, I
	q = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(q)))
	if b != 2147483647 {
		goto c
	}
	r = l0 + 12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		n = s
		goto b
	}
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto d
	}
	C = Fn4493(m)
	a = m.M
	g = 0
e:
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	if g != 0 {
		n = g
		goto b
	}
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = b + 1
	if 1029 < uint32(b+5) {
		goto f
	}
	f = b<<4 + 19674560
a:
	return f
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	v = Fn547(m, n, D)
	a = m.M
	if v != 0 {
		goto g
	}
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	t = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = t + 1
h:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 16
	k = c + 12
	l = 2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(k))) = l & 1073741823
	u = int32(uint32(l) >> 30)
	if u != 0 {
		k = k + 4
		l = u
		goto i
	}
	g = c
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = v
	return n
f:
	if 2147483646 < uint32(b+1073741823) {
		goto j
	}
	E = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	if i == E {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33]))) = G + -1
	Fn2386(m, i)
	a = m.M
	j = i
l:
	x = b >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b ^ x - x
	y = 8
	*(*int32)(unsafe.Add(a, uint32(j+y))) = int32(uint32(b)>>30)&2 | y
	f = j
	goto a
j:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto m
	}
	I = Fn4493(m)
	a = m.M
	f = 0
	goto a
k:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		H = Fn4493(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	w = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = w + 1
n:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto l
m:
	z = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	A = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < A {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = A + 1
o:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(b)>>30)&2 | 16
	o = d + 12
	p = b ^ z - z
p:
	*(*int32)(unsafe.Add(a, uint32(o))) = p & 1073741823
	B = int32(uint32(p) >> 30)
	if B != 0 {
		o = o + 4
		p = B
		goto p
	}
	f = d
	goto a
}
func Fn8197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	b = 0
a:
	return b
}
func Fn8202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	b = 0
a:
	return b
}
func Fn8206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	b = 0
a:
	return b
}
func Fn8210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	b = 0
a:
	return b
}
func Fn8218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	b = 0
a:
	return b
}
func Fn8230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	b = 0
a:
	return b
}
func Fn8235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	b = 0
a:
	return b
}
func Fn8246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	b = 0
a:
	return b
}
func Fn8250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	b = 0
a:
	return b
}
func Fn8276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, y, z, b, A, B, f, g, h, C, D, i, E, F int32
	var j, k, l, G, H, n, e, I, o, J, p, q, K, L, r, s int32
	var N, O, t, d, u, v int32
	w = m.G0
	c = w - 16
	m.G0 = c
	x = Fn1789(m, l1, c+12)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 0 {
		b = x
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, z, 16788227)
	a = m.M
	b = -1
b:
	m.G0 = c + 16
	if b == -1 {
		goto c
	}
	if 1114111 < uint32(b) {
		f = 0
		goto d
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[63]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<8|b&127<<1)+uint32(_consts[64]))))
	f = B
d:
	g = f << 4
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[148]))))
	if C&64 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(h&65535<<2)+uint32(_consts[149])))
	i = D
f:
	if b == i {
		goto g
	}
	d = 1
a:
	if d != 0 {
		goto h
	}
	u = 19571624
i:
	v = u
j:
	return v
c:
	e = 0
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if o == e {
		p = e
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = J
k:
	if p != 0 {
		v = e
		goto j
	}
	q = *(*int32)(unsafe.Add(a, _consts[147]))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if K&64 == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(q&65535<<2)+uint32(_consts[149])))
	r = L
m:
	if r == -1 {
		goto n
	}
	d = 1
	goto a
g:
	if 1114111 < uint32(b) {
		j = 0
		goto o
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[63]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<8|b&127<<1)+uint32(_consts[64]))))
	j = F
o:
	k = j << 4
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[148]))))
	if G&64 == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l&65535<<2)+uint32(_consts[149])))
	n = H
q:
	d = base.B2i32(b != n)
	goto a
e:
	i = h + b
	goto f
p:
	n = l + b
	goto q
n:
	s = *(*int32)(unsafe.Add(a, _consts[150]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if N&64 == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(s&65535<<2)+uint32(_consts[149])))
	t = O
s:
	d = base.B2i32(t != -1)
	goto a
l:
	r = q + -1
	goto m
r:
	t = s + -1
	goto s
h:
	u = 19571608
	goto i
}
func Fn8312(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, h, f, b, g, d int32
	e = l0 + 124
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	b = c
b:
	g = l0 + 120
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+16))) = b
c:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	return b
a:
	f = Fn2579(m, 24)
	a = m.M
	if f != 0 {
		b = f
		goto b
	}
	return 0
}
func Fn8337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, i, e, f, j, c, h, b int32
	d = 19619644
	g = 20
	i = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	e = *(*int32)(unsafe.Add(a, uint32(i+g)))
	if e == 0 {
		b = d
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		if f < 0 {
			b = d
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(e+8)))
			if j <= f {
				b = d
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(e+f<<2+16)))
				h = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < h {
					b = c
				} else {
					*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
					b = c
				}
			}
		}
	}
	return b
}
func Fn8375(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, n, b, g, h, o, e, p, i, j, d, c, q, k int32
	_, _, _ = o, p, q
	f = l0 + 37
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(n)
	if uint32(l) < 2 {
		goto c
	}
	Fn5158(m, f)
	a = m.M
c:
	b = l0 + 36
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 0 {
		goto d
	}
	h = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	if g != 0 {
		o = Fn5057(m, b, -1, 1)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 4
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = base.B2i32(e == 1)
	if e == 1 {
		goto f
	}
	i = e
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	if e == 1 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j&1 == 0 {
		goto b
	}
	d = j
h:
	if d&2 == 0 {
		goto i
	}
	Fn5157(m, b, 1905, b)
	a = m.M
a:
	return 0
d:
	h = g
	goto e
f:
	i = 0
	goto g
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto b
i:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = base.B2i32(c == d&255)
	if c == d&255 {
		goto k
	}
	k = c
l:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	if c == d&255 {
		goto a
	}
	if c&1 != 0 {
		d = c
		goto h
	}
	goto j
k:
	k = 0
	goto l
}
func Fn8378(m *base.Module, l0 int32) {
	a := m.M
	var i, e, j, f, y, k, l, z, A, B, n, C, D, c, b, o int32
	var p, E, g, q, F, h, r, s, t, u, G, d, H, v, I, J int32
	var K, L, N, O, P, w, x int32
	_, _, _, _, _ = E, F, G, H, O
	i = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	if e == 0 {
		goto d
	}
	j = -4
	f = l0 + j
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	k = y & j
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	l = e + 4
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z&3 | k
	A = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	n = B + 3824
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = C + -1
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D & 1
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = b + 40
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + -1
	if 1 < p {
		goto e
	}
	E = 920
	g = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	if g != 0 {
		goto f
	}
	q = 1
g:
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(q)
	if g == 0 {
		goto h
	}
	F = Fn5057(m, 19666088, -1, 0)
	a = m.M
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto i
	}
	r = 4
	s = b + r
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(h+r))) = t
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(s))) = u
i:
	G = 920
	d = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	H = base.B2i32(d == 1)
	if d == 1 {
		goto j
	}
	v = d
k:
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(v)
	if d == 1 {
		goto l
	}
	Fn5083(m, 19666088)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if I != 3 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if J == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+24)))
	L = Fn5696(m, K)
	a = m.M
	if L == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	O = Fn9501(m, 17035191, 39, 1, N)
	a = m.M
a:
	Fn2578(m, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(c+160)))
	m.T0[P].(func(*base.Module, int32))(m, l0)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	return
f:
	q = g
	goto g
j:
	v = 0
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 4
	goto a
}
func Fn8381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, l, r, z, h, A, s, t, e, c, B, u, C, i, j int32
	var D, E, f, F, v, k, w, x, n, o, g int32
	var d, p, y int64
	_, _, _, _ = z, A, B, F
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = q + 36
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l != 0 {
		goto d
	}
	r = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(r)
	if l != 0 {
		z = Fn5057(m, b, -1, 1)
		a = m.M
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	A = base.B2i32(h == 1)
	if h == 1 {
		goto f
	}
	s = h
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	d = *(*int64)(unsafe.Add(a, uint32(q+16)))
	if h == 1 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t&1 == 0 {
		goto c
	}
	e = t
h:
	if e&2 == 0 {
		goto i
	}
	Fn5157(m, b, 1905, b)
	a = m.M
b:
	if 1024 < uint64(d) {
		goto j
	}
	g = base.I32_wrap_i64(d)<<4 + 19674560
a:
	return g
d:
	r = l
	goto e
f:
	s = 0
	goto g
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto c
i:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B = base.B2i32(c == e&255)
	if c == e&255 {
		goto l
	}
	u = c
m:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	if c == e&255 {
		goto b
	}
	if c&1 != 0 {
		e = c
		goto h
	}
	goto k
l:
	u = 0
	goto m
j:
	if 1073741823 < uint64(d) {
		goto n
	}
	C = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	if j == C {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33]))) = E + -1
	Fn2386(m, j)
	a = m.M
	k = j
p:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = base.I32_wrap_i64(d)
	w = 8
	*(*int32)(unsafe.Add(a, uint32(k+w))) = w
	g = k
	goto a
n:
	if uint64(d) < 1152921504606846976 {
		goto q
	}
	x = 3
r:
	n = Fn1781(m, x)
	a = m.M
	if n != 0 {
		goto s
	}
	g = 0
	goto a
o:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		F = Fn4493(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	v = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = v + 1
t:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	k = f
	goto p
s:
	p = d
	o = n + 12
u:
	*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_wrap_i64(p) & 1073741823
	y = int64(uint64(p) >> 30)
	if y != 0 {
		p = y
		o = o + 4
		goto u
	}
	g = n
	goto a
q:
	x = 2
	goto r
}
func Fn8387(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, i, j, d, k, c, e, l, n, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if h&1 != 0 {
		d = 16930603
	} else {
		d = 16930538
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	k = m.G0
	c = k - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	e = c + 12
	Fn3245(m, e)
	a = m.M
	l = Fn3325(m, e, 16978516, b)
	a = m.M
	if -1 < l {
		n = Fn3264(m, c+12)
		a = m.M
		f = n
	} else {
		Fn3249(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn8411(m *base.Module, l0 int32) {
	a := m.M
	var C, i, g, j, h, D, k, l, E, F, G, n, H, I, o, b int32
	var p, q, r, c, s, t, u, d, v, w, x, e, y, z, f, J int32
	var A, B int32
	C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if C == 0 {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	i = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	if g == 0 {
	} else {
		j = -4
		h = l0 + j
		D = *(*int32)(unsafe.Add(a, uint32(h)))
		k = D & j
		*(*int32)(unsafe.Add(a, uint32(k))) = g
		l = g + 4
		E = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = E&3 | k
		F = 0
		*(*int32)(unsafe.Add(a, uint32(i))) = F
		G = *(*int32)(unsafe.Add(a, _consts[0]))
		n = G + 3824
		H = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = H + -1
		I = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = I & 1
	}
	o = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			if q != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	r = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = t
			if t != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	u = l0 + 20
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = w
			if w != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	x = l0 + 24
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = z
			if z != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(f+160)))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
	} else {
		B = A + -1
		*(*int32)(unsafe.Add(a, uint32(f))) = B
		if B != 0 {
		} else {
			Fn2323(m, f)
			a = m.M
		}
	}
	return
}
func Fn8456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, c, i, j, k, b, l, n, o, f, p, d, q, r, g int32
	_ = p
	if l2 == 2 {
		goto a
	}
	e = 2
	h = Fn4626(m, 16882235, l2, e, e)
	a = m.M
	if h == 0 {
		return 0
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(c+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&32 != 0 {
		goto b
	}
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if c != 19619644 {
		goto c
	}
	f = 16896318
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16795654
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(b))) = 16882235
	p = Fn4454(m, l, 16823403, b)
	a = m.M
	m.G0 = b + 16
	return 0
b:
	d = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = Fn1973(m, c, q, 4242, d)
	a = m.M
	if r < d {
		goto e
	}
	g = 19619644
f:
	return g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	o = *(*int32)(unsafe.Add(a, uint32(n+12)))
	f = o
	goto d
e:
	g = d
	goto f
}
func Fn8457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, d, i, j, k, e, l, q, n, f, g, o, r, p int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 19649256 {
		goto a
	}
	h = 19649256
	c = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if c != 0 {
		goto d
	}
	d = b
e:
	if d != h {
		goto f
	}
	g = 1
c:
	if g != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o == 19649712 {
		goto a
	}
	if o != 19649924 {
		r = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, r, 16882256)
		a = m.M
		return -1
	}
a:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p != 19619644 {
		goto g
	}
	return 1
b:
	g = f
	goto c
d:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if k < 1 {
		f = j
		goto b
	}
	e = c + 16
	l = k
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == h {
		goto i
	}
	n = l + -1
	if n == 0 {
		f = j
		goto b
	}
	e = e + 4
	l = n
	goto h
j:
	f = 0
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(d+128)))
	if i != 0 {
		d = i
		goto e
	}
	goto j
i:
	g = 1
	goto c
g:
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	return base.B2i32(s == 0)
}
func Fn8460(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, u, b, l, v, w, n, x, y, z, A, h, B, c, o, C int32
	var D, p, E, F, G, H, i, I, d, q, J, K, r, L, N, O int32
	var P, j, Q, e, s, R, S, t, T, U, V, W, k, f int32
	_, _, _, _ = z, G, O, V
	g = -1
	u = m.G0
	b = u - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19619052 {
		goto b
	}
	v = Fn2866(m, l, 19619052)
	a = m.M
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, w, 16899825)
	a = m.M
	h = -1
c:
	m.G0 = b + 16
	if h < 0 {
		f = g
		goto a
	}
	B = m.G0
	c = B - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o == 19619052 {
		goto d
	}
	C = Fn2866(m, o, 19619052)
	a = m.M
	if C != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, D, 16899825)
	a = m.M
	i = -1
e:
	m.G0 = c + 16
	if i < 0 {
		f = g
		goto a
	}
	I = m.G0
	d = I - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 19619052 {
		goto f
	}
	J = Fn2866(m, q, 19619052)
	a = m.M
	if J != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, K, 16899825)
	a = m.M
	j = -1
g:
	m.G0 = d + 16
	if j < 0 {
		f = g
		goto a
	}
	Q = m.G0
	e = Q - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s == 19619052 {
		goto h
	}
	R = Fn2866(m, s, 19619052)
	a = m.M
	if R != 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, S, 16899825)
	a = m.M
	k = -1
i:
	m.G0 = e + 16
	f = k >> 31
a:
	return f
b:
	n = Fn2277(m, l0)
	a = m.M
	if n == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[8]))
		y = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b))) = y
		z = Fn4454(m, x, 16940840, b)
		a = m.M
		h = -1
		goto c
	}
	A = Fn2031(m, n, 16882307, 19649256)
	a = m.M
	h = A
	goto c
d:
	p = Fn2277(m, l0)
	a = m.M
	if p == 0 {
		E = *(*int32)(unsafe.Add(a, _consts[8]))
		F = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c))) = F
		G = Fn4454(m, E, 16940840, c)
		a = m.M
		i = -1
		goto e
	}
	H = Fn2031(m, p, 16894713, 19649256)
	a = m.M
	i = H
	goto e
f:
	r = Fn2277(m, l0)
	a = m.M
	if r == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[8]))
		N = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = N
		O = Fn4454(m, L, 16940840, d)
		a = m.M
		j = -1
		goto g
	}
	P = Fn2031(m, r, 16894196, 19649712)
	a = m.M
	j = P
	goto g
h:
	t = Fn2277(m, l0)
	a = m.M
	if t == 0 {
		T = *(*int32)(unsafe.Add(a, _consts[8]))
		U = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(e))) = U
		V = Fn4454(m, T, 16940840, e)
		a = m.M
		k = -1
		goto i
	}
	W = Fn2031(m, t, 16894170, 19649924)
	a = m.M
	k = W
	goto i
}
func Fn8493(m *base.Module, l0 int32) {
	a := m.M
	var b, i, g, j, h, C, k, l, D, E, F, n, G, H, I, o int32
	var c, p, q, r, d, s, t, u, e, v, w, x, f, y, z, J int32
	var A, B int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	if g == 0 {
	} else {
		j = -4
		h = l0 + j
		C = *(*int32)(unsafe.Add(a, uint32(h)))
		k = C & j
		*(*int32)(unsafe.Add(a, uint32(k))) = g
		l = g + 4
		D = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = D&3 | k
		E = 0
		*(*int32)(unsafe.Add(a, uint32(i))) = E
		F = *(*int32)(unsafe.Add(a, _consts[0]))
		n = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = G + -1
		H = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = H & 1
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if I == 0 {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	o = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = q
			if q != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	r = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	u = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = w
			if w != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	x = l0 + 20
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = z
			if z != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
	} else {
		B = A + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = B
		if B != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8503(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, d, l, g, h, n, o, p, i, q, r, s, t int32
	var u, j, k int32
	_ = t
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
	} else {
		f = -4
		d = l0 + f
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		g = l & f
		*(*int32)(unsafe.Add(a, uint32(g))) = c
		h = c + 4
		n = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = n&3 | g
		o = 0
		*(*int32)(unsafe.Add(a, uint32(e))) = o
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if s == 0 {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	t = Fn8504(m, l0)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
	} else {
		k = j + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		if k != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	b = 0
a:
	return b
}
func Fn8557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if d == 0 {
		goto b
	}
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	if e != 0 {
		b = e
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto c
	}
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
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
	b = 0
a:
	return b
}
func Fn8635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, d, e, o, i, h, p, b, f, q, r, s, g, j, k int32
	var t, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o != 1 {
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < j {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = j + 1
		}
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
		}
		t = Fn2800(m, e, d)
		a = m.M
		l = t
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		i = 17018031
		h = 0
		p = m.G0
		b = p - 16
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
		f = Fn5126(m, i, h)
		a = m.M
		if f < h {
			g = h
		} else {
			if f != 0 {
				q = *(*int32)(unsafe.Add(a, uint32(b)+12))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
				if f != 1 {
					s = Fn5128(m, b+8, b+4, 0, f)
					a = m.M
					g = s
				} else {
					r = Fn5127(m, b+8, b+4)
					a = m.M
					g = r
				}
			} else {
				g = 19619644
			}
		}
		m.G0 = b + 16
		l = g
	}
	m.G0 = c + 16
	return l
}
func Fn8652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, K, L, N, O, p, d, P, Q, f, q, g, r, h, R, s int32
	var t, S, i, u, c, T, U, v, w, b, V, W, X, x, e, Y int32
	var Z, j, y, k, z, l, aa, A, B, ab, n, C, D, E, F, ac int32
	var ad, ae, o, af, G, ag, H, I int32
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+84)))
	if K&16777216 == 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	Fn4503(m, 16937622, 763)
	a = m.M
a:
	i = -1
c:
	u = i
j:
	F = u
k:
	if F != -1 {
		goto l
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if ae != ac {
	}
m:
	o = 0
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if G == o {
		H = o
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ag
n:
	if H != 0 {
		I = o
		goto o
	}
l:
	I = 19571624
o:
	return I
h:
	c = Fn509(m, l1)
	a = m.M
	if c != 0 {
		goto p
	}
	b = 0
d:
	if b == 0 {
		goto m
	}
	if b != 0 {
		goto q
	}
	Fn4503(m, 16937622, 763)
	a = m.M
b:
	n = -1
e:
	C = n
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	F = C
	goto k
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&1 == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, O, 16928100)
		a = m.M
		goto a
	}
	p = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	if !(uint32(p) < uint32(d&-5)) {
		P = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		u = P * (1 - d&3)
		goto j
	}
	if d&3 == 2 {
		Q = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, Q, 16788142)
		a = m.M
		goto a
	}
	f = int32(uint32(d) >> 3)
	q = *(*int32)(unsafe.Add(a, uint32(l1+f<<2+8)))
	if uint32(d) < 16 {
		i = q
		goto c
	}
	g = f<<2 + l1 + 4
	r = f + -1
	h = q
s:
	if 3 < uint32(h) {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	s = R | h<<30
	t = r + -1
	if 0 < t {
		g = g + -4
		r = t
		h = s
		goto s
	}
	i = s
	goto c
t:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, S, 16876634)
	a = m.M
	goto a
p:
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if T == 19610276 {
		b = c
		goto d
	}
	U = Fn1783(m, c)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	b = U
	goto d
q:
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&1 == 0 {
		X = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, X, 16928100)
		a = m.M
		goto b
	}
	x = 8
	e = *(*int32)(unsafe.Add(a, uint32(b+x)))
	if !(uint32(x) < uint32(e&-5)) {
		Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
		C = Y * (1 - e&3)
		goto r
	}
	if e&3 == 2 {
		Z = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, Z, 16788142)
		a = m.M
		goto b
	}
	j = int32(uint32(e) >> 3)
	y = *(*int32)(unsafe.Add(a, uint32(b+j<<2+8)))
	if uint32(e) < 16 {
		n = y
		goto e
	}
	k = j<<2 + b + 4
	z = j + -1
	l = y
u:
	if 3 < uint32(l) {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	A = aa | l<<30
	B = z + -1
	if 0 < B {
		k = k + -4
		z = B
		l = A
		goto u
	}
	n = A
	goto e
v:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ab, 16876634)
	a = m.M
	goto b
}
func Fn8653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, K, L, N, O, p, d, P, Q, f, q, g, r, h, R, s int32
	var t, S, i, u, c, T, U, v, w, b, V, W, X, x, e, Y int32
	var Z, j, y, k, z, l, aa, A, B, ab, n, C, D, E, F, ac int32
	var ad, ae, o, af, G, ag, H, I int32
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+84)))
	if K&16777216 == 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	Fn4503(m, 16937622, 763)
	a = m.M
a:
	i = -1
c:
	u = i
j:
	F = u
k:
	if F != -1 {
		goto l
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if ae != ac {
	}
m:
	o = 0
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if G == o {
		H = o
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ag
n:
	if H != 0 {
		I = o
		goto o
	}
l:
	I = 19571624
o:
	return I
h:
	c = Fn509(m, l1)
	a = m.M
	if c != 0 {
		goto p
	}
	b = 0
d:
	if b == 0 {
		goto m
	}
	if b != 0 {
		goto q
	}
	Fn4503(m, 16937622, 763)
	a = m.M
b:
	n = -1
e:
	C = n
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	F = C
	goto k
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&1 == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, O, 16928100)
		a = m.M
		goto a
	}
	p = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	if !(uint32(p) < uint32(d&-5)) {
		P = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		u = P * (1 - d&3)
		goto j
	}
	if d&3 == 2 {
		Q = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, Q, 16788142)
		a = m.M
		goto a
	}
	f = int32(uint32(d) >> 3)
	q = *(*int32)(unsafe.Add(a, uint32(l1+f<<2+8)))
	if uint32(d) < 16 {
		i = q
		goto c
	}
	g = f<<2 + l1 + 4
	r = f + -1
	h = q
s:
	if 3 < uint32(h) {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	s = R | h<<30
	t = r + -1
	if 0 < t {
		g = g + -4
		r = t
		h = s
		goto s
	}
	i = s
	goto c
t:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, S, 16876634)
	a = m.M
	goto a
p:
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if T == 19610276 {
		b = c
		goto d
	}
	U = Fn1783(m, c)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	b = U
	goto d
q:
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&1 == 0 {
		X = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, X, 16928100)
		a = m.M
		goto b
	}
	x = 8
	e = *(*int32)(unsafe.Add(a, uint32(b+x)))
	if !(uint32(x) < uint32(e&-5)) {
		Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
		C = Y * (1 - e&3)
		goto r
	}
	if e&3 == 2 {
		Z = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, Z, 16788142)
		a = m.M
		goto b
	}
	j = int32(uint32(e) >> 3)
	y = *(*int32)(unsafe.Add(a, uint32(b+j<<2+8)))
	if uint32(e) < 16 {
		n = y
		goto e
	}
	k = j<<2 + b + 4
	z = j + -1
	l = y
u:
	if 3 < uint32(l) {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	A = aa | l<<30
	B = z + -1
	if 0 < B {
		k = k + -4
		z = B
		l = A
		goto u
	}
	n = A
	goto e
v:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ab, 16876634)
	a = m.M
	goto b
}
func Fn8654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, K, L, N, O, p, d, P, Q, f, q, g, r, h, R, s int32
	var t, S, i, u, c, T, U, v, w, b, V, W, X, x, e, Y int32
	var Z, j, y, k, z, l, aa, A, B, ab, n, C, D, E, F, ac int32
	var ad, ae, o, af, G, ag, H, I int32
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+84)))
	if K&16777216 == 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	Fn4503(m, 16937622, 763)
	a = m.M
a:
	i = -1
c:
	u = i
j:
	F = u
k:
	if F != -1 {
		goto l
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if ae != ac {
	}
m:
	o = 0
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if G == o {
		H = o
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ag
n:
	if H != 0 {
		I = o
		goto o
	}
l:
	I = 19571624
o:
	return I
h:
	c = Fn509(m, l1)
	a = m.M
	if c != 0 {
		goto p
	}
	b = 0
d:
	if b == 0 {
		goto m
	}
	if b != 0 {
		goto q
	}
	Fn4503(m, 16937622, 763)
	a = m.M
b:
	n = -1
e:
	C = n
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	F = C
	goto k
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&1 == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, O, 16928100)
		a = m.M
		goto a
	}
	p = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	if !(uint32(p) < uint32(d&-5)) {
		P = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		u = P * (1 - d&3)
		goto j
	}
	if d&3 == 2 {
		Q = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, Q, 16788142)
		a = m.M
		goto a
	}
	f = int32(uint32(d) >> 3)
	q = *(*int32)(unsafe.Add(a, uint32(l1+f<<2+8)))
	if uint32(d) < 16 {
		i = q
		goto c
	}
	g = f<<2 + l1 + 4
	r = f + -1
	h = q
s:
	if 3 < uint32(h) {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	s = R | h<<30
	t = r + -1
	if 0 < t {
		g = g + -4
		r = t
		h = s
		goto s
	}
	i = s
	goto c
t:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, S, 16876634)
	a = m.M
	goto a
p:
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if T == 19610276 {
		b = c
		goto d
	}
	U = Fn1783(m, c)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	b = U
	goto d
q:
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&1 == 0 {
		X = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, X, 16928100)
		a = m.M
		goto b
	}
	x = 8
	e = *(*int32)(unsafe.Add(a, uint32(b+x)))
	if !(uint32(x) < uint32(e&-5)) {
		Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
		C = Y * (1 - e&3)
		goto r
	}
	if e&3 == 2 {
		Z = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, Z, 16788142)
		a = m.M
		goto b
	}
	j = int32(uint32(e) >> 3)
	y = *(*int32)(unsafe.Add(a, uint32(b+j<<2+8)))
	if uint32(e) < 16 {
		n = y
		goto e
	}
	k = j<<2 + b + 4
	z = j + -1
	l = y
u:
	if 3 < uint32(l) {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	A = aa | l<<30
	B = z + -1
	if 0 < B {
		k = k + -4
		z = B
		l = A
		goto u
	}
	n = A
	goto e
v:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ab, 16876634)
	a = m.M
	goto b
}
func Fn8681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, b, g, n, c, h, o, p, q, r, s, t, i, u, j int32
	var v, w, k, d, x, e int32
	_ = x
	f = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	g = 16
	n = m.G0
	c = n - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + g
	h = 4
	o = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&h != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		t = Fn4600(m, l1, l1+16, s, 16947242, c+12, 0)
		a = m.M
		i = t
	} else {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, r, 16900702)
		a = m.M
		i = q
	}
	m.G0 = c + 16
	if i == 0 {
		e = f
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(b)+28))
		j = Fn3380(m, u, 0)
		a = m.M
		if j == 0 {
			e = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			v = *(*int32)(unsafe.Add(a, _consts[7]))
			w = m.G0
			k = 16
			d = w - k
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
			x = Fn9572(m, v, 17033899, b)
			a = m.M
			m.G0 = d + k
			e = 19619644
		}
	}
	m.G0 = b + 32
	return e
}
func Fn8689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	if uint32(l0) < 65 {
		switch l0 + -9 {
		case 0, 10:
			*(*int32)(unsafe.Add(a, _consts[40])) = 28
			return 1915
		default:
			b = l0 << 2
			c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = l1
			return c
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[40])) = 28
		return 1915
	}
}
func Fn8697(m *base.Module) int64 {
	a := m.M
	var i, d, b, j, c, k, e, l, n, o int32
	var f, g, h, p, q, r int64
	_ = l
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	j = m.G0
	c = j - d
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[118]))
	e = Fn9195(m, k, 1, c+8)
	a = m.M
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		f = *(*int64)(unsafe.Add(a, uint32(c)+8))
		g = 1000000000
		h = base.I64_div_u_s(f, g)
		*(*int64)(unsafe.Add(a, uint32(b))) = h
		p = f - h*g
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(p)
	} else {
		*(*int32)(unsafe.Add(a, _consts[40])) = e
	}
	m.G0 = c + 16
	l = 0
	q = *(*int64)(unsafe.Add(a, _consts[153]))
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, _consts[154]))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	return base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(r-q), float64(1e+09)), base.F64_convert_i32_s(n)), base.F64_convert_i32_s(o)))
}
func Fn8698(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, l, e, b, n, c, o, p, q, r, d, s, g, t int32
	var u, v, f, h, i, j, w, x int64
	_, _ = k, o
	k = 0
	l = m.G0
	e = 16
	b = l - e
	m.G0 = b
	n = m.G0
	c = n - e
	m.G0 = c
	o = Fn9177(m, 19551284, c)
	a = m.M
	u = *(*int64)(unsafe.Add(a, _consts[153]))
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, _consts[154]))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(v-u), float64(1e+09)), base.F64_convert_i32_s(p)), base.F64_convert_i32_s(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, _consts[118]))
	g = Fn9195(m, s, 1, d+8)
	a = m.M
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		h = *(*int64)(unsafe.Add(a, uint32(d)+8))
		i = 1000000000
		j = base.I64_div_u_s(h, i)
		*(*int64)(unsafe.Add(a, uint32(b))) = j
		w = h - j*i
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(w)
	} else {
		*(*int32)(unsafe.Add(a, _consts[40])) = g
	}
	m.G0 = d + 16
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	return base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i64_s(x), float64(1e+09)), base.F64_convert_i32_s(t)))
}
func Fn8807(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, d, h, i, e, c, j, k int32
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = (g + -8) & 255
	if uint32(d) < 6 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[155]))))
		m.G0 = b + 16
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938329
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	i = m.G0
	e = 16
	c = i - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	j = Fn9572(m, h, 17035231, b)
	a = m.M
	m.G0 = c + e
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8808(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, d, h, i, e, c, j, k int32
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = (g + -8) & 255
	if uint32(d) < 4 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[156]))))
		m.G0 = b + 16
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 234
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938329
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	i = m.G0
	e = 16
	c = i - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	j = Fn9572(m, h, 17035231, b)
	a = m.M
	m.G0 = c + e
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8819(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, c, e, i, d, p, f, q, r, s, g, j, h, k int32
	var t, u, l int32
	var v, w, x, y int64
	n = m.G0
	b = n - 32
	m.G0 = b
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	if l0 == 0 {
		goto b
	}
	base.MemoryCopy(m, l1, b, l0)
b:
	o = m.G0
	c = o - 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	e = base.I32_wrap_i64(int64(32))
	if e == 0 {
		goto a
	}
	i = e & 3
	if uint32(e) < 4 {
		j = 0
		goto c
	}
	d = 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(p+d))) = uint8(f)
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(q+d+1))) = uint8(f)
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(r+d+2))) = uint8(f)
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(s+d+3))) = uint8(f)
	g = d + 4
	if e&-4 != g {
		d = g
		goto d
	}
	if i == 0 {
		goto a
	}
	j = g
c:
	h = j
	k = i
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(t+h))) = uint8(u)
	l = k + -1
	if l != 0 {
		h = h + 1
		k = l
		goto e
	}
a:
	m.G0 = b + 32
	return
}
func Fn8829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.M
	var h, d, e, a, f int64
	var b, g int32
	if l5 == 0 {
	} else {
		h = *(*int64)(unsafe.Add(c, uint32(l3)+8))
		d = *(*int64)(unsafe.Add(c, uint32(l3)))
		b = l4
		e = 0
		for {
			g = 0
			a = e + 128
			f = d + a&4294967168
			Fn8830(m, l1, l2, g, g, f, int64(uint64(d&(f^-1))>>63)+h, b)
			c = m.M
			if base.I64_extend_i32_u(l5)<<7 != a {
				b = b + 128
				e = a
				continue
			}
			break
			break
		}
	}
	return
}
func Fn8831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var i, r, j, b, s, c, e, k, d, t, f, u, v, w, g, l int32
	var h, n, x, y, o int32
	var p, q, z int64
	i = 0
	r = m.G0
	j = 128
	b = r - j
	m.G0 = b
	base.MemoryFill(m, b, i, j)
	if l5 == i {
		goto b
	}
	base.MemoryCopy(m, b, l6+l0-l5, l5)
b:
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	q = p + base.I64_extend_i32_u(l0)
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn8830(m, l1, l2, 1, l3, q, int64(uint64(p&(q^-1))>>63)+z, b)
	a = m.M
	s = m.G0
	c = s - 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	e = base.I32_wrap_i64(int64(128))
	if e == 0 {
		goto a
	}
	k = e & 3
	if uint32(e) < 4 {
		l = 0
		goto c
	}
	d = 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(t+d))) = uint8(f)
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(u+d+1))) = uint8(f)
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(v+d+2))) = uint8(f)
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(w+d+3))) = uint8(f)
	g = d + 4
	if e&-4 != g {
		d = g
		goto d
	}
	if k == 0 {
		goto a
	}
	l = g
c:
	h = l
	n = k
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(x+h))) = uint8(y)
	o = n + -1
	if o != 0 {
		h = h + 1
		n = o
		goto e
	}
a:
	m.G0 = b + 128
	return
}
func Fn8882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, g, c, h, i, d, j, e int32
	b = l0 + 248
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if g != 0 {
		goto a
	}
	c = 4457
b:
	h = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0+168, l0+164, f)
	a = m.M
	if h != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn8887(m, l0, i)
	a = m.M
	if d != 0 {
		e = d
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4461
	j = Fn8888(m, l0, l1, l2, l3)
	a = m.M
	e = j
d:
	return e
a:
	c = 4456
	goto b
}
func Fn8936(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e, f, g int32
	var h int64
	if l0 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0+308)))
		if b == 0 {
		} else {
			c = l0 + 316
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			if uint32(b) < uint32(d) {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0+164)))
				f = *(*int32)(unsafe.Add(a, uint32(e+48)))
				m.T0[f].(func(*base.Module, int32, int32, int32, int32))(m, e, d, b, l0+440)
				a = m.M
				g = *(*int32)(unsafe.Add(a, uint32(l0+308)))
				*(*int32)(unsafe.Add(a, uint32(c))) = g
			}
		}
		h = *(*int64)(unsafe.Add(a, uint32(l0+440)))
		return h + 1
	}
	return 0
}
func Fn8937(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0+308)))
		if b == 0 {
		} else {
			c = l0 + 316
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			if uint32(b) < uint32(d) {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0+164)))
				f = *(*int32)(unsafe.Add(a, uint32(e+48)))
				m.T0[f].(func(*base.Module, int32, int32, int32, int32))(m, e, d, b, l0+440)
				a = m.M
				g = *(*int32)(unsafe.Add(a, uint32(l0+308)))
				*(*int32)(unsafe.Add(a, uint32(c))) = g
			}
		}
		h = *(*int32)(unsafe.Add(a, uint32(l0+440)))
		return h + 1
	}
	return 0
}
func Fn8938(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e, f, g int32
	var h int64
	if l0 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0+308)))
		if b == 0 {
		} else {
			c = l0 + 316
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			if uint32(b) < uint32(d) {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0+164)))
				f = *(*int32)(unsafe.Add(a, uint32(e+48)))
				m.T0[f].(func(*base.Module, int32, int32, int32, int32))(m, e, d, b, l0+440)
				a = m.M
				g = *(*int32)(unsafe.Add(a, uint32(l0+308)))
				*(*int32)(unsafe.Add(a, uint32(c))) = g
			}
		}
		h = *(*int64)(unsafe.Add(a, uint32(l0+448)))
		return h
	}
	return 0
}
func Fn8939(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0+308)))
		if b == 0 {
		} else {
			c = l0 + 316
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			if uint32(b) < uint32(d) {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0+164)))
				f = *(*int32)(unsafe.Add(a, uint32(e+48)))
				m.T0[f].(func(*base.Module, int32, int32, int32, int32))(m, e, d, b, l0+440)
				a = m.M
				g = *(*int32)(unsafe.Add(a, uint32(l0+308)))
				*(*int32)(unsafe.Add(a, uint32(c))) = g
			}
		}
		h = *(*int32)(unsafe.Add(a, uint32(l0+448)))
		return h
	}
	return 0
}
func Fn8952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, d, b, e, f, h, i, j, k, l, n int32
	c = 0
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	e = l0 + 164
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l1, l2, b+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	n = Fn8953(m, l0, j, l1, l2, i, k, l3, base.B2i32(l == c), 1, c)
	a = m.M
	m.G0 = b + d
	return n
}
func Fn8994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 3
		goto b
	default:
	case 3, 26:
		a = 4
		b = 4482
		goto a
	}
	c = -1
	d = 4481
	if l1 != 28 {
		a = c
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(f, uint32(l0+16)))
	if g != 0 {
		a = c
		b = d
		goto a
	}
	return 59
b:
	return e
a:
	*(*int32)(unsafe.Add(f, uint32(l0))) = b
	e = a
	goto b
}
func Fn9001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b int32
	switch l1 + -11 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 4:
		b = 0
		goto a
	case 18:
		goto e
	}
	if l1 != 28 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c != 0 {
		goto b
	}
	return 59
a:
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4481
	return 2
d:
	return 56
c:
	return 55
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4481
	b = -1
	goto a
}
func Fn9004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.M
	var d, e, f, h, a, b, c int32
	d = 11
	switch l1 + -15 {
	case 0:
		c = d
		goto b
	default:
	case 3:
		goto c
	case 7:
		a = 4496
		b = d
		goto a
	}
	e = -1
	f = 4481
	if l1 != 28 {
		a = f
		b = e
		goto a
	}
	h = *(*int32)(unsafe.Add(g, uint32(l0+16)))
	if h == 0 {
		c = 59
		goto b
	}
	a = f
	b = e
a:
	*(*int32)(unsafe.Add(g, uint32(l0))) = a
	c = b
b:
	return c
c:
	a = 4497
	b = 9
	goto a
}
func Fn9005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 33
		goto b
	default:
	case 3, 26:
		a = 34
		b = 4498
		goto a
	}
	c = -1
	d = 4481
	if l1 != 28 {
		a = c
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(f, uint32(l0+16)))
	if g != 0 {
		a = c
		b = d
		goto a
	}
	return 59
b:
	return e
a:
	*(*int32)(unsafe.Add(f, uint32(l0))) = b
	e = a
	goto b
}
func Fn9006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 39
		goto b
	default:
	case 3, 26:
		a = 40
		b = 4499
		goto a
	}
	c = -1
	d = 4481
	if l1 != 28 {
		a = c
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(f, uint32(l0+16)))
	if g != 0 {
		a = c
		b = d
		goto a
	}
	return 59
b:
	return e
a:
	*(*int32)(unsafe.Add(f, uint32(l0))) = b
	e = a
	goto b
}
func Fn9009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 3
		goto b
	default:
	case 2:
		goto c
	case 10:
		a = 7
		b = 4486
		goto a
	}
	c = -1
	d = 4481
	if l1 != 28 {
		a = c
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(f, uint32(l0+16)))
	if g != 0 {
		a = c
		b = d
		goto a
	}
	return 59
b:
	return e
a:
	*(*int32)(unsafe.Add(f, uint32(l0))) = b
	e = a
	goto b
c:
	a = 8
	b = 4487
	goto a
}
func Fn9018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, c int32
	switch l1 + -15 {
	case 0:
		goto a
	default:
	case 2:
		goto b
	}
	if l1 != 28 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if g == 0 {
		c = 59
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4481
	c = -1
d:
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e != 0 {
		goto e
	}
	b = 4484
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	return f
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	return d
e:
	b = 4486
	goto f
}
func Fn9023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, b int32
	switch l1 + -15 {
	case 0:
		b = 0
		goto a
	default:
	case 10:
		goto b
	}
	if l1 != 28 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == 0 {
		b = 59
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4481
	b = -1
a:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4484
	c = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	return 0
}
func Fn9028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 33
		goto b
	default:
	case 3, 4, 26:
		a = 31
		b = 4519
		goto a
	}
	c = -1
	d = 4481
	if l1 != 28 {
		a = c
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(f, uint32(l0+16)))
	if g != 0 {
		a = c
		b = d
		goto a
	}
	return 59
b:
	return e
a:
	*(*int32)(unsafe.Add(f, uint32(l0))) = b
	e = a
	goto b
}
func Fn9033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.M
	var c, e, f, h, a, b, d int32
	c = 33
	switch l1 + -15 {
	case 0:
		d = c
		goto b
	default:
	case 6:
		goto c
	case 9:
		a = 4517
		b = c
		goto a
	}
	e = -1
	f = 4481
	if l1 != 28 {
		a = f
		b = e
		goto a
	}
	h = *(*int32)(unsafe.Add(g, uint32(l0+16)))
	if h == 0 {
		d = 59
		goto b
	}
	a = f
	b = e
a:
	*(*int32)(unsafe.Add(g, uint32(l0))) = a
	d = b
b:
	return d
c:
	a = 4516
	b = c
	goto a
}
func Fn9034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.M
	var c, e, f, h, a, b, d int32
	c = 33
	switch l1 + -15 {
	case 0:
		d = c
		goto b
	default:
	case 6:
		goto c
	case 9:
		a = 4517
		b = c
		goto a
	}
	e = -1
	f = 4481
	if l1 != 28 {
		a = f
		b = e
		goto a
	}
	h = *(*int32)(unsafe.Add(g, uint32(l0+16)))
	if h == 0 {
		d = 59
		goto b
	}
	a = f
	b = e
a:
	*(*int32)(unsafe.Add(g, uint32(l0))) = a
	d = b
b:
	return d
c:
	a = 4521
	b = c
	goto a
}
func Fn9039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 39
		goto b
	default:
	case 3, 26:
		a = 51
		b = 4527
		goto a
	}
	c = -1
	d = 4481
	if l1 != 28 {
		a = c
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(f, uint32(l0+16)))
	if g != 0 {
		a = c
		b = d
		goto a
	}
	return 59
b:
	return e
a:
	*(*int32)(unsafe.Add(f, uint32(l0))) = b
	e = a
	goto b
}
func Fn9041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b int32
	switch l1 + -15 {
	case 0:
		b = 17
		goto a
	default:
	case 12:
		goto c
	}
	if l1 != 28 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c != 0 {
		goto b
	}
	return 59
a:
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4504
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 17
	return 19
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4481
	b = -1
	goto a
}
func Fn9047(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, h, i, c, f, e, j, g, a int32
	b = 1
	h = *(*int32)(unsafe.Add(d, uint32(l0+368)))
	i = *(*int32)(unsafe.Add(d, uint32(l0+364)))
	c = m.T0[i].(func(*base.Module, int32, int32) int32)(m, h, l1)
	d = m.M
	if 65535 < uint32(c) {
		a = b
		goto a
	}
	f = 8
	e = int32(uint32(c) >> (uint(f) % 32))
	if uint32(e+-216) < uint32(f) {
		a = b
		goto a
	}
	if e == 255 {
		goto c
	}
	if e != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(d, uint32(c)+uint32(_consts[157]))))
	if j != 0 {
		goto b
	}
	a = b
a:
	return a
b:
	a = 0
	goto a
c:
	g = 65534
	if c&g == g {
		a = b
		goto a
	}
	goto b
	goto b
}
func Fn9085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var g, c, h, a, d, i, j, o, k, e, l, n, b int32
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l3))))
	if g == 0 {
		n = l1
		goto b
	}
	c = 0
	h = l2 - l1
	if h < 1 {
		b = c
		goto a
	}
	a = l1
	d = l3 + 1
	i = g
	j = h
d:
	o = int32(*(*uint8)(unsafe.Add(f, uint32(a))))
	if o != i&255 {
		b = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	if k == 0 {
		goto c
	}
	e = 1
	l = j + -1
	if l < e {
		b = c
		goto a
	}
	a = a + e
	d = d + e
	i = k
	j = l
	goto d
a:
	return b
b:
	b = base.B2i32(n == l2)
	goto a
c:
	n = a + 1
	goto b
	goto c
}
func Fn9105(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, h, i, e, c, f, g, a int32
	d = 1
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1+3))))
	if -65 < h {
		a = d
		goto a
	}
	i = int32(*(*int8)(unsafe.Add(b, uint32(l1+2))))
	if -65 < i {
		a = d
		goto a
	}
	e = 1
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1+e))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if f != 240 {
		goto b
	}
	return base.B2i32(uint32((c+64)&255) < 208)
a:
	return a
b:
	if -1 < base.I32_extend8_s(c) {
		a = e
		goto a
	}
	if f == 244 {
		goto c
	}
	g = 191
d:
	a = base.B2i32(uint32(g) < uint32(c&255))
	goto a
c:
	g = 143
	goto d
}
func Fn9120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var f, c, g, a, e, h, i, o, p, j, k, l, n, b int32
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l3))))
	if f == 0 {
		n = l1
		goto b
	}
	c = 0
	g = l2 - l1
	if g < 2 {
		b = c
		goto a
	}
	a = l1
	e = l3 + 1
	h = f
	i = g
d:
	o = int32(*(*uint8)(unsafe.Add(d, uint32(a+1))))
	if o != 0 {
		b = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if p != h&255 {
		b = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if j == 0 {
		goto c
	}
	k = 2
	l = i + -2
	if l < k {
		b = c
		goto a
	}
	a = a + k
	e = e + 1
	h = j
	i = l
	goto d
a:
	return b
b:
	b = base.B2i32(n == l2)
	goto a
c:
	n = a + 2
	goto b
	goto c
}
func Fn9134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, d, e, h, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(c) {
		goto a
	}
	b = c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(l4) <= uint32(d) {
		goto c
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + e
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + e
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(h)
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(g) < uint32(l2) {
		b = g
		goto b
	}
a:
	return 0
c:
	if d != l4 {
		goto a
	}
	return 2
}
func Fn9148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var f, c, g, a, e, h, i, o, p, j, k, l, n, b int32
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l3))))
	if f == 0 {
		n = l1
		goto b
	}
	c = 0
	g = l2 - l1
	if g < 2 {
		b = c
		goto a
	}
	a = l1
	e = l3 + 1
	h = f
	i = g
d:
	o = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if o != 0 {
		b = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(d, uint32(a+1))))
	if p != h&255 {
		b = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if j == 0 {
		goto c
	}
	k = 2
	l = i + -2
	if l < k {
		b = c
		goto a
	}
	a = a + k
	e = e + 1
	h = j
	i = l
	goto d
a:
	return b
b:
	b = base.B2i32(n == l2)
	goto a
c:
	n = a + 2
	goto b
	goto c
}
func Fn9167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, c, h, d, e, i, f int32
	g = m.G0
	a = g - 16
	m.G0 = a
	if -1 < l2 {
		d = 1000
		e = base.I32_div_u_s(l2, d)
		*(*int64)(unsafe.Add(b, uint32(a))) = base.I64_extend_i32_u(e)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = (l2 - e*d) * 1000000
		i = Fn9291(m, l0, l1, a, 0)
		b = m.M
		f = i
	} else {
		c = 0
		h = Fn9291(m, l0, l1, c, c)
		b = m.M
		f = h
	}
	m.G0 = a + 16
	return f
}
func Fn9175(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, a, g, h int32
	var c, d, e int64
	_ = g
	f = m.G0
	a = f - 16
	m.G0 = a
	if l0 == 0 {
	} else {
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = 0
		g = Fn9195(m, 0, 1000, a+8)
		b = m.M
		c = *(*int64)(unsafe.Add(b, uint32(a)+8))
		d = 1000000000
		e = base.I64_div_u_s(c, d)
		*(*int64)(unsafe.Add(b, uint32(l0))) = e
		h = base.I32_div_u_s(base.I32_wrap_i64(c-e*d), int32(1000))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = base.I64_extend_i32_u(h)
	}
	m.G0 = a + 16
	return 0
}
func Fn9183(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	c := m.M
	var f, a, b, d int32
	var g, e int64
	f = m.G0
	a = f - 16
	m.G0 = a
	b = Fn9210(m, l0, l1, l2&255, a+8)
	c = m.M
	if b == 0 {
		g = *(*int64)(unsafe.Add(c, uint32(a)+8))
		e = g
	} else {
		if b == 76 {
			d = 70
		} else {
			d = b
		}
		*(*int32)(unsafe.Add(c, _consts[40])) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn9186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, d, g, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	c = Fn9208(m, l0, a+8, 1, a+4)
	b = m.M
	if c == 0 {
		g = *(*int32)(unsafe.Add(b, uint32(a)+4))
		e = g
	} else {
		if c == 76 {
			d = 8
		} else {
			d = c
		}
		*(*int32)(unsafe.Add(b, _consts[40])) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn9189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, d, g, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	c = Fn9213(m, l0, a+8, 1, a+4)
	b = m.M
	if c == 0 {
		g = *(*int32)(unsafe.Add(b, uint32(a)+4))
		e = g
	} else {
		if c == 76 {
			d = 8
		} else {
			d = c
		}
		*(*int32)(unsafe.Add(b, _consts[40])) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn9264(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, z, i, e, A, B, f, C, g, D, n, h, E, j, c, o int32
	var p, q, r, k, s, t, u, l, v, w, F, d, x, G, H, y int32
	_ = H
	a = *(*int32)(unsafe.Add(b, _consts[158]))
	if l0 != 0 {
		goto e
	}
	z = Fn9540(m, a)
	b = m.M
	i = z + 1
	e = Fn9577(m, i)
	b = m.M
	if e == 0 {
		goto c
	}
	if i == 0 {
		goto c
	}
	base.MemoryCopy(m, e, a, i)
c:
	if e != 0 {
		y = e
		goto d
	}
	A = 0
	*(*int32)(unsafe.Add(b, _consts[40])) = 48
	return A
d:
	return y
e:
	if a&3 == 0 {
		c = a
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if B != 0 {
		goto f
	}
	x = a - a
g:
	if !(uint32(x+1) <= uint32(l1)) {
		G = 0
		*(*int32)(unsafe.Add(b, _consts[40])) = 68
		return G
	}
	H = Fn9535(m, l0, a)
	b = m.M
	y = l0
	goto d
b:
	x = d - a
	goto g
a:
	o = c + -5
	p = c + -4
h:
	q = 4
	r = o + q
	k = p + q
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = k
		goto h
	}
	u = r
	l = k
i:
	v = 1
	w = u + v
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if F != 0 {
		u = w
		l = l + v
		goto i
	}
	d = w
	goto b
f:
	f = a + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if C == 0 {
		d = f
		goto b
	}
	g = a + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D == 0 {
		d = g
		goto b
	}
	n = 3
	h = a + n
	if h&n == 0 {
		c = h
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E == 0 {
		d = h
		goto b
	}
	j = a + 4
	if j&3 != 0 {
		d = j
		goto b
	}
	c = j
	goto a
}
func Fn9266(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, d, e, h, i, c, j, f int32
	g = m.G0
	a = g - 32
	m.G0 = a
	d = Fn9199(m, l0, a+8)
	b = m.M
	if d != 0 {
		c = d
		goto a
	}
	e = 59
	h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+8)))
	if h != 2 {
		c = e
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+16)))
	if i&36 != 0 {
		c = e
		goto a
	}
	f = 1
b:
	m.G0 = a + 32
	return f
a:
	j = 0
	*(*int32)(unsafe.Add(b, _consts[40])) = c
	f = j
	goto b
}
func Fn9297(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c int32
	if l0 == 0 {
		return base.MemorySize(m) * 65536
	}
	a = 65536
	b = base.I32_div_u_s(l0, a)
	if l0-b*a != 0 {
		goto a
	}
	if l0 <= -1 {
		goto a
	}
	c = base.MemoryGrow(m, b)
	d = m.M
	if c != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(d, _consts[40])) = 48
	return -1
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return c * 65536
}
func Fn9321(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, c, a, d, g, e, h int32
	_ = h
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = int32(uint32(l0) >> 24)
	d = 255
	*(*int32)(unsafe.Add(b, uint32(a))) = l0 & d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = int32(uint32(l0)>>(uint(c)%32)) & d
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = int32(uint32(l0)>>8) & d
	g = m.G0
	e = g - c
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = a
	h = Fn9516(m, 19950336, c, 16933334, a)
	b = m.M
	m.G0 = e + c
	m.G0 = a + 16
	return 19950336
}
func Fn9366(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, c, g, d, e, h, k, i, j, l int32
	_ = l
b:
	f = 0
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = a & 2147483647
	if c == 1 {
		goto c
	}
	g = a + -1
d:
	if c == 2147483647 {
		goto e
	}
	d = g
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == a {
		goto g
	}
	h = e
h:
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e != a {
		goto b
	}
	if d != 0 {
		goto a
	}
	if k != 0 {
		goto i
	}
	if -1 < a {
		goto a
	}
i:
	i = 2147483647
	if uint32(c) < uint32(i) {
		goto j
	}
	j = i
k:
	l = Fn9567(m, l0, j, 0)
	b = m.M
a:
	return 0
c:
	g = f
	goto d
e:
	d = f
	goto f
g:
	h = d
	goto h
j:
	j = c
	goto k
}
func Fn9377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, ac, u, v, w, x, j, k, y, l, c, z, A, B, C int64
	var D, E, F, G, H, I, ad, d, J, ae, e, n, K, af, f, o int32
	var L, ag, g, b, N, p, O, q, P, Q, R, r, S, h, T, ah int32
	var U, V, W, X, i, ai, Y, Z, aj, aa, s, ak, ab int32
	_ = ad
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(t+-67908586878892801) < 18310926899920143615 {
		goto c
	}
	D = l1 + 32
	E = l1 + 36
	F = l1 + 40
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
d:
	if E == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
e:
	if F == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 19553046
f:
	ac = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	u = t + ac
	G = -1
	if uint64(u+-67908586878892801) < 18310926899920143615 {
		s = G
		goto a
	}
	H = 3
	v = u + -951868800
	w = 86400
	x = base.I64_div_s(v, w)
	j = v - x*w
	k = j>>63 + x
	y = 146097
	l = base.I64_div_s(k, y)
	c = k - l*y
	I = base.I32_wrap_i64(c)
	ad = base.B2i32(c < 0)
	if c < 0 {
		goto g
	}
	d = I
h:
	J = 36524
	ae = base.I32_div_u_s(d, J)
	if uint32(d+-146096) < uint32(J) {
		goto i
	}
	e = ae
j:
	n = e*-36524 + d
	K = 1461
	af = base.I32_div_s(n, K)
	if uint32(n+-36525) < uint32(K) {
		goto k
	}
	f = af
l:
	o = f*-1461 + n
	L = 365
	ag = base.I32_div_s(o, L)
	if uint32(o+-1460) < uint32(L) {
		goto m
	}
	g = ag
n:
	b = g*-365 + o
	z = base.I64_rem_s(k+3, int64(7))
	A = 32
	if c < 0 {
		goto o
	}
	B = l
p:
	N = 0
	if g != 0 {
		p = N
		goto b
	}
	if f != 0 {
		p = 1
		goto b
	}
	p = base.B2i32(e == 0)
b:
	O = 31
	if b < O {
		h = N
		T = b
		goto q
	}
	q = 0
	P = O
	Q = b
r:
	R = q + 1
	r = Q - P
	S = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[159]))))
	if S <= r {
		q = R
		P = S
		Q = r
		goto r
	}
	h = R
	T = r
q:
	ah = base.B2i32(9 < uint32(h))
	C = B*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(ah)
	if uint64(C+-2147483548) < 18446744069414584320 {
		s = G
		goto a
	}
	if b < 306 {
		goto s
	}
	U = b + -306
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = U
	V = base.I32_wrap_i64(z)
	if z < 0 {
		goto u
	}
	W = V
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = T + 1
	X = base.I32_wrap_i64(j)
	if j < 0 {
		goto w
	}
	i = X
x:
	ai = base.I32_div_u_s(i, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(C) + 100
	Y = 60
	Z = base.I32_div_u_s(i, Y)
	aj = base.I32_rem_u_s(Z, Y)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aj
	if 9 < uint32(h) {
		goto y
	}
	aa = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aa + h
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - Z*60
	s = 0
a:
	if -1 < s {
		ab = l1
		goto A
	}
c:
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = 61
	ab = ak
A:
	return ab
g:
	d = I + 146097
	goto h
i:
	e = H
	goto j
k:
	f = 24
	goto l
m:
	g = H
	goto n
o:
	B = (l<<(uint(A)%64) + -4294967296) >> (uint(A) % 64)
	goto p
s:
	U = b + p + 59
	goto t
u:
	W = V + 7
	goto v
w:
	i = X + 86400
	goto x
y:
	aa = -10
	goto z
}
func Fn9406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var h, a, i, b, e, f, d, g int32
	h = *(*int32)(unsafe.Add(c, _consts[129]))
	if h != 0 {
	} else {
		*(*int32)(unsafe.Add(c, _consts[129])) = 19950300
	}
	a = 0
	for {
		i = *(*int32)(unsafe.Add(c, uint32(l1+a)))
		if i != 0 {
			a = a + 4
			continue
		}
		break
		break
	}
	b = (a + 0) >> 2
	if uint32(l2) <= uint32(b) {
		if l2 == 0 {
		} else {
			d = l2 + -1
			if d == 0 {
			} else {
				g = d << 2
				if g == 0 {
				} else {
					base.MemoryCopy(m, l0, l1, g)
				}
			}
			*(*int32)(unsafe.Add(c, uint32(l0+d<<2))) = 0
		}
		return b
	}
	e = b + 1
	if e == 0 {
	} else {
		f = e << 2
		if f == 0 {
		} else {
			base.MemoryCopy(m, l0, l1, f)
		}
	}
	return b
}
func Fn9464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, d, e, g, c int32
	f = m.G0
	a = f - 16
	m.G0 = a
	d = -1
	if d < l2 {
		e = Fn9208(m, l0, l1, l2, a+12)
		b = m.M
		if e == 0 {
			g = *(*int32)(unsafe.Add(b, uint32(a)+12))
			c = g
		} else {
			*(*int32)(unsafe.Add(b, _consts[40])) = e
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(b, _consts[40])) = 28
		c = d
	}
	m.G0 = a + 16
	return c
}
func Fn9467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, d, e, f, h, c int32
	g = m.G0
	a = g - 16
	m.G0 = a
	d = -1
	if d < l2 {
		e = 0
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
		f = Fn9213(m, l0, l1, l2, a+12)
		b = m.M
		if f == e {
			h = *(*int32)(unsafe.Add(b, uint32(a)+12))
			c = h
		} else {
			*(*int32)(unsafe.Add(b, _consts[40])) = f
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(b, _consts[40])) = 28
		c = d
	}
	m.G0 = a + 16
	return c
}
func Fn9482(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, o, f, g, h, p, i, c, j, k, q, l, d, e, n int32
	_ = o
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	o = base.B2i32(a == 114)
	if a == 114 {
		f = 67108864
	} else {
		f = 268435456
	}
	g = 43
	h = Fn9533(m, l0, g)
	b = m.M
	p = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if p == g {
		i = h
	} else {
		i = 0
	}
	if i != 0 {
		c = 335544320
	} else {
		c = f
	}
	j = 120
	k = Fn9533(m, l0, j)
	b = m.M
	q = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if q == j {
		l = k
	} else {
		l = 0
	}
	if l != 0 {
		d = c | 16384
	} else {
		d = c
	}
	if a == 114 {
		e = d
	} else {
		e = d | 4096
	}
	if a == 119 {
		n = e | 32768
	} else {
		n = e
	}
	return n | base.B2i32(a == 97)
}
func Fn9483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, i, v, P, f, j, Q, w, x, y, k, z, l, A, B, g int32
	var C, R, D, E, S, e, T, F, U, n, V, o, p, G, W, q int32
	var H, I, X, Y, c, Z, d, aa, ab, ac, b, J, ad, ae, r, s int32
	var af, ag, ah, K, ai, L, N, aj, ak, h, O, t int32
	_, _, _ = T, ag, ai
	u = 16938844
	i = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	v = 4
	P = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if P == i&255 {
		z = u
		l = v
		goto e
	}
	f = u
	j = v
f:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	w = Q ^ i&255*16843009
	x = -2139062144
	if (16843008-w|w)&x != x {
		A = f
		B = j
		goto g
	}
	y = f + 4
	k = j + -4
	if 3 < uint32(k) {
		f = y
		j = k
		goto f
	}
	z = y
	l = k
e:
	if l == 0 {
		goto a
	}
	A = z
	B = l
g:
	g = A
	C = B
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if R != i&255 {
		goto i
	}
	E = g
j:
	if E == 0 {
		S = 0
		*(*int32)(unsafe.Add(a, _consts[40])) = 28
		return S
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	T = base.B2i32(e == 114)
	if e == 114 {
		goto k
	}
	F = 268435456
l:
	U = Fn9532(m, l1, 43)
	a = m.M
	if U != 0 {
		goto m
	}
	n = F
n:
	V = Fn9532(m, l1, 120)
	a = m.M
	if V != 0 {
		goto o
	}
	o = n
p:
	if e == 114 {
		goto q
	}
	p = o | 4096
r:
	if e == 119 {
		goto s
	}
	G = p
t:
	W = m.G0
	q = W - 16
	m.G0 = q
	H = Fn9258(m, l0, q+12, 19949976, 19949980, 1)
	a = m.M
	I = -1
	if H != I {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 44
	c = I
v:
	m.G0 = q + 16
	if c < 0 {
		t = 0
		goto b
	}
	Z = m.G0
	d = Z - 32
	m.G0 = d
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	ab = Fn9529(m, 16938844, aa, 4)
	a = m.M
	if ab != 0 {
		goto w
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = 28
	h = ac
c:
	m.G0 = d + 32
	if h != 0 {
		t = h
		goto b
	}
	Fn9293(m)
	a = m.M
	O = Fn9197(m, c)
	a = m.M
	if O != 0 {
		goto x
	}
y:
	t = 0
b:
	return t
a:
	E = 0
	goto j
i:
	D = C + -1
	if D != 0 {
		g = g + 1
		C = D
		goto h
	}
	goto a
k:
	F = 67108864
	goto l
m:
	n = 335544320
	goto n
o:
	o = n | 16384
	goto p
q:
	p = o
	goto r
s:
	G = p | 32768
	goto t
u:
	X = *(*int32)(unsafe.Add(a, _consts[132]))
	Y = Fn9234(m, H, X, G|base.B2i32(e == 97))
	a = m.M
	c = Y
	goto v
w:
	b = Fn9577(m, 1160)
	a = m.M
	if b == 0 {
		h = 0
		goto c
	}
	J = 0
	base.MemoryFill(m, b, J, int32(128))
	ad = Fn9532(m, l1, 43)
	a = m.M
	if ad != 0 {
		s = J
		goto z
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ae == 114 {
		goto A
	}
	r = 4
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = r
z:
	af = Fn9532(m, l1, 101)
	a = m.M
	if af == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	ag = Fn9165(m, c, 2, d+16)
	a = m.M
C:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ah != 97 {
		N = s
		goto D
	}
	K = Fn9165(m, c, 3, 0)
	a = m.M
	if K&1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K | 1
	ai = Fn9165(m, c, 4, d)
	a = m.M
E:
	L = s | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = L
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 136
	if N&8 != 0 {
		goto d
	}
	aj = Fn9266(m, c)
	a = m.M
	if aj == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 10
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4602
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 4604
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4605
	ak = Fn9506(m, b)
	a = m.M
	h = ak
	goto c
A:
	r = 8
	goto B
x:
	*(*int32)(unsafe.Add(a, _consts[40])) = O
	goto y
}
func Fn9496(m *base.Module, l0 int32) {
	a := m.M
	var e, c, b, f, d, g, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
b:
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = b
	return
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[120]))
	if f == 19951440 {
		goto d
	}
	d = 19951440
	*(*int32)(unsafe.Add(a, _consts[120])) = d
	g = 0
	*(*int32)(unsafe.Add(a, _consts[161])) = g
	*(*int32)(unsafe.Add(a, _consts[162])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[163])) = 16777216
	h = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[165])) = h
	*(*int32)(unsafe.Add(a, _consts[124])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[166])) = d
	*(*int32)(unsafe.Add(a, _consts[167])) = d
d:
	*(*int32)(unsafe.Add(a, _consts[168])) = b
	goto a
}
func Fn9511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, c int32
	b = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	if l2 != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e | 64
	c = 0
d:
	return c
c:
	if 1 < uint32(l2) {
		c = b
		goto d
	}
	if l1 == 0 {
		goto b
	}
	if uint32(l3) < 8 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l3 + -8
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1 + 8
b:
	if l2 != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 10
	goto a
}
func Fn9523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g int32
	var h int64
	d = m.G0
	a = d - 128
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	c = -1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = base.I64_extend_i32_s(l0 - l0)
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = c
	h = Fn9522(m, a, l2, 1, 4294967295)
	b = m.M
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(a)+4))
		f = *(*int32)(unsafe.Add(b, uint32(a)+40))
		g = *(*int32)(unsafe.Add(b, uint32(a)+104))
		*(*int32)(unsafe.Add(b, uint32(l1))) = l0 + (e - f) + g
	}
	m.G0 = a + 128
	return base.I32_wrap_i64(h)
}
func Fn9524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g int32
	var h int64
	d = m.G0
	a = d - 128
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	c = -1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = base.I64_extend_i32_s(l0 - l0)
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = c
	h = Fn9522(m, a, l2, 1, 2147483648)
	b = m.M
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(a)+4))
		f = *(*int32)(unsafe.Add(b, uint32(a)+40))
		g = *(*int32)(unsafe.Add(b, uint32(a)+104))
		*(*int32)(unsafe.Add(b, uint32(l1))) = l0 + (e - f) + g
	}
	m.G0 = a + 128
	return base.I32_wrap_i64(h)
}
func Fn9534(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, a, j, g, h, i, b, k, c, d int32
	f = int32(*(*uint8)(unsafe.Add(e, uint32(l1))))
	a = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if a == 0 {
		c = f
		d = a
		goto a
	}
	if a != f&255 {
		c = f
		d = a
		goto a
	}
	j = 1
	g = l0 + j
	h = l1 + j
b:
	i = int32(*(*uint8)(unsafe.Add(e, uint32(h))))
	b = int32(*(*uint8)(unsafe.Add(e, uint32(g))))
	if b == 0 {
		c = i
		d = b
		goto a
	}
	k = 1
	if b == i&255 {
		g = g + k
		h = h + k
		goto b
	}
	c = i
	d = b
a:
	return d - c&255
}
func Fn9539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var n, o, p, q, D, E, a, F, e, G, f, H, r, g, I, h int32
	var c, s, t, u, v, i, w, x, y, j, z, A, J, d, k, l int32
	var K, B, C int32
	n = *(*int32)(unsafe.Add(b, _consts[129]))
	if n != 0 {
		p = n
		goto d
	}
	o = 19950300
	*(*int32)(unsafe.Add(b, _consts[129])) = o
	p = o
d:
	if 76 < uint32(l0) {
		goto e
	}
	q = l0
f:
	D = int32(*(*uint16)(unsafe.Add(b, uint32(q<<1)+uint32(_consts[169]))))
	E = *(*int32)(unsafe.Add(b, uint32(p)+20))
	a = Fn9396(m, D+19551316, E)
	b = m.M
	if a&3 == 0 {
		c = a
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if F != 0 {
		goto g
	}
	k = a - a
h:
	if uint32(k) < uint32(l2) {
		goto i
	}
	if l2 == 0 {
		C = 68
		goto c
	}
	l = l2 + -1
	if l == 0 {
		goto j
	}
	base.MemoryCopy(m, l1, a, l)
j:
	K = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+l))) = uint8(K)
	return 68
c:
	return C
i:
	B = k + 1
	if B == 0 {
		goto k
	}
	base.MemoryCopy(m, l1, a, B)
k:
	C = 0
	goto c
e:
	q = 0
	goto f
b:
	k = d - a
	goto h
a:
	s = c + -5
	t = c + -4
l:
	u = 4
	v = s + u
	i = t + u
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = i
		goto l
	}
	y = v
	j = i
m:
	z = 1
	A = y + z
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if J != 0 {
		y = A
		j = j + z
		goto m
	}
	d = A
	goto b
g:
	e = a + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if G == 0 {
		d = e
		goto b
	}
	f = a + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if H == 0 {
		d = f
		goto b
	}
	r = 3
	g = a + r
	if g&r == 0 {
		c = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if I == 0 {
		d = g
		goto b
	}
	h = a + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
}
func Fn9557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, i, f, h, o, b, p, j, q, r, s, t, u, c, v, w int32
	var x, y, z, g, k, d, A, l, B, C, D, E, F, e, G, H int32
	n = 0
	if l2 == n {
		g = n
		k = l0
		goto a
	}
	i = l1
	f = l2
	h = l0
e:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if o != 0 {
		goto f
	}
	b = 0
	if f == b {
		goto b
	}
	p = f & 7
	if p == 0 {
		t = h
		u = f
		goto g
	}
	j = h
	q = p
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	r = j + 4
	s = q + -1
	if s != 0 {
		j = r
		q = s
		goto h
	}
	t = r
	u = f & -8
g:
	if uint32(f) < 8 {
		goto b
	}
	c = t
	v = u
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c+28))) = b
	*(*int32)(unsafe.Add(a, uint32(c+24))) = b
	*(*int32)(unsafe.Add(a, uint32(c+20))) = b
	*(*int32)(unsafe.Add(a, uint32(c+16))) = b
	*(*int32)(unsafe.Add(a, uint32(c+12))) = b
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	w = v + -8
	if w != 0 {
		c = c + 32
		v = w
		goto i
	}
b:
	return l0
a:
	d = 0
	if g == d {
		goto c
	}
	A = g & 7
	if A == 0 {
		E = k
		F = g
		goto j
	}
	l = k
	B = A
k:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	C = l + 4
	D = B + -1
	if D != 0 {
		l = C
		B = D
		goto k
	}
	E = C
	F = g & -8
j:
	if uint32(g) < 8 {
		goto c
	}
	e = E
	G = F
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d
	*(*int32)(unsafe.Add(a, uint32(e+24))) = d
	*(*int32)(unsafe.Add(a, uint32(e+20))) = d
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	*(*int32)(unsafe.Add(a, uint32(e+4))) = d
	H = G + -8
	if H != 0 {
		e = e + 32
		G = H
		goto l
	}
c:
	return l0
d:
	g = 0
	k = y
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	x = 4
	y = h + x
	z = f + -1
	if z != 0 {
		i = i + x
		f = z
		h = y
		goto e
	}
	goto d
	goto d
}
func Fn9560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, u, n, d, e, o, f, g, p, v, q, h, r, i, s, j int32
	var k, t, w, l, b, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		i = l0
		goto b
	}
	d = l0
	e = n
d:
	if e == 0 {
		goto e
	}
	o = l1 + -4
f:
	f = o + 4
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto g
	}
	if g != e {
		o = f
		goto f
	}
g:
	if g != 0 {
		goto h
	}
	p = 0
i:
	q = p
j:
	if q != 0 {
		i = d
		goto b
	}
	h = d + 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		d = h
		e = r
		goto d
	}
	i = h
b:
	return (i - l0) >> 2
a:
	b = 0
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0+b)))
	if x != 0 {
		b = b + 4
		goto k
	}
	return (b + 0) >> 2
c:
	if c == 0 {
		goto l
	}
	s = l0 + -4
m:
	j = s + 4
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto n
	}
	if k != c {
		s = j
		goto m
	}
n:
	if k != 0 {
		goto o
	}
	t = 0
p:
	l = t
q:
	if l == 0 {
		goto a
	}
	return (l - l0) >> 2
e:
	v = Fn9555(m, l1)
	a = m.M
	q = l1 + v<<2
	goto j
h:
	p = f
	goto i
l:
	w = Fn9555(m, l0)
	a = m.M
	l = l0 + w<<2
	goto q
o:
	t = j
	goto p
}
func Fn9561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, d, o, w, e, p, f, b, x, q, r, y, s, g int32
	var t, z, h, u, i, v, A, j, k, B int32
	if l0 != 0 {
		c = l0
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l != 0 {
		c = l
		goto a
	}
	return 0
a:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		f = c
		goto b
	}
	d = c
	o = n
f:
	w = Fn9552(m, l1, o)
	a = m.M
	if w == 0 {
		f = d
		goto b
	}
	e = d + 4
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p != 0 {
		d = e
		o = p
		goto f
	}
	f = e
b:
	b = c + (f-c)>>2<<2
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == 0 {
		q = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = q
		return q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s == 0 {
		i = b
		goto d
	}
	g = b
	t = s
h:
	z = Fn9552(m, l1, t)
	a = m.M
	if z != 0 {
		i = g
		goto d
	}
	h = g + 4
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u != 0 {
		g = h
		t = u
		goto h
	}
	i = h
d:
	j = (i - b) >> 2
e:
	k = b + j<<2
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B != 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = k + 4
		return b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return b
c:
	A = Fn9555(m, b)
	a = m.M
	j = A
	goto e
g:
	v = Fn9552(m, b, r)
	a = m.M
	if v == 0 {
		goto c
	}
	j = (v - b) >> 2
	goto e
}
func Fn9582(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var c int64
	var d, e, a, b, g int32
	if l0 != 0 {
		c = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
		d = base.I32_wrap_i64(c)
		if uint32(l1|l0) < 65536 {
			a = d
		} else {
			if base.I32_wrap_i64(int64(uint64(c)>>32)) != 0 {
				e = -1
			} else {
				e = d
			}
			a = e
		}
	} else {
		a = 0
	}
	b = Fn9578(m, a)
	f = m.M
	if b == 0 {
	} else {
		g = int32(*(*uint8)(unsafe.Add(f, uint32(b+-4))))
		if g&3 == 0 {
		} else {
			if a == 0 {
			} else {
				base.MemoryFill(m, b, int32(0), a)
			}
		}
	}
	return b
}
func Fn9585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, n, v, w, o, x, g, j, c, L, e, h, f, p, y, z int32
	var A, B, C, b, i, q, N, O, k, D, E, P, Q, F, R, d int32
	var r, s, G, H, I, J, S, t, u, l int32
	if l1 != 16 {
		goto e
	}
	K = Fn9578(m, l2)
	a = m.M
	u = K
f:
	if u != 0 {
		goto g
	}
	return 48
a:
	return l
e:
	n = 28
	if l1&3 != 0 {
		l = n
		goto a
	}
	v = int32(uint32(l1) >> 2)
	if v == 0 {
		l = n
		goto a
	}
	if 1 < uint32(base.I32_popcnt(v)) {
		l = n
		goto a
	}
	if !(uint32(l2) <= uint32(-64-l1)) {
		return 48
	}
	w = 16
	if uint32(w) < uint32(l1) {
		goto h
	}
	o = w
i:
	x = 16
	if uint32(x) < uint32(o) {
		goto j
	}
	g = x
k:
	if g&(g+-1) != 0 {
		goto l
	}
	c = g
m:
	if uint32(l2) < uint32(-64-c) {
		goto n
	}
	L = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = 48
	t = L
b:
	u = t
	goto f
h:
	o = l1
	goto i
l:
	j = 32
o:
	if uint32(j) < uint32(g) {
		j = j << 1
		goto o
	}
	c = j
	goto m
j:
	g = o
	goto k
n:
	if uint32(l2) < 11 {
		goto p
	}
	e = (l2 + 19) & -16
q:
	h = Fn9578(m, c+e+12)
	a = m.M
	if h == 0 {
		t = 0
		goto b
	}
	f = h + -8
	if (c+-1)&h != 0 {
		goto r
	}
	d = f
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&3 == 0 {
		goto d
	}
	s = r & -8
	if uint32(s) <= uint32(e+16) {
		goto d
	}
	G = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e | r&G | 2
	H = d + e
	I = s - e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = I | 3
	J = d + s
	S = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = S | G
	Fn9584(m, H, I)
	a = m.M
d:
	t = d + 8
	goto b
p:
	e = 16
	goto q
r:
	p = h + -4
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	z = -8
	A = 0
	B = (h+c+-1)&(A-c) + z
	if 15 < uint32(B-f) {
		goto s
	}
	C = c
t:
	b = B + C
	i = b - f
	q = y&z - i
	if y&3 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N + i
	d = b
	goto c
s:
	C = A
	goto t
u:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = 1
	D = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q | O&k | D
	E = b + q
	P = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = P | k
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i | Q&k | D
	F = f + i
	R = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = R | k
	Fn9584(m, f, i)
	a = m.M
	d = b
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	l = 0
	goto a
}
func Fn9588(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	j := m.M
	var a, c, d, b, e, f, g, h, i int64
	a = 32
	c = int64(uint64(l3) >> (uint(a) % 64))
	d = int64(uint64(l1) >> (uint(a) % 64))
	b = 4294967295
	e = l3 & b
	f = l1 & b
	g = e * f
	h = int64(uint64(g)>>(uint(a)%64)) + e*d
	i = h&b + c*f
	*(*int64)(unsafe.Add(j, uint32(l0)+8)) = l4*l1 + l2*l3 + c*d + int64(uint64(h)>>(uint(a)%64)) + int64(uint64(i)>>(uint(a)%64))
	*(*int64)(unsafe.Add(j, uint32(l0))) = i<<(uint(a)%64) | g&b
	return
}
func Fn9594(m *base.Module, l0 float64, l1 int32) float64 {
	var a, b, c, g, d, e, h float64
	var i, f int32
	if l1&1 != 0 {
		a = l0
	} else {
		a = float64(1)
	}
	if uint32(l1+1) < 3 {
		e = a
	} else {
		b = l0
		c = a
		i = l1
		for {
			g = base.F64_mul(b, b)
			f = base.I32_div_s(i, int32(2))
			if f&1 != 0 {
				d = base.F64_mul(g, c)
			} else {
				d = c
			}
			if 2 < uint32(f+1) {
				b = g
				c = d
				i = f
				continue
			}
			break
			break
		}
		e = d
	}
	if l1 < 0 {
		h = base.F64_div(float64(1), e)
	} else {
		h = e
	}
	return h
}
