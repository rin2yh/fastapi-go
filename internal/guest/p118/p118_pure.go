//go:build !arm64 && !amd64

package p118

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "github.com/rin2yh/fastapi-go/internal/guest/p117"
	"math"
	"unsafe"
)

func Fn50(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, f, g, h, d int32
	c = 0
	e = m.G0
	a = e - 48
	m.G0 = a
	f = Fn515(m, l1, a+4, c)
	b = m.M
	if f < c {
		d = c
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+4))
		h = *(*int32)(unsafe.Add(b, uint32(a)+12))
		m.Host.Send(m, g, h)
		b = m.M
		Fn514(m, a+4)
		b = m.M
		d = 20199788
	}
	m.G0 = a + 48
	return d
}
func Fn59(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn3049(m, l0, x, 0, 16938035, 0)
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
	Fn2143(m, d)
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
func Fn60(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var o, a, E, g, F, h, G, p, i, H, j, c, q, r, s, t int32
	var k, u, v, w, l, x, y, I, d, z, A, B, e, n, C, D int32
	var f int32
	o = -1
	a = Fn3113(m, l0, 0)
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
	e = Fn3049(m, a, B, 0, 16938035, 0)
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
	Fn2143(m, e)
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
func Fn75(m *base.Module, l0 int32) int32 {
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
func Fn133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, e, D, f, E, k, g, F, h, c, l, n, o, p, i, q int32
	var r, s, j, t, u, G, d, v, w, b, H, I, x, y, z, A int32
	var B int32
	if l1&3 == 0 {
		c = l1
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if C != 0 {
		goto e
	}
	v = l1 - l1
f:
	w = 0
	b = Fn3049(m, l1, v, 1, w, w)
	a = m.M
	if b == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	x = Fn1566(m, I, b)
	a = m.M
	if x < 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	if x <= -1 {
		goto g
	}
	return b
c:
	return 0
b:
	v = d - l1
	goto f
a:
	l = c + -5
	n = c + -4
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
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if G != 0 {
		s = u
		j = j + t
		goto i
	}
	d = u
	goto b
e:
	e = l1 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if D == 0 {
		d = e
		goto b
	}
	f = l1 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if E == 0 {
		d = f
		goto b
	}
	k = 3
	g = l1 + k
	if g&k == 0 {
		c = g
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if F == 0 {
		d = g
		goto b
	}
	h = l1 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
	goto a
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
	goto c
}
func Fn157(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	z = Fn5017(m, y, 16926522, 16985766, c)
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
	A = Fn481(m, l0, n, 0)
	a = m.M
	g = o
	b = A
f:
	if b != 0 {
		goto g
	}
	C = Fn4116(m)
	a = m.M
	if C == 0 {
		goto h
	}
	Fn489(m, l1)
	a = m.M
	k = 0
b:
	u = k
e:
	m.G0 = c + 16
	return u
a:
	B = Fn476(m, l0, n, 0)
	a = m.M
	g = p
	b = B
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g & 32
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
	j = Fn80(m, b, l2, g, h, i, b, l4)
	a = m.M
	if j == i {
		t = i
		goto j
	}
	G = Fn82(m, j)
	a = m.M
	Fn81(m, j)
	a = m.M
	t = G
j:
	Fn460(m, b)
	a = m.M
	k = t
	goto b
h:
	D = Fn4136(m)
	a = m.M
	k = 0
	goto b
}
func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 20199788
	r = m.G0
	f = r - e
	m.G0 = f
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	t = Fn5017(m, s, 16926522, 16985915, c)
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
	b = Fn465(m, l0, l2, l4, l5)
	a = m.M
	if b != 0 {
		goto h
	}
	u = Fn4116(m)
	a = m.M
	if u == 0 {
		goto i
	}
	Fn489(m, l1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g & 32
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
	x = Fn3168(m, l1, 16999356)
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
	l = Fn3051(m, 16966911)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+2288))) = l
	if l == 0 {
		goto c
	}
	h = Fn80(m, b, l3, g, 15, l7, b, l8)
	a = m.M
	if h == 0 {
		goto c
	}
	n = Fn82(m, h)
	a = m.M
	Fn81(m, h)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if y == 0 {
		i = n
		goto d
	}
	i = n
d:
	Fn460(m, b)
	a = m.M
	j = i
	goto b
i:
	v = Fn4136(m)
	a = m.M
	j = 0
	goto b
c:
	i = 0
	goto d
}
func Fn446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 20199788
	w = m.G0
	i = w - h
	m.G0 = i
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	y = Fn5017(m, x, 16926522, 16985915, c)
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
	b = Fn465(m, l0, l2, l4, l5)
	a = m.M
	if b != 0 {
		goto h
	}
	z = Fn4116(m)
	a = m.M
	if z == 0 {
		goto i
	}
	Fn489(m, l1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j & 32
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
	C = Fn3168(m, l1, 16999356)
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
	p = Fn3051(m, 16966911)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+2288))) = p
	if p == 0 {
		goto a
	}
	k = Fn80(m, b, l3, j, 15, l7, b, l9)
	a = m.M
	if k == 0 {
		goto a
	}
	d = Fn82(m, k)
	a = m.M
	Fn81(m, k)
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
	l = Fn3051(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l8))) = l
	if l == 0 {
		goto a
	}
	E = Fn4698(m, l9, l)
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
	Fn2143(m, g)
	a = m.M
a:
	e = 0
b:
	Fn460(m, b)
	a = m.M
	n = e
	goto d
i:
	A = Fn4136(m)
	a = m.M
	n = 0
	goto d
}
func Fn487(m *base.Module, l0 int32) int32 {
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
	Fn2364(m, b)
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
func Fn492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, D, e, E, f, F, o, g, G, i, b, p, q, r, s, j int32
	var t, u, v, k, w, x, H, c, y, z, d, A, l, B, C, h int32
	n = 0
	if l0&3 == n {
		b = l0
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D != 0 {
		goto d
	}
	y = l0 - l0
e:
	z = 0
	d = Fn3078(m, l0, y, l1, z)
	a = m.M
	if d == z {
		h = n
		goto c
	}
	A = 0
	l = Fn3091(m, d, A, A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		h = l
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		h = l
		goto c
	}
	Fn2143(m, d)
	a = m.M
	h = l
c:
	return h
b:
	y = c - l0
	goto e
a:
	p = b + -5
	q = b + -4
f:
	r = 4
	s = p + r
	j = q + r
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = j
		goto f
	}
	v = s
	k = j
g:
	w = 1
	x = v + w
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H != 0 {
		v = x
		k = k + w
		goto g
	}
	c = x
	goto b
d:
	e = l0 + 1
	if e&3 == 0 {
		b = e
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if E == 0 {
		c = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		b = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if F == 0 {
		c = f
		goto b
	}
	o = 3
	g = l0 + o
	if g&o == 0 {
		b = g
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if G == 0 {
		c = g
		goto b
	}
	i = l0 + 4
	if i&3 != 0 {
		c = i
		goto b
	}
	b = i
	goto a
}
func Fn499(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, k, l, n, b, h, i, c, j, d int32
	if l0 != 0 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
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
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	b = Fn3051(m, 16921545)
	a = m.M
	if b == l {
		goto b
	}
	Fn4106(m, f, n, b)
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
	Fn2143(m, b)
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
func Fn507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, G, b, h, H, I, J, k, l, c, K, n, o, L, p, N int32
	var q, r, O, s, t, u, P, d, v, w, x, e, f, i, y, z int32
	var Q, R, A, S, B, T, C, U, D, g, E, F int32
	_ = O
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 20191392 {
		goto g
	}
	if j != 20194384 {
		goto h
	}
g:
	G = m.G0
	b = G - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 20194384 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if H&536870912 != 0 {
		goto a
	}
	I = Fn2626(m, h, 20194384)
	a = m.M
	if I != 0 {
		goto a
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	i = -1
e:
	m.G0 = b + 16
	return i
h:
	y = Fn503(m, l0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	if y == 0 {
		goto i
	}
	return 1
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if J != 20226624 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if k != -1 {
		u = k
		goto f
	}
j:
	l = Fn2164(m, l1)
	a = m.M
	if l != -1 {
		u = l
		goto f
	}
	c = Fn4124(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if K == n {
		goto k
	}
	Fn4104(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	i = -1
	goto e
f:
	P = Fn1780(m, l0, l1, u, b+12)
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
	if o != 20194384 {
		goto m
	}
	q = 17038132
	r = n
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	O = Fn4102(m, r, q, b)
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
	Fn2143(m, c)
	a = m.M
	goto b
m:
	L = Fn2626(m, o, 20194384)
	a = m.M
	if L != 0 {
		goto o
	}
	p = 17038173
p:
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	q = p
	r = N
	goto n
o:
	p = 17038132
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
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(R+88)))
	if A == z {
		B = z
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = S
q:
	T = Fn4117(m, B, Q)
	a = m.M
	if T == 0 {
		return -1
	}
	C = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2143(m, g)
	a = m.M
d:
	return 0
}
func Fn521(m *base.Module, l0 int32) int32 {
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
	if c == 20159388 {
		b = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if u != 0 {
		b = e
		goto a
	}
	l = 20159388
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
func Fn559(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, o, c, p, f, g, h, i, d, j, k, e, l, n int32
	a = Fn506(m, l0)
	b = m.M
	if a == 0 {
		return 0
	}
	o = *(*int32)(unsafe.Add(b, uint32(a+4)))
	if o == 20190420 {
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
	e = g<<4 + 20253584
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
	Fn2143(m, a)
	b = m.M
c:
	return e
a:
	i = int32(uint32(c) >> 3)
	d = Fn1645(m, i)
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
func Fn571(m *base.Module, l0 int32) int32 {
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
		c = *(*int32)(unsafe.Add(a, _consts[0]))
		e = *(*int32)(unsafe.Add(a, uint32(c+88)))
		if e == p {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(e+4)))
			if q == 0 {
			} else {
				f = *(*int32)(unsafe.Add(a, _consts[5]))
				g = *(*int32)(unsafe.Add(a, uint32(c+88)))
				if g != 0 {
					s = *(*int32)(unsafe.Add(a, uint32(g+4)))
					t = Fn4117(m, s, f)
					a = m.M
					h = t
				} else {
					r = Fn4117(m, 0, f)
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
								Fn2143(m, b)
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
func Fn606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d != 20151944 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 20151944 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	g = *(*int32)(unsafe.Add(a, uint32(f+56)))
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return h
b:
	b = 20151768
	if base.B2i32(l0 == b)^base.B2i32(l1 != b) != 0 {
		goto c
	}
	c = b
d:
	return c
c:
	c = 20151784
	goto d
}
func Fn607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, i, j, b, c, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f != 20151944 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 20151944 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(h+60)))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return j
b:
	b = 20151768
	if l1 != b {
		goto c
	}
	c = b
d:
	d = 20151768
	if l0 != d {
		goto e
	}
	e = d
f:
	return e
c:
	c = 20151784
	goto d
e:
	e = c
	goto f
}
func Fn652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = Fn2625(m, l0, l1, l2)
	a = m.M
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, _consts[7]))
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
func Fn668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, o, d, e, f, g, b, h, i, c, j, p int32
	if l1 == 0 {
		k = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4115(m, k, 16914882)
		a = m.M
		return -1
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, o, 16914989)
	a = m.M
	c = -1
a:
	if !(0 <= c) {
		return -1
	}
	j = l0 + 24
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	return 0
d:
	if l2 == 0 {
		goto b
	}
	if l2 == 512 {
		goto e
	}
	if l2 != 256 {
		goto b
	}
e:
	Fn4146(m, 16962252, 785)
	a = m.M
	c = -1
	goto a
b:
	if l0 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = 0
	e = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = l0
	f = l1 + 12
	g = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int64)(unsafe.Add(a, uint32(l1+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = g
	b = 24
	*(*int32)(unsafe.Add(a, uint32(l1+b))) = l2 << 29 >> 31 & 16995153
	if l2&b == b {
		goto f
	}
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l1+32))) = h
	i = 28
	*(*int32)(unsafe.Add(a, uint32(l1+i))) = l2 << (uint(i) % 32) >> 31 & e
	c = 0
	goto a
f:
	h = f
	goto g
}
func Fn672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, p, q, r, c, s, t, u, g, h, v, l, w, n, i, x int32
	var b, d, j, y, z, o, A, B, C, D, E, e, k int32
	if uint32(l2) < 2 {
		goto d
	}
	f = 0
	p = Fn4244(m, 16964780, l2, f, 1)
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
	d = Fn2701(m, l0)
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
	s = Fn1652(m, q, c+12)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == 0 {
		g = s
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, u, 16791302)
	a = m.M
	g = -1
g:
	m.G0 = c + 16
	if g != -1 {
		i = g
		goto c
	}
	h = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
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
		z = Fn4646(m, 17038929, b)
		a = m.M
		e = z
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if !(2 < i) {
		A = Fn3087(m, o, j, 0)
		a = m.M
		B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17003421
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
		C = Fn4646(m, 17038920, b+16)
		a = m.M
		e = C
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = Fn4646(m, 17038936, b+32)
	a = m.M
	e = E
	goto a
}
func Fn687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, f, d, e int32
	c = base.B2i32(l0 == 20153280)
	a = Fn765(m, l1, c)
	b = m.M
	if c == 0 {
		if a != 0 {
			f = Fn861(m, l0, a)
			b = m.M
			d = *(*int32)(unsafe.Add(b, uint32(a)))
			if 1073741823 < d {
			} else {
				e = d + -1
				*(*int32)(unsafe.Add(b, uint32(a))) = e
				if e != 0 {
				} else {
					Fn2143(m, a)
					b = m.M
				}
			}
			return f
		}
		return a
	}
	return a
}
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4244(m, 16875833, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 20199788
d:
	g = Fn703(m, l0, c, 0)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4244(m, 16875826, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 20199788
d:
	g = Fn703(m, l0, c, 1)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4244(m, 16875834, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 20199788
d:
	g = Fn703(m, l0, c, 2)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn757(m *base.Module, l0 int32) int32 {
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
		h = *(*int32)(unsafe.Add(a, _consts[3]))
		i = Fn4102(m, h, 16945462, b)
		a = m.M
		d = -1
	}
	m.G0 = b + 16
	return d
}
func Fn758(m *base.Module, l0 int32) int32 {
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
		i = *(*int32)(unsafe.Add(a, _consts[3]))
		j = Fn4102(m, i, 16945462, b)
		a = m.M
		d = h
	}
	m.G0 = b + 16
	return d
}
func Fn808(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = Fn765(m, l1, 0)
	b = m.M
	if l0 != 20155376 {
		if a != 0 {
			e = Fn861(m, l0, a)
			b = m.M
			c = *(*int32)(unsafe.Add(b, uint32(a)))
			if 1073741823 < c {
			} else {
				d = c + -1
				*(*int32)(unsafe.Add(b, uint32(a))) = d
				if d != 0 {
				} else {
					Fn2143(m, a)
					b = m.M
				}
			}
			return e
		}
		return a
	}
	return a
}
func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4244(m, 16875833, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 20199788
d:
	g = Fn823(m, l0, 0, c)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4244(m, 16875826, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 20199788
d:
	g = Fn823(m, l0, 1, c)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4244(m, 16875834, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 20199788
d:
	g = Fn823(m, l0, 2, c)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, h, i, j, k, b, e, f, l int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 != 0 {
		d = 4
		h = *(*int32)(unsafe.Add(a, uint32(l1+d)))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
		if i&d != 0 {
			l = Fn859(m, c, l0, l1, 0)
			a = m.M
			return l
		}
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		b = Fn3051(m, 16925769)
		a = m.M
		if b == j {
		} else {
			Fn4106(m, c, k, b)
			a = m.M
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < e {
			} else {
				f = e + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = f
				if f != 0 {
				} else {
					Fn2143(m, b)
					a = m.M
				}
			}
		}
		return 0
	}
	g = Fn864(m, c, l0)
	a = m.M
	return g
}
func Fn877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, d, e, c, f, g, n, o, h, i, b, j, p int32
	if l0 != 0 {
		d = 20156548
		e = 0
		c = *(*int32)(unsafe.Add(a, _consts[10]))
		f = *(*int32)(unsafe.Add(a, _consts[11]))
		if c&4 == e {
			i = f
		} else {
			g = *(*int32)(unsafe.Add(a, _consts[12]))
			n = *(*int32)(unsafe.Add(a, uint32(g+16)))
			o = *(*int32)(unsafe.Add(a, uint32(g+12)))
			h = n + o
			i = f + h<<2 + (h+3)&-4 + 4
		}
		b = Fn4220(m, i, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = d
			j = *(*int32)(unsafe.Add(a, _consts[13]))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, _consts[13])) = j + 1
			}
			Fn2196(m, b)
			a = m.M
			p = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
			if p&4 == 0 {
			} else {
				Fn1892(m, b, d)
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
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4115(m, l, 16866510)
	a = m.M
	return k
}
func Fn878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, p, q, c, i, d, n, j, k, l, e, o, f, g, h int32
	b = 0
	if l0 == b {
		h = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p != 20156548 {
		h = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q == 0 {
		h = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l1 == 0 {
		goto c
	}
	if c != 0 {
		goto d
	}
c:
	return base.B2i32(c == l1)
a:
	return h
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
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
	n = 1
	j = c + n
	k = l1 + n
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
	h = base.B2i32(g-f&255 == 0)
	goto a
}
func Fn883(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, d, e, f, j, c, g, k, l, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	if d != 0 {
		e = 17052946
	} else {
		e = 17064835
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if d != 0 {
		f = d
	} else {
		f = 16987752
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	j = m.G0
	c = j - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	g = c + 12
	Fn2993(m, g)
	a = m.M
	k = Fn3064(m, g, 16999045, b)
	a = m.M
	if -1 < k {
		l = Fn3010(m, c+12)
		a = m.M
		h = l
	} else {
		Fn2997(m, c+12)
		a = m.M
		h = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return h
}
func Fn895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, c, d, n, o, p, e, q, w, r, f, g, s, x int32
	var y, h, z, t, u, i, j int32
	var A, v float64
	*(*int64)(unsafe.Add(a, uint32(l1+8))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if b == 20184012 {
		goto e
	}
	l = 20184012
	c = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if c != 0 {
		goto f
	}
	d = b
g:
	if d != l {
		goto h
	}
	g = 1
c:
	if g == 0 {
		goto i
	}
e:
	A = *(*float64)(unsafe.Add(a, uint32(k+8)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = A
j:
	return 0
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(s+4)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+87))))
	if y&1 == 0 {
		goto k
	}
	v = Fn1695(m, s)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l1))) = v
	h = 0
	if base.F64_ne(v, float64(-1)) != 0 {
		j = h
		goto d
	}
	z = Fn4116(m)
	a = m.M
	if z != 0 {
		i = h
		goto a
	}
	j = h
d:
	if 0 <= j {
		goto j
	}
	return -1
b:
	g = f
	goto c
f:
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if p < 1 {
		f = o
		goto b
	}
	e = c + 16
	q = p
l:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l {
		goto m
	}
	r = q + -1
	if r == 0 {
		f = o
		goto b
	}
	e = e + 4
	q = r
	goto l
n:
	f = 0
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(d+128)))
	if n != 0 {
		d = n
		goto g
	}
	goto n
m:
	g = 1
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = -1
	goto d
k:
	t = 20200580
	u = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < u {
		i = t
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = u + 1
	i = t
	goto a
}
func Fn1029(m *base.Module, l0 int32) int32 {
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
	Fn2993(m, f)
	a = m.M
	p = Fn3064(m, f, 16998936, b)
	a = m.M
	if -1 < p {
		q = Fn3010(m, c+12)
		a = m.M
		g = q
	} else {
		Fn2997(m, c+12)
		a = m.M
		g = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return g
}
func Fn1048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, i, c, j, u, e, k, l, d, n, v, w, o, x, p int32
	var y, q, z, A, B, C, r, h, D, b, f, E, F, G, g int32
	var H int64
	s = 0
	t = m.G0
	i = 16
	c = t - i
	m.G0 = c
	j = 20291988
	u = m.G0
	e = u - i
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if l == s {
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
	v = *(*int32)(unsafe.Add(a, uint32(d+28)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	o = w & -2
	x = *(*int32)(unsafe.Add(a, uint32(o+120)))
	if uint32(o+x<<1+128) <= uint32(v) {
		goto b
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if p != 0 {
		d = p
		goto d
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(k+8)))
	q = y + 3844
f:
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	A = Fn507(m, z, j, e+12)
	a = m.M
	if A != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4110(m, B, j)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	H = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	r = 17038825
	h = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	f = Fn4647(m, r, h)
	a = m.M
	if f < h {
		g = h
		goto a
	}
	if f != 0 {
		goto h
	}
	g = 20199788
a:
	m.G0 = b + 16
	m.G0 = c + 16
	return g
b:
	q = d + 16
	goto f
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	if f == 1 {
		F = Fn4648(m, b+8, b+4)
		a = m.M
		g = F
		goto a
	}
	G = Fn4649(m, b+8, b+4, 0, f)
	a = m.M
	g = G
	goto a
}
func Fn1056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, i, c, j, v, e, k, l, d, n, w, x, o, y, p int32
	var z, q, A, B, C, D, r, E, F, G, s, h, H, b, f, I int32
	var J, K, g int32
	t = 0
	u = m.G0
	i = 16
	c = u - i
	m.G0 = c
	j = 20291988
	v = m.G0
	e = v - i
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[0]))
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
	B = Fn507(m, A, j, e+12)
	a = m.M
	if B != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4110(m, C, j)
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
	s = 17038825
	h = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	f = Fn4647(m, s, h)
	a = m.M
	if f < h {
		g = h
		goto a
	}
	if f != 0 {
		goto h
	}
	g = 20199788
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
		J = Fn4648(m, b+8, b+4)
		a = m.M
		g = J
		goto a
	}
	K = Fn4649(m, b+8, b+4, 0, f)
	a = m.M
	g = K
	goto a
}
func Fn1079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, i, j, k, d, e, f, b int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Fn2171(m, g)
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
	return 20151768
a:
	return b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = Fn2171(m, k)
	a = m.M
	if d != 0 {
		goto e
	}
	e = 20151784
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
	j = Fn2171(m, i)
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
	e = 20151768
	goto f
g:
	f = 0
	goto h
}
func Fn1087(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, d, l, g, h, n, o, p, i, q, r, b, j, k int32
	var s, t int32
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
		p = *(*int32)(unsafe.Add(a, _consts[17]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			if k != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s+160)))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	g = *(*int32)(unsafe.Add(b, _consts[18]))
	h = m.G0
	d = h - c
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	j = Fn867(m, i, g, 16836846, a)
	b = m.M
	m.G0 = d + c
	m.G0 = a + 32
	return j
}
func Fn1160(m *base.Module, l0 int32) {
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
		P = *(*int32)(unsafe.Add(a, _consts[17]))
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
				Fn2143(m, b)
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
				Fn2143(m, c)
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
				Fn2143(m, d)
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
				Fn2143(m, e)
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
				Fn2143(m, f)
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
				Fn2143(m, g)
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
				Fn2143(m, h)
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
func Fn1172(m *base.Module, l0 int32) int32 {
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
		Fn4146(m, 16962061, 96)
		a = m.M
		d = -1
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if 1 < d {
		g = 16860558
	} else {
		g = 17064835
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	p = m.G0
	c = p - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	h = c + 12
	Fn2993(m, h)
	a = m.M
	q = Fn3064(m, h, 17028547, b)
	a = m.M
	if -1 < q {
		r = Fn3010(m, c+12)
		a = m.M
		i = r
	} else {
		Fn2997(m, c+12)
		a = m.M
		i = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return i
}
func Fn1176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, b, l, h, d, n, i, o, p, q, r, s, e, j int32
	var k int32
	_ = l
	c = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	}
	b = Fn2573(m, c, l1)
	a = m.M
	if b != 0 {
		l = 0
		h = *(*int32)(unsafe.Add(a, _consts[19]))
		d = *(*int32)(unsafe.Add(a, _consts[0]))
		if b != 0 {
			i = 4
			o = *(*int32)(unsafe.Add(a, uint32(b+i)))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
			if p&i != 0 {
				s = Fn859(m, d, h, b, 0)
				a = m.M
				e = s
			} else {
				q = 0
				r = *(*int32)(unsafe.Add(a, _consts[3]))
				Fn4114(m, d, r, 16925769)
				a = m.M
				e = q
			}
		} else {
			n = Fn864(m, d, h)
			a = m.M
			e = n
		}
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			if k != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
		return e
	}
	return 0
}
func Fn1302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, e, k, b, l, n, o, f, p, q, d, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = Fn1253(m, e, l1, c+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		i = b
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(e+4)))
		if l != 20182144 {
			if b != 20199788 {
				f = *(*int32)(unsafe.Add(a, _consts[5]))
				if b != 0 {
					q = Fn861(m, f, b)
					a = m.M
					d = q
				} else {
					p = Fn848(m, f)
					a = m.M
					d = p
				}
				if d == 0 {
				} else {
					Fn4104(m, d)
					a = m.M
				}
			} else {
				o = *(*int32)(unsafe.Add(a, _consts[5]))
				Fn4113(m, o)
				a = m.M
			}
		} else {
			n = *(*int32)(unsafe.Add(a, _consts[20]))
			Fn4113(m, n)
			a = m.M
		}
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
		i = 0
	}
	m.G0 = c + 16
	return i
}
func Fn1348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16802750
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = Fn4102(m, l, 16806973, b)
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
	o = Fn4244(m, 16802750, d, e, 1)
	a = m.M
	if o == e {
		h = e
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = p
f:
	q = Fn1347(m, l0, g)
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
func Fn1356(m *base.Module, l0 int32, l1 int32) float64 {
	f := m.M
	var b, c int32
	var g, a float32
	var d, e float64
	if l1 != 0 {
		g = *(*float32)(unsafe.Add(f, uint32(l0)))
		a = g
	} else {
		b = *(*int32)(unsafe.Add(f, uint32(l0)))
		c = 8
		a = base.F32_reinterpret_i32(int32(uint32((b^base.I32_rotr(b, int32(16)))&-16711936)>>(uint(c)%32)) ^ base.I32_rotr(b, c))
	}
	if base.F32_ne(a, a) != 0 {
		d = base.F64_promote_f32(a)
		if base.I32_reinterpret_f32(a)&4194304 != 0 {
			e = d
		} else {
			e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(d) & -2251799813685249)
		}
		return e
	}
	return base.F64_promote_f32(a)
}
func Fn1357(m *base.Module, l0 int32, l1 int32) float64 {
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
func Fn1386(m *base.Module, l0 int32) {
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
		q = *(*int32)(unsafe.Add(a, _consts[17]))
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
				Fn2143(m, b)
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
func Fn1395(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, k, g, l, b, c, h, n, i, o, p, j int32
	d = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != -1 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	g = k & -2
	l = *(*int32)(unsafe.Add(a, uint32(f+28)))
	b = Fn925(m, g, l-g+-128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	if -1 < b {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	return -1
a:
	if 0 < c {
		j = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	i = n & -2
	o = *(*int32)(unsafe.Add(a, uint32(h+28)))
	p = Fn925(m, i, o-i+-128)
	a = m.M
	j = p
b:
	return j
}
func Fn1400(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, o, d, e, p, q, f, g, c, h, i, b, r, j int32
	var k int64
	l = 20185276
	n = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d = n + o
	if -1 < d {
		e = 0
		p = *(*int32)(unsafe.Add(a, _consts[21]))
		q = *(*int32)(unsafe.Add(a, _consts[22]))
		f = 3
		g = *(*int32)(unsafe.Add(a, _consts[23]))
		c = Fn4220(m, (p+q*d+f)&-4, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != e))<<(uint(f)%32))
		a = m.M
		if c == e {
			i = e
		} else {
			*(*int32)(unsafe.Add(a, uint32(c+4))) = l
			h = *(*int32)(unsafe.Add(a, _consts[24]))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, _consts[24])) = h + 1
			}
			Fn2196(m, c)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(c+8))) = d
			i = c
		}
		b = i
	} else {
		Fn4146(m, 16962569, 2056)
		a = m.M
		b = 0
	}
	if b == 0 {
	} else {
		r = 1
		*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(r)
		j = 0
		*(*int32)(unsafe.Add(a, uint32(b+8))) = j
		*(*int32)(unsafe.Add(a, uint32(b+36))) = j
		k = 0
		*(*int64)(unsafe.Add(a, uint32(b+28))) = k
		*(*int64)(unsafe.Add(a, uint32(b+16))) = k
	}
	return b
}
func Fn1410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, e, b int32
	c = 20200580
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d == 20184736 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if f&536870912 == 0 {
		b = c
		goto a
	}
b:
	g = Fn1411(m, l0, l1)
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
func Fn1419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, j, b, c, l, n, o, d, e, k, f int32
	g = 0
	h = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = Fn1413(m, i, l1, h, g)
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
	k = 20151784
f:
	f = k
b:
	return f
d:
	c = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if c == 20194384 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if l&536870912 != 0 {
		goto a
	}
	n = Fn2626(m, c, 20194384)
	a = m.M
	if n != 0 {
		goto a
	}
	Fn4146(m, 16961811, 5251)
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
	o = Fn1830(m, b, l1)
	a = m.M
	d = o
	goto g
e:
	k = 20151768
	goto f
}
func Fn1428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, V, s, W, X, Y, n, Z, aa, ab, t, u, ac, ad, v, ae int32
	var w, x, d, e, y, z, c, o, af, ag, A, f, B, C, D, g int32
	var E, F, G, h, H, I, J, i, K, L, p, N, q, O, j, k int32
	var P, ah, Q, ai, r, R, l, S, T, U int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+38))))
	switch V {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	A = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	D = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto d
	}
	Fn2143(m, g)
	a = m.M
d:
	G = l0 + 32
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto e
	}
	Fn2143(m, h)
	a = m.M
e:
	J = l0 + 36
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto f
	}
	Fn2143(m, i)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	N = *(*int32)(unsafe.Add(a, uint32(p+32)))
	q = p + 40
	if uint32(N) <= uint32(q) {
		r = p
		goto k
	}
	O = N
l:
	j = O + -4
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if k&P != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto g
	}
	Fn2143(m, k)
	a = m.M
g:
	if uint32(q) < uint32(j) {
		O = j
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = ai
k:
	*(*int32)(unsafe.Add(a, uint32(r+32))) = q
	R = r + 20
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto b
	}
	Fn2143(m, l)
	a = m.M
b:
	return 20199788
i:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4115(m, ag, 16922481)
	a = m.M
	return af
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1))))
	switch s + -4 {
	case 0:
		goto m
	case 1:
		c = 0
		goto a
	default:
	}
	if 2 < uint32((s+-1)&255) {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4115(m, X, 16922550)
	a = m.M
	o = -1
h:
	if -1 < o {
		goto b
	}
	return 0
a:
	o = c
	goto h
m:
	W = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4115(m, W, 16922481)
	a = m.M
	o = -1
	goto h
n:
	Y = 5
	*(*uint8)(unsafe.Add(a, uint32(b+-1))) = uint8(Y)
	U = 0
	n = b + U
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z&-2+24))))
	if aa&128 == U {
		goto o
	}
	Fn3428(m, b+-36)
	a = m.M
o:
	ab = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = t + 64
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if ac != n {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	v = t + 68
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ae + 1
p:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b+4))) = w
	Fn4187(m, n)
	a = m.M
	x = b + -16
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	if d == w {
		c = ab
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		c = e
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		c = e
		goto a
	}
	Fn2143(m, d)
	a = m.M
	c = e
	goto a
}
func Fn1431(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn925(m, g, n-g+-128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	if -1 < b {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	return 20199788
a:
	if 0 < c {
		k = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	i = o & -2
	p = *(*int32)(unsafe.Add(a, uint32(h+28)))
	j = Fn925(m, i, p-i+-128)
	a = m.M
	if 0 <= j {
		k = j
		goto b
	}
	return 20199788
b:
	q = Fn1647(m, k)
	a = m.M
	return q
}
func Fn1483(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[17]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	if d == w {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = y + -1
	Fn2196(m, d)
	a = m.M
	b = d
f:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	n = *(*int32)(unsafe.Add(a, uint32(l+3836)))
	o = n + 4
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	q = b + -4
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p | z&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20194596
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
	e = Fn1448(m, l0)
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
	j = Fn4219(m, 20191392)
	a = m.M
	if j != 0 {
		b = j
		goto f
	}
	Fn1776(m, 20194596)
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
func Fn1510(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, d, e, f, k, c, g, l, n, h int32
	var o, p int64
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(j+12)))
	e = Fn12691(m, d, 46)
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
	Fn2993(m, g)
	a = m.M
	l = Fn3064(m, g, 17038734, b)
	a = m.M
	if -1 < l {
		n = Fn3010(m, c+12)
		a = m.M
		h = n
	} else {
		Fn2997(m, c+12)
		a = m.M
		h = 0
	}
	m.G0 = c + 48
	m.G0 = b + 32
	return h
}
func Fn1517(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = 17040176
	k = m.G0
	b = k - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn4647(m, h, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			l = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
			if d != 1 {
				o = Fn4649(m, b+8, b+4, 0, d)
				a = m.M
				e = o
			} else {
				n = Fn4648(m, b+8, b+4)
				a = m.M
				e = n
			}
		} else {
			e = 20199788
		}
	}
	m.G0 = b + 16
	m.G0 = c + 32
	return e
}
func Fn1531(m *base.Module, l0 int32, l1 int32) int32 {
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
	return 20200580
b:
	G = Fn1647(m, 0)
	a = m.M
	return G
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	q = Fn564(m, z)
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
	e = b<<4 + 20253584
a:
	return e
g:
	if 2147483646 < uint32(b+1073741823) {
		goto h
	}
	B = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if g == B {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = D + -1
	Fn2196(m, g)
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
	c = Fn2371(m, 20)
	a = m.M
	if c != 0 {
		goto k
	}
	F = Fn4136(m)
	a = m.M
	e = 0
	goto a
i:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		E = Fn4136(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	r = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = r + 1
l:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto j
k:
	u = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	v = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = v + 1
m:
	Fn2196(m, c)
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
func Fn1540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn1541(m, l0, l, l3)
	a = m.M
	if f != 0 {
		d = f
		goto b
	}
	c = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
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
	p = Fn1539(m, l1, 0, l2, l3)
	a = m.M
	d = p
b:
	return d
}
func Fn1559(m *base.Module, l0 int32, l1 int32) int32 {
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
		n = *(*int32)(unsafe.Add(a, _consts[31]))
		o = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4106(m, o, n, 20276752)
		a = m.M
		return 0
	}
	f = 0
	g = m.G0
	c = 16
	b = g - c
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 415
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = Fn4107(m, h, i, 16881121, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, c int32
	_ = e
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(l1) < uint32(d) {
		h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		b = *(*int32)(unsafe.Add(a, uint32(h+l1<<2)))
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		}
		return b
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[31]))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4106(m, g, f, 20276752)
	a = m.M
	return 0
}
func Fn1626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, d, g, h, u, v, i, j, b, k, w, l, x, n, c int32
	var y, o, p, q, r, s, z, t, A int32
	e = 0
	f = 20189392
	d = *(*int32)(unsafe.Add(a, _consts[32]))
	g = *(*int32)(unsafe.Add(a, _consts[33]))
	if d&4 == e {
		j = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[34]))
	u = *(*int32)(unsafe.Add(a, uint32(h+16)))
	v = *(*int32)(unsafe.Add(a, uint32(h+12)))
	i = u + v
	j = g + i<<2 + (i+3)&-4 + 4
c:
	b = Fn4220(m, j, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != e))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	k = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = k + 1
d:
	Fn2196(m, b)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if w&4 == 0 {
		goto a
	}
	Fn1892(m, b, f)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	l = 8
	x = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	*(*int32)(unsafe.Add(a, uint32(b+l))) = x + -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
	c = b + -8
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto f
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
f:
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	s = b + -4
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r | z&3
	t = o + 3824
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	goto b
}
func Fn1636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, f, b, c, i, j, g, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e < 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		f = d + e<<2 + -4
		if uint32(f) <= uint32(d) {
		} else {
			b = d
			c = f
			for {
				i = *(*int32)(unsafe.Add(a, uint32(b)))
				j = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(b))) = j
				*(*int32)(unsafe.Add(a, uint32(c))) = i
				g = b + 4
				h = c + -4
				if uint32(g) < uint32(h) {
					b = g
					c = h
					continue
				}
				break
				break
			}
		}
	}
	return 20199788
}
func Fn1662(m *base.Module, l0 int32) int32 {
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
func Fn1680(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var g, a, b, h, c, i, e, j, f int32
	g = m.G0
	a = g - 16
	m.G0 = a
	if l1 != 10 {
		c = 0
		i = Fn1682(m, l0, l1, 1, a+12, c, c, c)
		d = m.M
		e = i
	} else {
		b = 0
		h = Fn1681(m, l0, a+12, b, b, b)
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
func Fn1696(m *base.Module, l0 int32) {
	a := m.M
	var e, l, f, c, g, d, n, h, i, o, p, q, j, r, s, t int32
	var b, k, u int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e&4 == 0 {
		goto b
	}
	l = Fn4216(m, l0)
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
	q = *(*int32)(unsafe.Add(a, _consts[17]))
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
	b = *(*int32)(unsafe.Add(a, _consts[17]))
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if !(99 < uint32(k)) {
		u = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
		*(*int32)(unsafe.Add(a, uint32(l0))) = u
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = k + 1
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = l0
		return
	}
d:
	Fn2374(m, l0)
	a = m.M
	return
}
func Fn1726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, e, f, h, c int32
	var i int64
	g = m.G0
	b = g - 16
	m.G0 = b
	d = -1
	e = 8
	f = Fn1664(m, l0, b+e, e, 19)
	a = m.M
	if f < 0 {
		c = d
	} else {
		if uint32(f) < 9 {
			i = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l1))) = i
			c = 0
		} else {
			h = *(*int32)(unsafe.Add(a, _consts[9]))
			Fn4115(m, h, 16803627)
			a = m.M
			c = d
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, z, A, n, o, p, B, b, C, f, g, D, E, d, F, q int32
	var h, r, s, c, G, t, u, i, j, v, e, k, H, w, I, x int32
	var y int32
	_, _ = F, G
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(l+20)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = int32(uint32(A) >> 3)
	o = 1
	if uint32(o) < uint32(n) {
		goto b
	}
	p = o
c:
	B = *(*int32)(unsafe.Add(a, uint32(l+16)))
	b = z*p + B
	if b == -1 {
		goto d
	}
	if 1029 < uint32(b+5) {
		goto e
	}
	e = b<<4 + 20253584
a:
	return e
d:
	k = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if w == k {
		x = k
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = I
f:
	if x != 0 {
		goto g
	}
	y = 20253568
h:
	return y
b:
	p = n
	goto c
e:
	if 2147483646 < uint32(b+1073741823) {
		goto i
	}
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if g == C {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = E + -1
	Fn2196(m, g)
	a = m.M
	h = g
k:
	r = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ r - r
	s = 8
	*(*int32)(unsafe.Add(a, uint32(h+s))) = int32(uint32(b)>>30)&2 | s
	e = h
	goto a
i:
	c = Fn2371(m, 20)
	a = m.M
	if c != 0 {
		goto l
	}
	G = Fn4136(m)
	a = m.M
	e = 0
	goto a
j:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		F = Fn4136(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	q = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < q {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = q + 1
m:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto k
l:
	t = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	u = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < u {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = u + 1
n:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ t - t
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	v = int32(uint32(j) >> 30)
	if v != 0 {
		i = i + 4
		j = v
		goto o
	}
	e = c
	goto a
g:
	y = k
	goto h
}
func Fn1774(m *base.Module, l0 int32) {
	a := m.M
	var R, S, s, t, u, v, T, b, w, x, U, q, V, W, y, z int32
	var X, A, Y, Z, f, g, B, C, aa, D, j, k, ab, d, l, E int32
	var ac, ad, F, G, ae, c, H, I, af, r, ag, ah, J, K, ai, L int32
	var aj, ak, h, i, N, O, al, P, n, o, am, e, p, Q, an int32
	_, _, _, _, _, _, _, _, _, _, _, _ = U, V, W, X, Y, ac, af, ag, ah, ai, aj, an
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	s = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[27])))
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	u = 32
	v = (int32(uint32(t)>>14)&1+base.B2i32(t&24 != R))<<3 | u
	T = m.G0
	b = T - 400
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16801845
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = b + 160
	x = 128
	U = Fn4662(m, w, x, 16900937, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	q = b + u
	V = Fn4662(m, q, x, 17053033, b)
	a = m.M
	W = Fn12637(m, q, l0)
	a = m.M
	y = Fn12684(m, q)
	a = m.M
	if 34 < y {
		goto e
	}
	z = y + -35
f:
	X = Fn12636(m, 32, l0)
	a = m.M
	A = z + 1
	if A != 0 {
		z = A
		goto f
	}
e:
	Y = Fn12636(m, 61, l0)
	a = m.M
	Z = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+309)) = uint16(Z)
	f = 20
	g = v * s
	B = 3
g:
	C = base.I32_div_u_s(g, int32(10))
	aa = C*246 + g + 48
	*(*uint8)(unsafe.Add(a, uint32(b+288+f))) = uint8(aa)
	D = -1
	j = B + D
	k = f + D
	if f != 0 {
		goto h
	}
	d = k
	l = j
a:
	if uint32(g) < 10 {
		goto i
	}
	if -1 < d {
		f = d
		g = C
		B = l
		goto g
	}
i:
	if d < 0 {
		goto c
	}
	E = d + 1
	if E == 0 {
		goto c
	}
	base.MemoryFill(m, b+288, int32(32), E)
c:
	ac = Fn12637(m, b+288, l0)
	a = m.M
	m.G0 = b + 400
	ad = *(*int32)(unsafe.Add(a, _consts[17]))
	F = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[37])))
	G = 20
	ae = m.G0
	c = ae - 400
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16801882
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	H = c + 160
	I = 128
	af = Fn4662(m, H, I, 16900937, c+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	r = c + 32
	ag = Fn4662(m, r, I, 17053033, c)
	a = m.M
	ah = Fn12637(m, r, l0)
	a = m.M
	J = Fn12684(m, r)
	a = m.M
	if 34 < J {
		goto j
	}
	K = J + -35
k:
	ai = Fn12636(m, 32, l0)
	a = m.M
	L = K + 1
	if L != 0 {
		K = L
		goto k
	}
j:
	aj = Fn12636(m, 61, l0)
	a = m.M
	ak = 10
	*(*uint16)(unsafe.Add(a, uint32(c)+309)) = uint16(ak)
	h = 20
	i = G * F
	N = 3
l:
	O = base.I32_div_u_s(i, int32(10))
	al = O*246 + i + 48
	*(*uint8)(unsafe.Add(a, uint32(c+288+h))) = uint8(al)
	P = -1
	n = N + P
	o = h + P
	if h != 0 {
		goto m
	}
	e = o
	p = n
b:
	if uint32(i) < 10 {
		goto n
	}
	if -1 < e {
		h = e
		i = O
		N = p
		goto l
	}
n:
	if e < 0 {
		goto d
	}
	Q = e + 1
	if Q == 0 {
		goto d
	}
	base.MemoryFill(m, c+288, int32(32), Q)
d:
	an = Fn12637(m, c+288, l0)
	a = m.M
	m.G0 = c + 400
	return
h:
	if j != 0 {
		d = k
		l = j
		goto a
	}
	if !(10 <= uint32(g)) {
		d = k
		l = j
		goto a
	}
	ab = 44
	*(*uint8)(unsafe.Add(a, uint32(b+288+k))) = uint8(ab)
	d = f + -2
	l = 3
	goto a
m:
	if n != 0 {
		e = o
		p = n
		goto b
	}
	if !(10 <= uint32(i)) {
		e = o
		p = n
		goto b
	}
	am = 44
	*(*uint8)(unsafe.Add(a, uint32(c+288+o))) = uint8(am)
	e = h + -2
	p = 3
	goto b
}
func Fn1822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, y, z, j, A, b, B, e, g, C, D, E, F, h, G, k int32
	var l, d, H, n, o, I, p, J, q, r, K, s, t, u, v, L int32
	var c, w, x, f int32
	_ = K
	i = Fn12684(m, l1)
	a = m.M
	if -1 < i {
		goto e
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, z, 16901505)
	a = m.M
	b = y
f:
	if b != 0 {
		goto g
	}
	if l2 == 0 {
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
b:
	return f
g:
	B = m.G0
	e = B - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if C&32 != 0 {
		goto h
	}
	if l2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
i:
	if g == 20194384 {
		goto j
	}
	D = Fn2626(m, g, 20194384)
	a = m.M
	if D == 0 {
		goto k
	}
j:
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, E, 16880755)
	a = m.M
	c = -1
a:
	m.G0 = e + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		f = c
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		f = c
		goto b
	}
	Fn2143(m, b)
	a = m.M
	f = c
	goto b
e:
	j = 0
	A = Fn3049(m, l1, i, 1, j, j)
	a = m.M
	b = A
	goto f
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if F != 0 {
		goto l
	}
	h = 0
	if l2 == h {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = h
	goto a
k:
	Fn4146(m, 16961811, 3288)
	a = m.M
	c = -1
	goto a
l:
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if G != 20226624 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if k != -1 {
		v = k
		goto d
	}
m:
	l = Fn2164(m, b)
	a = m.M
	if l != -1 {
		v = l
		goto d
	}
	d = Fn4124(m)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if H == n {
		goto n
	}
	Fn4104(m, d)
	a = m.M
c:
	u = -1
	if l2 == 0 {
		c = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = u
	goto a
d:
	L = Fn1820(m, l0, b, v, l2)
	a = m.M
	c = L
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o != 20194384 {
		goto o
	}
	q = 17038132
	r = n
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	K = Fn4102(m, r, q, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	Fn2143(m, d)
	a = m.M
	goto c
o:
	I = Fn2626(m, o, 20194384)
	a = m.M
	if I != 0 {
		goto q
	}
	p = 17038173
r:
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	q = p
	r = J
	goto p
q:
	p = 17038132
	goto r
}
func Fn1847(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, q, i, d, e, j, k, l, f, n, r, o, g, h, s, t int32
	var p, b, u, v, w, x int32
	_, _ = s, w
	if l0 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20194384 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if q&536870912 != 0 {
		goto a
	}
	i = 20194384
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
c:
	if h != 0 {
		goto a
	}
d:
	s = 0
	t = m.G0
	p = 16
	b = t - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961811
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4611
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = Fn4107(m, u, v, 16881121, b)
	a = m.M
	m.G0 = b + p
	return -1
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	return x
b:
	h = g
	goto c
e:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l < 1 {
		g = k
		goto b
	}
	f = d + 16
	n = l
h:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == i {
		goto i
	}
	o = n + -1
	if o == 0 {
		g = k
		goto b
	}
	f = f + 4
	n = o
	goto h
j:
	g = 0
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto f
	}
	goto j
i:
	h = 1
	goto c
}
func Fn1854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, F, n, g, h, o, p, q, i, r, G, s, j, k, H, I int32
	var t, e, J, K, L, N, b, O, u, v, c, P, w, x, Q, y int32
	var R, z, A, S, B, l, C, D, E, T, d int32
	_, _, _ = H, L, S
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20194384 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if F&536870912 != 0 {
		goto c
	}
	n = 20194384
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto f
	}
	h = f
g:
	if h != n {
		goto h
	}
	k = 1
d:
	if k == 0 {
		H = 0
		I = m.G0
		t = 16
		e = I - t
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e))) = 16961811
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5251
		J = *(*int32)(unsafe.Add(a, _consts[0]))
		K = *(*int32)(unsafe.Add(a, _consts[2]))
		L = Fn4107(m, J, K, 16881121, e)
		a = m.M
		m.G0 = e + t
		return -1
	}
c:
	N = m.G0
	b = N - 16
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if O != 20226624 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if u != -1 {
		D = u
		goto e
	}
i:
	v = Fn2164(m, l1)
	a = m.M
	if v != -1 {
		D = v
		goto e
	}
	c = Fn4124(m)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c+4)))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if P == w {
		goto j
	}
	Fn4104(m, c)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
b:
	k = j
	goto d
f:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if q < 1 {
		j = p
		goto b
	}
	i = g + 16
	r = q
k:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G == n {
		goto l
	}
	s = r + -1
	if s == 0 {
		j = p
		goto b
	}
	i = i + 4
	r = s
	goto k
m:
	j = 0
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if o != 0 {
		h = o
		goto g
	}
	goto m
l:
	k = 1
	goto d
e:
	E = Fn1780(m, l0, l1, D, b+12)
	a = m.M
	if E == -3 {
		d = -1
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = base.B2i32(E != -1) & base.B2i32(T != 0)
	goto a
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if x != 20194384 {
		goto n
	}
	z = 17038132
	A = w
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	S = Fn4102(m, A, z, b)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		d = -1
		goto a
	}
	l = -1
	C = B + l
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		d = l
		goto a
	}
	Fn2143(m, c)
	a = m.M
	d = l
	goto a
n:
	Q = Fn2626(m, x, 20194384)
	a = m.M
	if Q != 0 {
		goto p
	}
	y = 17038173
q:
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	z = y
	A = R
	goto o
p:
	y = 17038132
	goto q
}
func Fn1867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, v, w, j, x, b, d, y, k, e, l, z, c, f, A, B int32
	var C, n, o, p, q, D, g, E, F, r, s, G, H, I, h, t int32
	var u int32
	_ = F
	i = Fn12684(m, l1)
	a = m.M
	if -1 < i {
		goto f
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, w, 16901505)
	a = m.M
	b = v
g:
	if b == 0 {
		d = 0
		y = m.G0
		k = 16
		e = y - k
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
		Fn4119(m, 17040684, d, d)
		a = m.M
		m.G0 = e + k
		return 0
	}
	l = 17040684
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20194384 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if A&536870912 != 0 {
		goto a
	}
	B = Fn2626(m, f, 20194384)
	a = m.M
	if B != 0 {
		goto a
	}
	h = 0
c:
	m.G0 = c + 16
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	return h
f:
	j = 0
	x = Fn3049(m, l1, i, 1, j, j)
	a = m.M
	b = x
	goto g
a:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if C != 20226624 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if n != -1 {
		q = n
		goto e
	}
h:
	o = Fn2164(m, b)
	a = m.M
	if o != -1 {
		q = o
		goto e
	}
	p = 0
	Fn4118(m, l, p)
	a = m.M
	h = p
	goto c
e:
	D = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	E = Fn4109(m, g)
	a = m.M
	F = Fn1780(m, l0, b, q, c+12)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if r == D {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if s == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	H = Fn4117(m, s, G)
	a = m.M
	if H != 0 {
		goto b
	}
	Fn4118(m, l, 0)
	a = m.M
b:
	Fn4099(m, g, E)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = I
	goto c
}
func Fn1971(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, d, k, s, t, l, h, u, f, e, v, b, g, w, i, n int32
	var x, y, z, o, p, j, q, A, B, c int32
	_, _, _, _ = x, y, A, B
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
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
	u = Fn849(m, d, l0, h, h, h)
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
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if l0 == i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	x = Fn4107(m, d, n, 16879879, b+16)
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
	Fn2143(m, e)
	a = m.M
b:
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if l0 == j {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	A = Fn4132(m, d, q, 16797469, b+48)
	a = m.M
	c = j
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	y = Fn4107(m, d, n, 16879833, b)
	a = m.M
	c = i
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	B = Fn4132(m, d, q, 16797426, b+32)
	a = m.M
	c = j
	goto a
}
func Fn1972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, j, U, k, V, t, u, b, v, W, X, w, x, Y, y int32
	var Z, aa, z, A, ab, B, ac, l, C, D, n, E, ad, f, o, ae int32
	var af, ag, p, F, G, H, e, I, J, K, q, ah, ai, L, N, aj int32
	var ak, O, P, Q, d, R, S, al, am, an, r, T, ao, ap, g, s int32
	var h int32
	_, _ = al, an
	c = Fn2164(m, l1)
	a = m.M
	if l2 != 0 {
		goto k
	}
	i = -1
	if c == i {
		h = i
		goto a
	}
	j = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if U == j {
		n = j
		goto d
	}
	k = Fn1959(m, l0, l1, c)
	a = m.M
	if -1 < k {
		goto l
	}
	V = Fn4116(m)
	a = m.M
	if V != 0 {
		goto m
	}
	t = 0
n:
	E = t
o:
	if E < 0 {
		h = i
		goto a
	}
	ad = m.G0
	f = ad - 16
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if ae&32 != 0 {
		goto p
	}
	if o == 20194384 {
		goto q
	}
	af = Fn2626(m, o, 20194384)
	a = m.M
	if af == 0 {
		goto r
	}
q:
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, ag, 16880755)
	a = m.M
	e = -1
b:
	m.G0 = f + 16
	return e
a:
	return h
k:
	I = -1
	if c == I {
		h = I
		goto a
	}
	J = Fn1807(m, l0, l1, l2, c)
	a = m.M
	if J != 0 {
		g = J
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
s:
	q = Fn1959(m, l0, l1, c)
	a = m.M
	if -1 < q {
		goto t
	}
	ah = Fn4116(m)
	a = m.M
	if ah != 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4110(m, ai, l1)
	a = m.M
u:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	if N != 0 {
		goto e
	}
	Fn2143(m, l1)
	a = m.M
e:
	am = Fn4124(m)
	a = m.M
	an = Fn1813(m, l0, l1, c)
	a = m.M
	Fn4130(m, am)
	a = m.M
	s = -1
f:
	h = s
	goto a
d:
	E = n
	goto o
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	b = *(*int32)(unsafe.Add(a, uint32(u+k<<2)))
	if b == 0 {
		n = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u+k<<2))) = 0
	v = l0 + 32
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if W != b {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = X
g:
	y = l0 + 36
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if Z != b {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aa
h:
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	B = l0 + 52
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto i
	}
	Fn2143(m, l)
	a = m.M
i:
	Fn2364(m, b)
	a = m.M
	n = 0
	goto d
m:
	t = -1
	goto n
v:
	w = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if w == 0 {
		goto g
	}
	x = 8
	Y = *(*int32)(unsafe.Add(a, uint32(b+x)))
	*(*int32)(unsafe.Add(a, uint32(w+x))) = Y
	goto g
w:
	z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if z == 0 {
		goto h
	}
	A = 12
	ab = *(*int32)(unsafe.Add(a, uint32(b+A)))
	*(*int32)(unsafe.Add(a, uint32(z+A))) = ab
	goto h
p:
	p = Fn1780(m, l0, l1, c, f+12)
	a = m.M
	if p == -3 {
		e = -1
		goto b
	}
	F = -1
	if p == F {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G != 0 {
		goto y
	}
x:
	Fn4111(m, l1)
	a = m.M
	e = F
	goto b
r:
	Fn4146(m, 16961811, 2946)
	a = m.M
	e = -1
	goto b
y:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if H == 0 {
		goto z
	}
	Fn1788(m, H, 2, l0, l1, 0)
	a = m.M
z:
	Fn1814(m, l0, c, p, G)
	a = m.M
	e = 0
	goto b
c:
	s = g
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = r
	if r != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = d
C:
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = d
	T = l0 + 52
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(ap+q<<2))) = d
	g = 0
	goto c
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+q<<2)))
	if ak == 0 {
		goto D
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < P {
		g = O
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	if Q != 0 {
		g = O
		goto c
	}
	Fn2143(m, l1)
	a = m.M
	s = 0
	goto f
D:
	d = Fn2361(m, 16)
	a = m.M
	if d != 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	if S != 0 {
		goto j
	}
	Fn2143(m, l1)
	a = m.M
j:
	al = Fn4136(m)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = d
	goto C
}
func Fn1974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, B, o, C, D, E, j, F, G, H, I, J, p, q, K, r int32
	var L, N, b, k, O, s, P, t, Q, g, h, R, S, e, T, u int32
	var i, v, w, d, U, x, y, l, n, z, f, A int32
	_, _ = T, U
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(B+16)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if C == 0 {
		j = o
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = (D+E)<<2 + o
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 1 {
		q = j
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	I = base.I32_div_u_s(int32(2)<<(uint(H)%32), int32(3))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if J != 0 {
		goto d
	}
	p = 12
e:
	q = int32(int64(j)+int64(int32(1)<<(uint(G)%32))) + I*p + 20
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	r = q + K<<2
	L = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if L == 0 {
		b = r
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = N<<4 + r
f:
	if b != -1 {
		goto g
	}
	k = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if s == k {
		t = k
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = P
h:
	if t != 0 {
		A = k
		goto i
	}
g:
	if 1029 < uint32(b+5) {
		goto j
	}
	f = b<<4 + 20253584
a:
	A = f
i:
	return A
d:
	p = 8
	goto e
j:
	if 2147483646 < uint32(b+1073741823) {
		goto k
	}
	Q = 0
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if h == Q {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = S + -1
	Fn2196(m, h)
	a = m.M
	i = h
m:
	v = b >> 31
	*(*int32)(unsafe.Add(a, uint32(i+12))) = b ^ v - v
	w = 8
	*(*int32)(unsafe.Add(a, uint32(i+w))) = int32(uint32(b)>>30)&2 | w
	f = i
	goto a
k:
	d = Fn2371(m, 20)
	a = m.M
	if d != 0 {
		goto n
	}
	U = Fn4136(m)
	a = m.M
	f = 0
	goto a
l:
	e = Fn2371(m, 16)
	a = m.M
	if e == 0 {
		T = Fn4136(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	u = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < u {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = u + 1
o:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	i = e
	goto m
n:
	x = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	y = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = y + 1
p:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(b)>>30)&2 | 16
	l = d + 12
	n = b ^ x - x
q:
	*(*int32)(unsafe.Add(a, uint32(l))) = n & 1073741823
	z = int32(uint32(n) >> 30)
	if z != 0 {
		l = l + 4
		n = z
		goto q
	}
	f = d
	goto a
}
func Fn2025(m *base.Module, l0 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4115(m, e, 16798968)
	a = m.M
	return -1
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if f == 0 {
		g = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4115(m, g, 16899970)
		a = m.M
		return -1
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	return i
}
func Fn2030(m *base.Module, l0 int32) int32 {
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
	if j != 20216144 {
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
func Fn2035(m *base.Module, l0 int32) int32 {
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
func Fn2053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if c&1 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if e&1 == 0 {
		goto b
	}
a:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4115(m, g, 16798968)
	a = m.M
	return f
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
c:
	return l0
}
func Fn2086(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, d, i, j, k, e, l, o, n, f, g, p, q, r int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 20199196 {
		goto c
	}
	h = 20199196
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
b:
	if g == 0 {
		return 0
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if p == 0 {
		goto g
	}
	return 1
a:
	g = f
	goto b
d:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if k < 1 {
		f = j
		goto a
	}
	e = c + 16
	l = k
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == h {
		goto i
	}
	n = l + -1
	if n == 0 {
		f = j
		goto a
	}
	e = e + 4
	l = n
	goto h
j:
	f = 0
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(d+128)))
	if i != 0 {
		d = i
		goto e
	}
	goto j
i:
	g = 1
	goto b
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if q != 1 {
		return 0
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	s = *(*int32)(unsafe.Add(a, uint32(r+32)))
	return base.B2i32(s != 0)
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2130(m *base.Module, l0 int32) {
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
		q = *(*int32)(unsafe.Add(a, _consts[17]))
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
				Fn2143(m, b)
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
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[17]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if e == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = w + -1
	Fn2196(m, e)
	a = m.M
	b = e
c:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[17]))
	l = *(*int32)(unsafe.Add(a, uint32(k+3836)))
	n = l + 4
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	p = b + -4
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o | x&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20194596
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
	i = Fn4219(m, 20191392)
	a = m.M
	if i != 0 {
		b = i
		goto c
	}
	Fn1776(m, 20194596)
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
	Fn2143(m, c)
	a = m.M
	goto a
}
func Fn2145(m *base.Module, l0 int32, l1 int32) int32 {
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
		c = *(*int32)(unsafe.Add(a, _consts[38]))
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, _consts[39]))
			g = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0, 0, f)
			a = m.M
		}
		return l0
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn1131(m, d)
	a = m.M
	return e
}
func Fn2148(m *base.Module, l0 int32) {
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
func Fn2173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, d, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn2157(m, l0, l1, b+12)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return g
}
func Fn2175(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, g, h, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(c+144)))
	if b != 0 {
		if -1 < b {
			f = b
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c+16)))
			h = *(*int32)(unsafe.Add(a, uint32(c+20)))
			d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			e = d >> 31
			f = (g+h*(d^e-e)+3)&-4 + b
		}
		return l0 + f
	}
	return 0
}
func Fn2206(m *base.Module) {
	a := m.M
	var b int32
	_ = b
	b = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = 20253600
	*(*int32)(unsafe.Add(a, _consts[41])) = 20253584
	*(*int32)(unsafe.Add(a, _consts[42])) = 20276568
	*(*int32)(unsafe.Add(a, _consts[7])) = 20269984
	*(*int32)(unsafe.Add(a, _consts[43])) = 20310604
	return
}
func Fn2227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, d, g, h, i, j, k, l int32
	var n, o int64
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n + 1
	c = *(*int32)(unsafe.Add(a, _consts[44]))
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
			k = *(*int32)(unsafe.Add(a, _consts[45]))
			m.T0[c].(func(*base.Module, int32, int64, int32))(m, l1, o, k)
			a = m.M
			l = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*uint8)(unsafe.Add(a, uint32(l+8))) = uint8(j)
		}
	}
	return
}
func Fn2295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	if 37 < uint32(l0) {
		goto a
	}
	b = l0
b:
	c = b * 20
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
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
	f = *(*int32)(unsafe.Add(a, _consts[49]))
	if l1 < f {
		b = 30
		goto b
	}
	goto a
c:
	e = *(*int32)(unsafe.Add(a, _consts[50]))
	if e < l1 {
		b = 31
		goto b
	}
	goto a
	goto a
}
func Fn2356(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[51]))
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, b, l0, l1)
	a = m.M
	return
}
func Fn2365(m *base.Module, l0 int32) int32 {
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
		i = *(*int32)(unsafe.Add(b, _consts[53]))
		d = g<<2 + 4
		j = *(*int32)(unsafe.Add(b, _consts[54]))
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
func Fn2366(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, z, d, A, e, B, o, f, C, i, b, p, q, r, s, j int32
	var t, u, v, k, w, x, D, c, y, g, E, F, l, n int32
	h = 0
	if l0&3 == h {
		b = l0
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 0 {
		goto d
	}
	y = l0 - l0
e:
	g = y + 1
	if g < 0 {
		n = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[53]))
	F = *(*int32)(unsafe.Add(a, _consts[54]))
	l = m.T0[F].(func(*base.Module, int32, int32) int32)(m, E, g)
	a = m.M
	if l == 0 {
		n = h
		goto c
	}
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, l, l0, g)
f:
	n = l
c:
	return n
b:
	y = c - l0
	goto e
a:
	p = b + -5
	q = b + -4
g:
	r = 4
	s = p + r
	j = q + r
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = j
		goto g
	}
	v = s
	k = j
h:
	w = 1
	x = v + w
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if D != 0 {
		v = x
		k = k + w
		goto h
	}
	c = x
	goto b
d:
	d = l0 + 1
	if d&3 == 0 {
		b = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if A == 0 {
		c = d
		goto b
	}
	e = l0 + 2
	if e&3 == 0 {
		b = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if B == 0 {
		c = e
		goto b
	}
	o = 3
	f = l0 + o
	if f&o == 0 {
		b = f
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C == 0 {
		c = f
		goto b
	}
	i = l0 + 4
	if i&3 != 0 {
		c = i
		goto b
	}
	b = i
	goto a
}
func Fn2367(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, z, d, A, e, B, o, f, C, i, b, p, q, r, s, j int32
	var t, u, v, k, w, x, D, c, y, g, E, F, l, n int32
	h = 0
	if l0&3 == h {
		b = l0
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 0 {
		goto d
	}
	y = l0 - l0
e:
	g = y + 1
	if g < 0 {
		n = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[55]))
	F = *(*int32)(unsafe.Add(a, _consts[56]))
	l = m.T0[F].(func(*base.Module, int32, int32) int32)(m, E, g)
	a = m.M
	if l == 0 {
		n = h
		goto c
	}
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, l, l0, g)
f:
	n = l
c:
	return n
b:
	y = c - l0
	goto e
a:
	p = b + -5
	q = b + -4
g:
	r = 4
	s = p + r
	j = q + r
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = j
		goto g
	}
	v = s
	k = j
h:
	w = 1
	x = v + w
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if D != 0 {
		v = x
		k = k + w
		goto h
	}
	c = x
	goto b
d:
	d = l0 + 1
	if d&3 == 0 {
		b = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if A == 0 {
		c = d
		goto b
	}
	e = l0 + 2
	if e&3 == 0 {
		b = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if B == 0 {
		c = e
		goto b
	}
	o = 3
	f = l0 + o
	if f&o == 0 {
		b = f
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C == 0 {
		c = f
		goto b
	}
	i = l0 + 4
	if i&3 != 0 {
		c = i
		goto b
	}
	b = i
	goto a
}
func Fn2418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, G, v, H, I, J, K, L, N, O, P, n, o, p, q, Q int32
	var f, R, d, S, g, w, x, y, z, c, r, T, b, U, j, k int32
	var V, W, h, X, A, l, B, C, e, Y, D, E, s, t, F, i int32
	_, _ = X, Y
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 20190420 {
		goto d
	}
	if u != 20151944 {
		goto e
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	v = Fn2161(m, G, 20253584, 4)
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
	N = Fn2161(m, l1, L, 1)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	P = Fn2161(m, O, l1, 0)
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
	f = Fn528(m, l1, Q)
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
	b = Fn574(m, l0, l1, 1)
	a = m.M
	if b != -1 {
		goto k
	}
	return 0
j:
	T = Fn1647(m, r)
	a = m.M
	return T
a:
	r = c
	goto i
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = Fn2161(m, H, l1, 1)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	K = Fn2161(m, l1, J, 0)
	a = m.M
	n = I
	o = K
	goto g
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = Fn535(m, f, R)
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
	Fn2143(m, f)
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
	Fn2143(m, d)
	a = m.M
	c = g
	goto a
l:
	S = Fn2161(m, d, 20253584, 2)
	a = m.M
	g = S
	goto m
k:
	if 1029 < uint32(b+5) {
		goto n
	}
	i = b<<4 + 20253584
b:
	return i
n:
	if 2147483646 < uint32(b+1073741823) {
		goto o
	}
	U = 0
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if k == U {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))) = W + -1
	Fn2196(m, k)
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
	e = Fn2371(m, 20)
	a = m.M
	if e != 0 {
		goto r
	}
	Y = Fn4136(m)
	a = m.M
	i = 0
	goto b
p:
	h = Fn2371(m, 16)
	a = m.M
	if h == 0 {
		X = Fn4136(m)
		a = m.M
		i = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20190420
	A = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = A + 1
s:
	Fn2196(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	l = h
	goto q
r:
	D = b >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	E = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = E + 1
t:
	Fn2196(m, e)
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
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16796765
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = Fn4102(m, l, 16806973, b)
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
	o = Fn4244(m, 16796765, d, e, 1)
	a = m.M
	if o == e {
		h = e
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = p
f:
	q = Fn2457(m, l0, g)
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
func Fn2461(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, d, e, p, q, r, f, s, C, t, g, h, u, v, i int32
	var j, w, x, y, k, z, D, A, l, n, E, F, B, b, G, H int32
	var I, J int32
	_, _ = E, I
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20214736 {
		goto a
	}
	if c == 20215312 {
		goto a
	}
	o = 20214736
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
	v = 20215312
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
		*(*int32)(unsafe.Add(a, uint32(b))) = 16961785
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3042
		G = *(*int32)(unsafe.Add(a, _consts[0]))
		H = *(*int32)(unsafe.Add(a, _consts[2]))
		I = Fn4107(m, G, H, 16881121, b)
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
func Fn2522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, i, j, e, y, f, g, z, A, k, d, l, n, o, p int32
	var q, h, r, B, s, C, t, u, v, w, x int32
	if l1 != 0 {
		goto c
	}
	b = 20199788
d:
	if l0 != 0 {
		goto e
	}
	c = 20199788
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
	e = 20199788
j:
	y = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	if g == y {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58]))) = A + -1
	Fn2196(m, g)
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
	n = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn2143(m, c)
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
	Fn2143(m, b)
	a = m.M
b:
	x = 0
	goto n
k:
	k = Fn4219(m, 20216144)
	a = m.M
	if k == 0 {
		goto o
	}
	d = k
	goto l
}
func Fn2563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, d, g, h, u, v, i, j, b, k, w, l, n, c, x int32
	var o, p, q, r, s, y, t, z int32
	e = 0
	f = 20216904
	d = *(*int32)(unsafe.Add(a, _consts[59]))
	g = *(*int32)(unsafe.Add(a, _consts[60]))
	if d&4 == e {
		j = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[61]))
	u = *(*int32)(unsafe.Add(a, uint32(h+16)))
	v = *(*int32)(unsafe.Add(a, uint32(h+12)))
	i = u + v
	j = g + i<<2 + (i+3)&-4 + 4
c:
	b = Fn4220(m, j, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != e))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	k = *(*int32)(unsafe.Add(a, _consts[62]))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = k + 1
d:
	Fn2196(m, b)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if w&4 == 0 {
		goto a
	}
	Fn1892(m, b, f)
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
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
g:
	o = *(*int32)(unsafe.Add(a, _consts[17]))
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
func Fn2565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, e, f, A, B, k, l, h, d, n, o, p, q int32
	var r, i, s, C, t, D, c, u, g, E, F, j, v, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if b != 0 {
		goto e
	}
	c = 20310604
a:
	if c == 0 {
		goto c
	}
	if b < 1 {
		goto c
	}
	u = b
	g = 16
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	F = *(*int32)(unsafe.Add(a, uint32(E+g)))
	j = *(*int32)(unsafe.Add(a, uint32(F+8)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
g:
	*(*int32)(unsafe.Add(a, uint32(c+g))) = j
	w = u + -1
	if w != 0 {
		u = w
		g = g + 4
		goto f
	}
c:
	return c
e:
	if !(-1 < b) {
		Fn4146(m, 16962061, 40)
		a = m.M
		c = 0
		goto a
	}
	if 20 < uint32(b) {
		goto h
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[17]))
	e = z + b<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	if f == y {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = B + -1
	Fn2196(m, f)
	a = m.M
	h = f
i:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	d = h
j:
	n = b << 2
	if n == 0 {
		goto k
	}
	base.MemoryFill(m, d+16, int32(0), n)
k:
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	i = d + -8
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	s = d + -4
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r | C&3
	t = o + 3824
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	c = d
	goto a
d:
	c = 0
	goto a
l:
	l = Fn4136(m)
	a = m.M
	if l != 0 {
		d = l
		goto j
	}
	goto d
b:
	k = Fn4221(m, 20217248, b)
	a = m.M
	if k != 0 {
		h = k
		goto i
	}
	goto d
h:
	if 536870907 < uint32(b) {
		goto l
	}
	goto b
	goto b
}
func Fn2568(m *base.Module, l0 int32, l1 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b))) = 16962061
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 107
		i = *(*int32)(unsafe.Add(a, _consts[0]))
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = Fn4107(m, i, j, 16881121, b)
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
	o = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn4115(m, o, 16930677)
	a = m.M
	return n
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2+16)))
	return p
}
func Fn2570(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	h = l + 3824
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n + -1
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o & 1
	return
}
func Fn2583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16926131
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = Fn4102(m, k, 16806973, b)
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
	n = Fn4244(m, 16926131, d, e, 1)
	a = m.M
	if n == e {
		g = e
		goto b
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = Fn2587(m, l0, o)
	a = m.M
	return p
b:
	return g
d:
	if d != 0 {
		goto e
	}
	g = 20310604
	goto b
}
func Fn2589(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 < d {
		b = *(*int32)(unsafe.Add(a, uint32(l1+l2<<2+16)))
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2 + 1
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn2597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, c int32
	if l1 < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < d {
		goto b
	}
a:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn4115(m, f, 16930677)
	a = m.M
	return e
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
c:
	return b
}
func Fn2607(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, c, b, d, e, j, f, k, l int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if g&2 == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0+132)))
		return l
	}
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	i = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	c = i + -1
	b = h + c*28
	d = b + 91548
	if 10 < uint32(c) {
		e = d
	} else {
		e = b + 97240
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if j == l0 {
		f = d
	} else {
		f = e
	}
	k = *(*int32)(unsafe.Add(a, uint32(f+16)))
	return k
}
func Fn2615(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	for {
		d = l0 + c
		b = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
		*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = 0
		if b == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < e {
			} else {
				f = e + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = f
				if f != 0 {
				} else {
					Fn2143(m, b)
					a = m.M
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = 0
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
func Fn2621(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn12684(m, c)
	a = m.M
	f = Fn12675(m, c, 46, l+1)
	a = m.M
	if f != 0 {
		goto c
	}
	d = c
d:
	g = Fn12684(m, d)
	a = m.M
	if -1 < g {
		goto e
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, o, 16901505)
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
	p = Fn3049(m, d, g, 1, h, h)
	a = m.M
	i = p
	goto f
}
func Fn2629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, f, n, g, o, b, c, v, w, e, p, k, x, y, z, A int32
	var B, d, C, D, E, F, l, q, r, s, h, i, t, j int32
	_ = A
	u = m.G0
	f = u - 16
	m.G0 = f
	n = 12
	g = f + n
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	b = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	c = o + (b^int32(uint32(l1)>>3))&4095*n
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	if v != b {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if w != l1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if e != 0 {
		goto g
	}
	k = 1
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
f:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == 1 {
		j = 0
		goto c
	}
	if h&1 != 0 {
		goto h
	}
	j = h
c:
	m.G0 = f + 16
	return j
d:
	if b != 0 {
		d = b
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0+206))))
	if 999 < uint32(x) {
		d = b
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if y != 20226624 {
		d = b
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < z {
		d = b
		goto b
	}
	A = Fn2616(m, o, l0)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	d = B
b:
	C = Fn2631(m, l0, l1, g)
	a = m.M
	if -1 < C {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(p < 1073741824) {
		k = e | 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	k = e
	goto e
i:
	if d == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if D != 20226624 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < E {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = F & -2
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	if s != 0 {
		goto a
	}
	Fn2143(m, l)
	a = m.M
a:
	goto f
h:
	i = h & -2
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		j = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	j = i
	goto c
}
func Fn2645(m *base.Module, l0 int32) int32 {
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
		h = *(*int32)(unsafe.Add(a, _consts[3]))
		i = Fn4102(m, h, 16993012, b)
		a = m.M
		d = g
	}
	m.G0 = b + 16
	return d
}
func Fn2654(m *base.Module, l0 int32) int32 {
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
	l = Fn12684(m, c)
	a = m.M
	f = Fn12675(m, c, 46, l+1)
	a = m.M
	if f != 0 {
		goto c
	}
	d = c
d:
	g = Fn12684(m, d)
	a = m.M
	if -1 < g {
		goto e
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, o, 16901505)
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
	p = Fn3049(m, d, g, 1, h, h)
	a = m.M
	i = p
	goto f
}
func Fn2655(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn12684(m, c)
	a = m.M
	f = Fn12675(m, c, 46, l+1)
	a = m.M
	if f != 0 {
		goto c
	}
	d = c
d:
	g = Fn12684(m, d)
	a = m.M
	if -1 < g {
		goto e
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, o, 16901505)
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
	p = Fn3049(m, d, g, 1, h, h)
	a = m.M
	i = p
	goto f
}
func Fn2656(m *base.Module, l0 int32) int32 {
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
	l = Fn12684(m, c)
	a = m.M
	f = Fn12675(m, c, 46, l+1)
	a = m.M
	if f != 0 {
		goto c
	}
	d = c
d:
	g = Fn12684(m, d)
	a = m.M
	if -1 < g {
		goto e
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, o, 16901505)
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
	p = Fn3049(m, d, g, 1, h, h)
	a = m.M
	i = p
	goto f
}
func Fn2663(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn2663(m, u, l1)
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
func Fn2677(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, h, i, f, g, j, c int32
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if b&4096 != 0 {
		c = d
	} else {
		if b&512 != 0 {
			f = b
		} else {
			e = l0 + 84
			*(*int32)(unsafe.Add(a, uint32(e))) = b | 256
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
			}
			i = *(*int32)(unsafe.Add(a, uint32(e)))
			f = i
		}
		if f&4096 != 0 {
			c = d
		} else {
			g = 1
			j = Fn2666(m, l0, g, g)
			a = m.M
			c = j
		}
	}
	return c
}
func Fn2690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = 16807005
c:
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, f, c)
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
		c = 16807134
		goto c
	}
b:
	return 0
}
func Fn2714(m *base.Module, l0 int32) {
	a := m.M
	var c, d, i, j, e, b, f, g, k, h int32
	c = l0 + 84
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = d & -8195
		return
	}
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	j = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	e = j + -1
	b = i + e*28
	f = b + 91548
	if 10 < uint32(e) {
		g = f
	} else {
		g = b + 97240
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if k == l0 {
		h = f
	} else {
		h = g
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 0
	return
}
func Fn2728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = Fn2729(m, l0, l1)
	b = m.M
	if a != 0 {
		e = Fn2730(m, 0, l0, l1, a, l2, l3)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				Fn2143(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn2733(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = 20278584
	if l1 != e {
		goto c
	}
	p = 1
d:
	if p != 0 {
		q = 0
		y = Fn2160(m, l0, l1, q, q)
		a = m.M
		return y
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	C = Fn2730(m, l0, z, A, B, l1, 0)
	a = m.M
	return C
c:
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[67]))
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if u != g {
		d = f
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[68]))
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
	x = Fn12674(m, l, o, j*g)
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
	w = *(*int32)(unsafe.Add(a, _consts[69]))
	o = w
	goto l
j:
	n = 20
	goto k
}
func Fn2739(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, o, c, f, p, q, g, r, s, h, i, d, j, t, u int32
	var k, v, w, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	if b != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b+128)))
		if e != 0 {
			o = Fn2739(m, e)
			a = m.M
			c = o
		} else {
			c = 20218840
		}
		f = 16
		p = *(*int32)(unsafe.Add(a, uint32(b+f)))
		q = *(*int32)(unsafe.Add(a, uint32(c+f)))
		if p != q {
			i = b
		} else {
			g = 20
			r = *(*int32)(unsafe.Add(a, uint32(b+g)))
			s = *(*int32)(unsafe.Add(a, uint32(c+g)))
			if r == s {
				h = c
			} else {
				h = b
			}
			i = h
		}
		d = i
	} else {
		d = 20218840
	}
	j = 16
	t = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	u = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if t != u {
		n = l0
	} else {
		k = 20
		v = *(*int32)(unsafe.Add(a, uint32(l0+k)))
		w = *(*int32)(unsafe.Add(a, uint32(d+k)))
		if v == w {
			l = d
		} else {
			l = l0
		}
		n = l
	}
	return n
}
func Fn2742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, e, h, g, i, q, c, j, k, d, r, l, f int32
	_ = q
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	b = Fn2172(m, l0, 20281272)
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
	i = Fn2361(m, g<<2)
	a = m.M
	if i != 0 {
		c = i
		goto b
	}
	q = Fn4136(m)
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
	Fn2143(m, b)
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
	k = Fn850(m, o, b&-2, c, g, l2)
	a = m.M
	if c == e {
		d = k
		goto c
	}
	Fn2364(m, c)
	a = m.M
	d = k
	goto c
}
func Fn2744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, r, s, h, i, j, t, u, v, d, c, f, k, l, n, o int32
	var e, g, p, q int32
	b = Fn2745(m, l0)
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4114(m, i, v, 16921545)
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
	Fn2143(m, b)
	a = m.M
c:
	return g
a:
	g = e
	goto b
e:
	d = 0
	c = Fn1557(m, d)
	a = m.M
	if c == d {
		e = d
		goto a
	}
	f = Fn1574(m, c, b)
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
	Fn2143(m, c)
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
	Fn2143(m, f)
	a = m.M
d:
	e = c
	goto a
}
func Fn2750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, f, g, L, N, q, c, r, s, t, u, v, j, w, O, x int32
	var P, b, Q, R, d, k, S, T, l, n, y, z, e, A, U, B int32
	var C, D, E, h, V, o, p, F, W, G, X, i, H, I, J int32
	K = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	if g == K {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = N + -1
	Fn2196(m, g)
	a = m.M
	c = g
f:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	j = c + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	w = c + -4
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | O&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = r
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	x = s + 3824
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	b = c
g:
	if b == 0 {
		return 0
	}
	Q = Fn2751(m, b, l0)
	a = m.M
	if Q != 0 {
		H = 0
		goto h
	}
	R = m.G0
	d = R - 16
	m.G0 = d
	if b == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if k == 20194384 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if S&536870912 != 0 {
		goto a
	}
	T = Fn2626(m, k, 20194384)
	a = m.M
	if T != 0 {
		goto a
	}
i:
	Fn4146(m, 16961811, 3817)
	a = m.M
	i = 0
b:
	m.G0 = d + 16
	H = i
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	return H
e:
	q = Fn4219(m, 20191392)
	a = m.M
	if q != 0 {
		c = q
		goto f
	}
	Fn1776(m, 20194596)
	a = m.M
	b = 0
	goto g
a:
	l = 0
	n = b + 8
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = Fn1557(m, y)
	a = m.M
	if z == l {
		i = l
		goto b
	}
	e = z
	A = y
j:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if A == U {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto d
	}
	Fn2143(m, e)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	E = Fn1557(m, D)
	a = m.M
	if E != 0 {
		e = E
		A = D
		goto j
	}
	i = l
	goto b
k:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	V = Fn1784(m, b, d+12, d+8, h, h)
	a = m.M
	if V == h {
		goto l
	}
	o = 0
m:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
n:
	W = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(W+o))) = p
	G = 0
	X = Fn1784(m, b, d+12, d+8, G, G)
	a = m.M
	if X != 0 {
		o = o + 4
		goto m
	}
l:
	i = e
	goto b
}
func Fn2909(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = 20199788
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
		c = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if k == 20185808 {
		goto d
	}
	Fn4146(m, 16962202, 405)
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
func Fn2910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn2940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn4244(m, 16965151, l2, i, i)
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
	b = Fn4394(m, 16904633)
	a = m.M
	if b == f {
		c = f
		goto a
	}
	e = Fn2165(m, b, 16788810)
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
	Fn2143(m, b)
	a = m.M
	c = q
	goto a
f:
	h = Fn858(m, e, d+4, 3, 0)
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
	Fn2143(m, e)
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
func Fn2951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn4244(m, 16965151, l2, i, i)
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
	b = Fn4394(m, 16904633)
	a = m.M
	if b == f {
		c = f
		goto a
	}
	e = Fn2165(m, b, 16788838)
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
	Fn2143(m, b)
	a = m.M
	c = q
	goto a
f:
	h = Fn858(m, e, d+4, 3, 0)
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
	Fn2143(m, e)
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
func Fn2980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, e, f, g, t, I, c, u, h, v, i, w, x, j, y, k int32
	var z, l, J, n, o, A, K, d, B, p, C, q, D, E, r, F int32
	var s, G, H, L int32
	b = l2
	if l3 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if g&32 == 0 {
		goto e
	}
	if g&64 != 0 {
		goto f
	}
	t = 28
g:
	c = e + t
h:
	switch int32(uint32(g)>>2)&7 + -1 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	if l3 == 0 {
		goto b
	}
	base.MemoryFill(m, c+f, b, l3)
c:
	if l4 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = l3 + l1 + J
	o = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if o&32 == 0 {
		goto l
	}
	if o&64 != 0 {
		goto m
	}
	A = 28
n:
	d = l + A
o:
	switch int32(uint32(o)>>2)&7 + -1 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	if l4 == 0 {
		goto a
	}
	base.MemoryFill(m, d+n, b, l4)
d:
	H = l0 + 20
	L = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = L + l3
	return
e:
	I = *(*int32)(unsafe.Add(a, uint32(e+28)))
	c = I
	goto h
f:
	t = 20
	goto g
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto c
k:
	x = 2
	j = c + f<<(uint(x)%32)
	y = j + l3<<(uint(x)%32)
	if uint32(y) <= uint32(j) {
		goto b
	}
	k = j
s:
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	z = k + 4
	if uint32(z) < uint32(y) {
		k = z
		goto s
	}
	goto b
i:
	u = 1
	h = c + f<<(uint(u)%32)
	v = h + l3<<(uint(u)%32)
	if uint32(v) <= uint32(h) {
		goto b
	}
	i = h
t:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(b)
	w = i + 2
	if uint32(w) < uint32(v) {
		i = w
		goto t
	}
	goto b
l:
	K = *(*int32)(unsafe.Add(a, uint32(l+28)))
	d = K
	goto o
m:
	A = 20
	goto n
q:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto d
r:
	E = 2
	r = d + n<<(uint(E)%32)
	F = r + l4<<(uint(E)%32)
	if uint32(F) <= uint32(r) {
		goto a
	}
	s = r
u:
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	G = s + 4
	if uint32(G) < uint32(F) {
		s = G
		goto u
	}
	goto a
p:
	B = 1
	p = d + n<<(uint(B)%32)
	C = p + l4<<(uint(B)%32)
	if uint32(C) <= uint32(p) {
		goto a
	}
	q = p
v:
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(b)
	D = q + 2
	if uint32(D) < uint32(C) {
		q = D
		goto v
	}
	goto a
	goto a
}
func Fn3015(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[70]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[71]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[72]))))
	return int32(uint32(e)>>6) & 1
}
func Fn3017(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[70]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[71]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[72]))))
	return int32(uint32(e)>>9) & 1
}
func Fn3018(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, e, d, f, a int32
	c = -1
	if 1114111 < uint32(l0) {
		a = c
	} else {
		e = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[70]))))
		d = int32(*(*uint16)(unsafe.Add(b, uint32(e<<8|l0&127<<1)+uint32(_consts[71]))))
		if uint32((d+-16)&65535) < 65526 {
			a = c
		} else {
			f = int32(*(*uint8)(unsafe.Add(b, uint32(d<<4)+uint32(_consts[73]))))
			a = f
		}
	}
	return a
}
func Fn3019(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b int32
	if 1114111 < uint32(l0) {
		goto a
	}
	a = 1
	d = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[70]))))
	e = int32(*(*uint16)(unsafe.Add(c, uint32(d<<8|l0&127<<(uint(a)%32))+uint32(_consts[71]))))
	if 65525 < uint32((e+-16)&65535) {
		b = a
		goto b
	}
a:
	b = 0
b:
	return b
}
func Fn3020(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, c, d, h, i, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[70]))))
		g = int32(*(*uint16)(unsafe.Add(a, uint32(f<<8|l0&127<<1)+uint32(_consts[71]))))
		b = g
	}
	c = 4
	d = b << (uint(c) % 32)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))))
	if h&c == 0 {
		e = -1
	} else {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))))
		e = i
	}
	return e
}
func Fn3021(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[70]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[71]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[72]))))
	return int32(uint32(e)>>2) & 1
}
func Fn3022(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[70]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[71]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[72]))))
	return int32(uint32(e)>>11) & 1
}
func Fn3023(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[70]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[71]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[72]))))
	return int32(uint32(e)>>10) & 1
}
func Fn3024(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[70]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[71]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[72]))))
	return int32(uint32(e)>>3) & 1
}
func Fn3025(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[70]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[71]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[72]))))
	return int32(uint32(e)>>7) & 1
}
func Fn3032(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[70]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[71]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[72]))))
	return int32(uint32(e)>>13) & 1
}
func Fn3033(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[70]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[71]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[72]))))
	return int32(uint32(e)>>12) & 1
}
func Fn3044(m *base.Module, l0 int32, l1 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b))) = 16962116
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1814
		i = *(*int32)(unsafe.Add(a, _consts[0]))
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = Fn4107(m, i, j, 16881121, b)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16962116
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1820
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = Fn4107(m, q, r, 16881121, c)
	a = m.M
	m.G0 = c + f
	return -1
b:
	t = Fn3045(m, l0, l1)
	a = m.M
	return t
}
func Fn3048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	if -1 < l1 {
		if l0 == 0 {
			if l1 != 0 {
				f = 0
				g = *(*int32)(unsafe.Add(a, _consts[2]))
				Fn4115(m, g, 16909038)
				a = m.M
				return f
			}
			return 20276568
		}
		b = 0
		e = Fn3049(m, l0, l1, 1, b, b)
		a = m.M
		return e
	}
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, d, 16908986)
	a = m.M
	return c
}
func Fn3063(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn3064(m, c+12, l0, l1)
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
	Fn2143(m, e)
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
	Fn2143(m, b)
	a = m.M
b:
	x = Fn3035(m)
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
	A = Fn3039(m, t)
	a = m.M
	f = A
	goto c
h:
	q = Fn3040(m, b, i)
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
	Fn2143(m, b)
	a = m.M
d:
	f = 0
	goto c
}
func Fn3069(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn3064(m, c+12, l0, l1)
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
	Fn2143(m, e)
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
	Fn2143(m, b)
	a = m.M
b:
	x = Fn3035(m)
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
	A = Fn3039(m, t)
	a = m.M
	f = A
	goto c
h:
	q = Fn3040(m, b, i)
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
	Fn2143(m, b)
	a = m.M
d:
	f = 0
	goto c
}
func Fn3115(m *base.Module, l0 int32) int32 {
	b := m.M
	var y, e, a, z, f, A, g, B, n, h, C, i, c, o, p, q int32
	var r, j, s, t, u, k, v, w, D, d, x, E, F, G, l int32
	y = m.G0
	e = y - 16
	m.G0 = e
	a = Fn3113(m, l0, e+12)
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
	G = *(*int32)(unsafe.Add(b, _consts[14]))
	Fn4115(m, G, 16868217)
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
func Fn3171(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, W, c, u, v, q, r, w, x, y, X, z, Y, h, A, Z int32
	var aa, ab, i, B, C, D, ac, E, ad, j, F, ae, af, ag, G, k int32
	var H, ah, f, b, l, n, ai, s, aj, ak, I, g, o, al, J, K int32
	var L, N, O, d, P, Q, am, R, S, T, an, U, ao, p, e, V int32
	_ = ah
	t = 0
	W = m.G0
	c = W - 16
	m.G0 = c
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	q = c + 12
	r = c + u
	if v < t {
		G = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = 2147483647
	if l1 == 20199788 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x != 20190420 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 15 < uint32(y) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	i = X * (1 - y&3)
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = i
l:
	if l2 == 20199788 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if C != 20190420 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if 15 < uint32(D) {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	k = ac * (1 - D&3)
e:
	*(*int32)(unsafe.Add(a, uint32(r))) = k
m:
	H = 1
	ah = Fn2527(m, v, q, r, H)
	a = m.M
	f = H
b:
	if f != 0 {
		goto n
	}
	V = 0
o:
	m.G0 = c + 16
	return V
n:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 0 {
		goto i
	}
	if l < n {
		goto i
	}
	ai = Fn3181(m, l0)
	a = m.M
	e = ai
a:
	V = e
	goto o
f:
	f = G
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(x+48)))
	if z == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z+132)))
	if Y == 0 {
		goto j
	}
	h = Fn504(m, l1, 0)
	a = m.M
	if h != -1 {
		i = h
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if A == 0 {
		i = h
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if Z == 0 {
		i = h
		goto d
	}
	f = 0
	goto b
j:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4114(m, w, ab, 16944509)
	a = m.M
	f = aa
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(C+48)))
	if E == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(E+132)))
	if ad == 0 {
		goto k
	}
	j = Fn504(m, l2, 0)
	a = m.M
	if j != -1 {
		k = j
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if F == 0 {
		k = j
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if ae == 0 {
		k = j
		goto e
	}
	f = 0
	goto b
k:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4114(m, B, ag, 16944509)
	a = m.M
	G = af
	goto f
i:
	if b < 0 {
		goto p
	}
	if l < n {
		goto q
	}
	s = n
r:
	if -1 < s {
		goto s
	}
p:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn4115(m, ak, 16930626)
	a = m.M
	e = aj
	goto a
s:
	I = 20276568
	if l < b {
		p = I
		goto c
	}
	if n <= b {
		p = I
		goto c
	}
	g = s - b
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if o&64 == 0 {
		goto t
	}
	if o&32 == 0 {
		goto u
	}
	J = l0 + 20
v:
	K = J + b
	if g != 1 {
		goto w
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	N = L & 255
	if L < 0 {
		goto x
	}
	O = N*24 + 20303428
y:
	e = O
	goto a
q:
	s = l
	goto r
c:
	e = p
	goto a
t:
	S = l0 + 28
	T = int32(uint32(o)>>2) & 7
	if o&32 != 0 {
		U = S
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	U = an
z:
	ao = Fn3055(m, T, U+T*b, g)
	a = m.M
	p = ao
	goto c
u:
	al = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	J = al
	goto v
w:
	d = Fn3041(m, g, 127)
	a = m.M
	if d != 0 {
		goto A
	}
	e = 0
	goto a
x:
	O = N<<5 + 20302404
	goto y
A:
	P = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if P&32 == 0 {
		goto B
	}
	if P&64 != 0 {
		goto C
	}
	Q = 28
D:
	R = d + Q
E:
	if g == 0 {
		p = d
		goto c
	}
	base.MemoryCopy(m, R, K, g)
	e = d
	goto a
B:
	am = *(*int32)(unsafe.Add(a, uint32(d+28)))
	R = am
	goto E
C:
	Q = 20
	goto D
}
func Fn3196(m *base.Module, l0 int32) int32 {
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
		f = Fn4702(m, e, i*(int32(uint32(b)>>2)&7))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
		g = f
	}
	return g
}
func Fn3204(m *base.Module, l0 int32) int32 {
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
		f = Fn4702(m, e, i*(int32(uint32(b)>>2)&7))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
		g = f
	}
	return g
}
func Fn3207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h int32
	var b int64
	c = Fn4808(m)
	a = m.M
	d = Fn2716(m, l1, 20227424, 1, base.B2i32(l1 == c))
	a = m.M
	if d < 0 {
		goto a
	}
	e = Fn4808(m)
	a = m.M
	f = Fn2716(m, l1, 20228160, 1, base.B2i32(l1 == e))
	a = m.M
	if f < 0 {
		goto a
	}
	g = Fn4808(m)
	a = m.M
	h = Fn2716(m, l1, 20228372, 1, base.B2i32(l1 == g))
	a = m.M
	if !(h < 0) {
		b = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = b
		return
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16844751
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16844969
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn3210(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, d, z, e, A, l, f, B, h, b, n, o, p, q, i, r int32
	var s, t, j, u, v, C, c, k, D, E, g, w, F, G, H, x int32
	if l0&3 == 0 {
		b = l0
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y != 0 {
		goto c
	}
	k = l0 - l0
d:
	if !(-1 < k) {
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, E, 16901505)
		a = m.M
		return D
	}
	g = 0
	w = Fn3049(m, l0, k, 1, g, g)
	a = m.M
	if w == g {
		x = g
		goto e
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	H = Fn3052(m, G, w, F)
	a = m.M
	x = H
e:
	return x
b:
	k = c - l0
	goto d
a:
	n = b + -5
	o = b + -4
f:
	p = 4
	q = n + p
	i = o + p
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = i
		goto f
	}
	t = q
	j = i
g:
	u = 1
	v = t + u
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if C != 0 {
		t = v
		j = j + u
		goto g
	}
	c = v
	goto b
c:
	d = l0 + 1
	if d&3 == 0 {
		b = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if z == 0 {
		c = d
		goto b
	}
	e = l0 + 2
	if e&3 == 0 {
		b = e
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if A == 0 {
		c = e
		goto b
	}
	l = 3
	f = l0 + l
	if f&l == 0 {
		b = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if B == 0 {
		c = f
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		c = h
		goto b
	}
	b = h
	goto a
}
func Fn3268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4244(m, 16875833, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 20199788
d:
	g = Fn3269(m, l0, 0, c)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn3273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4244(m, 16875826, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 20199788
d:
	g = Fn3269(m, l0, 1, c)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn3276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4244(m, 16875834, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 20199788
d:
	g = Fn3269(m, l0, 2, c)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn3284(m *base.Module, l0 int32, l1 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 != 20199788 {
		goto f
	}
	n = 16921210
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16785056
	Y = Fn4102(m, V, 16849158, b)
	a = m.M
	m.G0 = b + 16
	return 0
e:
	o = 0
	Z = Fn3160(m, l0, l1, o, 2147483647, -1)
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
	aa = Fn3181(m, l0)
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
	if C != 20226624 {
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
	ac = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn4115(m, ac, 16930626)
	a = m.M
	f = ab
	goto a
l:
	q = 20276568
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
	v = u*24 + 20303428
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
	ag = Fn3055(m, A, B+A*c, g)
	a = m.M
	k = ag
	goto c
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	r = ad
	goto o
p:
	e = Fn3041(m, g, 127)
	a = m.M
	if e != 0 {
		goto t
	}
	f = 0
	goto a
q:
	v = u<<5 + 20302404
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
	Fn4146(m, 16962116, 2441)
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
	h = Fn3041(m, E, K)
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
func Fn3285(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 != 20199788 {
		goto e
	}
	p = 16921210
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16785035
	aa = Fn4102(m, X, 16849158, b)
	a = m.M
	m.G0 = b + 16
	return 0
d:
	q = 0
	ab = Fn3160(m, l0, l1, q, 2147483647, 1)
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
	ad = Fn3181(m, l0)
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
	if E != 20226624 {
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
		af = *(*int32)(unsafe.Add(a, _consts[31]))
		Fn4115(m, af, 16930626)
		a = m.M
		d = ae
		goto a
	}
	s = 20276568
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
	x = w*24 + 20303428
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
	aj = Fn3055(m, C, D+C*e, g)
	a = m.M
	l = aj
	goto c
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	t = ag
	goto o
p:
	c = Fn3041(m, g, 127)
	a = m.M
	if c != 0 {
		goto t
	}
	d = 0
	goto a
q:
	x = w<<5 + 20302404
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
	Fn4146(m, 16962116, 2441)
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
	h = Fn3041(m, G, N)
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
func Fn3299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 32
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l0
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = e
	f = Fn3300(m, a+20, l1, l2, 2, a+12)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn3301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, d, a, f, g int32
	c = 0
	e = m.G0
	d = 32
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l0
	f = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = f
	g = Fn3300(m, a+20, c, l1, 2, a+12)
	b = m.M
	m.G0 = a + d
	return g
}
func Fn3350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if F == 20191392 {
		goto d
	}
	Fn4146(m, 16962332, 2949)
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
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, P, 16925457)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 16907248
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = Fn4102(m, I, 16806929, g)
	a = m.M
	h = H
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Q = Fn4244(m, 16965333, e, 1, 2)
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
func Fn3351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, F, 16925457)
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
	U = Fn3352(m, l0, S, T)
	a = m.M
	z = U
c:
	m.G0 = b + 16
	return z
b:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G = Fn4244(m, 16964967, e, 1, 2)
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
func Fn3435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, _consts[17]))
	if b != 0 {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))))
		if e&1 != 0 {
			h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = h + 1
			return 20199788
		}
		f = 0
		g = *(*int32)(unsafe.Add(a, _consts[25]))
		Fn4115(m, g, 16946894)
		a = m.M
		return f
	}
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4115(m, d, 16867002)
	a = m.M
	return c
}
func Fn3437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, i, e, q, j, k, d, l, c, r, n, f, o, s int32
	var t, p int32
	var u, v int64
	_, _ = q, r
	b = *(*int32)(unsafe.Add(a, _consts[17]))
	if b != 0 {
		goto c
	}
	o = 16867002
d:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4115(m, t, o)
	a = m.M
	p = s
e:
	return p
c:
	g = b + 5576
	u = Fn5113(m)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if u != v {
		f = -1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = h + -1
g:
	f = 0
a:
	if -1 < f {
		p = 20199788
		goto e
	}
	o = 16897729
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 0
	i = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))))
	q = base.B2i32(e == 1)
	if e == 1 {
		goto h
	}
	j = e
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = uint8(j)
	if e == 1 {
		f = i
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))))
	if k&1 == 0 {
		goto b
	}
	d = k
j:
	if d&2 == 0 {
		goto k
	}
	Fn4673(m, g, 1904, g)
	a = m.M
	goto g
h:
	j = i
	goto i
b:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto b
k:
	l = 0
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))))
	r = base.B2i32(c == d&255)
	if c == d&255 {
		goto m
	}
	n = c
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = uint8(n)
	if c == d&255 {
		f = l
		goto a
	}
	if c&1 != 0 {
		d = c
		goto j
	}
	goto l
m:
	n = l
	goto n
}
func Fn3469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	u = Fn4136(m)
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
	c = Fn2361(m, 8208)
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
func Fn3470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	u = Fn4136(m)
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
	c = Fn2361(m, 8208)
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
func Fn3472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, h, d, i, j, s, t, c, k, e, f, l, n, o, p, q int32
	var u, v, r, b int32
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+h)))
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
	u = Fn4136(m)
	a = m.M
	b = u
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
f:
	return b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
g:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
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
func Fn3473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	u = Fn4136(m)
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
	c = Fn2361(m, 8208)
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
func Fn3474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	u = Fn4136(m)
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
	c = Fn2361(m, 8208)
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
func Fn3476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, h, d, i, j, s, t, c, k, e, f, l, n, o, p, q int32
	var u, v, r, b int32
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+h)))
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
	u = Fn4136(m)
	a = m.M
	b = u
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 21
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
f:
	return b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
g:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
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
func Fn3477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	u = Fn4136(m)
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
	c = Fn2361(m, 8208)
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
func Fn3480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, t, 16861455)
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
	w = Fn4136(m)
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
	b = Fn2361(m, 8208)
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
func Fn3490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, d, h, i, j, s, t, c, k, e, f, l, n, o, p, q int32
	var u, v, r, b int32
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+g)))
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
	u = Fn4136(m)
	a = m.M
	b = u
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
f:
	return b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
g:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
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
func Fn3496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, t, 16796366)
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
	w = Fn4136(m)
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
	b = Fn2361(m, 8208)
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
func Fn3498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, t, 16892555)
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
	w = Fn4136(m)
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
	b = Fn2361(m, 8208)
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
func Fn3512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	u = Fn4136(m)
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
	c = Fn2361(m, 8208)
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
func Fn3514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	u = Fn4136(m)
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
	c = Fn2361(m, 8208)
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
func Fn3515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var g, d, h, i, j, s, t, c, k, e, f, l, n, o, p, q int32
	var u, v, r, b int32
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 32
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
	u = Fn4136(m)
	a = m.M
	b = u
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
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
	c = Fn2361(m, 8208)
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
func Fn3517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l1 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, t, 16944058)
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
	w = Fn4136(m)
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
	b = Fn2361(m, 8208)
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
func Fn3518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, t, 16848347)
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
	w = Fn4136(m)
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
	b = Fn2361(m, 8208)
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
func Fn3521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, t, 16913323)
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
	w = Fn4136(m)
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
	b = Fn2361(m, 8208)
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
func Fn3522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, t, 16878854)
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
	w = Fn4136(m)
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
	b = Fn2361(m, 8208)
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
func Fn3524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	v = Fn4136(m)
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
	c = Fn2361(m, 8208)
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
func Fn3527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, d, h, i, j, s, t, c, k, e, f, l, n, o, p, q int32
	var u, v, r, b int32
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+g)))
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
	u = Fn4136(m)
	a = m.M
	b = u
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
f:
	return b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
g:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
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
func Fn3547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, e, i, u, v, f, w, c, g, x, y, z, A, j, k, d int32
	var B, l, C, n, h, o, p, D, b, q, r, s int32
	_ = C
	t = 0
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	i = e + 41388
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[79]))))
	if u == 4 {
		goto d
	}
	v = Fn4603(m, i, 1588, i)
	a = m.M
	if v < 0 {
		s = t
		goto e
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	w = m.G0
	c = w - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if g == 20214736 {
		goto b
	}
	if g == 20215312 {
		goto b
	}
	x = Fn2626(m, g, 20214736)
	a = m.M
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	z = Fn2626(m, y, 20215312)
	a = m.M
	if z != 0 {
		goto b
	}
	Fn4146(m, 16961785, 3069)
	a = m.M
	b = -1
a:
	m.G0 = c + 16
	if b == 1 {
		goto f
	}
	q = 20151784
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
	if A != 20226624 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if j != -1 {
		p = j
		goto c
	}
j:
	k = Fn2164(m, l1)
	a = m.M
	if k != -1 {
		p = k
		goto c
	}
	d = Fn4124(m)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if B == l {
		goto k
	}
	Fn4104(m, d)
	a = m.M
	b = -1
	goto a
c:
	D = Fn2441(m, f, l1, p, c+12)
	a = m.M
	b = D
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	C = Fn4102(m, l, 17038208, c)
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
	Fn2143(m, d)
	a = m.M
	b = h
	goto a
f:
	q = 20151768
	goto g
h:
	r = 0
	goto i
}
func Fn3621(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, d, j, e, k, f, g, l, h, c int32
	b = 0
	if l0 == b {
		c = b
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		if i == 0 {
			c = b
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			j = *(*int32)(unsafe.Add(a, uint32(d)))
			if j != 25 {
				c = b
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(d+4)))
				k = *(*int32)(unsafe.Add(a, uint32(e)))
				if k != 22 {
					c = b
				} else {
					f = 4
					g = *(*int32)(unsafe.Add(a, uint32(e+f)))
					l = *(*int32)(unsafe.Add(a, uint32(g+f)))
					if l == 20226624 {
						h = g
					} else {
						h = 0
					}
					c = h
				}
			}
		}
	}
	return c
}
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn2362(m, r, D)
	a = m.M
	if s != 0 {
		f = s
		g = r
		goto a
	}
	E = Fn4136(m)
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
	H = Fn4136(m)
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
	G = Fn4136(m)
	a = m.M
	h = -1
	goto b
d:
	q = 0
	goto e
i:
	v = d * t
	e = Fn2363(m, k, v)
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
func Fn3682(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4146(m, 16961948, 604)
	a = m.M
	k = -1
e:
	if k != -1 {
		goto h
	}
	o = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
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
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4115(m, T, 17039904)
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
	r = Fn506(m, l1)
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
	Fn2143(m, d)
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
	F = b<<5 + 20302404
s:
	e = F
	goto a
q:
	c = Fn3041(m, 1, b)
	a = m.M
	if c != 0 {
		goto t
	}
	e = 0
	goto a
r:
	F = b*24 + 20303428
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
func Fn3685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, A, n, b, B, i, o, C, D, E, F, e, G, g, p, q int32
	var c, d, H, I, r, J, K, L, N, O, P, s, t, j, u, v int32
	var w, k, l, Q, R, x, y, f, S, T, z int32
	h = 0
	A = m.G0
	n = 16
	b = A - n
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	B = m.G0
	i = B - n
	m.G0 = i
	o = 4
	C = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&o != 0 {
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, F, 16925457)
	a = m.M
	f = E
a:
	m.G0 = i + 16
	if f == 0 {
		z = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn2184(m, S)
	a = m.M
	z = T
c:
	m.G0 = b + 16
	return z
b:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G = Fn4244(m, 16865894, e, h, 1)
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
	j = q + r
	if e&2147483644 != j {
		q = j
		c = c + s
		d = t
		goto e
	}
	if p == 0 {
		f = g
		goto a
	}
	u = j
	v = t
d:
	w = p
	k = u<<2 + l1 + 16
	l = v
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	x = 4
	y = w + -1
	if y != 0 {
		w = y
		k = k + x
		l = l + x
		goto f
	}
	f = g
	goto a
}
func Fn3720(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn12487(m)
	a = m.M
	r = Fn12478(m, q, b)
	a = m.M
	if r != 0 {
		goto a
	}
	s = Fn12472(m, b, b+40)
	a = m.M
	t = Fn12473(m, b, b+36, b+44)
	a = m.M
	u = Fn12471(m, b)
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
func Fn3772(m *base.Module) int32 {
	b := m.M
	var g, h, c, a, d, i, j, e, k, f int32
	g = 0
	h = *(*int32)(unsafe.Add(b, _consts[0]))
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
func Fn3782(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, d, i, j, k, h, b int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = base.B2i32(f != e)
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if d == e {
		b = c
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(g+60)))
		if d == i {
			b = c
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(d)))
			k = *(*int32)(unsafe.Add(a, uint32(j&-2+24)))
			h = k & 33423360
			if h == 0 {
				b = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = h | f
				b = 1
			}
		}
	}
	return b
}
func Fn3832(m *base.Module, l0 int32) int32 {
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
		f = *(*int32)(unsafe.Add(c, _consts[2]))
		g = Fn4102(m, f, 16927722, a)
		c = m.M
		b = e
	case 3:
		b = 39
	}
	m.G0 = a + 16
	return b
}
func Fn3857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	K = Fn1798(m, l3, l4, c+12)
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
	j = Fn1669(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j == 0 {
		b = i
		goto a
	}
	u = -1
	L = Fn1806(m, l3, l4, j)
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
	R = Fn3827(m, d, Q+1)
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
	Fn2143(m, z)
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
	N = Fn1653(m, s)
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
func Fn3914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, y, f, z, b, k, A, l, n, g, o, B, h, p, i int32
	var q, C, e, j, r, s, t, u, c, v, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	d = Fn3915(m, x, l1, 1)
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
	A = Fn1798(m, f, d, b+12)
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
	g = Fn1669(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g == 0 {
		c = k
		goto a
	}
	o = -1
	B = Fn1806(m, f, d, g)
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
	Fn2143(m, d)
	a = m.M
d:
	return c
c:
	Fn2143(m, t)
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
	C = Fn1653(m, l)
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
func Fn3925(m *base.Module, l0 int32) int32 {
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
func Fn3955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = Fn2362(m, 1, 68)
	a = m.M
	if d != 0 {
		goto n
	}
	ad = Fn4136(m)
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
	ao = Fn3861(m, c, l0)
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
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = Fn4102(m, aB, 16927789, b)
	a = m.M
	f = v
a:
	m.G0 = b + 80
	if f < 0 {
		L = 0
		goto t
	}
	aF = Fn3953(m, c, base.B2i32(am != 3))
	a = m.M
	L = aF
t:
	aG = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aG == 0 {
		goto u
	}
	aH = Fn4124(m)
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
	Fn3918(m, aK)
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
	aO = Fn879(m, aN, 16795467)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	aQ = Fn512(m, aP, x)
	a = m.M
	if -1 < aQ {
		goto w
	}
	Fn4118(m, 16893085, 0)
	a = m.M
w:
	if e == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	aT = Fn4545(m, aS, e)
	a = m.M
	if -1 < aT {
		goto d
	}
	Fn4118(m, 16936382, 0)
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
	Fn2143(m, e)
	a = m.M
c:
	Fn4104(m, aH)
	a = m.M
u:
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if T == 0 {
		goto x
	}
	Fn4961(m, T)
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
	Fn2143(m, o)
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
	Fn2143(m, p)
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
	Fn2143(m, q)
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
	Fn2143(m, r)
	a = m.M
h:
	Fn2364(m, c)
	a = m.M
	return L
n:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 64424509440
	y = Fn1775(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+44))) = y
	if y == 0 {
		goto b
	}
	z = 0
	A = Fn1557(m, z)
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
	ae = Fn4190(m, l0, l1, C)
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
	ah = Fn4822(m)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(ah+140)))
	t = ai
B:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d+56))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = t
	aj = Fn3626(m, l0, l4, l1, t, s, u, 1, l5)
	a = m.M
	if aj == u {
		goto b
	}
	G = Fn4960(m, l0, l1, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+4))) = G
	if G != 0 {
		c = d
		goto p
	}
	ak = Fn4116(m)
	a = m.M
	if ak != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, al, 16928195)
	a = m.M
b:
	Fn3958(m, d)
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
	aE = Fn3828(m, c, aD)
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
	aA = Fn3855(m, c, b+32, k, 1)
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
	au = Fn3855(m, c, b+16, i, 0)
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
func Fn3976(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, j, h, i int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	b = Fn4219(m, 20236064)
	a = m.M
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+80))) = 1786
		g = 8
		*(*int32)(unsafe.Add(a, uint32(b+g))) = c
		j = *(*int32)(unsafe.Add(a, uint32(c+g)))
		*(*int32)(unsafe.Add(a, uint32(b+12))) = j
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b+16))) = d
		*(*int64)(unsafe.Add(a, uint32(b+24))) = d
		*(*int64)(unsafe.Add(a, uint32(b+32))) = d
		*(*int64)(unsafe.Add(a, uint32(b+40))) = d
		*(*int64)(unsafe.Add(a, uint32(b+48))) = d
		*(*int64)(unsafe.Add(a, uint32(b+56))) = d
		*(*int64)(unsafe.Add(a, uint32(b+64))) = d
		*(*int64)(unsafe.Add(a, uint32(b+69))) = d
		Fn4214(m, b)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = i
		if i != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	return b
}
func Fn3983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = Fn4234(m, l1+16, C, l2, 0, 16873992, 20235332, g+12)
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
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, H, 16860976)
	a = m.M
	f = G
a:
	u = f
h:
	m.G0 = c + 16
	return u
b:
	Fn4146(m, 16962332, 1435)
	a = m.M
	k = 0
	goto g
i:
	b = Fn4219(m, 20234568)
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
	o = Fn2164(m, d)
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
	I = Fn4701(m, b)
	a = m.M
	r = I ^ o
	s = -2
	if uint32(r) < uint32(s) {
		goto m
	}
	t = s
n:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = t
	J = Fn4216(m, d)
	a = m.M
	if J == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if K != 20217248 {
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
	N = Fn4216(m, e)
	a = m.M
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if O != 20217248 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	if P == 0 {
		goto d
	}
c:
	Fn4214(m, b)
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
	Fn2143(m, b)
	a = m.M
	f = 0
	goto a
m:
	t = r
	goto n
}
func Fn3993(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+16)))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		e = d + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		if e != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return f
}
func Fn3996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, j, h, i int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	b = Fn4219(m, 20235852)
	a = m.M
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+80))) = 1785
		g = 8
		*(*int32)(unsafe.Add(a, uint32(b+g))) = c
		j = *(*int32)(unsafe.Add(a, uint32(c+g)))
		*(*int32)(unsafe.Add(a, uint32(b+12))) = j
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b+16))) = d
		*(*int64)(unsafe.Add(a, uint32(b+24))) = d
		*(*int64)(unsafe.Add(a, uint32(b+32))) = d
		*(*int64)(unsafe.Add(a, uint32(b+40))) = d
		*(*int64)(unsafe.Add(a, uint32(b+48))) = d
		*(*int64)(unsafe.Add(a, uint32(b+56))) = d
		*(*int64)(unsafe.Add(a, uint32(b+64))) = d
		*(*int64)(unsafe.Add(a, uint32(b+69))) = d
		Fn4214(m, b)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = i
		if i != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	return b
}
func Fn3997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, j, h, i int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	b = Fn4219(m, 20236064)
	a = m.M
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+80))) = 1786
		g = 8
		*(*int32)(unsafe.Add(a, uint32(b+g))) = c
		j = *(*int32)(unsafe.Add(a, uint32(c+g)))
		*(*int32)(unsafe.Add(a, uint32(b+12))) = j
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b+16))) = d
		*(*int64)(unsafe.Add(a, uint32(b+24))) = d
		*(*int64)(unsafe.Add(a, uint32(b+32))) = d
		*(*int64)(unsafe.Add(a, uint32(b+40))) = d
		*(*int64)(unsafe.Add(a, uint32(b+48))) = d
		*(*int64)(unsafe.Add(a, uint32(b+56))) = d
		*(*int64)(unsafe.Add(a, uint32(b+64))) = d
		*(*int64)(unsafe.Add(a, uint32(b+69))) = d
		Fn4214(m, b)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = i
		if i != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	return b
}
func Fn3998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, j, h, i int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	b = Fn4219(m, 20236276)
	a = m.M
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+80))) = 1787
		g = 8
		*(*int32)(unsafe.Add(a, uint32(b+g))) = c
		j = *(*int32)(unsafe.Add(a, uint32(c+g)))
		*(*int32)(unsafe.Add(a, uint32(b+12))) = j
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b+16))) = d
		*(*int64)(unsafe.Add(a, uint32(b+24))) = d
		*(*int64)(unsafe.Add(a, uint32(b+32))) = d
		*(*int64)(unsafe.Add(a, uint32(b+40))) = d
		*(*int64)(unsafe.Add(a, uint32(b+48))) = d
		*(*int64)(unsafe.Add(a, uint32(b+56))) = d
		*(*int64)(unsafe.Add(a, uint32(b+64))) = d
		*(*int64)(unsafe.Add(a, uint32(b+69))) = d
		Fn4214(m, b)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = i
		if i != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	return b
}
func Fn4003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, o, p, q, r, s, b, t, u, v, w, x, y, z, A int32
	var B, C, g, h, i, e, f, D, E, F, j, G, H, c, k, l int32
	_, _, _, _ = r, z, C, F
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 20234908 {
		s = m.G0
		b = s - 48
		m.G0 = b
		t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if t == 20234568 {
			v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			if v == 20234908 {
				x = *(*int32)(unsafe.Add(a, uint32(l1+20)))
				if x == 0 {
					A = *(*int32)(unsafe.Add(a, uint32(l1+12)))
					if l0 == A {
						g = *(*int32)(unsafe.Add(a, _consts[0]))
						h = *(*int32)(unsafe.Add(a, uint32(g+136)))
						if h != 0 {
							f = h
						} else {
							i = 0
							e = Fn3961(m)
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
								H = Fn3969(m, l0, j)
								a = m.M
								c = H
							} else {
								G = Fn3971(m, l0)
								a = m.M
								c = G
							}
						} else {
							*(*int32)(unsafe.Add(a, uint32(b))) = l1
							E = *(*int32)(unsafe.Add(a, _consts[14]))
							F = Fn4102(m, E, 16787396, b)
							a = m.M
							c = -1
						}
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
						B = *(*int32)(unsafe.Add(a, _consts[14]))
						C = Fn4102(m, B, 16874032, b+16)
						a = m.M
						c = -1
					}
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
					y = *(*int32)(unsafe.Add(a, _consts[25]))
					z = Fn4102(m, y, 16936166, b+32)
					a = m.M
					c = -1
				}
			} else {
				w = *(*int32)(unsafe.Add(a, _consts[3]))
				Fn4115(m, w, 16951189)
				a = m.M
				c = -1
			}
		} else {
			u = *(*int32)(unsafe.Add(a, _consts[3]))
			Fn4115(m, u, 16951150)
			a = m.M
			c = -1
		}
		m.G0 = b + 48
		if c != 0 {
			k = 0
		} else {
			k = 20199788
		}
		l = k
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[3]))
		r = Fn4102(m, q, 16982215, d)
		a = m.M
		l = p
	}
	m.G0 = d + 16
	return l
}
func Fn4027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn2993(m, h)
	a = m.M
	q = Fn3064(m, h, l3, l4)
	a = m.M
	if -1 < q {
		goto c
	}
	Fn2997(m, c+12)
	a = m.M
	b = 0
d:
	m.G0 = c + 48
	if b == 0 {
		goto a
	}
	e = Fn4109(m, l0)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i != -5524 {
		goto e
	}
	Fn4126(m)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	f = t
b:
	Fn4106(m, l0, f, b)
	a = m.M
	Fn4129(m, l0, e)
	a = m.M
	if l1 == 0 {
		goto g
	}
	j = Fn4109(m, l0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
h:
	Fn1101(m, j, l1)
	a = m.M
	Fn4099(m, l0, j)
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
	Fn2143(m, b)
	a = m.M
a:
	m.G0 = g + 16
	return
c:
	r = Fn3010(m, c+12)
	a = m.M
	b = r
	goto d
e:
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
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
	Fn4099(m, l0, e)
	a = m.M
	f = d
	goto b
}
func Fn4039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, c, i, j, k, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[82])))
	f = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
	}
	h = l0 + 88
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	if c == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	if e == 0 {
	} else {
		k = b + 24
		d = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = e
		if d == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < l {
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = n
				if n != 0 {
				} else {
					Fn2143(m, d)
					a = m.M
				}
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[82]))) = b
	return
}
func Fn4082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.B2i32(l1 == 20151768)
	if b == 0 {
		f = d
	} else {
		if b != 0 {
			i = *(*int64)(unsafe.Add(a, uint32(b+3648)))
			e = i
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[25]))
			Fn4115(m, j, 16955982)
			a = m.M
			e = -1
		}
		f = e
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1772
	*(*int64)(unsafe.Add(a, uint32(h))) = f
	return 0
}
func Fn4135(m *base.Module) int32 {
	a := m.M
	var h, i, j, c, d, k, l, e, n, b, f, g int32
	_ = h
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = 16886895
	d = Fn12684(m, c)
	a = m.M
	if -1 < d {
		e = 0
		n = Fn3049(m, c, d, 1, e, e)
		a = m.M
		b = n
	} else {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, l, 16901505)
		a = m.M
		b = k
	}
	if b == 0 {
	} else {
		Fn4106(m, j, i, b)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, x, i, y, l, e, z, f, n, o, g, A, h, p, q int32
	var c, r, B, s, C, D, E, d, t, u, b, F, v, w int32
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	x = m.G0
	i = x - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l1
	y = *(*int32)(unsafe.Add(a, _consts[83]))
	l = Fn587(m, l0, y)
	a = m.M
	if l < j {
		b = j
	} else {
		if l != 0 {
			if l1 != 0 {
				c = Fn1775(m)
				a = m.M
				if c == 0 {
					b = j
				} else {
					if l2 != 0 {
						r = l2
					} else {
						r = 20199788
					}
					B = Fn1869(m, c, 16923720, r)
					a = m.M
					if B < 0 {
						d = 0
					} else {
						if l3 != 0 {
							s = l3
						} else {
							s = 20199788
						}
						C = Fn1869(m, c, 16900527, s)
						a = m.M
						if C < 0 {
							d = 0
						} else {
							D = Fn1869(m, c, 16892534, 20199788)
							a = m.M
							if D < 0 {
								d = 0
							} else {
								E = Fn854(m, l0, i+12, 1, c)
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
							Fn2143(m, c)
							a = m.M
							b = d
						}
					}
				}
			} else {
				g = 0
				A = *(*int32)(unsafe.Add(a, _consts[3]))
				h = Fn3051(m, 16792425)
				a = m.M
				if h == g {
					b = g
				} else {
					Fn4106(m, k, A, h)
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
							Fn2143(m, h)
							a = m.M
							b = g
						}
					}
				}
			}
		} else {
			e = 0
			z = *(*int32)(unsafe.Add(a, _consts[3]))
			f = Fn3051(m, 16864204)
			a = m.M
			if f == e {
				b = e
			} else {
				Fn4106(m, k, z, f)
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
						Fn2143(m, f)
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
		Fn4106(m, k, F, b)
		a = m.M
		v = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = w
			if w != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, z, i, A, n, e, B, f, o, p, g, C, h, q int32
	var r, c, s, D, t, E, u, F, G, d, v, w, b, H, x, y int32
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, _consts[83]))
	z = m.G0
	i = z - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	A = *(*int32)(unsafe.Add(a, _consts[83]))
	n = Fn587(m, l, A)
	a = m.M
	if n < j {
		b = j
	} else {
		if n != 0 {
			if l0 != 0 {
				c = Fn1775(m)
				a = m.M
				if c == 0 {
					b = j
				} else {
					if l1 != 0 {
						s = l1
					} else {
						s = 20199788
					}
					D = Fn1869(m, c, 16923720, s)
					a = m.M
					if D < 0 {
						d = 0
					} else {
						if l2 != 0 {
							t = l2
						} else {
							t = 20199788
						}
						E = Fn1869(m, c, 16900527, t)
						a = m.M
						if E < 0 {
							d = 0
						} else {
							if l3 != 0 {
								u = l3
							} else {
								u = 20199788
							}
							F = Fn1869(m, c, 16892534, u)
							a = m.M
							if F < 0 {
								d = 0
							} else {
								G = Fn854(m, l, i+12, 1, c)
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
							Fn2143(m, c)
							a = m.M
							b = d
						}
					}
				}
			} else {
				g = 0
				C = *(*int32)(unsafe.Add(a, _consts[3]))
				h = Fn3051(m, 16792425)
				a = m.M
				if h == g {
					b = g
				} else {
					Fn4106(m, k, C, h)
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
							Fn2143(m, h)
							a = m.M
							b = g
						}
					}
				}
			}
		} else {
			e = 0
			B = *(*int32)(unsafe.Add(a, _consts[3]))
			f = Fn3051(m, 16864204)
			a = m.M
			if f == e {
				b = e
			} else {
				Fn4106(m, k, B, f)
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
						Fn2143(m, f)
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
		Fn4106(m, k, H, b)
		a = m.M
		x = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = y
			if y != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, y, i, z, n, e, A, f, o, p, g, B, h, q int32
	var r, c, s, C, t, D, E, F, d, u, v, b, G, w, x int32
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, _consts[83]))
	y = m.G0
	i = y - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	z = *(*int32)(unsafe.Add(a, _consts[83]))
	n = Fn587(m, l, z)
	a = m.M
	if n < j {
		b = j
	} else {
		if n != 0 {
			if l0 != 0 {
				c = Fn1775(m)
				a = m.M
				if c == 0 {
					b = j
				} else {
					if l1 != 0 {
						s = l1
					} else {
						s = 20199788
					}
					C = Fn1869(m, c, 16923720, s)
					a = m.M
					if C < 0 {
						d = 0
					} else {
						if l2 != 0 {
							t = l2
						} else {
							t = 20199788
						}
						D = Fn1869(m, c, 16900527, t)
						a = m.M
						if D < 0 {
							d = 0
						} else {
							E = Fn1869(m, c, 16892534, 20199788)
							a = m.M
							if E < 0 {
								d = 0
							} else {
								F = Fn854(m, l, i+12, 1, c)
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
							Fn2143(m, c)
							a = m.M
							b = d
						}
					}
				}
			} else {
				g = 0
				B = *(*int32)(unsafe.Add(a, _consts[3]))
				h = Fn3051(m, 16792425)
				a = m.M
				if h == g {
					b = g
				} else {
					Fn4106(m, k, B, h)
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
							Fn2143(m, h)
							a = m.M
							b = g
						}
					}
				}
			}
		} else {
			e = 0
			A = *(*int32)(unsafe.Add(a, _consts[3]))
			f = Fn3051(m, 16864204)
			a = m.M
			if f == e {
				b = e
			} else {
				Fn4106(m, k, A, f)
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
						Fn2143(m, f)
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
		Fn4106(m, k, G, b)
		a = m.M
		w = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = x
			if x != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4174(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn4174(m, w, r)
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
func Fn4184(m *base.Module, l0 int32, l1 int32) int32 {
	v := m.M
	var d, u, e, a, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, b, t, c int32
	d = 2147483647
	if l0 < 0 {
		c = d
		goto c
	}
	if 254 < uint32(l0) {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(v, uint32(l0)+uint32(_consts[84]))))
	if l0 != u {
		c = d
		goto c
	}
d:
	switch l0 {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		e = 0
		goto e
	case 1, 10, 36, 95, 98, 105, 157, 158, 166, 167, 168, 198, 199, 202, 203, 204, 208, 209, 233, 235, 248:
		goto f
	case 2, 3, 5, 6, 8, 13, 22, 28, 42, 52, 54, 55, 66, 68, 72, 73, 107, 109, 113, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 205, 206, 207, 234, 236, 247:
		goto g
	case 4, 7, 35, 151, 152, 153, 251:
		goto h
	case 9, 11, 12, 14, 15, 16, 18, 21, 23, 24, 27, 29, 30, 33, 37, 38, 39, 40, 51, 56, 59, 69, 70, 71, 79, 89, 90, 94, 99, 100, 101, 102, 110, 111, 112, 114, 115, 117, 118, 119, 179, 180, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 210, 211, 212, 213, 214, 215, 216, 217, 218, 240, 241, 242, 243, 245, 246, 258, 259, 266:
		goto i
	case 41:
		goto j
	case 43:
		goto k
	case 44, 46, 47, 48, 49, 57, 103, 116:
		goto l
	case 45:
		goto m
	case 50:
		goto n
	case 53:
		goto o
	case 64:
		goto p
	case 65:
		goto q
	case 77:
		goto r
	case 78:
		goto s
	case 97:
		goto t
	case 104:
		goto u
	case 106:
		goto v
	case 108:
		goto w
	default:
	case 144:
		goto x
	case 145:
		goto y
	case 146:
		goto z
	case 147:
		goto A
	case 148:
		goto B
	case 149:
		goto C
	case 150:
		goto D
	case 154:
		goto E
	case 155:
		goto F
	case 156:
		goto G
	case 159:
		goto H
	case 160:
		goto I
	case 161:
		goto J
	case 162:
		goto K
	case 163:
		goto L
	case 164:
		goto M
	case 165:
		goto N
	case 249:
		goto O
	case 250:
		goto P
	}
	e = -1
e:
	a = e
a:
	switch l0 {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		s = 0
		goto Q
	case 1, 2, 3, 4, 10, 12, 13, 14, 19, 20, 21, 31, 32, 33, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 69, 72, 73, 80, 81, 82, 83, 84, 85, 87, 89, 90, 92, 93, 98, 107, 112, 119, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 147, 148, 149, 150, 151, 153, 155, 157, 158, 159, 160, 161, 162, 163, 166, 167, 168, 169, 170, 171, 172, 173, 191, 192, 198, 210, 211, 212, 213, 214, 215, 235, 245, 246, 249, 250, 251, 258, 259, 261, 264, 265:
		goto R
	case 5, 6, 15, 16, 23, 24, 30, 70, 71, 86, 88, 94, 174, 179, 180, 187, 188, 189, 199, 203, 218, 233, 263:
		goto S
	case 7, 22, 68, 105, 175, 176, 177, 178, 202, 204, 236:
		goto T
	case 41:
		goto U
	case 57:
		goto V
	case 64:
		goto W
	case 65, 77, 78, 97, 104, 106, 108, 116, 118, 216, 217:
		goto X
	case 79:
		goto Y
	case 91:
		goto Z
	case 95:
		goto aa
	case 117:
		goto ab
	default:
	case 183:
		goto ac
	case 184:
		goto ad
	case 186:
		goto ae
	case 190:
		goto af
	case 194:
		goto ag
	case 195:
		goto ah
	case 196:
		goto ai
	case 197:
		goto aj
	case 248:
		goto ak
	}
	s = -1
Q:
	b = s
b:
	if a|b < 0 {
		goto al
	}
	t = b - a
am:
	c = t
c:
	return c
j:
	a = 5
	goto a
w:
	a = l1 + 1
	goto a
v:
	a = l1 + 1
	goto a
u:
	a = l1 + 1
	goto a
t:
	a = l1 + 2
	goto a
s:
	a = l1 + 1
	goto a
r:
	a = l1 + 1
	goto a
P:
	a = l1 + 3
	goto a
O:
	a = l1 + 2
	goto a
q:
	a = l1 + 1
	goto a
p:
	a = l1 + 4
	goto a
N:
	a = l1 + 2
	goto a
M:
	a = l1 + 2
	goto a
L:
	a = l1 + 2
	goto a
K:
	a = l1 + 2
	goto a
J:
	a = l1 + 2
	goto a
I:
	a = l1 + 2
	goto a
H:
	a = l1 + 2
	goto a
G:
	a = l1 + 3
	goto a
F:
	a = l1 + 3
	goto a
E:
	a = l1 + 3
	goto a
o:
	a = l1 + 3
	goto a
i:
	a = 1
	goto a
h:
	a = 4
	goto a
D:
	a = l1 + 2
	goto a
C:
	a = l1 + 2
	goto a
B:
	a = l1 + 2
	goto a
A:
	a = l1 + 2
	goto a
z:
	a = l1 + 2
	goto a
y:
	a = l1 + 2
	goto a
x:
	a = l1 + 2
	goto a
n:
	a = l1 + 2
	goto a
m:
	a = l1 << 1
	goto a
l:
	a = l1
	goto a
k:
	a = l1&1 | 2
	goto a
f:
	a = 3
	goto a
g:
	a = 2
	goto a
U:
	b = 6
	goto b
ab:
	b = l1&255 + l1>>8 + 1
	goto b
aa:
	r = 1
	b = l1&r + r
	goto b
aj:
	q = 1
	b = l1&q + q
	goto b
ai:
	p = 1
	b = l1&p + p
	goto b
Z:
	o = 1
	b = l1&o + o
	goto b
ah:
	n = 1
	b = l1&n + n
	goto b
ag:
	l = 1
	b = l1&l + l
	goto b
af:
	k = 1
	b = l1&k + k
	goto b
ae:
	j = 1
	b = l1&j + j
	goto b
ad:
	i = 1
	b = l1&i + i
	goto b
ac:
	h = 1
	b = l1&h + h
	goto b
Y:
	g = 1
	b = l1&g + g
	goto b
ak:
	f = 1
	b = l1&f + f
	goto b
X:
	b = l1
	goto b
W:
	b = l1 + 3
	goto b
V:
	b = l1 + 1
	goto b
T:
	b = 3
	goto b
S:
	b = 2
	goto b
R:
	b = 1
	goto b
al:
	t = 2147483647
	goto am
}
func Fn4186(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, e, c, q, f, r, s, b, t, g, h, i, u, v, j int32
	var d, k, l int32
	var n int64
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + 88
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = q & -2
	r = *(*int32)(unsafe.Add(a, uint32(f+40)))
	s = *(*int32)(unsafe.Add(a, uint32(f+48)))
	b = Fn4221(m, 20185276, r+s)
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
		Fn2143(m, c)
		a = m.M
		return b
	}
a:
	return b
d:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2143(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = b
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
	goto a
}
func Fn4191(m *base.Module, l0 int32) {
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
func Fn4194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, g, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if f&64 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+164)))
	if c == 0 {
		goto b
	}
	g = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if g == 0 {
		goto a
	}
b:
	d = l0 + -4
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e&2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + -4
a:
	return 0
}
func Fn4215(m *base.Module, l0 int32) {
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
		l = *(*int32)(unsafe.Add(a, _consts[17]))
		h = l + 3824
		n = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = n + -1
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o & 1
	}
	return
}
func Fn4224(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if e&64 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+164)))
	if c == 0 {
		goto b
	}
	f = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if f == 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+-8)))
	if g != 0 {
		d = 1
		goto c
	}
a:
	d = 0
c:
	return d
}
func Fn4225(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, d, h, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if f&64 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+164)))
	if c == 0 {
		goto b
	}
	g = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if g == 0 {
		goto a
	}
b:
	d = 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-4))))
	if h&d != 0 {
		e = d
		goto c
	}
a:
	e = 0
c:
	return e
}
func Fn4242(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, l, f, c, n, o, p, d, q, b, r, s, g, t int32
	var u, v, w, e, x, y, h int32
	_, _ = k, p
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&32 == 0 {
		k = 0
		l = m.G0
		f = 16
		c = l - f
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c))) = 16962332
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1642
		n = *(*int32)(unsafe.Add(a, _consts[0]))
		o = *(*int32)(unsafe.Add(a, _consts[2]))
		p = Fn4107(m, n, o, 16881121, c)
		a = m.M
		m.G0 = c + f
		return 0
	}
	d = 1
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	if s != 0 {
		e = d
		goto a
	}
b:
	g = 0
	t = Fn1784(m, l0, b+12, b+8, b+4, g)
	a = m.M
	if t == g {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&16 != 0 {
		goto b
	}
	e = 0
a:
	m.G0 = b + 16
	if e != 0 {
		h = d
		goto c
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, y, 16840439)
	a = m.M
	h = x
c:
	return h
}
func Fn4249(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, d, f, g, h, i, c int32
	_ = i
	e = m.G0
	a = e - 16
	m.G0 = a
	d = 1
	if l1 == 0 {
		c = d
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l1+8)))
		if f == 0 {
			c = d
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = l0
			g = 0
			h = *(*int32)(unsafe.Add(b, _consts[3]))
			i = Fn4102(m, h, 16806973, a)
			b = m.M
			c = g
		}
	}
	m.G0 = a + 16
	return c
}
func Fn4281(m *base.Module, l0 int32) int32 {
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
		Fn4106(m, l0, b, 0)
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
				Fn2143(m, b)
				a = m.M
				c = e
			}
		}
	}
	return c
}
func Fn4297(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, d, w, h, i, x, y, z, j, A, B, k, b, l int32
	var n, C, D, o, p, e, q, E, r, F, s, G, H, t, I, J int32
	var u, v int32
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
		z = *(*int32)(unsafe.Add(a, _consts[17]))
		j = z + 3824
		A = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = A + -1
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = B & 1
	}
	k = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	C = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+76))) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(D+84)))
	p = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		q = -4
		E = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		r = E & q
		*(*int32)(unsafe.Add(a, uint32(r))) = e
		F = 0
		*(*int32)(unsafe.Add(a, uint32(p))) = F
		s = e + 4
		G = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = G&3 | r
		H = *(*int32)(unsafe.Add(a, _consts[17]))
		t = H + 3824
		I = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = I + -1
	}
	J = *(*int32)(unsafe.Add(a, _consts[17]))
	u = J + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2374(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	return
}
func Fn4310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, h, i, e, c, f, g, a int32
	b = 20200580
	h = *(*int32)(unsafe.Add(d, uint32(l0+4)))
	if h != 20236656 {
		a = b
	} else {
		if uint32(l2+-4) < 4294967294 {
			a = b
		} else {
			i = *(*int32)(unsafe.Add(d, uint32(l1+4)))
			if i != 20236656 {
				a = b
			} else {
				e = 0
				c = Fn4294(m, l0, l1)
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
						g = 20151768
					} else {
						g = 20151784
					}
					a = g
				}
			}
		}
	}
	return a
}
func Fn4313(m *base.Module, l0 int32) {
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
		r = *(*int32)(unsafe.Add(a, _consts[17]))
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
					Fn2143(m, b)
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
func Fn4314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4323(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, Y, 16925457)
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
	G = Fn2164(m, E)
	a = m.M
	if G == -1 {
		d = F
		goto a
	}
	g = 0
	H = l0 + 8
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	c = Fn4283(m, am, g, G, E, ak, j+12)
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
	Fn2143(m, c)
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
	Z = Fn4244(m, 16797689, h, s, s)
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
	k = Fn4219(m, 20236656)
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
	Fn2143(m, c)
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
	Fn4214(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	ao = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + base.B2i32(ap != R)
	d = k
	goto a
}
func Fn4388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+3856)))
	b = Fn2165(m, e, 16895759)
	a = m.M
	if b != 0 {
		f = Fn2165(m, b, l1)
		a = m.M
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
		return f
	}
	return 0
}
func Fn4412(m *base.Module, l0 int32) {
	a := m.M
	var h, i, n, b, o, p, d, q, j, e, k, r, c, s, t, f int32
	var u, l, g int32
	h = 16900430
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[85])))
	n = m.G0
	b = n - 16
	m.G0 = b
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = h
		Fn5014(m, 17055462, b)
		a = m.M
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+3840)))
	p = Fn1869(m, o, h, 20199788)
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
		Fn4119(m, 16900393, d, d)
		a = m.M
		m.G0 = e + j
	}
	k = 16846069
	r = m.G0
	c = r - 16
	m.G0 = c
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		Fn5014(m, 17055462, c)
		a = m.M
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+3840)))
	t = Fn1869(m, s, k, 20199788)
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
		Fn4119(m, 16845913, f, f)
		a = m.M
		m.G0 = g + l
	}
	Fn4411(m, l0)
	a = m.M
	return
}
func Fn4415(m *base.Module, l0 int32) {
	a := m.M
	var h, i, n, b, o, p, d, q, j, e, k, r, c, s, t, f int32
	var u, l, g int32
	h = 16929938
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[85])))
	n = m.G0
	b = n - 16
	m.G0 = b
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = h
		Fn5014(m, 17055462, b)
		a = m.M
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+3840)))
	p = Fn1869(m, o, h, 20199788)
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
		Fn4119(m, 16929901, d, d)
		a = m.M
		m.G0 = e + j
	}
	k = 16838915
	r = m.G0
	c = r - 16
	m.G0 = c
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		Fn5014(m, 17055462, c)
		a = m.M
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+3840)))
	t = Fn1869(m, s, k, 20199788)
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
		Fn4119(m, 16838878, f, f)
		a = m.M
		m.G0 = g + l
	}
	return
}
func Fn4439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, d, e, k, l, n, f, o, w, p, g, h, q, x, y int32
	var z, r, s, i, A, t, B, u, b, C, v int32
	_ = y
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 20199196 {
		goto c
	}
	j = 20199196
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
	C = Fn1647(m, b)
	a = m.M
	v = C
i:
	return v
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20199196 {
		goto e
	}
	x = Fn2626(m, q, 20199196)
	a = m.M
	if x != 0 {
		goto e
	}
	y = Fn4135(m)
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
	s = Fn2102(m, l1)
	a = m.M
	if s != -1 {
		b = s
		goto a
	}
	i = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn4447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = Fn3092(m, l1, 16899167, 0)
	a = m.M
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
		}
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 17281752
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		return d
	}
	return -1
}
func Fn4459(m *base.Module, l0 int32) {
	a := m.M
	var g, c, b, d, e, h, i, f, j, k int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g < 1 {
	} else {
		c = 0
		b = c
		d = c
		for {
			e = 4
			h = *(*int32)(unsafe.Add(a, uint32(l0+e)))
			i = *(*int32)(unsafe.Add(a, uint32(h+b)))
			Fn2360(m, i)
			a = m.M
			f = d + 1
			j = *(*int32)(unsafe.Add(a, uint32(l0)))
			if f < j {
				b = b + e
				d = f
				continue
			}
			break
			break
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn2360(m, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn4464(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16953999
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16789779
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
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17004615
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16789779
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	e = Fn2365(m, q)
	a = m.M
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16953999
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16789779
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	h = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	c = Fn2359(m, r, b<<2+h)
	a = m.M
	if c == 0 {
		Fn2360(m, e)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16953999
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16789779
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
func Fn4480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, r, e, d, o, B, i, C, D, E, F, G, s, H, I, J int32
	var j, f, K, k, b, l, p, t, g, L, u, v, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, w, c, n, q, x, h, aa int32
	var y, z, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = A, O, P, Q, R, S, T, U, V, W, X, Y, ac, ad, ae, af
	_, _, _, _, _ = ag, ah, ai, aj, ak
	A = 0
	r = *(*int32)(unsafe.Add(a, _consts[86]))
	e = *(*int32)(unsafe.Add(a, _consts[87]))
	if l0 != 0 {
		goto i
	}
	d = e
j:
	o = 0
	B = *(*int32)(unsafe.Add(a, _consts[88]))
	if B != 0 {
		goto c
	}
	i = Fn12452(m, 16979053)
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
	F = Fn12452(m, 16980414)
	a = m.M
	if F != 0 {
		j = o
		goto d
	}
	G = Fn12452(m, 16980423)
	a = m.M
	if G == 0 {
		goto m
	}
	f = 1
g:
	K = m.G0
	k = K - 16
	m.G0 = k
	b = 17284592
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
	Y = Fn12645(m, 17058302, 38, 1, r)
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
	s = Fn12452(m, 16987125)
	a = m.M
	if s == 0 {
		goto q
	}
	H = Fn12678(m, s, 16962782)
	a = m.M
	if H == 0 {
		j = o
		goto d
	}
q:
	I = Fn12624(m, d)
	a = m.M
	J = Fn12412(m, I)
	a = m.M
	j = J
	goto d
h:
	X = Fn12636(m, base.I32_extend8_s(l), d)
	a = m.M
	b = b + 1
	goto a
o:
	if f == 0 {
		goto r
	}
	W = Fn12645(m, 16893702, 4, 1, d)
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
	N = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[89])))
	O = Fn12637(m, N, d)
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
	U = Fn12636(m, 35, d)
	a = m.M
	V = Fn12636(m, p, d)
	a = m.M
	b = g
	goto a
u:
	T = Fn12645(m, 16971001, 22, 1, d)
	a = m.M
	b = g
	goto a
t:
	S = Fn12636(m, 58, d)
	a = m.M
	b = g
	goto a
v:
	if f == 0 {
		goto w
	}
	P = Fn12645(m, 16893658, 7, 1, d)
	a = m.M
w:
	if l1 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	Q = Fn12633(m, d, 16838758, k)
	a = m.M
x:
	if f == 0 {
		b = g
		goto a
	}
	R = Fn12645(m, 16893702, 4, 1, d)
	a = m.M
	b = g
	goto a
p:
	Z = m.G0
	w = Z - 16
	m.G0 = w
	c = 17284704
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
	ak = Fn12636(m, base.I32_extend8_s(n), e)
	a = m.M
	c = c + 1
	goto b
z:
	if f == 0 {
		goto B
	}
	aj = Fn12645(m, 16893702, 4, 1, e)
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
	ab = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[89])))
	ac = Fn12637(m, ab, e)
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
	ah = Fn12636(m, 35, e)
	a = m.M
	ai = Fn12636(m, q, e)
	a = m.M
	c = h
	goto b
E:
	ag = Fn12645(m, 16971001, 22, 1, e)
	a = m.M
	c = h
	goto b
D:
	af = Fn12636(m, 58, e)
	a = m.M
	c = h
	goto b
F:
	if f == 0 {
		goto G
	}
	ad = Fn12645(m, 16893658, 7, 1, e)
	a = m.M
G:
	if f == 0 {
		c = h
		goto b
	}
	ae = Fn12645(m, 16893702, 4, 1, e)
	a = m.M
	c = h
	goto b
}
func Fn4490(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, d, c, l, e, f, g, n, h, o, i, p, j, q, r int32
	_ = r
	k = m.G0
	b = k - 16
	m.G0 = b
	d = b + 12
	c = Fn3051(m, l1)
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
	o = *(*int32)(unsafe.Add(a, _consts[0]))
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
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	r = Fn4102(m, q, 16860318, b)
	a = m.M
a:
	m.G0 = b + 16
	return
c:
	l = Fn1798(m, l0, c, d)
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
	Fn2143(m, c)
	a = m.M
b:
	g = l
	goto d
}
func Fn4495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if d != 0 {
		c = 2
	} else {
		c = 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b & 256
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b & 2048
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b & 1024
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b & 65536
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b & 32768
	*(*int32)(unsafe.Add(a, uint32(l0))) = b & 32
	return 0
}
func Fn4515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, b, i, j, k, c, l, d, n, e, o, p, q, r int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn1652(m, g, b+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, k, 16902024)
		a = m.M
	}
	m.G0 = b + 16
	c = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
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
			r = Fn858(m, q, l1, l2, l3)
			a = m.M
			return r
		}
		return 20238104
	}
	return 0
}
func Fn4559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, i, j, k, l, n, o, p, q, e, r, s, t, u int32
	var v, c, w, f, g int32
	_, _ = n, u
	d = 20289444
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[91]))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&16 != 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = *(*int32)(unsafe.Add(a, uint32(p+8)))
		e = *(*int32)(unsafe.Add(a, uint32(q+3840)))
		if e != 0 {
			s = Fn1798(m, e, d, b+28)
			a = m.M
			if s != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
				t = *(*int32)(unsafe.Add(a, _consts[25]))
				u = Fn4102(m, t, 16971401, b+16)
				a = m.M
			}
			v = *(*int32)(unsafe.Add(a, uint32(b)+28))
			c = v
		} else {
			r = *(*int32)(unsafe.Add(a, _consts[25]))
			Fn4115(m, r, 16924017)
			a = m.M
			c = o
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[3]))
		n = Fn4102(m, l, 17051167, b)
		a = m.M
		c = k
	}
	m.G0 = b + 32
	if c != 0 {
		w = Fn861(m, c, l1)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
		return w
	}
	return 0
}
func Fn4595(m *base.Module, l0 int32) int32 {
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
	Fn4673(m, l0, 1904, l0)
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
func Fn4596(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = Fn12323(m, 20131424, b)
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
func Fn4601(m *base.Module, l0 int32) {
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
	i = Fn4672(m, l0, b+15, d, -1, 0, d)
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
func Fn4605(m *base.Module, l0 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, e, p, d, f, q int32
	var g, r int64
	_, _ = l, q
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[92]))
	if i != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[92])) = 1
		j = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
		if j != 0 {
		} else {
			k = 1
			*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(k)
		}
		c = 20245360
		l = Fn12476(m, c)
		a = m.M
		n = Fn12477(m, c, 20131424)
		a = m.M
		if n != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[94])) = c
		}
	}
	o = Fn12487(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	g = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	m.G0 = b + 16
	r = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	if g != r {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		if d != 0 {
			f = d
		} else {
			f = 1
		}
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
		if d == 0 {
		} else {
			q = Fn4594(m, l0, -1, 1)
			a = m.M
		}
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = g
		return
	}
	e = l0 + 16
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	return
}
func Fn4610(m *base.Module, l0 int32) {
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
	Fn4673(m, l0, 1904, l0)
	a = m.M
d:
	return
a:
	g = *(*int32)(unsafe.Add(a, _consts[86]))
	h = Fn12624(m, g)
	a = m.M
	Fn4722(m, h, 1, 16897054, 16955051, -1)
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
func Fn4618(m *base.Module, l0 int32) int32 {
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
	c = Fn4617(m, 4, a+12)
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
		Fn2364(m, e)
		b = m.M
	}
	m.G0 = a + 48
	return d
}
func Fn4630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, c, d, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if e < 3 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1+28)))
		if b == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			if f == 1 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(b+12)))
				c = m.T0[g].(func(*base.Module, int32, int32) int32)(m, b, l0)
				a = m.M
				if c == 0 {
				} else {
					d = c + 12
					h = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d))) = h & 2147483647
				}
			}
		}
	}
	return
}
func Fn4637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, j, f, k, l, g, n, h, c, o, p, d, i int32
	if l0 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l1+28)))
		e = *(*int32)(unsafe.Add(a, uint32(b+8)))
		if e < 2147483646 {
			f = 20199788
			k = *(*int32)(unsafe.Add(a, uint32(b+4)))
			l = *(*int32)(unsafe.Add(a, uint32(k+84)))
			if l&33554432 == 0 {
				Fn4146(m, 16961758, 569)
				a = m.M
				d = -1
			} else {
				g = *(*int32)(unsafe.Add(a, _consts[95]))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, _consts[95])) = g + 1
				}
				n = *(*int32)(unsafe.Add(a, uint32(b+16)))
				h = b + 8
				c = *(*int32)(unsafe.Add(a, uint32(h)))
				if n <= c {
					p = Fn1565(m, b, f)
					a = m.M
					d = p
				} else {
					*(*int32)(unsafe.Add(a, uint32(h))) = c + 1
					o = *(*int32)(unsafe.Add(a, uint32(b+12)))
					*(*int32)(unsafe.Add(a, uint32(o+c<<2))) = f
					d = 0
				}
			}
			if -1 < d {
				i = e
			} else {
				i = -1
			}
			return i
		}
		j = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, j, 17033768)
		a = m.M
		return -1
	}
	return 0
}
func Fn4662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 5770
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = a + 132
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 143
	f = Fn12716(m, a, l2, j)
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
func Fn4679(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i int32
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	if d != 0 {
	} else {
		e = 0
		b = *(*int32)(unsafe.Add(a, _consts[97]))
		if b == e {
		} else {
			Fn2360(m, b)
			a = m.M
			f = 0
			*(*int32)(unsafe.Add(a, _consts[97])) = f
		}
	}
	g = *(*int32)(unsafe.Add(a, _consts[98]))
	if g != 0 {
	} else {
		h = 0
		c = *(*int32)(unsafe.Add(a, _consts[99]))
		if c == h {
		} else {
			Fn2360(m, c)
			a = m.M
			i = 0
			*(*int32)(unsafe.Add(a, _consts[99])) = i
		}
	}
	return
}
func Fn4691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, c, f, i, b, j, k, l, g, n, o, p, d int32
	var q int64
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, _consts[100])) = e
	f = c + 12
	i = m.G0
	b = i - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	Fn12664(m, b, 0)
	a = m.M
	q = Fn12666(m, b, 10, 1, 2147483648)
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
		p = *(*int32)(unsafe.Add(a, _consts[100]))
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
func Fn4696(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
	} else {
		b = d
		for {
			e = *(*int32)(unsafe.Add(a, uint32(b+8)))
			Fn2364(m, b)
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
			Fn2143(m, c)
			a = m.M
		}
	}
	Fn2364(m, l0)
	a = m.M
	return
}
func Fn4712(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, u, e, k, A, B, l, v, n, o, C, w, D, x, b, p int32
	var E, f, c, F, G, q, g, r, s, t, h, y, i, j, z int32
	if l0 != 0 {
		goto c
	}
	d = 16987811
	Fn12407(m)
	a = m.M
	u = Fn12677(m, d, 61)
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
	c = Fn12549(m, f, f)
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[101]))))
	if A != 0 {
		b = e
		goto a
	}
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[102]))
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
	C = Fn12686(m, d, n, k)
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
	s = 16970126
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
func Fn4739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, n, o, p, g, c, h, q, b, i, j, r, s, f, t, k int32
	var l, u, v, w, x, d int32
	e = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if -1 < n {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = o
c:
	if -1 < c {
		h = c
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 8
	h = -1
e:
	q = m.G0
	b = q - 32
	m.G0 = b
	i = Fn12345(m, h, b+8)
	a = m.M
	if i != 0 {
		f = i
		goto b
	}
	j = 59
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 2 {
		f = j
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if s&36 != 0 {
		f = j
		goto b
	}
	k = 1
f:
	m.G0 = b + 32
	if k != 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto g
	}
	Fn4733(m, 16906430, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return d
d:
	p = Fn12613(m, l0)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if p == 0 {
		c = g
		goto c
	}
	Fn12614(m, l0)
	a = m.M
	c = g
	goto c
b:
	t = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = f
	k = t
	goto f
h:
	if l1 == 0 {
		d = e
		goto a
	}
	w = Fn3168(m, l1, 16999356)
	a = m.M
	if w == 0 {
		d = e
		goto a
	}
	x = Fn3168(m, l1, 16996610)
	a = m.M
	d = base.B2i32(x == 0)
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[104])))
	if v != 0 {
		goto h
	}
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(l+8)))
	goto i
}
func Fn4763(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, b, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if d == 0 {
	} else {
	}
	c = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e & -17
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = b
	*(*int32)(unsafe.Add(a, _consts[17])) = b
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4266(m, f, l0, b)
	a = m.M
	return
}
func Fn4781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, d, h, i, j, e, k, l, f, c, n, o, p int32
	_ = k
	b = Fn4779(m, l0, l1)
	a = m.M
	if b == 0 {
	} else {
		g = m.G0
		d = g - 16
		m.G0 = d
		h = *(*int32)(unsafe.Add(a, _consts[92]))
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[92])) = 1
			i = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
			if i != 0 {
			} else {
				j = 1
				*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(j)
			}
			e = 20245360
			k = Fn12476(m, e)
			a = m.M
			l = Fn12477(m, e, 20131424)
			a = m.M
			if l != 0 {
			} else {
				*(*int32)(unsafe.Add(a, _consts[94])) = e
			}
		}
		f = Fn12487(m)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
		m.G0 = d + 16
		c = b + 16
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = n | 2
		*(*int32)(unsafe.Add(a, uint32(b+108))) = f
		o = *(*int32)(unsafe.Add(a, _consts[105]))
		if o != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[105])) = b
			p = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = p | 8
		}
	}
	return b
}
func Fn4786(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, h, d, i, j, k, e, l, n, g, c, o, p, q int32
	_ = l
	f = 0
	b = Fn4779(m, l0, f)
	a = m.M
	if b == f {
	} else {
		h = m.G0
		d = h - 16
		m.G0 = d
		i = *(*int32)(unsafe.Add(a, _consts[92]))
		if i != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[92])) = 1
			j = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
			if j != 0 {
			} else {
				k = 1
				*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(k)
			}
			e = 20245360
			l = Fn12476(m, e)
			a = m.M
			n = Fn12477(m, e, 20131424)
			a = m.M
			if n != 0 {
			} else {
				*(*int32)(unsafe.Add(a, _consts[94])) = e
			}
		}
		g = Fn12487(m)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
		m.G0 = d + 16
		c = b + 16
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o | 2
		*(*int32)(unsafe.Add(a, uint32(b+108))) = g
		p = *(*int32)(unsafe.Add(a, _consts[105]))
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[105])) = b
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = q | 8
		}
	}
	return b
}
func Fn4794(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = l0 + 780
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l0 != d+114856 {
		goto b
	}
	base.MemoryCopy(m, l0, int32(17485152), int32(840))
	*(*int32)(unsafe.Add(a, uint32(d+3700))) = l0
	return
a:
	return
b:
	Fn2360(m, l0)
	a = m.M
	goto a
}
func Fn4856(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, j, k, e, f, l, n, o, g, p, t, q, h, i, u int32
	var r, v, s, b int32
	c = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if j&268435456 != 0 {
		b = c
		goto a
	}
	if d == 20153280 {
		b = c
		goto a
	}
	if j&134217728 != 0 {
		b = c
		goto a
	}
	k = 20153280
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto d
	}
	f = d
e:
	if f != k {
		goto f
	}
	i = 1
c:
	if i != 0 {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(u+80)))
	if r != 0 {
		goto g
	}
	s = 0
h:
	b = base.B2i32(s != 0)
a:
	return b
b:
	i = h
	goto c
d:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if o < 1 {
		h = n
		goto b
	}
	g = e + 16
	p = o
i:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t == k {
		goto j
	}
	q = p + -1
	if q == 0 {
		h = n
		goto b
	}
	g = g + 4
	p = q
	goto i
k:
	h = 0
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if l != 0 {
		f = l
		goto e
	}
	goto k
j:
	i = 1
	goto c
g:
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	s = base.B2i32(v != 0)
	goto h
}
func Fn4860(m *base.Module, l0 int64, l1 int64) int64 {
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
func Fn4874(m *base.Module, l0 int64) float64 {
	f := m.M
	var g, b int32
	var c, d int64
	var e, a float64
	g = m.G0
	b = g - 16
	c = 1000000000
	d = base.I64_div_s(l0, c)
	if l0-d*c != 0 {
		e = base.F64_convert_i64_s(l0)
		*(*float64)(unsafe.Add(f, uint32(b)+8)) = e
		a = base.F64_div(e, float64(1e+09))
	} else {
		a = base.F64_convert_i64_s(d)
	}
	*(*float64)(unsafe.Add(f, uint32(b)+8)) = a
	return a
}
func Fn4894(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, i, d, j, k, e int32
	var l int64
	_ = k
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l0
	l = *(*int64)(unsafe.Add(a, uint32(b+8)))
	g = Fn12518(m, l, l1)
	a = m.M
	if -1 < g {
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 20133174
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 0
		c = l1
	} else {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[100])) = 61
		c = h
	}
	if c != 0 {
		e = 0
	} else {
		i = *(*int32)(unsafe.Add(a, _consts[100]))
		if i != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[100])) = 28
		}
		d = 0
		j = *(*int32)(unsafe.Add(a, _consts[106]))
		k = Fn4138(m, j, d, d)
		a = m.M
		e = -1
	}
	m.G0 = b + 16
	return e
}
func Fn4922(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, d, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if e != 0 {
		return 15
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		return 13
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		return 16
	}
c:
	return 0
}
func Fn4933(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, f, g, d, a int32
	var e float64
	b = 0
	f = *(*int32)(unsafe.Add(c, uint32(l0+4)))
	if f != 20184012 {
		a = b
	} else {
		e = *(*float64)(unsafe.Add(c, uint32(l0+8)))
		if base.F64_ne(e, e) != 0 {
			a = b
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(l1+4)))
			if g != 20190420 {
				a = b
			} else {
				d = *(*int32)(unsafe.Add(c, uint32(l1+8)))
				if 15 < uint32(d) {
					a = b
				} else {
					a = base.B2i32(d&3 != 1)
				}
			}
		}
	}
	return a
}
func Fn4939(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, e, f, g, a int32
	var d float64
	b = 0
	e = *(*int32)(unsafe.Add(c, uint32(l0+4)))
	if e != 20190420 {
		a = b
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0+8)))
		if 15 < uint32(f) {
			a = b
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(l1+4)))
			if g != 20184012 {
				a = b
			} else {
				d = *(*float64)(unsafe.Add(c, uint32(l1+8)))
				if base.F64_ne(d, d) != 0 {
					a = b
				} else {
					a = base.F64_ne(d, float64(0))
				}
			}
		}
	}
	return a
}
func Fn4959(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, b, h, i, j, k, c, e, l, n, f int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	k = m.G0
	c = k - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	e = c + 12
	Fn2993(m, e)
	a = m.M
	l = Fn3064(m, e, 16999832, b)
	a = m.M
	if -1 < l {
		n = Fn3010(m, c+12)
		a = m.M
		f = n
	} else {
		Fn2997(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn4974(m *base.Module, l0 int32) int32 {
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
	Fn4146(m, 16961758, 1095)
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
	d = Fn1568(m, b, 0, p)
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
	q = Fn1573(m, b, i, c, 0)
	a = m.M
	e = q
	goto a
f:
	j = Fn1573(m, b, i, c, d)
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
	Fn2143(m, d)
	a = m.M
	e = j
	goto a
}
func Fn4982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, b, k, l, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+52))))
	if e&2 != 0 {
		c = 1
	} else {
		f = 0
		g = *(*int32)(unsafe.Add(a, _consts[107]))
		Fn4115(m, g, l1)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = *(*int32)(unsafe.Add(a, uint32(l2)))
		j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		b = 1
		k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		Fn4156(m, h, i, j+b, k, l+b)
		a = m.M
		c = f
	}
	return c
}
func Fn4991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, A, c, i, B, C, D, k, l, d, E, n, o, F, p int32
	var G, q, r, H, s, t, u, I, e, v, w, x, f, g, j, y int32
	var z int32
	_ = H
	b = Fn1648(m, l1)
	a = m.M
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
		return -1
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	A = m.G0
	c = A - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if i == 20194384 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if B&536870912 != 0 {
		goto a
	}
	C = Fn2626(m, i, 20194384)
	a = m.M
	if C != 0 {
		goto a
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	j = -1
d:
	m.G0 = c + 16
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	return j
a:
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if D != 20226624 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if k != -1 {
		u = k
		goto f
	}
g:
	l = Fn2164(m, b)
	a = m.M
	if l != -1 {
		u = l
		goto f
	}
	d = Fn4124(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if E == n {
		goto h
	}
	Fn4104(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	j = -1
	goto d
f:
	I = Fn1780(m, h, b, u, c+12)
	a = m.M
	if I != -3 {
		goto i
	}
	f = 0
	g = -1
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	j = g
	goto d
h:
	o = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if o != 20194384 {
		goto j
	}
	q = 17038132
	r = n
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	H = Fn4102(m, r, q, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
	goto b
j:
	F = Fn2626(m, o, 20194384)
	a = m.M
	if F != 0 {
		goto l
	}
	p = 17038173
m:
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	q = p
	r = G
	goto k
l:
	p = 17038132
	goto m
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		v = 0
		f = v
		g = v
		goto c
	}
	w = 1
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		f = e
		g = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	f = e
	g = w
	goto c
}
func Fn4996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, q, c, f, r, s, t, u, h, i, d, v, j, w, k, g int32
	var l, n, x, b, o, y, p int32
	_ = w
	e = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if e == 0 {
		goto c
	}
	q = m.G0
	c = q - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if f == 20214736 {
		goto b
	}
	if f == 20215312 {
		goto b
	}
	r = Fn2626(m, f, 20214736)
	a = m.M
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = Fn2626(m, s, 20215312)
	a = m.M
	if t != 0 {
		goto b
	}
	Fn4146(m, 16961785, 3069)
	a = m.M
	b = -1
a:
	m.G0 = c + 16
	if b < 0 {
		p = 0
		goto d
	}
	if b != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o <= 1073741823 {
		goto f
	}
	return l2
d:
	return p
c:
	y = Fn4997(m, l0, l2)
	a = m.M
	p = y
	goto d
b:
	u = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if u != 20226624 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if h != -1 {
		n = h
		goto e
	}
g:
	i = Fn2164(m, l2)
	a = m.M
	if i != -1 {
		n = i
		goto e
	}
	d = Fn4124(m)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d+4)))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if v == j {
		goto h
	}
	Fn4104(m, d)
	a = m.M
	b = -1
	goto a
e:
	x = Fn2441(m, e, l2, n, c+12)
	a = m.M
	b = x
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	w = Fn4102(m, j, 17038208, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		b = -1
		goto a
	}
	g = -1
	l = k + g
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		b = g
		goto a
	}
	Fn2143(m, d)
	a = m.M
	b = g
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o + 1
	return l2
}
func Fn5010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, y, d, f, z, A, B, C, D, i, j, c, E, k int32
	var l, F, n, G, o, p, H, q, r, s, I, e, g, J, K, L int32
	var t, u, N, h, v int32
	_ = H
	if l0 == 0 {
		v = -1
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	b = *(*int32)(unsafe.Add(a, uint32(w+3840)))
	if b != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4115(m, x, 16924017)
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
	if f == 20194384 {
		goto i
	}
	A = Fn2626(m, f, 20194384)
	a = m.M
	if A == 0 {
		goto j
	}
i:
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, B, 16880755)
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
	if g == 20194384 {
		goto l
	}
	K = Fn2626(m, g, 20194384)
	a = m.M
	if K == 0 {
		goto m
	}
l:
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, L, 16792923)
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
	Fn4146(m, 16961811, 3288)
	a = m.M
	e = -1
	goto a
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if D != 20226624 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != -1 {
		s = i
		goto e
	}
o:
	j = Fn2164(m, l0)
	a = m.M
	if j != -1 {
		s = j
		goto e
	}
	c = Fn4124(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c+4)))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if E == k {
		goto p
	}
	Fn4104(m, c)
	a = m.M
b:
	e = -1
	goto a
e:
	I = Fn1820(m, b, l0, s, 0)
	a = m.M
	e = I
	goto a
p:
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l != 20194384 {
		goto q
	}
	o = 17038132
	p = k
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	H = Fn4102(m, p, o, d)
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
	Fn2143(m, c)
	a = m.M
	goto b
q:
	F = Fn2626(m, l, 20194384)
	a = m.M
	if F != 0 {
		goto s
	}
	n = 17038173
t:
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	o = n
	p = G
	goto r
s:
	n = 17038132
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
	N = Fn1791(m, b, l0, l1)
	a = m.M
	h = N
	goto d
m:
	Fn4146(m, 16961811, 2799)
	a = m.M
	h = -1
	goto d
}
func Fn5013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, s, j, f, t, k, u, v, b, l, w, g, x, y, z int32
	var h, n, o, A, d, i, p, q, e int32
	r = m.G0
	c = r - 16
	m.G0 = c
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = l1
		s = m.G0
		j = 16
		f = s - j
		m.G0 = f
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
		t = *(*int32)(unsafe.Add(a, _consts[86]))
		Fn5015(m, 20300948, t, 17055462, c)
		a = m.M
		m.G0 = f + j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+3840)))
	u = 20199788
	v = m.G0
	b = v - 16
	m.G0 = b
	l = Fn3051(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l != 0 {
		goto c
	}
	e = -1
a:
	m.G0 = b + 16
	m.G0 = c + 16
	return e >> 31
c:
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn3053(m, w, b+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(k+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if x&32 != 0 {
		goto d
	}
	if g == 20194384 {
		goto e
	}
	y = Fn2626(m, g, 20194384)
	a = m.M
	if y == 0 {
		goto f
	}
e:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, z, 16792923)
	a = m.M
	d = -1
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		e = d
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		e = d
		goto a
	}
	Fn2143(m, i)
	a = m.M
	e = d
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
g:
	o = *(*int32)(unsafe.Add(a, _consts[95]))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = o + 1
h:
	A = Fn1791(m, k, h, u)
	a = m.M
	d = A
	goto b
f:
	Fn4146(m, 16961811, 2799)
	a = m.M
	d = -1
	goto b
}
func Fn5024(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn5056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, c, i, d, e, j, k, l, f int32
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[17]))
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	d = Fn3046(m, i, -1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d == 0 {
		f = g
	} else {
		e = b + 12
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		k = Fn3052(m, c, j, 1)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(e))) = k
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		f = l
	}
	m.G0 = b + 16
	return f
}
func Fn5069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, c, o, I, J, f, K, p, L, q, N, r, h, s, t int32
	var O, P, u, i, v, w, d, l, x, Q, R, g, S, y, T, z int32
	var U, A, j, B, C, D, V, W, E, k, F, G, e, n int32
	H = 0
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 != 20199788 {
		goto f
	}
	c = 0
	o = -1
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = Fn5016(m, I, 16926705, c, c)
	a = m.M
	if J < c {
		d = o
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+8)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))))
	if K == 4 {
		goto g
	}
	p = 0
	L = Fn4603(m, f+114052, 1888, p)
	a = m.M
	if L < p {
		d = o
		goto a
	}
g:
	Fn4802(m, f)
	a = m.M
	q = b + 72
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	r = b + 80
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = 0
	O = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110]))) = 0 - base.B2i32(N != t) + O
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	if P != 0 {
		goto h
	}
	u = t
i:
	i = Fn4510(m, 6, u)
	a = m.M
	Fn4803(m, f)
	a = m.M
	if h == 0 {
		d = i
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		d = i
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		d = i
		goto a
	}
	Fn2143(m, h)
	a = m.M
	d = i
a:
	if 0 <= d {
		goto c
	}
	n = c
d:
	return n
c:
	n = 20199788
	goto d
f:
	l = 0
	x = -1
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Fn5016(m, Q, 16926705, l, l)
	a = m.M
	if R < l {
		e = x
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[109]))))
	if S == 4 {
		goto j
	}
	y = 0
	T = Fn4603(m, g+114052, 1888, y)
	a = m.M
	if T < y {
		e = x
		goto b
	}
j:
	Fn4802(m, g)
	a = m.M
	z = b + 72
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 1942
	A = b + 80
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	if l1 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < B {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B + 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(b+8)))
	D = 0
	V = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[110]))) = 1 - base.B2i32(U != D) + V
	*(*int32)(unsafe.Add(a, uint32(A))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	if W != 0 {
		goto k
	}
	E = D
l:
	k = Fn4510(m, 6, E)
	a = m.M
	Fn4803(m, g)
	a = m.M
	if j == 0 {
		e = k
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		e = k
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		e = k
		goto b
	}
	Fn2143(m, j)
	a = m.M
	e = k
b:
	if e < 0 {
		n = H
		goto d
	}
	goto c
h:
	u = 24607
	goto i
k:
	E = 24607
	goto l
}
func Fn5074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, d, e, ab, f, u, ac, ad, g, ae, v, af, w, ag, x, l int32
	var y, z, ah, ai, A, B, aj, o, C, D, ak, al, p, E, am, F int32
	var G, an, b, H, I, h, q, ao, i, J, ap, aq, j, ar, K, as int32
	var L, at, N, n, O, P, Q, au, av, R, S, aw, r, T, U, ax int32
	var ay, s, V, az, W, X, aA, c, Y, Z, k, t int32
	aa = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 != 20199788 {
		goto h
	}
	e = 0
	ab = m.G0
	f = ab - 16
	m.G0 = f
	u = -1
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = Fn5016(m, ac, 16937773, e, e)
	a = m.M
	if ad < e {
		h = u
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[111]))))
	if ae == 4 {
		goto i
	}
	v = 0
	af = Fn4603(m, g+114053, 1894, v)
	a = m.M
	if af < v {
		h = u
		goto c
	}
i:
	Fn4802(m, g)
	a = m.M
	w = d + 76
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	x = d + 84
	l = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	z = 0
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[112]))) = 0 - base.B2i32(ag != z) + ah
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	if ai != 0 {
		goto j
	}
	A = z
k:
	B = Fn4510(m, 7, A)
	a = m.M
	if B != 0 {
		b = B
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	if aj != 0 {
		goto l
	}
	b = 0
a:
	Fn4803(m, g)
	a = m.M
	if l == 0 {
		h = b
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		h = b
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		h = b
		goto c
	}
	Fn2143(m, l)
	a = m.M
	h = b
c:
	m.G0 = f + 16
	if 0 <= h {
		goto e
	}
	t = e
f:
	return t
e:
	t = 20199788
	goto f
h:
	q = 0
	ao = m.G0
	i = ao - 16
	m.G0 = i
	J = -1
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = Fn5016(m, ap, 16937773, q, q)
	a = m.M
	if aq < q {
		k = J
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[111]))))
	if ar == 4 {
		goto m
	}
	K = 0
	as = Fn4603(m, j+114053, 1894, K)
	a = m.M
	if as < K {
		k = J
		goto d
	}
m:
	Fn4802(m, j)
	a = m.M
	L = d + 76
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 1943
	N = d + 84
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	if l1 == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < O {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = O + 1
g:
	P = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Q = 0
	au = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[112]))) = 1 - base.B2i32(at != Q) + au
	*(*int32)(unsafe.Add(a, uint32(N))) = l1
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	if av != 0 {
		goto n
	}
	R = Q
o:
	S = Fn4510(m, 7, R)
	a = m.M
	if S != 0 {
		c = S
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	if aw != 0 {
		goto p
	}
	c = 0
b:
	Fn4803(m, j)
	a = m.M
	if n == 0 {
		k = c
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		k = c
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		k = c
		goto d
	}
	Fn2143(m, n)
	a = m.M
	k = c
d:
	m.G0 = i + 16
	if k < 0 {
		t = aa
		goto f
	}
	goto e
j:
	A = 27823
	goto k
l:
	o = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if o == 0 {
		b = 0
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if C == 0 {
		b = 0
		goto a
	}
	D = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C+25))))
	if ak == D {
		b = D
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	E = al & -2
	am = Fn4512(m, E, 7, f+12)
	a = m.M
	if !(p <= am) {
		b = -1
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if F&64 != 0 {
		b = p
		goto a
	}
	G = F | 64
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	an = Fn4511(m, E, 7, G)
	a = m.M
	b = an
	goto a
n:
	R = 27823
	goto o
p:
	r = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if r == 0 {
		c = 0
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(r+24)))
	if T == 0 {
		c = 0
		goto b
	}
	U = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(T+25))))
	if ax == U {
		c = U
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	V = ay & -2
	az = Fn4512(m, V, 7, i+12)
	a = m.M
	if !(s <= az) {
		c = -1
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if W&64 != 0 {
		c = s
		goto b
	}
	X = W | 64
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	aA = Fn4511(m, V, 7, X)
	a = m.M
	c = aA
	goto b
}
func Fn5078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, d, c, j, k, l, b, n, o, p, g, q, r, h, s int32
	var e, t, u int32
	_ = q
	if l2 == 2 {
		goto a
	}
	f = 2
	i = Fn4244(m, 16906290, l2, f, f)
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
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if c != 20199788 {
		goto c
	}
	g = 16921210
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16926131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(b))) = 16906290
	q = Fn4102(m, n, 16849158, b)
	a = m.M
	m.G0 = b + 16
	return 0
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	e = s + 48
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	u = Fn860(m, r, c, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	return u
c:
	o = *(*int32)(unsafe.Add(a, uint32(c+4)))
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	g = p
	goto d
}
func Fn5104(m *base.Module) {
	a := m.M
	var f, g, h, d, i, e, b, j, c int32
	_ = i
	f = *(*int32)(unsafe.Add(a, _consts[92]))
	if f != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[92])) = 1
		g = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
		if g != 0 {
		} else {
			h = 1
			*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(h)
		}
		d = 20245360
		*(*int32)(unsafe.Add(a, _consts[113])) = 0
		i = Fn12477(m, d, 20131428)
		a = m.M
		e = 28
		b = *(*int32)(unsafe.Add(a, _consts[114]))
		if b < 0 {
			c = e
		} else {
			if b&2147483646 == 2 {
				c = e
			} else {
				j = *(*int32)(unsafe.Add(a, _consts[113]))
				*(*int32)(unsafe.Add(a, _consts[113])) = j&-2147483648 | b
				c = 0
			}
		}
		if c != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[94])) = d
		}
	}
	return
}
func Fn5107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, o, b, p, q, r, g, s, t, f, u, v, h, w, i int32
	var x, y, d, j, z, A, B, e, k, l int32
	_, _, _ = s, y, A
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[92]))
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = 1
	q = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if q != 0 {
		goto d
	}
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(r)
d:
	g = 20245360
	s = Fn12476(m, g)
	a = m.M
	t = Fn12477(m, g, 20131424)
	a = m.M
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = g
c:
	f = -1
	u = Fn12474(m, b+8)
	a = m.M
	if u != 0 {
		e = f
		goto a
	}
	v = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+8)))
	i = *(*int32)(unsafe.Add(a, uint32(w+3712)))
	if i == 0 {
		goto b
	}
	x = Fn12475(m, b+8, i)
	a = m.M
	if x == 0 {
		goto b
	}
	y = Fn12471(m, b+8)
	a = m.M
	e = f
a:
	m.G0 = b + 48
	if e != 0 {
		l = -1
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(k)
	l = 0
e:
	m.G0 = c + 16
	return l
b:
	d = Fn12721(m, 8)
	a = m.M
	if d == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l1
	j = b + 8
	z = Fn12712(m, b+44, j, 2006, d)
	a = m.M
	A = Fn12471(m, j)
	a = m.M
	if z != 0 {
		Fn12724(m, d)
		a = m.M
		e = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	e = 0
	goto a
}
func Fn5150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, g, c, h, j, b, d, k, l, n, e int32
	f = 0
	i = m.G0
	g = 16
	c = i - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16877144
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16898879
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16787497
	*(*int32)(unsafe.Add(a, uint32(c))) = 16922339
	h = 16968404
	j = m.G0
	b = j - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn4647(m, h, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
			if d != 1 {
				n = Fn4649(m, b+8, b+4, 0, d)
				a = m.M
				e = n
			} else {
				l = Fn4648(m, b+8, b+4)
				a = m.M
				e = l
			}
		} else {
			e = 20199788
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn5180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	var h int64
	c = *(*int32)(unsafe.Add(a, _consts[115]))
	d = *(*int32)(unsafe.Add(a, _consts[116]))
	b = m.T0[d].(func(*base.Module, int32, int32) int32)(m, c, 8)
	a = m.M
	if b != 0 {
		h = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = h
		e = Fn4335(m, l3, l1, b)
		a = m.M
		if e <= -1 {
			f = *(*int32)(unsafe.Add(a, _consts[115]))
			g = *(*int32)(unsafe.Add(a, _consts[117]))
			m.T0[g].(func(*base.Module, int32, int32))(m, f, b)
			a = m.M
			return -1
		}
		return 0
	}
	return -1
}
func Fn5212(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, d, f int32
	b = l0 + -4
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = int32(1) << (uint(c) % 32)
	if c < 8 {
		e = *(*int32)(unsafe.Add(a, _consts[17]))
		d = e + c<<2
		f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118]))) = b
		return
	}
	Fn2364(m, b)
	a = m.M
	return
}
func Fn5224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, E, e, i, r, F, G, H, s, t, u, I, v, w, b, j int32
	var k, l, n, x, y, z, A, f, o, p, B, C, J, g, h, D int32
	var c, K, q int32
	d = 0
	E = m.G0
	e = E - 16
	m.G0 = e
	i = e + 12
	r = 2
	F = *(*int32)(unsafe.Add(a, _consts[119]))
	if F < 1 {
		goto e
	}
	G = Fn12684(m, l0)
	a = m.M
	H = Fn3125(m, l0, G, i, l1, d, r)
	a = m.M
	c = H
b:
	if c == 0 {
		goto f
	}
	if l1 == 0 {
		q = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = d
d:
	m.G0 = e + 16
	return q
f:
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = K
	goto d
c:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if l1 == D {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = (h - b) >> 2
g:
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	c = 0
	goto b
a:
	c = g
	goto b
h:
	J = Fn5219(m, l0, i, l1, d, r)
	a = m.M
	g = J
	goto a
e:
	s = *(*int32)(unsafe.Add(a, _consts[120]))
	if s != -1 {
		u = s
		goto i
	}
	t = Fn5221(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[120])) = t
	u = t
i:
	if u == 0 {
		goto h
	}
	I = Fn12684(m, l0)
	a = m.M
	switch int32(1) {
	case 0:
		goto j
	case 1:
		v = 0
	default:
		g = -3
		goto a
	}
k:
	w = I + 1
	if uint32(w) <= 536870911 {
		goto l
	}
	c = -1
	goto b
j:
	v = 1
	goto k
l:
	b = Fn2357(m, w<<2)
	a = m.M
	if b == 0 {
		g = -1
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j == 0 {
		h = b
		goto c
	}
	if v != 0 {
		goto m
	}
	k = l0 + 1
	l = b
	n = j
n:
	x = n & 255
	if base.I32_extend8_s(n) < 0 {
		goto o
	}
	y = x
p:
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	z = l + 4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if A != 0 {
		k = k + 1
		l = z
		n = A
		goto n
	}
	h = z
	goto c
m:
	f = 0
	o = b
	p = j
q:
	if base.I32_extend8_s(p) < 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = p & 255
	B = o + 4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1+f))))
	if C == 0 {
		h = B
		goto c
	}
	f = f + 1
	o = B
	p = C
	goto q
o:
	y = x | 56320
	goto p
r:
	Fn2360(m, b)
	a = m.M
	if l1 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
s:
	g = -2
	goto a
}
func Fn5228(m *base.Module) int32 {
	a := m.M
	var j, b, e, f, g, d, k, l, c, n, o, h, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[121]))
	if e != 0 {
		g = e
		goto a
	}
	f = 20541344
	*(*int32)(unsafe.Add(a, _consts[121])) = f
	g = f
a:
	d = Fn12543(m, 14, g)
	a = m.M
	if d == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k != 0 {
		goto c
	}
b:
	l = Fn2365(m, 17505428)
	a = m.M
	i = l
d:
	m.G0 = b + 16
	return i
c:
	c = 0
	n = Fn5219(m, d, b+12, c, c, 2)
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
func Fn5231(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[119]))
	if I < 1 {
		goto d
	}
	J = Fn3127(m, l0, g, c, c, s, t)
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
	*(*int32)(unsafe.Add(a, _consts[100])) = 28
	G = -1
g:
	m.G0 = d + 16
	return G
f:
	L = m.G0
	r = L - 16
	m.G0 = r
	D = Fn12404(m, q, r+12, 20541020, 20541024, 1)
	a = m.M
	E = -1
	if D != E {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 44
	F = E
i:
	m.G0 = r + 16
	Fn2360(m, q)
	a = m.M
	G = F
	goto g
b:
	f = p
	goto a
c:
	Fn2360(m, b)
	a = m.M
	p = -2
	goto b
j:
	K = Fn5227(m, l0, g, c, c, s, t)
	a = m.M
	p = K
	goto b
d:
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	if u != -1 {
		w = u
		goto k
	}
	v = Fn5221(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[120])) = v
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
	e = Fn12699(m, l0)
	a = m.M
	b = Fn2357(m, e+1)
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
	O = *(*int32)(unsafe.Add(a, _consts[122]))
	P = Fn12387(m, D, O, l1, N)
	a = m.M
	F = P
	goto i
}
func Fn5232(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, n, d, o, c, g, e, p, h, b, i, q, r, j int32
	var k, l int64
	_ = r
	f = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	o = m.G0
	c = o - 32
	m.G0 = c
	switch f {
	case 0:
		b = 1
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
	*(*int32)(unsafe.Add(a, _consts[100])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	if b != -1 {
		goto g
	}
	i = 0
	q = *(*int32)(unsafe.Add(a, _consts[106]))
	r = Fn4138(m, q, i, i)
	a = m.M
	j = -1
h:
	m.G0 = d + 16
	return j
g:
	j = (b ^ -1) & 1
	goto h
f:
	*(*int32)(unsafe.Add(a, _consts[100])) = 58
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 4
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Fn12346(m, l0, p&4095)
	a = m.M
	if h != 0 {
		goto i
	}
	b = 0
	goto a
d:
	g = Fn12345(m, l0, c+8)
	a = m.M
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = g
	goto b
c:
	b = 0
	goto a
j:
	k = *(*int64)(unsafe.Add(a, uint32(c)+16))
	l = k & 64
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if k&16386 == 0 {
		goto k
	}
	if l == 0 {
		goto l
	}
	b = e | 335544320
	goto a
k:
	if l == 0 {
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
	*(*int32)(unsafe.Add(a, _consts[100])) = h
	goto b
}
func Fn5251(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, f, o, c, g, e, p, h, b, i, q, r, j int32
	var k, l int64
	_ = r
	n = m.G0
	d = n - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, f)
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
	*(*int32)(unsafe.Add(a, _consts[100])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	if f != 0 {
		goto g
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[100])) = 58
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 4
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Fn12346(m, l0, p&4095)
	a = m.M
	if h != 0 {
		goto h
	}
	b = 0
	goto a
d:
	g = Fn12345(m, l0, c+8)
	a = m.M
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = g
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
	*(*int32)(unsafe.Add(a, _consts[100])) = h
	goto b
m:
	if -1 < b {
		j = b
		goto n
	}
	i = 0
	q = *(*int32)(unsafe.Add(a, _consts[106]))
	r = Fn4138(m, q, i, i)
	a = m.M
	j = -1
n:
	m.G0 = d + 16
	return j
g:
	Fn4780(m, f)
	a = m.M
	goto m
}
func Fn5252(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[100])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	if -1 < b {
		goto g
	}
	h = 0
	p = *(*int32)(unsafe.Add(a, _consts[106]))
	q = Fn4138(m, p, h, h)
	a = m.M
	i = -1
h:
	m.G0 = d + 16
	return i
g:
	i = int32(uint32(b^-1)>>2) & 1
	goto h
f:
	*(*int32)(unsafe.Add(a, _consts[100])) = 58
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 4
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	g = Fn12346(m, l0, o&4095)
	a = m.M
	if g != 0 {
		goto i
	}
	b = 0
	goto a
d:
	f = Fn12345(m, l0, c+8)
	a = m.M
	if f == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = f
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
	*(*int32)(unsafe.Add(a, _consts[100])) = g
	goto b
}
func Fn5253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, z, c, A, b, g, h, i, j, k, l, n, e, o, B, p int32
	var q, r, s, t, C, D, E, u, v, w, d, x, F, G, y int32
	var H int64
	_ = G
	f = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.B2i32(l1 == f)
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	A = m.G0
	b = A - 176
	m.G0 = b
	switch int32(1) {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 28
	d = -1
a:
	m.G0 = b + 176
	if -1 < d {
		y = f
		goto e
	}
	x = 0
	F = *(*int32)(unsafe.Add(a, _consts[106]))
	G = Fn4138(m, F, x, x)
	a = m.M
	y = -1
e:
	m.G0 = c + 16
	return y
d:
	r = Fn12345(m, l0, b+80)
	a = m.M
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = r
	d = -1
	goto a
c:
	g = b + 80
	h = 0
	base.MemoryFill(m, g, h, int32(96))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(i)
	j = Fn12370(m, g, b+16, 2, b+12)
	a = m.M
	if j != h {
		*(*int32)(unsafe.Add(a, _consts[100])) = j
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 4
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l == 0 {
		goto b
	}
	n = l
	e = b + 32
g:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(e+-8))))
	if o == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = o
	d = -1
	goto a
b:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	d = q
	goto a
i:
	H = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(H)
	d = 0
	goto a
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+-6))))
	if B == 1 {
		goto i
	}
	p = n + -1
	if p == 0 {
		goto b
	}
	n = p
	e = e + 32
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	s = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + s
	t = 0
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+82)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		goto j
	}
	u = t
k:
	v = C&65531 | u
	*(*uint16)(unsafe.Add(a, uint32(b)+82)) = uint16(v)
	w = Fn12346(m, l0, v)
	a = m.M
	if w == 0 {
		d = t
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = w
	d = -1
	goto a
j:
	u = s
	goto k
}
func Fn5271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, h, c, g, k, l, n, i, o, b, d, p, q, r, e int32
	f = 0
	j = m.G0
	h = 16
	c = j - h
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	k = *(*int32)(unsafe.Add(a, uint32(g+3784)))
	l = *(*int32)(unsafe.Add(a, uint32(g+3768)))
	n = *(*int32)(unsafe.Add(a, uint32(g+3752)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	i = 17031370
	o = m.G0
	b = o - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = Fn4647(m, i, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
			if d != 1 {
				r = Fn4649(m, b+8, b+4, 0, d)
				a = m.M
				e = r
			} else {
				q = Fn4648(m, b+8, b+4)
				a = m.M
				e = q
			}
		} else {
			e = 20199788
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn5273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, h, c, g, k, l, n, i, o, b, d, p, q, r, e int32
	f = 0
	j = m.G0
	h = 16
	c = j - h
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	k = *(*int32)(unsafe.Add(a, uint32(g+3780)))
	l = *(*int32)(unsafe.Add(a, uint32(g+3764)))
	n = *(*int32)(unsafe.Add(a, uint32(g+3748)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	i = 17031370
	o = m.G0
	b = o - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = Fn4647(m, i, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
			if d != 1 {
				r = Fn4649(m, b+8, b+4, 0, d)
				a = m.M
				e = r
			} else {
				q = Fn4648(m, b+8, b+4)
				a = m.M
				e = q
			}
		} else {
			e = 20199788
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn5306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+76)))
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
	b = 0
a:
	return b
}
func Fn5316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+64)))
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
	b = 0
a:
	return b
}
func Fn5328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, C, b, D, d, n, o, E, h, i, F, G, p, q, r int32
	var k, s, t, c, H, I, J, K, u, v, w, x, l, y, L, z int32
	var N, j, A, e int32
	var B int64
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16797927, 16867061)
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
	d = Fn1647(m, D)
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
	Fn2143(m, b)
	a = m.M
	return 0
e:
	C = Fn1668(m, B)
	a = m.M
	b = C
	goto f
g:
	E = 0
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	if i == E {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124]))) = G + -1
	Fn2196(m, i)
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
	u = *(*int32)(unsafe.Add(a, _consts[17]))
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
	p = Fn4221(m, 20217248, 2)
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
	Fn2143(m, b)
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
	Fn2143(m, d)
	a = m.M
	j = k
	goto b
}
func Fn5329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, l, C, b, D, d, n, o, E, e, f, F, G, p, q, r int32
	var j, s, t, c, H, I, J, K, u, v, w, x, k, y, L, z int32
	var N, g, A, h int32
	var B int64
	i = 0
	l = *(*int32)(unsafe.Add(a, _consts[125]))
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
	d = Fn1647(m, D)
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
	Fn2143(m, b)
	a = m.M
	return 0
a:
	return h
d:
	C = Fn1668(m, B)
	a = m.M
	b = C
	goto e
f:
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	if f == E {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))) = G + -1
	Fn2196(m, f)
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
	u = *(*int32)(unsafe.Add(a, _consts[17]))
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
	p = Fn4221(m, 20217248, 2)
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
	Fn2143(m, b)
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
	Fn2143(m, d)
	a = m.M
	g = j
	goto b
}
func Fn5346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, i, j, c, d int32
	var e, f, k, g int64
	_ = i
	b = Fn2357(m, 48)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+44))) = 0
		j = Fn515(m, l1, b, 284)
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
				k = Fn4775(m, d)
				a = m.M
				g = k
			}
			*(*int32)(unsafe.Add(a, uint32(l2+16))) = 2157
			*(*int64)(unsafe.Add(a, uint32(l2+8))) = g
			*(*int32)(unsafe.Add(a, uint32(l2+20))) = 2158
			return 0
		}
		Fn2360(m, b)
		a = m.M
		return -1
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = Fn1131(m, h)
	a = m.M
	return -1
}
func Fn5350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, P, c, d, Q, h, i, R, S, g, T, u, j, v, w, f int32
	var U, x, y, q, r, z, b, A, B, V, k, l, W, X, C, D int32
	var E, s, F, G, e, Y, Z, aa, ab, H, I, J, K, t, L, ac int32
	var N, ad, n, O, o int32
	_, _ = T, U
	p = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = Fn1648(m, P)
	a = m.M
	if c == 0 {
		o = p
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 1029 < uint32(d+5) {
		goto e
	}
	b = d<<4 + 20253584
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
	Fn2143(m, c)
	a = m.M
	return 0
a:
	return o
f:
	V = 0
	k = *(*int32)(unsafe.Add(a, _consts[17]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	if l == V {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124]))) = X + -1
	Fn2196(m, l)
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
	H = *(*int32)(unsafe.Add(a, _consts[17]))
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
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	if i == Q {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29]))) = S + -1
	Fn2196(m, i)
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
	f = Fn2371(m, 20)
	a = m.M
	if f != 0 {
		goto n
	}
	U = Fn4136(m)
	a = m.M
	b = 0
	goto b
l:
	g = Fn2371(m, 16)
	a = m.M
	if g == 0 {
		T = Fn4136(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20190420
	u = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < u {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = u + 1
o:
	Fn2196(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	j = g
	goto m
n:
	x = d >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20190420
	y = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = y + 1
p:
	Fn2196(m, f)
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
	C = Fn4221(m, 20217248, 2)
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
	Fn2143(m, c)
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
	Fn2143(m, b)
	a = m.M
	n = s
	goto c
}
func Fn5503(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, v, h, i, w, x, y, j, z, A, B, C int32
	var D, k, l, e, n, E, o, F, p, G, H, q, I, J, r, s int32
	var t, u int32
	_ = C
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
	} else {
		g = -4
		d = l0 + g
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		h = v & g
		*(*int32)(unsafe.Add(a, uint32(h))) = c
		i = c + 4
		w = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = w&3 | h
		x = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = x
		y = *(*int32)(unsafe.Add(a, _consts[17]))
		j = y + 3824
		z = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = z + -1
		A = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = A & 1
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+96)))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(D+84)))
	l = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
	} else {
		n = -4
		E = *(*int32)(unsafe.Add(a, uint32(l0+n)))
		o = E & n
		*(*int32)(unsafe.Add(a, uint32(o))) = e
		F = 0
		*(*int32)(unsafe.Add(a, uint32(l))) = F
		p = e + 4
		G = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = G&3 | o
		H = *(*int32)(unsafe.Add(a, _consts[17]))
		q = H + 3824
		I = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = I + -1
	}
	J = *(*int32)(unsafe.Add(a, _consts[17]))
	r = J + 3752
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = s + -1
	}
	Fn2374(m, l0+(k<<17>>31-base.B2i32(k&24 != 0))<<3)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
	} else {
		u = t + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = u
		if u != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn5566(m *base.Module, l0 int32) {
	a := m.M
	var b, k, i, l, j, K, n, o, L, N, O, p, P, Q, q, c int32
	var r, s, t, d, u, v, w, e, x, y, z, f, A, B, C, g int32
	var D, E, F, h, G, H, R, I, J int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	if i == 0 {
	} else {
		l = -4
		j = l0 + l
		K = *(*int32)(unsafe.Add(a, uint32(j)))
		n = K & l
		*(*int32)(unsafe.Add(a, uint32(n))) = i
		o = i + 4
		L = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = L&3 | n
		N = 0
		*(*int32)(unsafe.Add(a, uint32(k))) = N
		O = *(*int32)(unsafe.Add(a, _consts[17]))
		p = O + 3824
		P = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = P + -1
		Q = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = Q & 1
	}
	q = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = s
			if s != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	t = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = v
			if v != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	w = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(w))) = 0
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = y
			if y != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	z = l0 + 24
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = B
			if B != 0 {
			} else {
				Fn2143(m, f)
				a = m.M
			}
		}
	}
	C = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = E
			if E != 0 {
			} else {
				Fn2143(m, g)
				a = m.M
			}
		}
	}
	F = l0 + 32
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = H
			if H != 0 {
			} else {
				Fn2143(m, h)
				a = m.M
			}
		}
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[R].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
	} else {
		J = I + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = J
		if J != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn5574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, i, j, c, e, k, l, n, f, b, o, p, q, g, h int32
	d = Fn12684(m, l1)
	a = m.M
	if -1 < d {
		c = 0
		e = Fn3049(m, l1, d, 1, c, c)
		a = m.M
		if e == c {
			f = c
		} else {
			k = 0
			l = *(*int32)(unsafe.Add(a, _consts[17]))
			n = Fn3052(m, l, e, k)
			a = m.M
			f = n
		}
		b = f
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, j, 16901505)
		a = m.M
		b = i
	}
	if b != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		p = Fn861(m, o, b)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(b+8)))
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l3))) = q + l2
		return p
	}
	return 0
}
func Fn5577(m *base.Module, l0 int32) {
	a := m.M
	var b, k, i, l, j, K, n, o, L, N, O, p, P, Q, q, c int32
	var r, s, t, d, u, v, w, e, x, y, z, f, A, B, C, g int32
	var D, E, F, h, G, H, R, I, J int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	if i == 0 {
	} else {
		l = -4
		j = l0 + l
		K = *(*int32)(unsafe.Add(a, uint32(j)))
		n = K & l
		*(*int32)(unsafe.Add(a, uint32(n))) = i
		o = i + 4
		L = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = L&3 | n
		N = 0
		*(*int32)(unsafe.Add(a, uint32(k))) = N
		O = *(*int32)(unsafe.Add(a, _consts[17]))
		p = O + 3824
		P = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = P + -1
		Q = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = Q & 1
	}
	q = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = s
			if s != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	t = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = v
			if v != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	w = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(w))) = 0
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = y
			if y != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	z = l0 + 20
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = B
			if B != 0 {
			} else {
				Fn2143(m, f)
				a = m.M
			}
		}
	}
	C = l0 + 24
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = E
			if E != 0 {
			} else {
				Fn2143(m, g)
				a = m.M
			}
		}
	}
	F = l0 + 28
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = H
			if H != 0 {
			} else {
				Fn2143(m, h)
				a = m.M
			}
		}
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[R].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
	} else {
		J = I + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = J
		if J != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn5645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, i, j, b, d, e, k, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if h&16 == 0 {
		goto a
	}
	c = 16947638
	i = Fn12684(m, c)
	a = m.M
	j = Fn3170(m, l1, c, i)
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
	k = Fn2160(m, l0, l1, e, e)
	a = m.M
	f = k
	goto b
}
func Fn5672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	D = Fn5665(m, l0, c+7, 9, l2, l3, l1)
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
	G = Fn5676(m, o, l1, e)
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
	L = Fn4136(m)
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
	X = Fn4662(m, A|1, 29, 17056728, b)
	a = m.M
	Y = Fn12684(m, A)
	a = m.M
	j = Y
d:
	ab = Fn5648(m, l0, b+16, j)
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
	O = Fn779(m, l0+32, t)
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
func Fn5675(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, e, d int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn2157(m, l0, 20278584, b+12)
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
func Fn5695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	_ = e
	c = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	b = Fn2363(m, c, l2+1)
	a = m.M
	if b != 0 {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, b, l1, l2)
		}
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(b+l2))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0+84))) = b
		*(*int32)(unsafe.Add(a, uint32(l3))) = b
		return l2
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn1131(m, d)
	a = m.M
	return -1
}
func Fn5713(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, d, l, g, h, n, o, p, i, q, r, s, t int32
	var j, k int32
	_ = s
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
		p = *(*int32)(unsafe.Add(a, _consts[17]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
	s = Fn5714(m, l0)
	a = m.M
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn5721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, F, e, G, g, H, n, o, h, p, q, I, i, J, r int32
	var K, L, N, O, j, P, c, s, k, t, u, Q, R, v, w, b int32
	var x, S, y, f, T, z, A, B, C, D, U, E, V int32
	_ = O
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = 20441012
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
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = Fn4102(m, N, 16924376, e)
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
	b = Fn4220(m, w, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != s))<<3)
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
	Fn2196(m, b)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if S&4 == 0 {
		goto d
	}
	Fn1892(m, b, c)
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
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return b
k:
	z = *(*int32)(unsafe.Add(a, _consts[17]))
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
func Fn5723(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, d, l, g, h, n, o, p, i, q, r, s, t int32
	var j, k int32
	_ = s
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
		p = *(*int32)(unsafe.Add(a, _consts[17]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
	s = Fn5724(m, l0)
	a = m.M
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn5725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, i, j, b, d, e, k, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if h&16 == 0 {
		goto a
	}
	c = 16956183
	i = Fn12684(m, c)
	a = m.M
	j = Fn3170(m, l1, c, i)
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
	k = Fn2160(m, l0, l1, e, e)
	a = m.M
	f = k
	goto b
}
func Fn5733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, F, e, G, g, H, n, o, h, p, q, I, i, J, r int32
	var K, L, N, O, j, P, c, s, k, t, u, Q, R, v, w, b int32
	var x, S, y, f, T, z, A, B, C, D, U, E, V int32
	_ = O
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = 20441012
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
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = Fn4102(m, N, 16924376, e)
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
	b = Fn4220(m, w, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != s))<<3)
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
	Fn2196(m, b)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if S&4 == 0 {
		goto d
	}
	Fn1892(m, b, c)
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
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return b
k:
	z = *(*int32)(unsafe.Add(a, _consts[17]))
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
func Fn5736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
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
	b = 0
a:
	return b
}
func Fn5750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = Fn4243(m, l1, l2, d, l3, 20443336, o, o, d, d, i+12)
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
	Fn4673(m, r, 2441, b+4)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if O != 0 {
		n = 20199788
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
	h = Fn2362(m, e, 4)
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
	Fn2364(m, T)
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
	n = 20199788
b:
	m.G0 = b + 16
	J = n
f:
	m.G0 = i + 16
	return J
j:
	Y = Fn4136(m)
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
func Fn5763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, g, h, c, d, i, e, f int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	g = Fn4244(m, 16955479, l2, a, 1)
	b = m.M
	if g == a {
		f = a
		goto b
	}
a:
	if l2 < 1 {
		c = 20199788
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = h
c:
	d = 0
	i = Fn5760(m, l0, c)
	b = m.M
	if i < d {
		goto d
	}
	e = 20199788
e:
	f = e
b:
	return f
d:
	e = d
	goto e
}
func Fn5799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, t, u, v, w, n, i, o, b, x, y, f, g, z, A, d int32
	var B, p, h, q, c, C, r, j, k, s, e int32
	_, _ = B, C
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if l == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[25]))
		Fn4115(m, u, 16948360)
		a = m.M
		return t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+16)))
	n = w
	i = l
b:
	o = 16
	b = n + o
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x != 0 {
		n = b
		i = i + o
		goto b
	}
	if 1024 < uint32(b) {
		goto c
	}
	e = b<<4 + 20253584
a:
	return e
c:
	if 1073741823 < uint32(b) {
		goto d
	}
	y = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if g == y {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = A + -1
	Fn2196(m, g)
	a = m.M
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	q = 8
	*(*int32)(unsafe.Add(a, uint32(h+q))) = q
	e = h
	goto a
d:
	c = Fn2371(m, 20)
	a = m.M
	if c != 0 {
		goto g
	}
	C = Fn4136(m)
	a = m.M
	e = 0
	goto a
e:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		B = Fn4136(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = p + 1
h:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	r = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = r + 1
i:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 16
	j = b
	k = c + 12
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = j & 1073741823
	s = int32(uint32(j) >> 30)
	if s != 0 {
		j = s
		k = k + 4
		goto j
	}
	e = c
	goto a
}
func Fn5813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, j, w, e, x, y, z, A, B, C, b, p, q, k, r int64
	var D, f, g, E, F, c, G, s, h, l, t, u, n, i, o, d int32
	_ = G
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	j = 16
	w = int64(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	e = 8
	x = int64(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	B = int64(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b = (((v<<(uint(j)%64)|w<<(uint(e)%64)|x)<<(uint(j)%64)|y<<(uint(e)%64)|z)<<(uint(j)%64)|A<<(uint(e)%64)|B)<<(uint(e)%64) | C
	if 1029 < uint64(b+5) {
		goto b
	}
	d = base.I32_wrap_i64(b)<<4 + 20253584
a:
	return d
b:
	if 2147483646 < uint64(b+1073741823) {
		goto c
	}
	D = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if g == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = F + -1
	Fn2196(m, g)
	a = m.M
	h = g
e:
	l = base.I32_wrap_i64(b)
	t = l >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = l ^ t - t
	u = 8
	*(*int32)(unsafe.Add(a, uint32(h+u))) = int32(uint32(l)>>30)&2 | u
	d = h
	goto a
c:
	p = b >> 63
	q = b ^ p - p
	if uint64(q) < 1152921504606846976 {
		goto f
	}
	n = 3
g:
	i = Fn1645(m, n)
	a = m.M
	if i != 0 {
		goto h
	}
	d = 0
	goto a
d:
	c = Fn2371(m, 16)
	a = m.M
	if c == 0 {
		G = Fn4136(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	s = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < s {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = s + 1
i:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	h = c
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = n<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	o = i + 12
	k = q
j:
	*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_wrap_i64(k) & 1073741823
	r = int64(uint64(k) >> 30)
	if r != 0 {
		o = o + 4
		k = r
		goto j
	}
	d = i
	goto a
f:
	n = 2
	goto g
}
func Fn5825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d float32
	var j, k, g, l, n, h float64
	var o, w, p, x, q, r, y, s, z, t, A, e, i, B, C, f int32
	var D, u, b, v int32
	c = *(*float32)(unsafe.Add(a, uint32(l1)))
	if base.F32_ne(c, c) != 0 {
		goto c
	}
	g = base.F64_promote_f32(c)
d:
	if base.F64_ne(g, float64(-1)) != 0 {
		goto e
	}
	o = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if p == o {
		q = o
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = x
f:
	if q != 0 {
		return 0
	}
e:
	d = *(*float32)(unsafe.Add(a, uint32(l1+4)))
	if base.F32_ne(d, d) != 0 {
		goto g
	}
	h = base.F64_promote_f32(d)
h:
	if base.F64_ne(h, float64(-1)) != 0 {
		goto a
	}
	r = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if s == r {
		t = r
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = z
i:
	if t == 0 {
		goto a
	}
	return 0
c:
	j = base.F64_promote_f32(c)
	if base.I32_reinterpret_f32(c)&4194304 != 0 {
		goto j
	}
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(j) & -2251799813685249)
k:
	g = k
	goto d
j:
	k = j
	goto k
a:
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	if i == A {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128]))) = C + -1
	b = i
b:
	Fn2196(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+16))) = h
	*(*float64)(unsafe.Add(a, uint32(b+8))) = g
	v = b
m:
	return v
g:
	l = base.F64_promote_f32(d)
	if base.I32_reinterpret_f32(d)&4194304 != 0 {
		goto n
	}
	n = base.F64_reinterpret_i64(base.I64_reinterpret_f64(l) & -2251799813685249)
o:
	h = n
	goto h
n:
	n = l
	goto o
l:
	f = Fn2371(m, 24)
	a = m.M
	if f == 0 {
		D = Fn4136(m)
		a = m.M
		v = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20159388
	u = *(*int32)(unsafe.Add(a, _consts[127]))
	if 1073741823 < u {
		b = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = u + 1
	b = f
	goto b
}
func Fn5827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g float64
	var h, q, i, r, j, k, s, l, t, n, u, c, e, v, w, d int32
	var x, o, b, p int32
	f = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(f, float64(-1)) != 0 {
		goto b
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if i == h {
		j = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = r
c:
	if j != 0 {
		return 0
	}
b:
	g = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	if base.F64_ne(g, float64(-1)) != 0 {
		goto d
	}
	k = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if l == k {
		n = k
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = t
e:
	if n != 0 {
		return 0
	}
d:
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[17]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	if e == u {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = w + -1
	b = e
a:
	Fn2196(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+16))) = g
	*(*float64)(unsafe.Add(a, uint32(b+8))) = f
	p = b
g:
	return p
f:
	d = Fn2371(m, 24)
	a = m.M
	if d == 0 {
		x = Fn4136(m)
		a = m.M
		p = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20159388
	o = *(*int32)(unsafe.Add(a, _consts[127]))
	if 1073741823 < o {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = o + 1
	b = d
	goto a
}
func Fn5834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, j, w, e, x, y, z, A, B, C, b, p, q, k, r int64
	var D, f, g, E, F, c, G, s, h, l, t, u, n, i, o, d int32
	_ = G
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = 16
	w = int64(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	e = 8
	x = int64(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	B = int64(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	b = (((v<<(uint(j)%64)|w<<(uint(e)%64)|x)<<(uint(j)%64)|y<<(uint(e)%64)|z)<<(uint(j)%64)|A<<(uint(e)%64)|B)<<(uint(e)%64) | C
	if 1029 < uint64(b+5) {
		goto b
	}
	d = base.I32_wrap_i64(b)<<4 + 20253584
a:
	return d
b:
	if 2147483646 < uint64(b+1073741823) {
		goto c
	}
	D = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if g == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = F + -1
	Fn2196(m, g)
	a = m.M
	h = g
e:
	l = base.I32_wrap_i64(b)
	t = l >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = l ^ t - t
	u = 8
	*(*int32)(unsafe.Add(a, uint32(h+u))) = int32(uint32(l)>>30)&2 | u
	d = h
	goto a
c:
	p = b >> 63
	q = b ^ p - p
	if uint64(q) < 1152921504606846976 {
		goto f
	}
	n = 3
g:
	i = Fn1645(m, n)
	a = m.M
	if i != 0 {
		goto h
	}
	d = 0
	goto a
d:
	c = Fn2371(m, 16)
	a = m.M
	if c == 0 {
		G = Fn4136(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	s = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < s {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = s + 1
i:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	h = c
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = n<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	o = i + 12
	k = q
j:
	*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_wrap_i64(k) & 1073741823
	r = int64(uint64(k) >> 30)
	if r != 0 {
		o = o + 4
		k = r
		goto j
	}
	d = i
	goto a
f:
	n = 2
	goto g
}
func Fn5844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, _consts[0]))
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
	D = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	if j == F {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128]))) = H + -1
	b = j
b:
	Fn2196(m, b)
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
	f = Fn2371(m, 24)
	a = m.M
	if f == 0 {
		I = Fn4136(m)
		a = m.M
		w = I
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20159388
	v = *(*int32)(unsafe.Add(a, _consts[127]))
	if 1073741823 < v {
		b = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = v + 1
	b = f
	goto b
}
func Fn5846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = *(*int32)(unsafe.Add(a, _consts[0]))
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
	J = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	if h == L {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128]))) = O + -1
	d = h
b:
	Fn2196(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+16))) = z
	*(*float64)(unsafe.Add(a, uint32(d+8))) = y
	G = d
h:
	i = G
a:
	return i
g:
	f = Fn2371(m, 24)
	a = m.M
	if f == 0 {
		P = Fn4136(m)
		a = m.M
		G = P
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20159388
	F = *(*int32)(unsafe.Add(a, _consts[127]))
	if 1073741823 < F {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = F + 1
	d = f
	goto b
}
func Fn5920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, d, i, j, e, f, k, l, n, b int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn2161(m, g, h, 2)
	a = m.M
	if c < 1 {
		b = c
	} else {
		d = 4
		i = *(*int32)(unsafe.Add(a, uint32(l0+d)))
		j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
		e = Fn2161(m, i, j, 2)
		a = m.M
		if e < 1 {
			b = e
		} else {
			f = 8
			k = *(*int32)(unsafe.Add(a, uint32(l0+f)))
			l = *(*int32)(unsafe.Add(a, uint32(l1+f)))
			n = Fn2161(m, k, l, 2)
			a = m.M
			b = n
		}
	}
	return b
}
func Fn5939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, p, h, q, i, r, c, f, s, t, d, u, j, b, k int32
	var l int32
	var v, n, g float64
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o != 20184012 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	g = v
a:
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[17]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	if f == r {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))) = t + -1
	b = f
b:
	Fn2196(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = base.F64_mul(g, float64(57.29577951308232))
	k = b
e:
	l = k
f:
	return l
c:
	n = Fn1340(m, l1)
	a = m.M
	if base.F64_ne(n, float64(-1)) != 0 {
		g = n
		goto a
	}
	e = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		u = Fn4136(m)
		a = m.M
		k = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20184012
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < j {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = j + 1
	b = d
	goto b
}
func Fn5960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, d, k, e, f, g int32
	var l, h, c float64
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != 20184012 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	c = l
a:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto c
	}
	f = 20151784
d:
	g = f
e:
	return g
b:
	h = Fn1340(m, l1)
	a = m.M
	if base.F64_ne(h, float64(-1)) != 0 {
		c = h
		goto a
	}
	b = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = 20151768
	goto d
}
func Fn5963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, d, k, e, f, g int32
	var l, h, c float64
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != 20184012 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	c = l
a:
	if base.F64_eq(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto c
	}
	f = 20151784
d:
	g = f
e:
	return g
b:
	h = Fn1340(m, l1)
	a = m.M
	if base.F64_ne(h, float64(-1)) != 0 {
		c = h
		goto a
	}
	b = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = 20151768
	goto d
}
func Fn5964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, d, k, e, f, g int32
	var l, h, b float64
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != 20184012 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	b = l
a:
	if base.F64_ne(b, b) != 0 {
		goto c
	}
	f = 20151784
d:
	g = f
e:
	return g
b:
	h = Fn1340(m, l1)
	a = m.M
	if base.F64_ne(h, float64(-1)) != 0 {
		b = h
		goto a
	}
	c = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = 20151768
	goto d
}
func Fn5979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, p, h, q, i, r, c, f, s, t, d, u, j, b, k int32
	var l int32
	var v, n, g float64
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o != 20184012 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	g = v
a:
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[17]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	if f == r {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))) = t + -1
	b = f
b:
	Fn2196(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = base.F64_mul(g, float64(0.017453292519943295))
	k = b
e:
	l = k
f:
	return l
c:
	n = Fn1340(m, l1)
	a = m.M
	if base.F64_ne(n, float64(-1)) != 0 {
		g = n
		goto a
	}
	e = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		u = Fn4136(m)
		a = m.M
		k = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20184012
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < j {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = j + 1
	b = d
	goto b
}
func Fn5982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, d, k, e, f, g int32
	var l, h, c float64
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != 20184012 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	c = l
a:
	if base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>63)) != 0 {
		goto c
	}
	f = 20151784
d:
	g = f
e:
	return g
b:
	h = Fn1340(m, l1)
	a = m.M
	if base.F64_ne(h, float64(-1)) != 0 {
		c = h
		goto a
	}
	b = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = 20151768
	goto d
}
func Fn6012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, e, p, c, f, g, q, d, r, h, s, i, j, k int32
	var t, u, l, n int64
	var v, w, x, y, z float64
	o = m.G0
	b = o - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 20159388 {
		goto c
	}
	p = Fn2626(m, e, 20159388)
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
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
	j = 20151784
h:
	k = j
f:
	m.G0 = b + 16
	return k
d:
	c = Fn973(m, l1)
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
	Fn2143(m, c)
	a = m.M
b:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(b))) = w
	goto a
i:
	q = Fn4116(m)
	a = m.M
	if q != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	x = Fn1340(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = x
	goto a
g:
	j = 20151768
	goto h
}
func Fn6013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, o, c, f, g, p, d, q, h, r, i, j, k int32
	var s, t int64
	var u, v, w, x, y, l float64
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 20159388 {
		goto c
	}
	o = Fn2626(m, e, 20159388)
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
	q = *(*int32)(unsafe.Add(a, _consts[0]))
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
	j = 20151784
h:
	k = j
f:
	m.G0 = b + 16
	return k
d:
	c = Fn973(m, l1)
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
	Fn2143(m, c)
	a = m.M
b:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(b))) = v
	goto a
i:
	p = Fn4116(m)
	a = m.M
	if p != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	w = Fn1340(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = w
	goto a
g:
	j = 20151768
	goto h
}
func Fn6014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, e, p, c, f, g, q, d, r, h, s, i, j, k int32
	var t, u int64
	var v, w, x, l, n float64
	o = m.G0
	b = o - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 20159388 {
		goto c
	}
	p = Fn2626(m, e, 20159388)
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
	l = *(*float64)(unsafe.Add(a, uint32(b)+8))
	n = *(*float64)(unsafe.Add(a, uint32(b)))
	d = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
	if base.F64_ne(n, n)|base.F64_ne(l, l) != 0 {
		goto g
	}
	j = 20151784
h:
	k = j
f:
	m.G0 = b + 16
	return k
d:
	c = Fn973(m, l1)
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
	Fn2143(m, c)
	a = m.M
b:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(b))) = w
	goto a
i:
	q = Fn4116(m)
	a = m.M
	if q != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	x = Fn1340(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = x
	goto a
g:
	j = 20151768
	goto h
}
func Fn6018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, t, F, e, u, v, G, o, H, w, I, x, J, p, y int32
	var z, j, f, k, K, l, q, L, N, n, O, A, g, B, C int32
	var P, Q, D, r int64
	var R, S, T, d, h, U, V, W, i, X, s, c float64
	E = m.G0
	b = E - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 20159388 {
		goto f
	}
	F = Fn2626(m, t, 20159388)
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
	H = *(*int32)(unsafe.Add(a, _consts[0]))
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
	*(*int32)(unsafe.Add(a, _consts[100])) = J
	if base.F64_eq(h, h)&base.F64_eq(d, d) != 0 {
		goto j
	}
	c = base.F64_add(d, h)
a:
	K = 0
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	if q == K {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129]))) = L
	N = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131]))) = N + -1
	g = q
c:
	Fn2196(m, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g+8))) = c
	B = g
l:
	C = B
i:
	m.G0 = b + 16
	return C
g:
	e = Fn973(m, l1)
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
	Fn2143(m, e)
	a = m.M
d:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(b))) = S
	goto b
m:
	G = Fn4116(m)
	a = m.M
	if G != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto b
	}
	T = Fn1340(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = T
	goto b
j:
	D = base.I64_reinterpret_f64(h)
	p = base.I32_wrap_i64(int64(uint64(D) >> 32))
	y = base.I32_wrap_i64(D)
	if p+-1072693248|y == 0 {
		U = Fn12556(m, d)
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
	X = *(*float64)(unsafe.Add(a, uint32(j<<3)+uint32(_consts[132])))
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
	V = *(*float64)(unsafe.Add(a, uint32(j<<3)+uint32(_consts[133])))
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
	W = Fn12556(m, base.F64_abs(base.F64_div(d, h)))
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
	n = Fn2371(m, 16)
	a = m.M
	if n == 0 {
		O = Fn4136(m)
		a = m.M
		B = O
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20184012
	A = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < A {
		g = n
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = A + 1
	g = n
	goto c
}
func Fn6064(m *base.Module, l0 int32) {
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
		A = *(*int32)(unsafe.Add(a, _consts[17]))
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
		Fn12724(m, E)
		a = m.M
		Fn12724(m, D)
		a = m.M
		Fn12724(m, b)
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
		J = *(*int32)(unsafe.Add(a, _consts[17]))
		s = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = K + -1
	}
	L = *(*int32)(unsafe.Add(a, _consts[17]))
	t = L + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2374(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = w
		if w != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	return
}
func Fn6078(m *base.Module, l0 int32) {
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
		A = *(*int32)(unsafe.Add(a, _consts[17]))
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
		Fn12724(m, E)
		a = m.M
		Fn12724(m, D)
		a = m.M
		Fn12724(m, b)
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
		J = *(*int32)(unsafe.Add(a, _consts[17]))
		s = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = K + -1
	}
	L = *(*int32)(unsafe.Add(a, _consts[17]))
	t = L + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2374(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = w
		if w != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	return
}
func Fn6095(m *base.Module, l0 int32) {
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
		A = *(*int32)(unsafe.Add(a, _consts[17]))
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
		Fn12724(m, E)
		a = m.M
		Fn12724(m, D)
		a = m.M
		Fn12724(m, b)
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
		J = *(*int32)(unsafe.Add(a, _consts[17]))
		s = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = K + -1
	}
	L = *(*int32)(unsafe.Add(a, _consts[17]))
	t = L + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2374(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = w
		if w != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	return
}
func Fn6103(m *base.Module, l0 int32) {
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
		A = *(*int32)(unsafe.Add(a, _consts[17]))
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
		Fn12724(m, E)
		a = m.M
		Fn12724(m, D)
		a = m.M
		Fn12724(m, b)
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
		J = *(*int32)(unsafe.Add(a, _consts[17]))
		s = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = K + -1
	}
	L = *(*int32)(unsafe.Add(a, _consts[17]))
	t = L + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2374(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = w
		if w != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	return
}
func Fn6117(m *base.Module, l0 int32) {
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
		A = *(*int32)(unsafe.Add(a, _consts[17]))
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
		Fn12724(m, E)
		a = m.M
		Fn12724(m, D)
		a = m.M
		Fn12724(m, b)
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
		J = *(*int32)(unsafe.Add(a, _consts[17]))
		s = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = K + -1
	}
	L = *(*int32)(unsafe.Add(a, _consts[17]))
	t = L + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2374(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = w
		if w != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	return
}
func Fn6134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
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
	b = 0
a:
	return b
}
func Fn6148(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn1647(m, p)
	a = m.M
	m.G0 = b + 16
	return q
}
func Fn6185(m *base.Module, l0 int32) {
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
					Fn2143(m, b)
					a = m.M
				}
			}
		}
		Fn2364(m, l0)
		a = m.M
	}
	return
}
func Fn6202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, e, l, D, E, n, F, b, o, G, p, H, q, I, f, J int32
	var g, K, r, h, L, i, c, s, t, u, v, j, w, x, y, k int32
	var z, A, N, d, B, O int32
	C = m.G0
	e = C - 16
	m.G0 = e
	l = Fn1652(m, l1, e+12)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, E, 16902024)
	a = m.M
c:
	m.G0 = e + 16
	if l == -1 {
		goto d
	}
	n = l + -1
	if 43 < uint32(n) {
		b = 0
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[134])))
	b = F
e:
	if b == 0 {
		return 20199788
	}
	if b&3 == 0 {
		c = b
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if I != 0 {
		goto f
	}
	B = b - b
g:
	O = Fn3049(m, b, B, 0, 16798100, 0)
	a = m.M
	return O
d:
	o = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if p == o {
		q = o
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = H
h:
	if q != 0 {
		return 0
	}
	return 20199788
b:
	B = d - b
	goto g
a:
	s = c + -5
	t = c + -4
i:
	u = 4
	v = s + u
	j = t + u
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = j
		goto i
	}
	y = v
	k = j
j:
	z = 1
	A = y + z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N != 0 {
		y = A
		k = k + z
		goto j
	}
	d = A
	goto b
f:
	f = b + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if J == 0 {
		d = f
		goto b
	}
	g = b + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if K == 0 {
		d = g
		goto b
	}
	r = 3
	h = b + r
	if h&r == 0 {
		c = h
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if L == 0 {
		d = h
		goto b
	}
	i = b + 4
	if i&3 != 0 {
		d = i
		goto b
	}
	c = i
	goto a
}
func Fn6316(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, d, l, g, h, n, o, p, i, q, r, s, t int32
	var j, k int32
	_ = s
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
		p = *(*int32)(unsafe.Add(a, _consts[17]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
	s = Fn6317(m, l0)
	a = m.M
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn6323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, e, c, h, i, j, b, k, l, n, f, o, p, q int32
	_ = o
	if l2 == 2 {
		goto a
	}
	d = 2
	g = Fn4244(m, 16789872, l2, d, d)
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
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if c != 20199788 {
		goto c
	}
	f = 16921210
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16798665
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(b))) = 16789872
	o = Fn4102(m, k, 16849158, b)
	a = m.M
	m.G0 = b + 16
	return 0
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = Fn6324(m, l0, p, c)
	a = m.M
	return q
c:
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = *(*int32)(unsafe.Add(a, uint32(l+12)))
	f = n
	goto d
}
func Fn6342(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn4115(m, g, 16930702)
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
func Fn6368(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = b<<4 + 20253584
a:
	v = e
e:
	return v
f:
	if 1073741823 < uint32(b) {
		goto g
	}
	B = 0
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if h == B {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = D + -1
	Fn2196(m, h)
	a = m.M
	i = h
i:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = b
	s = 8
	*(*int32)(unsafe.Add(a, uint32(i+s))) = s
	e = i
	goto a
g:
	c = Fn2371(m, 20)
	a = m.M
	if c != 0 {
		goto j
	}
	F = Fn4136(m)
	a = m.M
	e = 0
	goto a
h:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		E = Fn4136(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	r = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = r + 1
k:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	t = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = t + 1
l:
	Fn2196(m, c)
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
func Fn6380(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, d, l, g, h, n, o, p, i, q, r, s, t int32
	var j, k int32
	_ = s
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
		p = *(*int32)(unsafe.Add(a, _consts[17]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
	s = Fn6381(m, l0)
	a = m.M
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn6440(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, g, b, e, h, i int32
	c = 4
	f = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(f+c)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if g == 0 {
		goto a
	}
	b = d + 16
c:
	e = *(*int32)(unsafe.Add(a, uint32(b+-12)))
	if e == 0 {
		goto b
	}
	h = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if h == 0 {
		goto b
	}
	return -1
a:
	return 0
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if i != 0 {
		b = b + 16
		goto c
	}
	goto a
	goto a
}
func Fn6443(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6451(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, ac, e, ad, ae, q, D, r, E, af, F, ag, f, G, ah, s int32
	var t, c, h, H, i, j, I, k, J, ai, K, g, aj, u, v, d int32
	var l, L, n, o, N, p, O, ak, P, Q, R, al, S, w, T, x int32
	var U, am, y, an, z, V, A, W, ao, X, Y, b, B, Z, ap, aa int32
	var ab int32
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch C + 1 {
	case 0:
		goto j
	default:
		b = 65535
	case 2:
		goto k
	case 3:
		goto l
	}
a:
	B = b & 65535
m:
	switch C + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		ab = 65535
	}
p:
	return ab & 65535
g:
	B = Y & 65535
	goto m
q:
	Q = 36
	R = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	al = *(*int32)(unsafe.Add(a, uint32(R+Q)))
	S = int32(uint32(e)>>8) << 3
	w = al + S
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if T == 0 {
		goto c
	}
	x = e & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	if uint32(x) < uint32(U) {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	if uint32(am) < uint32(x) {
		goto c
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(T+(x-U)<<1))))
	switch y + -65534 {
	case 0:
		b = y
		goto a
	case 1:
		goto c
	default:
		Y = y
		goto g
	}
b:
	b = 65535
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = aj << 16
	v = 0
	d = 23
	l = 46
r:
	L = *(*int32)(unsafe.Add(a, uint32(g+d<<3)))
	if uint32(L) <= uint32(u) {
		goto s
	}
	if base.B2i32(l == d) == 0 {
		n = v
		o = d
		goto h
	}
	p = l
e:
	O = g + p<<3
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if u != ak {
		goto b
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O+4))))
	if P != 65533 {
		b = P
		goto a
	}
	goto b
l:
	ag = 0
	f = *(*int32)(unsafe.Add(a, _consts[135]))
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if uint32(G+-65536) < 4294901761 {
		g = f
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = ah<<16 | G
	t = ag
	c = 23
	h = 46
t:
	H = *(*int32)(unsafe.Add(a, uint32(f+c<<3)))
	if uint32(H) <= uint32(s) {
		goto u
	}
	if base.B2i32(h == c) == 0 {
		i = t
		j = c
		goto i
	}
	k = h
f:
	J = f + k<<3
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if s != ai {
		g = f
		goto d
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J+4))))
	if K != 65533 {
		b = K
		goto a
	}
	g = f
	goto d
k:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e) < 65536 {
		goto q
	}
	if e&-65536 != 131072 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+48)))
	q = ae + int32(uint32(e)>>5)&2040
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if D == 0 {
		goto b
	}
	r = e & 255
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	if uint32(r) < uint32(E) {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	if uint32(af) < uint32(r) {
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D+(r-E)<<1))))
	if F == 65535 {
		goto b
	}
	b = F
	goto a
j:
	ac = *(*int32)(unsafe.Add(a, _consts[135]))
	g = ac
	goto d
v:
	k = I
	goto f
i:
	I = (j + i) >> 1
	if i != j {
		t = i
		c = I
		h = j
		goto t
	}
	goto v
u:
	if t == c {
		k = c
		goto f
	}
	if uint32(s) <= uint32(H) {
		k = c
		goto f
	}
	i = c
	j = h
	goto i
w:
	p = N
	goto e
h:
	N = (o + n) >> 1
	if n != o {
		v = n
		d = N
		l = o
		goto r
	}
	goto w
s:
	if v == d {
		p = d
		goto e
	}
	if uint32(u) <= uint32(L) {
		p = d
		goto e
	}
	n = d
	o = l
	goto h
c:
	an = *(*int32)(unsafe.Add(a, uint32(R+24)))
	z = an + S
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if V == 0 {
		b = 65535
		goto a
	}
	A = e & 255
	W = int32(*(*uint8)(unsafe.Add(a, uint32(z+4))))
	if uint32(A) < uint32(W) {
		b = 65535
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z+5))))
	if uint32(ao) < uint32(A) {
		b = 65535
		goto a
	}
	X = int32(*(*int16)(unsafe.Add(a, uint32(V+(A-W)<<1))))
	if X < 0 {
		b = 65535
		goto a
	}
	Y = X
	goto g
o:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap == 2 {
		goto x
	}
	aa = -1
y:
	ab = aa
	goto p
n:
	if B == 65534 {
		goto z
	}
	Z = -1
A:
	return Z & 65535
z:
	Z = -2
	goto A
x:
	aa = B
	goto y
}
func Fn6466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, ac, b, ad, ae, q, E, r, F, af, G, ag, f, H, ah, s int32
	var t, d, h, I, i, j, J, k, K, ai, L, g, aj, u, v, e int32
	var l, N, n, o, O, p, P, ak, Q, R, S, al, T, w, U, x int32
	var V, am, y, an, z, W, A, X, ao, Y, B, c, C, Z, ap, aa int32
	var ab int32
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch D + 1 {
	case 0:
		goto k
	default:
		c = 65535
	case 2:
		goto l
	case 3:
		goto m
	}
a:
	C = c & 65535
n:
	switch D + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		ab = 65535
	}
q:
	return ab & 65535
f:
	C = B & 65535
	goto n
c:
	R = 36
	S = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	al = *(*int32)(unsafe.Add(a, uint32(S+R)))
	T = int32(uint32(b)>>8) << 3
	w = al + T
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if U == 0 {
		goto d
	}
	x = b & 255
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	if uint32(x) < uint32(V) {
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	if uint32(am) < uint32(x) {
		goto d
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(U+(x-V)<<1))))
	switch y + -65534 {
	case 0:
		c = y
		goto a
	case 1:
		goto d
	default:
		B = y
		goto f
	}
r:
	switch b + -39708 {
	case 0:
		c = 65535
		goto a
	case 1:
		B = 64827
		goto f
	default:
		goto c
	}
b:
	c = 65535
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = aj << 16
	v = 0
	e = 23
	l = 46
s:
	N = *(*int32)(unsafe.Add(a, uint32(g+e<<3)))
	if uint32(N) <= uint32(u) {
		goto t
	}
	if base.B2i32(l == e) == 0 {
		n = v
		o = e
		goto i
	}
	p = l
g:
	P = g + p<<3
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if u != ak {
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P+4))))
	if Q != 65533 {
		c = Q
		goto a
	}
	goto b
m:
	ag = 0
	f = *(*int32)(unsafe.Add(a, _consts[135]))
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if uint32(H+-65536) < 4294901761 {
		g = f
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = ah<<16 | H
	t = ag
	d = 23
	h = 46
u:
	I = *(*int32)(unsafe.Add(a, uint32(f+d<<3)))
	if uint32(I) <= uint32(s) {
		goto v
	}
	if base.B2i32(h == d) == 0 {
		i = t
		j = d
		goto j
	}
	k = h
h:
	K = f + k<<3
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if s != ai {
		g = f
		goto e
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+4))))
	if L != 65533 {
		c = L
		goto a
	}
	g = f
	goto e
l:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b) < 65536 {
		goto w
	}
	if b&-65536 != 131072 {
		goto b
	}
	if b == 134047 {
		c = 65535
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+48)))
	q = ae + int32(uint32(b)>>5)&2040
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if E == 0 {
		goto b
	}
	r = b & 255
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	if uint32(r) < uint32(F) {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	if uint32(af) < uint32(r) {
		goto b
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E+(r-F)<<1))))
	if G == 65535 {
		goto b
	}
	c = G
	goto a
k:
	ac = *(*int32)(unsafe.Add(a, _consts[135]))
	g = ac
	goto e
w:
	if 24182 < b {
		goto x
	}
	if 22098 < b {
		goto y
	}
	if b == 20465 {
		c = 65535
		goto a
	}
	if b == 21085 {
		c = 65535
		goto a
	}
	if b != 21534 {
		goto c
	}
	c = 65535
	goto a
x:
	if 39707 < b {
		goto r
	}
	if b == 24183 {
		c = 65535
		goto a
	}
	if b == 30246 {
		c = 65535
		goto a
	}
	if b == 32363 {
		c = 65535
		goto a
	}
	goto c
y:
	if b == 22099 {
		c = 65535
		goto a
	}
	if b == 23032 {
		c = 65535
		goto a
	}
	if b != 23643 {
		goto c
	}
	c = 65535
	goto a
z:
	k = J
	goto h
j:
	J = (j + i) >> 1
	if i != j {
		t = i
		d = J
		h = j
		goto u
	}
	goto z
v:
	if t == d {
		k = d
		goto h
	}
	if uint32(s) <= uint32(I) {
		k = d
		goto h
	}
	i = d
	j = h
	goto j
A:
	p = O
	goto g
i:
	O = (o + n) >> 1
	if n != o {
		v = n
		e = O
		l = o
		goto s
	}
	goto A
t:
	if v == e {
		p = e
		goto g
	}
	if uint32(u) <= uint32(N) {
		p = e
		goto g
	}
	n = e
	o = l
	goto i
d:
	an = *(*int32)(unsafe.Add(a, uint32(S+24)))
	z = an + T
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if W == 0 {
		c = 65535
		goto a
	}
	A = b & 255
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z+4))))
	if uint32(A) < uint32(X) {
		c = 65535
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z+5))))
	if uint32(ao) < uint32(A) {
		c = 65535
		goto a
	}
	Y = int32(*(*int16)(unsafe.Add(a, uint32(W+(A-X)<<1))))
	if Y < 0 {
		c = 65535
		goto a
	}
	B = Y
	goto f
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap == 2 {
		goto B
	}
	aa = -1
C:
	ab = aa
	goto q
o:
	if C == 65534 {
		goto D
	}
	Z = -1
E:
	return Z & 65535
D:
	Z = -2
	goto E
B:
	aa = C
	goto C
}
func Fn6543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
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
	b = 0
a:
	return b
}
func Fn6589(m *base.Module, l0 int32) int32 {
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
func Fn6600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, f, d, e, g, a int32
	c = 0
	f = Fn6581(m, l0, l1, l2)
	b = m.M
	if f == c {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if l3 != 0 {
		goto b
	}
	if uint32(d+-983552) < 461 {
		a = c
		goto a
	}
b:
	e = 1
	if 480 < uint32(d+-983040) {
		a = e
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	a = e
a:
	return a
}
func Fn6620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, g, o, p, d, q, h, r, i, e, j, k, l, s, f int32
	var t, u, c int32
	_ = u
	n = m.G0
	b = n - 16
	m.G0 = b
	g = Fn1652(m, l1, b+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, p, 16902024)
	a = m.M
b:
	m.G0 = b + 16
	if g != -1 {
		goto c
	}
	d = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, e)
	a = m.M
	Fn12439(m)
	a = m.M
	j = Fn12343(m, g)
	a = m.M
	if j != 0 {
		goto e
	}
	k = 0
f:
	if e != 0 {
		goto g
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return c
e:
	*(*int32)(unsafe.Add(a, _consts[100])) = j
	k = -1
	goto f
h:
	l = 20199788
	if -1 < k {
		c = l
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[100]))
	if s == 15 {
		c = l
		goto a
	}
	f = 0
	t = *(*int32)(unsafe.Add(a, _consts[106]))
	u = Fn4138(m, t, f, f)
	a = m.M
	c = f
	goto a
g:
	Fn4780(m, e)
	a = m.M
	goto h
}
func Fn6639(m *base.Module, l0 int32) {
	a := m.M
	var l, b, e, c, f, d, n, g, h, o, p, q, i, r, s, t int32
	var j, k int32
	l = Fn2149(m, l0)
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
			q = *(*int32)(unsafe.Add(a, _consts[17]))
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, i, j, k, b int32
	c = 20199788
	e = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == -1 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, d)
	a = m.M
	Fn12439(m)
	a = m.M
	g = Fn12343(m, f)
	a = m.M
	if g != 0 {
		goto b
	}
	h = 0
c:
	if d != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
b:
	*(*int32)(unsafe.Add(a, _consts[100])) = g
	h = -1
	goto c
e:
	if -1 < h {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[100]))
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
	Fn4780(m, d)
	a = m.M
	goto e
}
func Fn6662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, o, c, e, p, f, q, g, d, r, h, i, j int32
	var s, t int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = Fn1652(m, l1, b+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		c = l
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, o, 16791302)
	a = m.M
	c = -1
b:
	m.G0 = b + 16
	if c != -1 {
		goto c
	}
	e = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, d)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(c+-4) < 4294967293 {
		i = 28
		goto a
	}
	h = Fn12377(m, r, c)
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
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[100])) = i
	j = -1
	goto e
g:
	if j <= -1 {
		goto h
	}
	return 20199788
f:
	Fn4780(m, d)
	a = m.M
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	t = m.T0[s].(func(*base.Module) int32)(m)
	a = m.M
	return t
}
func Fn6710(m *base.Module, l0 int32) {
	a := m.M
	var l, b, e, c, f, d, n, g, h, o, p, q, i, r, s, t int32
	var u, j, k int32
	_ = t
	l = Fn2149(m, l0)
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
			q = *(*int32)(unsafe.Add(a, _consts[17]))
			i = q + 3824
			r = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = r + -1
			s = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = s & 1
		}
		Fn3366(m, l0)
		a = m.M
		t = Fn6711(m, l0)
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, p, c, q, f, r, g, h, d, i, j, s, k, t, l int32
	var u, v, w, x, y, z, n, A, o int32
	_ = w
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = 20465120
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
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = Fn4102(m, v, 16924376, c)
	a = m.M
b:
	m.G0 = c + 16
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[25]))
		Fn4115(m, z, 17017778)
		a = m.M
		return y
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if 2 < uint32(n) {
		o = 0
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[137])))
	o = A
f:
	return o
}
func Fn6734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, p, c, q, g, r, h, i, e, j, k, s, l, t, n int32
	var u, v, w, x, y, z, d, o int32
	_ = w
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = 20465120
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
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = Fn4102(m, v, 16924376, c)
	a = m.M
b:
	m.G0 = c + 16
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[25]))
		Fn4115(m, z, 17017778)
		a = m.M
		return y
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if d == 0 {
		return 20199788
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
f:
	return d
}
func Fn6735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, p, c, q, g, r, h, i, e, j, k, s, l, t, n int32
	var u, v, w, x, y, z, d, o int32
	_ = w
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = 20465120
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
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = Fn4102(m, v, 16924376, c)
	a = m.M
b:
	m.G0 = c + 16
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[25]))
		Fn4115(m, z, 17017778)
		a = m.M
		return y
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if d == 0 {
		return 20199788
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
f:
	return d
}
func Fn6766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = f
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d == c {
		h = *(*int32)(unsafe.Add(a, _consts[86]))
		i = Fn12624(m, h)
		a = m.M
		Fn4722(m, i, 1, 16795346, 17038996, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = Fn2361(m, 12)
		a = m.M
		if b != 0 {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
			*(*int32)(unsafe.Add(a, uint32(b+8))) = g
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			*(*int32)(unsafe.Add(a, uint32(b+4))) = l2
			*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138]))) = b
			return 0
		}
		e = *(*int32)(unsafe.Add(a, _consts[0]))
		f = Fn1131(m, e)
		a = m.M
		return -1
	}
}
func Fn6856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, u, v, d, h, w, i, x, j, k, e, y, b, l int32
	var n, z, A, f, B, g, o, C, p, D, q, r int32
	s = m.G0
	c = s - 16
	m.G0 = c
	t = Fn1652(m, l1, c+12)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		d = t
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, v, 16791302)
	a = m.M
	d = -1
d:
	m.G0 = c + 16
	if d != -1 {
		k = d
		goto b
	}
	h = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if i == h {
		j = h
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = x
e:
	if j == 0 {
		k = -1
		goto b
	}
	return 0
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, e)
	a = m.M
	y = m.G0
	b = y - 32
	m.G0 = b
	l = Fn12345(m, k, b+8)
	a = m.M
	if l != 0 {
		f = l
		goto a
	}
	n = 59
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if z != 2 {
		f = n
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if A&36 != 0 {
		f = n
		goto a
	}
	g = 1
f:
	m.G0 = b + 32
	if e != 0 {
		goto g
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = f
	g = B
	goto f
h:
	if g != -1 {
		goto c
	}
	o = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if p == o {
		q = o
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = D
i:
	if q == 0 {
		goto c
	}
	return 0
g:
	Fn4780(m, e)
	a = m.M
	goto h
c:
	if g != 0 {
		goto j
	}
	r = 20151784
k:
	return r
j:
	r = 20151768
	goto k
}
func Fn6882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn4243(m, l1, l2, a, l3, 20472648, d, d, a, a, b+12)
	c = m.M
	if e == a {
		g = a
		goto c
	}
	f = e
b:
	i = *(*int32)(unsafe.Add(c, uint32(f)))
	j = Fn6805(m, i)
	c = m.M
	g = j
c:
	m.G0 = b + 16
	return g
}
func Fn6891(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = Fn2149(m, l0)
	a = m.M
	if e < 0 {
	} else {
		f = Fn2658(m, b, 74)
		a = m.M
		m.T0[f].(func(*base.Module, int32))(m, l0)
		a = m.M
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6927(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, b, i, j int32
	if l0 == 0 {
		i = *(*int32)(unsafe.Add(a, _consts[86]))
		j = Fn12624(m, i)
		a = m.M
		Fn4722(m, j, 1, 16952117, 17038996, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		c = 0
		e = Fn5114(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, _consts[139]))
		if base.B2i32(e == f) == 0 {
			b = c
		} else {
			g = *(*int32)(unsafe.Add(a, _consts[125]))
			if d != g {
				b = c
			} else {
				h = *(*int32)(unsafe.Add(a, _consts[140]))
				if h == 0 {
					b = c
				} else {
					*(*int32)(unsafe.Add(a, _consts[140])) = 0
					b = 1
				}
			}
		}
		return b
	}
}
func Fn6943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, h, o, p, b, q, r, s, d, e, t, i, u, j, f int32
	var k, v, l, g int32
	if uint32(l2) < 2 {
		goto c
	}
	c = 0
	n = Fn4244(m, 16789872, l2, c, 1)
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
	q = Fn1652(m, o, b+12)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		d = q
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, s, 16791302)
	a = m.M
	d = -1
d:
	m.G0 = b + 16
	if d != -1 {
		f = d
		goto b
	}
	e = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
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
	v = Fn5162(m, f)
	a = m.M
	if v < k {
		goto f
	}
	l = 20199788
g:
	g = l
a:
	return g
f:
	l = k
	goto g
}
func Fn7022(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2993(m, e)
	a = m.M
	n = Fn3064(m, e, 16957751, b)
	a = m.M
	if -1 < n {
		o = Fn3010(m, c+12)
		a = m.M
		f = o
	} else {
		Fn2997(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn7027(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn2371(m, 21)
	a = m.M
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20155376
	p = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < p {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = p + 1
e:
	Fn2196(m, e)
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
	t = 17038946
	u = 16
	v = d + u
	n = 0
	A = m.G0
	b = A - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	g = Fn4647(m, t, n)
	a = m.M
	if g < n {
		h = n
		goto a
	}
	if g != 0 {
		goto h
	}
	h = 20199788
a:
	m.G0 = b + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	w = 17038875
	o = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	i = Fn4647(m, w, o)
	a = m.M
	if i < o {
		j = o
		goto b
	}
	if i != 0 {
		goto i
	}
	j = 20199788
b:
	m.G0 = c + 16
	m.G0 = d + 32
	return j
c:
	s = r
	goto g
d:
	q = Fn4136(m)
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
		C = Fn4648(m, b+8, b+4)
		a = m.M
		h = C
		goto a
	}
	D = Fn4649(m, b+8, b+4, 0, g)
	a = m.M
	h = D
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	if i == 1 {
		G = Fn4648(m, c+8, c+4)
		a = m.M
		j = G
		goto b
	}
	H = Fn4649(m, c+8, c+4, 0, i)
	a = m.M
	j = H
	goto b
}
func Fn7034(m *base.Module, l0 int32) {
	a := m.M
	var e, b, c, d, f, g int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if e == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if b == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < c {
			} else {
				d = c + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = d
				if d != 0 {
				} else {
					Fn2143(m, b)
					a = m.M
				}
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(f+160)))
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn7064(m *base.Module, l0 int32) {
	a := m.M
	var e, b, c, d, f, g int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if e == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		if b == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < c {
			} else {
				d = c + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = d
				if d != 0 {
				} else {
					Fn2143(m, b)
					a = m.M
				}
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(f+160)))
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn7119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, e, f, o, G, c, H, g, h, I, J, p, b, q, j int32
	var r, s, t, i, K, L, k, u, v, w, x, y, z, l, A, N int32
	var B, O, n, C, D, P, E int32
	F = m.G0
	d = F - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	o = 1
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	H = 0
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	if h == H {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))) = J + -1
	Fn2196(m, h)
	a = m.M
	b = h
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	q = o
	j = b + 16
	r = 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + 4
	t = 1
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	if r&t != 0 {
		k = t
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(i+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+85))))
	k = int32(uint32(L&64) >> 6)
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
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	l = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	A = b + -4
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | N&3
	B = w + 3824
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	n = b
a:
	m.G0 = c + 16
	E = n
i:
	m.G0 = d + 16
	return E
c:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
j:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
k:
	P = Fn2573(m, e, f)
	a = m.M
	E = P
	goto i
b:
	n = 0
	goto a
d:
	p = Fn4221(m, 20217248, o)
	a = m.M
	if p != 0 {
		b = p
		goto e
	}
	goto b
	goto b
}
func Fn7125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, f, o, c, b, p, g, q, r, s, j, k, t, d, l int32
	var n, e int32
	h = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144])))
	if i != 0 {
		c = i
		goto b
	}
	f = Fn1775(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144]))) = f
	if f != 0 {
		c = f
		goto b
	}
	Fn4126(m)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144])))
	c = o
b:
	if c == 0 {
		e = h
		goto a
	}
	b = Fn3352(m, 20229336, l1, 0)
	a = m.M
	if b == 0 {
		e = h
		goto a
	}
	p = 20286676
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if q&32 != 0 {
		goto d
	}
	if g == 20194384 {
		goto e
	}
	r = Fn2626(m, g, 20194384)
	a = m.M
	if r == 0 {
		goto f
	}
e:
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, s, 16792923)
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
	Fn2143(m, b)
	a = m.M
	e = d
a:
	return e
d:
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = j + 1
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
h:
	t = Fn1791(m, c, p, b)
	a = m.M
	d = t
	goto c
f:
	Fn4146(m, 16961811, 2799)
	a = m.M
	d = -1
	goto c
}
func Fn7130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, g, c, j, h, k, b, d, l, n, o, e int32
	var p int64
	f = 0
	i = m.G0
	g = 16
	c = i - g
	m.G0 = c
	p = *(*int64)(unsafe.Add(a, uint32(l0+g)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = 20217248
	h = 17040195
	k = m.G0
	b = k - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn4647(m, h, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			l = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
			if d != 1 {
				o = Fn4649(m, b+8, b+4, 0, d)
				a = m.M
				e = o
			} else {
				n = Fn4648(m, b+8, b+4)
				a = m.M
				e = n
			}
		} else {
			e = 20199788
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn7136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, t, c, u, I, k, v, J, K, L, N, f, O, j, w, x int32
	var d, e, P, Q, y, R, S, T, U, V, W, z, A, l, B, C int32
	var D, n, o, X, Y, E, F, g, Z, p, aa, b, ab, ac, ad, q int32
	var ae, r, s, af, h, ag, ah, i, G int32
	var ai int64
	H = m.G0
	t = 16
	c = H - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	u = 1
	I = m.G0
	k = I - t
	m.G0 = k
	v = 4
	J = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&v != 0 {
		goto c
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, N, 16925457)
	a = m.M
	g = L
a:
	m.G0 = k + 16
	if g != 0 {
		goto d
	}
	G = 0
e:
	m.G0 = c + 16
	return G
d:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	ab = Fn4864(m, Z, b+24, p)
	a = m.M
	if ab == -1 {
		i = p
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ac = Fn4893(m, ai, b+32)
	a = m.M
	if ac != 0 {
		i = p
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q = ad + 1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = ae + 1900
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l0 != 20476976 {
		goto f
	}
	af = Fn6952(m, r, q, s, 20476976)
	a = m.M
	i = af
b:
	m.G0 = b + 80
	G = i
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	O = Fn4244(m, 16875766, f, u, u)
	a = m.M
	if O == 0 {
		g = 0
		goto a
	}
	j = 1
	if f < j {
		g = j
		goto a
	}
	w = f & 3
	if uint32(f) < 4 {
		B = 0
		C = c
		goto g
	}
	x = 0
	d = l1 + 28
	e = c
h:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	y = 4
	R = *(*int32)(unsafe.Add(a, uint32(e+y)))
	S = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	T = *(*int32)(unsafe.Add(a, uint32(e+8)))
	U = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	V = *(*int32)(unsafe.Add(a, uint32(e+12)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	z = 16
	A = e + z
	l = x + y
	if f&2147483644 != l {
		x = l
		d = d + z
		e = A
		goto h
	}
	if w == 0 {
		g = j
		goto a
	}
	B = l
	C = A
g:
	D = w
	n = B<<2 + l1 + 16
	o = C
i:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	E = 4
	F = D + -1
	if F != 0 {
		D = F
		n = n + E
		o = o + E
		goto i
	}
	g = j
	goto a
f:
	if l0 == 20479068 {
		h = 0
		ag = Fn6953(m, r, q, s, h, h, h, h, 20199788, h, 20479068)
		a = m.M
		i = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	ah = Fn866(m, l0, 16899128, b)
	a = m.M
	i = ah
	goto b
}
func Fn7203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = Fn7192(m, l0, l1)
	a = m.M
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
		return l0
	}
	return 0
}
func Fn7233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[146]))
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = h
a:
	return b
}
func Fn7234(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g int32
	c = l0 + 32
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, _consts[147]))
	g = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	return g
}
func Fn7237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, d, e, i, j, f, c, k, l int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	if d != 0 {
		e = d
	} else {
		e = 20199788
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = 0
	j = m.G0
	f = 16
	c = j - f
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn874(m, k, i, h, b)
	a = m.M
	m.G0 = c + f
	m.G0 = b + 16
	return l
}
func Fn7245(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 17031320
	o = m.G0
	b = o - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = Fn4647(m, i, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
			if d != 1 {
				r = Fn4649(m, b+8, b+4, 0, d)
				a = m.M
				e = r
			} else {
				q = Fn4648(m, b+8, b+4)
				a = m.M
				e = q
			}
		} else {
			e = 20199788
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn7258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, v, w, i, x, b, c, j, k, d, y, z, A, l, n, B int32
	var e, f, C, D, E, o, p, F, g, q, r, s, t, u int32
	h = Fn12684(m, l2)
	a = m.M
	if -1 < h {
		goto f
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, w, 16901505)
	a = m.M
	b = v
g:
	if b == 0 {
		return -1
	}
	c = Fn1647(m, l3)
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
	Fn2143(m, b)
	a = m.M
a:
	return -1
f:
	i = 0
	x = Fn3049(m, l2, h, 1, i, i)
	a = m.M
	b = x
	goto g
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if y&32 != 0 {
		goto i
	}
	if d == 20194384 {
		goto j
	}
	z = Fn2626(m, d, 20194384)
	a = m.M
	if z == 0 {
		goto k
	}
j:
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, A, 16792923)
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
	Fn2143(m, b)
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
	Fn2143(m, c)
	a = m.M
d:
	return q
l:
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if C&32 != 0 {
		goto n
	}
	if f == 20194384 {
		goto o
	}
	D = Fn2626(m, f, 20194384)
	a = m.M
	if D == 0 {
		goto p
	}
o:
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, E, 16792923)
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
	B = Fn1791(m, l0, b, c)
	a = m.M
	e = B
	goto b
k:
	Fn4146(m, 16961811, 2799)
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
	F = Fn1791(m, l1, c, b)
	a = m.M
	g = F
	goto e
p:
	Fn4146(m, 16961811, 2799)
	a = m.M
	g = -1
	goto e
}
func Fn7341(m *base.Module, l0 int32, l1 int32) int32 {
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
					Fn2143(m, b)
					a = m.M
				}
			}
		}
		return 20199788
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, h, 16948083)
	a = m.M
	return g
}
func Fn7410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < c {
		f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		g = Fn2166(m, f, 20287388)
		a = m.M
		return g
	}
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[14]))
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == d {
		Fn4115(m, b, 16801249)
		a = m.M
		return 0
	}
	Fn4115(m, b, 16955244)
	a = m.M
	return 0
}
func Fn7411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < c {
		f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		g = Fn2166(m, f, 20296084)
		a = m.M
		return g
	}
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[14]))
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == d {
		Fn4115(m, b, 16801249)
		a = m.M
		return 0
	}
	Fn4115(m, b, 16955244)
	a = m.M
	return 0
}
func Fn7412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < c {
		f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		g = Fn2166(m, f, 20295692)
		a = m.M
		return g
	}
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[14]))
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == d {
		Fn4115(m, b, 16801249)
		a = m.M
		return 0
	}
	Fn4115(m, b, 16955244)
	a = m.M
	return 0
}
func Fn7468(m *base.Module, l0 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[14]))
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e < f {
		Fn4115(m, c, 16955208)
		a = m.M
		return b
	}
	Fn4115(m, c, 16801249)
	a = m.M
	return b
}
func Fn7493(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e, f, g int32
	var h, i int64
	d = m.G0
	c = 32
	b = d - c
	m.G0 = b
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	i = *(*int64)(unsafe.Add(a, uint32(l0+12)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = i
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(f)
	g = Fn1660(m, b, 21, 1, 0)
	a = m.M
	m.G0 = b + c
	return g
}
func Fn7505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, u, v, w, b, x, f, g, y, z, d, A, k, h int32
	var l, n, c, B, o, p, i, j, q, e int32
	_, _ = A, B
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(0 < r) {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, t, 16801249)
		a = m.M
		return s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != 0 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, w, 16955208)
		a = m.M
		return v
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if 1029 < uint32(b+5) {
		goto b
	}
	e = b<<4 + 20253584
a:
	return e
b:
	if 2147483646 < uint32(b+1073741823) {
		goto c
	}
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if g == x {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = z + -1
	Fn2196(m, g)
	a = m.M
	h = g
e:
	l = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ l - l
	n = 8
	*(*int32)(unsafe.Add(a, uint32(h+n))) = int32(uint32(b)>>30)&2 | n
	e = h
	goto a
c:
	c = Fn2371(m, 20)
	a = m.M
	if c != 0 {
		goto f
	}
	B = Fn4136(m)
	a = m.M
	e = 0
	goto a
d:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		A = Fn4136(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	k = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = k + 1
g:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto e
f:
	o = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = p + 1
h:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ o - o
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	q = int32(uint32(j) >> 30)
	if q != 0 {
		i = i + 4
		j = q
		goto i
	}
	e = c
	goto a
}
func Fn7507(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[14]))
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e < f {
		Fn4115(m, c, 16955208)
		a = m.M
		return b
	}
	Fn4115(m, c, 16801249)
	a = m.M
	return b
}
func Fn7522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, u, v, w, b, x, f, g, y, z, d, A, k, h int32
	var l, n, c, B, o, p, i, j, q, e int32
	_, _ = A, B
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if !(0 < r) {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, t, 16801249)
		a = m.M
		return s
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if u != 0 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, w, 16926888)
		a = m.M
		return v
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 1029 < uint32(b+5) {
		goto b
	}
	e = b<<4 + 20253584
a:
	return e
b:
	if 2147483646 < uint32(b+1073741823) {
		goto c
	}
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if g == x {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = z + -1
	Fn2196(m, g)
	a = m.M
	h = g
e:
	l = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ l - l
	n = 8
	*(*int32)(unsafe.Add(a, uint32(h+n))) = int32(uint32(b)>>30)&2 | n
	e = h
	goto a
c:
	c = Fn2371(m, 20)
	a = m.M
	if c != 0 {
		goto f
	}
	B = Fn4136(m)
	a = m.M
	e = 0
	goto a
d:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		A = Fn4136(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	k = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = k + 1
g:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto e
f:
	o = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = p + 1
h:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ o - o
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	q = int32(uint32(j) >> 30)
	if q != 0 {
		i = i + 4
		j = q
		goto i
	}
	e = c
	goto a
}
func Fn7628(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f == 0 {
	} else {
		Fn3366(m, l0)
		a = m.M
	}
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, n, c, o, d, p, f, q, g, e, h, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn1652(m, l1, b+12)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l == 0 {
		c = k
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, n, 16791302)
	a = m.M
	c = -1
b:
	m.G0 = b + 16
	if c == -1 {
		goto c
	}
	if 127 < uint32(c) {
		e = 0
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[148]))))
	e = base.B2i32(o&3 != 0)
a:
	if e != 0 {
		goto d
	}
	h = 20151784
e:
	i = h
f:
	return i
c:
	d = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if f == d {
		g = d
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	g = q
g:
	if g != 0 {
		i = d
		goto f
	}
	e = d
	goto a
d:
	h = 20151768
	goto e
}
func Fn7656(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, c, d, j, k, l, n, o, e, f, g, h int32
	b = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	c = Fn2164(m, i)
	a = m.M
	if c == b {
		h = b
	} else {
		d = l0 + 40
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = Fn4702(m, l0+44, j<<2)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		e = k ^ l ^ n ^ o ^ c
		f = -2
		if uint32(e) < uint32(f) {
			g = e
		} else {
			g = f
		}
		h = g
	}
	return h
}
func Fn7685(m *base.Module, l0 int32) int32 {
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
	f = Fn2361(m, 24)
	a = m.M
	if f != 0 {
		b = f
		goto b
	}
	return 0
}
func Fn7710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, i, e, f, j, c, h, b int32
	d = 20199788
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
func Fn7748(m *base.Module, l0 int32) int32 {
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
	Fn4674(m, f)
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
		o = Fn4594(m, b, -1, 1)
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
	Fn4673(m, b, 1904, b)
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
	Fn4733(m, 16897054, 16955051)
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
func Fn7751(m *base.Module, l0 int32) {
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
	B = *(*int32)(unsafe.Add(a, _consts[17]))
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
	g = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if g != 0 {
		goto f
	}
	q = 1
g:
	*(*uint8)(unsafe.Add(a, _consts[149])) = uint8(q)
	if g == 0 {
		goto h
	}
	F = Fn4594(m, 20245112, -1, 0)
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
	d = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	H = base.B2i32(d == 1)
	if d == 1 {
		goto j
	}
	v = d
k:
	*(*uint8)(unsafe.Add(a, _consts[149])) = uint8(v)
	if d == 1 {
		goto l
	}
	Fn4610(m, 20245112)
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
	L = Fn5112(m, K)
	a = m.M
	if L == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[86]))
	O = Fn12645(m, 17056884, 39, 1, N)
	a = m.M
a:
	Fn2360(m, b)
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
	Fn2143(m, c)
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
func Fn7754(m *base.Module, l0 int32, l1 int32) int32 {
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
		z = Fn4594(m, b, -1, 1)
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
	Fn4673(m, b, 1904, b)
	a = m.M
b:
	if 1024 < uint64(d) {
		goto j
	}
	g = base.I32_wrap_i64(d)<<4 + 20253584
a:
	return g
d:
	r = l
	goto e
f:
	s = 0
	goto g
c:
	Fn4733(m, 16897054, 16955051)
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
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if j == C {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))) = E + -1
	Fn2196(m, j)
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
	n = Fn1645(m, x)
	a = m.M
	if n != 0 {
		goto s
	}
	g = 0
	goto a
o:
	f = Fn2371(m, 16)
	a = m.M
	if f == 0 {
		F = Fn4136(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20190420
	v = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = v + 1
t:
	Fn2196(m, f)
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
func Fn7758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, d, h, i, e int32
	b = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+37))))
	if g == 1 {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		d = c + 38
		h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		if h != 4 {
			i = Fn4603(m, d, 4154, c)
			a = m.M
			if i == -1 {
				e = 0
			} else {
				e = 20151768
			}
			return e
		}
		return 20151768
	}
	return 20151784
}
func Fn7759(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, d, l, g, h, n, o, p, i, q, r, b, s, j int32
	var k int32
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
		p = *(*int32)(unsafe.Add(a, _consts[17]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
	Fn3366(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
	} else {
		k = j + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		if k != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7760(m *base.Module, l0 int32) int32 {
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
		d = 16955107
	} else {
		d = 16955042
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	k = m.G0
	c = k - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	e = c + 12
	Fn2993(m, e)
	a = m.M
	l = Fn3064(m, e, 16998875, b)
	a = m.M
	if -1 < l {
		n = Fn3010(m, c+12)
		a = m.M
		f = n
	} else {
		Fn2997(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn7771(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, d, l, g, h, n, o, p, i, q, r, b, s, j int32
	var k int32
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
		p = *(*int32)(unsafe.Add(a, _consts[17]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
	Fn3366(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
	} else {
		k = j + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		if k != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7783(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
	} else {
		Fn3366(m, l0)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		if d != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7784(m *base.Module, l0 int32) {
	a := m.M
	var C, i, g, j, h, D, k, l, E, F, G, n, H, I, o, b int32
	var p, q, r, c, s, t, u, d, v, w, x, e, y, z, f, J int32
	var A, B int32
	C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if C == 0 {
	} else {
		Fn3366(m, l0)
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
		G = *(*int32)(unsafe.Add(a, _consts[17]))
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
				Fn2143(m, b)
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
				Fn2143(m, c)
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
				Fn2143(m, d)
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
				Fn2143(m, e)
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
			Fn2143(m, f)
			a = m.M
		}
	}
	return
}
func Fn7813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, e, j, k, h, f, i, l, n, d, o, p, q, r, s int32
	var b, v, w, x, t, u int32
	g = 0
	c = Fn3051(m, 16921918)
	a = m.M
	if c == g {
		b = g
		goto a
	}
	e = Fn3051(m, 16922187)
	a = m.M
	if e != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		b = g
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	h = 0
	if k == h {
		s = h
		goto c
	}
	b = h
a:
	if b == 0 {
		return 0
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = Fn859(m, w, b, l1, v)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	return x
c:
	Fn2143(m, c)
	a = m.M
	b = s
	goto a
f:
	f = Fn4395(m, c)
	a = m.M
	if f != 0 {
		goto g
	}
	d = 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto e
	}
	Fn2143(m, e)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		b = d
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		b = d
		goto a
	}
	s = d
	goto c
g:
	i = Fn2166(m, f, e)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = i
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		d = i
		goto b
	}
	Fn2143(m, f)
	a = m.M
	d = i
	goto b
}
func Fn7833(m *base.Module, l0 int32) int32 {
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
	if l == 20199196 {
		goto b
	}
	v = Fn2626(m, l, 20199196)
	a = m.M
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, w, 16924663)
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
	if o == 20199196 {
		goto d
	}
	C = Fn2626(m, o, 20199196)
	a = m.M
	if C != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, D, 16924663)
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
	if q == 20199196 {
		goto f
	}
	J = Fn2626(m, q, 20199196)
	a = m.M
	if J != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, K, 16924663)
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
	if s == 20199196 {
		goto h
	}
	R = Fn2626(m, s, 20199196)
	a = m.M
	if R != 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, S, 16924663)
	a = m.M
	k = -1
i:
	m.G0 = e + 16
	f = k >> 31
a:
	return f
b:
	n = Fn2104(m, l0)
	a = m.M
	if n == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[2]))
		y = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b))) = y
		z = Fn4102(m, x, 16965560, b)
		a = m.M
		h = -1
		goto c
	}
	A = Fn1869(m, n, 16907248, 20229336)
	a = m.M
	h = A
	goto c
d:
	p = Fn2104(m, l0)
	a = m.M
	if p == 0 {
		E = *(*int32)(unsafe.Add(a, _consts[2]))
		F = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c))) = F
		G = Fn4102(m, E, 16965560, c)
		a = m.M
		i = -1
		goto e
	}
	H = Fn1869(m, p, 16919620, 20229336)
	a = m.M
	i = H
	goto e
f:
	r = Fn2104(m, l0)
	a = m.M
	if r == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[2]))
		N = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = N
		O = Fn4102(m, L, 16965560, d)
		a = m.M
		j = -1
		goto g
	}
	P = Fn1869(m, r, 16919103, 20229792)
	a = m.M
	j = P
	goto g
h:
	t = Fn2104(m, l0)
	a = m.M
	if t == 0 {
		T = *(*int32)(unsafe.Add(a, _consts[2]))
		U = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(e))) = U
		V = Fn4102(m, T, 16965560, e)
		a = m.M
		k = -1
		goto i
	}
	W = Fn1869(m, t, 16919077, 20230004)
	a = m.M
	k = W
	goto i
}
func Fn7937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, b, d int32
	if l2 == 2 {
		goto a
	}
	c = 2
	e = Fn4244(m, 16964696, l2, c, c)
	a = m.M
	if e == 0 {
		return 0
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == g {
		goto b
	}
	b = 20151784
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
d:
	return b
b:
	b = 20151768
	goto c
}
func Fn7938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, b, d int32
	if l2 == 2 {
		goto a
	}
	c = 2
	e = Fn4244(m, 16790318, l2, c, c)
	a = m.M
	if e == 0 {
		return 0
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == g {
		goto b
	}
	b = 20151768
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
d:
	return b
b:
	b = 20151784
	goto c
}
func Fn7998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, f, q, J, c, K, r, j, i, s, L, g, N, t, h, u int32
	var v, w, x, y, n, d, z, O, A, B, C, D, E, F, o, e int32
	var P, G, p, Q, b, k, R, S, T, l, H int32
	I = m.G0
	f = I - 16
	m.G0 = f
	q = l0 + 8
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	c = Fn2566(m, J)
	a = m.M
	if c != 0 {
		goto g
	}
	e = 0
a:
	if e != 0 {
		goto h
	}
	H = 0
i:
	m.G0 = f + 16
	return H
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	G = 16986717
	p = 0
	Q = m.G0
	b = Q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	k = Fn4647(m, G, p)
	a = m.M
	if k < p {
		l = p
		goto b
	}
	if k != 0 {
		goto j
	}
	l = 20199788
b:
	m.G0 = b + 16
	H = l
	goto i
g:
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(1 <= K) {
		e = c
		goto a
	}
	r = 0
	j = 16
	i = r
	s = r
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = *(*int32)(unsafe.Add(a, uint32(L+j)))
	N = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if N != 20217248 {
		goto l
	}
	if i != 0 {
		h = i
		goto m
	}
	t = Fn3051(m, 17023593)
	a = m.M
	if t == 0 {
		goto c
	}
	h = t
m:
	u = Fn3161(m, h, g)
	a = m.M
	if u != 0 {
		n = u
		d = h
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x <= 1073741823 {
		goto n
	}
	e = 0
	goto a
e:
	e = o
	goto a
f:
	Fn2143(m, F)
	a = m.M
	o = E
	goto e
n:
	C = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	D = 0
	if C != 0 {
		o = D
		goto e
	}
	E = D
	F = c
	goto f
o:
	if d != 0 {
		goto p
	}
	e = c
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c+j))) = n
	z = s + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z < O {
		j = j + 4
		i = d
		s = z
		goto k
	}
	goto o
l:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		n = g
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	n = g
	d = i
	goto d
p:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(A <= 1073741823) {
		e = c
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		o = c
		goto e
	}
	E = c
	F = d
	goto f
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if k == 1 {
		S = Fn4648(m, b+8, b+4)
		a = m.M
		l = S
		goto b
	}
	T = Fn4649(m, b+8, b+4, 0, k)
	a = m.M
	l = T
	goto b
}
func Fn8008(m *base.Module, l0 int32, l1 int32) int32 {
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
		t = Fn2573(m, e, d)
		a = m.M
		l = t
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		i = 17038845
		h = 0
		p = m.G0
		b = p - 16
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
		f = Fn4647(m, i, h)
		a = m.M
		if f < h {
			g = h
		} else {
			if f != 0 {
				q = *(*int32)(unsafe.Add(a, uint32(b)+12))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
				if f != 1 {
					s = Fn4649(m, b+8, b+4, 0, f)
					a = m.M
					g = s
				} else {
					r = Fn4648(m, b+8, b+4)
					a = m.M
					g = r
				}
			} else {
				g = 20199788
			}
		}
		m.G0 = b + 16
		l = g
	}
	m.G0 = c + 16
	return l
}
func Fn8009(m *base.Module, l0 int32) {
	a := m.M
	var b, j, h, k, i, G, l, n, H, I, J, o, K, L, p, c int32
	var q, r, s, d, t, u, v, e, w, x, y, f, z, A, B, g int32
	var C, D, N, E, F int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = l0 + -8
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 0 {
	} else {
		k = -4
		i = l0 + k
		G = *(*int32)(unsafe.Add(a, uint32(i)))
		l = G & k
		*(*int32)(unsafe.Add(a, uint32(l))) = h
		n = h + 4
		H = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = H&3 | l
		I = 0
		*(*int32)(unsafe.Add(a, uint32(j))) = I
		J = *(*int32)(unsafe.Add(a, _consts[17]))
		o = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = K + -1
		L = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = L & 1
	}
	p = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	s = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = u
			if u != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	v = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = x
			if x != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	y = l0 + 20
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = A
			if A != 0 {
			} else {
				Fn2143(m, f)
				a = m.M
			}
		}
	}
	B = l0 + 24
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = D
			if D != 0 {
			} else {
				Fn2143(m, g)
				a = m.M
			}
		}
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
	} else {
		F = E + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = F
		if F != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn8060(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	if uint32(l0) < 65 {
		b = l0 << 2
		c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
		if c != 0 {
			m.T0[c].(func(*base.Module, int32))(m, l0)
			a = m.M
			return 0
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
		m.T0[d].(func(*base.Module, int32))(m, l0)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 28
	return -1
}
func Fn8061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	if uint32(l0) < 65 {
		switch l0 + -9 {
		case 0, 10:
			*(*int32)(unsafe.Add(a, _consts[100])) = 28
			return 1914
		default:
			b = l0 << 2
			c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = l1
			return c
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[100])) = 28
		return 1914
	}
}
func Fn8069(m *base.Module) int64 {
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
	k = *(*int32)(unsafe.Add(a, _consts[114]))
	e = Fn12341(m, k, 1, c+8)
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
		*(*int32)(unsafe.Add(a, _consts[100])) = e
	}
	m.G0 = c + 16
	l = 0
	q = *(*int64)(unsafe.Add(a, _consts[152]))
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, _consts[153]))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	return base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(r-q), float64(1e+09)), base.F64_convert_i32_s(n)), base.F64_convert_i32_s(o)))
}
func Fn8099(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, b, h int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143]))) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[142]))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+2872)) = 19565960
	*(*int32)(unsafe.Add(a, uint32(l0)+2860)) = 19565940
	*(*int32)(unsafe.Add(a, uint32(l0)+2848)) = 19565920
	*(*int32)(unsafe.Add(a, uint32(l0)+2864)) = l0 + 2684
	*(*int32)(unsafe.Add(a, uint32(l0)+2852)) = l0 + 2440
	*(*int32)(unsafe.Add(a, uint32(l0)+2840)) = l0 + 148
	d = c
	for {
		e = l0 + d
		f = 0
		*(*uint16)(unsafe.Add(a, uint32(e+152))) = uint16(f)
		*(*uint16)(unsafe.Add(a, uint32(e+148))) = uint16(f)
		g = d + 8
		if g != 1144 {
			d = g
			continue
		}
		break
		break
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[128]))) = 0
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = b
	return
}
func Fn8191(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn8201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			Fn8202(m, l1, l2, g, g, f, int64(uint64(d&(f^-1))>>63)+h, b)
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
func Fn8307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = 0
	if l0 == b {
		d = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0+308)))
		if e == 0 {
			d = b
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			if c == 0 {
				d = b
			} else {
				if l1 == 0 {
				} else {
					*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_s(e - c)
				}
				if l2 == 0 {
				} else {
					f = *(*int32)(unsafe.Add(a, uint32(l0+28)))
					*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_s(f - c)
				}
				d = c
			}
		}
	}
	return d
}
func Fn8308(m *base.Module, l0 int32) int64 {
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
func Fn8309(m *base.Module, l0 int32) int32 {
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
func Fn8310(m *base.Module, l0 int32) int64 {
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
func Fn8311(m *base.Module, l0 int32) int32 {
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
func Fn8350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, e, f, d, g int32
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = base.B2i32(uint32(l2) <= uint32(c-b))
	if uint32(l2) <= uint32(c-b) {
		goto b
	}
	f = Fn8250(m, l0)
	a = m.M
	if f != 0 {
		goto a
	}
c:
	return e
b:
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, b, l1, l2)
d:
	d = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g + l2
	goto c
}
func Fn8366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 3
		goto b
	default:
	case 3, 26:
		a = 4
		b = 4480
		goto a
	}
	c = -1
	d = 4479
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
func Fn8373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	return 2
d:
	return 56
c:
	return 55
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	b = -1
	goto a
}
func Fn8374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 3
		goto b
	default:
	case 12:
		a = 5
		b = 4493
		goto a
	}
	c = -1
	d = 4479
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
func Fn8375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 3
		goto b
	default:
	case 12:
		a = 6
		b = 4486
		goto a
	}
	c = -1
	d = 4479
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
func Fn8376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		a = 4494
		b = d
		goto a
	}
	e = -1
	f = 4479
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
	a = 4495
	b = 9
	goto a
}
func Fn8377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 33
		goto b
	default:
	case 3, 26:
		a = 34
		b = 4496
		goto a
	}
	c = -1
	d = 4479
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
func Fn8378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 39
		goto b
	default:
	case 3, 26:
		a = 40
		b = 4497
		goto a
	}
	c = -1
	d = 4479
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
func Fn8381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		b = 4484
		goto a
	}
	c = -1
	d = 4479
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
	b = 4485
	goto a
}
func Fn8388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 11
		goto b
	default:
	case 12:
		a = 13
		b = 4509
		goto a
	}
	c = -1
	d = 4479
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
func Fn8389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 11
		goto b
	default:
	case 12:
		a = 14
		b = 4500
		goto a
	}
	c = -1
	d = 4479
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
func Fn8390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	c = -1
d:
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e != 0 {
		goto e
	}
	b = 4482
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	return f
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	return d
e:
	b = 4484
	goto f
}
func Fn8391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 11
		goto b
	default:
	case 12:
		a = 13
		b = 4510
		goto a
	}
	c = -1
	d = 4479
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
func Fn8392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 11
		goto b
	default:
	case 12:
		a = 14
		b = 4507
		goto a
	}
	c = -1
	d = 4479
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
func Fn8393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var d, e, h, i, f, a, b, g int32
	switch l1 + -15 {
	case 0:
		g = 11
		goto b
	default:
	case 2:
		goto c
	}
	d = -1
	e = 4479
	if l1 != 28 {
		a = d
		b = e
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	if h != 0 {
		a = d
		b = e
		goto a
	}
	return 59
b:
	return g
a:
	*(*int32)(unsafe.Add(c, uint32(l0))) = b
	g = a
	goto b
c:
	i = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	if i != 0 {
		goto d
	}
	f = 4482
e:
	a = 15
	b = f
	goto a
d:
	f = 4484
	goto e
}
func Fn8395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	b = -1
a:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4482
	c = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	return 0
}
func Fn8396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 0
		goto b
	default:
	case 10:
		a = 58
		b = 4482
		goto a
	}
	c = -1
	d = 4479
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
func Fn8398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b int32
	switch l1 + -15 {
	case 0:
		b = 11
		goto a
	default:
	case 3:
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 11
	return 16
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	b = -1
	goto a
}
func Fn8400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 33
		goto b
	default:
	case 3, 4, 26:
		a = 31
		b = 4517
		goto a
	}
	c = -1
	d = 4479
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
func Fn8402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.M
	var d, e, f, h, a, b, c int32
	d = 33
	switch l1 + -15 {
	case 0:
		c = d
		goto a
	default:
	case 8:
		a = 4519
		b = d
		goto b
	}
	e = -1
	f = 4479
	if l1 != 28 {
		a = f
		b = e
		goto b
	}
	h = *(*int32)(unsafe.Add(g, uint32(l0+16)))
	if h == 0 {
		c = 59
		goto a
	}
	a = f
	b = e
b:
	*(*int32)(unsafe.Add(g, uint32(l0))) = a
	c = b
a:
	return c
}
func Fn8403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 33
		goto b
	default:
	case 12:
		a = 38
		b = 4496
		goto a
	}
	c = -1
	d = 4479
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
func Fn8405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		a = 4515
		b = c
		goto a
	}
	e = -1
	f = 4479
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
	a = 4514
	b = c
	goto a
}
func Fn8406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		a = 4515
		b = c
		goto a
	}
	e = -1
	f = 4479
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
	a = 4519
	b = c
	goto a
}
func Fn8411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 39
		goto b
	default:
	case 3, 26:
		a = 51
		b = 4525
		goto a
	}
	c = -1
	d = 4479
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
func Fn8413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 17
	return 19
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	b = -1
	goto a
}
func Fn8414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 17
		goto b
	default:
	case 12:
		a = 21
		b = 4526
		goto a
	}
	c = -1
	d = 4479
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
func Fn8420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+368)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+364)))
	b = m.T0[e].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	if 65535 < uint32(b) {
		c = 0
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>8))+uint32(_consts[154]))))
		g = *(*int32)(unsafe.Add(a, uint32(f<<5|int32(uint32(b)>>3)&28)+uint32(_consts[155])))
		c = g & (int32(1) << (uint(b) % 32))
	}
	return c
}
func Fn8421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+368)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+364)))
	b = m.T0[e].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	if 65535 < uint32(b) {
		c = 0
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>8))+uint32(_consts[156]))))
		g = *(*int32)(unsafe.Add(a, uint32(f<<5|int32(uint32(b)>>3)&28)+uint32(_consts[155])))
		c = g & (int32(1) << (uint(b) % 32))
	}
	return c
}
func Fn8425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, C, D, E, k, F, l, d, n, G, H, I, o, J, p int32
	var e, q, K, L, N, r, O, f, g, s, P, Q, R, t, S, u int32
	var h, v, T, U, V, w, W, x, i, y, X, Y, Z, z, aa, A int32
	var ab, B, b int32
	if l2 != 0 {
		goto c
	}
	b = 6
a:
	if b == -1 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4532
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 4533
	*(*uint8)(unsafe.Add(a, uint32(l0+69))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = 4534
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	return 1
c:
	c = 0
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2+c))))
	if uint32((j+-97)&255) < 26 {
		goto e
	}
	C = j
f:
	D = C & 255
	if D != 0 {
		goto g
	}
	E = 2
h:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))))
	if uint32((k+-97)&255) < 26 {
		goto i
	}
	F = k
j:
	if D == F&255 {
		goto k
	}
	l = 1
l:
	if l == 0 {
		c = c + 1
		goto d
	}
	switch l + -1 {
	default:
	case 1:
		goto m
	}
	d = 0
n:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2+d))))
	if uint32((n+-97)&255) < 26 {
		goto o
	}
	G = n
p:
	H = G & 255
	if H != 0 {
		goto q
	}
	I = 2
r:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[158]))))
	if uint32((o+-97)&255) < 26 {
		goto s
	}
	J = o
t:
	if H == J&255 {
		goto u
	}
	p = 1
v:
	if p == 0 {
		d = d + 1
		goto n
	}
	switch p + -1 {
	default:
	case 1:
		goto w
	}
	e = 0
x:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2+e))))
	if uint32((q+-97)&255) < 26 {
		goto y
	}
	K = q
z:
	L = K & 255
	if L != 0 {
		goto A
	}
	N = 2
B:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[159]))))
	if uint32((r+-97)&255) < 26 {
		goto C
	}
	O = r
D:
	if L == O&255 {
		goto E
	}
	f = 1
F:
	if f == 0 {
		e = e + 1
		goto x
	}
	switch f + -1 {
	default:
	case 1:
		B = f
		goto b
	}
	g = 0
G:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2+g))))
	if uint32((s+-97)&255) < 26 {
		goto H
	}
	P = s
I:
	Q = P & 255
	if Q != 0 {
		goto J
	}
	R = 2
K:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[160]))))
	if uint32((t+-97)&255) < 26 {
		goto L
	}
	S = t
M:
	if Q == S&255 {
		goto N
	}
	u = 1
O:
	if u == 0 {
		g = g + 1
		goto G
	}
	switch u + -1 {
	default:
	case 1:
		goto P
	}
	h = 0
Q:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2+h))))
	if uint32((v+-97)&255) < 26 {
		goto R
	}
	T = v
S:
	U = T & 255
	if U != 0 {
		goto T
	}
	V = 2
U:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[161]))))
	if uint32((w+-97)&255) < 26 {
		goto V
	}
	W = w
W:
	if U == W&255 {
		goto X
	}
	x = 1
Y:
	if x == 0 {
		h = h + 1
		goto Q
	}
	switch x + -1 {
	default:
	case 1:
		goto Z
	}
	i = 0
aa:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2+i))))
	if uint32((y+-97)&255) < 26 {
		goto ab
	}
	X = y
ac:
	Y = X & 255
	if Y != 0 {
		goto ad
	}
	Z = 2
ae:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[162]))))
	if uint32((z+-97)&255) < 26 {
		goto af
	}
	aa = z
ag:
	if Y == aa&255 {
		goto ah
	}
	A = 1
ai:
	if A == 0 {
		i = i + 1
		goto aa
	}
	ab = -1
	switch A + ab {
	default:
		B = ab
	case 1:
		goto aj
	}
b:
	b = B
	goto a
e:
	C = j + -32
	goto f
g:
	E = 0
	goto h
i:
	F = k + -32
	goto j
k:
	l = E
	goto l
m:
	B = 0
	goto b
o:
	G = n + -32
	goto p
q:
	I = 0
	goto r
s:
	J = o + -32
	goto t
u:
	p = I
	goto v
w:
	b = 1
	goto a
y:
	K = q + -32
	goto z
A:
	N = 0
	goto B
C:
	O = r + -32
	goto D
E:
	f = N
	goto F
H:
	P = s + -32
	goto I
J:
	R = 0
	goto K
L:
	S = t + -32
	goto M
N:
	u = R
	goto O
P:
	b = 3
	goto a
R:
	T = v + -32
	goto S
T:
	V = 0
	goto U
V:
	W = w + -32
	goto W
X:
	x = V
	goto Y
Z:
	b = 4
	goto a
ab:
	X = y + -32
	goto ac
ad:
	Z = 0
	goto ae
af:
	aa = z + -32
	goto ag
ah:
	A = Z
	goto ai
aj:
	b = 5
	goto a
}
func Fn8436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, C, D, E, k, F, l, d, n, G, H, I, o, J, p int32
	var e, q, K, L, N, r, O, f, g, s, P, Q, R, t, S, u int32
	var h, v, T, U, V, w, W, x, i, y, X, Y, Z, z, aa, A int32
	var ab, B, b int32
	if l2 != 0 {
		goto c
	}
	b = 6
a:
	if b == -1 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4536
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 4537
	*(*uint8)(unsafe.Add(a, uint32(l0+69))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = 4534
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	return 1
c:
	c = 0
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2+c))))
	if uint32((j+-97)&255) < 26 {
		goto e
	}
	C = j
f:
	D = C & 255
	if D != 0 {
		goto g
	}
	E = 2
h:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))))
	if uint32((k+-97)&255) < 26 {
		goto i
	}
	F = k
j:
	if D == F&255 {
		goto k
	}
	l = 1
l:
	if l == 0 {
		c = c + 1
		goto d
	}
	switch l + -1 {
	default:
	case 1:
		goto m
	}
	d = 0
n:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2+d))))
	if uint32((n+-97)&255) < 26 {
		goto o
	}
	G = n
p:
	H = G & 255
	if H != 0 {
		goto q
	}
	I = 2
r:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[158]))))
	if uint32((o+-97)&255) < 26 {
		goto s
	}
	J = o
t:
	if H == J&255 {
		goto u
	}
	p = 1
v:
	if p == 0 {
		d = d + 1
		goto n
	}
	switch p + -1 {
	default:
	case 1:
		goto w
	}
	e = 0
x:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2+e))))
	if uint32((q+-97)&255) < 26 {
		goto y
	}
	K = q
z:
	L = K & 255
	if L != 0 {
		goto A
	}
	N = 2
B:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[159]))))
	if uint32((r+-97)&255) < 26 {
		goto C
	}
	O = r
D:
	if L == O&255 {
		goto E
	}
	f = 1
F:
	if f == 0 {
		e = e + 1
		goto x
	}
	switch f + -1 {
	default:
	case 1:
		B = f
		goto b
	}
	g = 0
G:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2+g))))
	if uint32((s+-97)&255) < 26 {
		goto H
	}
	P = s
I:
	Q = P & 255
	if Q != 0 {
		goto J
	}
	R = 2
K:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[160]))))
	if uint32((t+-97)&255) < 26 {
		goto L
	}
	S = t
M:
	if Q == S&255 {
		goto N
	}
	u = 1
O:
	if u == 0 {
		g = g + 1
		goto G
	}
	switch u + -1 {
	default:
	case 1:
		goto P
	}
	h = 0
Q:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2+h))))
	if uint32((v+-97)&255) < 26 {
		goto R
	}
	T = v
S:
	U = T & 255
	if U != 0 {
		goto T
	}
	V = 2
U:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[161]))))
	if uint32((w+-97)&255) < 26 {
		goto V
	}
	W = w
W:
	if U == W&255 {
		goto X
	}
	x = 1
Y:
	if x == 0 {
		h = h + 1
		goto Q
	}
	switch x + -1 {
	default:
	case 1:
		goto Z
	}
	i = 0
aa:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2+i))))
	if uint32((y+-97)&255) < 26 {
		goto ab
	}
	X = y
ac:
	Y = X & 255
	if Y != 0 {
		goto ad
	}
	Z = 2
ae:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[162]))))
	if uint32((z+-97)&255) < 26 {
		goto af
	}
	aa = z
ag:
	if Y == aa&255 {
		goto ah
	}
	A = 1
ai:
	if A == 0 {
		i = i + 1
		goto aa
	}
	ab = -1
	switch A + ab {
	default:
		B = ab
	case 1:
		goto aj
	}
b:
	b = B
	goto a
e:
	C = j + -32
	goto f
g:
	E = 0
	goto h
i:
	F = k + -32
	goto j
k:
	l = E
	goto l
m:
	B = 0
	goto b
o:
	G = n + -32
	goto p
q:
	I = 0
	goto r
s:
	J = o + -32
	goto t
u:
	p = I
	goto v
w:
	b = 1
	goto a
y:
	K = q + -32
	goto z
A:
	N = 0
	goto B
C:
	O = r + -32
	goto D
E:
	f = N
	goto F
H:
	P = s + -32
	goto I
J:
	R = 0
	goto K
L:
	S = t + -32
	goto M
N:
	u = R
	goto O
P:
	b = 3
	goto a
R:
	T = v + -32
	goto S
T:
	V = 0
	goto U
V:
	W = w + -32
	goto W
X:
	x = V
	goto Y
Z:
	b = 4
	goto a
ab:
	X = y + -32
	goto ac
ad:
	Z = 0
	goto ae
af:
	aa = z + -32
	goto ag
ah:
	A = Z
	goto ai
aj:
	b = 5
	goto a
}
func Fn8457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, g, c, b, d, h, f int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(e) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = e
	b = g
b:
	if uint32(l4) <= uint32(b) {
		goto c
	}
	d = c + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(h)
	f = b + 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if d != l2 {
		c = d
		b = f
		goto b
	}
a:
	return 0
c:
	if b != l4 {
		goto a
	}
	return 2
}
func Fn8477(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a, h, d, e, i, c, f int32
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1+1))))
	if g != 0 {
		c = l1
		goto a
	}
	a = l1
b:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+h))))
	if 21 < uint32(d) {
		c = a
		goto a
	}
	if int32(1)<<(uint(d)%32)&2098688 == 0 {
		c = a
		goto a
	}
	e = a + 2
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	if i == 0 {
		a = e
		goto b
	}
	f = e
c:
	return f
a:
	f = c
	goto c
}
func Fn8506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn8537(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19603480
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19602652
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20513776, 4599, 19579676, 10, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8540(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19607328
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20515880, 4600, 19579707, 12, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8541(m *base.Module, l0 int32) {
	b := m.M
	var e, c, a, d int32
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19603628
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19602696
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	d = 4
	Fn8568(m, l0, 20514344, 4601, 20103659, d, a+d)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8542(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19606176
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20515464, 4602, 19579719, 3, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8543(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19607876
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20515976, 4603, 19579913, 19, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8544(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19603196
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20514648, 4604, 19579877, 18, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8561(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = Fn12722(m, 8)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 45
		*(*int32)(unsafe.Add(a, uint32(b))) = 19766508
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19766556
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
		return
	}
	Fn11116(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8564(m *base.Module, l0 int32) {
	a := m.M
	var e, d, f, b, g, h, c, i int32
	e = m.G0
	d = e - 16
	m.G0 = d
	if l0 != -1 {
		h = m.G0
		c = h - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 125
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765916
		i = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(i)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19765980
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
		Fn11141(m, c+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
		f = m.G0
		b = f - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + 8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16780778
		g = 1
		*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(g)
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765900
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
		Fn11141(m, b+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn8574(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19603540
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20514184, 4616, 19579865, 12, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8575(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19606300
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20515576, 4617, 19579797, 26, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8576(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19607944
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20516024, 4618, 19579823, 36, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8577(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19606444
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20515672, 4619, 19579686, 21, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8578(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19606260
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20515528, 4620, 19579895, 18, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8579(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19603724
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20514392, 4621, 19579584, 11, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8580(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19602880
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20513944, 4622, 19579595, c, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8581(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19606944
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19606220
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20515624, 4623, 19579541, 15, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8582(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19606668
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20515720, 4624, 19579859, 6, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8583(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19605720
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20514600, 4625, 19579943, 15, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, d, b, g, c, h int32
	var e int64
	f = m.G0
	d = 32
	b = f - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	e = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(e)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(e)%64) | base.I64_extend_i32_u(b)
	g = m.G0
	c = g - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16780435
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11141(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, h, d, f, i, j, e, k, b, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 1 {
		Fn8563(m, 19765564, 60, 19765624)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if f != 0 {
			i = *(*int32)(unsafe.Add(a, uint32(d+4)))
			j = *(*int32)(unsafe.Add(a, uint32(d+12)))
			Fn8562(m, f, i, j)
			a = m.M
		} else {
			Fn4104(m, d)
			a = m.M
		}
		e = 0
		Fn4155(m, e, e, e)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
		k = m.G0
		b = k - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16964439
		l = 1
		*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(l)
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19766844
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
		Fn11141(m, b+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn8606(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, d, b, e, h, c, i int32
	var f int64
	g = m.G0
	d = 32
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	f = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+8)
	e = 12
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+e)
	h = m.G0
	c = h - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16778292
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + e
	Fn11141(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, d, f, h, i, g, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, _consts[163]))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	}
	if -1 < c {
		if e == 0 {
			if c != 0 {
				k = 0
				l = *(*int32)(unsafe.Add(a, _consts[2]))
				Fn4115(m, l, 16909038)
				a = m.M
				b = k
			} else {
				b = 20276568
			}
		} else {
			g = 0
			j = Fn3049(m, e, c, 1, g, g)
			a = m.M
			b = j
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, i, 16908986)
		a = m.M
		b = h
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		return
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, f, j, g, k, e, c, l, n, o, h int32
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = Fn3113(m, l1, b+12)
	a = m.M
	if f == d {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	h = d
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 16
	return
a:
	g = l0 + 8
	k = m.G0
	e = k - 16
	m.G0 = e
	c = Fn4124(m)
	a = m.M
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, _consts[164]))
	if n == 2 {
		goto d
	}
	Fn8559(m, e+15)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, _consts[165]))
	if l == o {
		goto e
	}
	Fn8560(m, g, c)
	a = m.M
f:
	m.G0 = e + 16
	h = 1
	goto b
e:
	Fn8565(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8561(m, g)
	a = m.M
	goto f
}
func Fn8624(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var o, c, h, a, p, e, i, j, k, q, f, d, g, r, l, s int32
	var n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	if 8 < uint32(l1) {
		goto c
	}
	if uint32(l1) <= uint32(l0) {
		goto d
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	h = 4
	if uint32(h) < uint32(l1) {
		goto e
	}
	a = h
f:
	if a != 16 {
		goto g
	}
	p = Fn12722(m, l0)
	b = m.M
	f = p
h:
	if f != 0 {
		goto i
	}
	g = 48
b:
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
		goto j
	}
	l = r
k:
	n = l
l:
	m.G0 = c + 16
	return n
d:
	s = Fn12722(m, l0)
	b = m.M
	n = s
	goto l
e:
	a = l1
	goto f
a:
	g = d
	goto b
g:
	e = 28
	if a&3 != 0 {
		d = e
		goto a
	}
	i = int32(uint32(a) >> 2)
	if i == 0 {
		d = e
		goto a
	}
	if 1 < uint32(base.I32_popcnt(i)) {
		d = e
		goto a
	}
	if !(uint32(l0) <= uint32(-64-a)) {
		g = 48
		goto b
	}
	j = 16
	if uint32(j) < uint32(a) {
		goto m
	}
	k = j
n:
	q = Fn12730(m, k, l0)
	b = m.M
	f = q
	goto h
m:
	k = a
	goto n
i:
	*(*int32)(unsafe.Add(b, uint32(c+12))) = f
	d = 0
	goto a
j:
	l = 0
	goto k
}
func Fn8634(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19602764
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19602564
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20513728, 4634, 19579611, 22, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8648(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, d, j, k, c, e, f, l, n, o, p, g int32
	var q, r int64
	h = m.G0
	b = h - 16
	m.G0 = b
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = q
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	if i != 2 {
		d = l0 + 8
		j = 0
		k = m.G0
		c = k - 32
		m.G0 = c
		e = *(*int32)(unsafe.Add(a, _consts[166]))
		*(*int32)(unsafe.Add(a, _consts[166])) = j
		f = Fn4271(m)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
		r = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		if n != 2 {
			Fn8666(m, d, c+8)
			a = m.M
		} else {
			Fn4272(m, f)
			a = m.M
			o = 0
			*(*int32)(unsafe.Add(a, _consts[166])) = e
			p = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
			if p == o {
			} else {
				Fn8558(m)
				a = m.M
			}
		}
		m.G0 = c + 32
		g = l0 + 12
	} else {
		g = l0 + 12
	}
	m.G0 = b + 16
	return g
}
func Fn8661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, d, h, i, j, n, e, c, f, o, p, g int32
	k = m.G0
	b = k - 16
	m.G0 = b
	if uint32(l0) <= uint32(l1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l0 != 16 {
		goto d
	}
	l = Fn12722(m, l1)
	a = m.M
	e = l
e:
	if e != 0 {
		goto f
	}
	f = 48
b:
	if f != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = o
h:
	if g != 0 {
		goto i
	}
g:
	Fn11116(m, l1, l0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 16
	return g
c:
	p = Fn12722(m, l1)
	a = m.M
	g = p
	goto h
a:
	f = c
	goto b
d:
	d = 28
	if l0&3 != 0 {
		c = d
		goto a
	}
	h = int32(uint32(l0) >> 2)
	if h == 0 {
		c = d
		goto a
	}
	if 1 < uint32(base.I32_popcnt(h)) {
		c = d
		goto a
	}
	if !(uint32(l1) <= uint32(-64-l0)) {
		f = 48
		goto b
	}
	i = 16
	if uint32(i) < uint32(l0) {
		goto j
	}
	j = i
k:
	n = Fn12730(m, j, l1)
	a = m.M
	e = n
	goto e
j:
	j = l0
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	c = 0
	goto a
}
func Fn8724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, f, j, g, k, e, c, l, n, o, h int32
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = Fn3113(m, l1, b+12)
	a = m.M
	if f == d {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	h = d
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 16
	return
a:
	g = l0 + 8
	k = m.G0
	e = k - 16
	m.G0 = e
	c = Fn4124(m)
	a = m.M
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, _consts[164]))
	if n == 2 {
		goto d
	}
	Fn8559(m, e+15)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, _consts[165]))
	if l == o {
		goto e
	}
	Fn8560(m, g, c)
	a = m.M
f:
	m.G0 = e + 16
	h = 1
	goto b
e:
	Fn8565(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8561(m, g)
	a = m.M
	goto f
}
func Fn8728(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, c, d, j, k, l, e, n, q, o, f, g, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == 20153280 {
		goto b
	}
	i = 20153280
	c = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if c != 0 {
		goto d
	}
	d = b
e:
	if d != i {
		goto f
	}
	g = 1
c:
	if g != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[168]))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = p + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20153280
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	return
a:
	g = f
	goto c
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l < 1 {
		f = k
		goto a
	}
	e = c + 16
	n = l
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == i {
		goto i
	}
	o = n + -1
	if o == 0 {
		f = k
		goto a
	}
	e = e + 4
	n = o
	goto h
j:
	f = 0
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(d+128)))
	if j != 0 {
		d = j
		goto e
	}
	goto j
i:
	g = 1
	goto c
}
func Fn8732(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, c, d, j, k, l, e, n, q, o, f, g, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == 20214736 {
		goto b
	}
	i = 20214736
	c = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if c != 0 {
		goto d
	}
	d = b
e:
	if d != i {
		goto f
	}
	g = 1
c:
	if g != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[169]))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = p + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20214736
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	return
a:
	g = f
	goto c
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l < 1 {
		f = k
		goto a
	}
	e = c + 16
	n = l
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == i {
		goto i
	}
	o = n + -1
	if o == 0 {
		f = k
		goto a
	}
	e = e + 4
	n = o
	goto h
j:
	f = 0
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(d+128)))
	if j != 0 {
		d = j
		goto e
	}
	goto j
i:
	g = 1
	goto c
}
func Fn8737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, c, d, j, k, l, e, n, q, o, f, g, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == 20215312 {
		goto b
	}
	i = 20215312
	c = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if c != 0 {
		goto d
	}
	d = b
e:
	if d != i {
		goto f
	}
	g = 1
c:
	if g != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[170]))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = p + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20215312
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	return
a:
	g = f
	goto c
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l < 1 {
		f = k
		goto a
	}
	e = c + 16
	n = l
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == i {
		goto i
	}
	o = n + -1
	if o == 0 {
		f = k
		goto a
	}
	e = e + 4
	n = o
	goto h
j:
	f = 0
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(d+128)))
	if j != 0 {
		d = j
		goto e
	}
	goto j
i:
	g = 1
	goto c
}
func Fn8761(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, c, d, j, k, l, e, n, q, o, f, g, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == 20159388 {
		goto b
	}
	i = 20159388
	c = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if c != 0 {
		goto d
	}
	d = b
e:
	if d != i {
		goto f
	}
	g = 1
c:
	if g != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[127]))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = p + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20159388
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	return
a:
	g = f
	goto c
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l < 1 {
		f = k
		goto a
	}
	e = c + 16
	n = l
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == i {
		goto i
	}
	o = n + -1
	if o == 0 {
		f = k
		goto a
	}
	e = e + 4
	n = o
	goto h
j:
	f = 0
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(d+128)))
	if j != 0 {
		d = j
		goto e
	}
	goto j
i:
	g = 1
	goto c
}
func Fn8814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, i, p, b, e, j, k, q, l, n, f, g, r, s, t int32
	var u, v, d, w, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(o-c) {
		goto c
	}
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	j = 0
	Fn8629(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = v
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 8
	n = k << 1
	if uint32(e) < uint32(n) {
		goto f
	}
	f = e
g:
	if uint32(f) < uint32(l) {
		goto h
	}
	g = f
i:
	Fn8631(m, b+4, k, q, g, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = n
	goto g
h:
	g = l
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = b + 16
	goto e
}
func Fn8827(m *base.Module) {
	a := m.M
	var t, h, c, u, v, w, x, y, d, e, i, z, j, k, l, n int32
	var o, p, A, f, g, q, r, s, B, C, b, D, E, F, G, H int32
	_ = z
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = t
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, c)
	a = m.M
	u = *(*int32)(unsafe.Add(a, _consts[171]))
	if u != 2 {
		goto e
	}
	if c != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
e:
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20516316
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20516312, b+16, 19764376)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn4272(m, F)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = E
	H = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if H == G {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 32
	goto b
g:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = h
	w = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if w == v {
		goto b
	}
	x = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	e = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if e == 1 {
		goto h
	}
	i = e
i:
	*(*uint8)(unsafe.Add(a, _consts[167])) = uint8(i)
	if e != 1 {
		goto a
	}
	z = 0
	j = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(j)
	if j == k {
		goto j
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[173]))
	if n == l {
		goto k
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[174]))
	A = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, _consts[175])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[173])) = o
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(o)
	f = l
l:
	g = *(*int32)(unsafe.Add(a, uint32(p+f)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto d
	}
	Fn2143(m, g)
	a = m.M
d:
	s = f + 4
	if n<<2 != s {
		f = s
		goto l
	}
	if A == 0 {
		goto a
	}
	Fn12724(m, p)
	a = m.M
a:
	m.G0 = d + 16
	return
f:
	Fn4780(m, c)
	a = m.M
	goto g
h:
	i = x
	goto i
k:
	B = 0
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(B)
	goto a
j:
	Fn10196(m, d+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8855(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19605436
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19602740
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20514456, 4652, 19579996, 21, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8871(m *base.Module, l0 int32) {
	a := m.M
	var c, e, b, f, g, h, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if uint32(c) < 2 {
		goto a
	}
	switch c + -2 {
	default:
	case 1:
		goto b
	}
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20104436
	f = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20104496
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l0 == -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + -1
	if d == 1 {
		Fn12725(m, l0)
		a = m.M
	}
c:
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn12725(m, h)
	a = m.M
	goto a
	goto a
}
func Fn8874(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, c, g, h, b, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
	} else {
		f = e
		c = d
		for {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			h = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(g))) = h + -1
			if h != 1 {
			} else {
				b = *(*int32)(unsafe.Add(a, uint32(c)))
				Fn8861(m, b+8)
				a = m.M
				if b == -1 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(b)+4))
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + -1
					if i != 1 {
					} else {
						Fn12724(m, b)
						a = m.M
					}
				}
			}
			j = f + -1
			if j != 0 {
				f = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
	} else {
		Fn12725(m, d)
		a = m.M
	}
	return
}
func Fn8947(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, b, h, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = m.T0[g].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn9022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a int32
	if l3 != 0 {
		a = Fn12722(m, l3)
		if a == 0 {
			Fn8566(m, 1, l3)
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if l3 == 0 {
			} else {
				base.MemoryCopy(m, a, l2, l3)
			}
			Fn9016(m, l0, l1, a, l3)
			Fn12725(m, a)
			return
		}
	} else {
		Fn9016(m, l0, l1, 1, 0)
		return
	}
}
func Fn9024(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b int32
	if l2 != 0 {
		b = Fn12722(m, l2)
		a = m.M
		if b == 0 {
			Fn8566(m, 1, l2)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			*(*int32)(unsafe.Add(a, uint32(l0))) = l2
			if l2 == 0 {
			} else {
				base.MemoryCopy(m, b, l1, l2)
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
			return
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		return
	}
}
func Fn9025(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e int32
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(l1)
	Fn8586(m, l0, 16780778, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		Fn12725(m, e)
		a = m.M
	}
	m.G0 = b + 16
	return
}
func Fn9052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a int32
	if l3 != 0 {
		a = Fn12722(m, l3)
		if a == 0 {
			Fn8566(m, 1, l3)
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if l3 == 0 {
			} else {
				base.MemoryCopy(m, a, l2, l3)
			}
			Fn9045(m, l0, l1, a, l3)
			Fn12725(m, a)
			return
		}
	} else {
		Fn9045(m, l0, l1, 1, 0)
		return
	}
}
func Fn9084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a int32
	if l3 != 0 {
		a = Fn12722(m, l3)
		if a == 0 {
			Fn8566(m, 1, l3)
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if l3 == 0 {
			} else {
				base.MemoryCopy(m, a, l2, l3)
			}
			Fn9087(m, l0, l1, a, l3)
			Fn12725(m, a)
			return
		}
	} else {
		Fn9087(m, l0, l1, 1, 0)
		return
	}
}
func Fn9112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a int32
	if l3 != 0 {
		a = Fn12722(m, l3)
		if a == 0 {
			Fn8566(m, 1, l3)
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if l3 == 0 {
			} else {
				base.MemoryCopy(m, a, l2, l3)
			}
			Fn9114(m, l0, l1, a, l3)
			Fn12725(m, a)
			return
		}
	} else {
		Fn9114(m, l0, l1, 1, 0)
		return
	}
}
func Fn9118(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19603004
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19607696
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20516088, 4662, 19579958, 17, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn9159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(l2) <= uint32(p-d) {
		goto c
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = l2 + d
	if uint32(l2) <= uint32(f) {
		goto d
	}
	k = 0
	Fn8629(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + l2
	return 0
b:
	if l2 == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, x+e, l1, l2)
	i = e
	goto a
c:
	if l2 == 0 {
		i = d
		goto a
	}
	e = d
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = w
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto f
	}
	g = f
g:
	if uint32(g) < uint32(n) {
		goto h
	}
	h = g
i:
	Fn8631(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8629(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = o
	goto g
h:
	h = n
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	m.G0 = c + 16
	goto e
}
func Fn9177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = 255
	c = 1
	if uint32(c) < uint32(l1&b) {
		goto b
	}
	d = 0
c:
	switch d {
	case 0:
		goto a
	case 1:
		goto d
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f != 0 {
		goto a
	}
e:
	Fn2143(m, l0)
	a = m.M
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		goto a
	}
	goto e
b:
	d = (l1+-2)&b + c
	goto c
}
func Fn9206(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, c, d int32
	e = 1
	if l2&e == 0 {
		goto b
	}
	a = int32(uint32(l2) >> 1)
	if a == 0 {
		d = e
		goto a
	}
	c = Fn12722(m, a)
	b = m.M
	if c == 0 {
		goto c
	}
	if a == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, l1, a)
	d = c
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = a
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return
c:
	Fn8566(m, 1, a)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8586(m, l0, l1, l2)
	b = m.M
	return
}
func Fn9467(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = Fn12722(m, 8)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 50
		*(*int32)(unsafe.Add(a, uint32(b))) = 19614460
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19579128
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
		d = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		return
	}
	Fn11116(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, d, f, h, i, g, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	}
	if -1 < c {
		if e == 0 {
			if c != 0 {
				k = 0
				l = *(*int32)(unsafe.Add(a, _consts[2]))
				Fn4115(m, l, 16909038)
				a = m.M
				b = k
			} else {
				b = 20276568
			}
		} else {
			g = 0
			j = Fn3049(m, e, c, 1, g, g)
			a = m.M
			b = j
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, i, 16908986)
		a = m.M
		b = h
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		return
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, d, b, e, h, c, i int32
	var f int64
	g = m.G0
	d = 32
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	f = base.I64_extend_i32_u(int32(4630)) << 32
	e = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+e)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	h = m.G0
	c = h - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 17042809
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + e
	Fn11141(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9502(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, d, g, h, b, i int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch e + -2 {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	f = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if c == d {
		goto c
	}
	g = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
b:
	return
a:
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19764202
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765716
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8668(m, 19632748, 43, 19582920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9548(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19606716
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20515768, 4732, 19579975, 21, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn9550(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, d, f, h, i, g, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, _consts[25]))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	}
	if -1 < c {
		if e == 0 {
			if c != 0 {
				k = 0
				l = *(*int32)(unsafe.Add(a, _consts[2]))
				Fn4115(m, l, 16909038)
				a = m.M
				b = k
			} else {
				b = 20276568
			}
		} else {
			g = 0
			j = Fn3049(m, e, c, 1, g, g)
			a = m.M
			b = j
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, i, 16908986)
		a = m.M
		b = h
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		return
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9632(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, a, f, g, h int32
	var d int64
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	d = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d | base.I64_extend_i32_u(l0+4)
	*(*int64)(unsafe.Add(b, uint32(a))) = d | base.I64_extend_i32_u(l0)
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = Fn8793(m, f, g, 16778505, a)
	b = m.M
	m.G0 = a + c
	return h
}
func Fn9651(m *base.Module, l0 int32) {
	b := m.M
	var e, c, a, d int32
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	d = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20515832, 4750, 19579932, 11, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn9684(m *base.Module) {
	a := m.M
	var t, h, c, u, v, w, x, y, d, e, i, z, j, k, l, n int32
	var o, p, A, f, g, q, r, s, B, C, b, D, E, F, G, H int32
	_ = z
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = t
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, c)
	a = m.M
	u = *(*int32)(unsafe.Add(a, _consts[176]))
	if u != 2 {
		goto e
	}
	if c != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
e:
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20540576
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20540624, b+16, 19578104)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn4272(m, F)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = E
	H = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if H == G {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 32
	goto b
g:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = h
	w = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if w == v {
		goto b
	}
	x = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	e = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if e == 1 {
		goto h
	}
	i = e
i:
	*(*uint8)(unsafe.Add(a, _consts[167])) = uint8(i)
	if e != 1 {
		goto a
	}
	z = 0
	j = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(j)
	if j == k {
		goto j
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[173]))
	if n == l {
		goto k
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[174]))
	A = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, _consts[175])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[173])) = o
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(o)
	f = l
l:
	g = *(*int32)(unsafe.Add(a, uint32(p+f)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto d
	}
	Fn2143(m, g)
	a = m.M
d:
	s = f + 4
	if n<<2 != s {
		f = s
		goto l
	}
	if A == 0 {
		goto a
	}
	Fn12724(m, p)
	a = m.M
a:
	m.G0 = d + 16
	return
f:
	Fn4780(m, c)
	a = m.M
	goto g
h:
	i = x
	goto i
k:
	B = 0
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(B)
	goto a
j:
	Fn10196(m, d+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9899(m *base.Module, l0 int32) {
	a := m.M
	var S, c, d, T, o, p, q, r, e, s, U, f, V, W, t, u int32
	var v, X, w, g, Y, h, Z, x, y, z, A, i, B, aa, j, ab int32
	var ac, C, D, E, ad, F, G, b, H, ae, k, af, I, J, K, L int32
	var l, N, ag, n, ah, ai, O, P, Q, aj, R int32
	S = 0
	c = l0 + 32
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, _consts[166]))
	if S < T {
		goto h
	}
	Fn8596(m, d)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == 0 {
		goto i
	}
	e = q
	s = r
j:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if U != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+4)))
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[166]))
	if V < W {
		goto k
	}
	Fn8596(m, f)
	a = m.M
a:
	v = s + -1
	if v != 0 {
		e = e + 16
		s = v
		goto j
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X == 0 {
		goto l
	}
	Fn12724(m, q)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 1 < uint32(w) {
		goto m
	}
	if w == 0 {
		goto g
	}
	g = l0 + 4
	Y = 0
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, _consts[166]))
	if Y < Z {
		goto n
	}
	Fn8596(m, h)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if A == 0 {
		goto o
	}
	i = z
	B = A
p:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if aa != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[166]))
	if ab < ac {
		goto q
	}
	Fn8596(m, j)
	a = m.M
b:
	E = B + -1
	if E != 0 {
		i = i + 16
		B = E
		goto p
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if ad == 0 {
		goto r
	}
	Fn12724(m, z)
	a = m.M
r:
	return
h:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	Fn2143(m, d)
	a = m.M
	goto d
k:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto a
	}
	Fn2143(m, f)
	a = m.M
	goto a
g:
	return
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G == 0 {
		goto s
	}
	b = F
	H = G
t:
	ae = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = *(*int32)(unsafe.Add(a, _consts[166]))
	if ae < af {
		goto u
	}
	Fn8596(m, k)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L == 0 {
		goto v
	}
	l = K
	N = L
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if ag != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[166]))
	if ah < ai {
		goto x
	}
	Fn8596(m, n)
	a = m.M
c:
	Q = N + -1
	if Q != 0 {
		l = l + 16
		N = Q
		goto w
	}
v:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj == 0 {
		goto y
	}
	Fn12724(m, K)
	a = m.M
y:
	R = H + -1
	if R != 0 {
		b = b + 24
		H = R
		goto t
	}
s:
	Fn12725(m, F)
	a = m.M
	goto g
n:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto e
	}
	Fn2143(m, h)
	a = m.M
	goto e
q:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto b
	}
	Fn2143(m, j)
	a = m.M
	goto b
u:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto f
	}
	Fn2143(m, k)
	a = m.M
	goto f
x:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto c
	}
	Fn2143(m, n)
	a = m.M
	goto c
}
func Fn9945(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 53
	*(*int32)(unsafe.Add(b, uint32(a))) = 19621329
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a)
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = Fn8793(m, e, f, 17000353, a+8)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9946(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 53
	*(*int32)(unsafe.Add(b, uint32(a))) = 19621276
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a)
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = Fn8793(m, e, f, 17000353, a+8)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9947(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 51
	*(*int32)(unsafe.Add(b, uint32(a))) = 19621225
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a)
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = Fn8793(m, e, f, 17000353, a+8)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9948(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 51
	*(*int32)(unsafe.Add(b, uint32(a))) = 19621174
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a)
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = Fn8793(m, e, f, 17000353, a+8)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10050(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = Fn12722(m, 8)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 52
		*(*int32)(unsafe.Add(a, uint32(b))) = 19598511
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19579128
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
		return
	}
	Fn11116(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10103(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
	} else {
		f = e
		b = d
		for {
			c = *(*int32)(unsafe.Add(a, uint32(b)))
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < g {
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = h
				if h != 0 {
				} else {
					Fn2143(m, c)
					a = m.M
				}
			}
			i = f + -1
			if i != 0 {
				f = i
				b = b + 4
				continue
			}
			break
			break
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
	} else {
		Fn12725(m, d)
		a = m.M
	}
	return
}
func Fn10170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	if l0 < 0 {
		goto b
	}
	b = 2
c:
	switch b {
	case 0, 1:
		goto a
	case 2:
		goto d
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if d != 0 {
		goto a
	}
	Fn2143(m, l1)
	a = m.M
a:
	return
d:
	if l0 == 0 {
		goto a
	}
	Fn12725(m, l1)
	a = m.M
	return
b:
	b = l0 ^ -2147483648
	goto c
}
func Fn10264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == 20199788 {
		b = *(*int32)(unsafe.Add(a, _consts[95]))
		if 1073741824 <= b {
		} else {
			*(*int32)(unsafe.Add(a, _consts[95])) = b + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20199788
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10260(m, l0, d+8, l2, l3)
	a = m.M
	return
}
func Fn10333(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, b, h, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = m.T0[g].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn10359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, u, h, d, v, w, i, x, y, z, e, j, A, k, B, l int32
	var C, n, D, o, E, p, F, q, G, r, H, s, f, b, I, t int32
	var g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != -2 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= h {
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	return c
b:
	return g
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1&255 == 0 {
		goto f
	}
	if -1 < d {
		goto g
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, w, 16908986)
	a = m.M
	e = v
c:
	if e != 0 {
		g = e
		goto b
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if uint32(d+-2) < 62 {
		goto h
	}
	j = Fn3048(m, c, d)
	a = m.M
	if j != 0 {
		t = j
		goto d
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if c != 0 {
		i = 0
		x = Fn3049(m, c, d, 1, i, i)
		a = m.M
		e = x
		goto c
	}
	if d == 0 {
		e = 20276568
		goto c
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, z, 16909038)
	a = m.M
	e = y
	goto c
i:
	g = t
	goto b
j:
	Fn8566(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto i
h:
	A = 0
	k = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, _consts[177])) = A
	if k != 0 {
		b = k
		goto a
	}
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, _consts[178])) = B
	if l != 0 {
		b = l
		goto a
	}
	C = 0
	n = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = C
	if n != 0 {
		b = n
		goto a
	}
	D = 0
	o = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = D
	if o != 0 {
		b = o
		goto a
	}
	E = 0
	p = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, _consts[181])) = E
	if p != 0 {
		b = p
		goto a
	}
	F = 0
	q = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = F
	if q != 0 {
		b = q
		goto a
	}
	G = 0
	r = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = G
	if r != 0 {
		b = r
		goto a
	}
	H = 0
	s = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = H
	if s != 0 {
		b = s
		goto a
	}
	f = Fn12721(m, 40)
	a = m.M
	if f == 0 {
		goto j
	}
	Fn11345(m, f)
	a = m.M
	b = f
a:
	I = Fn11346(m, b, c, d, 0)
	a = m.M
	Fn11296(m, b)
	a = m.M
	t = I
	goto d
}
func Fn10370(m *base.Module, l0 int32) {
	a := m.M
	var h, c, d, e, b, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(h) < 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			if e != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if b == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = g
				if g != 0 {
				} else {
					Fn2143(m, b)
					a = m.M
				}
			}
		}
	}
	return
}
func Fn10376(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	if l2 != 0 {
		b = l2 << 2
		c = Fn12722(m, b)
		a = m.M
		if c == 0 {
			Fn8566(m, 4, b)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
			*(*int32)(unsafe.Add(a, uint32(l0))) = l2
			if b == 0 {
			} else {
				base.MemoryCopy(m, c, l1, b)
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
			return
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
		return
	}
}
func Fn10412(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19606984
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20515928, 4896, 19579736, 17, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn10425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, g, b, h, o, p, i, f, q, c, d, e, r, j, k, l int32
	var s int64
	n = m.G0
	g = 16
	b = n - g
	m.G0 = b
	h = l1 & 255
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[185]))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	i = 16779635
	f = b + 8
	q = m.G0
	c = q - g
	m.G0 = c
	if f&1 == 0 {
		goto a
	}
	d = Fn12721(m, 8)
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(f) >> 1)
	j = 19579128
	k = d
c:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.G0 = c + 16
	m.G0 = b + 16
	return
d:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8586(m, c+4, i, f)
	a = m.M
	e = Fn12721(m, 12)
	a = m.M
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	j = 19579144
	k = e
	goto c
}
func Fn10433(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, g, b, h, o, p, i, f, q, c, d, e, r, j, k, l int32
	var s int64
	n = m.G0
	g = 16
	b = n - g
	m.G0 = b
	h = l1 & 255
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[187]))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	i = 16779659
	f = b + 8
	q = m.G0
	c = q - g
	m.G0 = c
	if f&1 == 0 {
		goto a
	}
	d = Fn12721(m, 8)
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(f) >> 1)
	j = 19579128
	k = d
c:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.G0 = c + 16
	m.G0 = b + 16
	return
d:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8586(m, c+4, i, f)
	a = m.M
	e = Fn12721(m, 12)
	a = m.M
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	j = 19579144
	k = e
	goto c
}
func Fn10451(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19605512
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20514552, 4897, 19579780, 17, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn10462(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, g, h, f, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		e = d
		b = c + 20
		for {
			g = *(*int32)(unsafe.Add(a, uint32(b+-4)))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				Fn12725(m, h)
				a = m.M
			}
			f = e + -1
			if f != 0 {
				e = f
				b = b + 72
				continue
			}
			break
			break
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
	} else {
		Fn12725(m, c)
		a = m.M
	}
	return
}
func Fn10463(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, b, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		Fn12725(m, e)
		a = m.M
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if uint32(c) < 2 {
		goto a
	}
	switch c + -2 {
	default:
	case 1:
		goto b
	}
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20104436
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20104496
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn12725(m, i)
	a = m.M
	goto a
	goto a
}
func Fn10491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == -2147483648 {
		b = *(*int32)(unsafe.Add(a, _consts[95]))
		if 1073741824 <= b {
		} else {
			*(*int32)(unsafe.Add(a, _consts[95])) = b + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20199788
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10242(m, l0, d+8, l2, l3)
	a = m.M
	return
}
func Fn10594(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, g, b, h, o, p, i, f, q, c, d, e, r, j, k, l int32
	var s int64
	n = m.G0
	g = 16
	b = n - g
	m.G0 = b
	h = l1 & 255
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[189]))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	i = 16779635
	f = b + 8
	q = m.G0
	c = q - g
	m.G0 = c
	if f&1 == 0 {
		goto a
	}
	d = Fn12721(m, 8)
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(f) >> 1)
	j = 19579128
	k = d
c:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.G0 = c + 16
	m.G0 = b + 16
	return
d:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8586(m, c+4, i, f)
	a = m.M
	e = Fn12721(m, 12)
	a = m.M
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	j = 19579144
	k = e
	goto c
}
func Fn10597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, g, b, h, o, p, i, f, q, c, d, e, r, j, k, l int32
	var s int64
	n = m.G0
	g = 16
	b = n - g
	m.G0 = b
	h = l1 & 255
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[191]))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	i = 16779659
	f = b + 8
	q = m.G0
	c = q - g
	m.G0 = c
	if f&1 == 0 {
		goto a
	}
	d = Fn12721(m, 8)
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(f) >> 1)
	j = 19579128
	k = d
c:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.G0 = c + 16
	m.G0 = b + 16
	return
d:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8586(m, c+4, i, f)
	a = m.M
	e = Fn12721(m, 12)
	a = m.M
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	j = 19579144
	k = e
	goto c
}
func Fn10628(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19603384
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19603352
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20514712, 4906, 19579722, 14, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn10657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, t, u, v, e, w, x, y, c, f, z, g, A, h, B int32
	var i, C, j, D, k, E, l, F, n, G, o, d, b, H, p, q int32
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if r != 2 {
		goto e
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(s)
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if t == 0 {
		goto f
	}
	if -1 < l2 {
		goto g
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, v, 16908986)
	a = m.M
	c = u
b:
	if c != 0 {
		q = c
		goto c
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	return
f:
	if uint32(l2+-2) < 62 {
		goto h
	}
	f = Fn3048(m, l1, l2)
	a = m.M
	if f != 0 {
		p = f
		goto d
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l1 != 0 {
		e = 0
		w = Fn3049(m, l1, l2, 1, e, e)
		a = m.M
		c = w
		goto b
	}
	if l2 == 0 {
		c = 20276568
		goto b
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, y, 16909038)
	a = m.M
	c = x
	goto b
i:
	q = p
	goto c
j:
	Fn8566(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto i
h:
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, _consts[177])) = z
	if g != 0 {
		b = g
		goto a
	}
	A = 0
	h = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, _consts[178])) = A
	if h != 0 {
		b = h
		goto a
	}
	B = 0
	i = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = B
	if i != 0 {
		b = i
		goto a
	}
	C = 0
	j = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = C
	if j != 0 {
		b = j
		goto a
	}
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, _consts[181])) = D
	if k != 0 {
		b = k
		goto a
	}
	E = 0
	l = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[182])) = E
	if l != 0 {
		b = l
		goto a
	}
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = F
	if n != 0 {
		b = n
		goto a
	}
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = G
	if o != 0 {
		b = o
		goto a
	}
	d = Fn12721(m, 40)
	a = m.M
	if d == 0 {
		goto j
	}
	Fn11345(m, d)
	a = m.M
	b = d
a:
	H = Fn11346(m, b, l1, l2, 0)
	a = m.M
	Fn11296(m, b)
	a = m.M
	p = H
	goto d
}
func Fn10725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, g, b, h, o, p, i, f, q, c, d, e, r, j, k, l int32
	var s int64
	n = m.G0
	g = 16
	b = n - g
	m.G0 = b
	h = l1 & 255
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[193]))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	i = 16779635
	f = b + 8
	q = m.G0
	c = q - g
	m.G0 = c
	if f&1 == 0 {
		goto a
	}
	d = Fn12721(m, 8)
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(f) >> 1)
	j = 19579128
	k = d
c:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.G0 = c + 16
	m.G0 = b + 16
	return
d:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8586(m, c+4, i, f)
	a = m.M
	e = Fn12721(m, 12)
	a = m.M
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	j = 19579144
	k = e
	goto c
}
func Fn10727(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, g, b, h, o, p, i, f, q, c, d, e, r, j, k, l int32
	var s int64
	n = m.G0
	g = 16
	b = n - g
	m.G0 = b
	h = l1 & 255
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[195]))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	i = 16779659
	f = b + 8
	q = m.G0
	c = q - g
	m.G0 = c
	if f&1 == 0 {
		goto a
	}
	d = Fn12721(m, 8)
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(f) >> 1)
	j = 19579128
	k = d
c:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.G0 = c + 16
	m.G0 = b + 16
	return
d:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8586(m, c+4, i, f)
	a = m.M
	e = Fn12721(m, 12)
	a = m.M
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	j = 19579144
	k = e
	goto c
}
func Fn10821(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19603044
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20516136, 4911, 19579753, 27, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn10892(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l0 != 0 {
		goto c
	}
	if 1073741823 < a {
		goto a
	}
	c = a + -1
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	if c == 0 {
		goto b
	}
a:
	return
b:
	Fn2143(m, l1)
	b = m.M
	goto a
c:
	if 1073741823 < a {
		goto a
	}
	d = a + -1
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	if d != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10896(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d int32
	if l0 == 2 {
		goto a
	}
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l0 != 0 {
		goto c
	}
	if 1073741823 < a {
		goto a
	}
	c = a + -1
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	if c == 0 {
		goto b
	}
a:
	return
b:
	Fn2143(m, l1)
	b = m.M
	goto a
c:
	if 1073741823 < a {
		goto a
	}
	d = a + -1
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	if d != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10906(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, g, b, h, o, p, i, f, q, c, d, e, r, j, k, l int32
	var s int64
	n = m.G0
	g = 16
	b = n - g
	m.G0 = b
	h = l1 & 255
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[197]))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	i = 16779635
	f = b + 8
	q = m.G0
	c = q - g
	m.G0 = c
	if f&1 == 0 {
		goto a
	}
	d = Fn12721(m, 8)
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(f) >> 1)
	j = 19579128
	k = d
c:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.G0 = c + 16
	m.G0 = b + 16
	return
d:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8586(m, c+4, i, f)
	a = m.M
	e = Fn12721(m, 12)
	a = m.M
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	j = 19579144
	k = e
	goto c
}
func Fn10907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, g, b, h, o, p, i, f, q, c, d, e, r, j, k, l int32
	var s int64
	n = m.G0
	g = 16
	b = n - g
	m.G0 = b
	h = l1 & 255
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[199]))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	i = 16779659
	f = b + 8
	q = m.G0
	c = q - g
	m.G0 = c
	if f&1 == 0 {
		goto a
	}
	d = Fn12721(m, 8)
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(f) >> 1)
	j = 19579128
	k = d
c:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.G0 = c + 16
	m.G0 = b + 16
	return
d:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8586(m, c+4, i, f)
	a = m.M
	e = Fn12721(m, 12)
	a = m.M
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	j = 19579144
	k = e
	goto c
}
func Fn10917(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var n, d, h, i, f, j, a, b, k, g, o, p, l, q, r, s int32
	var e int32
	n = m.G0
	d = n - 16
	m.G0 = d
	h = d + 8
	i = *(*int32)(unsafe.Add(c, uint32(l1)+40))
	f = 37
	if i < 0 {
		j = i ^ -2147483648
	} else {
		j = 87
	}
	switch j {
	default:
		a = 19585368
		b = f
	case 1:
		a = 19585405
		b = 21
	case 2:
		a = 19585426
		b = 47
	case 3:
		a = 19585473
		b = 92
	case 4:
		a = 19585565
		b = 43
	case 5:
		a = 19585608
		b = 51
	case 6:
		a = 19585659
		b = 14
	case 7:
		a = 19585673
		b = 15
	case 8:
		a = 19585688
		b = 18
	case 9:
		a = 19585706
		b = 30
	case 10:
		a = 19585736
		b = 22
	case 11:
		a = 19585758
		b = 35
	case 12:
		a = 19585793
		b = 62
	case 13:
		a = 19585855
		b = 67
	case 14:
		a = 19585922
		b = 59
	case 15:
		a = 19585981
		b = 43
	case 16:
		a = 19586024
		b = 72
	case 17:
		a = 19586096
		b = 83
	case 18:
		a = 19586179
		b = 20
	case 19:
		a = 19586199
		b = 33
	case 20:
		a = 19586232
		b = 45
	case 21:
		a = 19586277
		b = 30
	case 22:
		a = 19586307
		b = 42
	case 23:
		a = 19586349
		b = 43
	case 24:
		a = 19586392
		b = 31
	case 25:
		a = 19586423
		b = 106
	case 26:
		a = 19586529
		b = 105
	case 27:
		a = 19586634
		b = 24
	case 28:
		a = 19586658
		b = 43
	case 29:
		a = 19586701
		b = 30
	case 30:
		a = 19586731
		b = 76
	case 31:
		a = 19586807
		b = 67
	case 32:
		a = 19586874
		b = 66
	case 33:
		a = 19586940
		b = 39
	case 34:
		a = 19586979
		b = 43
	case 35, 61:
		a = 19587022
		b = 26
	case 36:
		a = 19587048
		b = 34
	case 37:
		a = 19587082
		b = 34
	case 38:
		a = 19587116
		b = 35
	case 39:
		a = 19587151
		b = 31
	case 40:
		a = 19587182
		b = 47
	case 41:
		a = 19587229
		b = 28
	case 42:
		a = 19587257
		b = 29
	case 43:
		a = 19587286
		b = 29
	case 44:
		a = 19587315
		b = 27
	case 45:
		a = 19587342
		b = 28
	case 46:
		a = 19587370
		b = 31
	case 47:
		a = 19587401
		b = 58
	case 48:
		a = 19587459
		b = 31
	case 49:
		a = 19587490
		b = 69
	case 50:
		a = 19587559
		b = 65
	case 51:
		a = 19587624
		b = 68
	case 52:
		a = 19587692
		b = 30
	case 53:
		a = 19587722
		b = 66
	case 54:
		a = 19587788
		b = 29
	case 55:
		a = 19587817
		b = 60
	case 56:
		a = 19587877
		b = 59
	case 57:
		a = 19587936
		b = 49
	case 58:
		a = 19587985
		b = 20
	case 59:
		a = 19588005
		b = 25
	case 60:
		a = 1
		b = 0
	case 62:
		a = 19588030
		b = 38
	case 63:
		a = 19588068
		b = 38
	case 64:
		a = 19588106
		b = 28
	case 65:
		a = 19588134
		b = 62
	case 66:
		a = 19588196
		b = 49
	case 67:
		a = 19588245
		b = 71
	case 68:
		a = 19588316
		b = 26
	case 69:
		a = 19588342
		b = 28
	case 70:
		a = 19588370
		b = 28
	case 71:
		a = 19588398
		b = 47
	case 72:
		a = 19588445
		b = 32
	case 73:
		a = 19588477
		b = 41
	case 74:
		a = 19588518
		b = 36
	case 75:
		a = 19588554
		b = 49
	case 76:
		a = 19588603
		b = 27
	case 77:
		a = 19588630
		b = 29
	case 78:
		a = 19588659
		b = 35
	case 79:
		a = 19588694
		b = 31
	case 80:
		a = 19588725
		b = 58
	case 81:
		a = 19588783
		b = 33
	case 82:
		a = 19588816
		b = 42
	case 83:
		a = 19588858
		b = 33
	case 84:
		a = 19588891
		b = 38
	case 85:
		a = 19588929
		b = f
	case 86:
		a = 19588966
		b = 24
	case 87:
		a = 19588990
		b = 102
	case 88:
		a = 19589092
		b = 57
	case 89:
		a = 19589149
		b = 47
	case 90:
		a = 19589196
		b = 25
	case 91:
		a = 19589221
		b = 27
	case 92:
		a = 19589248
		b = 38
	case 93:
		a = 19589286
		b = 30
	case 94:
		a = 19589316
		b = 41
	case 95:
		a = 19589357
		b = 32
	case 96:
		a = 19589389
		b = 35
	case 97:
		a = 19589424
		b = 36
	case 98:
		a = 19589460
		b = 47
	case 99:
		a = 19589507
		b = 63
	case 100:
		a = 19589570
		b = 39
	case 101:
		a = 19589609
		b = 51
	case 102:
		a = 19589660
		b = f
	case 103:
		a = 19589697
		b = 40
	case 104:
		a = 19589737
		b = 67
	case 105:
		a = 19589804
		b = 31
	case 106:
		a = 19589835
		b = 83
	case 107:
		a = 19589918
		b = 86
	case 108:
		a = 19590004
		b = 101
	case 109:
		a = 19590105
		b = 69
	case 110:
		a = 19590174
		b = 29
	case 111:
		a = 19590203
		b = 162
	case 112:
		a = 19590365
		b = 118
	}
	*(*int32)(unsafe.Add(c, uint32(h)+4)) = b
	*(*int32)(unsafe.Add(c, uint32(h))) = a
	k = *(*int32)(unsafe.Add(c, uint32(d)+8))
	g = *(*int32)(unsafe.Add(c, uint32(d)+12))
	if -1 < g {
		if k == 0 {
			if g != 0 {
				r = 0
				s = *(*int32)(unsafe.Add(c, _consts[2]))
				Fn4115(m, s, 16909038)
				c = m.M
				e = r
			} else {
				e = 20276568
			}
		} else {
			l = 0
			q = Fn3049(m, k, g, 1, l, l)
			c = m.M
			e = q
		}
	} else {
		o = 0
		p = *(*int32)(unsafe.Add(c, _consts[2]))
		Fn4115(m, p, 16908986)
		c = m.M
		e = o
	}
	if e != 0 {
		*(*int32)(unsafe.Add(c, uint32(l0))) = 0
		*(*int32)(unsafe.Add(c, uint32(l0)+4)) = e
		m.G0 = d + 16
		return
	}
	Fn8539(m, 19764444)
	c = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, g, e, f, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if b == 0 {
		e = 20199788
		f = *(*int32)(unsafe.Add(a, _consts[95]))
		if 1073741823 < f {
			c = e
		} else {
			*(*int32)(unsafe.Add(a, _consts[95])) = f + 1
			c = e
		}
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741824 <= d {
			c = b
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
			g = *(*int32)(unsafe.Add(a, uint32(l1)+60))
			c = g
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	return
}
func Fn10935(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, t, u, v, w, c, d, h, x, i, j, k, l, n, o, y int32
	var e, f, p, q, r, z, A, s, B, g int32
	_ = x
	b = *(*int32)(unsafe.Add(a, _consts[166]))
	if b <= -1 {
		goto c
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = b + 1
	u = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if u == t {
		s = b
		goto d
	}
	v = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if d == 1 {
		goto e
	}
	h = d
f:
	*(*uint8)(unsafe.Add(a, _consts[167])) = uint8(h)
	if d != 1 {
		goto a
	}
	x = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto g
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[173]))
	if l == k {
		goto h
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[174]))
	y = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, _consts[175])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[173])) = n
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(n)
	e = k
i:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto b
	}
	Fn2143(m, f)
	a = m.M
b:
	r = e + 4
	if l<<2 != r {
		e = r
		goto i
	}
	if y == 0 {
		goto a
	}
	Fn12724(m, o)
	a = m.M
a:
	m.G0 = c + 16
	A = *(*int32)(unsafe.Add(a, _consts[166]))
	s = A + -1
d:
	*(*int32)(unsafe.Add(a, _consts[166])) = s
	return 1
c:
	B = m.G0
	g = B - 16
	m.G0 = g
	if b != -1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, g+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = v
	goto f
h:
	z = 0
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(z)
	goto a
g:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, g, c, h, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e < 1073741824 {
		c = b
		h = e
		goto a
	}
	d = b
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	d = c
	goto b
c:
	f = 20199788
	g = *(*int32)(unsafe.Add(a, _consts[95]))
	if 1073741823 < g {
		d = f
		goto b
	}
	c = f
	h = g
	goto a
}
func Fn11127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, d, b, e, h, c, i int32
	var f int64
	g = m.G0
	d = 32
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	f = base.I64_extend_i32_u(int32(4630)) << 32
	e = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+e)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	h = m.G0
	c = h - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 17042758
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + e
	Fn11141(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, o, b, e, i, j, p, k, f, l, g, q, r, s, t int32
	var u, d, v, h int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(n-c) {
		goto c
	}
	o = m.G0
	b = o - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	i = 0
	Fn8629(m, i, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = u
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = j << 1
	if uint32(e) < uint32(k) {
		goto f
	}
	f = e
g:
	l = 8
	if uint32(l) < uint32(f) {
		goto h
	}
	g = l
i:
	Fn11118(m, b+4, j, p, g)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 1 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, r, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = k
	goto g
h:
	g = f
	goto i
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	m.G0 = b + 16
	goto e
}
func Fn11145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 19643063, 4)
	a = m.M
	if g != 0 {
		return 1
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(base.B2i32(l1 == 10))
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	return i
}
func Fn11161(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, r, e, s, H, f, t, I, g, u, J, h, v, w, K int32
	var i, x, L, j, y, N, z, A, B, k, l, O, n, P, C, D int32
	var Q, E, o, F, d, R, G, p, q int32
	c = 1
	if uint32(l0) < 888 {
		b = c
		goto a
	}
	if uint32(l0) < 262142 {
		goto c
	}
	if l0 == 917505 {
		b = c
		goto a
	}
	if uint32(l0+-917536) < 96 {
		b = c
		goto a
	}
	if uint32(l0+-917760) < 240 {
		b = c
		goto a
	}
	if uint32(l0+-983040) < 65534 {
		b = c
		goto a
	}
	b = base.B2i32(uint32(l0+-1048576) < 65534)
a:
	return b
c:
	r = 0
	if uint32(l0) < 111356 {
		goto d
	}
	e = 30
e:
	s = e + 15
	H = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[201])))
	if uint32(l0) < uint32(H&2097151) {
		goto f
	}
	f = s
g:
	t = f + 7
	I = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[201])))
	if uint32(l0) < uint32(I&2097151) {
		goto h
	}
	g = t
i:
	u = g + 4
	J = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[201])))
	if uint32(l0) < uint32(J&2097151) {
		goto j
	}
	h = u
k:
	v = 2
	w = h + v
	K = *(*int32)(unsafe.Add(a, uint32(w<<(uint(v)%32))+uint32(_consts[201])))
	if uint32(l0) < uint32(K&2097151) {
		goto l
	}
	i = w
m:
	x = i + 1
	L = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[201])))
	if uint32(l0) < uint32(L&2097151) {
		goto n
	}
	j = x
o:
	y = 2
	N = *(*int32)(unsafe.Add(a, uint32(j<<(uint(y)%32))+uint32(_consts[201])))
	z = 11
	A = N << (uint(z) % 32)
	B = l0 << (uint(z) % 32)
	k = base.B2i32(A == B) + base.B2i32(uint32(A) < uint32(B)) + j
	l = k << (uint(y) % 32)
	O = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	n = int32(uint32(O) >> 21)
	if 58 < uint32(k) {
		D = 1461
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	C = int32(uint32(P) >> 21)
	if k == 0 {
		E = r
		o = C
		goto q
	}
	D = C
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
	E = Q & 2097151
	o = D
q:
	if o+(n^-1) == 0 {
		q = n
		goto b
	}
	F = 0
	d = n
r:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[204]))))
	G = F + R
	if uint32(l0-E) < uint32(G) {
		q = d
		goto b
	}
	p = d + 1
	if o+-1 != p {
		F = G
		d = p
		goto r
	}
	q = p
b:
	return q&1 ^ 1
d:
	e = r
	goto e
f:
	f = e
	goto g
h:
	g = f
	goto i
j:
	h = g
	goto k
l:
	i = h
	goto m
n:
	j = i
	goto o
}
func Fn11175(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, d, b, e, h, c, i int32
	var f int64
	g = m.G0
	d = 32
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	f = base.I64_extend_i32_u(int32(4630)) << 32
	e = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+e)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	h = m.G0
	c = h - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 17042663
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + e
	Fn11141(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, g, h, i, f int32
	b = 1
	if l2&b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = int32(uint32(l2) >> 1)
	e = c + d
	if uint32(e) < uint32(c) {
		f = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(e) {
		f = b
		goto a
	}
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, h+c, l1, d)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	return 0
a:
	return f
b:
	i = Fn8793(m, l0, 19643260, l1, l2)
	a = m.M
	f = i
	goto a
}
func Fn11331(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19761832
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19620828
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8568(m, l0, 20516184, 4943, 19760628, 13, a+4)
	b = m.M
	m.G0 = a + c
	return
}
func Fn11335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, i, p, b, e, j, k, q, l, n, f, g, r, s, t int32
	var u, v, d, w, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(o-c) {
		goto c
	}
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	j = 0
	Fn8629(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = v
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 8
	n = k << 1
	if uint32(e) < uint32(n) {
		goto f
	}
	f = e
g:
	if uint32(f) < uint32(l) {
		goto h
	}
	g = f
i:
	Fn11338(m, b+4, k, q, g, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = n
	goto g
h:
	g = l
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = b + 16
	goto e
}
func Fn11385(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	if l2 != 0 {
		b = l2 << 2
		c = Fn12722(m, b)
		a = m.M
		if c == 0 {
			Fn8566(m, 4, b)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
			*(*int32)(unsafe.Add(a, uint32(l0))) = l2
			if b == 0 {
			} else {
				base.MemoryCopy(m, c, l1, b)
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
			return
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
		return
	}
}
func Fn11390(m *base.Module, l0 int32) {
	a := m.M
	var c, d, f, g, e, h, b, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
		f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if f == d {
		} else {
			Fn12725(m, c)
			a = m.M
		}
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if g == 2 {
		h = m.G0
		b = h - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20104436
		i = 1
		*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i)
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20104496
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
		Fn11141(m, b+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if l0 == -1 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + -1
			if e != 1 {
			} else {
				Fn12725(m, l0)
				a = m.M
			}
		}
		return
	}
}
func Fn11394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, c int32
	if -1 < l3 {
		if l1 == 0 {
			e = Fn12722(m, l3)
			a = m.M
			b = e
		} else {
			d = Fn12727(m, l2, l3)
			a = m.M
			b = d
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
			return
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
		c = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn11407(m *base.Module, l0 int32) {
	a := m.M
	var i, d, e, j, k, f, c, g, h, l, n, o, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 1 {
		o = m.G0
		b = o - 16
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 60
		*(*int32)(unsafe.Add(a, uint32(b))) = 19765564
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
		Fn8589(m, 16780778, b+8, 19765624)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if e != 0 {
			l = *(*int32)(unsafe.Add(a, uint32(d+4)))
			n = *(*int32)(unsafe.Add(a, uint32(d+12)))
			Fn8562(m, e, l, n)
			a = m.M
			return
		}
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[0]))
		f = k + 88
		c = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = d
		if c == j {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < g {
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = h
				if h != 0 {
				} else {
					Fn2143(m, c)
					a = m.M
				}
			}
		}
		return
	}
}
func Fn11412(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, d, f, h, i, g, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	}
	if -1 < c {
		if e == 0 {
			if c != 0 {
				k = 0
				l = *(*int32)(unsafe.Add(a, _consts[2]))
				Fn4115(m, l, 16909038)
				a = m.M
				b = k
			} else {
				b = 20276568
			}
		} else {
			g = 0
			j = Fn3049(m, e, c, 1, g, g)
			a = m.M
			b = j
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, i, 16908986)
		a = m.M
		b = h
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		return
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, i, p, b, e, j, k, q, l, n, f, g, r, s, t int32
	var u, v, d, w, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(o-c) {
		goto c
	}
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	j = 0
	Fn8629(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = v
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 8
	n = k << 1
	if uint32(e) < uint32(n) {
		goto f
	}
	f = e
g:
	if uint32(f) < uint32(l) {
		goto h
	}
	g = f
i:
	Fn11411(m, b+4, k, q, g, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = n
	goto g
h:
	g = l
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = b + 16
	goto e
}
func Fn11464(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, d, f, h, i, g, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, _consts[83]))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	}
	if -1 < c {
		if e == 0 {
			if c != 0 {
				k = 0
				l = *(*int32)(unsafe.Add(a, _consts[2]))
				Fn4115(m, l, 16909038)
				a = m.M
				b = k
			} else {
				b = 20276568
			}
		} else {
			g = 0
			j = Fn3049(m, e, c, 1, g, g)
			a = m.M
			b = j
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, i, 16908986)
		a = m.M
		b = h
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		return
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, e, f, u, v, d, w, j, g, k, l, c, x, n, o, h int32
	var i, p, b, y, z, q, r, s int32
	_, _ = w, x
	if 1029 < uint32(l1+5) {
		goto c
	}
	b = l1<<4 + 20253584
a:
	if b == 0 {
		return -1
	}
	if l2 == 0 {
		goto d
	}
	y = Fn509(m, l0, b, l2)
	a = m.M
	q = y
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	return q
c:
	if 2147483646 < uint32(l1+1073741823) {
		goto f
	}
	t = 0
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	if f == t {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = v + -1
	Fn2196(m, f)
	a = m.M
	g = f
h:
	k = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(g+12))) = l1 ^ k - k
	l = 8
	*(*int32)(unsafe.Add(a, uint32(g+l))) = int32(uint32(l1)>>30)&2 | l
	b = g
	goto a
f:
	c = Fn2371(m, 20)
	a = m.M
	if c != 0 {
		goto i
	}
	x = Fn4136(m)
	a = m.M
	b = 0
	goto a
g:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		w = Fn4136(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	j = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < j {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = j + 1
j:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	g = d
	goto h
i:
	n = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < o {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = o + 1
k:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(l1)>>30)&2 | 16
	h = c + 12
	i = l1 ^ n - n
l:
	*(*int32)(unsafe.Add(a, uint32(h))) = i & 1073741823
	p = int32(uint32(i) >> 30)
	if p != 0 {
		h = h + 4
		i = p
		goto l
	}
	b = c
	goto a
d:
	z = Fn511(m, l0, b)
	a = m.M
	q = z
	goto e
}
func Fn11478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, d, f, h, i, g, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, _consts[16]))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	}
	if -1 < c {
		if e == 0 {
			if c != 0 {
				k = 0
				l = *(*int32)(unsafe.Add(a, _consts[2]))
				Fn4115(m, l, 16909038)
				a = m.M
				b = k
			} else {
				b = 20276568
			}
		} else {
			g = 0
			j = Fn3049(m, e, c, 1, g, g)
			a = m.M
			b = j
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, i, 16908986)
		a = m.M
		b = h
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		return
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, d, f, h, i, g, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	}
	if -1 < c {
		if e == 0 {
			if c != 0 {
				k = 0
				l = *(*int32)(unsafe.Add(a, _consts[2]))
				Fn4115(m, l, 16909038)
				a = m.M
				b = k
			} else {
				b = 20276568
			}
		} else {
			g = 0
			j = Fn3049(m, e, c, 1, g, g)
			a = m.M
			b = j
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, i, 16908986)
		a = m.M
		b = h
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		return
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11481(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, d, f, h, i, g, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	}
	if -1 < c {
		if e == 0 {
			if c != 0 {
				k = 0
				l = *(*int32)(unsafe.Add(a, _consts[2]))
				Fn4115(m, l, 16909038)
				a = m.M
				b = k
			} else {
				b = 20276568
			}
		} else {
			g = 0
			j = Fn3049(m, e, c, 1, g, g)
			a = m.M
			b = j
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, i, 16908986)
		a = m.M
		b = h
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		return
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, d, f, h, i, g, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	}
	if -1 < c {
		if e == 0 {
			if c != 0 {
				k = 0
				l = *(*int32)(unsafe.Add(a, _consts[2]))
				Fn4115(m, l, 16909038)
				a = m.M
				b = k
			} else {
				b = 20276568
			}
		} else {
			g = 0
			j = Fn3049(m, e, c, 1, g, g)
			a = m.M
			b = j
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, i, 16908986)
		a = m.M
		b = h
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		return
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, i, p, b, e, j, k, q, l, n, f, g, r, s, t int32
	var u, v, d, w, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(o-c) {
		goto c
	}
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	j = 0
	Fn8629(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = v
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 8
	n = k << 1
	if uint32(e) < uint32(n) {
		goto f
	}
	f = e
g:
	if uint32(f) < uint32(l) {
		goto h
	}
	g = f
i:
	Fn11491(m, b+4, k, q, g, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = n
	goto g
h:
	g = l
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = b + 16
	goto e
}
func Fn11502(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, g, h, f, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		e = d
		b = c
		for {
			g = *(*int32)(unsafe.Add(a, uint32(b)))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b+4)))
				Fn12725(m, h)
				a = m.M
			}
			f = e + -1
			if f != 0 {
				e = f
				b = b + 12
				continue
			}
			break
			break
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
	} else {
		Fn12725(m, c)
		a = m.M
	}
	return
}
func Fn11505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, a, f, g, h int32
	var d int64
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	d = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d | base.I64_extend_i32_u(l0+4)
	*(*int64)(unsafe.Add(b, uint32(a))) = d | base.I64_extend_i32_u(l0)
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = Fn8793(m, f, g, 16777355, a)
	b = m.M
	m.G0 = a + c
	return h
}
func Fn11536(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, c, d, e, h, a int32
	var f int64
	g = m.G0
	c = g - 16
	m.G0 = c
	d = int32(1) << (uint(l0) % 32)
	if 26 < uint32(l0&31) {
		*(*int64)(unsafe.Add(b, uint32(c)+8)) = base.I64_extend_i32_u(d)
		e = 8
		h = m.G0
		a = h - 32
		m.G0 = a
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = 43
		*(*int32)(unsafe.Add(b, uint32(a))) = 20106412
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = 19772092
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + e
		f = 32
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(f)%64) | base.I64_extend_i32_u(a+e)
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(f)%64) | base.I64_extend_i32_u(a)
		Fn8589(m, 16780435, a+16, 19772676)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = c + 16
		return int32(int64(d) | int64(int32(1073741824)))
	}
}
func Fn11618(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, g, h, f, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		e = d
		b = c
		for {
			g = *(*int32)(unsafe.Add(a, uint32(b)))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b+4)))
				Fn12725(m, h)
				a = m.M
			}
			f = e + -1
			if f != 0 {
				e = f
				b = b + 12
				continue
			}
			break
			break
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
	} else {
		Fn12725(m, c)
		a = m.M
	}
	return
}
func Fn11639(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, h, i, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == -1 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if e == 0 {
		} else {
			b = d
			f = e
			for {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if h == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(b+4)))
					Fn12725(m, i)
					a = m.M
				}
				g = f + -1
				if g != 0 {
					b = b + 16
					f = g
					continue
				}
				break
				break
			}
		}
		if c == 0 {
		} else {
			Fn12725(m, d)
			a = m.M
		}
	}
	return
}
func Fn11646(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, c, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 33
	if d < b {
		goto c
	}
	e = d
d:
	switch e + -33 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	Fn12725(m, i)
	a = m.M
	goto a
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h <= 0 {
		goto a
	}
	c = 12
	goto b
e:
	if b == -1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto a
	}
	c = 32
	goto b
c:
	e = b
	goto d
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto a
	}
	c = 8
	goto b
}
func Fn11649(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, g, h, f, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		e = d
		b = c
		for {
			g = *(*int32)(unsafe.Add(a, uint32(b)))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b+4)))
				Fn12725(m, h)
				a = m.M
			}
			f = e + -1
			if f != 0 {
				e = f
				b = b + 16
				continue
			}
			break
			break
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
	} else {
		Fn12725(m, c)
		a = m.M
	}
	return
}
func Fn11707(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, b, g int32
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(e) < 2 {
		Fn12725(m, l0)
		a = m.M
		m.G0 = c + 16
		return
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(c+4)
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16779917
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19778472
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, e, f, a, g int32
	var d int64
	if l2 == 0 {
		goto a
	}
	c = l2 + -1
	if uint32(l1) <= uint32(c) {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0+c))))
	switch e + -10 {
	case 0:
		goto a
	default:
	case 3:
		goto c
	}
	return 0
d:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l2))))
	return base.B2i32(g != 10)
a:
	return 1
c:
	if uint32(l2) < uint32(l1) {
		goto d
	}
	goto a
b:
	f = m.G0
	a = f - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	d = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d | base.I64_extend_i32_u(a+12)
	Fn8589(m, 16778292, a+16, 19770572)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, e, g, h, a, i, c int32
	var f int64
	d = 1
	if l2 == l1 {
		c = d
		goto a
	}
	if uint32(l1) <= uint32(l2) {
		goto b
	}
	e = l0 + l2
	g = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	switch g + -10 {
	case 0:
		goto c
	default:
	case 3:
		c = d
		goto a
	}
	return 0
a:
	return c
c:
	if l2 == 0 {
		c = d
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e+-1))))
	c = base.B2i32(i != 13)
	goto a
b:
	h = m.G0
	a = h - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l2
	f = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = f | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f | base.I64_extend_i32_u(a+12)
	Fn8589(m, 16778292, a+16, 19770556)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, i, b, d, j, k, e int32
	var f int64
	if l2 != 0 {
		goto a
	}
	d = 0
b:
	if uint32(l1) <= uint32(l2) {
		e = d
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l2))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[205]))))
	e = d ^ k
c:
	return e & 1
a:
	c = l2 + -1
	if !(uint32(l1) <= uint32(c)) {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
		h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[205]))))
		d = h
		goto b
	}
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	f = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+12)
	Fn8589(m, 16778292, b+16, 19770588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11768(m *base.Module, l0 int32) {
	a := m.M
	var e, b, c, d, f, g, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == -1 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
		if c != 1 {
		} else {
			Fn11675(m, b+16)
			a = m.M
			if b == -1 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + -1
				if d != 1 {
				} else {
					Fn12724(m, b)
					a = m.M
				}
			}
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			Fn12725(m, g)
			a = m.M
		}
		h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if h == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			Fn12725(m, i)
			a = m.M
		}
	}
	return
}
func Fn11777(m *base.Module, l0 int32) {
	a := m.M
	var h, d, c, e, i, b, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 2 {
	} else {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
		if d == 255 {
		} else {
			if d == 2 {
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				e = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(c))) = e + -1
				if e != 1 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					Fn11504(m, c, i)
					a = m.M
				}
			}
		}
		b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = f + -1
		if f != 1 {
		} else {
			Fn11675(m, b+16)
			a = m.M
			if b == -1 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + -1
				if g != 1 {
				} else {
					Fn12724(m, b)
					a = m.M
				}
			}
		}
	}
	return
}
func Fn11783(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, h, b, f, g int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if d == 255 {
	} else {
		if d == 2 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			e = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = e + -1
			if e != 1 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				Fn11504(m, c, h)
				a = m.M
			}
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f + -1
	if f != 1 {
	} else {
		Fn11675(m, b+16)
		a = m.M
		if b == -1 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(b)+4))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + -1
			if g != 1 {
			} else {
				Fn12724(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn11848(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, q, r, s int32
	var d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		c = h
	} else {
		c = 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if s != 0 {
		d = r
	} else {
		d = 0
	}
	return f<<3 + g + c + j + (k+l+n)*12 + (o+p+q)<<2 + d
}
func Fn11860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var k, c, t, f, g, h, l, n, o, p, q, i, j, d, u, a int32
	var e, r, s int64
	if uint32(l5) < uint32(l4) {
		goto a
	}
	if uint32(l3) < uint32(l5) {
		goto a
	}
	k = 0
	c = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	if uint32(l5-l4) < uint32(c) {
		j = k
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	f = 0
	if c == f {
		i = f
		goto c
	}
	g = t
	h = l2 + l4
	l = c
d:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if n != o {
		goto e
	}
	p = 1
	q = l + -1
	if q != 0 {
		g = g + p
		h = h + p
		l = q
		goto d
	}
	i = f
c:
	if i != 0 {
		j = k
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l4
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c + l4
	j = 1
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	return
a:
	d = 19777932
	u = m.G0
	a = u - 32
	m.G0 = a
	if uint32(l3) < uint32(l4) {
		goto f
	}
	if uint32(l3) < uint32(l5) {
		goto g
	}
	e = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l5
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e | base.I64_extend_i32_u(a+8)
	Fn8589(m, 16778123, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = n - o
	goto c
h:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e | base.I64_extend_i32_u(a+8)
	Fn8589(m, 16778798, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	s = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s | base.I64_extend_i32_u(a+8)
	Fn8589(m, 16778798, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	r = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = r | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r | base.I64_extend_i32_u(a+8)
	Fn8589(m, 16778741, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, f, b, g, h, e, c int32
	d = 0
	if uint32(l3) <= uint32(l4) {
		c = d
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l4))))
	if f == b {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if g&255 == b {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if h&255 != b {
		c = d
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4 + e
	c = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
}
func Fn11927(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, b, c, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn12725(m, e)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Fn12725(m, g)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
		if c != 1 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			Fn11034(m, b, h)
			a = m.M
		}
	}
	return
}
func Fn11952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, e, k, f, g, l, b, n, c, o, p int32
	var h, i int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	d = int32(uint32(l1)>>(uint(j)%32)) + -2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) <= uint32(d) {
		n = m.G0
		c = n - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		i = base.I64_extend_i32_u(int32(4630)) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = i | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = i | base.I64_extend_i32_u(c+12)
		Fn8589(m, 16778292, c+16, 19776004)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = k + d*12
		g = *(*int32)(unsafe.Add(a, uint32(f)+8))
		if uint32(l2) < uint32(g) {
			o = *(*int32)(unsafe.Add(a, uint32(f)+4))
			p = *(*int32)(unsafe.Add(a, uint32(o+l2<<2)))
			return p
		}
		l = m.G0
		b = l - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
		h = base.I64_extend_i32_u(int32(4630)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = h | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = h | base.I64_extend_i32_u(b+12)
		Fn8589(m, 16778292, b+16, 19776020)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn12001(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, q, r, s int32
	var d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		c = h
	} else {
		c = 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if s != 0 {
		d = r
	} else {
		d = 0
	}
	return f<<3 + g + c + j + (k+l+n)*12 + (o+p+q)<<2 + d
}
func Fn12068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, i, p, b, e, j, k, q, l, n, f, g, r, s, t int32
	var u, v, d, w, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(o-c) {
		goto c
	}
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	j = 0
	Fn8629(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = v
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 8
	n = k << 1
	if uint32(e) < uint32(n) {
		goto f
	}
	f = e
g:
	if uint32(f) < uint32(l) {
		goto h
	}
	g = f
i:
	Fn12062(m, b+4, k, q, g, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = n
	goto g
h:
	g = l
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = b + 16
	goto e
}
func Fn12076(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, b, g int32
	var h, i int64
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 10 {
		h = *(*int64)(unsafe.Add(a, uint32(l1)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		i = *(*int64)(unsafe.Add(a, uint32(l1)+4))
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = c + 16
		return
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(l1)
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16779212
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19780412
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d int32
	var e, f, g int64
	if l2 == 0 {
		c = 1
		goto a
	}
	b = Fn12722(m, l2)
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		c = b
		goto a
	}
	base.MemoryCopy(m, b, l1, l2)
	c = b
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
	e = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g
	return
b:
	Fn8566(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, i, j, k, l int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if 128 < uint32(b) {
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		k = *(*int32)(unsafe.Add(a, uint32(j)+16))
		l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, h, i)
		a = m.M
		return l
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, l0+c, b-c)
	a = m.M
	return g
}
func Fn12147(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b int32
	if l2 != 0 {
		b = Fn12722(m, l2)
		a = m.M
		if b == 0 {
			Fn8566(m, 1, l2)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			*(*int32)(unsafe.Add(a, uint32(l0))) = l2
			if l2 == 0 {
			} else {
				base.MemoryCopy(m, b, l1, l2)
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
			return
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		return
	}
}
func Fn12170(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, g, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2147483649 < uint32(b) {
		goto a
	}
	if b < 0 {
		goto b
	}
	c = 2
c:
	switch c {
	case 0:
		goto a
	case 1:
		goto d
	default:
	}
	if b != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn12725(m, e)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto a
	}
	d = 16
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	Fn12725(m, h)
	a = m.M
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto a
	}
	d = 8
	goto e
b:
	c = b ^ -2147483648
	goto c
}
func Fn12194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, i, e, f, j, k, b, l int32
	var n int64
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = i + 1
	if uint32(d) < uint32(e) {
		f = d
	} else {
		f = e
	}
	Fn12195(m, c+8, h, d, f)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = Fn12721(m, 20)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
		l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = n
		m.G0 = c + 16
		return b
	}
	Fn8566(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12207(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, b, e, f int32
	d = 1
	if l1&d == 0 {
		f = Fn8793(m, l0, 20103920, 20103614, l1)
		c = m.M
		return f
	}
	a = int32(uint32(l1) >> 1)
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if uint32(6-b) < uint32(a) {
		e = d
	} else {
		if a == 0 {
		} else {
			base.MemoryCopy(m, l0+b+4, int32(20103614), a)
		}
		*(*int32)(unsafe.Add(c, uint32(l0))) = b + a
		e = 0
	}
	return e
}
func Fn12211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, a, b, f, e int32
	d = 1
	if l2&d == 0 {
		goto b
	}
	a = int32(uint32(l2) >> 1)
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if uint32(6-b) < uint32(a) {
		e = d
		goto a
	}
	if a == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+b+4, l1, a)
c:
	*(*int32)(unsafe.Add(c, uint32(l0))) = b + a
	return 0
a:
	return e
b:
	f = Fn8793(m, l0, 20103920, l1, l2)
	c = m.M
	e = f
	goto a
}
func Fn12240(m *base.Module) {
	a := m.M
	var d, b, e, c, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	Fn12213(m, b+4, b+15, 20105840, 109)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if e != 3 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)+8))
		f = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.T0[f].(func(*base.Module, int32))(m, c)
		a = m.M
	}
	Fn12221(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, o, b, e, i, j, p, k, f, l, g, q, r, s, t int32
	var u, d, v, h int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(n-c) {
		goto c
	}
	o = m.G0
	b = o - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	i = 0
	Fn8629(m, i, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = u
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = j << 1
	if uint32(e) < uint32(k) {
		goto f
	}
	f = e
g:
	l = 8
	if uint32(l) < uint32(f) {
		goto h
	}
	g = l
i:
	Fn12223(m, b+4, j, p, g)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 1 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, r, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = k
	goto g
h:
	g = f
	goto i
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	m.G0 = b + 16
	goto e
}
func Fn12301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, i, p, b, e, j, k, q, l, n, f, g, r, s, t int32
	var u, v, d, w, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(o-c) {
		goto c
	}
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	j = 0
	Fn8629(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = v
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 8
	n = k << 1
	if uint32(e) < uint32(n) {
		goto f
	}
	f = e
g:
	if uint32(f) < uint32(l) {
		goto h
	}
	g = f
i:
	Fn12273(m, b+4, k, q, g, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = n
	goto g
h:
	g = l
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = b + 16
	goto e
}
func Fn12312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		i = Fn12437(m, l0, l1, a, 0)
		b = m.M
		f = i
	} else {
		c = 0
		h = Fn12437(m, l0, l1, c, c)
		b = m.M
		f = h
	}
	m.G0 = a + 16
	return f
}
func Fn12320(m *base.Module, l0 int32, l1 int32) int32 {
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
		g = Fn12341(m, 0, 1000, a+8)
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
func Fn12325(m *base.Module, l0 int32) int64 {
	b := m.M
	var c, f, a, g int32
	var d, h, e int64
	_ = g
	c = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 0
	d = 1000000000
	g = Fn12341(m, c, d, a+8)
	b = m.M
	h = *(*int64)(unsafe.Add(b, uint32(a)+8))
	e = base.I64_div_u_s(h, d)
	if l0 == c {
	} else {
		*(*int64)(unsafe.Add(b, uint32(l0))) = e
	}
	m.G0 = a + 16
	return e
}
func Fn12329(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	c := m.M
	var f, a, b, d int32
	var g, e int64
	f = m.G0
	a = f - 16
	m.G0 = a
	b = Fn12356(m, l0, l1, l2&255, a+8)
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
		*(*int32)(unsafe.Add(c, _consts[100])) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn12332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, d, g, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	c = Fn12354(m, l0, a+8, 1, a+4)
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
		*(*int32)(unsafe.Add(b, _consts[100])) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn12335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, d, g, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	c = Fn12359(m, l0, a+8, 1, a+4)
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
		*(*int32)(unsafe.Add(b, _consts[100])) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn12378(m *base.Module, l0 int32) int64 {
	c := m.M
	var f, a, b, d int32
	var g, e int64
	f = m.G0
	a = f - 16
	m.G0 = a
	b = Fn12358(m, l0, a+8)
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
		*(*int32)(unsafe.Add(c, _consts[100])) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn12382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, f, d int32
	e = m.G0
	a = e - 16
	m.G0 = a
	c = Fn12365(m, l0, l1, l2, l3, a+12)
	b = m.M
	if c == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(a)+12))
		d = f
	} else {
		*(*int32)(unsafe.Add(b, _consts[100])) = c
		d = -1
	}
	m.G0 = a + 16
	return d
}
func Fn12410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, z, i, e, A, B, f, C, g, D, n, h, E, j, c, o int32
	var p, q, r, k, s, t, u, l, v, w, F, d, x, G, H, y int32
	_ = H
	a = *(*int32)(unsafe.Add(b, _consts[206]))
	if l0 != 0 {
		goto e
	}
	z = Fn12684(m, a)
	b = m.M
	i = z + 1
	e = Fn12721(m, i)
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
	*(*int32)(unsafe.Add(b, _consts[100])) = 48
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
		*(*int32)(unsafe.Add(b, _consts[100])) = 68
		return G
	}
	H = Fn12679(m, l0, a)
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
func Fn12412(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, d, e, h, i, c, j, f int32
	g = m.G0
	a = g - 32
	m.G0 = a
	d = Fn12345(m, l0, a+8)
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
	*(*int32)(unsafe.Add(b, _consts[100])) = c
	f = j
	goto b
}
func Fn12441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, y, c, l, n, z, o, p, f, A, q, g, d, B, r int32
	var s, h, C, i, D, E, t, u, j, F, G, k, v, H, w, I int32
	var J, K, e int32
	_, _, _, _ = A, D, G, K
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	y = m.G0
	c = y - 16
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch l + -46 {
	case 0:
		goto e
	case 1:
		k = l0
		goto a
	default:
	}
	if l != 0 {
		f = l0
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, _consts[206]))
	if p != 0 {
		k = p
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[100])) = 48
	e = -1
b:
	m.G0 = c + 16
	m.G0 = b + 16
	return e
g:
	H = *(*int32)(unsafe.Add(a, uint32(b+12)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = Fn12684(m, w)
	a = m.M
	if uint32(H) < uint32(I+1) {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = Fn12680(m, J, w)
	a = m.M
	e = v
	goto b
a:
	v = Fn12442(m, k, l1, c+12)
	a = m.M
	if v != -1 {
		goto g
	}
	e = -1
	goto b
c:
	A = 0
	q = *(*int32)(unsafe.Add(a, _consts[207]))
	g = *(*int32)(unsafe.Add(a, _consts[206]))
	d = Fn12684(m, g)
	a = m.M
	B = Fn12684(m, f)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g+d+-1))))
	s = base.B2i32(r != 47)
	h = d + B + s + 1
	C = *(*int32)(unsafe.Add(a, _consts[208]))
	if uint32(h) <= uint32(C) {
		t = q
		u = g
		goto i
	}
	i = Fn12727(m, q, h)
	a = m.M
	if i == 0 {
		goto f
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[208])) = h
	*(*int32)(unsafe.Add(a, _consts[207])) = i
	E = *(*int32)(unsafe.Add(a, _consts[206]))
	t = i
	u = E
i:
	j = Fn12680(m, t, u)
	a = m.M
	if r == 47 {
		goto j
	}
	F = 47
	*(*uint16)(unsafe.Add(a, uint32(j+d))) = uint16(F)
j:
	G = Fn12680(m, j+d+s, f)
	a = m.M
	k = j
	goto a
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if n == 0 {
		goto d
	}
	if n == 47 {
		goto k
	}
	o = 0
l:
	f = l0 + o
	goto c
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if z == 0 {
		goto d
	}
	o = 2
	goto l
h:
	*(*int32)(unsafe.Add(a, _consts[100])) = 68
	e = -1
	goto b
}
func Fn12443(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(d, _consts[100])) = 48
	return -1
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return c * 65536
}
func Fn12444(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var n, c, d, e, o, p, b, f, g, h, q, i, j, k, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	d = Fn12404(m, l0, c+12, 20541020, 20541024, 1)
	a = m.M
	e = -1
	if d != e {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 44
	b = e
c:
	m.G0 = c + 16
	if b < 0 {
		l = -1
		goto a
	}
	if 0 <= l1 {
		goto d
	}
	g = 28
e:
	*(*int32)(unsafe.Add(a, _consts[100])) = g
	h = -1
f:
	if h == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn12439(m)
	a = m.M
	i = Fn12343(m, b)
	a = m.M
	if i != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[100])) = q
	return -1
a:
	return l
b:
	o = *(*int32)(unsafe.Add(a, _consts[122]))
	p = Fn12380(m, d, o, 268435456)
	a = m.M
	b = p
	goto c
g:
	Fn12439(m)
	a = m.M
	j = Fn12343(m, b)
	a = m.M
	if j != 0 {
		goto j
	}
	k = 0
k:
	l = k
	goto a
d:
	f = Fn12348(m, b, l1)
	a = m.M
	if f != 0 {
		g = f
		goto e
	}
	h = 0
	goto f
h:
	*(*int32)(unsafe.Add(a, _consts[100])) = i
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[100])) = j
	k = -1
	goto k
}
func Fn12451(m *base.Module) int32 {
	a := m.M
	var t, l, f, n, g, h, i, d, u, b, c, o, p, e, q, j int32
	var v, w, r, k, x, s int32
	_ = x
	t = *(*int32)(unsafe.Add(a, _consts[102]))
	if t != -1 {
		goto f
	}
	Fn12408(m)
	a = m.M
f:
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = l
	if f == l {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto a
	}
	g = f + 4
	h = n
g:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[209]))
	if d == i {
		j = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[210]))
	b = i
	c = u
	o = d
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != h {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn12724(m, h)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		g = g + 4
		h = s
		goto g
	}
a:
	return 0
b:
	if j == 0 {
		goto c
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[210]))
	r = d << 2
	k = Fn12727(m, w, r+4)
	a = m.M
	if k == v {
		goto c
	}
	x = 0
	*(*int32)(unsafe.Add(a, _consts[210])) = k
	*(*int32)(unsafe.Add(a, _consts[209])) = d + 1
	*(*int32)(unsafe.Add(a, uint32(k+r))) = j
c:
	goto j
d:
	j = e
	goto b
i:
	if p != 0 {
		e = b
		goto e
	}
	if b == 0 {
		e = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	e = 0
e:
	q = o + -1
	if q != 0 {
		b = e
		c = c + 4
		o = q
		goto h
	}
	goto d
	goto d
}
func Fn12466(m *base.Module, l0 int32) int32 {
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
	h = Fn12660(m, 20541376, c, 16957894, a)
	b = m.M
	m.G0 = e + c
	m.G0 = a + 16
	return 20541376
}
func Fn12488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k int32
	_ = i
	d = *(*int32)(unsafe.Add(a, _consts[211]))
	if d == 20542480 {
	} else {
		b = 20542480
		*(*int32)(unsafe.Add(a, _consts[211])) = b
		e = 0
		*(*int32)(unsafe.Add(a, _consts[212])) = e
		*(*int32)(unsafe.Add(a, _consts[213])) = 16777216
		*(*int32)(unsafe.Add(a, _consts[214])) = 16777216
		f = *(*int32)(unsafe.Add(a, _consts[215]))
		*(*int32)(unsafe.Add(a, _consts[216])) = f
		*(*int32)(unsafe.Add(a, _consts[217])) = 8388608
		*(*int32)(unsafe.Add(a, _consts[218])) = b
		*(*int32)(unsafe.Add(a, _consts[219])) = b
	}
	g = *(*int32)(unsafe.Add(a, _consts[220]))
	c = g + l0<<2
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == l1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = l1
		i = 38
		j = int32(*(*uint8)(unsafe.Add(a, _consts[221])))
		k = j | 1
		*(*uint8)(unsafe.Add(a, _consts[221])) = uint8(k)
	}
	return 0
}
func Fn12494(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, x, S, b, o, y, p, c, z, A, B, q, C, j, r, d int32
	var k, s, D, T, E, t, l, h, F, G, i, n, u, H, e, I int32
	var J, K, L, N, v, f, O, P, U, w, g, Q, V int32
	_ = V
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R != 0 {
		goto c
	}
	x = 1
	S = m.G0
	b = S - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o != 0 {
		goto d
	}
	y = x
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	c = l0 + 32
	if o == p {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == 1 {
		goto g
	}
	A = z
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
i:
	B = 2
	Fn12489(m, c, 0, B, 1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != 0 {
		goto j
	}
	C = B
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if q != 0 {
		goto i
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		i = j
		n = p
		u = base.B2i32(j != 0)
		goto a
	}
	r = x
	d = j
	k = 0
l:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		goto m
	}
	D = 1
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	if s == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 12
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 1
	t = r
	l = k
p:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	F = 0
	G = base.B2i32(h != F)
	if t == F {
		i = h
		n = l
		u = G
		goto a
	}
	if h != 0 {
		r = t
		d = h
		k = l
		goto l
	}
	i = h
	n = l
	u = G
a:
	if u == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if H == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
r:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
t:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == e {
		goto u
	}
	I = e
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if e != e {
		goto t
	}
	if e != 2 {
		goto w
	}
	J = 1
	Fn12490(m, c, J, J)
	a = m.M
w:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K == 0 {
		goto x
	}
	L = K
y:
	Fn12489(m, b+12, 0, L, 1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N != 0 {
		L = N
		goto y
	}
x:
	if n == 0 {
		goto b
	}
	v = n + 12
z:
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == f {
		goto A
	}
	O = f
B:
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	if f != f {
		goto z
	}
	if f != 2 {
		goto b
	}
	P = 1
	Fn12490(m, v, P, P)
	a = m.M
b:
	m.G0 = b + 16
	return 0
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if U != 0 {
		goto C
	}
	return 0
d:
	y = o
	goto e
g:
	A = 2
	goto h
j:
	C = q
	goto k
m:
	D = s
	goto n
o:
	if k != 0 {
		goto D
	}
	E = d
E:
	t = r + -1
	l = E
	goto p
D:
	E = k
	goto E
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto s
u:
	I = 0
	goto v
A:
	O = 0
	goto B
C:
	w = l0 + 8
F:
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == g {
		goto G
	}
	Q = g
H:
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	if g != g {
		goto F
	}
	V = Fn12711(m, w, 1, 0)
	a = m.M
	return 0
G:
	Q = g + 1
	goto H
}
func Fn12522(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(F))) = 20133174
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
	S = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[222]))))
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
	*(*int32)(unsafe.Add(a, _consts[100])) = 61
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
func Fn12551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var h, a, i, b, e, f, d, g int32
	h = *(*int32)(unsafe.Add(c, _consts[121]))
	if h != 0 {
	} else {
		*(*int32)(unsafe.Add(c, _consts[121])) = 20541344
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
func Fn12609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, d, e, g, c int32
	f = m.G0
	a = f - 16
	m.G0 = a
	d = -1
	if d < l2 {
		e = Fn12354(m, l0, l1, l2, a+12)
		b = m.M
		if e == 0 {
			g = *(*int32)(unsafe.Add(b, uint32(a)+12))
			c = g
		} else {
			*(*int32)(unsafe.Add(b, _consts[100])) = e
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(b, _consts[100])) = 28
		c = d
	}
	m.G0 = a + 16
	return c
}
func Fn12622(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, d, g, e, h, i, j, c int32
	f = m.G0
	a = f - 16
	m.G0 = a
	d = -1
	g = Fn12621(m, l0)
	b = m.M
	if g != 0 {
		c = d
	} else {
		e = 1
		h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
		i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, a+15, e)
		b = m.M
		if i != e {
			c = d
		} else {
			j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+15)))
			c = j
		}
	}
	m.G0 = a + 16
	return c
}
func Fn12626(m *base.Module, l0 int32) int32 {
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
	h = Fn12677(m, l0, g)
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
	k = Fn12677(m, l0, j)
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
func Fn12627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, e, F, G, H, I, J, K, L, g, h, i, s, N, t, u int32
	var O, f, P, v, Q, k, R, l, n, w, S, o, x, y, T, U int32
	var c, V, d, W, X, Y, b, z, Z, aa, p, q, ab, ac, ad, A int32
	var ae, B, C, af, ag, j, D, r int32
	_, _, _ = P, ac, ae
	E = 16963121
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[223])))
	if F != e&255 {
		goto e
	}
	g = E
	h = 4
a:
	i = g
	s = h
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N != e&255 {
		goto g
	}
	u = i
h:
	if u == 0 {
		O = 0
		*(*int32)(unsafe.Add(a, _consts[100])) = 28
		return O
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	P = base.B2i32(f == 114)
	if f == 114 {
		goto i
	}
	v = 268435456
j:
	Q = Fn12676(m, l1, 43)
	a = m.M
	if Q != 0 {
		goto k
	}
	k = v
l:
	R = Fn12676(m, l1, 120)
	a = m.M
	if R != 0 {
		goto m
	}
	l = k
n:
	if f == 114 {
		goto o
	}
	n = l | 4096
p:
	if f == 119 {
		goto q
	}
	w = n
r:
	S = m.G0
	o = S - 16
	m.G0 = o
	x = Fn12404(m, l0, o+12, 20541020, 20541024, 1)
	a = m.M
	y = -1
	if x != y {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 44
	c = y
t:
	m.G0 = o + 16
	if c < 0 {
		r = 0
		goto b
	}
	V = m.G0
	d = V - 32
	m.G0 = d
	W = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	X = Fn12673(m, 16963121, W, 4)
	a = m.M
	if X != 0 {
		goto u
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = 28
	j = Y
c:
	m.G0 = d + 32
	if j != 0 {
		r = j
		goto b
	}
	Fn12439(m)
	a = m.M
	D = Fn12343(m, c)
	a = m.M
	if D != 0 {
		goto v
	}
w:
	r = 0
b:
	return r
x:
	u = 0
	goto h
y:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[224])))
	if L != e&255 {
	}
	g = K
	h = 1
	goto a
e:
	G = 16963122
	H = int32(*(*uint8)(unsafe.Add(a, _consts[225])))
	if H == e&255 {
		g = G
		h = 3
		goto a
	}
	I = 16963123
	J = int32(*(*uint8)(unsafe.Add(a, _consts[226])))
	if J == e&255 {
		g = I
		h = 2
		goto a
	}
	K = 16963124
	goto y
g:
	t = s + -1
	if t != 0 {
		i = i + 1
		s = t
		goto f
	}
	goto x
i:
	v = 67108864
	goto j
k:
	k = 335544320
	goto l
m:
	l = k | 16384
	goto n
o:
	n = l
	goto p
q:
	w = n | 32768
	goto r
s:
	T = *(*int32)(unsafe.Add(a, _consts[122]))
	U = Fn12380(m, x, T, w|base.B2i32(f == 97))
	a = m.M
	c = U
	goto t
u:
	b = Fn12721(m, 1160)
	a = m.M
	if b == 0 {
		j = 0
		goto c
	}
	z = 0
	base.MemoryFill(m, b, z, int32(128))
	Z = Fn12676(m, l1, 43)
	a = m.M
	if Z != 0 {
		q = z
		goto z
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aa == 114 {
		goto A
	}
	p = 4
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = p
z:
	ab = Fn12676(m, l1, 101)
	a = m.M
	if ab == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	ac = Fn12310(m, c, 2, d+16)
	a = m.M
C:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ad != 97 {
		C = q
		goto D
	}
	A = Fn12310(m, c, 3, 0)
	a = m.M
	if A&1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A | 1
	ae = Fn12310(m, c, 4, d)
	a = m.M
E:
	B = q | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = B
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 136
	if C&8 != 0 {
		goto d
	}
	af = Fn12412(m, c)
	a = m.M
	if af == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 10
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 5761
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 5763
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5764
	ag = Fn12650(m, b)
	a = m.M
	j = ag
	goto c
A:
	p = 8
	goto B
v:
	*(*int32)(unsafe.Add(a, _consts[100])) = D
	goto w
}
func Fn12634(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c + -1 | c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&8 == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
		b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + e
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d | 32
	return -1
}
func Fn12640(m *base.Module, l0 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[211]))
	if f == 20542480 {
		goto d
	}
	d = 20542480
	*(*int32)(unsafe.Add(a, _consts[211])) = d
	g = 0
	*(*int32)(unsafe.Add(a, _consts[212])) = g
	*(*int32)(unsafe.Add(a, _consts[213])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[214])) = 16777216
	h = *(*int32)(unsafe.Add(a, _consts[215]))
	*(*int32)(unsafe.Add(a, _consts[216])) = h
	*(*int32)(unsafe.Add(a, _consts[217])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[218])) = d
	*(*int32)(unsafe.Add(a, _consts[219])) = d
d:
	*(*int32)(unsafe.Add(a, _consts[227])) = b
	goto a
}
func Fn12652(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h int32
	_ = f
	d = l0
	b = d & 255
	e = *(*int32)(unsafe.Add(a, _consts[228]))
	if b == e {
		goto a
	}
	f = 0
	c = *(*int32)(unsafe.Add(a, _consts[229]))
	g = *(*int32)(unsafe.Add(a, _consts[230]))
	if c != g {
		*(*int32)(unsafe.Add(a, _consts[229])) = c + 1
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
		return b
	}
a:
	h = Fn12635(m, 20516696, b)
	a = m.M
	return h
}
func Fn12654(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, h, b, i, l, n, e, o, p, c, q, j int32
	var r, s, f, t, g, u, C, D, k, d, v, w, E, F int32
	_, _, _ = B, C, E
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if x < 0 {
		goto c
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[211]))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if z == 20542480 {
		goto d
	}
	B = Fn12479(m, 20542480)
	a = m.M
d:
	h = *(*int32)(unsafe.Add(a, _consts[231]))
	if A&-1073741825 == h {
		g = y
		goto a
	}
	b = l0 + 68
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto e
	}
	l = h
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = 1
	if i == 0 {
		g = n
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	o = h | 1073741824
	if e != 0 {
		goto g
	}
	p = o
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if e == 0 {
		g = n
		goto a
	}
	c = e
i:
	if c&1073741824 != 0 {
		s = c
		goto j
	}
	q = c | 1073741824
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == c {
		goto k
	}
	r = j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if j != c {
		goto m
	}
	s = q
j:
	Fn12491(m, b, s, 1)
	a = m.M
m:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto n
	}
	t = o
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if f != 0 {
		c = f
		goto i
	}
	g = 1
a:
	u = 0
	C = Fn12653(m, l0, 0, u)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D & -33
	if g == u {
		goto b
	}
	k = l0 + 68
p:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == d {
		goto q
	}
	v = d
r:
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	if d != d {
		goto p
	}
	if d&1073741824 == 0 {
		goto s
	}
	w = 1
	Fn12490(m, k, w, w)
	a = m.M
s:
	return
b:
	return
c:
	E = Fn12653(m, l0, 0, 0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F & -33
	goto b
e:
	l = i
	goto f
g:
	p = e
	goto h
k:
	r = q
	goto l
n:
	t = f
	goto o
q:
	v = 0
	goto r
}
func Fn12678(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var n, o, p, q, D, E, a, F, e, G, f, H, r, g, I, h int32
	var c, s, t, u, v, i, w, x, y, j, z, A, J, d, k, l int32
	var K, B, C int32
	n = *(*int32)(unsafe.Add(b, _consts[121]))
	if n != 0 {
		p = n
		goto d
	}
	o = 20541344
	*(*int32)(unsafe.Add(b, _consts[121])) = o
	p = o
d:
	if 76 < uint32(l0) {
		goto e
	}
	q = l0
f:
	D = int32(*(*uint16)(unsafe.Add(b, uint32(q<<1)+uint32(_consts[232]))))
	E = *(*int32)(unsafe.Add(b, uint32(p)+20))
	a = Fn12541(m, D+20131456, E)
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
func Fn12697(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, c, j, g, h, i, d, k, a, b int32
	f = *(*int32)(unsafe.Add(e, uint32(l1)))
	c = *(*int32)(unsafe.Add(e, uint32(l0)))
	if c == 0 {
		a = f
		b = c
		goto a
	}
	if c != f {
		a = f
		b = c
		goto a
	}
	j = 4
	g = l0 + j
	h = l1 + j
b:
	i = *(*int32)(unsafe.Add(e, uint32(h)))
	d = *(*int32)(unsafe.Add(e, uint32(g)))
	if d == 0 {
		a = i
		b = d
		goto a
	}
	k = 4
	if d == i {
		g = g + k
		h = h + k
		goto b
	}
	a = i
	b = d
a:
	return base.B2i32(a < b) - base.B2i32(b < a)
}
func Fn12700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.M
	var c, d, e, g, f, a, h, i, b int32
	c = 0
	if l2 == c {
		b = c
		goto a
	}
	d = l0
	e = l1
	g = l2
c:
	f = *(*int32)(unsafe.Add(j, uint32(e)))
	a = *(*int32)(unsafe.Add(j, uint32(d)))
	if a == 0 {
		goto b
	}
	if a != f {
		goto b
	}
	h = 4
	i = g + -1
	if i != 0 {
		d = d + h
		e = e + h
		g = i
		goto c
	}
	b = c
a:
	return b
b:
	if a < f {
		b = -1
		goto a
	}
	b = base.B2i32(f < a)
	goto a
}
func Fn12701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = Fn12696(m, l1, o)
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
	z = Fn12696(m, l1, t)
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
	A = Fn12699(m, b)
	a = m.M
	j = A
	goto e
g:
	v = Fn12696(m, b, r)
	a = m.M
	if v == 0 {
		goto c
	}
	j = (v - b) >> 2
	goto e
}
func Fn12726(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn12722(m, a)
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
func Fn12736(m *base.Module, l0 float64, l1 int32) float64 {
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
