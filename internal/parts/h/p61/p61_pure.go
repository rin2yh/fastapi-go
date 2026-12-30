//go:build !arm64 && !amd64

package p61

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p60"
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
	f = Fn524(m, l1, a+4, c)
	b = m.M
	if f < c {
		d = c
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+4))
		h = *(*int32)(unsafe.Add(b, uint32(a)+12))
		m.Host.Send(m, g, h)
		b = m.M
		Fn519(m, a+4)
		b = m.M
		d = 19619644
	}
	m.G0 = a + 48
	return d
}
func Fn72(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	f := m.M
	var g, a, b, c, d, e, h int32
	_ = h
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(f, uint32(a)+12)) = l7
	b = -5
	if l3 == b {
		c = b
	} else {
		c = l3 + 1
	}
	d = -5
	if l5 == d {
		e = d
	} else {
		e = l5 + 1
	}
	h = Fn89(m, l0, l1, l2, c, l4, e, l6, l7)
	f = m.M
	m.G0 = a + 16
	return
}
func Fn87(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	f := m.M
	var g, a, b, c, d, e, h int32
	_ = h
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(f, uint32(a)+12)) = l7
	b = -5
	if l3 == b {
		c = b
	} else {
		c = l3 + 1
	}
	d = -5
	if l5 == d {
		e = d
	} else {
		e = l5 + 1
	}
	h = Fn89(m, l0, l1, l2, c, l4, e, l6, l7)
	f = m.M
	m.G0 = a + 16
	return
}
func Fn117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, i, p, q, d, r, s, D, E, b, t, j, k, u, v, w int32
	var x, y, F, G, z, e, H, l, f, I, c, A, J, K, B, C int32
	var L, N, O, P, Q, R, S, T, h, g, n int32
	o = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	p = 8
	q = 4
	d = *(*int32)(unsafe.Add(a, uint32(i+q)))
	r = *(*int32)(unsafe.Add(a, uint32(d+q)))
	s = r + p
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(D) < uint32(s) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+12)))
	u = d
	v = r
	w = s
	x = E
e:
	*(*int32)(unsafe.Add(a, uint32(u+4))) = w
	y = x + v
	if y != 0 {
		goto f
	}
g:
	F = Fn4493(m)
	a = m.M
	e = F
h:
	if e == 0 {
		n = o
		goto c
	}
	if l3 != 0 {
		goto i
	}
	g = l1
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	if g == 0 {
		n = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = l2
	n = e
c:
	return n
f:
	G = *(*int32)(unsafe.Add(a, uint32(i+4)))
	z = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if z == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = z
j:
	e = y
	goto h
d:
	b = Fn2579(m, 8208)
	a = m.M
	if b == 0 {
		goto g
	}
	t = 8
	*(*int32)(unsafe.Add(a, uint32(b+t))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	j = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	*(*int32)(unsafe.Add(a, uint32(d+t))) = b
	k = (b+23)&-8 - j
	*(*int32)(unsafe.Add(a, uint32(b+4))) = k
	u = b
	v = k
	w = k + p
	x = j
	goto e
i:
	H = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	l = Fn793(m, H)
	a = m.M
	if l == 0 {
		g = 0
		goto b
	}
	f = 0
	I = Fn9540(m, l)
	a = m.M
	c = Fn3391(m, l, I, f)
	a = m.M
	if c == f {
		h = f
		goto a
	}
	A = l0 + 20
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	K = Fn5198(m, J, c)
	a = m.M
	if -1 < K {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		h = f
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		h = f
		goto a
	}
	Fn2323(m, c)
	a = m.M
	g = 0
	goto b
a:
	g = h
	goto b
k:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	R = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	T = Fn3802(m, L, N, c, O, P, Q, R, S)
	a = m.M
	h = T
	goto a
}
func Fn126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	g = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	i = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	j = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	k = *(*int32)(unsafe.Add(a, uint32(l2+40)))
	l = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d != 0 {
		b = Fn5197(m, n, 48)
		a = m.M
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b))) = 3
			*(*int32)(unsafe.Add(a, uint32(b+44))) = l
			*(*int32)(unsafe.Add(a, uint32(b+40))) = k
			*(*int32)(unsafe.Add(a, uint32(b+36))) = j
			*(*int32)(unsafe.Add(a, uint32(b+32))) = i
			*(*int32)(unsafe.Add(a, uint32(b+24))) = h
			*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
			*(*int32)(unsafe.Add(a, uint32(b+16))) = g
			*(*int32)(unsafe.Add(a, uint32(b+12))) = f
			*(*int32)(unsafe.Add(a, uint32(b+8))) = e
			*(*int32)(unsafe.Add(a, uint32(b+4))) = d
			c = b
		} else {
			c = 0
		}
	} else {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, p, 16882393)
		a = m.M
		c = o
	}
	return c
}
func Fn131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	f := m.M
	var g, a, b, c, d, e, h int32
	_ = h
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(f, uint32(a)+12)) = l7
	b = -5
	if l3 == b {
		c = b
	} else {
		c = l3 + 1
	}
	d = -5
	if l5 == d {
		e = d
	} else {
		e = l5 + 1
	}
	h = Fn89(m, l0, l1, l2, c, l4, e, l6, l7)
	f = m.M
	m.G0 = a + 16
	return
}
func Fn134(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn3308(m, l1, v, 1, w, w)
	a = m.M
	if b == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	x = Fn1701(m, I, b)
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
	Fn2323(m, b)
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
	Fn2323(m, b)
	a = m.M
	goto c
}
func Fn148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, i, b int32
	c = Fn149(m, l0, l1, l2, l3, 1)
	a = m.M
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		f = *(*int32)(unsafe.Add(a, uint32(l1+16)))
		d = 20
		g = *(*int32)(unsafe.Add(a, uint32(l3+d)))
		h = *(*int32)(unsafe.Add(a, uint32(l3+24)))
		i = *(*int32)(unsafe.Add(a, uint32(l0+d)))
		b = Fn5197(m, i, 36)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 21
			*(*int32)(unsafe.Add(a, uint32(b+32))) = h
			*(*int32)(unsafe.Add(a, uint32(b+28))) = g
			*(*int32)(unsafe.Add(a, uint32(b+24))) = f
			*(*int32)(unsafe.Add(a, uint32(b+20))) = e
			*(*int32)(unsafe.Add(a, uint32(b+4))) = c
		}
		return b
	}
	return 0
}
func Fn150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, h, i, e, j, k, l, b, f, g int32
	c = 0
	d = Fn149(m, l0, l1, l2, l3, c)
	a = m.M
	if d == c {
		g = c
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		i = *(*int32)(unsafe.Add(a, uint32(l1+16)))
		e = 20
		j = *(*int32)(unsafe.Add(a, uint32(l3+e)))
		k = *(*int32)(unsafe.Add(a, uint32(l3+24)))
		l = *(*int32)(unsafe.Add(a, uint32(l0+e)))
		b = Fn5197(m, l, 36)
		a = m.M
		if b == 0 {
		} else {
			f = 20
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			*(*int32)(unsafe.Add(a, uint32(b+32))) = k
			*(*int32)(unsafe.Add(a, uint32(b+28))) = j
			*(*int32)(unsafe.Add(a, uint32(b+24))) = i
			*(*int32)(unsafe.Add(a, uint32(b+f))) = h
			*(*int32)(unsafe.Add(a, uint32(b+4))) = d
		}
		g = b
	}
	return g
}
func Fn188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, o, c, j, p, q, r, s, t, d, u, k, b, v int32
	var w, l, n, e, f int32
	_ = t
	g = 0
	if l1 == g {
		f = g
		goto b
	}
	h = 4
	i = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	o = m.G0
	c = o - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(i+h)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if p&8 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Fn4454(m, s, 16920993, c)
	a = m.M
	d = r
d:
	m.G0 = c + 16
	if d == 0 {
		goto e
	}
	u = Fn9540(m, d)
	a = m.M
	k = 0
	b = Fn3391(m, d, u, k)
	a = m.M
	if b == k {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = Fn5198(m, v, b)
	a = m.M
	if w <= -1 {
		goto f
	}
	e = b
g:
	if e != 0 {
		f = e
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
b:
	return f
c:
	d = i + 16
	goto d
a:
	e = 0
	goto g
f:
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
	goto a
}
func Fn198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	f := m.M
	var g, a, b, c, d, e, h int32
	_ = h
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(f, uint32(a)+12)) = l7
	b = -5
	if l3 == b {
		c = b
	} else {
		c = l3 + 1
	}
	d = -5
	if l5 == d {
		e = d
	} else {
		e = l5 + 1
	}
	h = Fn89(m, l0, l1, l2, c, l4, e, l6, l7)
	f = m.M
	m.G0 = a + 16
	return
}
func Fn443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	f := m.M
	var g, a, b, c, d, e, h int32
	_ = h
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(f, uint32(a)+12)) = l7
	b = -5
	if l3 == b {
		c = b
	} else {
		c = l3 + 1
	}
	d = -5
	if l5 == d {
		e = d
	} else {
		e = l5 + 1
	}
	h = Fn89(m, l0, l1, l2, c, l4, e, l6, l7)
	f = m.M
	m.G0 = a + 16
	return
}
func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, b int32
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = l6
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = l5
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = l4
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = l3
	c = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = b
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = b
	return l2
}
func Fn492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d, e int32
	_ = d
	a = Fn2579(m, l1+1)
	b = m.M
	if a != 0 {
		if l1 == 0 {
		} else {
			base.MemoryCopy(m, a, l0, l1)
		}
		e = 0
		*(*uint8)(unsafe.Add(b, uint32(a+l1))) = uint8(e)
		return a
	}
	*(*int32)(unsafe.Add(b, uint32(l2+32))) = 15
	c = *(*int32)(unsafe.Add(b, _consts[2]))
	d = Fn1228(m, c)
	b = m.M
	return a
}
func Fn493(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn3339(m, l0, y, l1, z)
	a = m.M
	if d == z {
		h = n
		goto c
	}
	A = 0
	l = Fn3356(m, d, A, A)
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
	Fn2323(m, d)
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
func Fn529(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, c, e, h, f, g int32
	if l0 < 1 {
		goto a
	}
	d = l0
	a = l1
	c = l2
b:
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if h+-1 <= e {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = e + 1
	return
a:
	return
c:
	*(*int32)(unsafe.Add(b, uint32(a))) = 0
	f = 4
	g = d + -1
	if g != 0 {
		d = g
		a = a + f
		c = c + f
		goto b
	}
	goto a
	goto a
}
func Fn597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if c != 0 {
		e = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return e
	}
a:
	f = Fn595(m, l0, l1, 3)
	a = m.M
	return f
}
func Fn598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if c != 0 {
		e = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return e
	}
a:
	f = Fn595(m, l0, l1, 3)
	a = m.M
	return f
}
func Fn634(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, f, b, e, q, g, h, c, i, j, d, k, l, n, r, s int32
	var t, o int32
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	b = Fn3310(m, 16985450)
	a = m.M
	if b != 0 {
		e = 0
		q = *(*int32)(unsafe.Add(a, _consts[4]))
		if f != 0 {
			g = f
		} else {
			g = q
		}
		h = 0
		c = Fn3700(m, b, g, 1, h, h)
		a = m.M
		if c != 0 {
			i = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < i {
				d = e
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = j
				if j != 0 {
					d = e
				} else {
					Fn2323(m, c)
					a = m.M
					d = e
				}
			}
		} else {
			d = -1
		}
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
		n = d
	} else {
		n = -1
	}
	if n < 0 {
		o = p
	} else {
		r = *(*int32)(unsafe.Add(a, _consts[5]))
		s = *(*int32)(unsafe.Add(a, uint32(r+40)))
		t = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		o = t
	}
	return o
}
func Fn654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, s, t, u, f, g, v, w, d, x, k, h, l, n, c, y int32
	var o, p, i, j, q, e, r int32
	_, _ = x, y
	b = Fn652(m, l0, l1, l2, l3, l4, 1)
	a = m.M
	switch b + 2 {
	case 0:
		r = 0
		goto b
	case 1:
		goto c
	default:
	}
	if 1029 < uint32(b+5) {
		goto d
	}
	e = b<<4 + 19674560
a:
	r = e
b:
	return r
c:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, t, 16920436)
	a = m.M
	return s
d:
	if 2147483646 < uint32(b+1073741823) {
		goto e
	}
	u = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == u {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = w + -1
	Fn2386(m, g)
	a = m.M
	h = g
g:
	l = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ l - l
	n = 8
	*(*int32)(unsafe.Add(a, uint32(h+n))) = int32(uint32(b)>>30)&2 | n
	e = h
	goto a
e:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	y = Fn4493(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		x = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = k + 1
i:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	o = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = p + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ o - o
k:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	q = int32(uint32(j) >> 30)
	if q != 0 {
		i = i + 4
		j = q
		goto k
	}
	e = c
	goto a
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, s, t, u, f, g, v, w, d, x, k, h, l, n, c, y int32
	var o, p, i, j, q, e, r int32
	_, _ = x, y
	b = Fn652(m, l0, l1, l2, l3, l4, -1)
	a = m.M
	switch b + 2 {
	case 0:
		r = 0
		goto b
	case 1:
		goto c
	default:
	}
	if 1029 < uint32(b+5) {
		goto d
	}
	e = b<<4 + 19674560
a:
	r = e
b:
	return r
c:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, t, 16920436)
	a = m.M
	return s
d:
	if 2147483646 < uint32(b+1073741823) {
		goto e
	}
	u = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == u {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = w + -1
	Fn2386(m, g)
	a = m.M
	h = g
g:
	l = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ l - l
	n = 8
	*(*int32)(unsafe.Add(a, uint32(h+n))) = int32(uint32(b)>>30)&2 | n
	e = h
	goto a
e:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	y = Fn4493(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		x = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = k + 1
i:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	o = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = p + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ o - o
k:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	q = int32(uint32(j) >> 30)
	if q != 0 {
		i = i + 4
		j = q
		goto k
	}
	e = c
	goto a
}
func Fn690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	if l1 < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < b {
		goto b
	}
a:
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, d, 16906049)
	a = m.M
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+l1))))
	return f<<4 + 19674560
}
func Fn697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, f, c, d, g, h, e, i, l, j, n int32
	if l2 == 0 {
		k = Fn698(m, l0, l1, 0)
		a = m.M
		return k
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if b == 19573120 {
		goto a
	}
	f = 19573120
	c = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d != f {
		goto e
	}
a:
	n = Fn698(m, l0, l1, l2)
	a = m.M
	return n
b:
	goto a
c:
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if h < 1 {
		goto b
	}
	e = c + 16
	i = h
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == f {
		goto a
	}
	j = i + -1
	if j == 0 {
		goto b
	}
	e = e + 4
	i = j
	goto f
e:
	g = *(*int32)(unsafe.Add(a, uint32(d+128)))
	if g != 0 {
		d = g
		goto d
	}
	goto b
	goto a
}
func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, o, d, e, f, g, b, h, i, c, j, p int32
	if l1 == 0 {
		k = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, k, 16889935)
		a = m.M
		return -1
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, o, 16890042)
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
	Fn4503(m, 16937926, 785)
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
	*(*int32)(unsafe.Add(a, uint32(l1+b))) = l2 << 29 >> 31 & 16974846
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
func Fn733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4626(m, 16850150, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 19619644
d:
	g = Fn734(m, l0, c, 0)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4626(m, 16850143, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 19619644
d:
	g = Fn734(m, l0, c, 1)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4626(m, 16850151, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 19619644
d:
	g = Fn734(m, l0, c, 2)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if b == 0 {
		c = l0
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0+264)))
		if d == 0 {
			c = b + 16
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(b+20)))
			c = e
		}
	}
	f = Fn776(m, l0, l1-c)
	a = m.M
	return f
}
func Fn809(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, r, s, g, b, e, t, h, i, c, j, k, d, l, n int32
	var o, u, v, p int32
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if f != 0 {
		goto e
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return p
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = Fn799(m, l0+16, u, 1, 16817289)
	a = m.M
	p = v
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	if r == 0 {
		goto c
	}
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	b = Fn3310(m, 16912808)
	a = m.M
	if b != 0 {
		goto g
	}
	o = -1
h:
	if o != 0 {
		p = s
		goto b
	}
	goto c
e:
	q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	goto f
g:
	e = 0
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	if g != 0 {
		goto i
	}
	h = t
j:
	i = 0
	c = Fn3700(m, b, h, 1, i, i)
	a = m.M
	if c != 0 {
		goto k
	}
	d = -1
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	o = d
	goto h
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		d = e
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = e
	goto a
i:
	h = g
	goto j
}
func Fn814(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 < d {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2+16))))
		b = e<<4 + 19674560
		c = l2 + 1
	} else {
		b = 0
		c = l2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = Fn816(m, l0, l1)
	a = m.M
	if -1 < c {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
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
	return c
}
func Fn835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	if l1 < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < b {
		goto b
	}
a:
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, d, 16906358)
	a = m.M
	return c
b:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1+16))))
	return e<<4 + 19674560
}
func Fn839(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, i, g, c, j, h, k, a, d, l, n, o, e int32
	f = 0
	i = m.G0
	g = 16
	c = i - g
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = l0 + g
	h = 17021708
	k = m.G0
	a = k - g
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = h
	d = Fn5126(m, h, f)
	b = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			l = *(*int32)(unsafe.Add(b, uint32(a)+12))
			*(*int32)(unsafe.Add(b, uint32(a)+4)) = l
			if d != 1 {
				o = Fn5128(m, a+8, a+4, 0, d)
				b = m.M
				e = o
			} else {
				n = Fn5127(m, a+8, a+4)
				b = m.M
				e = n
			}
		} else {
			e = 19619644
		}
	}
	m.G0 = a + 16
	m.G0 = c + 16
	return e
}
func Fn840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, h, f, b, n, o, p, q, r, c, i, s, j, e, g, d int32
	var k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l != 19575216 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		k = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	return l0
c:
	return k
d:
	f = l0 + 16
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < b {
		goto e
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, o, 16883995)
	a = m.M
	d = n
a:
	k = d
	goto c
e:
	if f == 0 {
		goto f
	}
	if b == 1 {
		p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		d = p*24 + 19690980
		goto a
	}
f:
	if b == 0 {
		d = 19690960
		goto a
	}
	if !(uint32(b) < 2147483631) {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4467(m, r, 16905618)
		a = m.M
		d = q
		goto a
	}
	c = Fn2589(m, b+17)
	a = m.M
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = i + 1
h:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b+16))) = uint8(s)
	e = c
i:
	if f == 0 {
		g = e
		goto b
	}
	if b == 0 {
		g = e
		goto b
	}
	base.MemoryCopy(m, e+16, f, b)
	d = e
	goto a
b:
	d = g
	goto a
g:
	j = Fn4493(m)
	a = m.M
	if j != 0 {
		e = j
		goto i
	}
	g = 0
	goto b
}
func Fn862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4626(m, 16850150, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 19619644
d:
	g = Fn863(m, l0, 0, c)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4626(m, 16850143, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 19619644
d:
	g = Fn863(m, l0, 1, c)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4626(m, 16850151, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 19619644
d:
	g = Fn863(m, l0, 2, c)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i int32
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	b = 24
	f = *(*int32)(unsafe.Add(a, uint32(l0+b)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+b))))
	if g&1 != 0 {
		c = d
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		c = h
	}
	i = Fn4016(m, e, l0, c, l1, l2&2147483647, l3)
	a = m.M
	return i
}
func Fn906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, h, i, j, k, b, e, f, l int32
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if l1 != 0 {
		d = 4
		h = *(*int32)(unsafe.Add(a, uint32(l1+d)))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
		if i&d != 0 {
			l = Fn900(m, c, l0, l1, 0)
			a = m.M
			return l
		}
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[1]))
		b = Fn3310(m, 16900965)
		a = m.M
		if b == j {
		} else {
			Fn4458(m, c, k, b)
			a = m.M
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
	g = Fn907(m, c, l0)
	a = m.M
	return g
}
func Fn923(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, a, f, g int32
	d = 0
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	g = Fn922(m, f, d, l0, l1)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, p, q, c, i, d, n, j, k, l, e, o, f, g, h int32
	b = 0
	if l0 == b {
		h = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p != 19576388 {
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
func Fn929(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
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
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, e, 16797755)
	a = m.M
	return d
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	return f
}
func Fn930(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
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
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, e, 16797463)
	a = m.M
	return d
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	return f
}
func Fn931(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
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
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, e, 16797344)
	a = m.M
	return d
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	return f
}
func Fn933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, d, 16797700)
	a = m.M
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = l1
	return 0
}
func Fn934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, d, 16797402)
	a = m.M
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = l1
	return 0
}
func Fn935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, d, 16797286)
	a = m.M
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l1
	return 0
}
func Fn943(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, d, b, i, j, k, c, e int32
	_, _ = g, k
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19576648 {
		c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if c != 0 {
			e = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
			}
			return c
		}
		return 0
	}
	g = 0
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937595
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 59
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	k = Fn4459(m, i, j, 16855515, b)
	a = m.M
	m.G0 = b + d
	return 0
}
func Fn948(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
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
	return 0
}
func Fn951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if a == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	if !(1073741823 < c) {
		*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		return a
	}
b:
	return a
a:
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	Fn4467(m, d, 16778031)
	b = m.M
	goto b
}
func Fn961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, g, d, e, f, h int32
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4294967295
	b = 8
	c = -1
	*(*int32)(unsafe.Add(a, uint32(l1+b))) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = g
	d = 16
	e = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	f = e + d
	*(*int32)(unsafe.Add(a, uint32(l1+d))) = f
	h = *(*int32)(unsafe.Add(a, uint32(e+b)))
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = f + h
	return c
}
func Fn996(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		if d != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(e+160)))
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn999(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		if d != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(e+160)))
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1014(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, c, d int32
	a = *(*int32)(unsafe.Add(e, uint32(l0+24)))
	if a&32 != 0 {
		b = 16924763
		goto a
	}
	if a&384 != 0 {
		b = 16925081
		goto a
	}
	if a&512 == 0 {
		d = 1
		goto b
	}
	b = 16924763
a:
	c = 0
	if l1 == c {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(e, uint32(l1))) = b
	d = c
b:
	return d
}
func Fn1028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, s, t, u, l, n, v, b, w, f, g, x, y, d, z, o int32
	var h, p, c, A, q, i, j, r, e int32
	_, _ = z, A
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(k+16)))
	t = *(*int32)(unsafe.Add(a, uint32(k+20)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = (s + t*u + 3) & -4
	n = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	if n == 0 {
		b = l
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	b = l + v<<2 + 4
b:
	if 1024 < uint32(b) {
		goto c
	}
	e = b<<4 + 19674560
a:
	return e
c:
	if 1073741823 < uint32(b) {
		goto d
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == w {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = y + -1
	Fn2386(m, g)
	a = m.M
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	p = 8
	*(*int32)(unsafe.Add(a, uint32(h+p))) = p
	e = h
	goto a
d:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto g
	}
	A = Fn4493(m)
	a = m.M
	e = 0
	goto a
e:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		z = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = o + 1
h:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < q {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = q + 1
i:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 16
	i = b
	j = c + 12
j:
	*(*int32)(unsafe.Add(a, uint32(j))) = i & 1073741823
	r = int32(uint32(i) >> 30)
	if r != 0 {
		i = r
		j = j + 4
		goto j
	}
	e = c
	goto a
}
func Fn1049(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var c, d, b int64
	var e, f float64
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	if base.F64_eq(l2, float64(0)) != 0 {
		b = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = b
		*(*int32)(unsafe.Add(a, _consts[17])) = 18
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
		return
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(e, l2)
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_div(f, l2)
	return
}
func Fn1061(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, z, A, B, C, e, c, D, E, F, G float64
	var ai, f, H, I, J, K, L, l, N, O, n, o, P, p, g, aj int32
	var ak, q, Q, r, R, S, h, T, al, i, U, V, W, X, Y, s int32
	var Z, aa, t, u, ab, v, j, am, an, w, ac, x, ad, ae, k, af int32
	var ag, ah, y int32
	d = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	ai = m.G0
	f = ai - 16
	m.G0 = f
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		b = Fn9435(m, d, f+12)
		a = m.M
		L = *(*int32)(unsafe.Add(a, uint32(f)+12))
		if base.F64_ne(b, float64(0)) != 0 {
			if base.F64_lt(b, float64(0)) != 0 {
				z = base.F64_neg(b)
			} else {
				z = b
			}
			l = 0
			A = z
			N = L
			for {
				B = base.F64_mul(A, float64(2.68435456e+08))
				O = base.I32_trunc_sat_f64_u(B)
				n = l<<28&1879048192 | int32(uint32(l)>>3) + O
				if 2147483646 < uint32(n) {
					o = n + -2147483647
				} else {
					o = n
				}
				P = N + -28
				C = base.F64_sub(B, base.F64_convert_i32_u(O))
				if base.F64_ne(C, float64(0)) != 0 {
					l = o
					A = C
					N = P
					continue
				}
				break
				break
			}
			p = o
			g = P
		} else {
			p = 0
			g = L
		}
		if g < 0 {
			ak = base.I32_rem_u_s(g^-1, int32(31))
			q = 30 - ak
		} else {
			aj = base.I32_rem_u_s(g, int32(31))
			q = aj
		}
		Q = p<<(uint(q)%32)&2147483647 | int32(uint32(p)>>(uint(q^31)%32))
		if base.F64_lt(b, float64(0)) != 0 {
			r = 0 - Q
		} else {
			r = Q
		}
		R = -2
		if uint32(r) < uint32(R) {
			S = r
		} else {
			S = R
		}
		h = S
	} else {
		if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
			I = base.I32_rotl(l0, int32(28))
			J = -2
			if uint32(I) < uint32(J) {
				K = I
			} else {
				K = J
			}
			h = K
		} else {
			if base.F64_gt(d, float64(0)) != 0 {
				H = 314159
			} else {
				H = -314159
			}
			h = H
		}
	}
	m.G0 = f + 16
	if h == -1 {
		y = -1
	} else {
		T = 16
		e = *(*float64)(unsafe.Add(a, uint32(l0+T)))
		al = m.G0
		i = al - T
		m.G0 = i
		if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
			c = Fn9435(m, e, i+12)
			a = m.M
			Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
			if base.F64_ne(c, float64(0)) != 0 {
				if base.F64_lt(c, float64(0)) != 0 {
					D = base.F64_neg(c)
				} else {
					D = c
				}
				s = 0
				E = D
				Z = Y
				for {
					F = base.F64_mul(E, float64(2.68435456e+08))
					aa = base.I32_trunc_sat_f64_u(F)
					t = s<<28&1879048192 | int32(uint32(s)>>3) + aa
					if 2147483646 < uint32(t) {
						u = t + -2147483647
					} else {
						u = t
					}
					ab = Z + -28
					G = base.F64_sub(F, base.F64_convert_i32_u(aa))
					if base.F64_ne(G, float64(0)) != 0 {
						s = u
						E = G
						Z = ab
						continue
					}
					break
					break
				}
				v = u
				j = ab
			} else {
				v = 0
				j = Y
			}
			if j < 0 {
				an = base.I32_rem_u_s(j^-1, int32(31))
				w = 30 - an
			} else {
				am = base.I32_rem_u_s(j, int32(31))
				w = am
			}
			ac = v<<(uint(w)%32)&2147483647 | int32(uint32(v)>>(uint(w^31)%32))
			if base.F64_lt(c, float64(0)) != 0 {
				x = 0 - ac
			} else {
				x = ac
			}
			ad = -2
			if uint32(x) < uint32(ad) {
				ae = x
			} else {
				ae = ad
			}
			k = ae
		} else {
			if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
				V = base.I32_rotl(l0, int32(28))
				W = -2
				if uint32(V) < uint32(W) {
					X = V
				} else {
					X = W
				}
				k = X
			} else {
				if base.F64_gt(e, float64(0)) != 0 {
					U = 314159
				} else {
					U = -314159
				}
				k = U
			}
		}
		m.G0 = i + 16
		if k == -1 {
			y = -1
		} else {
			af = k*1000003 + h
			ag = -2
			if uint32(af) < uint32(ag) {
				ah = af
			} else {
				ah = ag
			}
			y = ah
		}
	}
	return y
}
func Fn1063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, c, d, n, o, p, e, q, w, r, f, g, s, x int32
	var y, h, z, t, u, i, j int32
	var A, v float64
	*(*int64)(unsafe.Add(a, uint32(l1+8))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if b == 19603868 {
		goto e
	}
	l = 19603868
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
	v = Fn1841(m, s)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l1))) = v
	h = 0
	if base.F64_ne(v, float64(-1)) != 0 {
		j = h
		goto d
	}
	z = Fn4469(m)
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
	t = 19620436
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < u {
		i = t
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = u + 1
	i = t
	goto a
}
func Fn1079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, g, c, h, j, b, d, k, l, n, e int32
	var o, p float64
	f = 0
	i = m.G0
	g = 16
	c = i - g
	m.G0 = c
	o = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	p = *(*float64)(unsafe.Add(a, uint32(l0+g)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(c))) = o
	h = 17015497
	j = m.G0
	b = j - g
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
			k = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
			if d != 1 {
				n = Fn5128(m, b+8, b+4, 0, d)
				a = m.M
				e = n
			} else {
				l = Fn5127(m, b+8, b+4)
				a = m.M
				e = l
			}
		} else {
			e = 19619644
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn1115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn1132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, i, c, j, u, e, k, l, d, n, v, w, o, x, p int32
	var y, q, z, A, B, C, r, h, D, b, f, E, F, G, g int32
	var H int64
	s = 0
	t = m.G0
	i = 16
	c = t - i
	m.G0 = c
	j = 19712964
	u = m.G0
	e = u - i
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[2]))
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
	A = Fn510(m, z, j, e+12)
	a = m.M
	if A != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4462(m, B, j)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	H = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	r = 17018011
	h = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	f = Fn5126(m, r, h)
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
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	if f == 1 {
		F = Fn5127(m, b+8, b+4)
		a = m.M
		g = F
		goto a
	}
	G = Fn5128(m, b+8, b+4, 0, f)
	a = m.M
	g = G
	goto a
}
func Fn1147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h int32
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn4454(m, g, 16932034, b)
	a = m.M
	m.G0 = b + c
	return h
}
func Fn1152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	f = Fn920(m, 19715004, a+12, -2147483647, 0)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn1153(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	f = Fn920(m, 19723776, a+12, -2147483647, 0)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn1154(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	f = Fn920(m, 19714744, a+12, -2147483647, 0)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn1155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	f = Fn920(m, 19709456, a+12, -2147483647, 0)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn1156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	f = Fn920(m, 19702964, a+12, -2147483647, 0)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn1171(m *base.Module, l0 int32) {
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
		p = *(*int32)(unsafe.Add(a, _consts[7]))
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
				Fn2323(m, b)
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
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, i, j, k, c, e, f, l, n, o int32
	_ = k
	if l3 == 0 {
		goto b
	}
	g = m.G0
	b = g - 16
	m.G0 = b
	d = 1
	if l3 == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if h == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16927519
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn4454(m, j, 16804549, b)
	a = m.M
	c = i
a:
	m.G0 = b + 16
	if c == 0 {
		return 0
	}
b:
	e = l2 & 2147483647
	if e == 1 {
		goto c
	}
	f = 1
	l = Fn4626(m, 16927519, e, f, f)
	a = m.M
	if l == 0 {
		return 0
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn1175(m, l0, n)
	a = m.M
	return o
}
func Fn1178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, u, v, l, n, b, w, f, g, x, y, d, z, o, h, p int32
	var q, c, A, r, s, i, j, t, e int32
	_, _ = z, A
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k == -1 {
		u = Fn1784(m, 0)
		a = m.M
		return u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = Fn581(m, v)
	a = m.M
	if l == -1 {
		return 0
	}
	n = k + 1
	if l < n {
		goto b
	}
	b = n
c:
	if 1029 < uint32(b+5) {
		goto d
	}
	e = b<<4 + 19674560
a:
	return e
b:
	b = 0
	goto c
d:
	if 2147483646 < uint32(b+1073741823) {
		goto e
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == w {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = y + -1
	Fn2386(m, g)
	a = m.M
	h = g
g:
	p = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ p - p
	q = 8
	*(*int32)(unsafe.Add(a, uint32(h+q))) = int32(uint32(b)>>30)&2 | q
	e = h
	goto a
e:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	A = Fn4493(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		z = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = o + 1
i:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	r = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = s + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ r - r
k:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	t = int32(uint32(j) >> 30)
	if t != 0 {
		i = i + 4
		j = t
		goto k
	}
	e = c
	goto a
}
func Fn1185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, b, d, e int32
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+32))) = uint8(f)
	c = l0 + 28
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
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
func Fn1187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e int32
	c = l0 + 24
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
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
func Fn1227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, f, c, a, g, h, d, i, j int32
	_ = e
	e = 0
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	g = *(*int32)(unsafe.Add(b, _consts[20]))
	h = m.G0
	d = h - c
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	j = Fn910(m, i, g, 16811063, a)
	b = m.M
	m.G0 = d + c
	m.G0 = a + 16
	return j
}
func Fn1239(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn1259(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, n, o, p, d, q, r, s, e, t, u int32
	var v, f, w, x, y, g, z, A, B, h, C, D int32
	i = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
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
	l = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	p = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	s = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	v = l0 + 20
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	y = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = A
			if A != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	B = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = D
			if D != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1263(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, n, o, p, d, q, r, s, e, t, u int32
	var v, f, w, x, y, g, z, A, B, h, C, D int32
	i = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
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
	l = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	p = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	s = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	v = l0 + 20
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	y = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = A
			if A != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	B = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = D
			if D != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1273(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn2800(m, c, l1)
	a = m.M
	if b != 0 {
		l = 0
		h = *(*int32)(unsafe.Add(a, _consts[22]))
		d = *(*int32)(unsafe.Add(a, _consts[2]))
		if b != 0 {
			i = 4
			o = *(*int32)(unsafe.Add(a, uint32(b+i)))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
			if p&i != 0 {
				s = Fn900(m, d, h, b, 0)
				a = m.M
				e = s
			} else {
				q = 0
				r = *(*int32)(unsafe.Add(a, _consts[1]))
				Fn4466(m, d, r, 16900965)
				a = m.M
				e = q
			}
		} else {
			n = Fn907(m, d, h)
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
				Fn2323(m, b)
				a = m.M
			}
		}
		return e
	}
	return 0
}
func Fn1295(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, n, o, p, d, q, r, s, e, t, u int32
	var v, f, w, x, y, g, z, A, B, h, C, D int32
	i = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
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
	l = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	p = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	s = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	v = l0 + 20
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	y = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = A
			if A != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	B = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = D
			if D != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1319(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, d, v, h, i, w, x, y, j, z, A, b, k, l int32
	var B, n, o, e, p, C, q, D, r, E, F, s, G, H, t, u int32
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
		y = *(*int32)(unsafe.Add(a, _consts[7]))
		j = y + 3824
		z = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = z + -1
		A = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = A & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(B+84)))
	o = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
	} else {
		p = -4
		C = *(*int32)(unsafe.Add(a, uint32(l0+p)))
		q = C & p
		*(*int32)(unsafe.Add(a, uint32(q))) = e
		D = 0
		*(*int32)(unsafe.Add(a, uint32(o))) = D
		r = e + 4
		E = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = E&3 | q
		F = *(*int32)(unsafe.Add(a, _consts[7]))
		s = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	t = H + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2592(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	return
}
func Fn1321(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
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
	return 0
}
func Fn1331(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, d, g, h, t, u, i, j, b, k, v, l, c, w, n int32
	var o, p, q, r, x, s, y int32
	e = 0
	f = 19599504
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	g = *(*int32)(unsafe.Add(a, _consts[24]))
	if d&4 == e {
		j = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[25]))
	t = *(*int32)(unsafe.Add(a, uint32(h+16)))
	u = *(*int32)(unsafe.Add(a, uint32(h+12)))
	i = t + u
	j = g + i<<2 + (i+3)&-4 + 4
c:
	b = Fn4589(m, j, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != e))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	k = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = k + 1
d:
	Fn2386(m, b)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if v&4 == 0 {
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
	c = b + -8
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == 0 {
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
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
	p = o + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	r = b + -4
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q | x&3
	s = n + 3824
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	goto b
}
func Fn1341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, c, b, f int32
	d = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = Fn1314(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
b:
	return b
}
func Fn1342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, b, e, c int32
	d = 19619644
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if f != 1 {
		c = d
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if g != 19637168 {
			c = d
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < e {
				c = b
			} else {
				*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
				c = b
			}
		}
	}
	return c
}
func Fn1345(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, i, c, j, k, e, b, f, g int32
	d = *(*int32)(unsafe.Add(a, _consts[27]))
	if l0 != 0 {
		i = Fn903(m, d, l0)
		a = m.M
		c = i
	} else {
		h = Fn888(m, d)
		a = m.M
		c = h
	}
	if c != 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		e = k + 88
		b = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = c
		if b == j {
		} else {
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
	return -1
}
func Fn1348(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, b, h, i, c, e, j, k, f int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G0
	c = i - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	e = c + 12
	Fn3245(m, e)
	a = m.M
	j = Fn3325(m, e, 16978815, b)
	a = m.M
	if -1 < j {
		k = Fn3264(m, c+12)
		a = m.M
		f = k
	} else {
		Fn3249(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn1360(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, b, h, i, c, e, j, k, f int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G0
	c = i - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	e = c + 12
	Fn3245(m, e)
	a = m.M
	j = Fn3325(m, e, 16978843, b)
	a = m.M
	if -1 < j {
		k = Fn3264(m, c+12)
		a = m.M
		f = k
	} else {
		Fn3249(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn1365(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, b, h, i, c, e, j, k, f int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G0
	c = i - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	e = c + 12
	Fn3245(m, e)
	a = m.M
	j = Fn3325(m, e, 16978781, b)
	a = m.M
	if -1 < j {
		k = Fn3264(m, c+12)
		a = m.M
		f = k
	} else {
		Fn3249(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn1373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn1385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, b, k, l, n, e, o, p, d, f, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = Fn1351(m, l0, l1, c+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		h = b
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if k != 19602000 {
			if b != 19619644 {
				e = *(*int32)(unsafe.Add(a, _consts[27]))
				if b != 0 {
					p = Fn903(m, e, b)
					a = m.M
					d = p
				} else {
					o = Fn888(m, e)
					a = m.M
					d = o
				}
				if d == 0 {
				} else {
					Fn4456(m, d)
					a = m.M
				}
			} else {
				n = *(*int32)(unsafe.Add(a, _consts[27]))
				Fn4465(m, n)
				a = m.M
			}
		} else {
			l = *(*int32)(unsafe.Add(a, _consts[28]))
			Fn4465(m, l)
			a = m.M
		}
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
		h = 0
	}
	m.G0 = c + 16
	return h
}
func Fn1395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, d, c int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	if e != 2 {
		c = 19619644
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0+68)))
		g = *(*int32)(unsafe.Add(a, uint32(f+-8)))
		b = g & -2
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
			c = b
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
			c = b
		}
	}
	return c
}
func Fn1405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, e, k, b, l, n, o, f, p, q, d, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = Fn1351(m, e, l1, c+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		i = b
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(e+4)))
		if l != 19602000 {
			if b != 19619644 {
				f = *(*int32)(unsafe.Add(a, _consts[27]))
				if b != 0 {
					q = Fn903(m, f, b)
					a = m.M
					d = q
				} else {
					p = Fn888(m, f)
					a = m.M
					d = p
				}
				if d == 0 {
				} else {
					Fn4456(m, d)
					a = m.M
				}
			} else {
				o = *(*int32)(unsafe.Add(a, _consts[27]))
				Fn4465(m, o)
				a = m.M
			}
		} else {
			n = *(*int32)(unsafe.Add(a, _consts[28]))
			Fn4465(m, n)
			a = m.M
		}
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
		i = 0
	}
	m.G0 = c + 16
	return i
}
func Fn1411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, W, t, f, o, X, u, v, g, w, x, h, y, z, A, B int32
	var C, Y, Z, aa, D, i, E, d, F, j, G, H, I, J, p, e int32
	var ab, b, ac, c, K, k, L, l, N, n, O, ad, P, Q, R, S int32
	var q, T, ae, U, af, r, s int32
	V = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if V < 2 {
		goto k
	}
	W = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	f = Fn3310(m, 16999522)
	a = m.M
	if f != 0 {
		goto l
	}
	A = -1
m:
	if A < 0 {
		s = W
		goto c
	}
k:
	B = 0
	C = l0 + 32
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Y == B {
		goto n
	}
	p = 0
d:
	if p != 0 {
		s = B
		goto c
	}
	e = 0
	ab = m.G0
	b = ab - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if l1 == e {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	ac = Fn4627(m, l1, 16782472, 1, 3, b)
	a = m.M
	if ac == 0 {
		r = e
		goto e
	}
o:
	c = Fn4588(m, 19602816)
	a = m.M
	if c == 0 {
		r = e
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < K {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l0
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
f:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
g:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
h:
	ad = 0
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	q = c + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = c + -4
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | ae&3
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+20))) = n
	U = P + 3824
	af = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	r = c
e:
	m.G0 = b + 32
	s = r
c:
	return s
l:
	o = 0
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	if t != 0 {
		goto q
	}
	u = X
r:
	v = 0
	g = Fn3700(m, f, u, 1, v, v)
	a = m.M
	if g != 0 {
		goto s
	}
	h = -1
b:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto i
	}
	Fn2323(m, f)
	a = m.M
i:
	A = h
	goto m
s:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		h = o
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		h = o
		goto b
	}
	Fn2323(m, g)
	a = m.M
	h = o
	goto b
q:
	u = t
	goto r
n:
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(Z)
	aa = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	i = *(*int32)(unsafe.Add(a, uint32(D+132)))
	if i == aa {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = i
t:
	d = *(*int32)(unsafe.Add(a, uint32(D+128)))
	if d == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
v:
	j = Fn903(m, d, l0)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto j
	}
	Fn2323(m, d)
	a = m.M
j:
	if j != 0 {
		goto w
	}
	p = 1
	goto d
a:
	p = 0
	goto d
w:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto a
	}
	Fn2323(m, j)
	a = m.M
	goto a
}
func Fn1429(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, n, o, p, i, d, j, c, q, r, s, k, e, l, f int32
	var g int32
	h = 0
	b = *(*int32)(unsafe.Add(a, _consts[29]))
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if -1 < n {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = o
a:
	if -1 < d {
		j = d
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 8
	j = -1
e:
	if l0 == j {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, _consts[30]))
	q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if -1 < q {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e = r
b:
	if -1 < e {
		l = e
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 8
	l = -1
h:
	if l0 != l {
		g = h
		goto c
	}
f:
	f = Fn2328(m, 19603216)
	a = m.M
	if f == 0 {
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l0
	g = f
c:
	return g
d:
	p = Fn9469(m, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		d = i
		goto a
	}
	Fn9470(m, b)
	a = m.M
	d = i
	goto a
g:
	s = Fn9469(m, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if s == 0 {
		e = k
		goto b
	}
	Fn9470(m, c)
	a = m.M
	e = k
	goto b
}
func Fn1430(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, i, j, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = m.G0
	c = h - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = c + 12
	Fn3245(m, d)
	a = m.M
	i = Fn3325(m, d, 16978639, b)
	a = m.M
	if -1 < i {
		j = Fn3264(m, c+12)
		a = m.M
		e = j
	} else {
		Fn3249(m, c+12)
		a = m.M
		e = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return e
}
func Fn1433(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, d, i, b, j, e, f int32
	c = Fn9540(m, l0)
	a = m.M
	if -1 < c {
		d = 0
		i = Fn3308(m, l0, c, 1, d, d)
		a = m.M
		b = i
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4467(m, h, 16876201)
		a = m.M
		b = g
	}
	if b != 0 {
		j = Fn1432(m, b)
		a = m.M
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
		return j
	}
	return 0
}
func Fn1449(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[7]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if 99 < uint32(c) {
		Fn2592(m, l0)
		a = m.M
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = l0
	return
}
func Fn1453(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, F, G, H, g, I, h, J, p, i, K, j, c, q, r int32
	var s, t, k, u, v, w, l, x, y, L, d, e, z, A, B, f int32
	var C, D, N, E, n int32
	var O float64
	o = 0
	O = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	b = Fn5795(m, O, 114, o, 2, o)
	a = m.M
	if b == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[2]))
		G = Fn1228(m, F)
		a = m.M
		return G
	}
	if b&3 == 0 {
		c = b
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if H != 0 {
		goto d
	}
	e = b - b
e:
	if e != 1 {
		goto f
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	A = z & 255
	if z < 0 {
		goto g
	}
	B = A*24 + 19724404
h:
	n = B
c:
	Fn2582(m, b)
	a = m.M
	return n
b:
	e = d - b
	goto e
a:
	q = c + -5
	r = c + -4
i:
	s = 4
	t = q + s
	k = r + s
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = k
		goto i
	}
	w = t
	l = k
j:
	x = 1
	y = w + x
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if L != 0 {
		w = y
		l = l + x
		goto j
	}
	d = y
	goto b
d:
	g = b + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if I == 0 {
		d = g
		goto b
	}
	h = b + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J == 0 {
		d = h
		goto b
	}
	p = 3
	i = b + p
	if i&p == 0 {
		c = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		d = i
		goto b
	}
	j = b + 4
	if j&3 != 0 {
		d = j
		goto b
	}
	c = j
	goto a
f:
	f = Fn3297(m, e, 127)
	a = m.M
	if f != 0 {
		goto k
	}
	n = 0
	goto c
g:
	B = A<<5 + 19723380
	goto h
k:
	C = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if C&32 == 0 {
		goto l
	}
	if C&64 != 0 {
		goto m
	}
	D = 28
n:
	E = f + D
o:
	if e == 0 {
		goto p
	}
	base.MemoryCopy(m, E, b, e)
p:
	n = f
	goto c
l:
	N = *(*int32)(unsafe.Add(a, uint32(f+28)))
	E = N
	goto o
m:
	D = 20
	goto n
}
func Fn1459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = Fn2765(m, l1, 19926612, 19604080, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	d = 31
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(c) >> (uint(d) % 32))
	e = c >> (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e & 16893600
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e & 16819237
	return
}
func Fn1466(m *base.Module, l0 int32, l1 int32) float64 {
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
func Fn1499(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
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
	return 0
}
func Fn1501(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = Fn1502(m, l0, l0)
	b = m.M
	if a != 0 {
		e = Fn591(m, a)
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
	return 0
}
func Fn1505(m *base.Module, l0 int32) int32 {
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
	b = Fn989(m, g, l-g+-128)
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
	p = Fn989(m, i, o-i+-128)
	a = m.M
	j = p
b:
	return j
}
func Fn1510(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, o, d, e, p, q, f, g, c, h, i, b, r, j int32
	var k int64
	l = 19605132
	n = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d = n + o
	if -1 < d {
		e = 0
		p = *(*int32)(unsafe.Add(a, _consts[33]))
		q = *(*int32)(unsafe.Add(a, _consts[34]))
		f = 3
		g = *(*int32)(unsafe.Add(a, _consts[35]))
		c = Fn4589(m, (p+q*d+f)&-4, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != e))<<(uint(f)%32))
		a = m.M
		if c == e {
			i = e
		} else {
			*(*int32)(unsafe.Add(a, uint32(c+4))) = l
			h = *(*int32)(unsafe.Add(a, _consts[36]))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, _consts[36])) = h + 1
			}
			Fn2386(m, c)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(c+8))) = d
			i = c
		}
		b = i
	} else {
		Fn4503(m, 16938269, 2056)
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
func Fn1514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, i, b, j, e, f int32
	c = Fn9540(m, l1)
	a = m.M
	if -1 < c {
		d = 0
		i = Fn3308(m, l1, c, 1, d, d)
		a = m.M
		b = i
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4467(m, h, 16876201)
		a = m.M
		b = g
	}
	if b != 0 {
		j = Fn1513(m, l0, b)
		a = m.M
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
		return j
	}
	return 0
}
func Fn1528(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, f, a, e, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d+38))))
	if f != 1 {
		c = 19619644
	} else {
		a = d + -36
		e = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < e {
			c = a
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = e + 1
			c = a
		}
	}
	return c
}
func Fn1529(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, f, a, e, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d+38))))
	if f != 1 {
		c = 19619644
	} else {
		a = d + -36
		e = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < e {
			c = a
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = e + 1
			c = a
		}
	}
	return c
}
func Fn1537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, c, i, j, k, g, h int32
	d = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = Fn1534(m, e, l1, d, 0)
	a = m.M
	if f == -2 {
		return -1
	}
	if -1 < f {
		h = d
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if b != 0 {
		goto c
	}
	return 0
b:
	return h
c:
	c = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if c == 19614240 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if i&536870912 != 0 {
		goto a
	}
	j = Fn2866(m, c, 19614240)
	a = m.M
	if j != 0 {
		goto a
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	g = -1
d:
	h = g
	goto b
a:
	k = Fn1989(m, b, l1)
	a = m.M
	g = k
	goto d
}
func Fn1542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, o, f, e, g, c, d, p, q, h, i, j, k, l int32
	b = Fn1502(m, l0, l0)
	a = m.M
	if b == 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if o&2 != 0 {
		goto d
	}
c:
	Fn4503(m, 16937432, 3269)
	a = m.M
	j = -1
e:
	if j <= -1 {
		goto f
	}
	return b
a:
	return 0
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
	Fn2323(m, b)
	a = m.M
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if f < 2 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = e + f<<2 + -4
	if uint32(g) <= uint32(e) {
		goto b
	}
	c = e
	d = g
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	h = c + 4
	i = d + -4
	if uint32(h) < uint32(i) {
		c = h
		d = i
		goto g
	}
b:
	j = 0
	goto e
}
func Fn1543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, e, u, v, i, c, j, k, l, n, o, f, p, w, q int32
	var x, b, g, y, z, A, B, h, r, s int32
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if e == t {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = v + -1
	Fn2386(m, e)
	a = m.M
	c = e
e:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	l = *(*int32)(unsafe.Add(a, uint32(k+3836)))
	n = l + 4
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	f = c + -8
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	p = c + -4
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o | w&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = j
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = j
	q = k + 3824
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	b = c
f:
	if b == 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l0 == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if y&536870912 != 0 {
		goto h
	}
g:
	if g == 19614240 {
		goto i
	}
	z = Fn2866(m, g, 19614240)
	a = m.M
	if z == 0 {
		goto b
	}
i:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, A, 16789825)
	a = m.M
	h = -1
c:
	if h <= -1 {
		goto j
	}
	return b
a:
	return 0
d:
	i = Fn4588(m, 19611248)
	a = m.M
	if i != 0 {
		c = i
		goto e
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto f
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
h:
	B = Fn1983(m, b, l0, 1, 0)
	a = m.M
	h = B
	goto c
b:
	Fn4503(m, 16937485, 4369)
	a = m.M
	h = -1
	goto c
}
func Fn1549(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2323(m, f)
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
	Fn2323(m, g)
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
	Fn2323(m, h)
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
	Fn2323(m, i)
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
	Fn2323(m, k)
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
	Fn2323(m, l)
	a = m.M
b:
	return 19619644
i:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4467(m, ag, 16897599)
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
	X = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4467(m, X, 16897668)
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
	W = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4467(m, W, 16897599)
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
	Fn3714(m, b+-36)
	a = m.M
o:
	ab = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn4554(m, n)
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
	Fn2323(m, d)
	a = m.M
	c = e
	goto a
}
func Fn1555(m *base.Module, l0 int64) int32 {
	d := m.M
	var a int64
	var c, b int32
	a = l0 + 2
	if 1 < uint64(a) {
		goto b
	}
	switch base.I32_wrap_i64(a) {
	default:
	case 1:
		b = 16883108
		goto a
	}
	return 16904921
a:
	return b
b:
	c = *(*int32)(unsafe.Add(d, uint32(base.I32_wrap_i64(l0)&7<<2)+uint32(_consts[40])))
	b = c
	goto a
}
func Fn1586(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, i, j, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = m.G0
	c = h - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = c + 12
	Fn3245(m, d)
	a = m.M
	i = Fn3325(m, d, 16978761, b)
	a = m.M
	if -1 < i {
		j = Fn3264(m, c+12)
		a = m.M
		e = j
	} else {
		Fn3249(m, c+12)
		a = m.M
		e = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return e
}
func Fn1588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, d, u, v, h, b, i, j, k, l, n, o, e, p int32
	var w, q, x, r, s, t int32
	if l1 == 19619644 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		t = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	return l0
a:
	return t
c:
	if l1 != 0 {
		goto d
	}
	Fn4503(m, 16937512, 68)
	a = m.M
	s = 0
e:
	t = s
	goto a
d:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if d == g {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = v + -1
	Fn2386(m, d)
	a = m.M
	b = d
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
i:
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	l = *(*int32)(unsafe.Add(a, uint32(k+3836)))
	n = l + 4
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	e = b + -8
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	p = b + -4
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o | w&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 224
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	q = k + 3824
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	r = b
j:
	s = r
	goto e
f:
	h = Fn4588(m, 19577000)
	a = m.M
	if h == 0 {
		r = g
		goto j
	}
	b = h
	goto g
}
func Fn1593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn1603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn1658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn1667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, y, c, z, i, j, k, l, A, e, f, n, B, d, o int32
	var p, C, q, b, g, D, r, E, s, t, F, u, v, h int32
	if l1 != 0 {
		goto e
	}
	Fn4503(m, 16937622, 714)
	a = m.M
b:
	q = -1
f:
	b = q
c:
	if b != -1 {
		goto g
	}
	g = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if r == g {
		s = g
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = E
h:
	if s != 0 {
		h = g
		goto d
	}
g:
	t = 19619644
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if F == 0 {
		h = t
		goto d
	}
	u = 0
	if u < b {
		goto i
	}
	v = u
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	h = t
d:
	return h
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&1 == 0 {
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, y, 16928100)
		a = m.M
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(c)) {
		z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		b = z * (1 - c&3)
		goto c
	}
	i = 3
	j = int32(uint32(c) >> (uint(i) % 32))
	k = c & i
	l = j<<2 + l1
	A = *(*int32)(unsafe.Add(a, uint32(l+8)))
	e = A
	f = l + 4
	n = j + -1
k:
	if 3 < uint32(e) {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	d = B | e<<30
	o = n + -1
	if 0 < o {
		e = d
		f = f + -4
		n = o
		goto k
	}
	if d < 0 {
		goto l
	}
	b = d * (1 - k)
	goto c
a:
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, C, 16800745)
	a = m.M
	goto b
l:
	if uint32(k) < 2 {
		goto a
	}
	p = -2147483648
	if d == p {
		q = p
		goto f
	}
	goto a
i:
	v = b
	goto j
}
func Fn1696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, d, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(e) <= uint32(l1) {
		c = 0
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		b = *(*int32)(unsafe.Add(a, uint32(f+l1<<2)))
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
			c = b
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
			c = b
		}
	}
	return c
}
func Fn1729(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, F, G, n, d, H, I, J, K, b, L, N, e, f, O int32
	var P, o, p, i, c, q, r, g, s, t, h, Q, R, j, u, v int32
	var w, x, y, z, k, A, S, B, T, C, l int32
	_, _ = F, J
	if l0 == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if E&2 != 0 {
		goto g
	}
f:
	F = 0
	G = m.G0
	n = 16
	d = G - n
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16937432
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 3284
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn4459(m, H, I, 16855515, d)
	a = m.M
	m.G0 = d + n
	return 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 0 {
		goto h
	}
	l = 19731580
b:
	return l
h:
	if -1 < b {
		goto i
	}
	Fn4503(m, 16937735, 40)
	a = m.M
c:
	C = 0
j:
	l = C
	goto b
d:
	q = 0
	r = b
	g = q
	s = q
k:
	t = 1
	h = *(*int32)(unsafe.Add(a, uint32(K+g)))
	if s&t != 0 {
		j = t
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+85))))
	j = int32(uint32(R&64) >> 6)
l:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c+g+16))) = h
	v = r + -1
	if v != 0 {
		r = v
		g = g + 4
		s = j
		goto k
	}
	if j == 0 {
		C = c
		goto j
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	k = c + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	A = c + -4
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | S&3
	B = w + 3824
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	l = c
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	c = i
	goto d
i:
	if 20 < uint32(b) {
		goto n
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	e = N + b<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	if f == L {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = P + -1
	Fn2386(m, f)
	a = m.M
	i = f
	goto e
o:
	p = Fn4493(m)
	a = m.M
	if p != 0 {
		c = p
		goto d
	}
	goto c
a:
	o = Fn4590(m, 19637168, b)
	a = m.M
	if o != 0 {
		i = o
		goto e
	}
	goto c
n:
	if 536870907 < uint32(b) {
		goto o
	}
	goto a
	goto a
}
func Fn1742(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, d, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if uint32(e) <= uint32(l2) {
		c = 0
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		b = *(*int32)(unsafe.Add(a, uint32(f+l2<<2)))
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
			c = b
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
			c = b
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2 + 1
	return
}
func Fn1746(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, d, v, h, i, w, x, y, j, z, A, b, k, l int32
	var B, n, o, e, p, C, q, D, r, E, F, s, G, H, t, u int32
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
		y = *(*int32)(unsafe.Add(a, _consts[7]))
		j = y + 3824
		z = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = z + -1
		A = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = A & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(B+84)))
	o = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
	} else {
		p = -4
		C = *(*int32)(unsafe.Add(a, uint32(l0+p)))
		q = C & p
		*(*int32)(unsafe.Add(a, uint32(q))) = e
		D = 0
		*(*int32)(unsafe.Add(a, uint32(o))) = D
		r = e + 4
		E = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = E&3 | q
		F = *(*int32)(unsafe.Add(a, _consts[7]))
		s = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	t = H + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2592(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	return
}
func Fn1753(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4458(m, g, f, 19697728)
	a = m.M
	return 0
}
func Fn1761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, d, g, h, u, v, i, j, b, k, w, l, x, n, c int32
	var y, o, p, q, r, s, z, t, A int32
	e = 0
	f = 19609248
	d = *(*int32)(unsafe.Add(a, _consts[43]))
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	if d&4 == e {
		j = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[45]))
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
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = k + 1
d:
	Fn2386(m, b)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if w&4 == 0 {
		goto a
	}
	Fn2054(m, b, f)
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
f:
	o = *(*int32)(unsafe.Add(a, _consts[7]))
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
func Fn1771(m *base.Module, l0 int32, l1 int32) int32 {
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
	return 19619644
}
func Fn1782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, o, d, e, p, q, g, c, r, h, f, b, i, j int32
	_, _ = n, r
	if l1 == 0 {
		return 19674560
	}
	if l1 < 536870909 {
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, l, 16845704)
	a = m.M
	b = k
a:
	if b == 0 {
		return 0
	}
	if l0 != 0 {
		goto d
	}
	i = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1<<3 | i
	j = l1 << 2
	if j == 0 {
		goto f
	}
	base.MemoryCopy(m, b+12, l2, j)
f:
	return b
c:
	n = base.B2i32(1 < uint32(l1))
	if 1 < uint32(l1) {
		goto b
	}
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if e == o {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))) = p
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))) = q + -1
	Fn2386(m, e)
	a = m.M
	f = e
g:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l1<<3 | base.B2i32(l1 == 0)
	b = f
	goto a
b:
	if 1 < uint32(l1) {
		goto h
	}
	g = 1
i:
	c = Fn2589(m, g<<2+12)
	a = m.M
	if c == 0 {
		r = Fn4493(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < h {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = h + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto g
h:
	g = l1
	goto i
d:
	i = 2
	goto e
}
func Fn1790(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, c, j, y, z, k, l, b, d, A, n, o, p, q, r, B int32
	var g, h, s, C, e, t, u, f, v, w, i, D, E int32
	x = m.G0
	c = x - 16
	m.G0 = c
	j = c + 12
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if l0 != 0 {
		goto f
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	i = -1
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, E, 16876685)
	a = m.M
g:
	m.G0 = c + 16
	return i
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+84)))
	k = z & 16777216
	if k != 0 {
		b = l0
		goto e
	}
	l = Fn509(m, l0)
	a = m.M
	if l != 0 {
		b = l
		goto e
	}
	i = -1
	goto d
e:
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(d) {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = A * (1 - d&3)
b:
	if k != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	i = f
	goto d
h:
	n = 3
	o = int32(uint32(d) >> (uint(n) % 32))
	p = d & n
	q = 1 - p
	r = o<<2 + b
	B = *(*int32)(unsafe.Add(a, uint32(r+8)))
	g = B
	h = r + 4
	s = o + -1
i:
	if 4 <= uint32(g) {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	e = C | g<<30
	t = s + -1
	if 0 < t {
		g = e
		h = h + -4
		s = t
		goto i
	}
	if e < 0 {
		goto j
	}
	f = e * q
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	f = -1
	goto b
j:
	if uint32(p) < 2 {
		goto a
	}
	u = -2147483648
	if e == u {
		f = u
		goto b
	}
	goto a
	goto a
}
func Fn1791(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, c, j, z, A, k, l, b, d, B, n, o, p, q, r, C int32
	var g, h, s, D, e, t, u, f, v, w, i, E, F, x int32
	y = m.G0
	c = y - 16
	m.G0 = c
	j = c + 12
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if l0 != 0 {
		goto f
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	i = -1
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		x = i
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, F, 16788227)
	a = m.M
	x = -1
g:
	m.G0 = c + 16
	return x
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(z+84)))
	k = A & 16777216
	if k != 0 {
		b = l0
		goto e
	}
	l = Fn509(m, l0)
	a = m.M
	if l != 0 {
		b = l
		goto e
	}
	i = -1
	goto d
e:
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(d) {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = B * (1 - d&3)
b:
	if k != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	i = f
	goto d
h:
	n = 3
	o = int32(uint32(d) >> (uint(n) % 32))
	p = d & n
	q = 1 - p
	r = o<<2 + b
	C = *(*int32)(unsafe.Add(a, uint32(r+8)))
	g = C
	h = r + 4
	s = o + -1
i:
	if 4 <= uint32(g) {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	e = D | g<<30
	t = s + -1
	if 0 < t {
		g = e
		h = h + -4
		s = t
		goto i
	}
	if e < 0 {
		goto j
	}
	f = e * q
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	f = -1
	goto b
j:
	if uint32(p) < 2 {
		goto a
	}
	u = -2147483648
	if e == u {
		f = u
		goto b
	}
	goto a
	goto a
}
func Fn1817(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1806(m, l0, l1, 2, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 3 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[15]))
			Fn4467(m, f, 16786276)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1818(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1806(m, l0, l1, 4, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 5 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[15]))
			Fn4467(m, f, 16788187)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1819(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1806(m, l0, l1, 4, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 5 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[15]))
			Fn4467(m, f, 16876593)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1820(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1806(m, l0, l1, 8, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 9 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[15]))
			Fn4467(m, f, 16876547)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1821(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1806(m, l0, l1, 4, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 5 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[15]))
			Fn4467(m, f, 16800829)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1822(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1806(m, l0, l1, 1, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 2 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[15]))
			Fn4467(m, f, 16800988)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1823(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1806(m, l0, l1, 2, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 3 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[15]))
			Fn4467(m, f, 16801023)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1806(m, l0, l1, 4, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 5 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[15]))
			Fn4467(m, f, 16801186)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1825(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1806(m, l0, l1, 8, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 9 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[15]))
			Fn4467(m, f, 16801059)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1860(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, f, c, b, g, h, d int32
	a = 0
	f = m.G0
	c = 16
	b = f - c
	m.G0 = b
	g = Fn1827(m, l0, b+12, a, a, a)
	e = m.M
	h = *(*int32)(unsafe.Add(e, uint32(b)+12))
	m.G0 = b + c
	if g == -1 {
		d = a
	} else {
		d = h
	}
	return d
}
func Fn1867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = Fn2765(m, l1, 19926824, 19610488, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	d = 31
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(c) >> (uint(d) % 32))
	e = c >> (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e & 16893575
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e & 16819319
	return
}
func Fn1881(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = l0 + 20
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
	return
}
func Fn1887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, q, r, s, t, h, c, d, i, u, j, k, v, w, l, n int32
	var e, o, p, x, y, z, b, f int32
	g = 19620436
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&1 == 0 {
		f = g
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
		if t&1 == 0 {
			f = g
		} else {
			h = 8
			c = *(*int32)(unsafe.Add(a, uint32(l1+h)))
			d = *(*int32)(unsafe.Add(a, uint32(l0+h)))
			if 15 < uint32(c|d) {
				l = 3
				n = c & l
				if d&l != 2 {
					if n != 2 {
						z = Fn1858(m, l0, l1)
						a = m.M
						b = z
					} else {
						y = Fn1857(m, l0, l1)
						a = m.M
						b = y
					}
				} else {
					if n != 2 {
						x = Fn1857(m, l1, l0)
						a = m.M
						b = x
					} else {
						e = Fn1858(m, l0, l1)
						a = m.M
						if e != 0 {
							o = e + 8
							p = *(*int32)(unsafe.Add(a, uint32(o)))
							*(*int32)(unsafe.Add(a, uint32(o))) = 2 - p&3 | p&-8
							b = e
						} else {
							b = 0
						}
					}
				}
			} else {
				i = 12
				u = *(*int32)(unsafe.Add(a, uint32(l1+i)))
				j = 1
				k = 3
				v = *(*int32)(unsafe.Add(a, uint32(l0+i)))
				w = Fn1835(m, base.I64_extend_i32_s(u*(j-c&k))+base.I64_extend_i32_s(v*(j-d&k)))
				a = m.M
				b = w
			}
			f = b
		}
	}
	return f
}
func Fn1888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, q, r, s, t, h, c, d, i, u, j, k, v, w, l, n int32
	var x, e, o, p, y, z, b, f int32
	g = 19620436
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&1 == 0 {
		f = g
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
		if t&1 == 0 {
			f = g
		} else {
			h = 8
			c = *(*int32)(unsafe.Add(a, uint32(l1+h)))
			d = *(*int32)(unsafe.Add(a, uint32(l0+h)))
			if 15 < uint32(c|d) {
				l = 3
				n = c & l
				if d&l != 2 {
					if n != 2 {
						z = Fn1857(m, l0, l1)
						a = m.M
						b = z
					} else {
						y = Fn1858(m, l0, l1)
						a = m.M
						b = y
					}
				} else {
					if n != 2 {
						e = Fn1858(m, l0, l1)
						a = m.M
						if e != 0 {
							o = e + 8
							p = *(*int32)(unsafe.Add(a, uint32(o)))
							*(*int32)(unsafe.Add(a, uint32(o))) = 2 - p&3 | p&-8
							b = e
						} else {
							b = 0
						}
					} else {
						x = Fn1857(m, l1, l0)
						a = m.M
						b = x
					}
				}
			} else {
				i = 12
				u = *(*int32)(unsafe.Add(a, uint32(l0+i)))
				j = 1
				k = 3
				v = *(*int32)(unsafe.Add(a, uint32(l1+i)))
				w = Fn1835(m, base.I64_extend_i32_s(u*(j-d&k))-base.I64_extend_i32_s(v*(j-c&k)))
				a = m.M
				b = w
			}
			f = b
		}
	}
	return f
}
func Fn1889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, t, u, v, w, h, i, j, k, l, n, x, o, p, y, z int32
	var b, A, B, q, c, C, D, E, r, s, d, e, f int32
	g = 19620436
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&1 == 0 {
		f = g
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&1 == 0 {
		f = g
		goto b
	}
	h = 8
	i = l1 + h
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = l0 + h
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if 15 < uint32(j|l) {
		goto e
	}
	n = 12
	x = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	o = 1
	p = 3
	y = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	z = Fn1835(m, base.I64_extend_i32_s(x*(o-j&p))*base.I64_extend_i32_s(y*(o-l&p)))
	a = m.M
	e = z
c:
	f = e
b:
	return f
e:
	b = Fn1909(m, l0, l1)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if (A^B)&3 == 0 {
		d = b
		goto a
	}
	if b == 0 {
		d = b
		goto a
	}
	q = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 2 - c&3 | c&-8
	e = b
	goto c
a:
	e = d
	goto c
f:
	D = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = Fn1835(m, 0-base.I64_extend_i32_s(D*(1-c&3)))
	a = m.M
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
	d = E
	goto a
}
func Fn1921(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = b<<4 + 19674560
a:
	return e
d:
	k = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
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
	y = 19674544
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
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == C {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = E + -1
	Fn2386(m, g)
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
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto l
	}
	G = Fn4493(m)
	a = m.M
	e = 0
	goto a
j:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		F = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < q {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = q + 1
m:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto k
l:
	t = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < u {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = u + 1
n:
	Fn2386(m, c)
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
func Fn1926(m *base.Module, l0 int32) {
	a := m.M
	var R, S, s, t, u, v, T, b, w, x, U, q, V, W, y, z int32
	var X, A, Y, Z, f, g, B, C, aa, D, j, k, ab, d, l, E int32
	var ac, ad, F, G, ae, c, H, I, af, r, ag, ah, J, K, ai, L int32
	var aj, ak, h, i, N, O, al, P, n, o, am, e, p, Q, an int32
	_, _, _, _, _, _, _, _, _, _, _, _ = U, V, W, X, Y, ac, af, ag, ah, ai, aj, an
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[38])))
	t = *(*int32)(unsafe.Add(a, _consts[47]))
	u = 32
	v = (int32(uint32(t)>>14)&1+base.B2i32(t&24 != R))<<3 | u
	T = m.G0
	b = T - 400
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16799278
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = b + 160
	x = 128
	U = Fn5146(m, w, x, 16875633, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	q = b + u
	V = Fn5146(m, q, x, 17031480, b)
	a = m.M
	W = Fn9493(m, q, l0)
	a = m.M
	y = Fn9540(m, q)
	a = m.M
	if 34 < y {
		goto e
	}
	z = y + -35
f:
	X = Fn9492(m, 32, l0)
	a = m.M
	A = z + 1
	if A != 0 {
		z = A
		goto f
	}
e:
	Y = Fn9492(m, 61, l0)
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
	ac = Fn9493(m, b+288, l0)
	a = m.M
	m.G0 = b + 400
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[48])))
	G = 20
	ae = m.G0
	c = ae - 400
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16799315
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	H = c + 160
	I = 128
	af = Fn5146(m, H, I, 16875633, c+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	r = c + 32
	ag = Fn5146(m, r, I, 17031480, c)
	a = m.M
	ah = Fn9493(m, r, l0)
	a = m.M
	J = Fn9540(m, r)
	a = m.M
	if 34 < J {
		goto j
	}
	K = J + -35
k:
	ai = Fn9492(m, 32, l0)
	a = m.M
	L = K + 1
	if L != 0 {
		K = L
		goto k
	}
j:
	aj = Fn9492(m, 61, l0)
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
	an = Fn9493(m, c+288, l0)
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
func Fn1929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, d, h, i, e, j, b int32
	c = -3
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f != 19646544 {
		b = c
	} else {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
		if g == 0 {
			b = c
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l1+12)))
			if d != -1 {
				e = d
			} else {
				h = *(*int32)(unsafe.Add(a, _consts[49]))
				i = m.T0[h].(func(*base.Module, int32) int32)(m, l1)
				a = m.M
				e = i
			}
			j = Fn1930(m, l0, l1, e)
			a = m.M
			b = j
		}
	}
	return b
}
func Fn1933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, d, e, k, f, b, g, h, i, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if c != -1 {
		i = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	d = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	if d != -1 {
		i = d
		goto b
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	f = k + 88
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	if b == e {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return -3
b:
	l = Fn1930(m, l0, l1, i)
	a = m.M
	return l
}
func Fn1957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, w, x, i, y, b, z, c, g, A, B, C, j, k, f, d int32
	var D, l, n, E, o, F, p, q, G, r, s, t, H, I, e, u int32
	var v int32
	_, _ = G, H
	h = Fn9540(m, l1)
	a = m.M
	if -1 < h {
		goto e
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, x, 16876201)
	a = m.M
	b = w
f:
	if b == 0 {
		return 0
	}
	z = m.G0
	c = z - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 19614240 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if A&536870912 != 0 {
		goto b
	}
	B = Fn2866(m, g, 19614240)
	a = m.M
	if B != 0 {
		goto b
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	e = 0
a:
	m.G0 = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	return e
e:
	i = 0
	y = Fn3308(m, l1, h, 1, i, i)
	a = m.M
	b = y
	goto f
b:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if C != 19646544 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if j != -1 {
		t = j
		goto d
	}
g:
	k = Fn2347(m, b)
	a = m.M
	if k != -1 {
		t = k
		goto d
	}
	f = 0
	d = Fn4477(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d+4)))
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if D == l {
		goto h
	}
	Fn4456(m, d)
	a = m.M
	e = f
	goto a
d:
	H = Fn1934(m, l0, b, t, c+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = I
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n != 19614240 {
		goto i
	}
	p = 17017318
	q = l
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	G = Fn4454(m, q, p, c)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		e = f
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		e = f
		goto a
	}
	Fn2323(m, d)
	a = m.M
	e = f
	goto a
i:
	E = Fn2866(m, n, 19614240)
	a = m.M
	if E != 0 {
		goto k
	}
	o = 17017359
l:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o
	q = F
	goto j
k:
	o = 17017318
	goto l
}
func Fn1980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, y, z, j, A, b, B, e, g, C, D, E, F, h, G, k int32
	var l, d, H, n, o, I, p, J, q, r, K, s, t, u, v, L int32
	var c, w, x, f int32
	_ = K
	i = Fn9540(m, l1)
	a = m.M
	if -1 < i {
		goto e
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, z, 16876201)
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
	if g == 19614240 {
		goto j
	}
	D = Fn2866(m, g, 19614240)
	a = m.M
	if D == 0 {
		goto k
	}
j:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, E, 16855102)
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
	Fn2323(m, b)
	a = m.M
	f = c
	goto b
e:
	j = 0
	A = Fn3308(m, l1, i, 1, j, j)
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
	Fn4503(m, 16937485, 3288)
	a = m.M
	c = -1
	goto a
l:
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if G != 19646544 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if k != -1 {
		v = k
		goto d
	}
m:
	l = Fn2347(m, b)
	a = m.M
	if l != -1 {
		v = l
		goto d
	}
	d = Fn4477(m)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if H == n {
		goto n
	}
	Fn4456(m, d)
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
	L = Fn1978(m, l0, b, v, l2)
	a = m.M
	c = L
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o != 19614240 {
		goto o
	}
	q = 17017318
	r = n
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	K = Fn4454(m, r, q, e)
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
	Fn2323(m, d)
	a = m.M
	goto c
o:
	I = Fn2866(m, o, 19614240)
	a = m.M
	if I != 0 {
		goto q
	}
	p = 17017359
r:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	q = p
	r = J
	goto p
q:
	p = 17017318
	goto r
}
func Fn2004(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, k, p, q, I, J, r, s, b, t, K, l, L, u, c int32
	var N, d, v, e, w, x, f, y, z, A, g, B, h, C, D, i int32
	var E, F, G, O, P, j, H, Q int32
	n = 0
	o = 19614240
	k = *(*int32)(unsafe.Add(a, _consts[50]))
	p = *(*int32)(unsafe.Add(a, _consts[51]))
	if k&4 == n {
		s = p
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[52]))
	I = *(*int32)(unsafe.Add(a, uint32(q+16)))
	J = *(*int32)(unsafe.Add(a, uint32(q+12)))
	r = I + J
	s = p + r<<2 + (r+3)&-4 + 4
i:
	b = Fn4589(m, s, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != n))<<3)
	a = m.M
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = o
	t = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < t {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = t + 1
j:
	Fn2386(m, b)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if K&4 == 0 {
		goto h
	}
	Fn2054(m, b, o)
	a = m.M
h:
	if b != 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + -1
	if l != 1 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	u = int32(1) << (uint(L) % 32)
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if N == 0 {
		goto l
	}
	if c < 1 {
		goto b
	}
	d = int32(int64(u)+int64(l0)) + 24
	v = c
m:
	e = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	if e == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	A = v + -1
	if A != 0 {
		d = d + 8
		v = A
		goto m
	}
b:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if O != 3 {
		goto e
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if P != 1 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	H = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	if 79 < uint32(H) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))) = l0
n:
	return b
k:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l0
	*(*int64)(unsafe.Add(a, uint32(b+28))) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	return b
a:
	goto n
l:
	if c < 1 {
		goto b
	}
	g = int32(int64(u)+int64(l0)) + 28
	B = c
o:
	h = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	if h == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto f
	}
	Fn2323(m, h)
	a = m.M
f:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	G = B + -1
	if G != 0 {
		g = g + 12
		B = G
		goto o
	}
	goto b
e:
	Fn2582(m, l0)
	a = m.M
	goto a
}
func Fn2007(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, q, i, d, e, j, k, l, f, n, r, o, g, h, s, t int32
	var p, b, u, v, w, x int32
	_, _ = s, w
	if l0 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19614240 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if q&536870912 != 0 {
		goto a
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4611
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = Fn4459(m, u, v, 16855515, b)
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
func Fn2016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, F, n, g, h, o, p, q, i, r, G, s, j, k, H, I int32
	var t, e, J, K, L, N, b, O, u, v, c, P, w, x, Q, y int32
	var R, z, A, S, B, l, C, D, E, T, d int32
	_, _, _ = H, L, S
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19614240 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if F&536870912 != 0 {
		goto c
	}
	n = 19614240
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
		*(*int32)(unsafe.Add(a, uint32(e))) = 16937485
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5251
		J = *(*int32)(unsafe.Add(a, _consts[2]))
		K = *(*int32)(unsafe.Add(a, _consts[14]))
		L = Fn4459(m, J, K, 16855515, e)
		a = m.M
		m.G0 = e + t
		return -1
	}
c:
	N = m.G0
	b = N - 16
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if O != 19646544 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if u != -1 {
		D = u
		goto e
	}
i:
	v = Fn2347(m, l1)
	a = m.M
	if v != -1 {
		D = v
		goto e
	}
	c = Fn4477(m)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c+4)))
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if P == w {
		goto j
	}
	Fn4456(m, c)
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
	E = Fn1934(m, l0, l1, D, b+12)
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
	if x != 19614240 {
		goto n
	}
	z = 17017318
	A = w
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	S = Fn4454(m, A, z, b)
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
	Fn2323(m, c)
	a = m.M
	d = l
	goto a
n:
	Q = Fn2866(m, x, 19614240)
	a = m.M
	if Q != 0 {
		goto p
	}
	y = 17017359
q:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	z = y
	A = R
	goto o
p:
	y = 17017318
	goto q
}
func Fn2018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var e, a, b, f, c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	b = Fn1934(m, l0, l1, l2, a+12)
	d = m.M
	if b == -3 {
		c = -1
	} else {
		f = *(*int32)(unsafe.Add(d, uint32(a)+12))
		c = base.B2i32(b != -1) & base.B2i32(f != 0)
	}
	m.G0 = a + 16
	return c
}
func Fn2029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, v, w, j, x, b, d, y, k, e, l, z, c, f, A, B int32
	var C, n, o, p, q, D, g, E, F, r, s, G, H, I, h, t int32
	var u int32
	_ = F
	i = Fn9540(m, l1)
	a = m.M
	if -1 < i {
		goto f
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, w, 16876201)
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
		Fn4472(m, 17020586, d, d)
		a = m.M
		m.G0 = e + k
		return 0
	}
	l = 17020586
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19614240 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if A&536870912 != 0 {
		goto a
	}
	B = Fn2866(m, f, 19614240)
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
	Fn2323(m, b)
	a = m.M
d:
	return h
f:
	j = 0
	x = Fn3308(m, l1, i, 1, j, j)
	a = m.M
	b = x
	goto g
a:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if C != 19646544 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if n != -1 {
		q = n
		goto e
	}
h:
	o = Fn2347(m, b)
	a = m.M
	if o != -1 {
		q = o
		goto e
	}
	p = 0
	Fn4471(m, l, p)
	a = m.M
	h = p
	goto c
e:
	D = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	E = Fn4461(m, g)
	a = m.M
	F = Fn1934(m, l0, b, q, c+12)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if r == D {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if s == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[55]))
	H = Fn4470(m, s, G)
	a = m.M
	if H != 0 {
		goto b
	}
	Fn4471(m, l, 0)
	a = m.M
b:
	Fn4451(m, g, E)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = I
	goto c
}
func Fn2030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, B, C, k, D, b, E, c, h, F, G, H, l, n, d, I int32
	var o, p, J, q, K, r, s, L, t, u, v, N, e, w, x, y int32
	var f, g, i, z, A int32
	_ = L
	j = Fn9540(m, l1)
	a = m.M
	if -1 < j {
		goto g
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, C, 16876201)
	a = m.M
	b = B
h:
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
		return -1
	}
	E = m.G0
	c = E - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 19614240 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if F&536870912 != 0 {
		goto a
	}
	G = Fn2866(m, h, 19614240)
	a = m.M
	if G != 0 {
		goto a
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	i = -1
d:
	m.G0 = c + 16
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	return i
g:
	k = 0
	D = Fn3308(m, l1, j, 1, k, k)
	a = m.M
	b = D
	goto h
a:
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if H != 19646544 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if l != -1 {
		v = l
		goto f
	}
i:
	n = Fn2347(m, b)
	a = m.M
	if n != -1 {
		v = n
		goto f
	}
	d = Fn4477(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d+4)))
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if I == o {
		goto j
	}
	Fn4456(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	i = -1
	goto d
f:
	N = Fn1934(m, l0, b, v, c+12)
	a = m.M
	if N != -3 {
		goto k
	}
	f = 0
	g = -1
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	i = g
	goto d
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p != 19614240 {
		goto l
	}
	r = 17017318
	s = o
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	L = Fn4454(m, s, r, c)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
	goto b
l:
	J = Fn2866(m, p, 19614240)
	a = m.M
	if J != 0 {
		goto n
	}
	q = 17017359
o:
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	r = q
	s = K
	goto m
n:
	q = 17017318
	goto o
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		w = 0
		f = w
		g = w
		goto c
	}
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		f = e
		g = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	f = e
	g = x
	goto c
}
func Fn2032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, v, w, h, x, b, y, d, z, i, j, c, A, k, l, B int32
	var n, C, o, p, D, q, f, r, s, E, e, t, u int32
	_ = D
	g = Fn9540(m, l1)
	a = m.M
	if -1 < g {
		goto d
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, w, 16876201)
	a = m.M
	b = v
e:
	if b == 0 {
		return -1
	}
	y = m.G0
	d = y - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if z != 19646544 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if i != -1 {
		s = i
		goto b
	}
f:
	j = Fn2347(m, b)
	a = m.M
	if j != -1 {
		s = j
		goto b
	}
	c = Fn4477(m)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if A == k {
		goto g
	}
	Fn4456(m, c)
	a = m.M
	e = -1
a:
	m.G0 = d + 16
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	return e
d:
	h = 0
	x = Fn3308(m, l1, g, 1, h, h)
	a = m.M
	b = x
	goto e
b:
	E = Fn1970(m, l0, b, s)
	a = m.M
	e = E
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l != 19614240 {
		goto h
	}
	o = 17017318
	p = k
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	D = Fn4454(m, p, o, d)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		e = -1
		goto a
	}
	f = -1
	r = q + f
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		e = f
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = f
	goto a
h:
	B = Fn2866(m, l, 19614240)
	a = m.M
	if B != 0 {
		goto j
	}
	n = 17017359
k:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n
	p = C
	goto i
j:
	n = 17017318
	goto k
}
func Fn2034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn2071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d != 0 {
		e = d
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = b + 1
		}
		*(*int32)(unsafe.Add(a, uint32(c+8))) = b
		e = b
	}
	return e
}
func Fn2095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	if uint32(l2+-1) < 2 {
		goto a
	}
	c = Fn4626(m, 16801340, l2, 1, 2)
	a = m.M
	if c == 0 {
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		b = 19619644
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = e
b:
	f = Fn1982(m, l0, d, b)
	a = m.M
	return f
}
func Fn2112(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, c, g, h, f, k, a, d, l, n, o, e, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	g = Fn903(m, 19611248, l0)
	b = m.M
	if g != 0 {
		*(*int32)(unsafe.Add(b, uint32(c))) = g
		h = 17018132
		f = 0
		k = m.G0
		a = k - 16
		m.G0 = a
		*(*int32)(unsafe.Add(b, uint32(a))) = c
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = h
		d = Fn5126(m, h, f)
		b = m.M
		if d < f {
			e = f
		} else {
			if d != 0 {
				l = *(*int32)(unsafe.Add(b, uint32(a)+12))
				*(*int32)(unsafe.Add(b, uint32(a)+4)) = l
				if d != 1 {
					o = Fn5128(m, a+8, a+4, 0, d)
					b = m.M
					e = o
				} else {
					n = Fn5127(m, a+8, a+4)
					b = m.M
					e = n
				}
			} else {
				e = 19619644
			}
		}
		m.G0 = a + 16
		i = e
	} else {
		i = 0
	}
	m.G0 = c + 16
	return i
}
func Fn2139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, j, U, k, V, t, u, b, v, W, X, w, x, Y, y int32
	var Z, aa, z, A, ab, B, ac, l, C, D, n, E, ad, f, o, ae int32
	var af, ag, p, F, G, H, e, I, J, K, q, ah, ai, L, N, aj int32
	var ak, O, P, Q, d, R, S, al, am, an, r, T, ao, ap, g, s int32
	var h int32
	_, _ = al, an
	c = Fn2347(m, l1)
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
	k = Fn2125(m, l0, l1, c)
	a = m.M
	if -1 < k {
		goto l
	}
	V = Fn4469(m)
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
	if o == 19614240 {
		goto q
	}
	af = Fn2866(m, o, 19614240)
	a = m.M
	if af == 0 {
		goto r
	}
q:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ag, 16855102)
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
	J = Fn1965(m, l0, l1, l2, c)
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
	q = Fn2125(m, l0, l1, c)
	a = m.M
	if -1 < q {
		goto t
	}
	ah = Fn4469(m)
	a = m.M
	if ah != 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn4462(m, ai, l1)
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
	Fn2323(m, l1)
	a = m.M
e:
	am = Fn4477(m)
	a = m.M
	an = Fn1971(m, l0, l1, c)
	a = m.M
	Fn4487(m, am)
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
	Fn2323(m, l)
	a = m.M
i:
	Fn2582(m, b)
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
	p = Fn1934(m, l0, l1, c, f+12)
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
	Fn4463(m, l1)
	a = m.M
	e = F
	goto b
r:
	Fn4503(m, 16937485, 2946)
	a = m.M
	e = -1
	goto b
y:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if H == 0 {
		goto z
	}
	Fn1942(m, H, 2, l0, l1, 0)
	a = m.M
z:
	Fn1972(m, l0, c, p, G)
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
	Fn2323(m, l1)
	a = m.M
	s = 0
	goto f
D:
	d = Fn2579(m, 16)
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
	Fn2323(m, l1)
	a = m.M
j:
	al = Fn4493(m)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = d
	goto C
}
func Fn2141(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = *(*int32)(unsafe.Add(a, _consts[2]))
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
	f = b<<4 + 19674560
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
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if h == Q {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = S + -1
	Fn2386(m, h)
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
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto n
	}
	U = Fn4493(m)
	a = m.M
	f = 0
	goto a
l:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		T = Fn4493(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < u {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = u + 1
o:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	i = e
	goto m
n:
	x = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = y + 1
p:
	Fn2386(m, d)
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
func Fn2178(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, d, i, b, e, j, k, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	if h&1 != 0 {
		d = 16978325
	} else {
		d = 16978310
	}
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = b + 12
	Fn3245(m, e)
	a = m.M
	j = Fn3325(m, e, d, c)
	a = m.M
	if -1 < j {
		k = Fn3264(m, b+12)
		a = m.M
		f = k
	} else {
		Fn3249(m, b+12)
		a = m.M
		f = 0
	}
	m.G0 = b + 48
	m.G0 = c + 16
	return f
}
func Fn2221(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, g, 16795957)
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
func Fn2224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, u, v, b, w, f, g, x, y, d, z, k, h, l int32
	var n, c, A, o, p, i, j, q, e int32
	_, _ = z, A
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if r&1 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if t&1 == 0 {
		goto c
	}
b:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, v, 16795957)
	a = m.M
	return u
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if 1029 < uint32(b+5) {
		goto d
	}
	e = b<<4 + 19674560
a:
	return e
d:
	if 2147483646 < uint32(b+1073741823) {
		goto e
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == w {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = y + -1
	Fn2386(m, g)
	a = m.M
	h = g
g:
	l = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ l - l
	n = 8
	*(*int32)(unsafe.Add(a, uint32(h+n))) = int32(uint32(b)>>30)&2 | n
	e = h
	goto a
e:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	A = Fn4493(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		z = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = k + 1
i:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	o = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = p + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ o - o
k:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	q = int32(uint32(j) >> 30)
	if q != 0 {
		i = i + 4
		j = q
		goto k
	}
	e = c
	goto a
}
func Fn2225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, g, 16795957)
	a = m.M
	return f
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if h != 0 {
		goto c
	}
	b = 19571624
d:
	return b
c:
	b = 19571608
	goto d
}
func Fn2226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, u, v, b, w, f, g, x, y, d, z, k, h, l int32
	var n, c, A, o, p, i, j, q, e int32
	_, _ = z, A
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if r&1 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if t&1 == 0 {
		goto c
	}
b:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, v, 16795957)
	a = m.M
	return u
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if 1029 < uint32(b+5) {
		goto d
	}
	e = b<<4 + 19674560
a:
	return e
d:
	if 2147483646 < uint32(b+1073741823) {
		goto e
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == w {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = y + -1
	Fn2386(m, g)
	a = m.M
	h = g
g:
	l = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ l - l
	n = 8
	*(*int32)(unsafe.Add(a, uint32(h+n))) = int32(uint32(b)>>30)&2 | n
	e = h
	goto a
e:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	A = Fn4493(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		z = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = k + 1
i:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	o = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = p + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ o - o
k:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	q = int32(uint32(j) >> 30)
	if q != 0 {
		i = i + 4
		j = q
		goto k
	}
	e = c
	goto a
}
func Fn2227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, i, j, b, c, k, l, d, n, e int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if f&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if h&1 == 0 {
		goto b
	}
a:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, j, 16795957)
	a = m.M
	return i
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	c = Fn9540(m, b)
	a = m.M
	if -1 < c {
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, l, 16876201)
	a = m.M
	e = k
d:
	return e
c:
	d = 0
	n = Fn3308(m, b, c, 1, d, d)
	a = m.M
	e = n
	goto d
}
func Fn2228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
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
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, f, 16795957)
	a = m.M
	return e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	h = Fn1784(m, g)
	a = m.M
	return h
}
func Fn2232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b&1 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if e&1 == 0 {
		goto b
	}
a:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, g, 16795957)
	a = m.M
	return f
b:
	if b&10 != 0 {
		goto c
	}
	c = 19571624
d:
	return c
c:
	c = 19571608
	goto d
}
func Fn2233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b&1 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if e&1 == 0 {
		goto b
	}
a:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, g, 16795957)
	a = m.M
	return f
b:
	if b&12 != 0 {
		goto c
	}
	c = 19571624
d:
	return c
c:
	c = 19571608
	goto d
}
func Fn2234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b&1 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if e&1 == 0 {
		goto b
	}
a:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, g, 16795957)
	a = m.M
	return f
b:
	if b&14 != 0 {
		goto c
	}
	c = 19571624
d:
	return c
c:
	c = 19571608
	goto d
}
func Fn2243(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, d, e, j, k, l, f, n, q, o, g, h, r, s, p int32
	var b, t, u, v, w, x int32
	_, _ = r, v
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19618264 {
		goto c
	}
	i = 19618264
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto d
	}
	e = c
e:
	if e != i {
		goto f
	}
	h = 1
b:
	if h == 0 {
		r = 0
		s = m.G0
		p = 16
		b = s - p
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937847
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 128
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		u = *(*int32)(unsafe.Add(a, _consts[14]))
		v = Fn4459(m, t, u, 16855515, b)
		a = m.M
		m.G0 = b + p
		return 0
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	return x
a:
	h = g
	goto b
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l < 1 {
		g = k
		goto a
	}
	f = d + 16
	n = l
g:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == i {
		goto h
	}
	o = n + -1
	if o == 0 {
		g = k
		goto a
	}
	f = f + 4
	n = o
	goto g
i:
	g = 0
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto e
	}
	goto i
h:
	h = 1
	goto b
}
func Fn2244(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, d, e, j, k, l, f, n, s, o, g, h, t, u, p int32
	var b, v, w, x, q, y, z, A, r int32
	_, _ = t, x
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19618264 {
		goto c
	}
	i = 19618264
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto d
	}
	e = c
e:
	if e != i {
		goto f
	}
	h = 1
b:
	if h == 0 {
		t = 0
		u = m.G0
		p = 16
		b = u - p
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937847
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 138
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		w = *(*int32)(unsafe.Add(a, _consts[14]))
		x = Fn4459(m, v, w, 16855515, b)
		a = m.M
		m.G0 = b + p
		return 0
	}
c:
	q = 8
	y = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+q))))
	if z&32 != 0 {
		r = 0
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = A
g:
	return r
a:
	h = g
	goto b
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l < 1 {
		g = k
		goto a
	}
	f = d + 16
	n = l
h:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == i {
		goto i
	}
	o = n + -1
	if o == 0 {
		g = k
		goto a
	}
	f = f + 4
	n = o
	goto h
j:
	g = 0
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto e
	}
	goto j
i:
	h = 1
	goto b
}
func Fn2245(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, d, e, j, k, l, f, n, r, o, g, h, s, t, p int32
	var b, u, v, w, q, x, y int32
	_, _ = s, w
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19618264 {
		goto c
	}
	i = 19618264
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto d
	}
	e = c
e:
	if e != i {
		goto f
	}
	h = 1
b:
	if h == 0 {
		s = 0
		t = m.G0
		p = 16
		b = t - p
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937847
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 148
		u = *(*int32)(unsafe.Add(a, _consts[2]))
		v = *(*int32)(unsafe.Add(a, _consts[14]))
		w = Fn4459(m, u, v, 16855515, b)
		a = m.M
		m.G0 = b + p
		return -1
	}
c:
	q = 8
	x = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	y = *(*int32)(unsafe.Add(a, uint32(x+q)))
	return y
a:
	h = g
	goto b
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l < 1 {
		g = k
		goto a
	}
	f = d + 16
	n = l
g:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == i {
		goto h
	}
	o = n + -1
	if o == 0 {
		g = k
		goto a
	}
	f = f + 4
	n = o
	goto g
i:
	g = 0
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto e
	}
	goto i
h:
	h = 1
	goto b
}
func Fn2256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, h, c, b, e int32
	d = 8
	f = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	if g&32 != 0 {
		c = 0
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		c = h
	}
	if c != 0 {
		b = c
	} else {
		b = 19619644
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	return b
}
func Fn2258(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, d, i, j, k, e, l, o, n, f, g, p, q, r int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 19619052 {
		goto c
	}
	h = 19619052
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
func Fn2259(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	_ = e
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = 19618688
		e = 1920
		f = *(*int32)(unsafe.Add(a, _consts[57]))
		b = f + 1
		*(*int32)(unsafe.Add(a, _consts[57])) = b
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	}
	return l0
}
func Fn2265(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, u, v, j, w, c, d, b, h, k, l, g, x, n, y, z int32
	var A, o, p, q, e, r, s, t int32
	var f int64
	_ = A
	i = Fn9540(m, l0)
	a = m.M
	if -1 < i {
		goto d
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, v, 16876201)
	a = m.M
	c = u
e:
	if c == 0 {
		return 0
	}
	d = 0
	b = Fn2863(m, 19619052, d)
	a = m.M
	if b == d {
		e = d
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b+17))) = f
	*(*int64)(unsafe.Add(a, uint32(b+12))) = f
	*(*int64)(unsafe.Add(a, uint32(b+28))) = f
	*(*int64)(unsafe.Add(a, uint32(b+36))) = f
	*(*int64)(unsafe.Add(a, uint32(b+44))) = f
	h = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = h
	if h != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		e = d
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		q = d
		goto b
	}
	e = d
a:
	r = e
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	return r
d:
	j = 0
	w = Fn3308(m, l0, i, 1, j, j)
	a = m.M
	c = w
	goto e
b:
	Fn2323(m, b)
	a = m.M
	e = q
	goto a
f:
	g = 0
	x = Fn2263(m, b, h, c, g)
	a = m.M
	if x == 0 {
		n = b + 8
		y = *(*int32)(unsafe.Add(a, uint32(n)))
		Fn1940(m, y)
		a = m.M
		Fn2390(m, b)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(n)))
		A = Fn2072(m, 2, z)
		a = m.M
		Fn4583(m, b)
		a = m.M
		r = b
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	q = g
	goto b
}
func Fn2270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, f, k, x, y, i, z, A, B, d, C, D, l, n, E, F int32
	var G, b, H, e, I, J, o, p, c, K, L, g, q, r, s, t int32
	var N, h, j, u, v int32
	_ = y
	w = m.G0
	f = w - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 19619052 {
		goto e
	}
	x = Fn2866(m, k, 19619052)
	a = m.M
	if x != 0 {
		goto e
	}
	y = Fn4492(m)
	a = m.M
	b = 0
c:
	m.G0 = f + 16
	if b == 0 {
		return -1
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto d
	}
	e = l1
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if I&48 == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, J, 16974061)
	a = m.M
	j = -1
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	return j
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&32 == 0 {
		goto a
	}
	B = Fn1954(m, i, 19702160, f+12)
	a = m.M
	if B < 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&16 != 0 {
		b = d
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	E = Fn4469(m)
	a = m.M
	if E != 0 {
		b = 0
		goto c
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, G, 16899221)
	a = m.M
	b = F
	goto c
b:
	j = h
	goto f
d:
	h = 0
	goto b
j:
	o = -1
	p = 0
	c = Fn2236(m, e, l0, b, p)
	a = m.M
	if c == p {
		h = o
		goto b
	}
	Fn2390(m, c)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = Fn2354(m, l0, K, c)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if L == 0 {
		goto k
	}
	if 1073741823 < g {
		h = o
		goto b
	}
	q = -1
	r = g + q
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		h = q
		goto b
	}
	Fn2323(m, c)
	a = m.M
	j = -1
	goto f
k:
	if 1073741823 < g {
		goto h
	}
	s = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	t = e + 16
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if N != 0 {
		e = t
		goto i
	}
	goto d
	goto d
}
func Fn2272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g int32
	_ = e
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = 19618688
		e = 1920
		f = *(*int32)(unsafe.Add(a, _consts[57]))
		b = f + 1
		*(*int32)(unsafe.Add(a, _consts[57])) = b
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	}
	g = Fn2273(m, 0, l1, l2, l0)
	a = m.M
	return g
}
func Fn2277(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, d, e, j, k, l, f, n, q, o, g, h, r, s, p int32
	var b, t, u, v, w int32
	_, _ = r, v
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19619052 {
		goto c
	}
	i = 19619052
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto d
	}
	e = c
e:
	if e != i {
		goto f
	}
	h = 1
b:
	if h == 0 {
		r = 0
		s = m.G0
		p = 16
		b = s - p
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937706
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 833
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		u = *(*int32)(unsafe.Add(a, _consts[14]))
		v = Fn4459(m, t, u, 16855515, b)
		a = m.M
		m.G0 = b + p
		return 0
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	return w
a:
	h = g
	goto b
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l < 1 {
		g = k
		goto a
	}
	f = d + 16
	n = l
g:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == i {
		goto h
	}
	o = n + -1
	if o == 0 {
		g = k
		goto a
	}
	f = f + 4
	n = o
	goto g
i:
	g = 0
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto e
	}
	goto i
h:
	h = 1
	goto b
}
func Fn2281(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, d, f, l, n, e, o, p, q, c, r, s, g, h, t, u int32
	var v, b, i, j, w int32
	_ = n
	k = m.G0
	d = k - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19619052 {
		goto c
	}
	l = Fn2866(m, f, 19619052)
	a = m.M
	if l != 0 {
		goto c
	}
	n = Fn4492(m)
	a = m.M
	b = 0
b:
	m.G0 = d + 16
	if b == 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto d
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	w = Fn3380(m, b, 0)
	a = m.M
	return w
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&32 == 0 {
		goto a
	}
	q = Fn1954(m, e, 19702160, d+12)
	a = m.M
	if q < 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if s&16 != 0 {
		b = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	t = Fn4469(m)
	a = m.M
	if t != 0 {
		b = 0
		goto b
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, v, 16899221)
	a = m.M
	b = u
	goto b
}
func Fn2283(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, e, o, p, f, g, h, c, q, r, i, j, s, t, b int32
	var u, k, l int32
	_ = p
	n = m.G0
	d = n - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19619052 {
		goto c
	}
	o = Fn2866(m, e, 19619052)
	a = m.M
	if o != 0 {
		goto c
	}
	p = Fn4492(m)
	a = m.M
	b = 0
b:
	m.G0 = d + 16
	if b == 0 {
		return 0
	}
	u = Fn3380(m, b, 0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	return u
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 0 {
		goto a
	}
	g = 0
	h = Fn1954(m, f, 19700280, d+12)
	a = m.M
	if h < g {
		b = g
		goto b
	}
	if h == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&16 != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, t, 16877114)
	a = m.M
	b = s
	goto b
e:
	if c != 19619644 {
		b = c
		goto b
	}
	goto a
	goto a
}
func Fn2285(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, d, e, j, k, l, f, n, s, o, g, h, t, u, v int32
	var b, p, q, w, x, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19619052 {
		goto c
	}
	i = 19619052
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
d:
	if h != 0 {
		goto c
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	b = Fn3310(m, 16861263)
	a = m.M
	if b == t {
		goto a
	}
	Fn4458(m, v, u, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return 0
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if w != 1 {
		r = 0
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	r = x
h:
	return r
b:
	h = g
	goto d
e:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l < 1 {
		g = k
		goto b
	}
	f = d + 16
	n = l
i:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == i {
		goto j
	}
	o = n + -1
	if o == 0 {
		g = k
		goto b
	}
	f = f + 4
	n = o
	goto i
k:
	g = 0
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto f
	}
	goto k
j:
	h = 1
	goto d
}
func Fn2311(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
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
	return 0
}
func Fn2346(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h int32
	_ = h
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn4454(m, g, 17025215, b)
	a = m.M
	m.G0 = b + c
	return -1
}
func Fn2363(m *base.Module, l0 int32) int32 {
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
func Fn2366(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, b, f, g, h, i int32
	_ = i
	d = 0
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn4454(m, h, 16903733, b)
	a = m.M
	m.G0 = b + c
	return d
}
func Fn2378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d != 0 {
		goto b
	}
	c = 19619644
	if l2 == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if e == 0 {
		b = c
		goto a
	}
b:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, g, 16803250)
	a = m.M
	b = f
a:
	return b
}
func Fn2381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d != 0 {
		goto b
	}
	c = 19620436
	if l2 == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if e == 0 {
		b = c
		goto a
	}
b:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, g, 16803278)
	a = m.M
	b = f
a:
	return b
}
func Fn2403(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, i, j, k, d, b, e, f, l, g, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if -1 < h {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if i&2 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	d = k + -1
	b = j + d*28
	e = b + 91548
	if 10 < uint32(d) {
		goto b
	}
	f = b + 97240
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if l == l0 {
		goto d
	}
	g = f
e:
	return g + 24
a:
	n = *(*int32)(unsafe.Add(a, uint32(c+104)))
	return l0 + n
b:
	f = e
	goto c
d:
	g = e
	goto e
}
func Fn2413(m *base.Module) {
	a := m.M
	var b int32
	_ = b
	b = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = 19674576
	*(*int32)(unsafe.Add(a, _consts[60])) = 19674560
	*(*int32)(unsafe.Add(a, _consts[61])) = 19697544
	*(*int32)(unsafe.Add(a, _consts[62])) = 19690960
	*(*int32)(unsafe.Add(a, _consts[63])) = 19731580
	return
}
func Fn2554(m *base.Module, l0 int32) int32 {
	g := m.M
	var b, a, h, f, c, d, e int32
	b = 0
	a = b
	for {
		h = *(*int32)(unsafe.Add(g, uint32(l0+a)))
		if h != 0 {
			a = a + 4
			continue
		}
		break
		break
	}
	f = (a + 0) >> 2
	if 536870910 < uint32(f) {
		e = b
	} else {
		c = f<<2 + 4
		d = Fn9578(m, c)
		g = m.M
		if d == 0 {
			e = b
		} else {
			if c == 0 {
			} else {
				base.MemoryCopy(m, d, l0, c)
			}
			e = d
		}
	}
	return e
}
func Fn2576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	if l1 == 0 {
		goto a
	}
	c = base.I32_div_u_s(int32(2147483647), l1)
	if uint32(c) < uint32(l0) {
		b = 0
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[64]))
	e = *(*int32)(unsafe.Add(a, _consts[65]))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, l1)
	a = m.M
	b = f
b:
	return b
}
func Fn2580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	if l1 == 0 {
		goto a
	}
	c = base.I32_div_u_s(int32(2147483647), l1)
	if uint32(c) < uint32(l0) {
		b = 0
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[66]))
	e = *(*int32)(unsafe.Add(a, _consts[67]))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, l1)
	a = m.M
	b = f
b:
	return b
}
func Fn2584(m *base.Module, l0 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[64]))
	F = *(*int32)(unsafe.Add(a, _consts[68]))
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
func Fn2585(m *base.Module, l0 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[66]))
	F = *(*int32)(unsafe.Add(a, _consts[69]))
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
func Fn2590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	if l1 == 0 {
		goto a
	}
	c = base.I32_div_u_s(int32(2147483647), l1)
	if uint32(c) < uint32(l0) {
		b = 0
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, _consts[70]))
	e = *(*int32)(unsafe.Add(a, _consts[71]))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, l1)
	a = m.M
	b = f
b:
	return b
}
func Fn2609(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, i, f, g, j, k, l, h, n, o, p, q, r int32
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
		l = *(*int32)(unsafe.Add(a, _consts[7]))
		h = l + 3824
		n = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = n + -1
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o & 1
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if p == 0 {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	Fn519(m, l0+8)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(q+160)))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn2625(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[7]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	if 5 < uint32(c) {
		Fn2592(m, l0)
		a = m.M
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l0
	return
}
func Fn2626(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, f, e, g int32
	b = l0 + 16
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1 <= c {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
		d = l0 + 8
		f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = f + e
		g = Fn1784(m, e)
		a = m.M
		return g
	}
	return 0
}
func Fn2631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, i, j, Q, R, g, S, r, k, s, t, f, T, u, v, l int32
	var n, w, b, o, U, V, x, y, c, z, W, X, A, p, B, C int32
	var D, E, Y, Z, F, aa, ab, h, ac, q, G, H, d, I, J, K int32
	var e, L, N, O int32
	_, _ = S, T
	if 1029 < uint32(l1+5) {
		goto g
	}
	b = l1<<4 + 19674560
b:
	if b == 0 {
		return 0
	}
	o = 0
	U = Fn2344(m, b, 19674560, o)
	a = m.M
	switch U + 1 {
	case 0:
		e = o
		goto a
	default:
	case 2:
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		c = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 1
	c = b
d:
	z = Fn2344(m, c, 19674560, 0)
	a = m.M
	if z != 0 {
		A = z
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	X = Fn2344(m, c, W, 5)
	a = m.M
	A = X
i:
	switch A + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if F != 19674576 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = Fn547(m, aa, c)
	a = m.M
	d = ab
c:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		e = d
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		e = d
		goto a
	}
	K = d
m:
	Fn2323(m, c)
	a = m.M
	e = K
a:
	L = e
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	return L
g:
	if 2147483646 < uint32(l1+1073741823) {
		goto o
	}
	P = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	if j == P {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))) = R + -1
	Fn2386(m, j)
	a = m.M
	k = j
q:
	s = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = l1 ^ s - s
	t = 8
	*(*int32)(unsafe.Add(a, uint32(k+t))) = int32(uint32(l1)>>30)&2 | t
	b = k
	goto b
o:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto r
	}
	T = Fn4493(m)
	a = m.M
	b = 0
	goto b
p:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		S = Fn4493(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < r {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = r + 1
s:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	k = g
	goto q
r:
	u = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = v + 1
t:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(l1)>>30)&2 | 16
	l = f + 12
	n = l1 ^ u - u
u:
	*(*int32)(unsafe.Add(a, uint32(l))) = n & 1073741823
	w = int32(uint32(n) >> 30)
	if w != 0 {
		l = l + 4
		n = w
		goto u
	}
	b = f
	goto b
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = Fn547(m, V, b)
	a = m.M
	if x != 0 {
		c = x
		goto d
	}
	e = o
	goto a
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, Z, 16906221)
	a = m.M
	L = Y
	goto n
j:
	p = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		e = p
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		K = p
		goto m
	}
	e = p
	goto a
l:
	h = Fn548(m, c, F)
	a = m.M
	if h == 0 {
		d = 0
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = Fn547(m, ac, h)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		d = q
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		d = q
		goto c
	}
	Fn2323(m, h)
	a = m.M
	d = q
	goto c
}
func Fn2638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, g, c, h, j, b, d, k, l, n, e int32
	var o, p int64
	f = 0
	i = m.G0
	g = 16
	c = i - g
	m.G0 = c
	o = *(*int64)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int64)(unsafe.Add(a, uint32(l0+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	h = 17019391
	j = m.G0
	b = j - g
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
			k = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
			if d != 1 {
				n = Fn5128(m, b+8, b+4, 0, d)
				a = m.M
				e = n
			} else {
				l = Fn5127(m, b+8, b+4)
				a = m.M
				e = l
			}
		} else {
			e = 19619644
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn2649(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if b == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f < 1073741824 {
		h = f
		d = b
		goto a
	}
	e = b
b:
	return e
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	e = d
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		e = c
		goto b
	}
	h = g
	d = c
	goto a
}
func Fn2688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, g, h, r, s, t, i, u, J, v, j, k, K, L, w int32
	var e, N, O, P, Q, c, R, x, y, d, S, z, T, A, l, B int32
	var C, D, E, n, F, o, G, U, p, H, I, b int32
	_, _, _ = K, P, T
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19634640 {
		goto e
	}
	q = 19634640
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto f
	}
	h = f
g:
	if h != q {
		goto h
	}
	k = 1
c:
	if k == 0 {
		K = 0
		L = m.G0
		w = 16
		e = L - w
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e))) = 16937459
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 3086
		N = *(*int32)(unsafe.Add(a, _consts[2]))
		O = *(*int32)(unsafe.Add(a, _consts[14]))
		P = Fn4459(m, N, O, 16855515, e)
		a = m.M
		m.G0 = e + w
		return -1
	}
e:
	Q = m.G0
	c = Q - 16
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if R != 19646544 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if x != -1 {
		C = x
		goto d
	}
i:
	y = Fn2347(m, l1)
	a = m.M
	if y != -1 {
		C = y
		goto d
	}
	d = Fn4477(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if S == z {
		goto j
	}
	Fn4456(m, d)
	a = m.M
	b = -1
a:
	m.G0 = c + 16
	return b
b:
	k = j
	goto c
f:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if t < 1 {
		j = s
		goto b
	}
	i = g + 16
	u = t
k:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if J == q {
		goto l
	}
	v = u + -1
	if v == 0 {
		j = s
		goto b
	}
	i = i + 4
	u = v
	goto k
m:
	j = 0
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if r != 0 {
		h = r
		goto g
	}
	goto m
l:
	k = 1
	goto c
d:
	D = 0
	E = Fn2663(m, l0, l1, C, c+12)
	a = m.M
	if D <= E {
		goto n
	}
	b = -1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	T = Fn4454(m, z, 17017394, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		b = -1
		goto a
	}
	l = -1
	B = A + l
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		b = l
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = l
	goto a
n:
	if E == 0 {
		b = D
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = -1
	*(*int32)(unsafe.Add(a, uint32(n+4))) = F
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 19635428
	G = l0 + 12
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = U + F
	p = 1
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	if I != 0 {
		b = p
		goto a
	}
	Fn2323(m, o)
	a = m.M
	b = p
	goto a
}
func Fn2696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, e, f, l, n, o, g, p, u, q, h, i, v, w, r int32
	var b, x, y, z, j, A, s, B, C, D, t, E, F, G, c int32
	_, _ = v, z
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19634640 {
		goto e
	}
	k = 19634640
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto f
	}
	f = d
g:
	if f != k {
		goto h
	}
	i = 1
d:
	if i == 0 {
		v = 0
		w = m.G0
		r = 16
		b = w - r
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937459
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3172
		x = *(*int32)(unsafe.Add(a, _consts[2]))
		y = *(*int32)(unsafe.Add(a, _consts[14]))
		z = Fn4459(m, x, y, 16855515, b)
		a = m.M
		m.G0 = b + r
		return -1
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19634640 {
		goto b
	}
	if j == 19635216 {
		goto b
	}
	A = Fn2866(m, j, 19634640)
	a = m.M
	if A != 0 {
		goto b
	}
	s = l1 + 4
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	C = Fn2866(m, B, 19635216)
	a = m.M
	if C == 0 {
		goto i
	}
b:
	if l0 != l1 {
		goto j
	}
	c = 0
a:
	return c
c:
	i = h
	goto d
f:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if o < 1 {
		h = n
		goto c
	}
	g = e + 16
	p = o
k:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == k {
		goto l
	}
	q = p + -1
	if q == 0 {
		h = n
		goto c
	}
	g = g + 4
	p = q
	goto k
m:
	h = 0
	goto c
h:
	l = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if l != 0 {
		f = l
		goto g
	}
	goto m
l:
	i = 1
	goto d
i:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 19611248 {
		goto n
	}
	E = Fn2698(m, l0, l1)
	a = m.M
	c = E
	goto a
j:
	D = Fn2697(m, l0, l1)
	a = m.M
	c = D
	goto a
n:
	if t == 19614240 {
		F = Fn2698(m, l0, l1)
		a = m.M
		c = F
		goto a
	}
	G = Fn2699(m, l0, l1)
	a = m.M
	c = G
	goto a
}
func Fn2743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d != 0 {
		goto b
	}
	c = 19635908
	if l2 == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if e == 0 {
		b = c
		goto a
	}
b:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, g, 16803183)
	a = m.M
	b = f
a:
	return b
}
func Fn2754(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, b, h, i, c, e, j, k, f int32
	var l int64
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	l = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	i = m.G0
	c = i - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	e = c + 12
	Fn3245(m, e)
	a = m.M
	j = Fn3325(m, e, 17017902, b)
	a = m.M
	if -1 < j {
		k = Fn3264(m, c+12)
		a = m.M
		f = k
	} else {
		Fn3249(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn2761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, g, c, h, j, b, d, k, l, n, e int32
	var o, p int64
	f = 0
	i = m.G0
	g = 16
	c = i - g
	m.G0 = c
	o = *(*int64)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int64)(unsafe.Add(a, uint32(l0+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	h = 17017998
	j = m.G0
	b = j - g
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
			k = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
			if d != 1 {
				n = Fn5128(m, b+8, b+4, 0, d)
				a = m.M
				e = n
			} else {
				l = Fn5127(m, b+8, b+4)
				a = m.M
				e = l
			}
		} else {
			e = 19619644
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn2773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, o, e, b, f, g, p, c, h, q, i, r, s, d int32
	var j, t int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if k&2 == 0 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	e = o + -1
	b = n + e*28
	f = b + 91548
	if 10 < uint32(e) {
		goto c
	}
	g = b + 97240
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if p == l1 {
		goto e
	}
	c = g
f:
	if c == 0 {
		i = l
		goto g
	}
	h = c + 20
h:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	i = base.B2i32(q != 0)
g:
	if i != 0 {
		goto a
	}
	r = Fn5336(m)
	a = m.M
	Fn2930(m, l0, l1, 1, base.B2i32(l0 == r))
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[74]))
	if l0 != s {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = d
	j = l1 + 120
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn2582(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+128))) = d
	*(*int32)(unsafe.Add(a, uint32(j))) = d
a:
	return
b:
	h = l1 + 180
	goto h
c:
	g = f
	goto d
e:
	c = f
	goto f
}
func Fn2779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn2784(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, d, e, f, k, c, g, l, n, h int32
	var o int64
	i = m.G0
	b = i - 16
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
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	k = m.G0
	c = k - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	g = c + 12
	Fn3245(m, g)
	a = m.M
	l = Fn3325(m, g, 17017623, b)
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
	m.G0 = b + 16
	return h
}
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn2791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, e, f, A, B, k, l, h, d, n, o, p, q int32
	var r, i, s, C, t, D, c, u, g, E, F, j, v, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if b != 0 {
		goto e
	}
	c = 19731580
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
		Fn4503(m, 16937735, 40)
		a = m.M
		c = 0
		goto a
	}
	if 20 < uint32(b) {
		goto h
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	e = z + b<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	if f == y {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = B + -1
	Fn2386(m, f)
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
	o = *(*int32)(unsafe.Add(a, _consts[7]))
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
	l = Fn4493(m)
	a = m.M
	if l != 0 {
		d = l
		goto j
	}
	goto d
b:
	k = Fn4590(m, 19637168, b)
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
func Fn2799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, w, c, d, x, y, j, k, l, f, n, o, b, z, A int32
	var B, C, p, q, r, s, g, t, D, u, E, e, v int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
d:
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	if d == w {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = y + -1
	Fn2386(m, d)
	a = m.M
	b = d
f:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+85))))
	if A&64 != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+85))))
	if C&64 == 0 {
		e = b
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	t = b + -4
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | D&3
	u = p + 3824
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	v = b
h:
	return v
a:
	v = e
	goto h
e:
	j = Fn4590(m, 19637168, 2)
	a = m.M
	if j != 0 {
		b = j
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if l != 0 {
		goto b
	}
	Fn2323(m, l0)
	a = m.M
b:
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		e = f
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if o != 0 {
		e = f
		goto a
	}
	Fn2323(m, l1)
	a = m.M
	e = f
	goto a
}
func Fn2817(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2825(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, f, 16906327)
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
func Fn2826(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d, g, h, e, f int32
	a = l0 + 16
	c = -1
b:
	d = c + 1
	g = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if d < g {
		goto c
	}
	f = 0
d:
	return f
a:
	f = e
	goto d
c:
	h = *(*int32)(unsafe.Add(b, uint32(a)))
	e = Fn2344(m, h, l1, 2)
	b = m.M
	if e == 0 {
		a = a + 4
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn2836(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, c, b, d, e, j, f, k, l int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if g&2 == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0+132)))
		return l
	}
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	i = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	c = i + -1
	b = h + c*28
	d = b + 91548
	if 10 < uint32(c) {
		e = d
	} else {
		e = b + 97240
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if j == l0 {
		f = d
	} else {
		f = e
	}
	k = *(*int32)(unsafe.Add(a, uint32(f+16)))
	return k
}
func Fn2838(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, c, b, d, e, j, f, k, l int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if g&2 == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0+180)))
		return l
	}
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	i = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	c = i + -1
	b = h + c*28
	d = b + 91548
	if 10 < uint32(c) {
		e = d
	} else {
		e = b + 97240
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if j == l0 {
		f = d
	} else {
		f = e
	}
	k = *(*int32)(unsafe.Add(a, uint32(f+20)))
	return k
}
func Fn2920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, e, d, b int32
	a = 0
	if l1 == a {
		b = a
	} else {
		if l2 == 0 {
			b = a
		} else {
			e = *(*int32)(unsafe.Add(c, uint32(l0+192)))
			d = *(*int32)(unsafe.Add(c, uint32(l1+72)))
			if e != l2 {
				b = a
			} else {
				if uint32(d) < 2 {
					b = a
				} else {
					*(*int32)(unsafe.Add(c, uint32(l0+464))) = d
					*(*int32)(unsafe.Add(c, uint32(l0+460))) = l1
					b = 1
				}
			}
		}
	}
	return b
}
func Fn2922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, E, g, F, c, o, G, p, q, h, r, H, I, s, J, t int32
	var d, K, i, j, u, v, w, e, L, x, y, z, k, A, l, f int32
	var B, C, N, O, b, P, D int32
	_ = K
	n = m.T0[l1].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if n != 0 {
		D = n
		goto b
	}
	E = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if F != 0 {
		b = 1
		goto a
	}
	c = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if o&4096 == c {
		b = c
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0+206))))
	if 999 < uint32(G) {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	q = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if q < 1 {
		t = o
		goto e
	}
	h = p + 16
	r = q
f:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = Fn2851(m, g, H)
	a = m.M
	if I == 0 {
		b = c
		goto a
	}
	s = r + -1
	if s != 0 {
		h = h + 4
		r = s
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	t = J
e:
	if t&256 == 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, _consts[77]))
	if 131070 < uint32(d) {
		b = c
		goto a
	}
	K = 5888
	i = d + 1
	j = *(*int32)(unsafe.Add(a, _consts[77]))
	if j == d {
		goto i
	}
	u = j
j:
	*(*int32)(unsafe.Add(a, _consts[77])) = u
	if j != d {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if w != 0 {
		z = w
		k = v
		A = i
		goto c
	}
	l = v
	f = i
d:
	*(*int32)(unsafe.Add(a, uint32(l0+192))) = f
	B = 1
	C = l0 + 206
	N = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	O = N + B
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(l+f&4095<<2)+uint32(_consts[78]))) = l0
	b = B
a:
	if b != 0 {
		goto k
	}
	return -1
b:
	return D
k:
	P = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	D = E
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(k+z&4095<<2)+uint32(_consts[78]))) = 0
	l = k
	f = A
	goto d
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	if e == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79]))) = e + 1
	L = 0
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if y == L {
		l = x
		f = e
		goto d
	}
	z = y
	k = x
	A = e
	goto c
i:
	u = i
	goto j
}
func Fn2925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, e, c int32
	a = Fn2926(m, l0, l1, l2)
	d = m.M
	if a == 1 {
		c = 0
		goto a
	}
	if a&1 != 0 {
		goto b
	}
	return a
a:
	return c
b:
	b = a & -2
	e = *(*int32)(unsafe.Add(d, uint32(b)))
	if 1073741823 < e {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(d, uint32(b))) = e + 1
	c = b
	goto a
}
func Fn2927(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, a, b, f, c int32
	e = 0
	a = Fn2926(m, l0, l1, e)
	d = m.M
	if a == 1 {
		c = e
		goto a
	}
	if a&1 != 0 {
		goto b
	}
	return a
a:
	return c
b:
	b = a & -2
	f = *(*int32)(unsafe.Add(d, uint32(b)))
	if 1073741823 < f {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(d, uint32(b))) = f + 1
	c = b
	goto a
}
func Fn2928(m *base.Module, l0 int32) int32 {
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
			j = Fn2917(m, l0, g, g)
			a = m.M
			c = j
		}
	}
	return c
}
func Fn2969(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19700600, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn2980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = Fn2981(m, l0, l1)
	b = m.M
	if a != 0 {
		e = Fn2982(m, 0, l0, l1, a, l2, l3)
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
	return 0
}
func Fn2991(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, o, c, f, p, q, g, r, s, h, i, d, j, t, u int32
	var k, v, w, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	if b != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b+128)))
		if e != 0 {
			o = Fn2991(m, e)
			a = m.M
			c = o
		} else {
			c = 19638760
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
		d = 19638760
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
func Fn3002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, f, g, L, N, q, c, r, s, t, u, v, j, w, O, x int32
	var P, b, Q, R, d, k, S, T, l, n, y, z, e, A, U, B int32
	var C, D, E, h, V, o, p, F, W, G, X, i, H, I, J int32
	K = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	if g == K {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38]))) = N + -1
	Fn2386(m, g)
	a = m.M
	c = g
f:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	j = c + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	w = c + -4
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | O&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = r
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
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
	Q = Fn3003(m, b, l0)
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
	if k == 19614240 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if S&536870912 != 0 {
		goto a
	}
	T = Fn2866(m, k, 19614240)
	a = m.M
	if T != 0 {
		goto a
	}
i:
	Fn4503(m, 16937485, 3817)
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
	Fn2323(m, b)
	a = m.M
c:
	return H
e:
	q = Fn4588(m, 19611248)
	a = m.M
	if q != 0 {
		c = q
		goto f
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto g
a:
	l = 0
	n = b + 8
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = Fn1692(m, y)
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
	Fn2323(m, e)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	E = Fn1692(m, D)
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
	V = Fn1938(m, b, d+12, d+8, h, h)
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
	X = Fn1938(m, b, d+12, d+8, G, G)
	a = m.M
	if X != 0 {
		o = o + 4
		goto m
	}
l:
	i = e
	goto b
}
func Fn3004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, f, s, t, u, v, l, c, w, g, h, x, y, d, z, n int32
	var i, o, b, A, p, j, k, q, e int32
	_, _ = z, A
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if r&2 == 0 {
		return 19677952
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	if f == 0 {
		return 19682112
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	u = base.I32_div_u_s(int32(2)<<(uint(t)%32), int32(3))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	if v != 0 {
		goto b
	}
	l = 12
c:
	c = int32(int64(int32(1)<<(uint(s)%32))+int64(u*l)) + 492
	if 1024 < uint32(c) {
		goto d
	}
	e = c<<4 + 19674560
a:
	return e
b:
	l = 8
	goto c
d:
	if 1073741823 < uint32(c) {
		goto e
	}
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if h == w {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = y + -1
	Fn2386(m, h)
	a = m.M
	i = h
g:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c
	o = 8
	*(*int32)(unsafe.Add(a, uint32(i+o))) = o
	e = i
	goto a
e:
	b = Fn2589(m, 20)
	a = m.M
	if b != 0 {
		goto h
	}
	A = Fn4493(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		z = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = n + 1
i:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = p + 1
j:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 16
	j = c
	k = b + 12
k:
	*(*int32)(unsafe.Add(a, uint32(k))) = j & 1073741823
	q = int32(uint32(j) >> 30)
	if q != 0 {
		j = q
		k = k + 4
		goto k
	}
	e = b
	goto a
}
func Fn3035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, u, n, v, b, w, f, g, x, y, d, z, o, h, p int32
	var q, c, A, r, s, i, j, t, e int32
	_, _ = z, A
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if 1 <= l {
		goto b
	}
	n = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(k+16)))
	b = v + n
	if 1029 < uint32(b+5) {
		goto d
	}
	e = b<<4 + 19674560
a:
	return e
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = u * l
	goto c
d:
	if 2147483646 < uint32(b+1073741823) {
		goto e
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == w {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = y + -1
	Fn2386(m, g)
	a = m.M
	h = g
g:
	p = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ p - p
	q = 8
	*(*int32)(unsafe.Add(a, uint32(h+q))) = int32(uint32(b)>>30)&2 | q
	e = h
	goto a
e:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	A = Fn4493(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		z = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = o + 1
i:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	r = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = s + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ r - r
k:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	t = int32(uint32(j) >> 30)
	if t != 0 {
		i = i + 4
		j = t
		goto k
	}
	e = c
	goto a
}
func Fn3102(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19700880, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn3103(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19701480, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn3104(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19701108, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn3105(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19701044, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn3106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19701372, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn3107(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19700980, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn3108(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19701404, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn3109(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19700912, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn3110(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19701580, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn3111(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19701344, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn3114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19700944, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn3115(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19701544, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn3118(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19701012, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn3121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2970(m, 19700676, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn3135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d != 0 {
		goto b
	}
	c = 19642484
	if l2 == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if e == 0 {
		b = c
		goto a
	}
b:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, g, 16803150)
	a = m.M
	b = f
a:
	return b
}
func Fn3170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, g, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	}
	b = Fn2800(m, l0, l1)
	a = m.M
	if b != 0 {
		g = Fn3609(m, b)
		a = m.M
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
		return g
	}
	return 0
}
func Fn3176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, d, b, e, i, j, g, h, k, l, n, o, p, c int32
	f = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	b = Fn4798(m, 16879333)
	a = m.M
	if b == f {
		c = f
		goto a
	}
	e = Fn2348(m, b, 16785631)
	a = m.M
	if e != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = f
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	g = 0
	if j == g {
		p = g
		goto b
	}
	c = g
a:
	m.G0 = d + 16
	return c
b:
	Fn2323(m, b)
	a = m.M
	c = p
	goto a
d:
	h = Fn899(m, e, d+8, 2, 0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		c = h
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		c = h
		goto a
	}
	p = h
	goto b
}
func Fn3202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, d, b, e, i, j, g, h, k, l, n, o, p, c int32
	f = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	b = Fn4798(m, 16879333)
	a = m.M
	if b == f {
		c = f
		goto a
	}
	e = Fn2348(m, b, 16785699)
	a = m.M
	if e != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = f
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	g = 0
	if j == g {
		p = g
		goto b
	}
	c = g
a:
	m.G0 = d + 16
	return c
b:
	Fn2323(m, b)
	a = m.M
	c = p
	goto a
d:
	h = Fn899(m, e, d+8, 2, 0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		c = h
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		c = h
		goto a
	}
	p = h
	goto b
}
func Fn3213(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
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
	return 0
}
func Fn3215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, f, g, e, h, i, j, b int32
	c = 19620436
	if uint32(l2+-4) < 4294967294 {
		b = c
	} else {
		d = 4
		f = *(*int32)(unsafe.Add(a, uint32(l0+d)))
		g = *(*int32)(unsafe.Add(a, uint32(l1+d)))
		if f != g {
			b = c
		} else {
			e = 8
			h = *(*int32)(unsafe.Add(a, uint32(l0+e)))
			i = *(*int32)(unsafe.Add(a, uint32(l1+e)))
			j = Fn2341(m, h, i, l2)
			a = m.M
			b = j
		}
	}
	return b
}
func Fn3222(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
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
	return 0
}
func Fn3232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn3261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, e, F, f, G, p, g, H, h, b, q, r, s, t, i, u int32
	var v, w, j, x, y, I, d, z, c, A, J, B, K, L, N, O int32
	var C, P, k, Q, R, l, S, D, T, n, o int32
	if -1 < l2 {
		c = l2
		goto e
	}
	if l1&3 == 0 {
		b = l1
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E != 0 {
		goto f
	}
	z = l1 - l1
g:
	c = z
e:
	A = l0 + 20
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	B = 0
	if c != 0 {
		goto h
	}
	n = 0
c:
	o = n
i:
	if -1 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J
j:
	return o
b:
	z = d - l1
	goto g
a:
	q = b + -5
	r = b + -4
k:
	s = 4
	t = q + s
	i = r + s
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = i
		goto k
	}
	w = t
	j = i
l:
	x = 1
	y = w + x
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if I != 0 {
		w = y
		j = j + x
		goto l
	}
	d = y
	goto b
f:
	e = l1 + 1
	if e&3 == 0 {
		b = e
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F == 0 {
		d = e
		goto b
	}
	f = l1 + 2
	if f&3 == 0 {
		b = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if G == 0 {
		d = f
		goto b
	}
	p = 3
	g = l1 + p
	if g&p == 0 {
		b = g
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H == 0 {
		d = g
		goto b
	}
	h = l1 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	b = h
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(K) < 127 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c <= L-N {
		goto n
	}
m:
	O = Fn3247(m, l0, c, 127)
	a = m.M
	if !(0 <= O) {
		o = -1
		goto i
	}
n:
	C = l1 + c
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if P != 1 {
		D = l1
		goto d
	}
	k = l0 + 20
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	l = Fn3346(m, l1, C, Q+R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + S
	if l != c {
		goto o
	}
	n = 0
	goto c
d:
	T = Fn3375(m, l0, l1, D, C, 1, B, B)
	a = m.M
	n = T
	goto c
o:
	D = l1 + l
	goto d
}
func Fn3262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, f, H, g, I, p, h, J, i, c, q, r, s, t, j, u int32
	var v, w, k, x, y, K, d, z, b, A, L, B, C, N, O, P int32
	var Q, D, R, l, S, T, n, U, E, F, V, o, e int32
	if -1 < l2 {
		b = l2
		goto g
	}
	if l1&3 == 0 {
		c = l1
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if G != 0 {
		goto h
	}
	z = l1 - l1
i:
	b = z
g:
	A = l0 + 20
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if b != 0 {
		goto j
	}
	B = 0
	if l4 == B {
		o = B
		goto c
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = C
	e = C
d:
	if -1 < e {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L
	if l4 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
e:
	return e
b:
	z = d - l1
	goto i
a:
	q = c + -5
	r = c + -4
k:
	s = 4
	t = q + s
	j = r + s
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = j
		goto k
	}
	w = t
	k = j
l:
	x = 1
	y = w + x
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if K != 0 {
		w = y
		k = k + x
		goto l
	}
	d = y
	goto b
h:
	f = l1 + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if H == 0 {
		d = f
		goto b
	}
	g = l1 + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if I == 0 {
		d = g
		goto b
	}
	p = 3
	h = l1 + p
	if h&p == 0 {
		c = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J == 0 {
		d = h
		goto b
	}
	i = l1 + 4
	if i&3 != 0 {
		d = i
		goto b
	}
	c = i
	goto a
c:
	e = o
	goto d
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(N) < 127 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b <= O-P {
		goto n
	}
m:
	Q = Fn3247(m, l0, b, 127)
	a = m.M
	if !(0 <= Q) {
		e = -1
		goto d
	}
n:
	D = l1 + b
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R != 1 {
		F = l1
		goto f
	}
	l = l0 + 20
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	n = Fn3346(m, l1, D, S+T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + U
	if n != b {
		goto o
	}
	E = 0
	if l4 == E {
		o = E
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	e = 0
	goto d
f:
	V = Fn3375(m, l0, l1, F, D, 0, l3, l4)
	a = m.M
	o = V
	goto c
o:
	F = l1 + n
	goto f
}
func Fn3265(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, n, h, o, p, i, j, k, l, q, c, d, r int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e != 0 {
		goto d
	}
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	n = Fn3290(m)
	a = m.M
	c = n
b:
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	if r != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))) = l0
	return c
d:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if o != h {
		c = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if p != e {
		goto f
	}
	l = b
g:
	q = Fn3295(m, l)
	a = m.M
	c = q
	goto b
f:
	i = Fn3296(m, b, e)
	a = m.M
	if i != 0 {
		l = i
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	c = 0
	goto b
e:
	Fn2582(m, l0)
	a = m.M
	return c
}
func Fn3270(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[82]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[83]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[84]))))
	return int32(uint32(e)>>6) & 1
}
func Fn3271(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[82]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[83]))))
		b = d
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[85]))))
	return e & 1
}
func Fn3272(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[82]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[83]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[84]))))
	return int32(uint32(e)>>9) & 1
}
func Fn3274(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b int32
	if 1114111 < uint32(l0) {
		goto a
	}
	a = 1
	d = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[82]))))
	e = int32(*(*uint16)(unsafe.Add(c, uint32(d<<8|l0&127<<(uint(a)%32))+uint32(_consts[83]))))
	if 65525 < uint32((e+-16)&65535) {
		b = a
		goto b
	}
a:
	b = 0
b:
	return b
}
func Fn3276(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[82]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[83]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[84]))))
	return int32(uint32(e)>>2) & 1
}
func Fn3277(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[82]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[83]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[84]))))
	return int32(uint32(e)>>11) & 1
}
func Fn3278(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[82]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[83]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[84]))))
	return int32(uint32(e)>>10) & 1
}
func Fn3279(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[82]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[83]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[84]))))
	return int32(uint32(e)>>3) & 1
}
func Fn3280(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[82]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[83]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[84]))))
	return int32(uint32(e)>>7) & 1
}
func Fn3287(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[82]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[83]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[84]))))
	return int32(uint32(e)>>13) & 1
}
func Fn3288(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[82]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[83]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[84]))))
	return int32(uint32(e)>>12) & 1
}
func Fn3289(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[82]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[83]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[84]))))
	return e & 1
}
func Fn3301(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b != 19646544 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != -1 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if e&3 == 0 {
		return 0
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, f, 16927319)
	a = m.M
	return -1
}
func Fn3331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	c = l0 + 20
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	d = Fn3325(m, l0, l1, l2)
	a = m.M
	if -1 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = f
	}
	m.G0 = b + 16
	return d
}
func Fn3352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, p, q, r, b, g, h, d, c, e, i, j, k, s, f int32
	var l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if o&16 != 0 {
		goto c
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	b = Fn3310(m, 16861263)
	a = m.M
	if b == p {
		goto a
	}
	Fn4458(m, r, q, b)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	l = 0
d:
	return l
c:
	if l1 != 0 {
		goto e
	}
	d = 16980459
f:
	c = Fn4105(m, d)
	a = m.M
	if c != 0 {
		goto g
	}
	f = 0
h:
	if f != 0 {
		l = f
		goto d
	}
	goto a
e:
	d = l1
	goto f
g:
	e = *(*int32)(unsafe.Add(a, uint32(c+16)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
i:
	s = Fn4117(m, l0, e, d, l2)
	a = m.M
	f = s
	goto h
}
func Fn3458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if l1 == 19619644 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x != 19610276 {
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
	if l2 == 19619644 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if C != 19610276 {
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
	ah = Fn2750(m, v, q, r, H)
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
	ai = Fn3457(m, l0)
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
	h = Fn507(m, l1, 0)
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
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, w, ab, 16920040)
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
	j = Fn507(m, l2, 0)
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
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, B, ag, 16920040)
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
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ak, 16906276)
	a = m.M
	e = aj
	goto a
s:
	I = 19697544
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
	O = N*24 + 19724404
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
	ao = Fn3316(m, T, U+T*b, g)
	a = m.M
	p = ao
	goto c
u:
	al = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	J = al
	goto v
w:
	d = Fn3297(m, g, 127)
	a = m.M
	if d != 0 {
		goto A
	}
	e = 0
	goto a
x:
	O = N<<5 + 19723380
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
func Fn3490(m *base.Module, l0 int32) int32 {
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
		E = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4467(m, E, 16876201)
		a = m.M
		return D
	}
	g = 0
	w = Fn3308(m, l0, k, 1, g, g)
	a = m.M
	if w == g {
		x = g
		goto e
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = Fn3312(m, G, w, F)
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
func Fn3506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, f, Y, c, n, b, Z, C, o, d, g, h, i, p, aE, D int32
	var aa, E, ab, j, aF, r, F, ac, q, s, t, G, H, k, aG, aH int32
	var ad, ae, u, aI, aJ, af, I, aK, v, ag, ah, ai, J, K, L, aj int32
	var w, aL, ak, l, al, x, N, O, am, y, aM, aN, an, ao, ap, aq int32
	var P, Q, ar, aO, aP, as, at, R, S, aQ, au, T, U, av, z, aR int32
	var aw, A, ax, ay, V, W, az, aS, aT, aA, aB, aC, e, B, X int32
	aD = m.G0
	f = aD - 96
	m.G0 = f
	Y = f + 8
	Fn3509(m, l2, l3, Y)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f+12)))
	n = *(*int32)(unsafe.Add(a, uint32(f+24)))
	b = *(*int32)(unsafe.Add(a, uint32(f+16)))
	Z = n + b
	if c < Z {
		goto k
	}
	C = Z
l:
	o = f + 32
	d = l0 + l1
	g = -1
	h = l0 + c + g
	i = *(*int32)(unsafe.Add(a, uint32(f+20)))
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	aE = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if aE == 0 {
		goto m
	}
	if uint32(d) <= uint32(h) {
		e = g
		goto a
	}
	D = c - i
	if D < b {
		goto n
	}
	aa = D
o:
	E = 1
	ab = aa - b + E
	j = h
c:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(o+aF&63))))
	F = j + r
	if r != 0 {
		goto p
	}
	ac = 5
q:
	switch ac {
	case 0:
		j = F
		goto c
	default:
		e = g
	case 5:
		goto r
	}
a:
	X = e
d:
	m.G0 = f + 96
	return X
k:
	C = c
	goto l
e:
	X = s + (0 - c) + 1 - l0
	goto d
b:
	X = B - l0
	goto d
m:
	if uint32(d) <= uint32(h) {
		e = g
		goto a
	}
	if i < n {
		goto s
	}
	K = i
t:
	L = 0 - c
	if c <= b {
		goto u
	}
	aj = -1
	w = h
f:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o+aL&63))))
	l = w + ak
	if ak != 0 {
		goto v
	}
	al = 17
w:
	switch al {
	case 0:
		w = l
		goto f
	default:
		e = aj
		goto a
	case 17:
		goto x
	}
n:
	aa = b
	goto o
r:
	q = 0
	s = F
	t = j + (E - c) + r
	G = j + (E - b) + r
y:
	if q < b {
		goto z
	}
	H = q
A:
	if c <= H {
		goto g
	}
	k = H
B:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p+k))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t+k))))
	if aG != aH {
		goto C
	}
	ad = k + 1
	if c == ad {
		goto g
	}
	k = ad
	goto B
p:
	ac = base.B2i32(uint32(d) <= uint32(F))
	goto q
h:
	if uint32(J) < uint32(d) {
		j = J
		goto c
	}
	e = g
	goto a
D:
	J = ai
	goto h
g:
	if b <= q {
		goto e
	}
	u = q
E:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p+u))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	if aI != aJ {
		goto F
	}
	af = u + 1
	if b == af {
		goto e
	}
	u = af
	goto E
z:
	H = b
	goto A
C:
	if k < C {
		goto G
	}
	ae = G + k
H:
	J = ae
	goto h
G:
	ae = s + n
	goto H
F:
	I = s + i
	if uint32(d) <= uint32(I) {
		e = g
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o+aK&63))))
	if v < ab {
		goto I
	}
	ag = v
J:
	if v != 0 {
		goto K
	}
	ah = 0
L:
	ai = I + ah
	if v == 0 {
		q = D
		s = ai
		t = t + i
		G = G + i
		goto y
	}
	goto D
I:
	ag = ab
	goto J
K:
	ah = ag
	goto L
s:
	K = n
	goto t
u:
	if 0 < b {
		goto M
	}
	S = h
N:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o+aQ&63))))
	T = S + au
	if au != 0 {
		goto O
	}
	U = 17
P:
	if U == 0 {
		S = T
		goto N
	}
	if U != 17 {
		e = g
		goto a
	}
	B = T + L + 1
	goto b
x:
	x = l + L + 1
	N = x
	O = p
	am = c
	y = 0
Q:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(O+b))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(N+b))))
	if aM == aN {
		goto R
	}
	if b-y < C {
		goto S
	}
	an = l - y + 1
T:
	R = an
U:
	if uint32(R) < uint32(d) {
		w = R
		goto f
	}
	e = aj
	goto a
v:
	al = base.B2i32(uint32(d) <= uint32(l))
	goto w
V:
	if b < 1 {
		B = x
		goto b
	}
	P = x
	Q = p
	ar = b
W:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aO != aP {
		goto X
	}
	as = 1
	at = ar + -1
	if at == 0 {
		B = x
		goto b
	}
	P = P + as
	Q = Q + as
	ar = at
	goto W
R:
	ao = 1
	ap = -1
	aq = am + ap
	if b != aq {
		N = N + ao
		O = O + ao
		am = aq
		y = y + ap
		goto Q
	}
	goto V
S:
	an = l + n
	goto T
X:
	R = l + K
	goto U
M:
	av = -1
	z = h
i:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o+aR&63))))
	A = z + aw
	if aw != 0 {
		goto Y
	}
	ax = 17
Z:
	switch ax {
	case 0:
		z = A
		goto i
	default:
		e = av
		goto a
	case 17:
		goto aa
	}
O:
	U = base.B2i32(uint32(d) <= uint32(T))
	goto P
j:
	e = av
	goto a
aa:
	ay = A + L + 1
	V = ay
	W = p
	az = b
ab:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aS != aT {
		goto ac
	}
	aA = 1
	aB = az + -1
	if aB == 0 {
		B = ay
		goto b
	}
	V = V + aA
	W = W + aA
	az = aB
	goto ab
Y:
	ax = base.B2i32(uint32(d) <= uint32(A))
	goto Z
ac:
	aC = A + K
	if uint32(aC) < uint32(d) {
		z = aC
		goto i
	}
	goto j
	goto j
}
func Fn3511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, f, ad, c, k, b, ae, A, l, af, d, h, p, n, aR, B int32
	var ag, o, ah, C, ai, D, i, aS, aj, E, F, ak, q, r, G, g int32
	var aT, s, al, H, I, J, K, aU, aV, L, am, an, ao, ap, t, aW int32
	var aX, aq, N, aY, u, ar, as, at, O, au, P, Q, av, aw, ax, v int32
	var aZ, ay, j, az, aA, R, S, w, T, a0, a1, aB, aC, aD, U, V int32
	var aE, a2, a3, aF, aG, W, X, a4, aH, Y, Z, aI, x, a5, aJ, y int32
	var aK, aL, aa, ab, aM, a6, a7, aN, aO, aP, e, z, ac int32
	_ = aT
	aQ = m.G0
	f = aQ - 96
	m.G0 = f
	ad = f + 8
	Fn3514(m, l2, l3, ad)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f+12)))
	k = *(*int32)(unsafe.Add(a, uint32(f+24)))
	b = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ae = k + b
	if c < ae {
		goto k
	}
	A = ae
l:
	l = f + 32
	af = 1
	d = l0 + l1<<(uint(af)%32)
	h = l0 + c<<(uint(af)%32) + -2
	p = *(*int32)(unsafe.Add(a, uint32(f+20)))
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	aR = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if aR == 0 {
		goto m
	}
	if uint32(d) <= uint32(h) {
		e = -1
		goto a
	}
	B = c - p
	if B < b {
		goto n
	}
	ag = B
o:
	o = 1
	ah = ag - b + o
	C = p << (uint(o) % 32)
	ai = 2
	D = -1
	i = h
c:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l+aS&63))))
	E = aj << 1
	F = i + E
	if aj != 0 {
		goto p
	}
	ak = 5
q:
	switch ak {
	case 0:
		i = F
		goto c
	default:
		e = D
	case 5:
		goto r
	}
a:
	ac = e
d:
	m.G0 = f + 96
	return ac
k:
	A = c
	goto l
b:
	ac = (z - l0) >> 1
	goto d
m:
	au = -1
	if uint32(d) <= uint32(h) {
		e = au
		goto a
	}
	if p < k {
		goto s
	}
	P = p
t:
	Q = 0 - c
	if c <= b {
		goto u
	}
	av = 1
	aw = b << (uint(av) % 32)
	ax = -1
	v = h
e:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l+aZ&63))))
	j = v + ay<<1
	if ay != 0 {
		goto v
	}
	az = 17
w:
	switch az {
	case 0:
		v = j
		goto e
	default:
		e = ax
		goto a
	case 17:
		goto x
	}
n:
	ag = b
	goto o
r:
	q = F
	r = i + (ai - c<<(uint(o)%32)) + E
	G = i + (ai - b<<(uint(o)%32)) + E
	g = 0
y:
	aT = base.B2i32(g < b)
	if g < b {
		goto z
	}
	s = g
A:
	if c <= s {
		goto f
	}
	al = s << 1
	H = r
	I = n
	J = s
	K = G
B:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(I+al))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(H+al))))
	if aU != aV {
		goto C
	}
	L = 2
	am = J + 1
	if c == am {
		goto f
	}
	H = H + L
	I = I + L
	J = am
	K = K + L
	goto B
p:
	ak = base.B2i32(uint32(d) <= uint32(F))
	goto q
g:
	if uint32(O) < uint32(d) {
		i = O
		goto c
	}
	e = D
	goto a
D:
	ac = (q + (0-c)<<(uint(o)%32) + 2 - l0) >> 1
	goto d
f:
	if b <= g {
		goto h
	}
	ap = b - g
	t = g << 1
E:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(n+t))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(r+t))))
	if aW != aX {
		goto F
	}
	aq = ap + -1
	if aq == 0 {
		goto h
	}
	ap = aq
	t = t + 2
	goto E
z:
	s = b
	goto A
C:
	if g < b {
		goto G
	}
	an = g
H:
	if J < A {
		goto I
	}
	ao = K + an<<1
J:
	O = ao
	goto g
G:
	an = b
	goto H
I:
	ao = q + k<<1
	goto J
h:
	goto D
F:
	N = q + C
	if uint32(d) <= uint32(N) {
		e = D
		goto a
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l+aY&63))))
	if u < ah {
		goto K
	}
	ar = u
L:
	if u != 0 {
		goto M
	}
	as = 0
N:
	at = N + as<<1
	if u == 0 {
		q = at
		r = r + C
		G = G + C
		g = B
		goto y
	}
	O = at
	goto g
K:
	ar = ah
	goto L
M:
	as = ar
	goto N
s:
	P = k
	goto t
u:
	if 0 < b {
		goto O
	}
	X = h
P:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l+a4&63))))
	Y = X + aH<<1
	if aH != 0 {
		goto Q
	}
	Z = 17
R:
	if Z == 0 {
		X = Y
		goto P
	}
	if Z != 17 {
		e = au
		goto a
	}
	z = Y + Q<<1 + 2
	goto b
x:
	aA = 2
	R = j + Q<<1 + aA
	S = n + aw
	w = j + aA
	T = b
S:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(w+(aw-c<<(uint(av)%32))))))
	if a0 == a1 {
		goto T
	}
	if T < A {
		goto U
	}
	aB = w
V:
	W = aB
W:
	if uint32(W) < uint32(d) {
		v = W
		goto e
	}
	e = ax
	goto a
v:
	az = base.B2i32(uint32(d) <= uint32(j))
	goto w
X:
	if b < 1 {
		z = R
		goto b
	}
	U = R
	V = n
	aE = b
Y:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if a2 != a3 {
		goto Z
	}
	aF = 2
	aG = aE + -1
	if aG == 0 {
		z = R
		goto b
	}
	U = U + aF
	V = V + aF
	aE = aG
	goto Y
T:
	aC = 2
	aD = T + 1
	if c != aD {
		S = S + aC
		w = w + aC
		T = aD
		goto S
	}
	goto X
U:
	aB = j + k<<1
	goto V
Z:
	W = j + P<<1
	goto W
O:
	aI = -1
	x = h
i:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+a5&63))))
	y = x + aJ<<1
	if aJ != 0 {
		goto aa
	}
	aK = 17
ab:
	switch aK {
	case 0:
		x = y
		goto i
	default:
		e = aI
		goto a
	case 17:
		goto ac
	}
Q:
	Z = base.B2i32(uint32(d) <= uint32(Y))
	goto R
j:
	e = aI
	goto a
ac:
	aL = y + Q<<1 + 2
	aa = aL
	ab = n
	aM = b
ad:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if a6 != a7 {
		goto ae
	}
	aN = 2
	aO = aM + -1
	if aO == 0 {
		z = aL
		goto b
	}
	aa = aa + aN
	ab = ab + aN
	aM = aO
	goto ad
aa:
	aK = base.B2i32(uint32(d) <= uint32(y))
	goto ab
ae:
	aP = y + P<<1
	if uint32(aP) < uint32(d) {
		x = aP
		goto i
	}
	goto j
	goto j
}
func Fn3516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, f, ad, c, k, b, ae, A, l, af, d, h, o, n, aR, B int32
	var ag, ah, p, C, ai, D, i, aS, aj, E, F, ak, q, r, G, g int32
	var aT, s, al, H, I, J, K, aU, aV, L, am, an, ao, ap, t, aW int32
	var aX, aq, N, aY, u, ar, as, at, O, au, P, Q, av, aw, ax, v int32
	var aZ, ay, j, az, aA, R, S, w, T, a0, a1, aB, aC, aD, U, V int32
	var aE, a2, a3, aF, aG, W, X, a4, aH, Y, Z, aI, x, a5, aJ, y int32
	var aK, aL, aa, ab, aM, a6, a7, aN, aO, aP, e, z, ac int32
	_ = aT
	aQ = m.G0
	f = aQ - 96
	m.G0 = f
	ad = f + 8
	Fn3519(m, l2, l3, ad)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f+12)))
	k = *(*int32)(unsafe.Add(a, uint32(f+24)))
	b = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ae = k + b
	if c < ae {
		goto k
	}
	A = ae
l:
	l = f + 32
	af = 2
	d = l0 + l1<<(uint(af)%32)
	h = l0 + c<<(uint(af)%32) + -4
	o = *(*int32)(unsafe.Add(a, uint32(f+20)))
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	aR = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if aR == 0 {
		goto m
	}
	if uint32(d) <= uint32(h) {
		e = -1
		goto a
	}
	B = c - o
	if B < b {
		goto n
	}
	ag = B
o:
	ah = ag - b + 1
	p = 2
	C = o << (uint(p) % 32)
	ai = 4
	D = -1
	i = h
c:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l+aS&63))))
	E = aj << 2
	F = i + E
	if aj != 0 {
		goto p
	}
	ak = 5
q:
	switch ak {
	case 0:
		i = F
		goto c
	default:
		e = D
	case 5:
		goto r
	}
a:
	ac = e
d:
	m.G0 = f + 96
	return ac
k:
	A = c
	goto l
b:
	ac = (z - l0) >> 2
	goto d
m:
	au = -1
	if uint32(d) <= uint32(h) {
		e = au
		goto a
	}
	if o < k {
		goto s
	}
	P = o
t:
	Q = 0 - c
	if c <= b {
		goto u
	}
	av = 2
	aw = b << (uint(av) % 32)
	ax = -1
	v = h
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l+aZ&63))))
	j = v + ay<<2
	if ay != 0 {
		goto v
	}
	az = 17
w:
	switch az {
	case 0:
		v = j
		goto e
	default:
		e = ax
		goto a
	case 17:
		goto x
	}
n:
	ag = b
	goto o
r:
	q = F
	r = i + (ai - c<<(uint(p)%32)) + E
	G = i + (ai - b<<(uint(p)%32)) + E
	g = 0
y:
	aT = base.B2i32(g < b)
	if g < b {
		goto z
	}
	s = g
A:
	if c <= s {
		goto f
	}
	al = s << 2
	H = r
	I = n
	J = s
	K = G
B:
	aU = *(*int32)(unsafe.Add(a, uint32(I+al)))
	aV = *(*int32)(unsafe.Add(a, uint32(H+al)))
	if aU != aV {
		goto C
	}
	L = 4
	am = J + 1
	if c == am {
		goto f
	}
	H = H + L
	I = I + L
	J = am
	K = K + L
	goto B
p:
	ak = base.B2i32(uint32(d) <= uint32(F))
	goto q
g:
	if uint32(O) < uint32(d) {
		i = O
		goto c
	}
	e = D
	goto a
D:
	ac = (q + (0-c)<<(uint(p)%32) + 4 - l0) >> 2
	goto d
f:
	if b <= g {
		goto h
	}
	ap = b - g
	t = g << 2
E:
	aW = *(*int32)(unsafe.Add(a, uint32(n+t)))
	aX = *(*int32)(unsafe.Add(a, uint32(r+t)))
	if aW != aX {
		goto F
	}
	aq = ap + -1
	if aq == 0 {
		goto h
	}
	ap = aq
	t = t + 4
	goto E
z:
	s = b
	goto A
C:
	if g < b {
		goto G
	}
	an = g
H:
	if J < A {
		goto I
	}
	ao = K + an<<2
J:
	O = ao
	goto g
G:
	an = b
	goto H
I:
	ao = q + k<<2
	goto J
h:
	goto D
F:
	N = q + C
	if uint32(d) <= uint32(N) {
		e = D
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l+aY&63))))
	if u < ah {
		goto K
	}
	ar = u
L:
	if u != 0 {
		goto M
	}
	as = 0
N:
	at = N + as<<2
	if u == 0 {
		q = at
		r = r + C
		G = G + C
		g = B
		goto y
	}
	O = at
	goto g
K:
	ar = ah
	goto L
M:
	as = ar
	goto N
s:
	P = k
	goto t
u:
	if 0 < b {
		goto O
	}
	X = h
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l+a4&63))))
	Y = X + aH<<2
	if aH != 0 {
		goto Q
	}
	Z = 17
R:
	if Z == 0 {
		X = Y
		goto P
	}
	if Z != 17 {
		e = au
		goto a
	}
	z = Y + Q<<2 + 4
	goto b
x:
	aA = 4
	R = j + Q<<2 + aA
	S = n + aw
	w = j + aA
	T = b
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	a1 = *(*int32)(unsafe.Add(a, uint32(w+(aw-c<<(uint(av)%32)))))
	if a0 == a1 {
		goto T
	}
	if T < A {
		goto U
	}
	aB = w
V:
	W = aB
W:
	if uint32(W) < uint32(d) {
		v = W
		goto e
	}
	e = ax
	goto a
v:
	az = base.B2i32(uint32(d) <= uint32(j))
	goto w
X:
	if b < 1 {
		z = R
		goto b
	}
	U = R
	V = n
	aE = b
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(V)))
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a2 != a3 {
		goto Z
	}
	aF = 4
	aG = aE + -1
	if aG == 0 {
		z = R
		goto b
	}
	U = U + aF
	V = V + aF
	aE = aG
	goto Y
T:
	aC = 4
	aD = T + 1
	if c != aD {
		S = S + aC
		w = w + aC
		T = aD
		goto S
	}
	goto X
U:
	aB = j + k<<2
	goto V
Z:
	W = j + P<<2
	goto W
O:
	aI = -1
	x = h
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+a5&63))))
	y = x + aJ<<2
	if aJ != 0 {
		goto aa
	}
	aK = 17
ab:
	switch aK {
	case 0:
		x = y
		goto i
	default:
		e = aI
		goto a
	case 17:
		goto ac
	}
Q:
	Z = base.B2i32(uint32(d) <= uint32(Y))
	goto R
j:
	e = aI
	goto a
ac:
	aL = y + Q<<2 + 4
	aa = aL
	ab = n
	aM = b
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a6 != a7 {
		goto ae
	}
	aN = 4
	aO = aM + -1
	if aO == 0 {
		z = aL
		goto b
	}
	aa = aa + aN
	ab = ab + aN
	aM = aO
	goto ad
aa:
	aK = base.B2i32(uint32(d) <= uint32(y))
	goto ab
ae:
	aP = y + P<<2
	if uint32(aP) < uint32(d) {
		x = aP
		goto i
	}
	goto j
	goto j
}
func Fn3549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4626(m, 16850150, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 19619644
d:
	g = Fn3550(m, l0, 0, c)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn3554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4626(m, 16850143, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 19619644
d:
	g = Fn3550(m, l0, 1, c)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn3557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	e = Fn4626(m, 16850151, l2, a, 1)
	b = m.M
	if e == a {
		d = a
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 19619644
d:
	g = Fn3550(m, l0, 2, c)
	b = m.M
	d = g
b:
	return d
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = f
	goto d
}
func Fn3580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn3581(m, a+20, l1, l2, 2, a+12)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn3582(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn3581(m, a+20, c, l1, 2, a+12)
	b = m.M
	m.G0 = a + d
	return g
}
func Fn3613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, d, b, e, k, f, l, g, n, c, o, p, h, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&16 == 0 {
		goto b
	}
	d = 16943095
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if e&64 == b {
		c = b
		goto a
	}
	k = Fn9540(m, d)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if k != f {
		c = b
		goto a
	}
	if e&32 == 0 {
		goto c
	}
	g = l1 + 20
d:
	n = Fn9530(m, g, d, f)
	a = m.M
	c = base.B2i32(n == 0)
a:
	if c != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		p = Fn2349(m, o, l1)
		a = m.M
		return p
	}
b:
	h = 0
	q = Fn2343(m, l0, l1, h, h)
	a = m.M
	return q
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	g = l
	goto d
}
func Fn3622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, c, b, f int32
	d = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn1314(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
b:
	return b
}
func Fn3697(m *base.Module, l0 int32) int32 {
	var e, a, i, j, k, l, f, b, n, o, p, q, g, c, r, s int32
	var t, u, h, d int32
	e = -1
	a = 19655200
	i = Fn2836(m, a)
	if i != 0 {
		goto a
	}
	j = Fn2928(m, a)
	if 0 <= j {
		goto a
	}
	f = -1
e:
	if f < 0 {
		d = e
		goto b
	}
	b = 19655544
	n = Fn2836(m, b)
	if n != 0 {
		goto c
	}
	o = Fn2928(m, b)
	if 0 <= o {
		goto c
	}
	g = -1
f:
	if g < 0 {
		d = e
		goto b
	}
	c = 19655884
	r = Fn2836(m, c)
	if r != 0 {
		goto d
	}
	s = Fn2928(m, c)
	if 0 <= s {
		goto d
	}
	h = -1
g:
	d = h >> 31
b:
	return d
a:
	k = Fn2857(m, a)
	l = Fn5134(m, l0, k, a)
	f = l
	goto e
c:
	p = Fn2857(m, b)
	q = Fn5134(m, l0, p, b)
	g = q
	goto f
d:
	t = Fn2857(m, c)
	u = Fn5134(m, l0, t, c)
	h = u
	goto g
}
func Fn3723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, i, e, q, j, k, d, l, c, r, n, f, o, s int32
	var t, p int32
	var u, v int64
	_, _ = q, r
	b = *(*int32)(unsafe.Add(a, _consts[7]))
	if b != 0 {
		goto c
	}
	o = 16841522
d:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4467(m, t, o)
	a = m.M
	p = s
e:
	return p
c:
	g = b + 5576
	u = Fn5697(m)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	if u != v {
		f = -1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = h + -1
g:
	f = 0
a:
	if -1 < f {
		p = 19619644
		goto e
	}
	o = 16872222
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 0
	i = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))))
	q = base.B2i32(e == 1)
	if e == 1 {
		goto h
	}
	j = e
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = uint8(j)
	if e == 1 {
		f = i
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))))
	if k&1 == 0 {
		goto b
	}
	d = k
j:
	if d&2 == 0 {
		goto k
	}
	Fn5157(m, g, 1905, g)
	a = m.M
	goto g
h:
	j = i
	goto i
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto b
k:
	l = 0
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))))
	r = base.B2i32(c == d&255)
	if c == d&255 {
		goto m
	}
	n = c
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = uint8(n)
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
func Fn3740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, c, h, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, d int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, t, 16862781)
		a = m.M
		return s
	}
	g = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	h = *(*int32)(unsafe.Add(a, uint32(c+g)))
	i = 16
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+12)))
	l = c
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
	d = w
e:
	if d == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l0
	return d
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = r
f:
	d = q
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
	*(*int32)(unsafe.Add(a, uint32(c+k))) = b
	f = (b+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	l = b
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, g, d, h, i, j, v, w, b, k, e, f, l, n, o int32
	var p, q, x, y, r, c, s int32
	if l1 == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, u, 16894478)
		a = m.M
		return t
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l2+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 16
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
	c = x
e:
	if c == 0 {
		return 0
	}
	s = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+s))) = l0
	return c
c:
	y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	r = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = r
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
func Fn3745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, h, d, i, j, t, u, b, k, e, f, l, n, o, p, q int32
	var v, w, r, c, s int32
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(t) < uint32(j) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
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
	c = v
e:
	if c == 0 {
		goto f
	}
	s = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c+44))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+40))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+36))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+s))) = l0
f:
	return c
c:
	w = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
g:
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
func Fn3746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, h, d, i, j, s, t, b, k, e, f, l, n, o, p, q int32
	var u, v, r, c int32
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+h)))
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
	c = u
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	*(*int32)(unsafe.Add(a, uint32(c+44))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+40))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+36))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
f:
	return c
c:
	v = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
g:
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
func Fn3758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	u = Fn4493(m)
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
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	u = Fn4493(m)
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
func Fn3764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, h, d, i, j, s, t, b, k, e, f, l, n, o, p, q int32
	var u, v, r, c int32
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+h)))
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
	c = u
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	*(*int32)(unsafe.Add(a, uint32(c+44))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+40))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+36))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
f:
	return c
c:
	v = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
g:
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
func Fn3765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, h, d, i, j, s, t, b, k, e, f, l, n, o, p, q int32
	var u, v, r, c int32
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+h)))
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
	c = u
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 24
	*(*int32)(unsafe.Add(a, uint32(c+44))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+40))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+36))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
f:
	return c
c:
	v = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
g:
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
func Fn3767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, d, i, j, s, t, b, k, e, f, l, n, o, p, q int32
	var u, v, r, c int32
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l4+h)))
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
	c = u
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 26
	*(*int32)(unsafe.Add(a, uint32(c+44))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+40))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+36))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l0
f:
	return c
c:
	v = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = r
g:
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
func Fn3768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, d, i, j, s, t, b, k, e, f, l, n, o, p, q int32
	var u, v, r, c int32
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l4+h)))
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
	c = u
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 27
	*(*int32)(unsafe.Add(a, uint32(c+44))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+40))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+36))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l0
f:
	return c
c:
	v = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = r
g:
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
func Fn3769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, d, i, j, s, t, b, k, e, f, l, n, o, p, q int32
	var u, v, r, c int32
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l4+h)))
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
	c = u
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 28
	*(*int32)(unsafe.Add(a, uint32(c+44))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+40))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+36))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l0
f:
	return c
c:
	v = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4+4))) = r
g:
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
func Fn3776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	u = Fn4493(m)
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
func Fn3777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, d, h, i, j, s, t, b, k, e, f, l, n, o, p, q int32
	var u, v, r, c int32
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+g)))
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
	c = u
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
f:
	return c
c:
	v = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
g:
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
func Fn3783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, d, h, i, j, s, t, b, k, e, f, l, n, o, p, q int32
	var u, v, r, c int32
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+g)))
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
	c = u
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 14
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
f:
	return c
c:
	v = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
g:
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
func Fn3789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, d, h, i, j, t, u, b, k, e, f, l, n, o, p, q int32
	var v, w, r, c, s int32
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+g)))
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
	c = v
e:
	if c == 0 {
		goto f
	}
	s = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+s))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
f:
	return c
c:
	w = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
g:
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
func Fn3790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, d, h, i, j, s, t, b, k, e, f, l, n, o, p, q int32
	var u, v, r, c int32
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+g)))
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
	c = u
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 21
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
f:
	return c
c:
	v = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
g:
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
func Fn3801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	u = Fn4493(m)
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
func Fn3805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, g, h, c, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, d int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, t, 16867333)
		a = m.M
		return s
	}
	g = 8
	h = 4
	c = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	i = *(*int32)(unsafe.Add(a, uint32(c+h)))
	j = i + g
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+12)))
	l = c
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
	d = w
e:
	if d == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l1
	return d
c:
	x = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = r
f:
	d = q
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
	*(*int32)(unsafe.Add(a, uint32(c+k))) = b
	f = (b+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	l = b
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, t, 16891892)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l3+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 16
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
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l1
	return c
c:
	x = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = r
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
func Fn3809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, d, h, i, j, s, t, b, k, e, f, l, n, o, p, q int32
	var u, v, r, c int32
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+g)))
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
	c = u
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
f:
	return c
c:
	v = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
g:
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
func Fn3812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, d, h, i, j, s, t, b, k, e, f, l, n, o, p, q int32
	var u, v, r, c int32
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+g)))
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
	c = u
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 6
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
f:
	return c
c:
	v = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
g:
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
func Fn3813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	u = Fn4493(m)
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
func Fn3814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, d, h, i, j, s, t, b, k, e, f, l, n, o, p, q int32
	var u, v, r, c int32
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l5+g)))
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
	c = u
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
f:
	return c
c:
	v = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	r = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5+4))) = r
g:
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
func Fn3815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l1 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, t, 16892382)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l2+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 16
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
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
	return c
c:
	x = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = r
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
func Fn3829(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, e, c, h, l, b, n, d, o, p, q, r, s, i, t, j int32
	var u, v, k, w, f int32
	_, _ = s, w
	g = 0
	e = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if uint32(h) <= uint32(e) {
		f = g
		goto a
	}
	if uint32(e) < uint32(h+-16384) {
		f = g
		goto a
	}
	l = m.G0
	b = l - 112
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if uint32(b) < uint32(n) {
		goto b
	}
	d = c + 44
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o != 0 {
		j = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	p = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	q = base.I32_div_s(p-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, _consts[89]))
	s = Fn4459(m, c, r, 16832682, b+16)
	a = m.M
	i = -1
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + i
	j = i
c:
	m.G0 = b + 112
	f = base.B2i32(j != 0)
a:
	m.G0 = e
	return f
b:
	u = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	v = base.I32_div_s(u-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	k = b + 32
	w = Fn9512(m, k, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3832(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, _consts[7]))
	c = b + 41388
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))))
	if d == 4 {
		goto a
	}
	e = Fn5066(m, c, 1589, c)
	a = m.M
	if !(0 <= e) {
		return -1
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = Fn614(m, g, l0, f)
	a = m.M
	return h
}
func Fn3841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn3842(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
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
	return 0
}
func Fn3882(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	g = Fn2866(m, d, 19619052)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4492(m)
	a = m.M
	c = 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn3883(m *base.Module, l0 int32) {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	g = Fn2866(m, d, 19619052)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4492(m)
	a = m.M
	c = 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn3884(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, i, j, k, c, d, b, l, n, o, p, h, e int32
	_ = j
	f = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 19619052 {
		goto a
	}
	i = Fn2866(m, g, 19619052)
	a = m.M
	if i != 0 {
		goto a
	}
	j = Fn4492(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		e = f
		goto b
	}
	d = 0
	b = Fn2882(m, d, 19651204, d, l0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	if b == 0 {
		e = f
		goto b
	}
	l = Fn2836(m, b)
	a = m.M
	if l != 0 {
		goto c
	}
	n = Fn2928(m, b)
	a = m.M
	if 0 <= n {
		goto c
	}
	h = -1
e:
	e = h >> 31
b:
	return e
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = k
	goto d
c:
	o = Fn2857(m, b)
	a = m.M
	p = Fn5134(m, l0, o, b)
	a = m.M
	h = p
	goto e
}
func Fn3907(m *base.Module, l0 int32) int32 {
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
					if l == 19646544 {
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
func Fn3926(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, d, k, t, u, l, v, b, w, e, n, o, f, x, y, z int32
	var c, A, g, p, q, h, B, C, D, i, E, F, r int32
	var j int64
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	if k == s {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = u + -1
	b = k
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 127
	w = Fn3247(m, b, 256, 127)
	a = m.M
	if -1 < w {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
a:
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	if x != 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))) = b
	c = 0
b:
	if c == 0 {
		r = 0
		goto d
	}
	A = Fn3927(m, c, l0, 1)
	a = m.M
	if A != -1 {
		goto j
	}
	if c == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	if B != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))) = c
l:
	return 0
d:
	return r
f:
	l = Fn2579(m, 36)
	a = m.M
	if l != 0 {
		b = l
		goto g
	}
	v = Fn4493(m)
	a = m.M
	c = v
	goto b
h:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(z)
	c = b
	goto b
i:
	Fn2582(m, b)
	a = m.M
	c = 0
	goto b
j:
	D = Fn3264(m, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	if E != 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80]))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81]))) = c
n:
	r = D
	goto d
e:
	goto l
k:
	Fn2582(m, c)
	a = m.M
	goto e
m:
	Fn2582(m, c)
	a = m.M
	goto n
}
func Fn3938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn3943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn3948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn3953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, g, c, j, h, k, b, d, l, n, o, e int32
	var p int64
	f = 0
	i = m.G0
	g = 16
	c = i - g
	m.G0 = c
	p = *(*int64)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	h = 17018005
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
	m.G0 = c + 16
	return e
}
func Fn3971(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, F, 16900653)
	a = m.M
	f = E
a:
	m.G0 = i + 16
	if f == 0 {
		z = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn2374(m, S)
	a = m.M
	z = T
c:
	m.G0 = b + 16
	return z
b:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G = Fn4626(m, 16840368, e, h, 1)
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
func Fn3983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, c, d, e int32
	if l2 == 2 {
		goto a
	}
	b = 2
	f = Fn4626(m, 16912767, l2, b, b)
	a = m.M
	if f == 0 {
		return 0
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	c = Fn614(m, j, h, i)
	a = m.M
	if c < 0 {
		e = g
		goto b
	}
	if c != 0 {
		goto c
	}
	d = 19571624
d:
	e = d
b:
	return e
c:
	d = 19571608
	goto d
}
func Fn3984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, c, d, e int32
	if l2 == 2 {
		goto a
	}
	b = 2
	f = Fn4626(m, 16806761, l2, b, b)
	a = m.M
	if f == 0 {
		return 0
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	c = Fn617(m, j, h, i)
	a = m.M
	if c < 0 {
		e = g
		goto b
	}
	if c != 0 {
		goto c
	}
	d = 19571624
d:
	e = d
b:
	return e
c:
	d = 19571608
	goto d
}
func Fn4000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c int32
	if l2 == 3 {
		goto a
	}
	b = 3
	d = Fn4626(m, 16835033, l2, b, b)
	a = m.M
	if d == 0 {
		return 0
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = Fn2355(m, e, f, g)
	a = m.M
	if h != 0 {
		goto b
	}
	c = 19619644
c:
	return c
b:
	c = 0
	goto c
}
func Fn4009(m *base.Module, l0 int32) {
	a := m.M
	var e, f, i, b, j, k, l, n, o, p, g, q, h, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+800)))
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+784))) = e
		f = *(*int32)(unsafe.Add(a, uint32(l0+796)))
		*(*int32)(unsafe.Add(a, uint32(l0+792))) = f + 8192
		*(*int32)(unsafe.Add(a, uint32(l0+788))) = f + 16384
		return
	}
	i = m.G0
	b = i - 48
	m.G0 = b
	j = Fn9342(m)
	a = m.M
	k = Fn9333(m, j, b)
	a = m.M
	if k != 0 {
		goto a
	}
	l = Fn9327(m, b, b+40)
	a = m.M
	n = Fn9328(m, b, b+36, b+44)
	a = m.M
	o = Fn9326(m, b)
	a = m.M
	if l|n|o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = q + g
	d = p + g
b:
	*(*int32)(unsafe.Add(a, uint32(l0+792))) = c + 8192
	*(*int32)(unsafe.Add(a, uint32(l0+784))) = d
	*(*int32)(unsafe.Add(a, uint32(l0+800))) = d
	*(*int32)(unsafe.Add(a, uint32(l0+796))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+788))) = c + 16384
	m.G0 = b + 48
	return
a:
	h = (b + 4127) & -4096
	c = h + -4000000
	d = h
	goto b
}
func Fn4017(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, e, d, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	if d != 0 {
		g = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, c, 0)
		a = m.M
		return g
	}
	f = Fn4015(m, b, c, 0)
	a = m.M
	return f
}
func Fn4018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, e, d, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	if d != 0 {
		g = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, c, l1)
		a = m.M
		return g
	}
	f = Fn4015(m, b, c, l1)
	a = m.M
	return f
}
func Fn4030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	_ = e
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	e = Fn2368(m, l0, a+8, l2, a+12)
	b = m.M
	f = *(*int32)(unsafe.Add(b, uint32(a)+8))
	*(*int32)(unsafe.Add(b, uint32(l3))) = f
	g = *(*int32)(unsafe.Add(b, uint32(a)+12))
	m.G0 = a + c
	return g
}
func Fn4040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, h, f, t, c, d, b, i, j, k, e, l, u, n, v, o int32
	var p, q, w, g, r int32
	_ = v
	s = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(s <= f) {
		*(*int32)(unsafe.Add(a, uint32(h))) = f + 1
		t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(t+f<<2))) = l1
		return 0
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = d + 1
	if c < b {
		goto a
	}
	if c < 33 {
		goto d
	}
	if b < c>>1 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(w+d<<2))) = l1
	g = 0
c:
	r = g
e:
	return r
a:
	i = -4
	j = (d + b>>3 + 7) & i
	if j-b < 1 {
		goto f
	}
	k = j
g:
	if b != 0 {
		goto h
	}
	e = 0
i:
	if 536870911 < uint32(e) {
		goto j
	}
	l = l0 + 12
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	n = Fn2581(m, u, e<<2)
	a = m.M
	if n != 0 {
		goto k
	}
j:
	if c <= b {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	goto b
f:
	k = d&i + 4
	goto g
h:
	e = k
	goto i
l:
	v = Fn4493(m)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		g = -1
		goto c
	}
	p = -1
	q = o + p
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	if q != 0 {
		g = p
		goto c
	}
	Fn2323(m, l1)
	a = m.M
	r = -1
	goto e
}
func Fn4092(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, d, i, j, k, h, b int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = base.B2i32(f != e)
	g = *(*int32)(unsafe.Add(a, _consts[2]))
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
func Fn4094(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, j, e, f, k, l, n, g, o, r, p, h, i, q, c int32
	d = 17021373
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if a == 19618264 {
		c = d
		goto a
	}
	if a == 19577000 {
		c = d
		goto a
	}
	if a == 19605664 {
		c = d
		goto a
	}
	j = 19618264
	e = *(*int32)(unsafe.Add(b, uint32(a+172)))
	if e != 0 {
		goto d
	}
	f = a
e:
	if f != j {
		goto f
	}
	i = 1
c:
	if i != 0 {
		goto g
	}
	q = 16799252
h:
	c = q
a:
	return c
b:
	i = h
	goto c
d:
	l = 0
	n = *(*int32)(unsafe.Add(b, uint32(e+8)))
	if n < 1 {
		h = l
		goto b
	}
	g = e + 16
	o = n
i:
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	if r == j {
		goto j
	}
	p = o + -1
	if p == 0 {
		h = l
		goto b
	}
	g = g + 4
	o = p
	goto i
k:
	h = 0
	goto b
f:
	k = *(*int32)(unsafe.Add(b, uint32(f+128)))
	if k != 0 {
		f = k
		goto e
	}
	goto k
j:
	i = 1
	goto c
g:
	q = 17021373
	goto h
}
func Fn4100(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d int32
	c = *(*int32)(unsafe.Add(b, _consts[7]))
	a = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[93])))
	if 253 < a {
		d = -1
	} else {
		*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[93]))) = a + 1
		*(*int32)(unsafe.Add(b, uint32(c+a<<2)+uint32(_consts[94]))) = l0
		d = a
	}
	return d
}
func Fn4103(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, b, f, g, o, p, q, h, r, c, s, t, i, u int32
	var j, d, v, w, e int32
	if l0 != 0 {
		goto d
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	b = Fn3310(m, 16861263)
	a = m.M
	if b == k {
		goto a
	}
	Fn4458(m, n, l, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return -1
d:
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	if l0 != 0 {
		goto e
	}
	h = 0
f:
	if h == 0 {
		r = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, r, 16904247)
		a = m.M
		return -1
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	if l0 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if t&33554432 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
g:
	u = *(*int32)(unsafe.Add(a, uint32(c+16)))
	j = c + 8
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if u <= d {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d + 1
	v = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(v+d<<2))) = l0
	e = 0
c:
	return e
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(p+64)))
	h = base.B2i32(q != 0)
	goto f
b:
	Fn4503(m, 16937432, 569)
	a = m.M
	e = -1
	goto c
h:
	w = Fn1700(m, c, l0)
	a = m.M
	e = w
	goto c
}
func Fn4106(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, j, e, c, f, g, h, i int32
	b = Fn4105(m, l0)
	a = m.M
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		return 1
	}
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	e = j + 88
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if c == d {
	} else {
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
	}
	return 0
}
func Fn4112(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = Fn4105(m, l0)
	b = m.M
	if a != 0 {
		e = Fn4108(m, a, l1, 16847034)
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
	return 0
}
func Fn4113(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = Fn4105(m, l0)
	b = m.M
	if a != 0 {
		e = Fn4108(m, a, l1, 16847156)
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
	return 0
}
func Fn4123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h int32
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	if l1 != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		e = *(*int32)(unsafe.Add(a, uint32(d+64)))
		b = base.B2i32(e != 0)
	} else {
		b = 0
	}
	if b != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
		h = Fn2031(m, g, l0, l1)
		a = m.M
		return h
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, f, 16904273)
	a = m.M
	return -1
}
func Fn4296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, t, f, u, c, v, w, x, y, b, g, h, i, j, k int32
	var z, l, n, o, A, B, C, D, E, F, d, p, q int32
	var r int64
	e = Fn9540(m, l0)
	a = m.M
	if -1 < e {
		goto f
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, t, 16876201)
	a = m.M
	c = s
g:
	if c == 0 {
		return 0
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&16 != 0 {
		goto h
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, y, 16835437)
	a = m.M
	d = x
a:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	return d
f:
	f = 0
	u = Fn3308(m, l0, e, 1, f, f)
	a = m.M
	c = u
	goto g
h:
	b = Fn4588(m, 19655544)
	a = m.M
	if b == 0 {
		d = 0
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	if l1 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
e:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = r
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	*(*int64)(unsafe.Add(a, uint32(b+32))) = r
	i = Fn2347(m, c)
	a = m.M
	if i != -1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = -1
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j < 1073741824 {
		goto k
	}
	d = 0
	goto a
j:
	z = Fn5201(m, b)
	a = m.M
	l = z ^ i
	n = -2
	if uint32(l) < uint32(n) {
		goto l
	}
	o = n
m:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = o
	A = Fn4585(m, c)
	a = m.M
	if A == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if B != 19637168 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	if C != 0 {
		goto b
	}
n:
	if l1 == 0 {
		goto c
	}
	D = Fn4585(m, l1)
	a = m.M
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if E != 19637168 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+-8)))
	if F == 0 {
		goto c
	}
b:
	Fn4583(m, b)
	a = m.M
c:
	d = b
	goto a
k:
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		d = 0
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = 0
	goto a
l:
	o = l
	goto m
}
func Fn4304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn4307(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, j, h, i int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	b = Fn4588(m, 19657040)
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
		Fn4583(m, b)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = i
		if i != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	return b
}
func Fn4312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn4324(m *base.Module, l0 int32) int32 {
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return f
}
func Fn4327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, j, h, i int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	b = Fn4588(m, 19656828)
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
		Fn4583(m, b)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = i
		if i != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	return b
}
func Fn4328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, j, h, i int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	b = Fn4588(m, 19657040)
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
		Fn4583(m, b)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = i
		if i != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	return b
}
func Fn4329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, j, h, i int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	b = Fn4588(m, 19657252)
	a = m.M
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+80))) = 1788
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
		Fn4583(m, b)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = i
		if i != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	return b
}
func Fn4388(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, c, i, j, k, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97])))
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
				Fn2323(m, c)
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
					Fn2323(m, d)
					a = m.M
				}
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97]))) = b
	return
}
func Fn4427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, p, e, q, r, b, s, g, h, c, i, j, k, d, f int32
	var t, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 1 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, p, 16884551)
		a = m.M
		return o
	}
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if q != 0 {
		d = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = Fn5290(m, r)
	a = m.M
	s = Fn5291(m, b)
	a = m.M
	if -1 < s {
		goto e
	}
	if b == 0 {
		goto b
	}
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
	if l1 == 0 {
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4294967291
	f = -1
c:
	if f < 0 {
		l = e
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	l = t
f:
	return l
a:
	f = d
	goto c
e:
	c = Fn2277(m, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto d
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	if c != 0 {
		goto g
	}
	if l1 == 0 {
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4294967291
	f = -1
	goto c
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = c
	d = e
	goto a
}
func Fn4429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, c, k, g, h, l, i int32
	_ = k
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == d {
		i = d
	} else {
		f = b + 12
		c = Fn3310(m, l1)
		a = m.M
		if c != 0 {
			k = Fn1954(m, e, c, f)
			a = m.M
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < g {
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = h
				if h != 0 {
				} else {
					Fn2323(m, c)
					a = m.M
				}
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(f))) = 0
		}
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = l
	}
	m.G0 = b + 16
	return i
}
func Fn4431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, i, e, f int64
	var g, h, b, j int32
	c = 0
	d = -1
	g = 8
	h = l2 + g
	*(*int64)(unsafe.Add(a, uint32(h))) = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	if b == 0 {
		f = d
	} else {
		if b != 0 {
			i = *(*int64)(unsafe.Add(a, uint32(b+3648)))
			e = i
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[39]))
			Fn4467(m, j, 16931478)
			a = m.M
			e = -1
		}
		f = e
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1770
	*(*int64)(unsafe.Add(a, uint32(h))) = f
	return 0
}
func Fn4441(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = 0
		c = Fn5336(m)
		a = m.M
		Fn2930(m, l0, 19656540, 1, base.B2i32(l0 == c))
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99]))) = 0
		e = Fn5336(m)
		a = m.M
		Fn2930(m, l0, 19656328, 1, base.B2i32(l0 == e))
		a = m.M
	}
	return
}
func Fn4460(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if b == c {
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
func Fn4466(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, h, d, i, b, e, f int32
	c = Fn9540(m, l2)
	a = m.M
	if -1 < c {
		d = 0
		i = Fn3308(m, l2, c, 1, d, d)
		a = m.M
		b = i
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4467(m, h, 16876201)
		a = m.M
		b = g
	}
	if b == 0 {
	} else {
		Fn4458(m, l0, l1, b)
		a = m.M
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
func Fn4467(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, i, d, j, b, e, f int32
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	c = Fn9540(m, l1)
	a = m.M
	if -1 < c {
		d = 0
		j = Fn3308(m, l1, c, 1, d, d)
		a = m.M
		b = j
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4467(m, i, 16876201)
		a = m.M
		b = h
	}
	if b == 0 {
	} else {
		Fn4458(m, g, l0, b)
		a = m.M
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
func Fn4468(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, d int32
	e = Fn9540(m, l1)
	a = m.M
	f = Fn3293(m, 16895008)
	a = m.M
	b = Fn3371(m, l1, e, f, 1)
	a = m.M
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4458(m, g, l0, b)
		a = m.M
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4480(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, c, a, d, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0+92)))
	c = f
a:
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if a != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if d != 0 {
		c = d
		goto a
	}
	return 0
b:
	if a == 19619644 {
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = e + 1
c:
	return a
}
func Fn4503(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, g, b, h, p, q, e, i, d, j, k, c, l, n int32
	f = 0
	o = m.G0
	g = 16
	b = o - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	q = m.G0
	e = q - g
	m.G0 = e
	i = h + 88
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if d == f {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = k
			if k != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	c = Fn3324(m, 16855515, b)
	a = m.M
	if c == 0 {
	} else {
		Fn4458(m, h, p, c)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	m.G0 = e + 16
	m.G0 = b + 16
	return
}
func Fn4504(m *base.Module) {
	a := m.M
	var h, i, j, c, d, k, l, e, n, b, f, g int32
	_ = h
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	c = 16855522
	d = Fn9540(m, c)
	a = m.M
	if -1 < d {
		e = 0
		n = Fn3308(m, c, d, 1, e, e)
		a = m.M
		b = n
	} else {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[15]))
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
	return
}
func Fn4510(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = Fn2765(m, l1, 19947584, 19656752, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	d = 31
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(c) >> (uint(d) % 32))
	e = c >> (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e & 16893462
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e & 16819275
	return
}
func Fn4526(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	if l0 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if c == 0 {
		} else {
			b = c
			for {
				d = *(*int32)(unsafe.Add(a, uint32(b+12)))
				if d == 0 {
				} else {
					Fn2582(m, d)
					a = m.M
				}
				e = *(*int32)(unsafe.Add(a, uint32(b)))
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
		Fn2582(m, l0)
		a = m.M
	}
	return
}
func Fn4549(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = int32(*(*uint8)(unsafe.Add(v, uint32(l0)+uint32(_consts[100]))))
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
func Fn4562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = *(*int32)(unsafe.Add(e, uint32(l0)))
	if l1 != 1779 {
		goto b
	}
	if b&1 != 0 {
		a = 0
		goto a
	}
b:
	c = b & -2
	if c == 0 {
		goto c
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	e = m.M
	if d != 0 {
		a = d
		goto a
	}
c:
	a = 0
a:
	return a
}
func Fn4563(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4566(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var c, d, a, e, h, f, b int32
	c = 0
	d = *(*int32)(unsafe.Add(g, uint32(l1+8)))
	if d < 1 {
		b = c
		goto a
	}
	a = l1 + 16
	e = d
b:
	h = *(*int32)(unsafe.Add(g, uint32(a)))
	if h == l0 {
		goto c
	}
	f = e + -1
	if f == 0 {
		b = c
		goto a
	}
	a = a + 4
	e = f
	goto b
a:
	return b
c:
	b = 1
	goto a
}
func Fn4574(m *base.Module) int32 {
	a := m.M
	var d, b, k, l, e, n, f, o, g, c, h, i, j int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	l = *(*int32)(unsafe.Add(a, uint32(k+3732)))
	if l == d {
		j = d
	} else {
		e = b + 88
		n = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		f = 2
		o = Fn4575(m, b, f, f)
		a = m.M
		g = b + 88
		c = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = n
		if c == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = i
				if i != 0 {
				} else {
					Fn2323(m, c)
					a = m.M
				}
			}
		}
		j = o
	}
	return j
}
func Fn4585(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if d&64 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(b+164)))
		if c != 0 {
			e = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
			a = m.M
			return base.B2i32(e != 0)
		}
		return 1
	}
	return 0
}
func Fn4594(m *base.Module, l0 int32) int32 {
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
func Fn4595(m *base.Module, l0 int32) int32 {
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
func Fn4624(m *base.Module, l0 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(c))) = 16938006
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1642
		n = *(*int32)(unsafe.Add(a, _consts[2]))
		o = *(*int32)(unsafe.Add(a, _consts[14]))
		p = Fn4459(m, n, o, 16855515, c)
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
	t = Fn1938(m, l0, b+12, b+8, b+4, g)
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
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, y, 16814689)
	a = m.M
	h = x
c:
	return h
}
func Fn4631(m *base.Module, l0 int32, l1 int32) int32 {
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
			h = *(*int32)(unsafe.Add(b, _consts[1]))
			i = Fn4454(m, h, 16804549, a)
			b = m.M
			c = g
		}
	}
	m.G0 = a + 16
	return c
}
func Fn4685(m *base.Module, l0 int32) {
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
		z = *(*int32)(unsafe.Add(a, _consts[7]))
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
				Fn2323(m, b)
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
		H = *(*int32)(unsafe.Add(a, _consts[7]))
		t = H + 3824
		I = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = I + -1
	}
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	u = J + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2592(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	return
}
func Fn4687(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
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
	f = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+76))) = uint8(f)
	return 0
}
func Fn4697(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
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
	return 0
}
func Fn4733(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, s, g, i, t, j, e, k, l, n, f, u, o, p, d int32
	var c, v, q int32
	var r, w, x, y int64
	_, _, _ = t, u, v
	b = l0 + 3904
	r = Fn5697(m)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(l0+3912)))
	if r != w {
		goto c
	}
	h = l0 + 3920
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0+3848)))
	if j != 0 {
		goto e
	}
	e = 19619644
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
g:
	x = Fn5697(m)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(l0+3912)))
	if x != y {
		goto h
	}
	l = l0 + 3920
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + -1
a:
	return e
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 0 {
		goto j
	}
	i = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	if g == 0 {
		goto l
	}
	t = Fn5057(m, b, -1, 1)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(l0+3912))) = r
	goto d
j:
	i = g
	goto k
e:
	e = j
	goto f
h:
	Fn5245(m, 16871562, 16932421)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0+3912))) = 0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	u = base.B2i32(f == 1)
	if f == 1 {
		goto m
	}
	o = f
n:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	if f == 1 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if p&1 == 0 {
		goto b
	}
	d = p
o:
	if d&2 == 0 {
		goto p
	}
	Fn5157(m, b, 1905, b)
	a = m.M
	goto a
m:
	o = 0
	goto n
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto b
p:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	v = base.B2i32(c == d&255)
	if c == d&255 {
		goto r
	}
	q = c
s:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
	if c == d&255 {
		goto a
	}
	if c&1 != 0 {
		d = c
		goto o
	}
	goto q
r:
	q = 0
	goto s
}
func Fn4746(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, u, v, k, w, b, l, x, c, y, g, z, A, B, h, n int32
	var C, d, o, p, i, D, f, q, r, e, s, t int32
	j = Fn9540(m, l0)
	a = m.M
	if -1 < j {
		goto e
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, v, 16876201)
	a = m.M
	b = u
f:
	if b == 0 {
		return 0
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l+8)))
	g = *(*int32)(unsafe.Add(a, uint32(y+3848)))
	if g != 0 {
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4466(m, l, A, 16820272)
	a = m.M
	e = z
a:
	m.G0 = c + 16
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	return e
e:
	k = 0
	w = Fn3308(m, l0, j, 1, k, k)
	a = m.M
	b = w
	goto f
g:
	B = Fn510(m, g, b, c+12)
	a = m.M
	if B < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if n == 19619052 {
		e = h
		goto a
	}
	C = Fn2866(m, n, 19619052)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != 0 {
		e = d
		goto a
	}
	if d == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	i = Fn2262(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if i == 0 {
		goto b
	}
	D = Fn512(m, g, b, i)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D == 0 {
		e = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	e = 0
	goto a
}
func Fn4749(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, x, y, j, z, c, k, A, e, l, f, n, o, p, g, h int32
	var b, q, r, s, t, B, C, D, d, u, v, w int32
	i = Fn9540(m, l0)
	a = m.M
	if -1 < i {
		goto f
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, y, 16876201)
	a = m.M
	c = x
g:
	if c == 0 {
		return 0
	}
	k = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	e = Fn4747(m, A, c)
	a = m.M
	if e == k {
		d = k
		goto a
	}
	l = 0
	f = Fn3643(m, e, l)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	if f == 0 {
		d = l
		goto a
	}
	p = 0
	g = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if g == 19619644 {
		b = p
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h < 1 {
		b = p
		goto c
	}
	if 1073741823 < uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
h:
	b = g
c:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	if b == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		d = b
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		d = b
		goto a
	}
	Fn2323(m, b)
	a = m.M
	u = b
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	return u
f:
	j = 0
	z = Fn3308(m, l0, i, 1, j, j)
	a = m.M
	c = z
	goto g
a:
	u = d
	goto j
i:
	B = Fn4469(m)
	a = m.M
	if B != 0 {
		d = 0
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4467(m, D, 16899713)
	a = m.M
	d = C
	goto a
}
func Fn4756(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, p, h, i, c, j, k, l, d, n, e, f, q, g int32
	o = 0
	b = *(*int32)(unsafe.Add(a, _consts[101]))
	if b == o {
		g = l0
		goto a
	}
	p = Fn9540(m, b)
	a = m.M
	h = Fn9531(m, b, 46, p+1)
	a = m.M
	if h == 0 {
		g = l0
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c == 0 {
		e = i
		f = c
		goto b
	}
	if c != i&255 {
		e = i
		f = c
		goto b
	}
	j = l0 + 1
	k = h + 2
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if d == 0 {
		e = l
		f = d
		goto b
	}
	n = 1
	if d == l&255 {
		j = j + n
		k = k + n
		goto c
	}
	e = l
	f = d
b:
	if f-e&255 != 0 {
		g = l0
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = q
	g = b
a:
	return g
}
func Fn4779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, A, B, n, C, b, g, D, c, j, d, E, F, G, f, o int32
	var p, k, q, h, r, s, t, u, H, i, v, w, x, e, y, z int32
	l = Fn9540(m, l0)
	a = m.M
	if -1 < l {
		goto f
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, B, 16876201)
	a = m.M
	b = A
g:
	if b == 0 {
		return 0
	}
	g = 0
	D = m.G0
	c = D - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	d = Fn4783(m, j, b)
	a = m.M
	if d == g {
		e = g
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	F = *(*int32)(unsafe.Add(a, uint32(j+8)))
	G = *(*int32)(unsafe.Add(a, uint32(F+3856)))
	f = Fn2348(m, G, 16870169)
	a = m.M
	if f != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	k = 0
	if p == k {
		x = k
		goto b
	}
	e = k
a:
	m.G0 = c + 32
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	return e
f:
	n = 0
	C = Fn3308(m, l0, l, 1, n, n)
	a = m.M
	b = C
	goto g
b:
	Fn2323(m, d)
	a = m.M
	e = x
	goto a
h:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	h = Fn921(m, f, 19704968, c)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	if h == 0 {
		i = q
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	H = Fn4784(m, j, b, d, l1)
	a = m.M
	i = H
i:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		e = i
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		e = i
		goto a
	}
	x = i
	goto b
}
func Fn4789(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, i, j, c, e, k, l, n, f, b, o, g, h int32
	d = Fn9540(m, l0)
	a = m.M
	if -1 < d {
		c = 0
		e = Fn3308(m, l0, d, 1, c, c)
		a = m.M
		if e == c {
			f = c
		} else {
			k = 0
			l = *(*int32)(unsafe.Add(a, _consts[7]))
			n = Fn3312(m, l, e, k)
			a = m.M
			f = n
		}
		b = f
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4467(m, j, 16876201)
		a = m.M
		b = i
	}
	if b != 0 {
		o = Fn4786(m, b)
		a = m.M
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
		return o
	}
	return -1
}
func Fn4791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+3856)))
	b = Fn2348(m, e, 16870169)
	a = m.M
	if b != 0 {
		f = Fn2348(m, b, l1)
		a = m.M
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		return f
	}
	return 0
}
func Fn4793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, h, d, i, p, e, f, j, q, r, s, b, t, u, v int32
	var w, x, y, z, g, k, l, c int32
	_ = y
	n = 0
	o = m.G0
	h = 16
	d = o - h
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0+3856)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	p = m.G0
	e = p - h
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if i == n {
		goto b
	}
	b = Fn2348(m, i, 16836027)
	a = m.M
	if b != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = e + 16
	m.G0 = d + 16
	return c
b:
	j = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if j == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if q != 0 {
		c = 0
		goto a
	}
d:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4466(m, f, s, 16896653)
	a = m.M
	c = r
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	t = Fn2373(m, b)
	a = m.M
	if t != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	v = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = Fn4459(m, f, x, 16904163, e)
	a = m.M
	g = w
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = g
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		c = g
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = g
	goto a
e:
	z = Fn910(m, f, b, 16963679, d)
	a = m.M
	g = z
	goto f
}
func Fn4798(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, d, i, b, j, e, f int32
	c = Fn9540(m, l0)
	a = m.M
	if -1 < c {
		d = 0
		i = Fn3308(m, l0, c, 1, d, d)
		a = m.M
		b = i
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4467(m, h, 16876201)
		a = m.M
		b = g
	}
	if b != 0 {
		j = Fn4799(m, b)
		a = m.M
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
		return j
	}
	return 0
}
func Fn4822(m *base.Module, l0 int32) {
	a := m.M
	var h, i, n, b, o, p, d, q, j, e, k, r, c, s, t, f int32
	var u, l, g int32
	h = 16905413
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102])))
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
		Fn4472(m, 16905376, d, d)
		a = m.M
		m.G0 = e + j
	}
	k = 16813124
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
		Fn4472(m, 16813087, f, f)
		a = m.M
		m.G0 = g + l
	}
	return
}
func Fn4823(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = Fn4799(m, l0)
	b = m.M
	if a != 0 {
		e = Fn2349(m, a, l1)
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
	return 0
}
func Fn4842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, d, n, e, o, f, g, p, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn1789(m, l1, b+12)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		c = j
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, l, 16788227)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	if c != -1 {
		g = c
		goto b
	}
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if e == d {
		f = d
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = o
c:
	if f != 0 {
		h = d
		goto d
	}
	g = -1
b:
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(p+3860))) = g
	h = 19619644
d:
	return h
}
func Fn4851(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, k, b, l, e, f, c, n, g, h, i int32
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if d != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d+8)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
		b = Fn3305(m, k, -1)
		a = m.M
		l = Fn5134(m, l0, 16822315, b)
		a = m.M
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
		if l < 0 {
			i = -1
		} else {
			c = Fn1784(m, 168627794)
			a = m.M
			n = Fn5134(m, l0, 16865506, c)
			a = m.M
			if c == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < g {
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = h
					if h != 0 {
					} else {
						Fn2323(m, c)
						a = m.M
					}
				}
			}
			i = n >> 31
		}
		return i
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4869(m *base.Module, l0 int32) {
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
			Fn2578(m, i)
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
	Fn2578(m, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn4936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if d != 0 {
		c = 2
	} else {
		c = 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b & 256
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b & 2048
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b & 1024
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b & 65536
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b & 32768
	*(*int32)(unsafe.Add(a, uint32(l0))) = b & 32
	return 0
}
func Fn4940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(a))) = 0
	e = Fn4941(m, l3, l0, l1, l2, l3, 2, a)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn4943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(a))) = 0
	e = Fn4941(m, l3, l0, l1, l2, l3, 3, a)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn4944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 32
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(a))) = 0
	e = Fn4941(m, l3, l0, l1, l2, l3, 4, a)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn4972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(a))) = 0
	e = Fn4962(m, l0, l1, l2, a, 3, c)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn4980(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, l, e, f, g, h, c, i, n, j, o, k int32
	d = 0
	b = Fn2863(m, 19659556, d)
	a = m.M
	if b == d {
	} else {
		l = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
		if l&64 == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, _consts[7]))
			f = *(*int32)(unsafe.Add(a, uint32(e+3836)))
			g = f + 4
			h = *(*int32)(unsafe.Add(a, uint32(g)))
			c = b + -8
			*(*int32)(unsafe.Add(a, uint32(h))) = c
			i = b + -4
			n = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = h | n&3
			j = e + 3824
			o = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			*(*int32)(unsafe.Add(a, uint32(g))) = c
		}
	}
	if b == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	}
	return b
}
func Fn4997(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = l0 + 12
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
	Fn2592(m, l0)
	a = m.M
	return
}
func Fn5006(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d int32
	var e, f, g, h, i int64
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	b = c + l2*44
	e = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	return
}
func Fn5010(m *base.Module) int32 {
	a := m.M
	var f, g, e, h, i, t, u, j, k, b, l, v, c, w, n, o int32
	var p, q, r, x, s, y int32
	var d int64
	f = 0
	g = 19659888
	e = *(*int32)(unsafe.Add(a, _consts[106]))
	h = *(*int32)(unsafe.Add(a, _consts[107]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	t = *(*int32)(unsafe.Add(a, uint32(i+16)))
	u = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = t + u
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4589(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = l + 1
d:
	Fn2386(m, b)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if v&4 == 0 {
		goto a
	}
	Fn2054(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b+32))) = d
	*(*int64)(unsafe.Add(a, uint32(b+24))) = d
	*(*int64)(unsafe.Add(a, uint32(b+16))) = d
	*(*int64)(unsafe.Add(a, uint32(b+8))) = d
	c = b + -8
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == 0 {
		goto e
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
e:
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
	p = o + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	r = b + -4
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q | x&3
	s = n + 3824
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	goto b
}
func Fn5012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+32)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
func Fn5022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, i, j, k, l, n, o, p, q, e, r, s, t, u int32
	var v, c, w, f, g int32
	_, _ = n, u
	d = 19710420
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[110]))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&16 != 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		q = *(*int32)(unsafe.Add(a, uint32(p+8)))
		e = *(*int32)(unsafe.Add(a, uint32(q+3840)))
		if e != 0 {
			s = Fn1954(m, e, d, b+28)
			a = m.M
			if s != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
				t = *(*int32)(unsafe.Add(a, _consts[39]))
				u = Fn4454(m, t, 16946412, b+16)
				a = m.M
			}
			v = *(*int32)(unsafe.Add(a, uint32(b)+28))
			c = v
		} else {
			r = *(*int32)(unsafe.Add(a, _consts[39]))
			Fn4467(m, r, 16899179)
			a = m.M
			c = o
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[1]))
		n = Fn4454(m, l, 17030080, b)
		a = m.M
		c = k
	}
	m.G0 = b + 32
	if c != 0 {
		w = Fn903(m, c, l1)
		a = m.M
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
		return w
	}
	return 0
}
func Fn5068(m *base.Module, l0 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, e, p, d, f, q int32
	var g, r int64
	_, _ = l, q
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[111]))
	if i != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[111])) = 1
		j = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
		if j != 0 {
		} else {
			k = 1
			*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(k)
		}
		c = 19666336
		l = Fn9331(m, c)
		a = m.M
		n = Fn9332(m, c, 19551284)
		a = m.M
		if n != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[113])) = c
		}
	}
	o = Fn9342(m)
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
			q = Fn5057(m, l0, -1, 1)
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
func Fn5069(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, n, o, p, d, q, e, f, g int32
	var h, r int64
	_ = n
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[111]))
	if j != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[111])) = 1
		k = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
		if k != 0 {
		} else {
			l = 1
			*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(l)
		}
		c = 19666336
		n = Fn9331(m, c)
		a = m.M
		o = Fn9332(m, c, 19551284)
		a = m.M
		if o != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[113])) = c
		}
	}
	p = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	h = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	m.G0 = b + 16
	r = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	if h != r {
		f = Fn5057(m, l0, l1, l2)
		a = m.M
		if f != 1 {
			g = f
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0+8))) = h
			g = 1
		}
		return g
	}
	d = l0 + 16
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q + e
	return e
}
func Fn5076(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, h, c, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = g
	for {
		if b&1 == 0 {
		} else {
			d = Fn9226(m)
			a = m.M
			if d != 0 {
				*(*int32)(unsafe.Add(a, _consts[17])) = d
			} else {
			}
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			b = h
			continue
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if c == b {
			e = b | 1
		} else {
			e = c
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		if c != b {
			f = Fn9226(m)
			a = m.M
			if f != 0 {
				*(*int32)(unsafe.Add(a, _consts[17])) = f
			} else {
			}
			b = c
			continue
		}
		break
		break
	}
	return
}
func Fn5108(m *base.Module, l0 int32, l1 int32) {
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
func Fn5109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, j, e, k, f, c, l, n, d, g, h int32
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if j&33554432 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 1
d:
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	f = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if k <= c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 1
	l = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(l+c<<2))) = l0
	d = 0
c:
	if d <= -1 {
		goto f
	}
	return l0
a:
	return 0
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		goto a
	}
	Fn2323(m, l0)
	a = m.M
	goto a
b:
	Fn4503(m, 16937432, 569)
	a = m.M
	d = -1
	goto c
e:
	n = Fn1700(m, b, l0)
	a = m.M
	d = n
	goto c
}
func Fn5115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, j, f, k, l, g, n, h, c, o, p, d, i int32
	if l0 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l1+28)))
		e = *(*int32)(unsafe.Add(a, uint32(b+8)))
		if e < 2147483646 {
			f = 19619644
			k = *(*int32)(unsafe.Add(a, uint32(b+4)))
			l = *(*int32)(unsafe.Add(a, uint32(k+84)))
			if l&33554432 == 0 {
				Fn4503(m, 16937432, 569)
				a = m.M
				d = -1
			} else {
				g = *(*int32)(unsafe.Add(a, _consts[114]))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, _consts[114])) = g + 1
				}
				n = *(*int32)(unsafe.Add(a, uint32(b+16)))
				h = b + 8
				c = *(*int32)(unsafe.Add(a, uint32(h)))
				if n <= c {
					p = Fn1700(m, b, f)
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
		j = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, j, 17012954)
		a = m.M
		return -1
	}
	return 0
}
func Fn5138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, n, o, g, p, q, r, s, c, h int32
	var i int32
	_ = r
	b = Fn1784(m, l2)
	a = m.M
	j = m.G0
	d = j - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19619052 {
		goto c
	}
	k = Fn2866(m, e, 19619052)
	a = m.M
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, l, 16899825)
	a = m.M
	c = -1
a:
	m.G0 = d + 16
	if b == 0 {
		goto b
	}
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
	return c
c:
	if b != 0 {
		goto d
	}
	f = -1
	n = Fn4469(m)
	a = m.M
	if n != 0 {
		c = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, o, 16965334)
	a = m.M
	c = f
	goto a
d:
	g = Fn2277(m, l0)
	a = m.M
	if g == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[14]))
		q = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = q
		r = Fn4454(m, p, 16940840, d)
		a = m.M
		c = -1
		goto a
	}
	s = Fn2031(m, g, l1, b)
	a = m.M
	c = s
	goto a
}
func Fn5139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, f, o, b, p, d, g, q, r, h, s, t, i, u int32
	var v, w, x, c, j, k int32
	_ = w
	e = Fn9540(m, l2)
	a = m.M
	if -1 < e {
		goto d
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, n, 16876201)
	a = m.M
	b = l
e:
	p = m.G0
	d = p - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 19619052 {
		goto c
	}
	q = Fn2866(m, g, 19619052)
	a = m.M
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, r, 16899825)
	a = m.M
	c = -1
a:
	m.G0 = d + 16
	if b == 0 {
		goto b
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
	Fn2323(m, b)
	a = m.M
b:
	return c
d:
	f = 0
	o = Fn3308(m, l2, e, 1, f, f)
	a = m.M
	b = o
	goto e
c:
	if b != 0 {
		goto f
	}
	h = -1
	s = Fn4469(m)
	a = m.M
	if s != 0 {
		c = h
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, t, 16965334)
	a = m.M
	c = h
	goto a
f:
	i = Fn2277(m, l0)
	a = m.M
	if i == 0 {
		u = *(*int32)(unsafe.Add(a, _consts[14]))
		v = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		w = Fn4454(m, u, 16940840, d)
		a = m.M
		c = -1
		goto a
	}
	x = Fn2031(m, i, l1, b)
	a = m.M
	c = x
	goto a
}
func Fn5152(m *base.Module, l0 int32) {
	a := m.M
	var g, f, c, h, d int32
	var e, b int64
	g = m.G0
	f = g - 32
	e = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	c = l0 + 24
	h = m.G0
	d = h - 48
	b = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = b
	*(*int64)(unsafe.Add(a, uint32(c))) = b
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	return
}
func Fn5176(m *base.Module) {
	a := m.M
	var d, e, b, f, g, h, c, i int32
	d = *(*int32)(unsafe.Add(a, _consts[115]))
	if d != 0 {
	} else {
		e = 0
		b = *(*int32)(unsafe.Add(a, _consts[116]))
		if b == e {
		} else {
			Fn2578(m, b)
			a = m.M
			f = 0
			*(*int32)(unsafe.Add(a, _consts[116])) = f
		}
	}
	g = *(*int32)(unsafe.Add(a, _consts[117]))
	if g != 0 {
	} else {
		h = 0
		c = *(*int32)(unsafe.Add(a, _consts[118]))
		if c == h {
		} else {
			Fn2578(m, c)
			a = m.M
			i = 0
			*(*int32)(unsafe.Add(a, _consts[118])) = i
		}
	}
	return
}
func Fn5198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, j, e, k, f, d, l, n, c, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if j&33554432 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
d:
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	f = b + 8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if k <= d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 1
	l = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(l+d<<2))) = l1
	c = 0
c:
	if c < 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if h != 0 {
		goto a
	}
	Fn2323(m, l1)
	a = m.M
a:
	return c
b:
	Fn4503(m, 16937432, 569)
	a = m.M
	c = -1
	goto c
e:
	n = Fn1700(m, b, l1)
	a = m.M
	c = n
	goto c
}
func Fn5218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, k, b, l, n, o, p, d, q, r, s, e, t, u, f int32
	var v, w, g, x int32
	var y, z, h, A, B, C, D, E, F, i int64
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	k = m.G0
	b = k - 80
	m.G0 = b
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16965301
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16783280
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	m.G0 = c + 16
	return
b:
	l = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if l != 0 {
		goto c
	}
	n = 0
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(o)
	Fn5269(m, b+24, 19665168)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d != n {
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		z = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = z
		q = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, _consts[120]))
	if r != 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
	Fn5187(m, b+8, b+24, l1)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		B = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = B
		t = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
		goto a
	}
	Fn5193(m, b+8, b+24, c)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		D = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = D
		v = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
		goto a
	}
	Fn5194(m, b+8, b+24)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		F = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = F
		x = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, _consts[121])) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	goto a
}
func Fn5227(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, j, k, d, c, e, f, l, n, o, p, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch g + -1 {
	case 0:
		b = *(*int32)(unsafe.Add(a, _consts[30]))
		i = *(*int32)(unsafe.Add(a, uint32(b)+68))
		if -1 < i {
			k = Fn9469(m, b)
			a = m.M
			d = *(*int32)(unsafe.Add(a, uint32(b)+56))
			if k == 0 {
				c = d
			} else {
				Fn9470(m, b)
				a = m.M
				c = d
			}
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+56))
			c = j
		}
		if -1 < c {
			e = c
		} else {
			*(*int32)(unsafe.Add(a, _consts[17])) = 8
			e = -1
		}
		f = 1
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn5228(m, e, f, l, n, f)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	case 1:
		h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		Fn9313(m)
		a = m.M
		Fn9476(m)
		a = m.M
		Fn9169(m, h)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	default:
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[30]))
		q = Fn9480(m, p)
		a = m.M
		Fn5228(m, q, 1, o, 16806656, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn5252(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, c int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b == d {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b+8)))
		f = *(*int32)(unsafe.Add(a, uint32(e+3704)))
		if base.B2i32(f == b) == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(b+8)))
			*(*int32)(unsafe.Add(a, uint32(g+3704))) = 0
		}
	}
	h = Fn5233(m)
	a = m.M
	if h < 0 {
		c = 120
	} else {
		c = l0
	}
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, F, G, H, x, c, y, I, b, z, A, J, K, o, L, B int32
	var C, N, O, p, d, q, r, s, e, D, f, g, t, h, u, v int32
	var w, i, E, j, k, l int32
	n = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if -1 < F {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = G
e:
	if -1 < c {
		y = c
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 8
	y = -1
g:
	I = m.G0
	b = I - 32
	m.G0 = b
	z = Fn9199(m, y, b+8)
	a = m.M
	if z != 0 {
		o = z
		goto b
	}
	A = 59
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J != 2 {
		o = A
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if K&36 != 0 {
		o = A
		goto b
	}
	B = 1
h:
	m.G0 = b + 32
	if B != 0 {
		l = n
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if C != 0 {
		goto i
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return l
f:
	H = Fn9469(m, l0)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if H == 0 {
		c = x
		goto e
	}
	Fn9470(m, l0)
	a = m.M
	c = x
	goto e
b:
	L = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = o
	B = L
	goto h
j:
	if l1 == 0 {
		l = n
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d == 0 {
		f = p
		g = d
		goto c
	}
	if d != p&255 {
		f = p
		g = d
		goto c
	}
	q = l1 + 1
	r = 16978998
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if e == 0 {
		f = s
		g = e
		goto c
	}
	D = 1
	if e == s&255 {
		q = q + D
		r = r + D
		goto k
	}
	f = s
	g = e
c:
	if g-f&255 == 0 {
		l = n
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h == 0 {
		j = t
		k = h
		goto d
	}
	if h != t&255 {
		j = t
		k = h
		goto d
	}
	u = l1 + 1
	v = 16976305
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if i == 0 {
		j = w
		k = i
		goto d
	}
	E = 1
	if i == w&255 {
		u = u + E
		v = v + E
		goto l
	}
	j = w
	k = i
d:
	l = base.B2i32(k-j&255 == 0)
	goto a
m:
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[124])))
	if O != 0 {
		goto j
	}
	return 0
i:
	N = *(*int32)(unsafe.Add(a, uint32(C+8)))
	goto m
}
func Fn5254(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[17])) = 8
	h = -1
e:
	q = m.G0
	b = q - 32
	m.G0 = b
	i = Fn9199(m, h, b+8)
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
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if l != 0 {
		goto g
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return d
d:
	p = Fn9469(m, l0)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if p == 0 {
		c = g
		goto c
	}
	Fn9470(m, l0)
	a = m.M
	c = g
	goto c
b:
	t = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = f
	k = t
	goto f
h:
	if l1 == 0 {
		d = e
		goto a
	}
	w = Fn3444(m, l1, 16978997)
	a = m.M
	if w == 0 {
		d = e
		goto a
	}
	x = Fn3444(m, l1, 16976304)
	a = m.M
	d = base.B2i32(x == 0)
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	if v != 0 {
		goto h
	}
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(l+8)))
	goto i
}
func Fn5281(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[7])) = b
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4651(m, f, l0, b)
	a = m.M
	return
}
func Fn5300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, d, h, i, j, e, k, l, f, c, n, o, p int32
	_ = k
	b = Fn5298(m, l0, l1)
	a = m.M
	if b == 0 {
	} else {
		g = m.G0
		d = g - 16
		m.G0 = d
		h = *(*int32)(unsafe.Add(a, _consts[111]))
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[111])) = 1
			i = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
			if i != 0 {
			} else {
				j = 1
				*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(j)
			}
			e = 19666336
			k = Fn9331(m, e)
			a = m.M
			l = Fn9332(m, e, 19551284)
			a = m.M
			if l != 0 {
			} else {
				*(*int32)(unsafe.Add(a, _consts[113])) = e
			}
		}
		f = Fn9342(m)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
		m.G0 = d + 16
		c = b + 16
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = n | 2
		*(*int32)(unsafe.Add(a, uint32(b+108))) = f
		o = *(*int32)(unsafe.Add(a, _consts[125]))
		if o != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[125])) = b
			p = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = p | 8
		}
	}
	return b
}
func Fn5306(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, h, d, i, j, k, e, l, n, g, c, o, p, q int32
	_ = l
	f = 0
	b = Fn5298(m, l0, f)
	a = m.M
	if b == f {
	} else {
		h = m.G0
		d = h - 16
		m.G0 = d
		i = *(*int32)(unsafe.Add(a, _consts[111]))
		if i != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[111])) = 1
			j = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
			if j != 0 {
			} else {
				k = 1
				*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(k)
			}
			e = 19666336
			l = Fn9331(m, e)
			a = m.M
			n = Fn9332(m, e, 19551284)
			a = m.M
			if n != 0 {
			} else {
				*(*int32)(unsafe.Add(a, _consts[113])) = e
			}
		}
		g = Fn9342(m)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
		m.G0 = d + 16
		c = b + 16
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o | 2
		*(*int32)(unsafe.Add(a, uint32(b+108))) = g
		p = *(*int32)(unsafe.Add(a, _consts[125]))
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[125])) = b
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = q | 8
		}
	}
	return b
}
func Fn5317(m *base.Module, l0 int32) {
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
	base.MemoryCopy(m, l0, int32(17459824), int32(840))
	*(*int32)(unsafe.Add(a, uint32(d+3700))) = l0
	return
a:
	return
b:
	Fn2578(m, l0)
	a = m.M
	goto a
}
func Fn5319(m *base.Module) int32 {
	a := m.M
	var j, c, k, l, z, d, e, A, B, n, b, o, p, q, r, s int32
	var i, t, C, u, D, f, v, w, g, x, y, E, h int32
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c == j {
		h = j
		goto a
	}
	k = c + 96
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		h = l
		goto a
	}
	z = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if e == z {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = B + -1
	Fn2386(m, e)
	a = m.M
	b = e
d:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	i = b + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	t = b + -4
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | C&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = o
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = o
	u = p + 3824
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	f = b
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	if f != 0 {
		h = f
		goto a
	}
	v = 0
	w = c + 88
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if g == v {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(c+96)))
	h = E
a:
	return h
c:
	n = Fn4588(m, 19611248)
	a = m.M
	if n != 0 {
		b = n
		goto d
	}
	Fn1928(m, 19614452)
	a = m.M
	f = 0
	goto e
}
func Fn5333(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, i, d, j, k, e, b, l, n, o int32
	_ = j
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[111]))
	if g != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[111])) = 1
		h = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
		if h != 0 {
		} else {
			i = 1
			*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(i)
		}
		d = 19666336
		j = Fn9331(m, d)
		a = m.M
		k = Fn9332(m, d, 19551284)
		a = m.M
		if k != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[113])) = d
		}
	}
	e = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.G0 = c + 16
	b = l0 + 16
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l | 2
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = e
	n = *(*int32)(unsafe.Add(a, _consts[125]))
	if n != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[125])) = l0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o | 8
	}
	return
}
func Fn5356(m *base.Module) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b+8)))
		return e + 4136
	}
	c = *(*int32)(unsafe.Add(a, _consts[30]))
	d = Fn9480(m, c)
	a = m.M
	Fn5228(m, d, 1, 16881216, 17018182, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5366(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f int32
a:
	d = -1
	a = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[126])))
	if a == d {
		f = d
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[126])))
	if c == a {
		goto c
	}
	e = c
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[126]))) = e
	if c != a {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = l0
	f = 0
b:
	return f
c:
	e = a + 1
	goto d
}
func Fn5405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, h, c, r, s, t, u, j, v, w, x, y, z, A, b, i int32
	var B, C, e, d, f, k, D, E, F, g, l, n, o, p int32
	q = 0
	h = Fn9540(m, l1)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	if r == q {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	u = Fn3308(m, l1, h, s, t, 0)
	a = m.M
	b = u
b:
	if b == 0 {
		return 0
	}
	i = 0
	if uint32(l2+-256) < 3 {
		goto c
	}
	if l2 == 345 {
		goto c
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, C, 16788629)
	a = m.M
	n = B
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	return n
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	if j != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
		w = Fn3339(m, l1, h, j, v)
		a = m.M
		b = w
		goto b
	}
	x = Fn5310(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(x+76)))
	z = Fn3358(m, y)
	a = m.M
	A = Fn3371(m, l1, h, z, 0)
	a = m.M
	b = A
	goto b
c:
	e = 0
	d = Fn5195(m)
	a = m.M
	if d == e {
		l = e
		goto h
	}
	f = Fn445(m, l0, b, l2, l3, d, i)
	a = m.M
	if f == 0 {
		g = e
		goto a
	}
	if l3 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k&1024 == 0 {
		goto e
	}
	D = Fn4280(m, f, b, l3, l4, d, base.B2i32(k&33792 == 1024), i)
	a = m.M
	if D <= -1 {
		g = e
		goto a
	}
	E = Fn3820(m, f)
	a = m.M
	g = E
a:
	Fn5196(m, d)
	a = m.M
	l = g
h:
	n = l
	goto g
e:
	F = Fn4276(m, f, b, l3, l4, d, i)
	a = m.M
	g = F
	goto a
}
func Fn5406(m *base.Module, l0 int32) int32 {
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
	if d == 19573120 {
		b = c
		goto a
	}
	if j&134217728 != 0 {
		b = c
		goto a
	}
	k = 19573120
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
func Fn5418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, f, c, q, r, s, t, h, u, v, w, x, y, z, b, d int32
	var A, B, g, e, i, C, j, k, l, n, o int32
	p = 0
	f = Fn9540(m, l1)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	if q == p {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	t = Fn3308(m, l1, f, r, s, 0)
	a = m.M
	b = t
a:
	if b == 0 {
		return 0
	}
	d = 0
	if uint32(l2+-256) < 3 {
		goto b
	}
	if l2 == 345 {
		goto b
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, B, 16788629)
	a = m.M
	l = A
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	return l
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	if h != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
		v = Fn3339(m, l1, f, h, u)
		a = m.M
		b = v
		goto a
	}
	w = Fn5310(m, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w+76)))
	y = Fn3358(m, x)
	a = m.M
	z = Fn3371(m, l1, f, y, 0)
	a = m.M
	b = z
	goto a
b:
	g = 0
	e = Fn5195(m)
	a = m.M
	if e == g {
		k = g
		goto f
	}
	i = Fn445(m, l0, b, l2, d, e, d)
	a = m.M
	if i == 0 {
		j = g
		goto g
	}
	C = Fn4276(m, i, b, d, -1, e, d)
	a = m.M
	j = C
g:
	Fn5196(m, e)
	a = m.M
	k = j
f:
	l = k
	goto e
}
func Fn5419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, h, c, s, t, u, v, j, w, x, y, z, A, B, b, k int32
	var i, C, D, e, d, f, l, E, F, G, g, n, o, p, q int32
	r = 0
	h = Fn9540(m, l1)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	if s == r {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	v = Fn3308(m, l1, h, t, u, 0)
	a = m.M
	b = v
b:
	if b == 0 {
		return 0
	}
	k = -1
	i = 0
	if uint32(l2+-256) < 3 {
		goto c
	}
	if l2 == 345 {
		goto c
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, D, 16788629)
	a = m.M
	o = C
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	return o
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	if j != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
		x = Fn3339(m, l1, h, j, w)
		a = m.M
		b = x
		goto b
	}
	y = Fn5310(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(y+76)))
	A = Fn3358(m, z)
	a = m.M
	B = Fn3371(m, l1, h, A, 0)
	a = m.M
	b = B
	goto b
c:
	e = 0
	d = Fn5195(m)
	a = m.M
	if d == e {
		n = e
		goto h
	}
	f = Fn445(m, l0, b, l2, l3, d, i)
	a = m.M
	if f == 0 {
		g = e
		goto a
	}
	if l3 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l&1024 == 0 {
		goto e
	}
	E = Fn4280(m, f, b, l3, k, d, base.B2i32(l&33792 == 1024), i)
	a = m.M
	if E <= -1 {
		g = e
		goto a
	}
	F = Fn3820(m, f)
	a = m.M
	g = F
a:
	Fn5196(m, d)
	a = m.M
	n = g
h:
	o = n
	goto g
e:
	G = Fn4276(m, f, b, l3, k, d, i)
	a = m.M
	g = G
	goto a
}
func Fn5422(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	h := m.M
	var e, b int32
	var f, c, a, d, g, i, j int64
	e = -1
	if l1 < 1 {
		b = e
	} else {
		if l2 < 1 {
			b = e
		} else {
			c = l1
			d = l2
			f = c
			a = d
			for {
				g = base.I64_rem_u_s(f, a)
				if g != 0 {
					c = a
					d = g
					f = c
					a = d
					continue
				}
				break
				break
			}
			i = base.I64_div_u_s(l2, a)
			*(*int64)(unsafe.Add(h, uint32(l0+8))) = i
			j = base.I64_div_u_s(l1, a)
			*(*int64)(unsafe.Add(h, uint32(l0))) = j
			b = 0
		}
	}
	return b
}
func Fn5426(m *base.Module, l0 int32) int64 {
	a := m.M
	var u, c, v, w, f, g, b, h, x, i, e, y, j, k, l, n int32
	var z, o, A, p, q, B, C, r, D, s, E, F int32
	var G, t, d int64
	u = m.G0
	c = u - 16
	m.G0 = c
	if l0 != 0 {
		goto e
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	d = -1
c:
	m.G0 = c + 16
	if d != -1 {
		goto a
	}
	n = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if o == n {
		p = n
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = A
f:
	if p == 0 {
		goto a
	}
	q = 0
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if r == q {
		s = q
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = D
g:
	E = Fn4470(m, s, B)
	a = m.M
	if E == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, F, 16800907)
	a = m.M
a:
	return d
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+84)))
	f = w & 16777216
	if f != 0 {
		b = l0
		goto d
	}
	g = Fn509(m, l0)
	a = m.M
	if g != 0 {
		b = g
		goto d
	}
	d = -1
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(h) {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_s(x * (1 - h&3))
	j = 0
i:
	if f != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	G = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto j
	}
	t = G
k:
	d = t
	goto c
h:
	i = 8
	e = 1
	y = Fn1805(m, b, c+i, i, e, e, e)
	a = m.M
	j = int32(uint32(y) >> 31)
	goto i
j:
	t = -1
	goto k
}
func Fn5438(m *base.Module, l0 int64) float64 {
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
func Fn5441(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	d := m.M
	var B, b int32
	var h, c, i, j, k, l, C, D, n, E, F, e, o, p, q, r int64
	var s, t, f, u, v, w, x, a, g, y, z, A, G, H, I int64
	B = m.G0
	b = B - 16
	m.G0 = b
	switch l2 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	if l0 < 0 {
		goto e
	}
	s = 1000
	t = base.I64_div_u_s(l0, s)
	a = t + base.I64_extend_i32_u(base.B2i32(l0-t*s != 0))
a:
	g = 1000000
	y = base.I64_div_s(a, g)
	z = a - y*g
	A = z >> 63
	*(*int64)(unsafe.Add(d, uint32(b+8))) = A + y
	G = A&g + z
	*(*uint32)(unsafe.Add(d, uint32(b+4))) = uint32(G)
	H = *(*int64)(unsafe.Add(d, uint32(b)+8))
	*(*int64)(unsafe.Add(d, uint32(l1))) = H
	I = int64(*(*int32)(unsafe.Add(d, uint32(b)+4)))
	*(*int64)(unsafe.Add(d, uint32(l1+8))) = I
	m.G0 = b + 16
	return 0
b:
	if l0 < 0 {
		goto f
	}
	F = base.I64_div_u_s(l0, int64(1000))
	a = F
	goto a
c:
	if l0 < 0 {
		goto g
	}
	l = 1000
	C = base.I64_div_u_s(l0, l)
	D = base.I64_rem_u_s(l0, l)
	a = C + base.I64_extend_i32_u(base.B2i32(D != 0))
	goto a
d:
	h = 1000
	c = base.I64_div_s(l0, h)
	i = l0 - c*h
	j = i >> 63
	k = i ^ j - j
	if 500 < uint64(k) {
		goto h
	}
	if c&1 == 0 {
		a = c
		goto a
	}
	if k != 500 {
		a = c
		goto a
	}
h:
	if !(l0 < 0) {
		a = c + 1
		goto a
	}
	a = c + -1
	goto a
g:
	n = 0
	E = base.I64_div_u_s(n-l0, int64(1000))
	a = n - E
	goto a
f:
	e = 0
	o = e - l0
	p = 1000
	q = base.I64_div_u_s(o, p)
	if o-q*p != e {
		goto i
	}
	r = e
j:
	a = r - q
	goto a
i:
	r = -1
	goto j
e:
	f = 0
	u = f - l0
	v = 1000
	w = base.I64_div_u_s(u, v)
	if u-w*v != f {
		goto k
	}
	x = f
l:
	a = x - w
	goto a
k:
	x = -1
	goto l
}
func Fn5443(m *base.Module, l0 int64, l1 int32, l2 int32) {
	d := m.M
	var B, b int32
	var h, c, i, j, k, l, C, D, n, E, F, e, o, p, q, r int64
	var s, t, f, u, v, w, x, a, g, y, z, A, G, H, I int64
	B = m.G0
	b = B - 16
	m.G0 = b
	switch l2 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	if l0 < 0 {
		goto e
	}
	s = 1000
	t = base.I64_div_u_s(l0, s)
	a = t + base.I64_extend_i32_u(base.B2i32(l0-t*s != 0))
a:
	g = 1000000
	y = base.I64_div_s(a, g)
	z = a - y*g
	A = z >> 63
	*(*int64)(unsafe.Add(d, uint32(b+8))) = A + y
	G = A&g + z
	*(*uint32)(unsafe.Add(d, uint32(b+4))) = uint32(G)
	H = *(*int64)(unsafe.Add(d, uint32(b)+8))
	*(*int64)(unsafe.Add(d, uint32(l1))) = H
	I = int64(*(*int32)(unsafe.Add(d, uint32(b)+4)))
	*(*int64)(unsafe.Add(d, uint32(l1+8))) = I
	m.G0 = b + 16
	return
b:
	if l0 < 0 {
		goto f
	}
	F = base.I64_div_u_s(l0, int64(1000))
	a = F
	goto a
c:
	if l0 < 0 {
		goto g
	}
	l = 1000
	C = base.I64_div_u_s(l0, l)
	D = base.I64_rem_u_s(l0, l)
	a = C + base.I64_extend_i32_u(base.B2i32(D != 0))
	goto a
d:
	h = 1000
	c = base.I64_div_s(l0, h)
	i = l0 - c*h
	j = i >> 63
	k = i ^ j - j
	if 500 < uint64(k) {
		goto h
	}
	if c&1 == 0 {
		a = c
		goto a
	}
	if k != 500 {
		a = c
		goto a
	}
h:
	if !(l0 < 0) {
		a = c + 1
		goto a
	}
	a = c + -1
	goto a
g:
	n = 0
	E = base.I64_div_u_s(n-l0, int64(1000))
	a = n - E
	goto a
f:
	e = 0
	o = e - l0
	p = 1000
	q = base.I64_div_u_s(o, p)
	if o-q*p != e {
		goto i
	}
	r = e
j:
	a = r - q
	goto a
i:
	r = -1
	goto j
e:
	f = 0
	u = f - l0
	v = 1000
	w = base.I64_div_u_s(u, v)
	if u-w*v != f {
		goto k
	}
	x = f
l:
	a = x - w
	goto a
k:
	x = -1
	goto l
}
func Fn5486(m *base.Module, l0 int32) int32 {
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
func Fn5490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, g, a int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if d != 19610276 {
		a = c
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
		if 15 < uint32(e) {
			a = c
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l1+4)))
			if f != 19610276 {
				a = c
			} else {
				g = *(*int32)(unsafe.Add(b, uint32(l1+8)))
				a = base.B2i32(uint32(g) < 16)
			}
		}
	}
	return a
}
func Fn5494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, f, g, a int32
	var d float64
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if e != 19603868 {
		a = c
	} else {
		d = *(*float64)(unsafe.Add(b, uint32(l0+8)))
		if base.F64_ne(d, d) != 0 {
			a = c
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l1+4)))
			if f != 19610276 {
				a = c
			} else {
				g = *(*int32)(unsafe.Add(b, uint32(l1+8)))
				a = base.B2i32(uint32(g) < 16)
			}
		}
	}
	return a
}
func Fn5497(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, f, g, d, a int32
	var e float64
	b = 0
	f = *(*int32)(unsafe.Add(c, uint32(l0+4)))
	if f != 19603868 {
		a = b
	} else {
		e = *(*float64)(unsafe.Add(c, uint32(l0+8)))
		if base.F64_ne(e, e) != 0 {
			a = b
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(l1+4)))
			if g != 19610276 {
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
func Fn5500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, f, g, a int32
	var d float64
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if e != 19610276 {
		a = c
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l0+8)))
		if 15 < uint32(f) {
			a = c
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(l1+4)))
			if g != 19603868 {
				a = c
			} else {
				d = *(*float64)(unsafe.Add(b, uint32(l1+8)))
				a = base.F64_eq(d, d)
			}
		}
	}
	return a
}
func Fn5503(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, e, f, g, a int32
	var d float64
	b = 0
	e = *(*int32)(unsafe.Add(c, uint32(l0+4)))
	if e != 19610276 {
		a = b
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0+8)))
		if 15 < uint32(f) {
			a = b
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(l1+4)))
			if g != 19603868 {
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
func Fn5506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, x, b, y, h, i, j, k, z, e, f, l, A int32
	var c, n, o, B, p, d, g, C, q, D, r, E, s int32
	t = *(*int32)(unsafe.Add(a, _consts[131]))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if l1 != 0 {
		goto d
	}
	Fn4503(m, 16937622, 714)
	a = m.M
b:
	p = -1
e:
	d = p
c:
	if d != -1 {
		goto f
	}
	g = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if q == g {
		r = g
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = D
g:
	if r != 0 {
		s = g
		goto h
	}
f:
	E = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	s = E
h:
	return s
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&1 == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, x, 16928100)
		a = m.M
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(b)) {
		y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		d = y * (1 - b&3)
		goto c
	}
	h = 3
	i = int32(uint32(b) >> (uint(h) % 32))
	j = b & h
	k = i<<2 + l1
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = z
	f = k + 4
	l = i + -1
i:
	if 3 < uint32(e) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	c = A | e<<30
	n = l + -1
	if 0 < n {
		e = c
		f = f + -4
		l = n
		goto i
	}
	if c < 0 {
		goto j
	}
	d = c * (1 - j)
	goto c
a:
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, B, 16800745)
	a = m.M
	goto b
j:
	if uint32(j) < 2 {
		goto a
	}
	o = -2147483648
	if c == o {
		p = o
		goto e
	}
	goto a
	goto a
}
func Fn5507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, x, b, y, h, i, j, k, z, e, f, l, A int32
	var c, n, o, B, p, d, g, C, q, D, r, E, s int32
	t = *(*int32)(unsafe.Add(a, _consts[131]))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if l0 != 0 {
		goto d
	}
	Fn4503(m, 16937622, 714)
	a = m.M
b:
	p = -1
e:
	d = p
c:
	if d != -1 {
		goto f
	}
	g = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if q == g {
		r = g
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = D
g:
	if r != 0 {
		s = g
		goto h
	}
f:
	E = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	s = E
h:
	return s
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&1 == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, x, 16928100)
		a = m.M
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(b)) {
		y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		d = y * (1 - b&3)
		goto c
	}
	h = 3
	i = int32(uint32(b) >> (uint(h) % 32))
	j = b & h
	k = i<<2 + l0
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = z
	f = k + 4
	l = i + -1
i:
	if 3 < uint32(e) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	c = A | e<<30
	n = l + -1
	if 0 < n {
		e = c
		f = f + -4
		l = n
		goto i
	}
	if c < 0 {
		goto j
	}
	d = c * (1 - j)
	goto c
a:
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, B, 16800745)
	a = m.M
	goto b
j:
	if uint32(j) < 2 {
		goto a
	}
	o = -2147483648
	if c == o {
		p = o
		goto e
	}
	goto a
	goto a
}
func Fn5508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, x, b, y, h, i, j, k, z, e, f, l, A int32
	var c, n, o, B, p, d, g, C, q, D, r, E, s int32
	t = *(*int32)(unsafe.Add(a, _consts[132]))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if l1 != 0 {
		goto d
	}
	Fn4503(m, 16937622, 714)
	a = m.M
b:
	p = -1
e:
	d = p
c:
	if d != -1 {
		goto f
	}
	g = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if q == g {
		r = g
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = D
g:
	if r != 0 {
		s = g
		goto h
	}
f:
	E = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	s = E
h:
	return s
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&1 == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, x, 16928100)
		a = m.M
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(b)) {
		y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		d = y * (1 - b&3)
		goto c
	}
	h = 3
	i = int32(uint32(b) >> (uint(h) % 32))
	j = b & h
	k = i<<2 + l1
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = z
	f = k + 4
	l = i + -1
i:
	if 3 < uint32(e) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	c = A | e<<30
	n = l + -1
	if 0 < n {
		e = c
		f = f + -4
		l = n
		goto i
	}
	if c < 0 {
		goto j
	}
	d = c * (1 - j)
	goto c
a:
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, B, 16800745)
	a = m.M
	goto b
j:
	if uint32(j) < 2 {
		goto a
	}
	o = -2147483648
	if c == o {
		p = o
		goto e
	}
	goto a
	goto a
}
func Fn5509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, x, b, y, h, i, j, k, z, e, f, l, A int32
	var c, n, o, B, p, d, g, C, q, D, r, E, s int32
	t = *(*int32)(unsafe.Add(a, _consts[132]))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if l0 != 0 {
		goto d
	}
	Fn4503(m, 16937622, 714)
	a = m.M
b:
	p = -1
e:
	d = p
c:
	if d != -1 {
		goto f
	}
	g = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if q == g {
		r = g
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = D
g:
	if r != 0 {
		s = g
		goto h
	}
f:
	E = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	s = E
h:
	return s
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&1 == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, x, 16928100)
		a = m.M
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(b)) {
		y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		d = y * (1 - b&3)
		goto c
	}
	h = 3
	i = int32(uint32(b) >> (uint(h) % 32))
	j = b & h
	k = i<<2 + l0
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = z
	f = k + 4
	l = i + -1
i:
	if 3 < uint32(e) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	c = A | e<<30
	n = l + -1
	if 0 < n {
		e = c
		f = f + -4
		l = n
		goto i
	}
	if c < 0 {
		goto j
	}
	d = c * (1 - j)
	goto c
a:
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, B, 16800745)
	a = m.M
	goto b
j:
	if uint32(j) < 2 {
		goto a
	}
	o = -2147483648
	if c == o {
		p = o
		goto e
	}
	goto a
	goto a
}
func Fn5510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, x, b, y, h, i, j, k, z, e, f, l, A int32
	var c, n, o, B, p, d, g, C, q, D, r, E, s int32
	t = *(*int32)(unsafe.Add(a, _consts[133]))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if l1 != 0 {
		goto d
	}
	Fn4503(m, 16937622, 714)
	a = m.M
b:
	p = -1
e:
	d = p
c:
	if d != -1 {
		goto f
	}
	g = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if q == g {
		r = g
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = D
g:
	if r != 0 {
		s = g
		goto h
	}
f:
	E = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	s = E
h:
	return s
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&1 == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, x, 16928100)
		a = m.M
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(b)) {
		y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		d = y * (1 - b&3)
		goto c
	}
	h = 3
	i = int32(uint32(b) >> (uint(h) % 32))
	j = b & h
	k = i<<2 + l1
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = z
	f = k + 4
	l = i + -1
i:
	if 3 < uint32(e) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	c = A | e<<30
	n = l + -1
	if 0 < n {
		e = c
		f = f + -4
		l = n
		goto i
	}
	if c < 0 {
		goto j
	}
	d = c * (1 - j)
	goto c
a:
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, B, 16800745)
	a = m.M
	goto b
j:
	if uint32(j) < 2 {
		goto a
	}
	o = -2147483648
	if c == o {
		p = o
		goto e
	}
	goto a
	goto a
}
func Fn5511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, x, b, y, h, i, j, k, z, e, f, l, A int32
	var c, n, o, B, p, d, g, C, q, D, r, E, s int32
	t = *(*int32)(unsafe.Add(a, _consts[133]))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if l0 != 0 {
		goto d
	}
	Fn4503(m, 16937622, 714)
	a = m.M
b:
	p = -1
e:
	d = p
c:
	if d != -1 {
		goto f
	}
	g = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if q == g {
		r = g
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = D
g:
	if r != 0 {
		s = g
		goto h
	}
f:
	E = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	s = E
h:
	return s
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&1 == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, x, 16928100)
		a = m.M
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(b)) {
		y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		d = y * (1 - b&3)
		goto c
	}
	h = 3
	i = int32(uint32(b) >> (uint(h) % 32))
	j = b & h
	k = i<<2 + l0
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = z
	f = k + 4
	l = i + -1
i:
	if 3 < uint32(e) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	c = A | e<<30
	n = l + -1
	if 0 < n {
		e = c
		f = f + -4
		l = n
		goto i
	}
	if c < 0 {
		goto j
	}
	d = c * (1 - j)
	goto c
a:
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, B, 16800745)
	a = m.M
	goto b
j:
	if uint32(j) < 2 {
		goto a
	}
	o = -2147483648
	if c == o {
		p = o
		goto e
	}
	goto a
	goto a
}
func Fn5518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	b = l0 + d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if e&16 == 0 {
		c = b
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		g = *(*int32)(unsafe.Add(a, uint32(f+20)))
		h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		c = b + (g*h+3)&-4
	}
	return c
}
func Fn5523(m *base.Module, l0 int32) int32 {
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
	Fn3245(m, e)
	a = m.M
	l = Fn3325(m, e, 16979516, b)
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
func Fn5546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, b, k, l, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+52))))
	if e&2 != 0 {
		c = 1
	} else {
		f = 0
		g = *(*int32)(unsafe.Add(a, _consts[134]))
		Fn4467(m, g, l1)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = *(*int32)(unsafe.Add(a, uint32(l2)))
		j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		b = 1
		k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		Fn4518(m, h, i, j+b, k, l+b)
		a = m.M
		c = f
	}
	return c
}
func Fn5555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, A, c, i, B, C, D, k, l, d, E, n, o, F, p int32
	var G, q, r, H, s, t, u, I, e, v, w, x, f, g, j, y int32
	var z int32
	_ = H
	b = Fn1785(m, l1)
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
	if i == 19614240 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if B&536870912 != 0 {
		goto a
	}
	C = Fn2866(m, i, 19614240)
	a = m.M
	if C != 0 {
		goto a
	}
	Fn4503(m, 16937485, 2568)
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
	Fn2323(m, b)
	a = m.M
e:
	return j
a:
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if D != 19646544 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if k != -1 {
		u = k
		goto f
	}
g:
	l = Fn2347(m, b)
	a = m.M
	if l != -1 {
		u = l
		goto f
	}
	d = Fn4477(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if E == n {
		goto h
	}
	Fn4456(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	j = -1
	goto d
f:
	I = Fn1934(m, h, b, u, c+12)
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
	if o != 19614240 {
		goto j
	}
	q = 17017318
	r = n
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	H = Fn4454(m, r, q, c)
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
	Fn2323(m, d)
	a = m.M
	goto b
j:
	F = Fn2866(m, o, 19614240)
	a = m.M
	if F != 0 {
		goto l
	}
	p = 17017359
m:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	q = p
	r = G
	goto k
l:
	p = 17017318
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
func Fn5560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if f == 19634640 {
		goto b
	}
	if f == 19635216 {
		goto b
	}
	r = Fn2866(m, f, 19634640)
	a = m.M
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = Fn2866(m, s, 19635216)
	a = m.M
	if t != 0 {
		goto b
	}
	Fn4503(m, 16937459, 3069)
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
	y = Fn5561(m, l0, l2)
	a = m.M
	p = y
	goto d
b:
	u = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if u != 19646544 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if h != -1 {
		n = h
		goto e
	}
g:
	i = Fn2347(m, l2)
	a = m.M
	if i != -1 {
		n = i
		goto e
	}
	d = Fn4477(m)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d+4)))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if v == j {
		goto h
	}
	Fn4456(m, d)
	a = m.M
	b = -1
	goto a
e:
	x = Fn2663(m, e, l2, n, c+12)
	a = m.M
	b = x
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	w = Fn4454(m, j, 17017394, c)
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
	Fn2323(m, d)
	a = m.M
	b = g
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o + 1
	return l2
}
func Fn5578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, d, c, g, h, i int32
	e = m.G0
	b = e - 16
	m.G0 = b
	if l2 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		f = m.G0
		d = 16
		c = f - d
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		g = *(*int32)(unsafe.Add(a, _consts[30]))
		Fn5580(m, 19721924, g, 17033524, b)
		a = m.M
		m.G0 = c + d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+3840)))
	i = Fn2031(m, h, l1, 19619644)
	a = m.M
	m.G0 = b + 16
	return i >> 31
}
func Fn5579(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	e = *(*int32)(unsafe.Add(b, _consts[30]))
	Fn5580(m, 19721924, e, l0, l1)
	b = m.M
	m.G0 = a + c
	return
}
func Fn5583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[2]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	f = Fn5582(m, e, l0, l1, l2)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn5590(m *base.Module) {
	a := m.M
	var e, f, g, h, i, j, k, c, b, l, d, n, o int32
	_, _, _ = h, k, l
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[135]))
	if f == e {
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[136]))
		h = Fn5057(m, g, -1, 0)
		a = m.M
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[135]))
		k = Fn9472(m, j)
		a = m.M
		c = *(*int32)(unsafe.Add(a, _consts[136]))
		b = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		l = base.B2i32(b == 1)
		if b == 1 {
			d = i
		} else {
			d = b
		}
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
		if b == 1 {
		} else {
			Fn5083(m, c)
			a = m.M
		}
		n = *(*int32)(unsafe.Add(a, _consts[136]))
		Fn2578(m, n)
		a = m.M
		o = 0
		*(*int32)(unsafe.Add(a, _consts[135])) = o
	}
	return
}
func Fn5600(m *base.Module) int32 {
	a := m.M
	var r, s, h, c, t, u, v, w, x, e, y, z, i, A, d, B int32
	var C, j, k, f, D, l, E, F, G, g, n, o, b, p, q int32
	_ = x
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = m.G0
	h = 16
	c = s - h
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&h != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 19705912
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = Fn4454(m, w, 17030080, c)
	a = m.M
	b = v
a:
	m.G0 = c + 16
	if b == 0 {
		goto c
	}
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
	return b
d:
	e = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	i = *(*int32)(unsafe.Add(a, uint32(z+3840)))
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
b:
	f = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if f == 0 {
		b = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(r+8)))
	l = *(*int32)(unsafe.Add(a, uint32(D+3840)))
	if l != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4467(m, E, 16899179)
	a = m.M
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		b = e
		goto a
	}
	Fn2323(m, g)
	a = m.M
	b = e
	goto a
e:
	A = Fn1954(m, i, 19705912, c+12)
	a = m.M
	if A < 0 {
		b = e
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&32 != 0 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
	goto b
f:
	F = Fn1964(m, l, 19705912, f)
	a = m.M
	if F != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = G
	goto a
}
func Fn5612(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, p, c, q, i, r, s, t, u, v, g, e, w, j, x, y int32
	var z, A, B, h, k, d, l, b, C, n, o int32
	_, _ = v, B
	f = 19948368
	p = m.G0
	c = p - 32
	m.G0 = c
	q = Fn2836(m, f)
	a = m.M
	i = Fn1956(m, q, 19716948)
	a = m.M
	if i != 0 {
		goto d
	}
	r = Fn4469(m)
	a = m.M
	if r != 0 {
		b = 0
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(c))) = 19716948
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn4454(m, u, 16834592, c)
	a = m.M
	b = t
a:
	m.G0 = c + 32
	if b == 0 {
		goto b
	}
	C = Fn5604(m, l0, b)
	a = m.M
	if C <= -1 {
		goto e
	}
	return b
b:
	return 0
d:
	g = 0
	e = Fn1792(m, i)
	a = m.M
	if e < g {
		b = g
		goto a
	}
	w = Fn2836(m, f)
	a = m.M
	j = Fn1956(m, w, 19716980)
	a = m.M
	if j != 0 {
		goto f
	}
	x = Fn4469(m)
	a = m.M
	if x != 0 {
		b = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 19716980
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = Fn4454(m, A, 16834592, c+16)
	a = m.M
	b = z
	goto a
f:
	h = 0
	k = Fn1792(m, j)
	a = m.M
	if k < h {
		b = h
		goto a
	}
	d = Fn4590(m, f, e)
	a = m.M
	if d == 0 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = k
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	if e == 0 {
		goto c
	}
	l = e << 2
	if l == 0 {
		goto c
	}
	base.MemoryFill(m, d+16, int32(0), l)
c:
	b = d
	goto a
e:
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
	goto b
}
func Fn5618(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	e = *(*int32)(unsafe.Add(b, _consts[29]))
	Fn5580(m, 19721980, e, l0, l1)
	b = m.M
	m.G0 = a + c
	return
}
func Fn5619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, g, h, y, z, b, i, A, c, B, C, D, E, F, G int32
	var H, I, l, J, K, L, N, d, j, f, n, o, k, p, q, r int32
	var O, e, s, t, u, v int32
	_, _, _ = F, N, O
	w = 0
	x = m.G0
	g = x - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1
	h = 19721980
	y = *(*int32)(unsafe.Add(a, _consts[29]))
	z = m.G0
	b = z - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	A = Fn4461(m, i)
	a = m.M
	c = Fn3324(m, l0, l1)
	a = m.M
	if c == w {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[139]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = Fn4454(m, E, 17030080, b)
	a = m.M
	k = D
d:
	p = 1
	q = k
f:
	Fn4460(m, i)
	a = m.M
	r = Fn3381(m, c)
	a = m.M
	if r == 0 {
		goto g
	}
	O = Fn9493(m, r, y)
	a = m.M
g:
	if p != 0 {
		goto b
	}
	e = q
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	Fn4451(m, i, A)
	a = m.M
	m.G0 = b + 32
	m.G0 = g + 16
	return
e:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	l = *(*int32)(unsafe.Add(a, uint32(I+3840)))
	if l == 0 {
		J = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, J, 16899179)
		a = m.M
		k = G
		goto d
	}
	K = Fn1954(m, l, h, b+24)
	a = m.M
	if K != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	L = *(*int32)(unsafe.Add(a, _consts[39]))
	N = Fn4454(m, L, 16946412, b+16)
	a = m.M
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		k = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = 0
	f = Fn920(m, 19724252, b+24, -2147483646, j)
	a = m.M
	if f == j {
		p = j
		q = d
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		e = d
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		e = d
		goto c
	}
	Fn2323(m, f)
	a = m.M
	e = d
	goto c
}
func Fn5621(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, g, h, y, z, b, i, A, c, B, C, D, E, F, G int32
	var H, I, l, J, K, L, N, d, j, f, n, o, k, p, q, r int32
	var O, e, s, t, u, v int32
	_, _, _ = F, N, O
	w = 0
	x = m.G0
	g = x - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1
	h = 19721924
	y = *(*int32)(unsafe.Add(a, _consts[30]))
	z = m.G0
	b = z - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	A = Fn4461(m, i)
	a = m.M
	c = Fn3324(m, l0, l1)
	a = m.M
	if c == w {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[140]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = Fn4454(m, E, 17030080, b)
	a = m.M
	k = D
d:
	p = 1
	q = k
f:
	Fn4460(m, i)
	a = m.M
	r = Fn3381(m, c)
	a = m.M
	if r == 0 {
		goto g
	}
	O = Fn9493(m, r, y)
	a = m.M
g:
	if p != 0 {
		goto b
	}
	e = q
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	Fn4451(m, i, A)
	a = m.M
	m.G0 = b + 32
	m.G0 = g + 16
	return
e:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	l = *(*int32)(unsafe.Add(a, uint32(I+3840)))
	if l == 0 {
		J = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, J, 16899179)
		a = m.M
		k = G
		goto d
	}
	K = Fn1954(m, l, h, b+24)
	a = m.M
	if K != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	L = *(*int32)(unsafe.Add(a, _consts[39]))
	N = Fn4454(m, L, 16946412, b+16)
	a = m.M
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		k = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = 0
	f = Fn920(m, 19724252, b+24, -2147483646, j)
	a = m.M
	if f == j {
		p = j
		q = d
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		e = d
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		e = d
		goto c
	}
	Fn2323(m, f)
	a = m.M
	e = d
	goto c
}
func Fn5634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h int32
	_ = f
	if uint32(l2) < 2 {
		goto a
	}
	b = 0
	d = Fn4626(m, 16792227, l2, b, 1)
	a = m.M
	if d == b {
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 19619644
d:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[141]))
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4458(m, h, g, c)
	a = m.M
b:
	return 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = e
	goto d
}
func Fn5648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, i, j, c, k, l, d int32
	_ = k
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&16 != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
		if l&3 != 0 {
			d = 19571608
		} else {
			d = 19571624
		}
		return d
	}
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if l1 != 19619644 {
		i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		j = *(*int32)(unsafe.Add(a, uint32(i+12)))
		c = j
	} else {
		c = 16896318
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(b))) = 16928720
	k = Fn4454(m, h, 16823403, b)
	a = m.M
	m.G0 = b + 16
	return 0
}
func Fn5653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, c, o, I, J, f, K, p, L, q, N, r, h, s, t int32
	var O, P, u, i, v, w, d, l, x, Q, R, g, S, y, T, z int32
	var U, A, j, B, C, D, V, W, E, k, F, G, e, n int32
	H = 0
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if l1 != 19619644 {
		goto f
	}
	c = 0
	o = -1
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = Fn5581(m, I, 16901921, c, c)
	a = m.M
	if J < c {
		d = o
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+8)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[142]))))
	if K == 4 {
		goto g
	}
	p = 0
	L = Fn5066(m, f+114052, 1889, p)
	a = m.M
	if L < p {
		d = o
		goto a
	}
g:
	Fn5327(m, f)
	a = m.M
	q = b + 72
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	r = b + 80
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = 0
	O = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143]))) = 0 - base.B2i32(N != t) + O
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	if P != 0 {
		goto h
	}
	u = t
i:
	i = Fn4952(m, 6, u)
	a = m.M
	Fn5328(m, f)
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
	Fn2323(m, h)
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
	n = 19619644
	goto d
f:
	l = 0
	x = -1
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = Fn5581(m, Q, 16901921, l, l)
	a = m.M
	if R < l {
		e = x
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[142]))))
	if S == 4 {
		goto j
	}
	y = 0
	T = Fn5066(m, g+114052, 1889, y)
	a = m.M
	if T < y {
		e = x
		goto b
	}
j:
	Fn5327(m, g)
	a = m.M
	z = b + 72
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 1944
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
	V = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[143]))) = 1 - base.B2i32(U != D) + V
	*(*int32)(unsafe.Add(a, uint32(A))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	if W != 0 {
		goto k
	}
	E = D
l:
	k = Fn4952(m, 6, E)
	a = m.M
	Fn5328(m, g)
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
	Fn2323(m, j)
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
func Fn5658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, d, e, ab, f, u, ac, ad, g, ae, v, af, w, ag, x, l int32
	var y, z, ah, ai, A, B, aj, o, C, D, ak, al, p, E, am, F int32
	var G, an, b, H, I, h, q, ao, i, J, ap, aq, j, ar, K, as int32
	var L, at, N, n, O, P, Q, au, av, R, S, aw, r, T, U, ax int32
	var ay, s, V, az, W, X, aA, c, Y, Z, k, t int32
	aa = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if l1 != 19619644 {
		goto h
	}
	e = 0
	ab = m.G0
	f = ab - 16
	m.G0 = f
	u = -1
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = Fn5581(m, ac, 16913276, e, e)
	a = m.M
	if ad < e {
		h = u
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[144]))))
	if ae == 4 {
		goto i
	}
	v = 0
	af = Fn5066(m, g+114053, 1895, v)
	a = m.M
	if af < v {
		h = u
		goto c
	}
i:
	Fn5327(m, g)
	a = m.M
	w = d + 76
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	x = d + 84
	l = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	z = 0
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[145]))) = 0 - base.B2i32(ag != z) + ah
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	if ai != 0 {
		goto j
	}
	A = z
k:
	B = Fn4952(m, 7, A)
	a = m.M
	if B != 0 {
		b = B
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	if aj != 0 {
		goto l
	}
	b = 0
a:
	Fn5328(m, g)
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
	Fn2323(m, l)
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
	t = 19619644
	goto f
h:
	q = 0
	ao = m.G0
	i = ao - 16
	m.G0 = i
	J = -1
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = Fn5581(m, ap, 16913276, q, q)
	a = m.M
	if aq < q {
		k = J
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[144]))))
	if ar == 4 {
		goto m
	}
	K = 0
	as = Fn5066(m, j+114053, 1895, K)
	a = m.M
	if as < K {
		k = J
		goto d
	}
m:
	Fn5327(m, j)
	a = m.M
	L = d + 76
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 1945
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
	au = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[145]))) = 1 - base.B2i32(at != Q) + au
	*(*int32)(unsafe.Add(a, uint32(N))) = l1
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	if av != 0 {
		goto n
	}
	R = Q
o:
	S = Fn4952(m, 7, R)
	a = m.M
	if S != 0 {
		c = S
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	if aw != 0 {
		goto p
	}
	c = 0
b:
	Fn5328(m, j)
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
	Fn2323(m, n)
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
	am = Fn4954(m, E, 7, f+12)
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
	an = Fn4953(m, E, 7, G)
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
	az = Fn4954(m, V, 7, i+12)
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
	aA = Fn4953(m, V, 7, X)
	a = m.M
	c = aA
	goto b
}
func Fn5677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, d, o, e, f, g, p, q, h, r, i int32
	var s, t int32
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(j+3880)))
	switch k {
	case 0:
		b = 16870388
		c = Fn9540(m, b)
		a = m.M
		if -1 < c {
			d = 0
			o = Fn3308(m, b, c, 1, d, d)
			a = m.M
			e = o
		} else {
			l = 0
			n = *(*int32)(unsafe.Add(a, _consts[15]))
			Fn4467(m, n, 16876201)
			a = m.M
			e = l
		}
		return e
	case 1:
		f = 16868997
		g = Fn9540(m, f)
		a = m.M
		if -1 < g {
			h = 0
			r = Fn3308(m, f, g, 1, h, h)
			a = m.M
			i = r
		} else {
			p = 0
			q = *(*int32)(unsafe.Add(a, _consts[15]))
			Fn4467(m, q, 16876201)
			a = m.M
			i = p
		}
		return i
	default:
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, t, 16910567)
		a = m.M
		return s
	}
}
func Fn5681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, c, k, b, l, d, e, f, n, g, h int32
	i = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 64424509440
	k = *(*int32)(unsafe.Add(a, _consts[146]))
	b = Fn3373(m, 16978997)
	a = m.M
	if b != 0 {
		d = Fn5374(m, k, b, i, c+8)
		a = m.M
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
		if d != 0 {
			g = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < g {
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = h
				if h != 0 {
				} else {
					Fn2323(m, d)
					a = m.M
				}
			}
		} else {
			n = *(*int32)(unsafe.Add(a, _consts[2]))
			Fn5378(m, n, 1)
			a = m.M
		}
	} else {
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn5378(m, l, 1)
		a = m.M
	}
	m.G0 = c + 16
	return 19619644
}
func Fn5691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[111]))
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = 1
	q = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if q != 0 {
		goto d
	}
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(r)
d:
	g = 19666336
	s = Fn9331(m, g)
	a = m.M
	t = Fn9332(m, g, 19551284)
	a = m.M
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = g
c:
	f = -1
	u = Fn9329(m, b+8)
	a = m.M
	if u != 0 {
		e = f
		goto a
	}
	v = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if h == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+8)))
	i = *(*int32)(unsafe.Add(a, uint32(w+3712)))
	if i == 0 {
		goto b
	}
	x = Fn9330(m, b+8, i)
	a = m.M
	if x == 0 {
		goto b
	}
	y = Fn9326(m, b+8)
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
	d = Fn9577(m, 8)
	a = m.M
	if d == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l1
	j = b + 8
	z = Fn9568(m, b+44, j, 2008, d)
	a = m.M
	A = Fn9326(m, j)
	a = m.M
	if z != 0 {
		Fn9580(m, d)
		a = m.M
		e = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	e = 0
	goto a
}
func Fn5694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, b, o, p, q, g, r, s, f, t, u, h, v, i int32
	var w, x, d, j, y, z, A, e, B, k int32
	_, _, _ = r, x, z
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[111]))
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = 1
	p = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if p != 0 {
		goto d
	}
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(q)
d:
	g = 19666336
	r = Fn9331(m, g)
	a = m.M
	s = Fn9332(m, g, 19551284)
	a = m.M
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = g
c:
	f = -1
	t = Fn9329(m, b+8)
	a = m.M
	if t != 0 {
		e = f
		goto a
	}
	u = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if h == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(h+8)))
	i = *(*int32)(unsafe.Add(a, uint32(v+3712)))
	if i == 0 {
		goto b
	}
	w = Fn9330(m, b+8, i)
	a = m.M
	if w == 0 {
		goto b
	}
	x = Fn9326(m, b+8)
	a = m.M
	e = f
a:
	m.G0 = b + 48
	if e != 0 {
		k = -1
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = B
e:
	m.G0 = c + 16
	return k
b:
	d = Fn9577(m, 8)
	a = m.M
	if d == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l1
	j = b + 8
	y = Fn9568(m, b+44, j, 2008, d)
	a = m.M
	z = Fn9326(m, j)
	a = m.M
	if y != 0 {
		Fn9580(m, d)
		a = m.M
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = A
	e = 0
	goto a
}
func Fn5726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	b = 0
a:
	return b
}
func Fn5746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, g, c, h, j, b, d, k, l, n, e int32
	f = 0
	i = m.G0
	g = 16
	c = i - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16851468
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16873368
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16784116
	*(*int32)(unsafe.Add(a, uint32(c))) = 16897457
	h = 16943676
	j = m.G0
	b = j - g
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
			k = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
			if d != 1 {
				n = Fn5128(m, b+8, b+4, 0, d)
				a = m.M
				e = n
			} else {
				l = Fn5127(m, b+8, b+4)
				a = m.M
				e = l
			}
		} else {
			e = 19619644
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn5749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, o, p, q, c, e, r, b, s, h, i, t, u, j, k int32
	var l, v, w, d, n, x int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f != -1 {
		n = f
		goto a
	}
	g = 12
	o = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	p = *(*int32)(unsafe.Add(a, uint32(o+g)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	c = q & -2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = m.G0
	b = r - 32
	m.G0 = b
	if -1 < e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+44)))
	d = s
b:
	m.G0 = b + 32
	if 0 <= d {
		n = d
		goto a
	}
	return 19619644
a:
	x = Fn1784(m, n)
	a = m.M
	return x
c:
	h = *(*int32)(unsafe.Add(a, uint32(c+112)))
	if h == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+68)))
	if i != 0 {
		t = Fn4947(m, c, i, int32(uint32(e)>>1))
		a = m.M
		d = t
		goto b
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	u = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	j = *(*int32)(unsafe.Add(a, uint32(c+92)))
	k = j + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = 8
	v = *(*int32)(unsafe.Add(a, uint32(j+l)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + v
	w = Fn990(m, e, b+l)
	a = m.M
	d = w
	goto b
}
func Fn5811(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, d, f int32
	b = l0 + -4
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = int32(1) << (uint(c) % 32)
	if c < 8 {
		e = *(*int32)(unsafe.Add(a, _consts[7]))
		d = e + c<<2
		f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147]))) = b
		return
	}
	Fn2582(m, b)
	a = m.M
	return
}
func Fn5816(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, b, i, j, o, p, f, q, k, r, s, c, g, t, u int32
	var h, v, w, d, x, y, l int32
	_ = x
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, e)
	a = m.M
	n = m.G0
	b = n - 32
	m.G0 = b
	i = Fn9199(m, l0, b+8)
	a = m.M
	if i != 0 {
		f = i
		goto a
	}
	j = 59
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o != 2 {
		f = j
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if p&36 != 0 {
		f = j
		goto a
	}
	k = 1
b:
	m.G0 = b + 32
	if e != 0 {
		goto c
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = f
	k = q
	goto b
d:
	if k != 0 {
		goto e
	}
	return 19619644
c:
	Fn5299(m, e)
	a = m.M
	goto d
e:
	r = *(*int32)(unsafe.Add(a, _consts[148]))
	if r != 0 {
		return 19697868
	}
	s = m.G0
	c = s - 16
	m.G0 = c
	g = Fn9399(m, 14)
	a = m.M
	if g == 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t != 0 {
		goto g
	}
f:
	u = Fn2583(m, 17480116)
	a = m.M
	d = u
h:
	if d != 0 {
		goto i
	}
j:
	x = Fn4493(m)
	a = m.M
	l = 0
k:
	m.G0 = c + 16
	return l
i:
	y = Fn3305(m, d, -1)
	a = m.M
	Fn2578(m, d)
	a = m.M
	l = y
	goto k
g:
	h = 0
	v = Fn5818(m, g, c+12, h, h, 2)
	a = m.M
	if v < h {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = w
	goto h
}
func Fn5823(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = *(*int32)(unsafe.Add(a, _consts[148]))
	if F < 1 {
		goto e
	}
	G = Fn9540(m, l0)
	a = m.M
	H = Fn3394(m, l0, G, i, l1, d, r)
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
	J = Fn5818(m, l0, i, l1, d, r)
	a = m.M
	g = J
	goto a
e:
	s = *(*int32)(unsafe.Add(a, _consts[149]))
	if s != -1 {
		u = s
		goto i
	}
	t = Fn5820(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[149])) = t
	u = t
i:
	if u == 0 {
		goto h
	}
	I = Fn9540(m, l0)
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
	b = Fn2575(m, w<<2)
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
	Fn2578(m, b)
	a = m.M
	if l1 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
s:
	g = -2
	goto a
}
func Fn5824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, C, e, i, q, D, E, r, s, t, u, v, f, b, j, g int32
	var w, k, l, h, n, o, x, y, z, F, A, p, c, G, B int32
	d = 0
	C = m.G0
	e = C - 16
	m.G0 = e
	i = e + 12
	q = 2
	D = *(*int32)(unsafe.Add(a, _consts[148]))
	if D < 1 {
		goto e
	}
	E = Fn3396(m, l0, i, l1, d, d, q)
	a = m.M
	c = E
a:
	if l1 == 0 {
		goto c
	}
	if c == -2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
c:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	if c != 0 {
		goto f
	}
	B = G
g:
	return B
b:
	c = p
	goto a
d:
	Fn2582(m, b)
	a = m.M
	if l1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
h:
	p = -2
	goto b
i:
	F = Fn5827(m, l0, i, l1, d, d, q)
	a = m.M
	p = F
	goto b
e:
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	if r != -1 {
		t = r
		goto j
	}
	s = Fn5820(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[149])) = s
	t = s
j:
	if t == 0 {
		goto i
	}
	u = 1
	switch u {
	case 0:
		goto k
	case 1:
		v = u
	default:
		p = -3
		goto b
	}
l:
	f = Fn9555(m, l0)
	a = m.M
	b = Fn2579(m, f+1)
	a = m.M
	if b != 0 {
		goto m
	}
	c = -1
	goto a
k:
	v = 0
	goto l
m:
	if f == 0 {
		y = b
		goto n
	}
	if v != 0 {
		goto o
	}
	j = l0
	g = 0
p:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 127 < w {
		A = g
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(w)
	k = g + 1
	if f != k {
		j = j + 4
		g = k
		goto p
	}
	x = k
q:
	y = b + x
n:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	c = z
	goto a
o:
	l = l0
	h = 0
r:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n < 128 {
		goto s
	}
	if n&2147483520 != 56448 {
		A = h
		goto d
	}
s:
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(n)
	o = h + 1
	if f != o {
		l = l + 4
		h = o
		goto r
	}
	x = o
	goto q
f:
	B = 0
	goto g
}
func Fn5833(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	if b != -1 {
		goto g
	}
	i = 0
	q = *(*int32)(unsafe.Add(a, _consts[150]))
	r = Fn4495(m, q, i, i)
	a = m.M
	j = -1
h:
	m.G0 = d + 16
	return j
g:
	j = (b ^ -1) & 1
	goto h
f:
	*(*int32)(unsafe.Add(a, _consts[17])) = 58
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 4
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Fn9200(m, l0, p&4095)
	a = m.M
	if h != 0 {
		goto i
	}
	b = 0
	goto a
d:
	g = Fn9199(m, l0, c+8)
	a = m.M
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = g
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
	*(*int32)(unsafe.Add(a, _consts[17])) = h
	goto b
}
func Fn5844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, f, g, j, a, d, h, k, c, l, i int32
	e = 2147483647
	if uint32(l2) < uint32(e) {
		goto b
	}
	f = e
a:
	g = 0
	*(*int32)(unsafe.Add(b, _consts[17])) = g
	j = m.G0
	a = j - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	d = Fn9213(m, l0, a+8, 1, a+4)
	b = m.M
	if d == g {
		goto c
	}
	if d == 76 {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(b, _consts[17])) = h
	c = -1
f:
	m.G0 = a + 16
	if -1 < c {
		goto g
	}
	l = *(*int32)(unsafe.Add(b, _consts[17]))
	if l == 27 {
		goto a
	}
g:
	if c < 0 {
		goto h
	}
	i = c
i:
	return i
b:
	f = l2
	goto a
c:
	k = *(*int32)(unsafe.Add(b, uint32(a)+4))
	c = k
	goto f
d:
	h = 8
	goto e
h:
	i = -1
	goto i
}
func Fn5850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, e, f, g, d, b int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 47 {
		b = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if f != 47 {
			b = 1
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			if g == 47 {
				d = 1
			} else {
				d = 2
			}
			b = d
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return
}
func Fn5857(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	d = -1
a:
	m.G0 = b + 176
	if -1 < d {
		y = f
		goto e
	}
	x = 0
	F = *(*int32)(unsafe.Add(a, _consts[150]))
	G = Fn4495(m, F, x, x)
	a = m.M
	y = -1
e:
	m.G0 = c + 16
	return y
d:
	r = Fn9199(m, l0, b+80)
	a = m.M
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = r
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
	j = Fn9224(m, g, b+16, 2, b+12)
	a = m.M
	if j != h {
		*(*int32)(unsafe.Add(a, _consts[17])) = j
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
	*(*int32)(unsafe.Add(a, _consts[17])) = o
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
	w = Fn9200(m, l0, v)
	a = m.M
	if w == 0 {
		d = t
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = w
	d = -1
	goto a
j:
	u = s
	goto k
}
func Fn5881(m *base.Module, l0 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s, t, u, v, e int32
	var d, f, w, x, g, y, z, A, B, C, D, E, h, F, G int32
	var H, I int64
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 2 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = 19851664
	l = *(*int32)(unsafe.Add(a, _consts[152]))
	Fn2553(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[152])) = k
	c = 0
	n = *(*int32)(unsafe.Add(a, _consts[153]))
	Fn2553(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[153])) = c
	o = *(*int32)(unsafe.Add(a, _consts[154]))
	Fn2553(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[154])) = c
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	Fn2553(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[155])) = c
	q = *(*int32)(unsafe.Add(a, _consts[156]))
	Fn2553(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[156])) = c
	r = *(*int32)(unsafe.Add(a, _consts[157]))
	Fn2553(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[157])) = c
	s = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn2553(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[158])) = c
	t = *(*int32)(unsafe.Add(a, _consts[159]))
	Fn2553(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[159])) = c
	u = *(*int32)(unsafe.Add(a, _consts[160]))
	Fn2553(m, u)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[160])) = 0
	v = *(*int32)(unsafe.Add(a, _consts[161]))
	if v < 1 {
		goto b
	}
	e = 0
	d = e
	f = e
c:
	w = *(*int32)(unsafe.Add(a, _consts[162]))
	x = *(*int32)(unsafe.Add(a, uint32(w+d)))
	Fn2553(m, x)
	a = m.M
	g = f + 1
	y = *(*int32)(unsafe.Add(a, _consts[161]))
	if g < y {
		d = d + 4
		f = g
		goto c
	}
b:
	z = *(*int32)(unsafe.Add(a, _consts[162]))
	Fn2553(m, z)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[161])) = 0
	Fn5270(m, 19665168)
	a = m.M
	A = 0
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(A)
a:
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	switch B + -1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	Fn5229(m, 16806656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = *(*int32)(unsafe.Add(a, _consts[30]))
	E = Fn9480(m, D)
	a = m.M
	h = 1
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn5228(m, E, h, F, G, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9315(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, q, b, f, g, h, r, s, t, u, v, i, j, d, e int32
	var w, x, k int32
	var y, l, z, A, B, C, D, n, o, E, F int64
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	q = m.G0
	b = q - 400
	m.G0 = b
	Fn5208(m, b+24)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f != 0 {
		e = f
		goto a
	}
	g = b + 360
	Fn5185(m, g)
	a = m.M
	Fn5217(m, b+56, g, c)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	l = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	h = base.I32_wrap_i64(l)
	if h != 0 {
		e = h
		goto a
	}
	Fn4880(m, b+56)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if r == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn4893(m, b+40, b+56, s, t)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i != 0 {
		d = i
		goto b
	}
	Fn5222(m, b+40, b+56)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	n = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	j = base.I32_wrap_i64(n)
	if j != 0 {
		d = j
		goto b
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	d = 0
b:
	Fn4878(m, b+56)
	a = m.M
	e = d
a:
	switch e {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn5881(m, b+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = c + 16
	return k
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Fn4894(m, b+40, b+56, u, v)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	goto e
c:
	m.G0 = b + 400
	goto h
f:
	x = Fn5872(m)
	a = m.M
	k = x
	goto c
g:
	Fn4815(m)
	a = m.M
	Fn5161(m)
	a = m.M
	Fn4876(m)
	a = m.M
	Fn5209(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = w
	goto c
}
func Fn5883(m *base.Module) int32 {
	b := m.M
	var d, a, e, f, g, c int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = Fn5392(m, a+12)
	b = m.M
	if e == 0 {
		g = *(*int32)(unsafe.Add(b, _consts[2]))
		Fn5378(m, g, 1)
		b = m.M
		c = 1
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(a)+12))
		c = f
	}
	m.G0 = a + 16
	return c
}
func Fn5888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, d, n, e, o, f, g, p, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn1789(m, l1, b+12)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		c = j
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, l, 16788227)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	if c != -1 {
		g = c
		goto b
	}
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if e == d {
		f = d
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = o
c:
	if f != 0 {
		h = d
		goto d
	}
	g = -1
b:
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(p+3736))) = g
	h = 19619644
d:
	return h
}
func Fn5925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5941(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, i, j, d, e, b, f, g int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19619052 {
		goto b
	}
	h = Fn2866(m, c, 19619052)
	a = m.M
	if h != 0 {
		goto b
	}
	i = Fn4492(m)
	a = m.M
	d = 0
c:
	e = d + 4
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = j
	goto c
}
func Fn5942(m *base.Module, l0 int32) {
	a := m.M
	var c, h, i, j, d, e, b, f, g int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19619052 {
		goto b
	}
	h = Fn2866(m, c, 19619052)
	a = m.M
	if h != 0 {
		goto b
	}
	i = Fn4492(m)
	a = m.M
	d = 0
c:
	e = d + 4
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = j
	goto c
}
func Fn6010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var d, a, b, e, f, g, h, i, j, c int32
	d = 0
	if l2 < 1 {
		c = d
		goto a
	}
	a = l0
	b = l1
	e = l2
b:
	f = int32(*(*uint8)(unsafe.Add(k, uint32(a))))
	g = int32(*(*uint8)(unsafe.Add(k, uint32(b))))
	if f != g {
		goto c
	}
	h = 1
	i = e + -1
	if i == 0 {
		c = d
		goto a
	}
	a = a + h
	b = b + h
	e = i
	goto b
a:
	return c
c:
	if base.I32_extend8_s(f) < base.I32_extend8_s(g) {
		goto d
	}
	j = 1
e:
	c = j
	goto a
d:
	j = -1
	goto e
}
func Fn6013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var d, a, b, e, f, g, h, i, j, c int32
	d = 0
	if l2 < 1 {
		c = d
		goto a
	}
	a = l0
	b = l1
	e = l2
b:
	f = int32(*(*uint8)(unsafe.Add(k, uint32(a))))
	g = int32(*(*uint8)(unsafe.Add(k, uint32(b))))
	if f != g {
		goto c
	}
	h = 1
	i = e + -1
	if i == 0 {
		c = d
		goto a
	}
	a = a + h
	b = b + h
	e = i
	goto b
a:
	return c
c:
	if uint32(f) < uint32(g) {
		goto d
	}
	j = 1
e:
	c = j
	goto a
d:
	j = -1
	goto e
}
func Fn6016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var d, a, b, e, f, g, h, i, j, c int32
	d = 0
	if l2 < 1 {
		c = d
		goto a
	}
	a = l0
	b = l1
	e = l2
b:
	f = *(*int32)(unsafe.Add(k, uint32(a)))
	g = *(*int32)(unsafe.Add(k, uint32(b)))
	if f != g {
		goto c
	}
	h = 4
	i = e + -1
	if i == 0 {
		c = d
		goto a
	}
	a = a + h
	b = b + h
	e = i
	goto b
a:
	return c
c:
	if f < g {
		goto d
	}
	j = 1
e:
	c = j
	goto a
d:
	j = -1
	goto e
}
func Fn6019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var d, a, b, e, f, g, h, i, j, c int32
	d = 0
	if l2 < 1 {
		c = d
		goto a
	}
	a = l0
	b = l1
	e = l2
b:
	f = *(*int32)(unsafe.Add(k, uint32(a)))
	g = *(*int32)(unsafe.Add(k, uint32(b)))
	if f != g {
		goto c
	}
	h = 4
	i = e + -1
	if i == 0 {
		c = d
		goto a
	}
	a = a + h
	b = b + h
	e = i
	goto b
a:
	return c
c:
	if uint32(f) < uint32(g) {
		goto d
	}
	j = 1
e:
	c = j
	goto a
d:
	j = -1
	goto e
}
func Fn6022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var d, a, b, e, f, g, h, i, j, c int32
	d = 0
	if l2 < 1 {
		c = d
		goto a
	}
	a = l0
	b = l1
	e = l2
b:
	f = int32(*(*uint16)(unsafe.Add(k, uint32(a))))
	g = int32(*(*uint16)(unsafe.Add(k, uint32(b))))
	if f != g {
		goto c
	}
	h = 2
	i = e + -1
	if i == 0 {
		c = d
		goto a
	}
	a = a + h
	b = b + h
	e = i
	goto b
a:
	return c
c:
	if base.I32_extend16_s(f) < base.I32_extend16_s(g) {
		goto d
	}
	j = 1
e:
	c = j
	goto a
d:
	j = -1
	goto e
}
func Fn6025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var d, a, b, e, f, g, h, i, j, c int32
	d = 0
	if l2 < 1 {
		c = d
		goto a
	}
	a = l0
	b = l1
	e = l2
b:
	f = int32(*(*uint16)(unsafe.Add(k, uint32(a))))
	g = int32(*(*uint16)(unsafe.Add(k, uint32(b))))
	if f != g {
		goto c
	}
	h = 2
	i = e + -1
	if i == 0 {
		c = d
		goto a
	}
	a = a + h
	b = b + h
	e = i
	goto b
a:
	return c
c:
	if uint32(f) < uint32(g) {
		goto d
	}
	j = 1
e:
	c = j
	goto a
d:
	j = -1
	goto e
}
func Fn6028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var d, a, b, e, f, g, h, i, j, c int32
	d = 0
	if l2 < 1 {
		c = d
		goto a
	}
	a = l0
	b = l1
	e = l2
b:
	f = *(*int32)(unsafe.Add(k, uint32(a)))
	g = *(*int32)(unsafe.Add(k, uint32(b)))
	if f != g {
		goto c
	}
	h = 4
	i = e + -1
	if i == 0 {
		c = d
		goto a
	}
	a = a + h
	b = b + h
	e = i
	goto b
a:
	return c
c:
	if f < g {
		goto d
	}
	j = 1
e:
	c = j
	goto a
d:
	j = -1
	goto e
}
func Fn6031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var d, a, b, e, f, g, h, i, j, c int32
	d = 0
	if l2 < 1 {
		c = d
		goto a
	}
	a = l0
	b = l1
	e = l2
b:
	f = *(*int32)(unsafe.Add(k, uint32(a)))
	g = *(*int32)(unsafe.Add(k, uint32(b)))
	if f != g {
		goto c
	}
	h = 4
	i = e + -1
	if i == 0 {
		c = d
		goto a
	}
	a = a + h
	b = b + h
	e = i
	goto b
a:
	return c
c:
	if uint32(f) < uint32(g) {
		goto d
	}
	j = 1
e:
	c = j
	goto a
d:
	j = -1
	goto e
}
func Fn6034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var d, a, b, e, f, g, h, i, j, c int32
	d = 0
	if l2 < 1 {
		c = d
		goto a
	}
	a = l0
	b = l1
	e = l2
b:
	f = *(*int32)(unsafe.Add(k, uint32(a)))
	g = *(*int32)(unsafe.Add(k, uint32(b)))
	if f != g {
		goto c
	}
	h = 4
	i = e + -1
	if i == 0 {
		c = d
		goto a
	}
	a = a + h
	b = b + h
	e = i
	goto b
a:
	return c
c:
	if f < g {
		goto d
	}
	j = 1
e:
	c = j
	goto a
d:
	j = -1
	goto e
}
func Fn6037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var d, a, b, e, f, g, h, i, j, c int32
	d = 0
	if l2 < 1 {
		c = d
		goto a
	}
	a = l0
	b = l1
	e = l2
b:
	f = *(*int32)(unsafe.Add(k, uint32(a)))
	g = *(*int32)(unsafe.Add(k, uint32(b)))
	if f != g {
		goto c
	}
	h = 4
	i = e + -1
	if i == 0 {
		c = d
		goto a
	}
	a = a + h
	b = b + h
	e = i
	goto b
a:
	return c
c:
	if uint32(f) < uint32(g) {
		goto d
	}
	j = 1
e:
	c = j
	goto a
d:
	j = -1
	goto e
}
func Fn6040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var d, a, b, e, f, g, h, c int32
	var i, j int64
	d = 0
	if l2 < 1 {
		c = d
		goto a
	}
	a = l0
	b = l1
	e = l2
b:
	i = *(*int64)(unsafe.Add(k, uint32(a)))
	j = *(*int64)(unsafe.Add(k, uint32(b)))
	if i != j {
		goto c
	}
	f = 8
	g = e + -1
	if g == 0 {
		c = d
		goto a
	}
	a = a + f
	b = b + f
	e = g
	goto b
a:
	return c
c:
	if i < j {
		goto d
	}
	h = 1
e:
	c = h
	goto a
d:
	h = -1
	goto e
}
func Fn6043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	k := m.M
	var d, a, b, e, f, g, h, c int32
	var i, j int64
	d = 0
	if l2 < 1 {
		c = d
		goto a
	}
	a = l0
	b = l1
	e = l2
b:
	i = *(*int64)(unsafe.Add(k, uint32(a)))
	j = *(*int64)(unsafe.Add(k, uint32(b)))
	if i != j {
		goto c
	}
	f = 8
	g = e + -1
	if g == 0 {
		c = d
		goto a
	}
	a = a + f
	b = b + f
	e = g
	goto b
a:
	return c
c:
	if uint64(i) < uint64(j) {
		goto d
	}
	h = 1
e:
	c = h
	goto a
d:
	h = -1
	goto e
}
func Fn6068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	if l1 < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < b {
		goto b
	}
a:
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, d, 16906053)
	a = m.M
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = *(*int32)(unsafe.Add(a, uint32(e+8)))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return g
}
func Fn6096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, l, i, n, f, b, o, p, q, r, s, c, j, t, k, e int32
	var g, d, u, v int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = base.I32_div_s(int32(2147483647), i)
	if n < h {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = i * h
	if -1 < b {
		goto d
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, p, 16883995)
	a = m.M
	d = o
a:
	return d
c:
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = Fn1228(m, u)
	a = m.M
	return v
d:
	if f == 0 {
		goto e
	}
	if b == 1 {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		d = q*24 + 19690980
		goto a
	}
e:
	if b == 0 {
		d = 19690960
		goto a
	}
	if !(uint32(b) < 2147483631) {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4467(m, s, 16905618)
		a = m.M
		d = r
		goto a
	}
	c = Fn2589(m, b+17)
	a = m.M
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = j + 1
g:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b+16))) = uint8(t)
	e = c
h:
	if f == 0 {
		g = e
		goto b
	}
	if b == 0 {
		g = e
		goto b
	}
	base.MemoryCopy(m, e+16, f, b)
	d = e
	goto a
b:
	d = g
	goto a
f:
	k = Fn4493(m)
	a = m.M
	if k != 0 {
		e = k
		goto h
	}
	g = 0
	goto b
}
func Fn6102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn6107(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	g = Fn2866(m, d, 19619052)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4492(m)
	a = m.M
	c = 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn6108(m *base.Module, l0 int32) {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	g = Fn2866(m, d, 19619052)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4492(m)
	a = m.M
	c = 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn6122(m *base.Module, l0 int32) {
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
		y = *(*int32)(unsafe.Add(a, _consts[7]))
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
		H = *(*int32)(unsafe.Add(a, _consts[7]))
		q = H + 3824
		I = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = I + -1
	}
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	r = J + 3752
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = s + -1
	}
	Fn2592(m, l0+(k<<17>>31-base.B2i32(k&24 != 0))<<3)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
	} else {
		u = t + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = u
		if u != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn6123(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = l0 + 28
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
	return 0
}
func Fn6124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
func Fn6130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, e, i int32
	_ = i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(h+12)))
	d = Fn9547(m, c, 46)
	a = m.M
	if d != 0 {
		e = d + 1
	} else {
		e = c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = Fn4454(m, g, 16821287, b)
	a = m.M
	m.G0 = b + 16
	return 0
}
func Fn6185(m *base.Module, l0 int32) {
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
		O = *(*int32)(unsafe.Add(a, _consts[7]))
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
				Fn2323(m, f)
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
				Fn2323(m, g)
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
				Fn2323(m, h)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn6194(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, e, c, h, l, b, n, d, o, p, q, r, s, i, t, j int32
	var u, v, k, w, f int32
	_, _ = s, w
	g = 0
	e = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if uint32(h) <= uint32(e) {
		f = g
		goto a
	}
	if uint32(e) < uint32(h+-16384) {
		f = g
		goto a
	}
	l = m.G0
	b = l - 112
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if uint32(b) < uint32(n) {
		goto b
	}
	d = c + 44
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o != 0 {
		j = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	p = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	q = base.I32_div_s(p-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, _consts[89]))
	s = Fn4459(m, c, r, 16832682, b+16)
	a = m.M
	i = -1
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + i
	j = i
c:
	m.G0 = b + 112
	f = base.B2i32(j != 0)
a:
	m.G0 = e
	return f
b:
	u = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	v = base.I32_div_s(u-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	k = b + 32
	w = Fn9512(m, k, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6196(m *base.Module, l0 int32) {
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
		O = *(*int32)(unsafe.Add(a, _consts[7]))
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
				Fn2323(m, f)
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
				Fn2323(m, g)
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
				Fn2323(m, h)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn6217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, c, d int32
	_ = f
	e = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	f = Fn6236(m, e, 2370, 0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		if d != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	Fn2582(m, l0)
	a = m.M
	return 0
}
func Fn6234(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, i, d, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		g = l0
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		b = c
		for {
			i = *(*int32)(unsafe.Add(a, uint32(b)))
			if uint32(h) < uint32(i) {
				d = 4
			} else {
				d = 8
			}
			e = b + d
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if f != 0 {
				b = f
				continue
			}
			break
			break
		}
		g = e
	}
	*(*int64)(unsafe.Add(a, uint32(l1+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	return
}
func Fn6236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, f, c, g, d, e int32
	a = l0
a:
	if a != 0 {
		goto b
	}
	return 0
c:
	return e
b:
	f = *(*int32)(unsafe.Add(b, uint32(a+4)))
	c = Fn6236(m, f, l1, l2)
	b = m.M
	if c != 0 {
		e = c
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(a+8)))
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	b = m.M
	if d == 0 {
		a = g
		goto a
	}
	e = d
d:
	goto c
}
func Fn6271(m *base.Module) int32 {
	a := m.M
	var g, e, c, h, i, n, b, o, d, p, q, r, s, t, j, u int32
	var k, v, w, l, x, f int32
	_, _ = t, x
	g = 0
	e = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if uint32(h) <= uint32(e) {
		f = g
		goto a
	}
	if uint32(e) < uint32(h+-16384) {
		f = g
		goto a
	}
	i = 16796835
	n = m.G0
	b = n - 112
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if uint32(b) < uint32(o) {
		goto b
	}
	d = c + 44
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		k = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	q = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	r = base.I32_div_s(q-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int32)(unsafe.Add(a, _consts[89]))
	t = Fn4459(m, c, s, 16832682, b+16)
	a = m.M
	j = -1
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u + j
	k = j
c:
	m.G0 = b + 112
	f = base.B2i32(k != 0)
a:
	m.G0 = e
	return f
b:
	v = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	w = base.I32_div_s(v-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	l = b + 32
	x = Fn9512(m, l, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	_ = e
	c = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	b = Fn2581(m, c, l2+1)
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
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	e = Fn1228(m, d)
	a = m.M
	return -1
}
func Fn6319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn6320(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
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
	return 0
}
func Fn6326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn6327(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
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
	return 0
}
func Fn6332(m *base.Module, l0 int32) {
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
		p = *(*int32)(unsafe.Add(a, _consts[7]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
	s = Fn6333(m, l0)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn6342(m *base.Module, l0 int32) {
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
		p = *(*int32)(unsafe.Add(a, _consts[7]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
	s = Fn6343(m, l0)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn6355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e int32
	if l3 != 0 {
		goto b
	}
	if l4 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if b == 0 {
		goto a
	}
b:
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, d, 16803372)
	a = m.M
	return c
a:
	e = Fn6365(m, l0, l1, 0, 19619644)
	a = m.M
	return e
}
func Fn6372(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, c, d int32
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(base.B2i32(l1 != b))
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*uint8)(unsafe.Add(a, uint32(e+8))) = uint8(base.B2i32(l2 != b))
	if l1 == b {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
	}
	return
}
func Fn6382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, g, h, c, d, i, e, f int32
	if uint32(l2) < 2 {
		goto a
	}
	a = 0
	g = Fn4626(m, 16930975, l2, a, 1)
	b = m.M
	if g == a {
		f = a
		goto b
	}
a:
	if l2 < 1 {
		c = 19619644
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = h
c:
	d = 0
	i = Fn6379(m, l0, c)
	b = m.M
	if i < d {
		goto d
	}
	e = 19619644
e:
	f = e
b:
	return f
d:
	e = d
	goto e
}
func Fn6408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn6409(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = l0 + 20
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
	return 0
}
func Fn6418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, t, u, v, w, n, i, o, b, x, y, f, g, z, A, d int32
	var B, p, h, q, c, C, r, j, k, s, e int32
	_, _ = B, C
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if l == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, u, 16923935)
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
	e = b<<4 + 19674560
a:
	return e
c:
	if 1073741823 < uint32(b) {
		goto d
	}
	y = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == y {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = A + -1
	Fn2386(m, g)
	a = m.M
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	q = 8
	*(*int32)(unsafe.Add(a, uint32(h+q))) = q
	e = h
	goto a
d:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto g
	}
	C = Fn4493(m)
	a = m.M
	e = 0
	goto a
e:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		B = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = p + 1
h:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = r + 1
i:
	Fn2386(m, c)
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
func Fn6425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, b, c, h, i, j, k, l, d, n, o int32
	_ = k
	e = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&8 == 0 {
		goto a
	}
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c+87))))
	if h&8 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn4454(m, j, 16920993, b)
	a = m.M
	d = -1
c:
	m.G0 = b + 16
	if d == 1 {
		goto d
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, n, 16983398)
	a = m.M
	return -1
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o)
	return 0
b:
	l = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	d = l
	goto c
}
func Fn6432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = base.I32_wrap_i64(b)<<4 + 19674560
a:
	return d
b:
	if 2147483646 < uint64(b+1073741823) {
		goto c
	}
	D = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = F + -1
	Fn2386(m, g)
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
	i = Fn1781(m, n)
	a = m.M
	if i != 0 {
		goto h
	}
	d = 0
	goto a
d:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		G = Fn4493(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < s {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = s + 1
i:
	Fn2386(m, c)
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
func Fn6439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b float64
	var c, f, d, g, e, h, i int32
	b = Fn1450(m, l2)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto a
	}
	c = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	d = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if d == c {
		e = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = g
b:
	if e != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn4467(m, h, 16799968)
		a = m.M
		return -1
	}
a:
	i = Fn1462(m, b, l1, 1)
	a = m.M
	return i
}
func Fn6441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b float64
	var f, l, g, n, h, o, p, i, d, q, r, s, j int32
	var c, k, e float32
	b = Fn1450(m, l2)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto c
	}
	f = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if g == f {
		h = f
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = n
d:
	if h != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn4467(m, o, 16799968)
		a = m.M
		return -1
	}
c:
	c = base.F32_demote_f64(b)
	if base.F64_eq(base.F64_abs(b), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto a
	}
	if base.F32_ne(base.F32_abs(c), math.Float32frombits(uint32(0x7f800000))) != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, p, 16800417)
	a = m.M
	j = -1
e:
	return j
a:
	if base.F64_eq(b, b) != 0 {
		e = c
		goto b
	}
	if base.I64_reinterpret_f64(b)&2251799813685248 != 0 {
		e = c
		goto b
	}
	i = base.I32_reinterpret_f32(c)
	if i&4194303 != 0 {
		goto f
	}
	k = c
g:
	e = k
b:
	d = base.I32_reinterpret_f32(e)
	*(*uint8)(unsafe.Add(a, uint32(l1+0))) = uint8(d)
	q = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(q)
	r = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l1+2))) = uint8(r)
	s = int32(uint32(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l1+3))) = uint8(s)
	j = 0
	goto e
f:
	k = base.F32_reinterpret_i32(i & -4194305)
	goto g
}
func Fn6443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c float64
	var d, g, e, h, f, i int32
	var b, j, k, l, n, o, p, q int64
	c = Fn1450(m, l2)
	a = m.M
	if base.F64_ne(c, float64(-1)) != 0 {
		goto a
	}
	d = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if e == d {
		f = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = h
b:
	if f != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn4467(m, i, 16799968)
		a = m.M
		return -1
	}
a:
	b = base.I64_reinterpret_f64(c)
	*(*uint8)(unsafe.Add(a, uint32(l1+0))) = uint8(b)
	j = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(j)
	k = int64(uint64(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l1+2))) = uint8(k)
	l = int64(uint64(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l1+3))) = uint8(l)
	n = int64(uint64(b) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(l1+4))) = uint8(n)
	o = int64(uint64(b) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(l1+5))) = uint8(o)
	p = int64(uint64(b) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(l1+6))) = uint8(p)
	q = int64(uint64(b) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(l1+7))) = uint8(q)
	return 0
}
func Fn6444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, _consts[2]))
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
	y = *(*int32)(unsafe.Add(a, _consts[2]))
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
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	if i == A {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165]))) = C + -1
	b = i
b:
	Fn2386(m, b)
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
	f = Fn2589(m, 24)
	a = m.M
	if f == 0 {
		D = Fn4493(m)
		a = m.M
		v = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19579228
	u = *(*int32)(unsafe.Add(a, _consts[164]))
	if 1073741823 < u {
		b = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = u + 1
	b = f
	goto b
}
func Fn6446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g float64
	var h, q, i, r, j, k, s, l, t, n, u, c, e, v, w, d int32
	var x, o, b, p int32
	f = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(f, float64(-1)) != 0 {
		goto b
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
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
	s = *(*int32)(unsafe.Add(a, _consts[2]))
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
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	if e == u {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165]))) = w + -1
	b = e
a:
	Fn2386(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+16))) = g
	*(*float64)(unsafe.Add(a, uint32(b+8))) = f
	p = b
g:
	return p
f:
	d = Fn2589(m, 24)
	a = m.M
	if d == 0 {
		x = Fn4493(m)
		a = m.M
		p = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19579228
	o = *(*int32)(unsafe.Add(a, _consts[164]))
	if 1073741823 < o {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = o + 1
	b = d
	goto a
}
func Fn6453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = base.I32_wrap_i64(b)<<4 + 19674560
a:
	return d
b:
	if 2147483646 < uint64(b+1073741823) {
		goto c
	}
	D = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = F + -1
	Fn2386(m, g)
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
	i = Fn1781(m, n)
	a = m.M
	if i != 0 {
		goto h
	}
	d = 0
	goto a
d:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		G = Fn4493(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < s {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = s + 1
i:
	Fn2386(m, c)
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
func Fn6458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b float64
	var c, f, d, g, e, h, i int32
	b = Fn1450(m, l2)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto a
	}
	c = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	d = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if d == c {
		e = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = g
b:
	if e != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn4467(m, h, 16799968)
		a = m.M
		return -1
	}
a:
	i = Fn1462(m, b, l1, 0)
	a = m.M
	return i
}
func Fn6460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b float64
	var f, n, g, o, h, p, q, i, d, r, s, t, j, k int32
	var c, l, e float32
	b = Fn1450(m, l2)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto c
	}
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if g == f {
		h = f
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = o
d:
	if h != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn4467(m, p, 16799968)
		a = m.M
		return -1
	}
c:
	c = base.F32_demote_f64(b)
	if base.F64_eq(base.F64_abs(b), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto a
	}
	if base.F32_ne(base.F32_abs(c), math.Float32frombits(uint32(0x7f800000))) != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, q, 16800417)
	a = m.M
	j = -1
e:
	return j
a:
	if base.F64_eq(b, b) != 0 {
		e = c
		goto b
	}
	if base.I64_reinterpret_f64(b)&2251799813685248 != 0 {
		e = c
		goto b
	}
	i = base.I32_reinterpret_f32(c)
	if i&4194303 != 0 {
		goto f
	}
	l = c
g:
	e = l
b:
	d = base.I32_reinterpret_f32(e)
	*(*uint8)(unsafe.Add(a, uint32(l1+3))) = uint8(d)
	r = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l1+2))) = uint8(r)
	s = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(s)
	k = 0
	t = int32(uint32(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l1+k))) = uint8(t)
	j = k
	goto e
f:
	l = base.F32_reinterpret_i32(i & -4194305)
	goto g
}
func Fn6462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c float64
	var d, h, e, i, f, j, g int32
	var b, k, l, n, o, p, q, r int64
	c = Fn1450(m, l2)
	a = m.M
	if base.F64_ne(c, float64(-1)) != 0 {
		goto a
	}
	d = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if e == d {
		f = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = i
b:
	if f != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn4467(m, j, 16799968)
		a = m.M
		return -1
	}
a:
	b = base.I64_reinterpret_f64(c)
	*(*uint8)(unsafe.Add(a, uint32(l1+7))) = uint8(b)
	k = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l1+6))) = uint8(k)
	l = int64(uint64(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l1+5))) = uint8(l)
	n = int64(uint64(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l1+4))) = uint8(n)
	o = int64(uint64(b) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(l1+3))) = uint8(o)
	p = int64(uint64(b) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(l1+2))) = uint8(p)
	g = 0
	q = int64(uint64(b) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(q)
	r = int64(uint64(b) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(r)
	return g
}
func Fn6490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b float64
	var c, f, d, g, e, h, i int32
	b = Fn1450(m, l2)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto a
	}
	c = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	d = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if d == c {
		e = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = g
b:
	if e != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn4467(m, h, 16799968)
		a = m.M
		return -1
	}
a:
	i = Fn1462(m, b, l1, 1)
	a = m.M
	return i
}
func Fn6492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b float64
	var f, l, g, n, h, o, p, i, d, q, r, s, j int32
	var c, k, e float32
	b = Fn1450(m, l2)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto c
	}
	f = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if g == f {
		h = f
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = n
d:
	if h != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn4467(m, o, 16799968)
		a = m.M
		return -1
	}
c:
	c = base.F32_demote_f64(b)
	if base.F64_eq(base.F64_abs(b), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto a
	}
	if base.F32_ne(base.F32_abs(c), math.Float32frombits(uint32(0x7f800000))) != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, p, 16800417)
	a = m.M
	j = -1
e:
	return j
a:
	if base.F64_eq(b, b) != 0 {
		e = c
		goto b
	}
	if base.I64_reinterpret_f64(b)&2251799813685248 != 0 {
		e = c
		goto b
	}
	i = base.I32_reinterpret_f32(c)
	if i&4194303 != 0 {
		goto f
	}
	k = c
g:
	e = k
b:
	d = base.I32_reinterpret_f32(e)
	*(*uint8)(unsafe.Add(a, uint32(l1+0))) = uint8(d)
	q = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(q)
	r = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l1+2))) = uint8(r)
	s = int32(uint32(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l1+3))) = uint8(s)
	j = 0
	goto e
f:
	k = base.F32_reinterpret_i32(i & -4194305)
	goto g
}
func Fn6494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b float64
	var c, f, d, g, e, h int32
	b = Fn1450(m, l2)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto a
	}
	c = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	d = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if d == c {
		e = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = g
b:
	if e != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn4467(m, h, 16799968)
		a = m.M
		return -1
	}
a:
	*(*float64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn6518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn6539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, d, i, j, e, f, k, l, n, b int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn2344(m, g, h, 2)
	a = m.M
	if c < 1 {
		b = c
	} else {
		d = 4
		i = *(*int32)(unsafe.Add(a, uint32(l0+d)))
		j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
		e = Fn2344(m, i, j, 2)
		a = m.M
		if e < 1 {
			b = e
		} else {
			f = 8
			k = *(*int32)(unsafe.Add(a, uint32(l0+f)))
			l = *(*int32)(unsafe.Add(a, uint32(l1+f)))
			n = Fn2344(m, k, l, 2)
			a = m.M
			b = n
		}
	}
	return b
}
func Fn6561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, u, i, l, f float64
	var j, v, n, w, o, x, p, d, y, g, k, z, A, h, B, q int32
	var e, r, s int32
	var t int64
	b = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto c
	}
	j = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if n == j {
		o = j
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = w
d:
	if o != 0 {
		s = j
		goto e
	}
c:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = x
	t = base.I64_reinterpret_f64(b)
	p = base.I32_wrap_i64(int64(uint64(t) >> 32))
	d = p & 2147483647
	if uint32(d) < 2146435072 {
		goto f
	}
	f = base.F64_add(base.F64_div(float64(1), b), base.F64_convert_i32_s(1-int32(uint32(p)>>30)&2))
a:
	y = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	if k == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = A + -1
	e = k
b:
	Fn2386(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e+8))) = f
	r = e
h:
	s = r
e:
	return s
f:
	if 1072365567 < uint32(d) {
		goto i
	}
	if 1043333119 < uint32(d) {
		goto j
	}
	f = base.F64_mul(base.F64_add(base.F64_mul(b, float64(8)), base.F64_mul(b, float64(1.0270333367641007))), float64(0.125))
	goto a
i:
	if 1075314687 < uint32(d) {
		i = float64(1)
		goto k
	}
	u = Fn9423(m, d, b)
	a = m.M
	i = base.F64_sub(float64(1), u)
k:
	if t < 0 {
		goto l
	}
	l = i
m:
	f = l
	goto a
j:
	c = base.F64_mul(b, b)
	f = base.F64_add(base.F64_mul(b, base.F64_div(base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-2.3763016656650163e-05)), float64(-0.005770270296489442))), float64(-0.02848174957559851))), float64(-0.3250421072470015))), float64(0.12837916709551256)), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-3.960228278775368e-06)), float64(0.00013249473800432164))), float64(0.005081306281875766))), float64(0.0650222499887673))), float64(0.39791722395915535))), float64(1)))), b)
	goto a
l:
	l = base.F64_neg(i)
	goto m
g:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		B = Fn4493(m)
		a = m.M
		r = B
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19603868
	q = *(*int32)(unsafe.Add(a, _consts[166]))
	if 1073741823 < q {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = q + 1
	e = h
	goto b
}
func Fn6562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, l, n, o, p, d float64
	var j, w, q, x, r, y, s, e, z, g, k, A, B, h, C, t int32
	var f, u, v int32
	var i int64
	b = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto c
	}
	j = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if q == j {
		r = j
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = x
d:
	if r != 0 {
		v = j
		goto e
	}
c:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = y
	i = base.I64_reinterpret_f64(b)
	s = base.I32_wrap_i64(int64(uint64(i) >> 32))
	e = s & 2147483647
	if uint32(e) < 2146435072 {
		goto f
	}
	d = base.F64_add(base.F64_div(float64(1), b), base.F64_convert_i32_u(int32(uint32(s)>>30)&2))
a:
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	if k == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = B + -1
	f = k
b:
	Fn2386(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = d
	u = f
h:
	v = u
e:
	return v
f:
	if 1072365567 < uint32(e) {
		goto i
	}
	if 1013972991 < uint32(e) {
		goto j
	}
	d = base.F64_sub(float64(1), b)
	goto a
i:
	if 1077673983 < uint32(e) {
		goto k
	}
	n = Fn9423(m, e, b)
	a = m.M
	if -1 < i {
		goto l
	}
	o = base.F64_sub(float64(2), n)
m:
	d = o
	goto a
j:
	c = base.F64_mul(b, b)
	l = base.F64_div(base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-2.3763016656650163e-05)), float64(-0.005770270296489442))), float64(-0.02848174957559851))), float64(-0.3250421072470015))), float64(0.12837916709551256)), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-3.960228278775368e-06)), float64(0.00013249473800432164))), float64(0.005081306281875766))), float64(0.0650222499887673))), float64(0.39791722395915535))), float64(1)))
	if i < 0 {
		goto n
	}
	if 1070596095 < uint32(e) {
		goto o
	}
n:
	d = base.F64_sub(float64(1), base.F64_add(base.F64_mul(b, l), b))
	goto a
o:
	d = base.F64_sub(float64(0.5), base.F64_add(base.F64_mul(b, l), base.F64_add(b, float64(-0.5))))
	goto a
k:
	if -1 < i {
		goto p
	}
	p = float64(2)
q:
	d = p
	goto a
l:
	o = n
	goto m
p:
	p = float64(0)
	goto q
g:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		C = Fn4493(m)
		a = m.M
		u = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19603868
	t = *(*int32)(unsafe.Add(a, _consts[166]))
	if 1073741823 < t {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = t + 1
	f = h
	goto b
}
func Fn6633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, e, p, c, f, g, q, d, r, h, s, i, j, k int32
	var t, u int64
	var v, w, x, l, n float64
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
	l = *(*float64)(unsafe.Add(a, uint32(b)+8))
	n = *(*float64)(unsafe.Add(a, uint32(b)))
	d = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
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
func Fn6679(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	g = Fn2866(m, d, 19619052)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4492(m)
	a = m.M
	c = 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn6680(m *base.Module, l0 int32) {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	g = Fn2866(m, d, 19619052)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4492(m)
	a = m.M
	c = 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn6682(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, o, p, q, h, e, f, r, d, i, s, t, j, u, v, k int32
	var w, x, y, z, b, c, A, l, n int32
	_, _ = p, y
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 19619052 {
		goto c
	}
	o = Fn2866(m, g, 19619052)
	a = m.M
	if o != 0 {
		goto c
	}
	p = Fn4492(m)
	a = m.M
	h = 0
e:
	e = 0
	f = Fn2882(m, e, 19871252, e, l0, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	r = m.G0
	d = r - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19619052 {
		goto d
	}
	s = Fn2866(m, i, 19619052)
	a = m.M
	if s != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, t, 16899825)
	a = m.M
	b = -1
a:
	m.G0 = d + 16
	if 0 <= b {
		goto f
	}
	return -1
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = q
	goto e
f:
	c = Fn1784(m, 2048)
	a = m.M
	A = Fn5134(m, l0, 16969488, c)
	a = m.M
	if c == 0 {
		goto b
	}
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
	return A >> 31
d:
	if f != 0 {
		goto g
	}
	j = -1
	u = Fn4469(m)
	a = m.M
	if u != 0 {
		b = j
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, v, 16965334)
	a = m.M
	b = j
	goto a
g:
	k = Fn2277(m, l0)
	a = m.M
	if k == 0 {
		w = *(*int32)(unsafe.Add(a, _consts[14]))
		x = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = x
		y = Fn4454(m, w, 16940840, d)
		a = m.M
		b = -1
		goto a
	}
	z = Fn2031(m, k, 16894792, f)
	a = m.M
	b = z
	goto a
}
func Fn6693(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	g = Fn2866(m, d, 19619052)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4492(m)
	a = m.M
	c = 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn6694(m *base.Module, l0 int32) {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	g = Fn2866(m, d, 19619052)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4492(m)
	a = m.M
	c = 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn6696(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, o, p, q, h, e, f, r, d, i, s, t, j, u, v, k int32
	var w, x, y, z, b, c, A, l, n int32
	_, _ = p, y
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 19619052 {
		goto c
	}
	o = Fn2866(m, g, 19619052)
	a = m.M
	if o != 0 {
		goto c
	}
	p = Fn4492(m)
	a = m.M
	h = 0
e:
	e = 0
	f = Fn2882(m, e, 19871716, e, l0, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	r = m.G0
	d = r - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19619052 {
		goto d
	}
	s = Fn2866(m, i, 19619052)
	a = m.M
	if s != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, t, 16899825)
	a = m.M
	b = -1
a:
	m.G0 = d + 16
	if 0 <= b {
		goto f
	}
	return -1
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = q
	goto e
f:
	c = Fn1784(m, 2048)
	a = m.M
	A = Fn5134(m, l0, 16969488, c)
	a = m.M
	if c == 0 {
		goto b
	}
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
	return A >> 31
d:
	if f != 0 {
		goto g
	}
	j = -1
	u = Fn4469(m)
	a = m.M
	if u != 0 {
		b = j
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, v, 16965334)
	a = m.M
	b = j
	goto a
g:
	k = Fn2277(m, l0)
	a = m.M
	if k == 0 {
		w = *(*int32)(unsafe.Add(a, _consts[14]))
		x = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = x
		y = Fn4454(m, w, 16940840, d)
		a = m.M
		b = -1
		goto a
	}
	z = Fn2031(m, k, 16894851, f)
	a = m.M
	b = z
	goto a
}
func Fn6753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6757(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c != 1 {
		goto c
	}
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9580(m, f)
	a = m.M
	Fn9580(m, e)
	a = m.M
	Fn9580(m, d)
	a = m.M
	Fn9580(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
a:
	return 0
c:
	if b == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9580(m, i)
	a = m.M
	Fn9580(m, h)
	a = m.M
	Fn9580(m, g)
	a = m.M
	Fn9580(m, b)
	a = m.M
	goto b
	goto b
}
func Fn6805(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, h, i, c, e, j, k, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = 12
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G0
	c = i - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	e = c + d
	Fn3245(m, e)
	a = m.M
	j = Fn3325(m, e, 16978954, b)
	a = m.M
	if -1 < j {
		k = Fn3264(m, c+12)
		a = m.M
		f = k
	} else {
		Fn3249(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn6809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, h, e, j, n, v, w, k, i, x, o, y, z, A int32
	var B, C, D, p, b, E, F, G, H, I, d, q, J, r, g, l int32
	var f, s int32
	_, _, _ = x, B, D
	t = m.G0
	c = t - 64
	m.G0 = c
	u = m.G0
	h = u - 16
	m.G0 = h
	e = l0 + 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j != 0 {
		goto d
	}
	n = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(n)
	if j == 0 {
		goto f
	}
	Fn5082(m, e)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	w = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	k = Fn8859(m, v, c, w)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	x = base.B2i32(i == 1)
	if i == 1 {
		goto g
	}
	o = i
h:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(o)
	if i == 1 {
		goto i
	}
	Fn5083(m, e)
	a = m.M
i:
	switch k {
	case 0:
		p = k
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	C = *(*int32)(unsafe.Add(a, _consts[39]))
	D = Fn4454(m, C, 16783680, h)
	a = m.M
b:
	p = -1
j:
	m.G0 = h + 16
	if p < 0 {
		s = 0
		goto o
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if -1 < b {
		goto p
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, F, 16883995)
	a = m.M
	f = E
a:
	s = f
o:
	m.G0 = c + 64
	return s
d:
	n = j
	goto e
g:
	o = 0
	goto h
n:
	B = Fn4493(m)
	a = m.M
	goto b
m:
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, A, 16931598)
	a = m.M
	goto b
l:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, z, 16874680)
	a = m.M
	goto b
k:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, y, 16867246)
	a = m.M
	goto b
p:
	if c == 0 {
		goto q
	}
	if b == 1 {
		G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		f = G*24 + 19690980
		goto a
	}
q:
	if b == 0 {
		f = 19690960
		goto a
	}
	if !(uint32(b) < 2147483631) {
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4467(m, I, 16905618)
		a = m.M
		f = H
		goto a
	}
	d = Fn2589(m, b+17)
	a = m.M
	if d == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < q {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = q + 1
s:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(d+b+16))) = uint8(J)
	g = d
t:
	if c == 0 {
		l = g
		goto c
	}
	if b == 0 {
		l = g
		goto c
	}
	base.MemoryCopy(m, g+16, c, b)
	f = g
	goto a
c:
	f = l
	goto a
r:
	r = Fn4493(m)
	a = m.M
	if r != 0 {
		g = r
		goto t
	}
	l = 0
	goto c
}
func Fn6811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, e, H, g, b, i, r, I, J, j, h, K, s, L, N, O int32
	var P, Q, R, t, c, S, f, u, v, T, k, l, d, U, V, w int32
	var x, n, W, y, X, z, Y, A, Z, B, aa, ab, ac, C, o, D int32
	var p, ad, ae, E, af, ag, ah, q, F int32
	_, _, _, _, _ = K, P, R, U, ad
	G = m.G0
	e = G - 64
	m.G0 = e
	H = m.G0
	g = H - 16
	m.G0 = g
	b = l0 + 8
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if i != 0 {
		goto d
	}
	r = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(r)
	if i == 0 {
		goto f
	}
	Fn5082(m, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	j = Fn8859(m, I, e, J)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K = base.B2i32(h == 1)
	if h == 1 {
		goto g
	}
	s = h
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	if h == 1 {
		goto i
	}
	Fn5083(m, b)
	a = m.M
i:
	switch j {
	case 0:
		t = j
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	Q = *(*int32)(unsafe.Add(a, _consts[39]))
	R = Fn4454(m, Q, 16783680, g)
	a = m.M
a:
	t = -1
j:
	m.G0 = g + 16
	if t < 0 {
		F = 0
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c < 1073741823 {
		goto p
	}
	S = Fn4493(m)
	a = m.M
	q = S
b:
	F = q
o:
	m.G0 = e + 64
	return F
d:
	r = i
	goto e
g:
	s = 0
	goto h
n:
	P = Fn4493(m)
	a = m.M
	goto a
m:
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, O, 16931598)
	a = m.M
	goto a
l:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, N, 16874680)
	a = m.M
	goto a
k:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, L, 16867246)
	a = m.M
	goto a
p:
	f = Fn3297(m, c<<1, 127)
	a = m.M
	if f == 0 {
		q = 0
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if u&32 == 0 {
		goto q
	}
	if u&64 != 0 {
		goto r
	}
	v = 28
s:
	k = f + v
t:
	if c < 1 {
		goto c
	}
	if c != 1 {
		goto u
	}
	D = 0
	p = k
v:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[167]))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e+D))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(E)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, _consts[167]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+E&15))))
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(ah)
c:
	q = f
	goto b
q:
	T = *(*int32)(unsafe.Add(a, uint32(f+28)))
	k = T
	goto t
r:
	v = 20
	goto s
u:
	l = 0
	d = k
w:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[167]))
	w = e + l
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	n = 4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(x)>>(uint(n)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(W)
	y = 1
	X = *(*int32)(unsafe.Add(a, _consts[167]))
	z = 15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+x&z))))
	*(*uint8)(unsafe.Add(a, uint32(d+y))) = uint8(Y)
	A = 2
	Z = *(*int32)(unsafe.Add(a, _consts[167]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(w+y))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(B)>>(uint(n)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(d+A))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, _consts[167]))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+B&z))))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(ac)
	C = d + n
	o = l + A
	if c&2147483646 != o {
		l = o
		d = C
		goto w
	}
	if c&1 == 0 {
		goto c
	}
	D = o
	p = C
	goto v
}
func Fn6821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, e, l, D, E, n, F, b, o, G, p, H, q, I, f, J int32
	var g, K, r, h, L, i, c, s, t, u, v, j, w, x, y, k int32
	var z, A, N, d, B, O int32
	C = m.G0
	e = C - 16
	m.G0 = e
	l = Fn1789(m, l1, e+12)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, E, 16876685)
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
	F = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[168])))
	b = F
e:
	if b == 0 {
		return 19619644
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
	O = Fn3308(m, b, B, 0, 16795051, 0)
	a = m.M
	return O
d:
	o = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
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
	return 19619644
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
func Fn6914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, c, e int32
	if l1 != 0 {
		b = Fn2345(m, l1)
		a = m.M
		if 0 <= b {
			*(*int32)(unsafe.Add(a, uint32(l0+28))) = b
			c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			if c == 0 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(c+520)))
				if (e+-1)&-3 == 0 {
				} else {
					*(*uint8)(unsafe.Add(a, uint32(c+253))) = uint8(base.B2i32(b != 0))
				}
			}
			return 0
		}
		return -1
	}
	d = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4467(m, d, 16889115)
	a = m.M
	return -1
}
func Fn6935(m *base.Module, l0 int32) {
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
		p = *(*int32)(unsafe.Add(a, _consts[7]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
	s = Fn6936(m, l0)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn6948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	if uint32(l2+-1) < 2 {
		goto a
	}
	c = Fn4626(m, 16873514, l2, 1, 2)
	a = m.M
	if c == 0 {
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		b = 19619644
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = e
b:
	f = Fn6949(m, l0, d, b)
	a = m.M
	return f
}
func Fn6979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, q, r, s, c, t, d, e, u, v, w, x, y, f, z, A int32
	var g, b, h, i, j, k, l, B, n, o int32
	_, _ = x, B
	if l3 != 0 {
		goto d
	}
	if l4 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if p == 0 {
		goto a
	}
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, r, 16803342)
	a = m.M
	return q
a:
	s = m.G0
	c = s - 16
	m.G0 = c
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if t&2 != 0 {
		goto e
	}
	e = 16893528
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = Fn4454(m, w, e, c)
	a = m.M
	f = v
g:
	m.G0 = c + 16
	z = *(*int32)(unsafe.Add(a, uint32(f+56)))
	A = 19619644
	g = 0
	b = Fn4588(m, z)
	a = m.M
	if b == g {
		n = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[114]))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = h + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+24))) = A
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l0
	j = Fn2579(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	if j != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	B = Fn4493(m)
	a = m.M
	o = 0
k:
	return o
l:
	y = *(*int32)(unsafe.Add(a, uint32(d+12)))
	f = y
	goto g
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if d != 0 {
		goto l
	}
	e = 16899772
	goto f
b:
	o = n
	goto k
j:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 34359738368
	Fn4583(m, b)
	a = m.M
	n = b
	goto b
}
func Fn6999(m *base.Module, l0 int32) {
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
		p = *(*int32)(unsafe.Add(a, _consts[7]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
	s = Fn7000(m, l0)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn7021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, d, h, i, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 38654705666
	g = m.G0
	c = g - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = c + 12
	Fn3245(m, d)
	a = m.M
	h = Fn3325(m, d, 16933346, b)
	a = m.M
	if -1 < h {
		i = Fn3264(m, c+12)
		a = m.M
		e = i
	} else {
		Fn3249(m, c+12)
		a = m.M
		e = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return e
}
func Fn7026(m *base.Module, l0 int32) {
	a := m.M
	var h, d, k, e, f, l, b, n, o, c, g, i, j int32
	h = 16937180
	d = 16797582
	if l0 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 19576388 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f == 0 {
		goto e
	}
	l = Fn9534(m, h, f)
	a = m.M
	if l != 0 {
		goto b
	}
	c = e
c:
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i {
		goto d
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if j != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	Fn2582(m, c)
	a = m.M
	return
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, o, b)
	a = m.M
	c = n
	goto c
b:
	b = 16898171
	goto a
e:
	if h == f {
		c = e
		goto c
	}
	goto b
	goto b
}
func Fn7037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 0 {
		if 2 <= l3 {
			d = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = 126
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(e)
			f = *(*int32)(unsafe.Add(a, uint32(l2)))
			g = 125
			*(*uint8)(unsafe.Add(a, uint32(f+1))) = uint8(g)
			b = 0
			*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b)
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			*(*int32)(unsafe.Add(a, uint32(l2))) = h + 2
			return b
		}
		return -1
	}
	return 0
}
func Fn7043(m *base.Module, l0 int32) {
	a := m.M
	var h, d, k, e, f, l, b, n, o, c, g, i, j int32
	h = 16937180
	d = 16797582
	if l0 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 19576388 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f == 0 {
		goto e
	}
	l = Fn9534(m, h, f)
	a = m.M
	if l != 0 {
		goto b
	}
	c = e
c:
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i {
		goto d
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if j != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	Fn2582(m, c)
	a = m.M
	return
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, o, b)
	a = m.M
	c = n
	goto c
b:
	b = 16898171
	goto a
e:
	if h == f {
		c = e
		goto c
	}
	goto b
	goto b
}
func Fn7051(m *base.Module, l0 int32) {
	a := m.M
	var h, d, k, e, f, l, b, n, o, c, g, i, j int32
	h = 16937180
	d = 16797582
	if l0 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 19576388 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f == 0 {
		goto e
	}
	l = Fn9534(m, h, f)
	a = m.M
	if l != 0 {
		goto b
	}
	c = e
c:
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i {
		goto d
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if j != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	Fn2582(m, c)
	a = m.M
	return
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, o, b)
	a = m.M
	c = n
	goto c
b:
	b = 16898171
	goto a
e:
	if h == f {
		c = e
		goto c
	}
	goto b
	goto b
}
func Fn7059(m *base.Module, l0 int32) int32 {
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
func Fn7060(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, l, n, b, d, I, J, o, i, p, K, L, q, r, s, t int32
	var u, v, e, j, w, x, c, f, N, O, y, k, z, P, Q, A int32
	var B, C, D, E, F, g, G, H int32
	h = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	n = l + 16
	b = Fn4798(m, 16840243)
	a = m.M
	if b == 0 {
		e = h
		goto a
	}
	d = Fn2348(m, b, 16980263)
	a = m.M
	if d == 0 {
		goto g
	}
	I = Fn927(m, d, 16850347)
	a = m.M
	if I != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, J, 16996348)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = h
		goto a
	}
	i = -1
	p = o + i
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p == 0 {
		v = i
		goto c
	}
	e = i
a:
	if e != 0 {
		H = h
		goto i
	}
	j = -1
	w = 0
	x = l + 20
	c = Fn4798(m, 16840243)
	a = m.M
	if c == w {
		g = j
		goto b
	}
	f = Fn2348(m, c, 16983217)
	a = m.M
	if f == 0 {
		goto j
	}
	N = Fn927(m, f, 16850347)
	a = m.M
	if N != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, O, 16996348)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		g = j
		goto b
	}
	k = -1
	z = y + k
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		F = k
		goto d
	}
	g = k
b:
	if g != 0 {
		goto l
	}
	G = w
m:
	H = G
i:
	return H
c:
	Fn2323(m, b)
	a = m.M
	e = v
	goto a
h:
	K = Fn928(m, d, 16850347)
	a = m.M
	if n == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L
n:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		e = 0
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = 0
	if t != 0 {
		e = u
		goto a
	}
	v = u
	goto c
d:
	Fn2323(m, c)
	a = m.M
	g = F
	goto b
k:
	P = Fn928(m, f, 16850347)
	a = m.M
	if x == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P+8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		g = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = 0
	if D != 0 {
		g = E
		goto b
	}
	F = E
	goto d
l:
	G = j
	goto m
}
func Fn7064(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, l, n, b, d, I, J, o, i, p, K, L, q, r, s, t int32
	var u, v, e, j, w, x, c, f, N, O, y, k, z, P, Q, A int32
	var B, C, D, E, F, g, G, H int32
	h = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	n = l + 24
	b = Fn4798(m, 16850101)
	a = m.M
	if b == 0 {
		e = h
		goto a
	}
	d = Fn2348(m, b, 16853402)
	a = m.M
	if d == 0 {
		goto g
	}
	I = Fn927(m, d, 16850347)
	a = m.M
	if I != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, J, 16996348)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = h
		goto a
	}
	i = -1
	p = o + i
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p == 0 {
		v = i
		goto c
	}
	e = i
a:
	if e != 0 {
		H = h
		goto i
	}
	j = -1
	w = 0
	x = l + 28
	c = Fn4798(m, 16850101)
	a = m.M
	if c == w {
		g = j
		goto b
	}
	f = Fn2348(m, c, 16980444)
	a = m.M
	if f == 0 {
		goto j
	}
	N = Fn927(m, f, 16850347)
	a = m.M
	if N != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, O, 16996348)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		g = j
		goto b
	}
	k = -1
	z = y + k
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		F = k
		goto d
	}
	g = k
b:
	if g != 0 {
		goto l
	}
	G = w
m:
	H = G
i:
	return H
c:
	Fn2323(m, b)
	a = m.M
	e = v
	goto a
h:
	K = Fn928(m, d, 16850347)
	a = m.M
	if n == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L
n:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		e = 0
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = 0
	if t != 0 {
		e = u
		goto a
	}
	v = u
	goto c
d:
	Fn2323(m, c)
	a = m.M
	g = F
	goto b
k:
	P = Fn928(m, f, 16850347)
	a = m.M
	if x == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P+8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		g = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = 0
	if D != 0 {
		g = E
		goto b
	}
	F = E
	goto d
l:
	G = j
	goto m
}
func Fn7067(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, c, d, e, b int32
	a = int32(*(*uint8)(unsafe.Add(f, uint32(l1))))
	if 92 <= uint32(a) {
		if a == 92 {
			b = 165
		} else {
			if uint32(a) < 126 {
				b = a
			} else {
				c = 127
				if a == c {
					d = c
				} else {
					d = 65535
				}
				if a == 126 {
					e = 8254
				} else {
					e = d
				}
				b = e
			}
		}
		return b
	}
	return a
}
func Fn7068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var a, b, c, d int32
	a = *(*int32)(unsafe.Add(e, uint32(l1)))
	if 127 < uint32(a) {
		goto a
	}
	if a == 92 {
		goto a
	}
	if a != 126 {
		d = a
		goto b
	}
a:
	if a == 8254 {
		goto c
	}
	b = -1
d:
	if a == 165 {
		goto e
	}
	c = b
f:
	d = c
b:
	return d & 65535
c:
	b = 126
	goto d
e:
	c = 92
	goto f
}
func Fn7069(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, l, n, b, d, I, J, o, i, p, K, L, q, r, s, t int32
	var u, v, e, j, w, x, c, f, N, O, y, k, z, P, Q, A int32
	var B, C, D, E, F, g, G, H int32
	h = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	n = l + 24
	b = Fn4798(m, 16850101)
	a = m.M
	if b == 0 {
		e = h
		goto a
	}
	d = Fn2348(m, b, 16853402)
	a = m.M
	if d == 0 {
		goto g
	}
	I = Fn927(m, d, 16850347)
	a = m.M
	if I != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, J, 16996348)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = h
		goto a
	}
	i = -1
	p = o + i
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p == 0 {
		v = i
		goto c
	}
	e = i
a:
	if e != 0 {
		H = h
		goto i
	}
	j = -1
	w = 0
	x = l + 32
	c = Fn4798(m, 16850101)
	a = m.M
	if c == w {
		g = j
		goto b
	}
	f = Fn2348(m, c, 16982762)
	a = m.M
	if f == 0 {
		goto j
	}
	N = Fn927(m, f, 16850347)
	a = m.M
	if N != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, O, 16996348)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		g = j
		goto b
	}
	k = -1
	z = y + k
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		F = k
		goto d
	}
	g = k
b:
	if g != 0 {
		goto l
	}
	G = w
m:
	H = G
i:
	return H
c:
	Fn2323(m, b)
	a = m.M
	e = v
	goto a
h:
	K = Fn928(m, d, 16850347)
	a = m.M
	if n == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L
n:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		e = 0
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = 0
	if t != 0 {
		e = u
		goto a
	}
	v = u
	goto c
d:
	Fn2323(m, c)
	a = m.M
	g = F
	goto b
k:
	P = Fn928(m, f, 16850347)
	a = m.M
	if x == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P+8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		g = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = 0
	if D != 0 {
		g = E
		goto b
	}
	F = E
	goto d
l:
	G = j
	goto m
}
func Fn7072(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, l, n, b, d, I, J, o, i, p, K, L, q, r, s, t int32
	var u, v, e, j, w, x, c, f, N, O, y, k, z, P, Q, A int32
	var B, C, D, E, F, g, G, H int32
	h = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	n = l + 60
	b = Fn4798(m, 16865676)
	a = m.M
	if b == 0 {
		e = h
		goto a
	}
	d = Fn2348(m, b, 16853419)
	a = m.M
	if d == 0 {
		goto g
	}
	I = Fn927(m, d, 16850347)
	a = m.M
	if I != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, J, 16996348)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = h
		goto a
	}
	i = -1
	p = o + i
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p == 0 {
		v = i
		goto c
	}
	e = i
a:
	if e != 0 {
		H = h
		goto i
	}
	j = -1
	w = 0
	x = l + 64
	c = Fn4798(m, 16865676)
	a = m.M
	if c == w {
		g = j
		goto b
	}
	f = Fn2348(m, c, 16982749)
	a = m.M
	if f == 0 {
		goto j
	}
	N = Fn927(m, f, 16850347)
	a = m.M
	if N != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, O, 16996348)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		g = j
		goto b
	}
	k = -1
	z = y + k
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		F = k
		goto d
	}
	g = k
b:
	if g != 0 {
		goto l
	}
	G = w
m:
	H = G
i:
	return H
c:
	Fn2323(m, b)
	a = m.M
	e = v
	goto a
h:
	K = Fn928(m, d, 16850347)
	a = m.M
	if n == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L
n:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		e = 0
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = 0
	if t != 0 {
		e = u
		goto a
	}
	v = u
	goto c
d:
	Fn2323(m, c)
	a = m.M
	g = F
	goto b
k:
	P = Fn928(m, f, 16850347)
	a = m.M
	if x == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P+8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		g = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = 0
	if D != 0 {
		g = E
		goto b
	}
	F = E
	goto d
l:
	G = j
	goto m
}
func Fn7079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[169]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[169]))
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
func Fn7085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[169]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[169]))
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
func Fn7094(m *base.Module, l0 int32) {
	a := m.M
	var h, d, k, e, f, l, b, n, o, c, g, i, j int32
	h = 16937180
	d = 16797582
	if l0 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 19576388 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f == 0 {
		goto e
	}
	l = Fn9534(m, h, f)
	a = m.M
	if l != 0 {
		goto b
	}
	c = e
c:
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i {
		goto d
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if j != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	Fn2582(m, c)
	a = m.M
	return
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, o, b)
	a = m.M
	c = n
	goto c
b:
	b = 16898171
	goto a
e:
	if h == f {
		c = e
		goto c
	}
	goto b
	goto b
}
func Fn7110(m *base.Module, l0 int32) {
	a := m.M
	var h, d, k, e, f, l, b, n, o, c, g, i, j int32
	h = 16937180
	d = 16797582
	if l0 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 19576388 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f == 0 {
		goto e
	}
	l = Fn9534(m, h, f)
	a = m.M
	if l != 0 {
		goto b
	}
	c = e
c:
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i {
		goto d
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if j != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	Fn2582(m, c)
	a = m.M
	return
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, o, b)
	a = m.M
	c = n
	goto c
b:
	b = 16898171
	goto a
e:
	if h == f {
		c = e
		goto c
	}
	goto b
	goto b
}
func Fn7121(m *base.Module, l0 int32) {
	a := m.M
	var h, d, k, e, f, l, b, n, o, c, g, i, j int32
	h = 16937180
	d = 16797582
	if l0 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 19576388 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f == 0 {
		goto e
	}
	l = Fn9534(m, h, f)
	a = m.M
	if l != 0 {
		goto b
	}
	c = e
c:
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i {
		goto d
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if j != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	Fn2582(m, c)
	a = m.M
	return
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, o, b)
	a = m.M
	c = n
	goto c
b:
	b = 16898171
	goto a
e:
	if h == f {
		c = e
		goto c
	}
	goto b
	goto b
}
func Fn7134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn7135(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = l0 + 12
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
	return 0
}
func Fn7151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, j, k, g, l, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = b + -1
	if uint32(c) < 3 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		i = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	return b
a:
	return i
b:
	e = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[170])))
	f = Fn9540(m, e)
	a = m.M
	if -1 < f {
		goto c
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, k, 16876201)
	a = m.M
	h = j
d:
	i = h
	goto a
c:
	g = 0
	l = Fn3308(m, e, f, 1, g, g)
	a = m.M
	h = l
	goto d
}
func Fn7160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if c == 0 {
		goto a
	}
	e = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0+12, b)
	a = m.M
	if e != 0 {
		d = 0
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	d = 19619644
b:
	return d
}
func Fn7169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if c == 0 {
		goto a
	}
	e = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0+12, b)
	a = m.M
	if e != 0 {
		d = 0
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	d = 19619644
b:
	return d
}
func Fn7178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7209(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		a = 8
		d = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(l0)>>(uint(a)%32)))+uint32(_consts[171]))))
		e = int32(*(*uint8)(unsafe.Add(c, uint32(d<<(uint(a)%32)|l0&255)+uint32(_consts[172]))))
		b = e
	}
	return b<<4 + 18916768
}
func Fn7211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn7216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn7217(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, v, h, i, w, x, y, j, z, A, B, k int32
	var l, e, n, C, o, D, p, E, F, q, G, H, r, s, t, u int32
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
		y = *(*int32)(unsafe.Add(a, _consts[7]))
		j = y + 3824
		z = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = z + -1
		A = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = A & 1
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(B+84)))
	l = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
	} else {
		n = -4
		C = *(*int32)(unsafe.Add(a, uint32(l0+n)))
		o = C & n
		*(*int32)(unsafe.Add(a, uint32(o))) = e
		D = 0
		*(*int32)(unsafe.Add(a, uint32(l))) = D
		p = e + 4
		E = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = E&3 | o
		F = *(*int32)(unsafe.Add(a, _consts[7]))
		q = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	r = H + 3752
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = s + -1
	}
	Fn2592(m, l0+(k<<17>>31-base.B2i32(k&24 != 0))<<3)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
	} else {
		u = t + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = u
		if u != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn7219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, f, d, e, g, a int32
	c = 0
	f = Fn7200(m, l0, l1, l2)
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
	g = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	a = e
a:
	return a
}
func Fn7240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, g, p, q, f, r, h, s, i, j, t, c, u, k, v int32
	var w, d, l, n, e int32
	_ = w
	o = m.G0
	b = o - 16
	m.G0 = b
	g = Fn1789(m, l1, b+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, q, 16876685)
	a = m.M
b:
	m.G0 = b + 16
	if g != -1 {
		goto c
	}
	f = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if h == f {
		i = f
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = s
d:
	if i != 0 {
		e = f
		goto a
	}
c:
	j = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	u = Fn4657(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	k = Fn9165(m, g, 6, c)
	a = m.M
	Fn4658(m, u)
	a = m.M
	if -1 < k {
		d = k
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[150]))
	w = Fn4497(m, v)
	a = m.M
	d = -1
e:
	m.G0 = c + 16
	if d == -1 {
		e = j
		goto a
	}
	l = Fn1784(m, d)
	a = m.M
	if l != 0 {
		e = l
		goto a
	}
	Fn9293(m)
	a = m.M
	n = Fn9197(m, d)
	a = m.M
	if n != 0 {
		goto f
	}
g:
	e = 0
a:
	return e
f:
	*(*int32)(unsafe.Add(a, _consts[17])) = n
	goto g
}
func Fn7241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, w, f, o, x, y, j, p, q, c, z, g, h, A, B, d int32
	var C, r, i, s, b, D, t, k, l, u, e, v int32
	_, _ = C, D
	n = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	o = Fn1806(m, l1, f+14, 2, 31)
	a = m.M
	if o < n {
		j = n
		goto b
	}
	if uint32(o) < 3 {
		j = 1
		goto b
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, y, 16801023)
	a = m.M
	j = x
b:
	if j != 0 {
		goto c
	}
	v = 0
d:
	m.G0 = f + 16
	return v
c:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
	q = 8
	c = (p<<(uint(q)%32) | int32(uint32(p)>>(uint(q)%32))) & 65535
	if 1024 < uint32(c) {
		goto e
	}
	e = c<<4 + 19674560
a:
	v = e
	goto d
e:
	if 1073741823 < uint32(c) {
		goto f
	}
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if h == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = B + -1
	Fn2386(m, h)
	a = m.M
	i = h
h:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c
	s = 8
	*(*int32)(unsafe.Add(a, uint32(i+s))) = s
	e = i
	goto a
f:
	b = Fn2589(m, 20)
	a = m.M
	if b != 0 {
		goto i
	}
	D = Fn4493(m)
	a = m.M
	e = 0
	goto a
g:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		C = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = r + 1
j:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19610276
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = t + 1
k:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 16
	k = c
	l = b + 12
l:
	*(*int32)(unsafe.Add(a, uint32(l))) = k & 1073741823
	u = int32(uint32(k) >> 30)
	if u != 0 {
		k = u
		l = l + 4
		goto l
	}
	e = b
	goto a
}
func Fn7242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, w, f, p, x, y, j, k, q, c, z, g, h, A, B, d int32
	var C, r, i, s, b, D, t, l, n, u, e, v int32
	_, _ = C, D
	o = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	p = Fn1806(m, l1, f+12, 4, 31)
	a = m.M
	if p < o {
		j = o
		goto b
	}
	if uint32(p) < 5 {
		j = 1
		goto b
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, y, 16801186)
	a = m.M
	j = x
b:
	if j != 0 {
		goto c
	}
	v = 0
d:
	m.G0 = f + 16
	return v
c:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = 8
	c = int32(uint32((k^base.I32_rotr(k, int32(16)))&-16711936)>>(uint(q)%32)) ^ base.I32_rotr(k, q)
	if 1024 < uint32(c) {
		goto e
	}
	e = c<<4 + 19674560
a:
	v = e
	goto d
e:
	if 1073741823 < uint32(c) {
		goto f
	}
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if h == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = B + -1
	Fn2386(m, h)
	a = m.M
	i = h
h:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c
	s = 8
	*(*int32)(unsafe.Add(a, uint32(i+s))) = s
	e = i
	goto a
f:
	b = Fn2589(m, 20)
	a = m.M
	if b != 0 {
		goto i
	}
	D = Fn4493(m)
	a = m.M
	e = 0
	goto a
g:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		C = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = r + 1
j:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19610276
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = t + 1
k:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 16
	l = c
	n = b + 12
l:
	*(*int32)(unsafe.Add(a, uint32(n))) = l & 1073741823
	u = int32(uint32(l) >> 30)
	if u != 0 {
		l = u
		n = n + 4
		goto l
	}
	e = b
	goto a
}
func Fn7243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, w, f, o, x, y, j, p, q, c, z, g, h, A, B, d int32
	var C, r, i, s, b, D, t, k, l, u, e, v int32
	_, _ = C, D
	n = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	o = Fn1806(m, l1, f+14, 2, 31)
	a = m.M
	if o < n {
		j = n
		goto b
	}
	if uint32(o) < 3 {
		j = 1
		goto b
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, y, 16801023)
	a = m.M
	j = x
b:
	if j != 0 {
		goto c
	}
	v = 0
d:
	m.G0 = f + 16
	return v
c:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
	q = 8
	c = (p<<(uint(q)%32) | int32(uint32(p)>>(uint(q)%32))) & 65535
	if 1024 < uint32(c) {
		goto e
	}
	e = c<<4 + 19674560
a:
	v = e
	goto d
e:
	if 1073741823 < uint32(c) {
		goto f
	}
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if h == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = B + -1
	Fn2386(m, h)
	a = m.M
	i = h
h:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c
	s = 8
	*(*int32)(unsafe.Add(a, uint32(i+s))) = s
	e = i
	goto a
f:
	b = Fn2589(m, 20)
	a = m.M
	if b != 0 {
		goto i
	}
	D = Fn4493(m)
	a = m.M
	e = 0
	goto a
g:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		C = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = r + 1
j:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19610276
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = t + 1
k:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 16
	k = c
	l = b + 12
l:
	*(*int32)(unsafe.Add(a, uint32(l))) = k & 1073741823
	u = int32(uint32(k) >> 30)
	if u != 0 {
		k = u
		l = l + 4
		goto l
	}
	e = b
	goto a
}
func Fn7244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, w, f, p, x, y, j, k, q, c, z, g, h, A, B, d int32
	var C, r, i, s, b, D, t, l, n, u, e, v int32
	_, _ = C, D
	o = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	p = Fn1806(m, l1, f+12, 4, 31)
	a = m.M
	if p < o {
		j = o
		goto b
	}
	if uint32(p) < 5 {
		j = 1
		goto b
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, y, 16801186)
	a = m.M
	j = x
b:
	if j != 0 {
		goto c
	}
	v = 0
d:
	m.G0 = f + 16
	return v
c:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = 8
	c = int32(uint32((k^base.I32_rotr(k, int32(16)))&-16711936)>>(uint(q)%32)) ^ base.I32_rotr(k, q)
	if 1024 < uint32(c) {
		goto e
	}
	e = c<<4 + 19674560
a:
	v = e
	goto d
e:
	if 1073741823 < uint32(c) {
		goto f
	}
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if h == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = B + -1
	Fn2386(m, h)
	a = m.M
	i = h
h:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c
	s = 8
	*(*int32)(unsafe.Add(a, uint32(i+s))) = s
	e = i
	goto a
f:
	b = Fn2589(m, 20)
	a = m.M
	if b != 0 {
		goto i
	}
	D = Fn4493(m)
	a = m.M
	e = 0
	goto a
g:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		C = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = r + 1
j:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19610276
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = t + 1
k:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 16
	l = c
	n = b + 12
l:
	*(*int32)(unsafe.Add(a, uint32(n))) = l & 1073741823
	u = int32(uint32(l) >> 30)
	if u != 0 {
		l = u
		n = n + 4
		goto l
	}
	e = b
	goto a
}
func Fn7257(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, e, k, f, g, l, b, n, o, c, d, i, j int32
	h = 16967203
	e = 16797582
	if l0 == 0 {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 19576388 {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 0 {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g == 0 {
		goto e
	}
	l = Fn9534(m, h, g)
	a = m.M
	if l != 0 {
		goto b
	}
	c = f
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	return 0
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, o, b)
	a = m.M
	c = n
	goto d
b:
	b = 16898171
	goto a
e:
	if h == g {
		c = f
		goto d
	}
	goto b
	goto b
}
func Fn7261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0+152)))
	a = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, c)
	b = m.M
	if a == c {
	} else {
		d = -1
		*(*int32)(unsafe.Add(b, uint32(a+8))) = d
		*(*int32)(unsafe.Add(b, uint32(a+24))) = 3252
		*(*int64)(unsafe.Add(b, uint32(a+32))) = base.I64_extend_i32_s(d) * 1000000000
	}
	return a
}
func Fn7276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, p, b, h, q, i, d, j, k, r, s, t, u int32
	var l, n, o int32
	_ = u
	e = 0
	c = Fn2345(m, l1)
	a = m.M
	if c < e {
		o = e
		goto b
	}
	if c != 0 {
		goto c
	}
	f = 0
d:
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = base.I64_extend_i32_s(f) * 1000000000
	g = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	h = Fn4657(m)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	i = -1
	d = Fn9165(m, q, 3, b+16)
	a = m.M
	if d == i {
		goto a
	}
	if c != 0 {
		goto e
	}
	j = 4
f:
	k = d&-5 | j
	if k == d {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	s = Fn9165(m, r, 4, b)
	a = m.M
	if s == -1 {
		goto a
	}
g:
	Fn4658(m, h)
	a = m.M
	l = 0
h:
	m.G0 = b + 32
	if l == -1 {
		goto i
	}
	n = 19619644
j:
	o = n
b:
	return o
c:
	f = -1
	goto d
a:
	Fn4658(m, h)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[150]))
	u = Fn4497(m, t)
	a = m.M
	l = i
	goto h
e:
	j = 0
	goto f
i:
	n = g
	goto j
}
func Fn7289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f int32
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	b = *(*int32)(unsafe.Add(a, uint32(e+804)))
	if b == d {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(1073741823 < c) {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		return b
	}
b:
	return b
a:
	f = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4467(m, f, 16849406)
	a = m.M
	goto b
}
func Fn7321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn7322(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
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
	return 0
}
func Fn7328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e int32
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
func Fn7331(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, o, c, p, d, q, i, j, e, k, l, r, f, s, n int32
	var t, u, v, w, g, x, y, z, A, B, C int32
	_ = w
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = 19886096
	o = m.G0
	c = o - 16
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if p&2 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+448)))
	if d == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if q == h {
		g = d
		goto b
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b+172)))
	j = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if j < 2 {
		goto a
	}
	e = i + 20
	k = j + -1
e:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if r&2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l+448)))
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if s == h {
		g = f
		goto b
	}
c:
	n = k + -1
	if n != 0 {
		e = e + 4
		k = n
		goto e
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = Fn4454(m, v, 16899538, c)
	a = m.M
	g = u
b:
	m.G0 = c + 16
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, z, 16997917)
		a = m.M
		return y
	}
	A = *(*int32)(unsafe.Add(a, uint32(g+12)))
	B = *(*int32)(unsafe.Add(a, uint32(A+40)))
	C = Fn903(m, B, l0)
	a = m.M
	return C
}
func Fn7355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, o, c, p, f, q, g, h, d, i, j, r, k, s, l int32
	var t, u, v, w, x, y, z, n int32
	_ = v
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = 19886096
	o = m.G0
	c = o - 16
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if p&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+448)))
	if f == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if q == e {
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if r&2 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+448)))
	if k == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if s == e {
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
	t = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn4454(m, u, 16899538, c)
	a = m.M
b:
	m.G0 = c + 16
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, y, 16997917)
		a = m.M
		return x
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+58))))
	if z&1 != 0 {
		goto f
	}
	n = 19571624
g:
	return n
f:
	n = 19571608
	goto g
}
func Fn7357(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, f, a, e, c int32
	d = 19619644
	f = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if f == 0 {
		c = d
	} else {
		a = *(*int32)(unsafe.Add(b, uint32(l0+36)))
		if a == 0 {
			c = d
		} else {
			e = *(*int32)(unsafe.Add(b, uint32(a)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(b, uint32(a))) = e + 1
			}
			c = a
		}
	}
	return c
}
func Fn7372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, d, i int32
	e = l0 + 60
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b < 1 {
		d = b
	} else {
		c = b + -1
		*(*int32)(unsafe.Add(a, uint32(e))) = c
		if c != 0 {
			d = c
		} else {
			f = l0 + 58
			g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			h = g & 251
			*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(h)
			d = 0
		}
	}
	i = Fn1784(m, d)
	a = m.M
	return i
}
func Fn7386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, d, e, t, u, i, b, j, k, l, n, f, o, v, p int32
	var w, c, q, r, s int32
	g = 0
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	if e == h {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174]))) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175]))) = u + -1
	Fn2386(m, e)
	a = m.M
	b = e
b:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(j+3836)))
	l = k + 4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	o = b + -4
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n | v&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = g
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	p = j + 3824
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	c = b
c:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[176]))) = c
	if c != 0 {
		goto d
	}
	r = 16929571
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	if c != 0 {
		goto f
	}
	s = 16792468
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.B2i32(c == 0)
	return
h:
	c = h
	goto c
a:
	i = Fn4588(m, 19608672)
	a = m.M
	if i == 0 {
		goto h
	}
	b = i
	goto b
d:
	r = q
	goto e
f:
	s = 0
	goto g
}
func Fn7468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, q, r, d, f, s, g, t, h, i, u, c, v, j int32
	var w, x, e, k, y, l, z, n, A int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = Fn1789(m, l1, b+12)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		d = p
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, r, 16788227)
	a = m.M
	d = -1
b:
	m.G0 = b + 16
	if d != -1 {
		i = d
		goto a
	}
	f = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if g == f {
		h = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = t
c:
	if h == 0 {
		i = -1
		goto a
	}
	return 0
a:
	u = m.G0
	c = u - 16
	m.G0 = c
	v = Fn4657(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	j = Fn9165(m, i, 6, c)
	a = m.M
	Fn4658(m, v)
	a = m.M
	if -1 < j {
		e = j
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[150]))
	x = Fn4497(m, w)
	a = m.M
	e = -1
d:
	m.G0 = c + 16
	if e != -1 {
		goto e
	}
	k = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if l == k {
		n = k
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = z
f:
	if n != 0 {
		return 0
	}
e:
	A = Fn1784(m, e)
	a = m.M
	return A
}
func Fn7478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, u, v, d, h, w, i, x, j, k, e, y, b, l int32
	var n, z, A, f, B, g, o, C, p, D, q, r int32
	s = m.G0
	c = s - 16
	m.G0 = c
	t = Fn1789(m, l1, c+12)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		d = t
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, v, 16788227)
	a = m.M
	d = -1
d:
	m.G0 = c + 16
	if d != -1 {
		k = d
		goto b
	}
	h = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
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
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, e)
	a = m.M
	y = m.G0
	b = y - 32
	m.G0 = b
	l = Fn9199(m, k, b+8)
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
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = f
	g = B
	goto f
h:
	if g != -1 {
		goto c
	}
	o = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn5299(m, e)
	a = m.M
	goto h
c:
	if g != 0 {
		goto j
	}
	r = 19571624
k:
	return r
j:
	r = 19571608
	goto k
}
func Fn7485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, g, c, l, n, d, e, h, f, i, j int32
	b = 0
	k = m.G0
	g = 16
	c = k - g
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	n = Fn5582(m, l, 16783010, b, b)
	a = m.M
	m.G0 = c + g
	if n < 0 {
		return b
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = d
	Fn9261(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, _consts[177])) = d
	if e == d {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(e)))
		if h == 0 {
		} else {
			f = e + 4
			i = h
			for {
				Fn9308(m, i, 0)
				a = m.M
				j = *(*int32)(unsafe.Add(a, uint32(f)))
				if j != 0 {
					f = f + 4
					i = j
					continue
				}
				break
				break
			}
		}
	}
	return 19619644
}
func Fn7499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, d, f, u, g, v, h, i, w, c, j, k int32
	var x, y, e, l, z, n, A, o, p int32
	_ = y
	q = m.G0
	b = q - 16
	m.G0 = b
	r = Fn1789(m, l1, b+12)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		d = r
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, t, 16788227)
	a = m.M
	d = -1
b:
	m.G0 = b + 16
	if d != -1 {
		i = d
		goto a
	}
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if g == f {
		h = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = v
c:
	if h == 0 {
		i = -1
		goto a
	}
	return 0
a:
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	j = -1
	k = Fn9165(m, i, 1, c)
	a = m.M
	if k != j {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[150]))
	y = Fn4497(m, x)
	a = m.M
	e = j
e:
	m.G0 = c + 16
	if e != -1 {
		goto f
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if n == l {
		o = l
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = A
g:
	if o != 0 {
		return 0
	}
f:
	if e != 0 {
		goto h
	}
	p = 19571624
i:
	return p
d:
	e = (k ^ -1) & 1
	goto e
h:
	p = 19571608
	goto i
}
func Fn7501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, d, f, u, g, v, h, i, w, c, j, k int32
	var x, y, e, l, z, n, A, o, p int32
	_ = y
	q = m.G0
	b = q - 16
	m.G0 = b
	r = Fn1789(m, l1, b+12)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		d = r
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, t, 16788227)
	a = m.M
	d = -1
b:
	m.G0 = b + 16
	if d != -1 {
		i = d
		goto a
	}
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if g == f {
		h = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = v
c:
	if h == 0 {
		i = -1
		goto a
	}
	return 0
a:
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	j = -1
	k = Fn9165(m, i, 3, c)
	a = m.M
	if j < k {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[150]))
	y = Fn4497(m, x)
	a = m.M
	e = j
e:
	m.G0 = c + 16
	if e != -1 {
		goto f
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if n == l {
		o = l
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = A
g:
	if o != 0 {
		return 0
	}
f:
	if e != 0 {
		goto h
	}
	p = 19571624
i:
	return p
d:
	e = int32(uint32(k^-1)>>2) & 1
	goto e
h:
	p = 19571608
	goto i
}
func Fn7505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, d, h int32
	c = 0
	e = *(*int32)(unsafe.Add(a, _consts[178]))
	if e == c {
		d = c
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[178]))
	g = m.T0[f].(func(*base.Module) int32)(m)
	a = m.M
	if b != 0 {
		goto b
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = Fn1784(m, d)
	a = m.M
	return h
c:
	d = g
	goto a
b:
	Fn5299(m, b)
	a = m.M
	goto c
}
func Fn7513(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = Fn2331(m, l0)
	a = m.M
	if e < 0 {
	} else {
		f = Fn2899(m, b, 74)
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
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn7548(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, e, o, f, p, q, c, r, g, d, s, t, h, b int32
	var i, j, u int32
	_ = q
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = l0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	e = n + 88
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[150]))
	q = Fn4495(m, p, f, f)
	a = m.M
	c = 0
	r = m.G0
	g = 16
	d = r - g
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	Fn4472(m, 16923371, c, c)
	a = m.M
	m.G0 = d + g
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	h = t + 88
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	if b == s {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = l
	return u
}
func Fn7555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, j, b, k, l, n, d, e, o, f, p, g, q, r int32
	var s int32
	if l2 == 2 {
		goto b
	}
	c = 2
	h = Fn4626(m, 16843971, l2, c, c)
	a = m.M
	if h == 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn1789(m, i, b+12)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l == 0 {
		d = k
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, n, 16788227)
	a = m.M
	d = -1
c:
	m.G0 = b + 16
	if d != -1 {
		goto d
	}
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	f = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if f == e {
		g = e
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+4)))
	g = p
e:
	if g != 0 {
		goto a
	}
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[179]))
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4458(m, s, r, q)
	a = m.M
a:
	return 0
}
func Fn7585(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, a, f, g int32
	_ = g
	d = 0
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = 16897853
	f = *(*int32)(unsafe.Add(b, _consts[180]))
	g = Fn4454(m, f, 17019786, a)
	b = m.M
	m.G0 = a + c
	return d
}
func Fn7586(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, a, f, g int32
	_ = g
	d = 0
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = 16793667
	f = *(*int32)(unsafe.Add(b, _consts[180]))
	g = Fn4454(m, f, 17019786, a)
	b = m.M
	m.G0 = a + c
	return d
}
func Fn7587(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, a, f, g int32
	_ = g
	d = 0
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = 16785627
	f = *(*int32)(unsafe.Add(b, _consts[180]))
	g = Fn4454(m, f, 17019786, a)
	b = m.M
	m.G0 = a + c
	return d
}
func Fn7624(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn920(m, 19714620, a+12, -2147483647, 0)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn7633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, j, k, c, l, d, n, e, o, f, p, q, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn1789(m, l1, b+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == 0 {
		c = i
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4467(m, k, 16788227)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	if c == -1 {
		d = 0
		n = *(*int32)(unsafe.Add(a, _consts[2]))
		e = *(*int32)(unsafe.Add(a, uint32(n+88)))
		if e == d {
			f = d
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(e+4)))
			f = o
		}
		if f != 0 {
			g = d
		} else {
			p = 0
			q = *(*int32)(unsafe.Add(a, _consts[0]))
			Fn4467(m, q, 16983522)
			a = m.M
			g = p
		}
		return g
	}
	l = Fn7634(m, l0, c)
	a = m.M
	return l
}
func Fn7661(m *base.Module, l0 int32) {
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
					Fn2323(m, b)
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
func Fn7664(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn920(m, 19714620, a+12, -2147483647, 0)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn7666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, e, f, d int32
	if l1 != 0 {
		c = 24
	} else {
		c = 20
	}
	b = Fn2589(m, c)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
		}
		Fn2386(m, b)
		a = m.M
		return b
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	f = Fn1228(m, e)
	a = m.M
	return f
}
func Fn7689(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, a, c int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0+12))))
	if d != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0+20)))
		a = e
	} else {
		a = 19619644
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
	}
	return a
}
func Fn7691(m *base.Module, l0 int32) {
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
					Fn2323(m, b)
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
func Fn7698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, e, f, d int32
	if l1 != 0 {
		c = 28
	} else {
		c = 24
	}
	b = Fn2589(m, c)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
		}
		Fn2386(m, b)
		a = m.M
		return b
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	f = Fn1228(m, e)
	a = m.M
	return f
}
func Fn7713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	i = Fn7583(m, b, c, d, e<<8|f<<16|g, 19619644, h, 19898828)
	a = m.M
	return i
}
func Fn7734(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, a, c int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0+12))))
	if d != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0+24)))
		a = e
	} else {
		a = 19619644
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
	}
	return a
}
func Fn7746(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	if h == H {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182]))) = J + -1
	Fn2386(m, h)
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
	w = *(*int32)(unsafe.Add(a, _consts[7]))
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
	P = Fn2800(m, e, f)
	a = m.M
	E = P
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
func Fn7755(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[183]))
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		if d != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn7756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 0 {
		goto a
	}
	c = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, b, l2)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, _consts[184]))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	d = f
b:
	return d
}
func Fn7757(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 19637168
	h = 17019400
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
	m.G0 = c + 16
	return e
}
func Fn7763(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, N, 16900653)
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
	ab = Fn5428(m, Z, b+24, p)
	a = m.M
	if ab == -1 {
		i = p
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ac = Fn5457(m, ai, b+32)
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
	if l0 != 19897952 {
		goto f
	}
	af = Fn7579(m, r, q, s, 19897952)
	a = m.M
	i = af
b:
	m.G0 = b + 80
	G = i
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	O = Fn4626(m, 16850083, f, u, u)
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
	if l0 == 19900044 {
		h = 0
		ag = Fn7580(m, r, q, s, h, h, h, h, 19619644, h, 19900044)
		a = m.M
		i = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	ah = Fn909(m, l0, 16873617, b)
	a = m.M
	i = ah
	goto b
}
func Fn7824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = Fn7823(m, l0)
	b = m.M
	if a != 0 {
		e = Fn7825(m, a, l1)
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
	return 0
}
func Fn7830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = Fn7819(m, l0, l1)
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
				Fn2323(m, b)
				a = m.M
			}
		}
		return l0
	}
	return 0
}
func Fn7861(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, _consts[185]))
	g = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	return g
}
func Fn7864(m *base.Module, l0 int32, l1 int32) int32 {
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
		e = 19619644
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = 0
	j = m.G0
	f = 16
	c = j - f
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn922(m, k, i, h, b)
	a = m.M
	m.G0 = c + f
	m.G0 = b + 16
	return l
}
func Fn7867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn7868(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = l0 + 16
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
	return 0
}
func Fn7876(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, d, e, f, k, c, g, l, n, h int32
	var o int64
	i = m.G0
	b = i - 16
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
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	k = m.G0
	c = k - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	g = c + 12
	Fn3245(m, g)
	a = m.M
	l = Fn3325(m, g, 17017847, b)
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
	m.G0 = b + 16
	return h
}
func Fn7877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn7878(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = l0 + 12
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
	return 0
}
func Fn7882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, g, c, j, h, k, b, d, l, n, o, e int32
	var p int64
	f = 0
	i = m.G0
	g = 16
	c = i - g
	m.G0 = c
	p = *(*int64)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	h = 17019362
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
	m.G0 = c + 16
	return e
}
func Fn7896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, e, i int32
	_ = i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(h+12)))
	d = Fn9547(m, c, 46)
	a = m.M
	if d != 0 {
		e = d + 1
	} else {
		e = c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = Fn4454(m, g, 16821287, b)
	a = m.M
	m.G0 = b + 16
	return 0
}
func Fn7902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn7903(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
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
	return 0
}
func Fn7908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, h, d, o, e, f, i, p, q, r, b, s, t, u, v int32
	var w, x, y, g, j, k, c int32
	_ = x
	l = 0
	n = m.G0
	h = 16
	d = n - h
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	o = m.G0
	e = o - h
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if l0 == l {
		goto b
	}
	b = Fn2349(m, l0, 19720692)
	a = m.M
	if b != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = e + 16
	m.G0 = d + 16
	return c
b:
	i = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if i == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if p != 0 {
		c = 0
		goto a
	}
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4466(m, f, r, 16896653)
	a = m.M
	c = q
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	s = Fn2373(m, b)
	a = m.M
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = Fn4459(m, f, w, 16904163, e)
	a = m.M
	g = v
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		c = g
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		c = g
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = g
	goto a
e:
	y = Fn910(m, f, b, 16873681, d)
	a = m.M
	g = y
	goto f
}
func Fn7918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	if l3 != 0 {
		goto b
	}
	if l4 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if b == 0 {
		goto a
	}
b:
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, d, 16803550)
	a = m.M
	return c
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	g = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn4467(m, g, 16851516)
	a = m.M
	return 0
}
func Fn7921(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn920(m, 19708336, a+12, -2147483647, 0)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn7933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn7934(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = l0 + 24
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
	return 0
}
func Fn7951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, l, c, n, o, b, f, g, p, q, d, r, h, i int32
	e = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(-1 < j) {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, l, 16902160)
		a = m.M
		return k
	}
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = m.G0
	b = o - 32
	m.G0 = b
	f = Fn9199(m, n, b+8)
	a = m.M
	if f != 0 {
		d = f
		goto a
	}
	g = 59
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 2 {
		d = g
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if q&36 != 0 {
		d = g
		goto a
	}
	h = 1
b:
	m.G0 = b + 32
	if c != 0 {
		goto c
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = d
	h = r
	goto b
d:
	if h != 0 {
		goto e
	}
	i = 19571624
f:
	return i
c:
	Fn5299(m, c)
	a = m.M
	goto d
e:
	i = 19571608
	goto f
}
func Fn7987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, i, j, t, n, b, u, f, g, v, w, d, x, o, h, p int32
	var c, y, q, k, l, r, e int32
	_, _ = x, y
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(s+16)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j == 0 {
		b = i
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t != 1 {
		b = i
		goto b
	}
	n = Fn5587(m, j)
	a = m.M
	if n == -1 {
		goto c
	}
	b = n + i
b:
	if 1024 < uint32(b) {
		goto d
	}
	e = b<<4 + 19674560
a:
	return e
c:
	return 0
d:
	if 1073741823 < uint32(b) {
		goto e
	}
	u = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == u {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = w + -1
	Fn2386(m, g)
	a = m.M
	h = g
g:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	p = 8
	*(*int32)(unsafe.Add(a, uint32(h+p))) = p
	e = h
	goto a
e:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	y = Fn4493(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		x = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = o + 1
i:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = q + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 16
	k = b
	l = c + 12
k:
	*(*int32)(unsafe.Add(a, uint32(l))) = k & 1073741823
	r = int32(uint32(k) >> 30)
	if r != 0 {
		k = r
		l = l + 4
		goto k
	}
	e = c
	goto a
}
func Fn7991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn7995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	if l3 != 0 {
		goto b
	}
	if l4 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if b == 0 {
		goto a
	}
b:
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, d, 16803731)
	a = m.M
	return c
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	g = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn4467(m, g, 16875626)
	a = m.M
	return 0
}
func Fn8064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	if l3 != 0 {
		goto b
	}
	if l4 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if b == 0 {
		goto a
	}
b:
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, d, 16803731)
	a = m.M
	return c
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	g = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn4467(m, g, 16875626)
	a = m.M
	return 0
}
func Fn8094(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e int32
	c = l0 + 68
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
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
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	return
}
func Fn8120(m *base.Module, l0 int32) int32 {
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
	g = Fn1802(m, b, 21, 1, 0)
	a = m.M
	m.G0 = b + c
	return g
}
func Fn8131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 0 < d {
		b = *(*int32)(unsafe.Add(a, uint32(l0+40)))
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		}
		return b
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, f, 16798682)
	a = m.M
	return e
}
func Fn8132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, u, v, w, b, x, f, g, y, z, d, A, k, h int32
	var l, n, c, B, o, p, i, j, q, e int32
	_, _ = A, B
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(0 < r) {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, t, 16798682)
		a = m.M
		return s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != 0 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, w, 16930704)
		a = m.M
		return v
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if 1029 < uint32(b+5) {
		goto b
	}
	e = b<<4 + 19674560
a:
	return e
b:
	if 2147483646 < uint32(b+1073741823) {
		goto c
	}
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == x {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = z + -1
	Fn2386(m, g)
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
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto f
	}
	B = Fn4493(m)
	a = m.M
	e = 0
	goto a
d:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		A = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = k + 1
g:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto e
f:
	o = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = p + 1
h:
	Fn2386(m, c)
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
func Fn8149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, u, v, w, b, x, f, g, y, z, d, A, k, h int32
	var l, n, c, B, o, p, i, j, q, e int32
	_, _ = A, B
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if !(0 < r) {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, t, 16798682)
		a = m.M
		return s
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if u != 0 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, w, 16902160)
		a = m.M
		return v
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 1029 < uint32(b+5) {
		goto b
	}
	e = b<<4 + 19674560
a:
	return e
b:
	if 2147483646 < uint32(b+1073741823) {
		goto c
	}
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == x {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = z + -1
	Fn2386(m, g)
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
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto f
	}
	B = Fn4493(m)
	a = m.M
	e = 0
	goto a
d:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		A = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = k + 1
g:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto e
f:
	o = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = p + 1
h:
	Fn2386(m, c)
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
func Fn8153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f int32
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if 1 <= c {
		goto a
	}
	b = 16798682
b:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, f, b)
	a = m.M
	return e
c:
	return 19571608
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if d == 0 {
		goto c
	}
	b = 16902160
	goto b
}
func Fn8154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f int32
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if 1 <= c {
		goto a
	}
	b = 16798682
b:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, f, b)
	a = m.M
	return e
c:
	return 19571608
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if d == 0 {
		goto c
	}
	b = 16902160
	goto b
}
func Fn8155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f int32
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if 1 <= c {
		goto a
	}
	b = 16798682
b:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, f, b)
	a = m.M
	return e
c:
	return 19571608
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if d == 0 {
		goto c
	}
	b = 16902160
	goto b
}
func Fn8160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f int32
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if 1 <= c {
		goto a
	}
	b = 16798682
b:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, f, b)
	a = m.M
	return e
c:
	return 19571624
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if d == 0 {
		goto c
	}
	b = 16902160
	goto b
}
func Fn8174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn8222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn8241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn8242(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != 0 {
		if b < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0+12))) = b + -1
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
		}
		return c
	}
	return 0
}
func Fn8254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn8255(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f == 0 {
	} else {
		Fn3649(m, l0)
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
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8258(m *base.Module, l0 int32) {
	a := m.M
	var f, k, g, l, h, P, n, o, Q, R, S, p, T, U, q, c int32
	var r, s, t, V, d, u, e, v, w, x, W, y, z, A, b, i int32
	var B, C, D, X, E, F, j, G, Y, H, Z, I, aa, ab, J, ac int32
	var ad, K, L, N, O int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
		goto e
	}
	l = -4
	h = l0 + l
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	n = P & l
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	o = g + 4
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Q&3 | n
	R = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	p = S + 3824
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = T + -1
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U & 1
e:
	q = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	t = l0 + 12
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	if V < 1 {
		goto f
	}
	d = l0 + 24
	u = 0
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	x = u + 1
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	if x < W {
		d = d + 4
		u = x
		goto g
	}
f:
	y = l0 + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	if z == A {
		goto a
	}
	b = z
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 1 {
		goto i
	}
	if 1073741823 < i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + -1
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(X+84)))
	F = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	if j == 0 {
		goto k
	}
	G = -4
	Y = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	H = Y & G
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = Z
	I = j + 4
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aa&3 | H
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	J = ab + 3824
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + -1
k:
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	K = ad + 3752
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L < 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = L + -1
l:
	Fn2592(m, l0+(E<<17>>31-base.B2i32(E&24 != 0))<<3)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	return
a:
	goto j
i:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = b + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	Fn2323(m, b)
	a = m.M
	if D != 0 {
		b = D
		goto h
	}
	goto a
	goto a
}
func Fn8275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, n, c, o, d, p, f, q, g, e, h, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn1789(m, l1, b+12)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l == 0 {
		c = k
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, n, 16788227)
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
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[186]))))
	e = base.B2i32(o&3 != 0)
a:
	if e != 0 {
		goto d
	}
	h = 19571624
e:
	i = h
f:
	return i
c:
	d = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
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
	h = 19571608
	goto e
}
func Fn8277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, o, p, b, q, d, r, g, s, h, i, t, j, u int32
	var k, e, v, f int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = Fn1789(m, l1, c+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		b = n
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, p, 16788227)
	a = m.M
	b = -1
c:
	m.G0 = c + 16
	if b == -1 {
		goto d
	}
	if 127 < uint32(b) {
		e = b
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))))
	e = q
a:
	v = Fn1784(m, e)
	a = m.M
	f = v
b:
	return f
d:
	d = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if g == d {
		h = d
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = s
e:
	if h != 0 {
		f = d
		goto b
	}
	i = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if j == i {
		k = i
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = u
f:
	if k != 0 {
		f = d
		goto b
	}
	e = -1
	goto a
}
func Fn8278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, q, r, s, d, f, t, g, u, h, b, v, w, i, j int32
	var k, x, y, e, l, z, n, A, o, B int32
	p = m.G0
	c = p - 16
	m.G0 = c
	q = Fn1789(m, l1, c+12)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 0 {
		d = q
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, s, 16788227)
	a = m.M
	d = -1
b:
	m.G0 = c + 16
	if d != -1 {
		b = d
		goto a
	}
	f = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if g == f {
		h = f
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = u
c:
	if h == 0 {
		b = -1
		goto a
	}
	return 0
a:
	if 1114111 < uint32(b) {
		i = 0
		goto d
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[82]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<8|b&127<<1)+uint32(_consts[83]))))
	i = w
d:
	j = i << 4
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[85]))))
	if x&64 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(k&65535<<2)+uint32(_consts[189])))
	e = y
f:
	if e != -1 {
		goto g
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if n == l {
		o = l
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = A
h:
	if o != 0 {
		return 0
	}
g:
	B = Fn1784(m, e)
	a = m.M
	return B
e:
	e = k + b
	goto f
}
func Fn8283(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, c, d, j, k, l, n, o, e, f, g, h int32
	b = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	c = Fn2347(m, i)
	a = m.M
	if c == b {
		h = b
	} else {
		d = l0 + 40
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		k = Fn5202(m, l0+44, j<<2)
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
func Fn8303(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	_ = d
	switch l0 + 10 {
	case 0:
		goto a
	case 1:
		goto b
	default:
	case 7:
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4467(m, e, 16896914)
	a = m.M
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	d = Fn1228(m, c)
	a = m.M
	return
c:
	b = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn4467(m, b, 16931502)
	a = m.M
	return
}
func Fn8340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn8341(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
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
	return 0
}
func Fn8385(m *base.Module, l0 int32, l1 int32) int32 {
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
			i = Fn5066(m, d, 4156, c)
			a = m.M
			if i == -1 {
				e = 0
			} else {
				e = 19571608
			}
			return e
		}
		return 19571608
	}
	return 19571624
}
func Fn8386(m *base.Module, l0 int32) {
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
		p = *(*int32)(unsafe.Add(a, _consts[7]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
	Fn3649(m, l0)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, i, f, j, g, h, b int32
	c = 0
	d = Fn5057(m, l0+8, base.I64_extend_i32_s(int32(-1))*1000000000, 11)
	a = m.M
	switch d {
	case 0:
		goto b
	default:
	case 2:
		b = c
		goto a
	}
c:
	if d == 1 {
		goto d
	}
	h = 19571624
e:
	b = h
a:
	return b
b:
	e = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	f = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if f == e {
		g = e
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(f+4)))
	g = j
f:
	if g != 0 {
		b = c
		goto a
	}
	goto c
d:
	h = 19571608
	goto e
}
func Fn8397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, c, f, d, g, b, l, h, i, j, n, o int32
	_ = l
	if l2 == 3 {
		goto c
	}
	e = 3
	k = Fn4626(m, 16940569, l2, e, e)
	a = m.M
	if k == 0 {
		return 0
	}
c:
	c = l0 + 8
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f&1 == 0 {
		goto a
	}
	d = f
d:
	if d&2 == 0 {
		goto e
	}
	Fn5157(m, c, 1905, c)
	a = m.M
	j = 0
f:
	if !(j <= -1) {
		return 19619644
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4467(m, o, 16872254)
	a = m.M
	return n
b:
	j = i
	goto f
a:
	i = -1
	goto b
e:
	g = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = base.B2i32(b == d&255)
	if b == d&255 {
		goto g
	}
	h = b
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
	if b == d&255 {
		i = g
		goto b
	}
	if b&1 != 0 {
		d = b
		goto d
	}
	goto a
g:
	h = g
	goto h
}
func Fn8398(m *base.Module, l0 int32) {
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
		p = *(*int32)(unsafe.Add(a, _consts[7]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
	Fn3649(m, l0)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, o, f, g, h, b, i, p, j, q, k, l, c int32
	var n, r int64
	d = 0
	n = Fn5697(m)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if n != r {
		goto b
	}
	e = l0 + 24
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o + f
	b = f
c:
	switch b {
	case 0:
		goto d
	default:
	case 2:
		c = d
		goto a
	}
e:
	if b == 1 {
		goto f
	}
	l = 19571624
g:
	c = l
a:
	return c
d:
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if j == i {
		k = i
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = q
h:
	if k != 0 {
		c = d
		goto a
	}
	goto e
b:
	g = Fn5057(m, l0+8, base.I64_extend_i32_s(int32(-1))*1000000000, 11)
	a = m.M
	if g != 1 {
		h = g
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = n
	h = 1
i:
	b = h
	goto c
f:
	l = 19571608
	goto g
}
func Fn8409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, p, b, h, i, j, e, q, k, l, d, n, c, r, o, f int32
	var s, t int32
	var u, v int64
	_, _ = q, r
	if l2 == 3 {
		goto c
	}
	g = 3
	p = Fn4626(m, 16940569, l2, g, g)
	a = m.M
	if p == 0 {
		return 0
	}
c:
	b = l0 + 8
	u = Fn5697(m)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if u != v {
		f = -1
		goto a
	}
	h = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i + -1
e:
	f = 0
a:
	if !(f <= -1) {
		return 19619644
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4467(m, t, 16872222)
	a = m.M
	return s
d:
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 0
	j = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = base.B2i32(e == 1)
	if e == 1 {
		goto f
	}
	k = e
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	if e == 1 {
		f = j
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l&1 == 0 {
		goto b
	}
	d = l
h:
	if d&2 == 0 {
		goto i
	}
	Fn5157(m, b, 1905, b)
	a = m.M
	goto e
f:
	k = j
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
	n = 0
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	r = base.B2i32(c == d&255)
	if c == d&255 {
		goto k
	}
	o = c
l:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	if c == d&255 {
		f = n
		goto a
	}
	if c&1 != 0 {
		d = c
		goto h
	}
	goto j
k:
	o = n
	goto l
}
func Fn8410(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
	} else {
		Fn3649(m, l0)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8422(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	return 0
}
func Fn8423(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	return
}
func Fn8424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, D, q, d, h, E, b, F, G, H, i, I, r, J, s, K int32
	var e, j, L, N, f, O, t, c, u, v int32
	var w, k, x, g, l, y, z, n, A, B int64
	var C, o float64
	_ = H
	p = 0
	D = m.G0
	q = 16
	d = D - q
	m.G0 = d
	h = d + 8
	E = m.G0
	b = E - q
	m.G0 = b
	F = Fn9177(m, 19551288, b)
	a = m.M
	if F == p {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[150]))
	H = Fn4497(m, G)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	r = -1
g:
	m.G0 = b + 16
	if r < 0 {
		v = p
		goto h
	}
	n = *(*int64)(unsafe.Add(a, uint32(d)+8))
	J = m.G0
	s = J - 16
	A = 1000000000
	B = base.I64_div_s(n, A)
	if n-B*A != 0 {
		goto i
	}
	o = base.F64_convert_i64_s(B)
j:
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = o
	K = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if j == K {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = N + -1
	c = j
a:
	Fn2386(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+8))) = o
	u = c
l:
	v = u
h:
	m.G0 = d + 16
	return v
e:
	w = 9223372036854775807
	k = *(*int64)(unsafe.Add(a, uint32(b)))
	x = k + 9223372036
	if uint64(x) < 18446744073 {
		goto m
	}
	g = k>>63 ^ w
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = base.I64_extend_i32_s(i)
	if i < 1 {
		goto o
	}
	if l^9223372036854775807 < g {
		z = w
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(h))) = g + l
	if 18446744073 <= uint64(x) {
		goto d
	}
	r = 0
	goto g
m:
	g = k * 1000000000
	goto n
d:
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, I, 16800950)
	a = m.M
	goto f
b:
	*(*int64)(unsafe.Add(a, uint32(h))) = z
	goto d
o:
	if i == 0 {
		goto c
	}
	y = int64(-9223372036854775807 - 1)
	if y-l <= g {
		goto c
	}
	z = y
	goto b
i:
	C = base.F64_convert_i64_s(n)
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = C
	o = base.F64_div(C, float64(1e+09))
	goto j
k:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		O = Fn4493(m)
		a = m.M
		u = O
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19603868
	t = *(*int32)(unsafe.Add(a, _consts[166]))
	if 1073741823 < t {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = t + 1
	c = f
	goto a
}
func Fn8425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, I, v, f, l, J, c, K, L, N, n, O, w, P, g, h int32
	var Q, R, d, S, x, i, o, y, z, p, j, q, e, A int32
	var B, r, C, k, s, D, E, b, F, G, t, H int64
	_, _ = N, S
	u = 0
	I = m.G0
	v = 16
	f = I - v
	m.G0 = f
	l = f + 8
	J = m.G0
	c = J - v
	m.G0 = c
	K = Fn9177(m, 19551288, c)
	a = m.M
	if K == u {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[150]))
	N = Fn4497(m, L)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	w = -1
g:
	m.G0 = c + 16
	if w < 0 {
		A = u
		goto h
	}
	b = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if 1029 < uint64(b+5) {
		goto i
	}
	e = base.I32_wrap_i64(b)<<4 + 19674560
a:
	A = e
h:
	m.G0 = f + 16
	return A
e:
	B = 9223372036854775807
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	C = r + 9223372036
	if uint64(C) < 18446744073 {
		goto j
	}
	k = r>>63 ^ B
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = base.I64_extend_i32_s(n)
	if n < 1 {
		goto l
	}
	if s^9223372036854775807 < k {
		E = B
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l))) = k + s
	if 18446744073 <= uint64(C) {
		goto d
	}
	w = 0
	goto g
j:
	k = r * 1000000000
	goto k
d:
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, O, 16800950)
	a = m.M
	goto f
b:
	*(*int64)(unsafe.Add(a, uint32(l))) = E
	goto d
l:
	if n == 0 {
		goto c
	}
	D = int64(-9223372036854775807 - 1)
	if D-s <= k {
		goto c
	}
	E = D
	goto b
i:
	if 2147483646 < uint64(b+1073741823) {
		goto m
	}
	P = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if h == P {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = R + -1
	Fn2386(m, h)
	a = m.M
	i = h
o:
	o = base.I32_wrap_i64(b)
	y = o >> 31
	*(*int32)(unsafe.Add(a, uint32(i+12))) = o ^ y - y
	z = 8
	*(*int32)(unsafe.Add(a, uint32(i+z))) = int32(uint32(o)>>30)&2 | z
	e = i
	goto a
m:
	F = b >> 63
	G = b ^ F - F
	if uint64(G) < 1152921504606846976 {
		goto p
	}
	p = 3
q:
	j = Fn1781(m, p)
	a = m.M
	if j != 0 {
		goto r
	}
	e = 0
	goto a
n:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		S = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = x + 1
s:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = p<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	q = j + 12
	t = G
t:
	*(*int32)(unsafe.Add(a, uint32(q))) = base.I32_wrap_i64(t) & 1073741823
	H = int64(uint64(t) >> 30)
	if H != 0 {
		q = q + 4
		t = H
		goto t
	}
	e = j
	goto a
p:
	p = 2
	goto q
}
func Fn8440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, e, j, k, h, f, i, l, n, d, o, p, q, r, s int32
	var b, v, w, x, t, u int32
	g = 0
	c = Fn3310(m, 16897043)
	a = m.M
	if c == g {
		b = g
		goto a
	}
	e = Fn3310(m, 16897312)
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
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = Fn900(m, w, b, l1, v)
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
	Fn2323(m, b)
	a = m.M
d:
	return x
c:
	Fn2323(m, c)
	a = m.M
	b = s
	goto a
f:
	f = Fn4799(m, c)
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
	Fn2323(m, e)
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
	i = Fn2349(m, f, e)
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
	Fn2323(m, f)
	a = m.M
	d = i
	goto b
}
func Fn8441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, D, q, d, h, E, b, F, G, H, i, I, r, J, s, K int32
	var e, j, L, N, f, O, t, c, u, v int32
	var w, k, x, g, l, y, z, n, A, B int64
	var C, o float64
	_ = H
	p = 0
	D = m.G0
	q = 16
	d = D - q
	m.G0 = d
	h = d + 8
	E = m.G0
	b = E - q
	m.G0 = b
	F = Fn9177(m, 19551284, b)
	a = m.M
	if F == p {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[150]))
	H = Fn4497(m, G)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	r = -1
g:
	m.G0 = b + 16
	if r < 0 {
		v = p
		goto h
	}
	n = *(*int64)(unsafe.Add(a, uint32(d)+8))
	J = m.G0
	s = J - 16
	A = 1000000000
	B = base.I64_div_s(n, A)
	if n-B*A != 0 {
		goto i
	}
	o = base.F64_convert_i64_s(B)
j:
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = o
	K = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if j == K {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = N + -1
	c = j
a:
	Fn2386(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+8))) = o
	u = c
l:
	v = u
h:
	m.G0 = d + 16
	return v
e:
	w = 9223372036854775807
	k = *(*int64)(unsafe.Add(a, uint32(b)))
	x = k + 9223372036
	if uint64(x) < 18446744073 {
		goto m
	}
	g = k>>63 ^ w
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = base.I64_extend_i32_s(i)
	if i < 1 {
		goto o
	}
	if l^9223372036854775807 < g {
		z = w
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(h))) = g + l
	if 18446744073 <= uint64(x) {
		goto d
	}
	r = 0
	goto g
m:
	g = k * 1000000000
	goto n
d:
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, I, 16800950)
	a = m.M
	goto f
b:
	*(*int64)(unsafe.Add(a, uint32(h))) = z
	goto d
o:
	if i == 0 {
		goto c
	}
	y = int64(-9223372036854775807 - 1)
	if y-l <= g {
		goto c
	}
	z = y
	goto b
i:
	C = base.F64_convert_i64_s(n)
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = C
	o = base.F64_div(C, float64(1e+09))
	goto j
k:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		O = Fn4493(m)
		a = m.M
		u = O
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19603868
	t = *(*int32)(unsafe.Add(a, _consts[166]))
	if 1073741823 < t {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = t + 1
	c = f
	goto a
}
func Fn8442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, I, v, f, l, J, c, K, L, N, n, O, w, P, g, h int32
	var Q, R, d, S, x, i, o, y, z, p, j, q, e, A int32
	var B, r, C, k, s, D, E, b, F, G, t, H int64
	_, _ = N, S
	u = 0
	I = m.G0
	v = 16
	f = I - v
	m.G0 = f
	l = f + 8
	J = m.G0
	c = J - v
	m.G0 = c
	K = Fn9177(m, 19551284, c)
	a = m.M
	if K == u {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[150]))
	N = Fn4497(m, L)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	w = -1
g:
	m.G0 = c + 16
	if w < 0 {
		A = u
		goto h
	}
	b = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if 1029 < uint64(b+5) {
		goto i
	}
	e = base.I32_wrap_i64(b)<<4 + 19674560
a:
	A = e
h:
	m.G0 = f + 16
	return A
e:
	B = 9223372036854775807
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	C = r + 9223372036
	if uint64(C) < 18446744073 {
		goto j
	}
	k = r>>63 ^ B
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = base.I64_extend_i32_s(n)
	if n < 1 {
		goto l
	}
	if s^9223372036854775807 < k {
		E = B
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l))) = k + s
	if 18446744073 <= uint64(C) {
		goto d
	}
	w = 0
	goto g
j:
	k = r * 1000000000
	goto k
d:
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, O, 16800950)
	a = m.M
	goto f
b:
	*(*int64)(unsafe.Add(a, uint32(l))) = E
	goto d
l:
	if n == 0 {
		goto c
	}
	D = int64(-9223372036854775807 - 1)
	if D-s <= k {
		goto c
	}
	E = D
	goto b
i:
	if 2147483646 < uint64(b+1073741823) {
		goto m
	}
	P = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if h == P {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = R + -1
	Fn2386(m, h)
	a = m.M
	i = h
o:
	o = base.I32_wrap_i64(b)
	y = o >> 31
	*(*int32)(unsafe.Add(a, uint32(i+12))) = o ^ y - y
	z = 8
	*(*int32)(unsafe.Add(a, uint32(i+z))) = int32(uint32(o)>>30)&2 | z
	e = i
	goto a
m:
	F = b >> 63
	G = b ^ F - F
	if uint64(G) < 1152921504606846976 {
		goto p
	}
	p = 3
q:
	j = Fn1781(m, p)
	a = m.M
	if j != 0 {
		goto r
	}
	e = 0
	goto a
n:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		S = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = x + 1
s:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = p<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	q = j + 12
	t = G
t:
	*(*int32)(unsafe.Add(a, uint32(q))) = base.I32_wrap_i64(t) & 1073741823
	H = int64(uint64(t) >> 30)
	if H != 0 {
		q = q + 4
		t = H
		goto t
	}
	e = j
	goto a
p:
	p = 2
	goto q
}
func Fn8443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, F, G, s, e, H, I, J, K, L, N, t, O, i, o, P int32
	var Q, j, R, u, f, v int32
	var S, T, c, b, k, U, V, g, l, w, W, x, y, X, z, d int64
	var n, A, B, p, h, C, D int64
	var E, q float64
	_, _ = F, H
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	F = 0
	G = m.G0
	s = 16
	e = G - s
	m.G0 = e
	H = Fn9177(m, 19551284, e)
	a = m.M
	S = *(*int64)(unsafe.Add(a, _consts[190]))
	T = *(*int64)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, _consts[191]))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + s
	c = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(T-S), float64(1e+09)), base.F64_convert_i32_s(I)), base.F64_convert_i32_s(J)))
	if c == -1 {
		K = 0
		L = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, L, 16925500)
		a = m.M
		return K
	}
	b = *(*int64)(unsafe.Add(a, uint32(r+8)))
	k = *(*int64)(unsafe.Add(a, uint32(r+16)))
	if k != 1 {
		goto f
	}
	if b == 0 {
		goto b
	}
	U = base.I64_div_s(int64(-9223372036854775807-1), b)
	if c < U {
		goto g
	}
	V = base.I64_div_s(int64(9223372036854775807), b)
	if c <= V {
		goto b
	}
g:
	h = c>>63 ^ 9223372036854775807
c:
	N = m.G0
	t = N - 16
	C = 1000000000
	D = base.I64_div_s(h, C)
	if h-D*C != 0 {
		goto h
	}
	q = base.F64_convert_i64_s(D)
i:
	*(*float64)(unsafe.Add(a, uint32(t)+8)) = q
	O = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	if o == O {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32]))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = Q + -1
	f = o
d:
	Fn2386(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = q
	v = f
k:
	return v
f:
	g = base.I64_div_s(c, k)
	if base.B2i32(b == 0) == 0 {
		goto l
	}
	z = 0
m:
	d = z
	n = g * b
n:
	if d < 1 {
		goto o
	}
	A = 9223372036854775807
	if n <= d^A {
		goto a
	}
	p = A
e:
	h = p
	goto c
b:
	h = b * c
	goto c
l:
	l = c - g*k
	w = base.I64_div_s(int64(-9223372036854775807-1), b)
	if l < w {
		goto p
	}
	W = base.I64_div_s(int64(9223372036854775807), b)
	if l <= W {
		goto q
	}
p:
	x = l>>63 ^ 9223372036854775807
r:
	y = base.I64_div_s(x, k)
	if g < w {
		goto s
	}
	X = base.I64_div_s(int64(9223372036854775807), b)
	if g <= X {
		z = y
		goto m
	}
s:
	d = y
	n = g>>63 ^ 9223372036854775807
	goto n
q:
	x = l * b
	goto r
a:
	p = n + d
	goto e
o:
	if d == 0 {
		goto a
	}
	B = int64(-9223372036854775807 - 1)
	if n < B-d {
		p = B
		goto e
	}
	goto a
h:
	E = base.F64_convert_i64_s(h)
	*(*float64)(unsafe.Add(a, uint32(t)+8)) = E
	q = base.F64_div(E, float64(1e+09))
	goto i
j:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		R = Fn4493(m)
		a = m.M
		v = R
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19603868
	u = *(*int32)(unsafe.Add(a, _consts[166]))
	if 1073741823 < u {
		f = j
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = u + 1
	f = j
	goto d
}
func Fn8444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, K, L, x, f, N, O, P, Q, R, S, j, k, T, U, g int32
	var V, y, l, r, z, A, s, n, t, h int32
	var W, X, d, b, o, Y, Z, i, p, B, aa, C, D, ab, E, e int64
	var q, F, G, u, c, H, I, v, J int64
	_, _, _ = K, N, V
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	K = 0
	L = m.G0
	x = 16
	f = L - x
	m.G0 = f
	N = Fn9177(m, 19551284, f)
	a = m.M
	W = *(*int64)(unsafe.Add(a, _consts[190]))
	X = *(*int64)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, _consts[191]))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + x
	d = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(X-W), float64(1e+09)), base.F64_convert_i32_s(O)), base.F64_convert_i32_s(P)))
	if d == -1 {
		Q = 0
		R = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, R, 16925500)
		a = m.M
		return Q
	}
	b = *(*int64)(unsafe.Add(a, uint32(w+8)))
	o = *(*int64)(unsafe.Add(a, uint32(w+16)))
	if o != 1 {
		goto f
	}
	if b == 0 {
		goto c
	}
	Y = base.I64_div_s(int64(-9223372036854775807-1), b)
	if d < Y {
		goto g
	}
	Z = base.I64_div_s(int64(9223372036854775807), b)
	if d <= Z {
		goto c
	}
g:
	c = d>>63 ^ 9223372036854775807
d:
	if 1029 < uint64(c+5) {
		goto h
	}
	h = base.I32_wrap_i64(c)<<4 + 19674560
a:
	return h
f:
	i = base.I64_div_s(d, o)
	if base.B2i32(b == 0) == 0 {
		goto i
	}
	E = 0
j:
	e = E
	q = i * b
k:
	if e < 1 {
		goto l
	}
	F = 9223372036854775807
	if q <= e^F {
		goto b
	}
	u = F
e:
	c = u
	goto d
c:
	c = b * d
	goto d
i:
	p = d - i*o
	B = base.I64_div_s(int64(-9223372036854775807-1), b)
	if p < B {
		goto m
	}
	aa = base.I64_div_s(int64(9223372036854775807), b)
	if p <= aa {
		goto n
	}
m:
	C = p>>63 ^ 9223372036854775807
o:
	D = base.I64_div_s(C, o)
	if i < B {
		goto p
	}
	ab = base.I64_div_s(int64(9223372036854775807), b)
	if i <= ab {
		E = D
		goto j
	}
p:
	e = D
	q = i>>63 ^ 9223372036854775807
	goto k
n:
	C = p * b
	goto o
b:
	u = q + e
	goto e
l:
	if e == 0 {
		goto b
	}
	G = int64(-9223372036854775807 - 1)
	if q < G-e {
		u = G
		goto e
	}
	goto b
h:
	if 2147483646 < uint64(c+1073741823) {
		goto q
	}
	S = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	if k == S {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))) = U + -1
	Fn2386(m, k)
	a = m.M
	l = k
s:
	r = base.I32_wrap_i64(c)
	z = r >> 31
	*(*int32)(unsafe.Add(a, uint32(l+12))) = r ^ z - z
	A = 8
	*(*int32)(unsafe.Add(a, uint32(l+A))) = int32(uint32(r)>>30)&2 | A
	h = l
	goto a
q:
	H = c >> 63
	I = c ^ H - H
	if uint64(I) < 1152921504606846976 {
		goto t
	}
	s = 3
u:
	n = Fn1781(m, s)
	a = m.M
	if n != 0 {
		goto v
	}
	h = 0
	goto a
r:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		V = Fn4493(m)
		a = m.M
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = y + 1
w:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	l = g
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = s<<3 | base.I32_wrap_i64(int64(uint64(c)>>62))&2
	t = n + 12
	v = I
x:
	*(*int32)(unsafe.Add(a, uint32(t))) = base.I32_wrap_i64(v) & 1073741823
	J = int64(uint64(v) >> 30)
	if J != 0 {
		t = t + 4
		v = J
		goto x
	}
	h = n
	goto a
t:
	s = 2
	goto u
}
func Fn8445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, D, q, d, h, E, b, F, G, H, i, I, r, J, s, K int32
	var e, j, L, N, f, O, t, c, u, v int32
	var w, k, x, g, l, y, z, n, A, B int64
	var C, o float64
	_ = H
	p = 0
	D = m.G0
	q = 16
	d = D - q
	m.G0 = d
	h = d + 8
	E = m.G0
	b = E - q
	m.G0 = b
	F = Fn9177(m, 19551284, b)
	a = m.M
	if F == p {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[150]))
	H = Fn4497(m, G)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	r = -1
g:
	m.G0 = b + 16
	if r < 0 {
		v = p
		goto h
	}
	n = *(*int64)(unsafe.Add(a, uint32(d)+8))
	J = m.G0
	s = J - 16
	A = 1000000000
	B = base.I64_div_s(n, A)
	if n-B*A != 0 {
		goto i
	}
	o = base.F64_convert_i64_s(B)
j:
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = o
	K = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if j == K {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = N + -1
	c = j
a:
	Fn2386(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+8))) = o
	u = c
l:
	v = u
h:
	m.G0 = d + 16
	return v
e:
	w = 9223372036854775807
	k = *(*int64)(unsafe.Add(a, uint32(b)))
	x = k + 9223372036
	if uint64(x) < 18446744073 {
		goto m
	}
	g = k>>63 ^ w
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = base.I64_extend_i32_s(i)
	if i < 1 {
		goto o
	}
	if l^9223372036854775807 < g {
		z = w
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(h))) = g + l
	if 18446744073 <= uint64(x) {
		goto d
	}
	r = 0
	goto g
m:
	g = k * 1000000000
	goto n
d:
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, I, 16800950)
	a = m.M
	goto f
b:
	*(*int64)(unsafe.Add(a, uint32(h))) = z
	goto d
o:
	if i == 0 {
		goto c
	}
	y = int64(-9223372036854775807 - 1)
	if y-l <= g {
		goto c
	}
	z = y
	goto b
i:
	C = base.F64_convert_i64_s(n)
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = C
	o = base.F64_div(C, float64(1e+09))
	goto j
k:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		O = Fn4493(m)
		a = m.M
		u = O
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19603868
	t = *(*int32)(unsafe.Add(a, _consts[166]))
	if 1073741823 < t {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = t + 1
	c = f
	goto a
}
func Fn8446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, I, v, f, l, J, c, K, L, N, n, O, w, P, g, h int32
	var Q, R, d, S, x, i, o, y, z, p, j, q, e, A int32
	var B, r, C, k, s, D, E, b, F, G, t, H int64
	_, _ = N, S
	u = 0
	I = m.G0
	v = 16
	f = I - v
	m.G0 = f
	l = f + 8
	J = m.G0
	c = J - v
	m.G0 = c
	K = Fn9177(m, 19551284, c)
	a = m.M
	if K == u {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[150]))
	N = Fn4497(m, L)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	w = -1
g:
	m.G0 = c + 16
	if w < 0 {
		A = u
		goto h
	}
	b = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if 1029 < uint64(b+5) {
		goto i
	}
	e = base.I32_wrap_i64(b)<<4 + 19674560
a:
	A = e
h:
	m.G0 = f + 16
	return A
e:
	B = 9223372036854775807
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	C = r + 9223372036
	if uint64(C) < 18446744073 {
		goto j
	}
	k = r>>63 ^ B
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = base.I64_extend_i32_s(n)
	if n < 1 {
		goto l
	}
	if s^9223372036854775807 < k {
		E = B
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l))) = k + s
	if 18446744073 <= uint64(C) {
		goto d
	}
	w = 0
	goto g
j:
	k = r * 1000000000
	goto k
d:
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, O, 16800950)
	a = m.M
	goto f
b:
	*(*int64)(unsafe.Add(a, uint32(l))) = E
	goto d
l:
	if n == 0 {
		goto c
	}
	D = int64(-9223372036854775807 - 1)
	if D-s <= k {
		goto c
	}
	E = D
	goto b
i:
	if 2147483646 < uint64(b+1073741823) {
		goto m
	}
	P = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if h == P {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = R + -1
	Fn2386(m, h)
	a = m.M
	i = h
o:
	o = base.I32_wrap_i64(b)
	y = o >> 31
	*(*int32)(unsafe.Add(a, uint32(i+12))) = o ^ y - y
	z = 8
	*(*int32)(unsafe.Add(a, uint32(i+z))) = int32(uint32(o)>>30)&2 | z
	e = i
	goto a
m:
	F = b >> 63
	G = b ^ F - F
	if uint64(G) < 1152921504606846976 {
		goto p
	}
	p = 3
q:
	j = Fn1781(m, p)
	a = m.M
	if j != 0 {
		goto r
	}
	e = 0
	goto a
n:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		S = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = x + 1
s:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = p<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	q = j + 12
	t = G
t:
	*(*int32)(unsafe.Add(a, uint32(q))) = base.I32_wrap_i64(t) & 1073741823
	H = int64(uint64(t) >> 30)
	if H != 0 {
		q = q + 4
		t = H
		goto t
	}
	e = j
	goto a
p:
	p = 2
	goto q
}
func Fn8459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, c, g, d, h int32
	if uint32(l2+-1) < 2 {
		goto a
	}
	e = Fn4626(m, 16777783, l2, 1, 2)
	a = m.M
	if e == 0 {
		return 0
	}
a:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		c = 0
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = f
b:
	g = Fn2373(m, b)
	a = m.M
	if g != 0 {
		goto c
	}
	d = 19649712
d:
	h = Fn3633(m, d, b, c)
	a = m.M
	return h
c:
	d = 19649924
	goto d
}
func Fn8463(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	return 0
}
func Fn8464(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	return
}
func Fn8489(m *base.Module, l0 int32) {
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
		p = *(*int32)(unsafe.Add(a, _consts[7]))
		i = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = r & 1
	}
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, d, u, v, h, b, i, j, k, l, n, o, e, p int32
	var w, q, x, r, s, t int32
	if l1 == 19619644 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		t = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	return l0
a:
	return t
c:
	if l1 != 0 {
		goto d
	}
	Fn4503(m, 16937512, 68)
	a = m.M
	s = 0
e:
	t = s
	goto a
d:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if d == g {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = v + -1
	Fn2386(m, d)
	a = m.M
	b = d
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
i:
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	l = *(*int32)(unsafe.Add(a, uint32(k+3836)))
	n = l + 4
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	e = b + -8
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	p = b + -4
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o | w&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 224
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	q = k + 3824
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	r = b
j:
	s = r
	goto e
f:
	h = Fn4588(m, 19577000)
	a = m.M
	if h == 0 {
		r = g
		goto j
	}
	b = h
	goto g
}
func Fn8507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, d, u, v, h, b, i, j, k, l, n, o, e, p int32
	var w, q, x, r, s, t int32
	if l1 == 19619644 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		t = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	return l0
a:
	return t
c:
	if l1 != 0 {
		goto d
	}
	Fn4503(m, 16937512, 68)
	a = m.M
	s = 0
e:
	t = s
	goto a
d:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if d == g {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = v + -1
	Fn2386(m, d)
	a = m.M
	b = d
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
i:
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	l = *(*int32)(unsafe.Add(a, uint32(k+3836)))
	n = l + 4
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	e = b + -8
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	p = b + -4
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o | w&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 224
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	q = k + 3824
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	r = b
j:
	s = r
	goto e
f:
	h = Fn4588(m, 19577000)
	a = m.M
	if h == 0 {
		r = g
		goto j
	}
	b = h
	goto g
}
func Fn8527(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	g = Fn2866(m, d, 19619052)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4492(m)
	a = m.M
	c = 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn8528(m *base.Module, l0 int32) {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	g = Fn2866(m, d, 19619052)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4492(m)
	a = m.M
	c = 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn8535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, j, k, c, l, d, n, e, o, f, p, q, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn1789(m, l1, b+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == 0 {
		c = i
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4467(m, k, 16788227)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	if c == -1 {
		d = 0
		n = *(*int32)(unsafe.Add(a, _consts[2]))
		e = *(*int32)(unsafe.Add(a, uint32(n+88)))
		if e == d {
			f = d
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(e+4)))
			f = o
		}
		if f != 0 {
			g = d
		} else {
			p = 0
			q = *(*int32)(unsafe.Add(a, _consts[0]))
			Fn4467(m, q, 16791510)
			a = m.M
			g = p
		}
		return g
	}
	l = Fn8536(m, c)
	a = m.M
	return l
}
func Fn8561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, i, j, c, d, k, e, l, f, g int32
	if l2 == 2 {
		goto a
	}
	b = 2
	h = Fn4626(m, 16811215, l2, b, b)
	a = m.M
	if h == 0 {
		return 0
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = Fn597(m, i, j)
	a = m.M
	if c != -1 {
		goto b
	}
	d = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if e == d {
		f = d
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = l
c:
	if f != 0 {
		return 0
	}
b:
	if c != 0 {
		goto d
	}
	g = 19571624
e:
	return g
d:
	g = 19571608
	goto e
}
func Fn8562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, v, w, x, b, l, y, n, z, o, A, f, g, B, C, d int32
	var D, p, h, q, r, c, E, s, t, i, j, u, e int32
	_, _ = D, E
	if l2 == 2 {
		goto b
	}
	k = 2
	v = Fn4626(m, 16882991, l2, k, k)
	a = m.M
	if v == 0 {
		return 0
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = Fn595(m, w, x, 2)
	a = m.M
	if b != -1 {
		goto c
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if n == l {
		o = l
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = z
d:
	if o != 0 {
		return 0
	}
c:
	if 1029 < uint32(b+5) {
		goto e
	}
	e = b<<4 + 19674560
a:
	return e
e:
	if 2147483646 < uint32(b+1073741823) {
		goto f
	}
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == A {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = C + -1
	Fn2386(m, g)
	a = m.M
	h = g
h:
	q = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ q - q
	r = 8
	*(*int32)(unsafe.Add(a, uint32(h+r))) = int32(uint32(b)>>30)&2 | r
	e = h
	goto a
f:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto i
	}
	E = Fn4493(m)
	a = m.M
	e = 0
	goto a
g:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		D = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = p + 1
j:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto h
i:
	s = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = t + 1
k:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ s - s
l:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	u = int32(uint32(j) >> 30)
	if u != 0 {
		i = i + 4
		j = u
		goto l
	}
	e = c
	goto a
}
func Fn8563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, v, w, x, b, l, y, n, z, o, A, f, g, B, C, d int32
	var D, p, h, q, r, c, E, s, t, i, j, u, e int32
	_, _ = D, E
	if l2 == 2 {
		goto b
	}
	k = 2
	v = Fn4626(m, 16882999, l2, k, k)
	a = m.M
	if v == 0 {
		return 0
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = Fn595(m, w, x, 1)
	a = m.M
	if b != -1 {
		goto c
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if n == l {
		o = l
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = z
d:
	if o != 0 {
		return 0
	}
c:
	if 1029 < uint32(b+5) {
		goto e
	}
	e = b<<4 + 19674560
a:
	return e
e:
	if 2147483646 < uint32(b+1073741823) {
		goto f
	}
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if g == A {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = C + -1
	Fn2386(m, g)
	a = m.M
	h = g
h:
	q = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ q - q
	r = 8
	*(*int32)(unsafe.Add(a, uint32(h+r))) = int32(uint32(b)>>30)&2 | r
	e = h
	goto a
f:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto i
	}
	E = Fn4493(m)
	a = m.M
	e = 0
	goto a
g:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		D = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = p + 1
j:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto h
i:
	s = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = t + 1
k:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ s - s
l:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	u = int32(uint32(j) >> 30)
	if u != 0 {
		i = i + 4
		j = u
		goto l
	}
	e = c
	goto a
}
func Fn8564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, b, d int32
	if l2 == 2 {
		goto a
	}
	c = 2
	e = Fn4626(m, 16939976, l2, c, c)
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
	b = 19571624
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
d:
	return b
b:
	b = 19571608
	goto c
}
func Fn8565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, b, d int32
	if l2 == 2 {
		goto a
	}
	c = 2
	e = Fn4626(m, 16787154, l2, c, c)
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
	b = 19571608
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
d:
	return b
b:
	b = 19571624
	goto c
}
func Fn8602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c int32
	if l2 == 3 {
		goto a
	}
	b = 3
	d = Fn4626(m, 16867286, l2, b, b)
	a = m.M
	if d == 0 {
		return 0
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = Fn512(m, e, f, g)
	a = m.M
	if h == -1 {
		goto b
	}
	c = 19619644
c:
	return c
b:
	c = 0
	goto c
}
func Fn8614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	b = 0
	if b < l2 {
		goto a
	}
	d = Fn4626(m, 16868890, l2, 1, 2147483647)
	a = m.M
	if d == 0 {
		c = b
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn899(m, e, l1+4, l2+-1|-2147483648, l3)
	a = m.M
	c = f
b:
	return c
}
func Fn8617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, h, i, j, k, l, c, e, f, n, o, p int32
	_ = l
	if l2 == 0 {
		goto c
	}
	g = m.G0
	b = g - 16
	m.G0 = b
	d = 1
	if l2 == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if h == 19611248 {
		goto d
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	c = 0
a:
	m.G0 = b + 16
	if c == 0 {
		return 0
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if e == 1 {
		goto b
	}
	f = 1
	n = Fn4626(m, 16840731, e, f, f)
	a = m.M
	if n != 0 {
		goto b
	}
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if i == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16840731
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn4454(m, k, 16804505, b)
	a = m.M
	c = j
	goto a
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	p = Fn8618(m, l0, o)
	a = m.M
	return p
}
func Fn8619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
func Fn8620(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = l0 + 12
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
	return 0
}
func Fn8622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, i, j, k, c, e, f, l, n, o int32
	_ = k
	if l3 == 0 {
		goto b
	}
	g = m.G0
	b = g - 16
	m.G0 = b
	d = 1
	if l3 == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if h == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16840731
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn4454(m, j, 16804549, b)
	a = m.M
	c = i
a:
	m.G0 = b + 16
	if c == 0 {
		return 0
	}
b:
	e = l2 & 2147483647
	if e == 1 {
		goto c
	}
	f = 1
	l = Fn4626(m, 16840731, e, f, f)
	a = m.M
	if l == 0 {
		return 0
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn8618(m, l0, n)
	a = m.M
	return o
}
func Fn8625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, f, q, J, c, K, r, j, i, s, L, g, N, t, h, u int32
	var v, w, x, y, n, d, z, O, A, B, C, D, E, F, o, e int32
	var P, G, p, Q, b, k, R, S, T, l, H int32
	I = m.G0
	f = I - 16
	m.G0 = f
	q = l0 + 8
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	c = Fn2792(m, J)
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
	G = 16964219
	p = 0
	Q = m.G0
	b = Q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	k = Fn5126(m, G, p)
	a = m.M
	if k < p {
		l = p
		goto b
	}
	if k != 0 {
		goto j
	}
	l = 19619644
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
	if N != 19637168 {
		goto l
	}
	if i != 0 {
		h = i
		goto m
	}
	t = Fn3310(m, 17002941)
	a = m.M
	if t == 0 {
		goto c
	}
	h = t
m:
	u = Fn3436(m, h, g)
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
	Fn2323(m, h)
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
	Fn2323(m, F)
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
		S = Fn5127(m, b+8, b+4)
		a = m.M
		l = S
		goto b
	}
	T = Fn5128(m, b+8, b+4, 0, k)
	a = m.M
	l = T
	goto b
}
func Fn8628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, e, n, x, y, z, A, B, f, o, p, C, c, g, l, D int32
	var E, h, q, F, G, i, b, r, j, H, I, s, t, u, v, d int32
	var k int32
	_ = B
	if l2 == 0 {
		goto g
	}
	w = m.G0
	e = w - 16
	m.G0 = e
	n = 1
	if l2 == 0 {
		f = n
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if x == 19611248 {
		goto h
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	f = 0
b:
	m.G0 = e + 16
	if f == 0 {
		return 0
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o == 1 {
		goto f
	}
	p = 1
	C = Fn4626(m, 16840751, o, p, p)
	a = m.M
	if C != 0 {
		goto f
	}
	return 0
h:
	y = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if y == 0 {
		f = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16840751
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = Fn4454(m, A, 16804505, e)
	a = m.M
	f = z
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 1 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if l < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if D != 19637168 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if E <= l {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+l<<2+16)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		d = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	k = h
d:
	return k
a:
	k = d
	goto d
i:
	i = 0
	b = Fn2792(m, g)
	a = m.M
	if b == i {
		d = i
		goto a
	}
	if g < 1 {
		goto e
	}
	r = g
	j = 16
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	I = *(*int32)(unsafe.Add(a, uint32(H+j)))
	s = Fn506(m, c, I)
	a = m.M
	if s != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		d = i
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		d = i
		goto a
	}
	Fn2323(m, b)
	a = m.M
	k = 0
	goto d
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = Fn506(m, c, F)
	a = m.M
	k = G
	goto d
e:
	d = b
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+j))) = s
	v = r + -1
	if v != 0 {
		r = v
		j = j + 4
		goto j
	}
	goto e
	goto e
}
func Fn8630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn8631(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = l0 + 12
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
	return 0
}
func Fn8633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, e, n, x, y, z, A, k, o, p, B, c, f, l, C, D int32
	var g, q, E, F, h, b, r, i, G, H, s, t, u, v, d, j int32
	_ = A
	if l3 == 0 {
		goto f
	}
	w = m.G0
	e = w - 16
	m.G0 = e
	n = 1
	if l3 == 0 {
		k = n
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if x == 0 {
		k = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16840751
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = Fn4454(m, z, 16804549, e)
	a = m.M
	k = y
e:
	m.G0 = e + 16
	if k == 0 {
		return 0
	}
f:
	o = l2 & 2147483647
	if o == 1 {
		goto g
	}
	p = 1
	B = Fn4626(m, 16840751, o, p, p)
	a = m.M
	if B == 0 {
		return 0
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if l < 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if C != 19637168 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if D <= l {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+l<<2+16)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	j = g
c:
	return j
a:
	j = d
	goto c
h:
	h = 0
	b = Fn2792(m, f)
	a = m.M
	if b == h {
		d = h
		goto a
	}
	if f < 1 {
		goto d
	}
	r = f
	i = 16
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	H = *(*int32)(unsafe.Add(a, uint32(G+i)))
	s = Fn506(m, c, H)
	a = m.M
	if s != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		d = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		d = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	j = 0
	goto c
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	F = Fn506(m, c, E)
	a = m.M
	j = F
	goto c
d:
	d = b
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+i))) = s
	v = r + -1
	if v != 0 {
		r = v
		i = i + 4
		goto i
	}
	goto d
	goto d
}
func Fn8636(m *base.Module, l0 int32) {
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
		J = *(*int32)(unsafe.Add(a, _consts[7]))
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
				Fn2323(m, f)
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
				Fn2323(m, g)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = Fn1784(m, l2)
	b = m.M
	if a != 0 {
		e = Fn2031(m, l0, l1, a)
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
		return base.B2i32(e == 0)
	}
	return 0
}
func Fn8688(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	if uint32(l0) < 65 {
		b = l0 << 2
		c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
		if c != 0 {
			m.T0[c].(func(*base.Module, int32))(m, l0)
			a = m.M
			return 0
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
		m.T0[d].(func(*base.Module, int32))(m, l0)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	return -1
}
func Fn8694(m *base.Module, l0 int32) int32 {
	b := m.M
	var k, a, D, e, E, f, F, l, g, G, h, c, n, o, p, q int32
	var i, r, s, t, j, u, v, H, d, w, x, y, z, A, B, C int32
	var I, J int32
	if uint32(l0+-65) < 4294967232 {
		z = 19531344
		goto c
	}
	k = l0
	a = 19531344
d:
	if a&3 == 0 {
		c = a
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if D != 0 {
		goto e
	}
	w = a - a
f:
	x = a + w + 1
	y = k + -1
	if y != 0 {
		k = y
		a = x
		goto d
	}
	z = x
c:
	A = *(*int32)(unsafe.Add(b, _consts[194]))
	if A != 0 {
		C = A
		goto g
	}
	B = 19950300
	*(*int32)(unsafe.Add(b, _consts[194])) = B
	C = B
g:
	I = *(*int32)(unsafe.Add(b, uint32(C)+20))
	J = Fn9402(m, z, I)
	b = m.M
	return J
b:
	w = d - a
	goto f
a:
	n = c + -5
	o = c + -4
h:
	p = 4
	q = n + p
	i = o + p
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = i
		goto h
	}
	t = q
	j = i
i:
	u = 1
	v = t + u
	H = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if H != 0 {
		t = v
		j = j + u
		goto i
	}
	d = v
	goto b
e:
	e = a + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if E == 0 {
		d = e
		goto b
	}
	f = a + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if F == 0 {
		d = f
		goto b
	}
	l = 3
	g = a + l
	if g&l == 0 {
		c = g
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if G == 0 {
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
func Fn8727(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, b, h int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[182]))) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[181]))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+2872)) = 19540680
	*(*int32)(unsafe.Add(a, uint32(l0)+2860)) = 19540660
	*(*int32)(unsafe.Add(a, uint32(l0)+2848)) = 19540640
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
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[165]))) = 0
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[163]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = b
	return
}
func Fn8759(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4942790177982912921
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = -6534734903820487822
	return
}
func Fn8764(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3926247204440088280
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = -644479594506691305
	return
}
func Fn8816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) {
	var a, c int32
	var d, b int64
	if l5 == 0 {
	} else {
		a = l4
		d = 0
		for {
			c = 0
			b = d + 64
			Fn8817(m, l1, l2, c, c, l3+b&4294967232, a)
			if base.I64_extend_i32_u(l5)<<6 != b {
				a = a + 64
				d = b
				continue
			}
			break
			break
		}
	}
	return
}
func Fn8935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = l0 + 636
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g + -1
	return f
}
func Fn8978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, e, f, d, g int32
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = base.B2i32(uint32(l2) <= uint32(c-b))
	if uint32(l2) <= uint32(c-b) {
		goto b
	}
	f = Fn8878(m, l0)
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
func Fn9002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 3
		goto b
	default:
	case 12:
		a = 5
		b = 4495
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
func Fn9003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 3
		goto b
	default:
	case 12:
		a = 6
		b = 4488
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
func Fn9007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 17
		goto b
	default:
	case 3:
		a = l1
		b = 4500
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
func Fn9008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 3
		goto b
	default:
	case 2:
		a = 8
		b = 4487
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
func Fn9010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 11
		goto b
	default:
	case 3:
		a = 10
		b = 4501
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
func Fn9016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 11
		goto b
	default:
	case 12:
		a = 13
		b = 4511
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
func Fn9017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 11
		goto b
	default:
	case 12:
		a = 14
		b = 4502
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
func Fn9019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 11
		goto b
	default:
	case 12:
		a = 13
		b = 4512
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
func Fn9020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 11
		goto b
	default:
	case 12:
		a = 14
		b = 4509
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
func Fn9021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = 4481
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
	f = 4484
e:
	a = 15
	b = f
	goto a
d:
	f = 4486
	goto e
}
func Fn9024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 0
		goto b
	default:
	case 10:
		a = 58
		b = 4484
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
func Fn9026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4504
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 11
	return 16
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4481
	b = -1
	goto a
}
func Fn9030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.M
	var d, e, f, h, a, b, c int32
	d = 33
	switch l1 + -15 {
	case 0:
		c = d
		goto a
	default:
	case 8:
		a = 4521
		b = d
		goto b
	}
	e = -1
	f = 4481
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
func Fn9031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 33
		goto b
	default:
	case 12:
		a = 38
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
func Fn9032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 33
		goto b
	default:
	case 3:
		a = 32
		b = 4522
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
func Fn9042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 17
		goto b
	default:
	case 12:
		a = 21
		b = 4528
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
func Fn9048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+368)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+364)))
	b = m.T0[e].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	if 65535 < uint32(b) {
		c = 0
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>8))+uint32(_consts[195]))))
		g = *(*int32)(unsafe.Add(a, uint32(f<<5|int32(uint32(b)>>3)&28)+uint32(_consts[196])))
		c = g & (int32(1) << (uint(b) % 32))
	}
	return c
}
func Fn9049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+368)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+364)))
	b = m.T0[e].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	if 65535 < uint32(b) {
		c = 0
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>8))+uint32(_consts[197]))))
		g = *(*int32)(unsafe.Add(a, uint32(f<<5|int32(uint32(b)>>3)&28)+uint32(_consts[196])))
		c = g & (int32(1) << (uint(b) % 32))
	}
	return c
}
func Fn9053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4534
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 4535
	*(*uint8)(unsafe.Add(a, uint32(l0+69))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = 4536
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
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[198]))))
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
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[199]))))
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[200]))))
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[201]))))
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[202]))))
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[203]))))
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
func Fn9064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4538
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 4539
	*(*uint8)(unsafe.Add(a, uint32(l0+69))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = 4536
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
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[198]))))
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
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[199]))))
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[200]))))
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[201]))))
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[202]))))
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[203]))))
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
func Fn9086(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e, b, f int32
	a = l1
	for {
		d = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
		e = int32(*(*uint8)(unsafe.Add(c, uint32(l0+72+d))))
		b = (e + -5) & 255
		if 25 <= uint32(b) {
			break
		}
		if int32(base.Ui32(int32(25034759))>>(uint(b)%32))&1 == 0 {
			break
		}
		f = int32(*(*uint8)(unsafe.Add(c, uint32(b)+uint32(_consts[204]))))
		a = a + f
		continue
		break
	}
	return a - l1
}
func Fn9094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn9098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, f, e, g int32
	b = 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>2)&7)+uint32(_consts[197]))))
	e = 3
	g = *(*int32)(unsafe.Add(a, uint32(f<<5|d<<(uint(e)%32)&24|int32(uint32(c)>>(uint(e)%32))&4)+uint32(_consts[196])))
	return b << (uint(c) % 32) & g
}
func Fn9099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, h, f, i, g, j int32
	b = 1
	c = 2
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	f = 4
	i = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(c)%32))&15|h<<(uint(f)%32)&240)+uint32(_consts[197]))))
	g = 3
	j = *(*int32)(unsafe.Add(a, uint32(i<<5|e<<(uint(g)%32)&24|int32(uint32(d)>>(uint(g)%32))&f)+uint32(_consts[196])))
	return b << (uint(d) % 32) & j
}
func Fn9101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, f, e, g int32
	b = 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>2)&7)+uint32(_consts[195]))))
	e = 3
	g = *(*int32)(unsafe.Add(a, uint32(f<<5|d<<(uint(e)%32)&24|int32(uint32(c)>>(uint(e)%32))&4)+uint32(_consts[196])))
	return b << (uint(c) % 32) & g
}
func Fn9102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, h, f, i, g, j int32
	b = 1
	c = 2
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	f = 4
	i = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(c)%32))&15|h<<(uint(f)%32)&240)+uint32(_consts[195]))))
	g = 3
	j = *(*int32)(unsafe.Add(a, uint32(i<<5|e<<(uint(g)%32)&24|int32(uint32(d)>>(uint(g)%32))&f)+uint32(_consts[196])))
	return b << (uint(d) % 32) & j
}
func Fn9108(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	switch l0 + 40 {
	case 0, 1, 2, 3:
		a = 7
		goto a
	case 4, 5, 6, 7:
		goto b
	default:
	case 39:
		goto c
	}
d:
	a = 29
a:
	return a
c:
	if uint32(l1) <= 4294967293 {
		goto d
	}
	return 0
b:
	return 8
}
func Fn9122(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9150(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, a, g, e, d, h, b int32
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	if f != 0 {
		b = l1
		goto a
	}
	a = l1
b:
	g = int32(*(*uint8)(unsafe.Add(c, uint32(a+1))))
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l0+72+g))))
	if 21 < uint32(e) {
		b = a
		goto a
	}
	if int32(1)<<(uint(e)%32)&2098688 == 0 {
		b = a
		goto a
	}
	d = a + 2
	h = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if h == 0 {
		a = d
		goto b
	}
	b = d
a:
	return b
}
func Fn9179(m *base.Module, l0 int32) int64 {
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
	g = Fn9195(m, c, d, a+8)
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
func Fn9187(m *base.Module, l0 int32) int32 {
	b := m.M
	var y, z, d, A, a, B, h, i, C, D, E, j, k, l int32
	var c, n, e, o, p, g, q, r, s, t, u, v, w, x, f int64
	y = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = base.I64_extend_i32_u(l0)
	A = m.G0
	a = A - 112
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*uint16)(unsafe.Add(b, uint32(a)+104)) = uint16(y)
	B = *(*int32)(unsafe.Add(b, _consts[205]))
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = B
	h = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if 999999999 < uint32(h) {
		k = 28
	} else {
		n = *(*int64)(unsafe.Add(b, uint32(d)))
		if n < 0 {
			f = c
		} else {
			i = 0
			*(*int32)(unsafe.Add(b, uint32(a)+20)) = i
			e = 0
			Fn9587(m, a, n, e, 1000000000, e, a+20)
			b = m.M
			o = -1
			p = *(*int64)(unsafe.Add(b, uint32(a)+8))
			g = e - p&1
			C = *(*int32)(unsafe.Add(b, uint32(a)+20))
			if base.B2i32(g^p != e)|base.B2i32(C != i) != 0 {
				f = o
			} else {
				if g < 0 {
					f = o
				} else {
					q = -1
					r = *(*int64)(unsafe.Add(b, uint32(a)))
					s = r + base.I64_extend_i32_u(h)
					t = 0
					u = base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(r))) + g
					v = t - u&1
					if v < t {
						w = q
					} else {
						w = s
					}
					if v^u != 0 {
						x = q
					} else {
						x = w
					}
					f = x
				}
			}
		}
		*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
		D = Fn9224(m, a+64, a+24, 1, a+60)
		b = m.M
		E = int32(*(*uint16)(unsafe.Add(b, uint32(a)+32)))
		if (D|E)&65535 != 0 {
			j = 58
		} else {
			j = 0
		}
		k = j
	}
	m.G0 = a + 112
	m.G0 = d + 16
	if k != 0 {
		l = l0
	} else {
		l = 0
	}
	return l
}
func Fn9232(m *base.Module, l0 int32) int64 {
	c := m.M
	var f, a, b, d int32
	var g, e int64
	f = m.G0
	a = f - 16
	m.G0 = a
	b = Fn9212(m, l0, a+8)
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
		*(*int32)(unsafe.Add(c, _consts[17])) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn9236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, f, d int32
	e = m.G0
	a = e - 16
	m.G0 = a
	c = Fn9219(m, l0, l1, l2, l3, a+12)
	b = m.M
	if c == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(a)+12))
		d = f
	} else {
		*(*int32)(unsafe.Add(b, _consts[17])) = c
		d = -1
	}
	m.G0 = a + 16
	return d
}
func Fn9295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[17])) = 48
	e = -1
b:
	m.G0 = c + 16
	m.G0 = b + 16
	return e
g:
	H = *(*int32)(unsafe.Add(a, uint32(b+12)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = Fn9540(m, w)
	a = m.M
	if uint32(H) < uint32(I+1) {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = Fn9536(m, J, w)
	a = m.M
	e = v
	goto b
a:
	v = Fn9296(m, k, l1, c+12)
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
	d = Fn9540(m, g)
	a = m.M
	B = Fn9540(m, f)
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
	i = Fn9583(m, q, h)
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
	j = Fn9536(m, t, u)
	a = m.M
	if r == 47 {
		goto j
	}
	F = 47
	*(*uint16)(unsafe.Add(a, uint32(j+d))) = uint16(F)
j:
	G = Fn9536(m, j+d+s, f)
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
	*(*int32)(unsafe.Add(a, _consts[17])) = 68
	e = -1
	goto b
}
func Fn9298(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var n, c, d, e, o, p, b, f, g, h, q, i, j, k, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	d = Fn9258(m, l0, c+12, 19949976, 19949980, 1)
	a = m.M
	e = -1
	if d != e {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 44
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
	*(*int32)(unsafe.Add(a, _consts[17])) = g
	h = -1
f:
	if h == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn9293(m)
	a = m.M
	i = Fn9197(m, b)
	a = m.M
	if i != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[17])) = q
	return -1
a:
	return l
b:
	o = *(*int32)(unsafe.Add(a, _consts[209]))
	p = Fn9234(m, d, o, 268435456)
	a = m.M
	b = p
	goto c
g:
	Fn9293(m)
	a = m.M
	j = Fn9197(m, b)
	a = m.M
	if j != 0 {
		goto j
	}
	k = 0
k:
	l = k
	goto a
d:
	f = Fn9202(m, b, l1)
	a = m.M
	if f != 0 {
		g = f
		goto e
	}
	h = 0
	goto f
h:
	*(*int32)(unsafe.Add(a, _consts[17])) = i
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[17])) = j
	k = -1
	goto k
}
func Fn9305(m *base.Module) int32 {
	a := m.M
	var t, l, f, n, g, h, i, d, u, b, c, o, p, e, q, j int32
	var v, w, r, k, x, s int32
	_ = x
	t = *(*int32)(unsafe.Add(a, _consts[177]))
	if t != -1 {
		goto f
	}
	Fn9262(m)
	a = m.M
f:
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, _consts[177])) = l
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
	d = *(*int32)(unsafe.Add(a, _consts[210]))
	if d == i {
		j = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[211]))
	b = i
	c = u
	o = d
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != h {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn9580(m, h)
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
	w = *(*int32)(unsafe.Add(a, _consts[211]))
	r = d << 2
	k = Fn9583(m, w, r+4)
	a = m.M
	if k == v {
		goto c
	}
	x = 0
	*(*int32)(unsafe.Add(a, _consts[211])) = k
	*(*int32)(unsafe.Add(a, _consts[210])) = d + 1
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
func Fn9311(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, _consts[194]))
	if b != 0 {
		d = b
	} else {
		c = 19950300
		*(*int32)(unsafe.Add(a, _consts[194])) = c
		d = c
	}
	if 76 < uint32(l0) {
		e = 0
	} else {
		e = l0
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[212]))))
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = Fn9402(m, f+19551316, g)
	a = m.M
	return h
}
func Fn9312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, c, a, f, d, g int32
	_ = g
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	f = m.G0
	d = f - c
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a
	g = Fn9572(m, 19926040, 17038233, a)
	b = m.M
	m.G0 = d + c
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e int32
	var b int64
	d = m.G0
	c = d - 32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
	}
	return 0
}
func Fn9343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k int32
	_ = i
	d = *(*int32)(unsafe.Add(a, _consts[213]))
	if d == 19951440 {
	} else {
		b = 19951440
		*(*int32)(unsafe.Add(a, _consts[213])) = b
		e = 0
		*(*int32)(unsafe.Add(a, _consts[214])) = e
		*(*int32)(unsafe.Add(a, _consts[215])) = 16777216
		*(*int32)(unsafe.Add(a, _consts[216])) = 16777216
		f = *(*int32)(unsafe.Add(a, _consts[217]))
		*(*int32)(unsafe.Add(a, _consts[218])) = f
		*(*int32)(unsafe.Add(a, _consts[219])) = 8388608
		*(*int32)(unsafe.Add(a, _consts[220])) = b
		*(*int32)(unsafe.Add(a, _consts[221])) = b
	}
	g = *(*int32)(unsafe.Add(a, _consts[222]))
	c = g + l0<<2
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == l1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = l1
		i = 38
		j = int32(*(*uint8)(unsafe.Add(a, _consts[223])))
		k = j | 1
		*(*uint8)(unsafe.Add(a, _consts[223])) = uint8(k)
	}
	return 0
}
func Fn9349(m *base.Module, l0 int32) int32 {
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
	Fn9344(m, c, 0, B, 1)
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
	Fn9345(m, c, J, J)
	a = m.M
w:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K == 0 {
		goto x
	}
	L = K
y:
	Fn9344(m, b+12, 0, L, 1)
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
	Fn9345(m, v, P, P)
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
	V = Fn9567(m, w, 1, 0)
	a = m.M
	return 0
G:
	Q = g + 1
	goto H
}
func Fn9352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, d int32
	c = l0
	if 2 < uint32(c) {
		d = 28
	} else {
		e = *(*int32)(unsafe.Add(a, _consts[213]))
		if e == 19951440 {
		} else {
			b = 19951440
			*(*int32)(unsafe.Add(a, _consts[213])) = b
			f = 0
			*(*int32)(unsafe.Add(a, _consts[214])) = f
			*(*int32)(unsafe.Add(a, _consts[215])) = 16777216
			*(*int32)(unsafe.Add(a, _consts[216])) = 16777216
			g = *(*int32)(unsafe.Add(a, _consts[217]))
			*(*int32)(unsafe.Add(a, _consts[218])) = g
			*(*int32)(unsafe.Add(a, _consts[219])) = 8388608
			*(*int32)(unsafe.Add(a, _consts[220])) = b
			*(*int32)(unsafe.Add(a, _consts[221])) = b
		}
		if l1 == 0 {
		} else {
			h = int32(*(*uint8)(unsafe.Add(a, _consts[224])))
			*(*int32)(unsafe.Add(a, uint32(l1))) = h
		}
		*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(c)
		d = 0
	}
	return d
}
func Fn9353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, d, k, c, e, l, n, o, p, q, b, f, g, h, i int32
	var r, s int64
	if l3 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 999999999 < uint32(j) {
		i = 28
		goto c
	}
b:
	d = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	e = -28
	if d|l0&3 != 0 {
		b = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == l1 {
		goto d
	}
	b = -6
a:
	m.G0 = c + 16
	f = d - b
	if b&-17 != -27 {
		goto e
	}
	g = f
f:
	if b != -73 {
		goto g
	}
	h = f
h:
	i = h
c:
	return i
d:
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 999999999 < uint32(n) {
		b = e
		goto a
	}
	o = Fn9177(m, l2, c)
	a = m.M
	if o != 0 {
		b = e
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(-1 < r-s-base.I64_extend_i32_u(base.B2i32(p < q))) {
		b = -73
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = d
	goto f
g:
	h = g
	goto h
}
func Fn9365(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b, f, d, e int32
b:
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	switch a&2147483647 + -2147483646 {
	case 0:
		e = 6
		goto a
	case 1:
		goto c
	default:
	}
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	f = base.B2i32(b == a)
	if b == a {
		goto d
	}
	d = b
e:
	*(*int32)(unsafe.Add(c, uint32(l0))) = d
	if f == 0 {
		goto b
	}
	return 0
a:
	return e
c:
	e = 10
	goto a
d:
	d = a + 1
	goto e
}
func Fn9447(m *base.Module, l0 int64) int32 {
	var b, c, a int32
	var d int64
	b = base.I32_wrap_i64(int64(uint64(l0)>>52)) & 2047
	if uint32(b) < 1023 {
		a = 0
	} else {
		if 1075 < uint32(b) {
			a = 2
		} else {
			d = int64(1) << (uint(base.I64_extend_i32_u(1075-b)) % 64)
			if (d+-1)&l0 != 0 {
				a = 0
			} else {
				if d&l0 == 0 {
					c = 2
				} else {
					c = 1
				}
				a = c
			}
		}
	}
	return a
}
func Fn9471(m *base.Module, l0 int32) {
	a := m.M
	var w, x, y, z, A, h, b, i, l, n, e, o, p, c, q, j int32
	var r, s, f, t, g, B, k, d, u, v, C int32
	_ = A
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if w < 0 {
		goto c
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[213]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if y == 19951440 {
		goto d
	}
	A = Fn9334(m, 19951440)
	a = m.M
d:
	h = *(*int32)(unsafe.Add(a, _consts[225]))
	if z&-1073741825 == h {
		g = x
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
	Fn9346(m, b, s, 1)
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = B & -49
	if g == 0 {
		goto b
	}
	k = l0 + 68
p:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == d {
		goto q
	}
	u = d
r:
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	if d != d {
		goto p
	}
	if d&1073741824 == 0 {
		goto s
	}
	v = 1
	Fn9345(m, k, v, v)
	a = m.M
s:
	return
b:
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = C & -49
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
	u = 0
	goto r
}
func Fn9478(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, d, g, e, h, i, j, c int32
	f = m.G0
	a = f - 16
	m.G0 = a
	d = -1
	g = Fn9477(m, l0)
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
func Fn9480(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, B, C, D, E, i, b, j, n, o, e, p, q, c, r int32
	var k, s, t, f, u, g, v, l, d, w, x, h, y int32
	_ = E
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if -1 < z {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = A
b:
	if -1 < h {
		y = h
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 8
	y = -1
d:
	return y
c:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[213]))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if C == 19951440 {
		goto e
	}
	E = Fn9334(m, 19951440)
	a = m.M
e:
	i = *(*int32)(unsafe.Add(a, _consts[225]))
	if D&-1073741825 == i {
		g = B
		goto a
	}
	b = l0 + 68
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto f
	}
	n = i
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = 1
	if j == 0 {
		g = o
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	p = i | 1073741824
	if e != 0 {
		goto h
	}
	q = p
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if e == 0 {
		g = o
		goto a
	}
	c = e
j:
	if c&1073741824 != 0 {
		t = c
		goto k
	}
	r = c | 1073741824
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == c {
		goto l
	}
	s = k
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if k != c {
		goto n
	}
	t = r
k:
	Fn9346(m, b, t, 1)
	a = m.M
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto o
	}
	u = p
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if f != 0 {
		c = f
		goto j
	}
	g = 1
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if g == 0 {
		h = v
		goto b
	}
	l = l0 + 68
q:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == d {
		goto r
	}
	w = d
s:
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	if d != d {
		goto q
	}
	if d&1073741824 == 0 {
		goto t
	}
	x = 1
	Fn9345(m, l, x, x)
	a = m.M
t:
	h = v
	goto b
f:
	n = j
	goto g
h:
	q = e
	goto i
l:
	s = r
	goto m
o:
	u = f
	goto p
r:
	w = 0
	goto s
}
func Fn9481(m *base.Module, l0 int32) {
	a := m.M
	var D, E, g, r, s, h, i, t, j, k, d, u, F, G, H, l int32
	var b, n, v, e, w, x, c, y, o, z, A, f, B, I, p, J int32
	var K, L, C, q int32
	_, _, _ = E, H, L
	D = *(*int32)(unsafe.Add(a, _consts[213]))
	if D == 19951440 {
		goto c
	}
	E = Fn9334(m, 19951440)
	a = m.M
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, _consts[225]))
	if g&-1073741825 != r {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s == 2147483647 {
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = s + 1
	u = 0
e:
	if u == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[213]))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if F == 19951440 {
		goto g
	}
	H = Fn9334(m, 19951440)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, _consts[225]))
	if G&-1073741825 == l {
		goto b
	}
	b = l0 + 68
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto h
	}
	v = l
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if n == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	w = l | 1073741824
	if e != 0 {
		goto j
	}
	x = w
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if e == 0 {
		goto b
	}
	c = e
l:
	if c&1073741824 != 0 {
		A = c
		goto m
	}
	y = c | 1073741824
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == c {
		goto n
	}
	z = o
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if o != c {
		goto p
	}
	A = y
m:
	Fn9346(m, b, A, 1)
	a = m.M
p:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto q
	}
	B = w
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if f != 0 {
		c = f
		goto l
	}
b:
	I = *(*int32)(unsafe.Add(a, _consts[213]))
	if I == 19951440 {
		goto s
	}
	p = 19951440
	*(*int32)(unsafe.Add(a, _consts[213])) = p
	J = 0
	*(*int32)(unsafe.Add(a, _consts[214])) = J
	*(*int32)(unsafe.Add(a, _consts[215])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[216])) = 16777216
	K = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[218])) = K
	*(*int32)(unsafe.Add(a, _consts[219])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[220])) = p
	*(*int32)(unsafe.Add(a, _consts[221])) = p
s:
	L = 19951440
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	q = *(*int32)(unsafe.Add(a, _consts[226]))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = q
	if q == C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q)+112)) = l0
t:
	*(*int32)(unsafe.Add(a, _consts[226])) = l0
f:
	return
a:
	u = d
	goto e
d:
	h = -1
	if h < g {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
v:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if i != 0 {
		goto w
	}
	t = r
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = t
	if i != 0 {
		d = h
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	k = *(*int32)(unsafe.Add(a, _consts[226]))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = k
	if k == j {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = l0
y:
	*(*int32)(unsafe.Add(a, _consts[226])) = l0
	d = j
	goto a
u:
	if g != 0 {
		d = h
		goto a
	}
	goto v
w:
	t = i
	goto x
h:
	v = n
	goto i
j:
	x = e
	goto k
n:
	z = y
	goto o
q:
	B = f
	goto r
}
func Fn9490(m *base.Module, l0 int32) int32 {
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
func Fn9492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g int32
	d = l0
	b = d & 255
	e = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if b == e {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != f {
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c + 1
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
		return b
	}
a:
	g = Fn9491(m, l1, b)
	a = m.M
	return g
}
func Fn9508(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h int32
	_ = f
	d = l0
	b = d & 255
	e = *(*int32)(unsafe.Add(a, _consts[227]))
	if b == e {
		goto a
	}
	f = 0
	c = *(*int32)(unsafe.Add(a, _consts[228]))
	g = *(*int32)(unsafe.Add(a, _consts[229]))
	if c != g {
		*(*int32)(unsafe.Add(a, _consts[228])) = c + 1
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
		return b
	}
a:
	h = Fn9491(m, 19926312, b)
	a = m.M
	return h
}
func Fn9510(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, h, b, i, l, n, e, o, p, c, q, j int32
	var r, s, f, t, g, u, C, D, k, d, v, w, E, F int32
	_, _, _ = B, C, E
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if x < 0 {
		goto c
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[213]))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if z == 19951440 {
		goto d
	}
	B = Fn9334(m, 19951440)
	a = m.M
d:
	h = *(*int32)(unsafe.Add(a, _consts[225]))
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
	Fn9346(m, b, s, 1)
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
	C = Fn9509(m, l0, 0, u)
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
	Fn9345(m, k, w, w)
	a = m.M
s:
	return
b:
	return
c:
	E = Fn9509(m, l0, 0, 0)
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
func Fn9520(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, b, c, d int32
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(e - b)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		d = c
	} else {
		if base.I64_extend_i32_s(c-b) <= l1 {
			d = c
		} else {
			d = b + base.I32_wrap_i64(l1)
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	return
}
func Fn9531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var b, a, e, d, c int32
	b = 0
	if l2 == b {
		c = b
		goto a
	}
	a = l2
b:
	e = int32(*(*uint8)(unsafe.Add(f, uint32(l0+-1+a))))
	if e == l1&255 {
		goto c
	}
	d = a + -1
	if d == 0 {
		c = b
		goto a
	}
	a = d
	goto b
a:
	return c
c:
	c = l0 + a + -1
	goto a
}
func Fn9541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, d, F, e, G, n, f, H, h, b, o, p, q, r, i, s int32
	var t, u, j, v, w, I, c, x, y, k, z, g, A, B, C, D int32
	var l, J int32
	if l0&3 == 0 {
		b = l0
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if E != 0 {
		goto d
	}
	x = l0 - l0
e:
	y = l0 + x
	if l2 == 0 {
		l = y
		goto c
	}
	k = l1
	z = l2
	g = y
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if A == 0 {
		l = g
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(A)
	B = 1
	C = g + B
	D = z + -1
	if D != 0 {
		k = k + B
		z = D
		g = C
		goto f
	}
	l = C
c:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(J)
	return l0
b:
	x = c - l0
	goto e
a:
	o = b + -5
	p = b + -4
g:
	q = 4
	r = o + q
	i = p + q
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = i
		goto g
	}
	u = r
	j = i
h:
	v = 1
	w = u + v
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if I != 0 {
		u = w
		j = j + v
		goto h
	}
	c = w
	goto b
d:
	d = l0 + 1
	if d&3 == 0 {
		b = d
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if F == 0 {
		c = d
		goto b
	}
	e = l0 + 2
	if e&3 == 0 {
		b = e
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if G == 0 {
		c = e
		goto b
	}
	n = 3
	f = l0 + n
	if f&n == 0 {
		b = f
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if H == 0 {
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
func Fn9552(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var d, b, c, e, a, g int32
	if l1 == 0 {
		goto a
	}
	d = l0 + -4
b:
	b = d + 4
	c = *(*int32)(unsafe.Add(f, uint32(b)))
	if c == 0 {
		goto c
	}
	if c != l1 {
		d = b
		goto b
	}
c:
	if c != 0 {
		goto d
	}
	e = 0
e:
	return e
a:
	a = 0
f:
	g = *(*int32)(unsafe.Add(f, uint32(l0+a)))
	if g != 0 {
		a = a + 4
		goto f
	}
	return l0 + (a+0)>>2<<2
d:
	e = b
	goto e
}
func Fn9553(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.M
	var b, c, d, g, e, f, h, i, a int32
	b = 0
	if l2 == b {
		a = b
		goto a
	}
	c = l0
	d = l1
	g = l2
b:
	e = *(*int32)(unsafe.Add(j, uint32(c)))
	f = *(*int32)(unsafe.Add(j, uint32(d)))
	if e != f {
		goto c
	}
	h = 4
	i = g + -1
	if i != 0 {
		c = c + h
		d = d + h
		g = i
		goto b
	}
	a = b
a:
	return a
c:
	if e < f {
		a = -1
		goto a
	}
	a = base.B2i32(f < e)
	goto a
}
func Fn9591(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.M
	var d, c, a int32
	var e, f int64
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	Fn9590(m, a, l1, l2, l3, l4, 0)
	b = m.M
	e = *(*int64)(unsafe.Add(b, uint32(a)+8))
	f = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	m.G0 = a + c
	return
}
func Fn9592(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 == 0 {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l2<<(uint(base.I64_extend_i32_u(64-l3))%64) | int64(uint64(l1)>>(uint(c)%64))
			b = int64(uint64(l2) >> (uint(c) % 64))
		}
	} else {
		a = int64(uint64(l2) >> (uint(base.I64_extend_i32_u(l3+-64)) % 64))
		b = 0
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
