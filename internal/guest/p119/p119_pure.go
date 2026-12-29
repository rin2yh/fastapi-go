//go:build !arm64 && !amd64

package p119

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118"
	"math"
	"unsafe"
)

func Fn48(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, k, h, i, j, l, n, o, p, q int32
	_, _, _ = l, o, q
	d = 0
	b = Fn4358(m, 16965734)
	a = m.M
	if b == d {
		goto c
	}
	e = Fn2105(m, b)
	a = m.M
	c = Fn4843(m, l0, 0, 257, e, e, d)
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
	Fn2144(m, b)
	a = m.M
a:
	if c != 0 {
		goto d
	}
c:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4836(m, k, 1)
	a = m.M
	j = -1
e:
	Fn12726(m, l0)
	a = m.M
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = Fn12620(m, n)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = Fn12620(m, p)
	a = m.M
	return j
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	j = 0
	goto e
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
	F = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
	l = Fn759(m, H)
	a = m.M
	if l == 0 {
		g = 0
		goto b
	}
	f = 0
	I = Fn12685(m, l)
	a = m.M
	c = Fn3123(m, l, I, f)
	a = m.M
	if c == f {
		h = f
		goto a
	}
	A = l0 + 20
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	K = Fn4699(m, J, c)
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
	Fn2144(m, c)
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
	T = Fn3517(m, L, N, c, O, P, Q, R, S)
	a = m.M
	h = T
	goto a
}
func Fn120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, d, i, j, k, t, u, b, l, f, g, n, o, p, q int32
	var r, v, w, s, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(e+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = 16
	k = i + j
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(t) < uint32(k) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+12)))
	n = d
	o = i
	p = k
	q = u
b:
	*(*int32)(unsafe.Add(a, uint32(n+4))) = p
	r = q + o
	if r != 0 {
		goto c
	}
d:
	v = Fn4137(m)
	a = m.M
	c = v
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l2
f:
	return c
c:
	w = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if s == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = s
g:
	c = r
	goto e
a:
	b = Fn2362(m, 8208)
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
	p = g + j
	q = f
	goto b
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
func Fn136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 26 {
		b = l1 + 4
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		e = Fn3169(m, d, 16790958)
		a = m.M
		if e != 0 {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			g = Fn3169(m, f, 16959899)
			a = m.M
			return base.B2i32(g == 0)
		}
		return 1
	}
	return 0
}
func Fn143(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	return d
b:
	e = *(*int32)(unsafe.Add(a, uint32(b+4)))
	f = *(*int32)(unsafe.Add(a, uint32(e+c<<2+-4)))
	return f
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
		b = Fn4698(m, i, 36)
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
		b = Fn4698(m, l, 36)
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
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = Fn4103(m, s, 16944285, c)
	a = m.M
	d = r
d:
	m.G0 = c + 16
	if d == 0 {
		goto e
	}
	u = Fn12685(m, d)
	a = m.M
	k = 0
	b = Fn3123(m, d, u, k)
	a = m.M
	if b == k {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = Fn4699(m, v, b)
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
	Fn2144(m, b)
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
func Fn462(m *base.Module, l0 int32) {
	b := m.M
	var a, c, d int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	if a == 0 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				Fn2144(m, a)
				b = m.M
			}
		}
	}
	return
}
func Fn484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var e, b, a, c int32
	e = m.G0
	b = 16
	a = e - b
	m.G0 = a
	*(*int32)(unsafe.Add(d, uint32(a)+12)) = l2
	c = -1
	Fn485(m, l0, l1, c, c, l2)
	d = m.M
	m.G0 = a + b
	return 67
}
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var d, b, a int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l4
	Fn485(m, l0, l3, l1, l2, l4)
	c = m.M
	m.G0 = a + b
	return 67
}
func Fn492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d, e int32
	_ = d
	a = Fn2362(m, l1+1)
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
	c = *(*int32)(unsafe.Add(b, _consts[0]))
	d = Fn1132(m, c)
	b = m.M
	return a
}
func Fn564(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, e, g, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if f&32 != 0 {
		b = c
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(d+52)))
		if e == 0 {
			b = c
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(e+12)))
			b = base.B2i32(g != 0)
		}
	}
	return b
}
func Fn577(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn575(m, l0, l1, 3)
	a = m.M
	return f
}
func Fn605(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, f, b, e, q, g, h, c, i, j, d, k, l, n, r, s int32
	var t, o int32
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	b = Fn3052(m, 17004292)
	a = m.M
	if b != 0 {
		e = 0
		q = *(*int32)(unsafe.Add(a, _consts[5]))
		if f != 0 {
			g = f
		} else {
			g = q
		}
		h = 0
		c = Fn3416(m, b, g, 1, h, h)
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
					Fn2144(m, c)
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
				Fn2144(m, b)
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
		r = *(*int32)(unsafe.Add(a, _consts[6]))
		s = *(*int32)(unsafe.Add(a, uint32(r+40)))
		t = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		o = t
	}
	return o
}
func Fn625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, s, t, u, f, g, v, w, d, x, k, h, l, n, c, y int32
	var o, p, i, j, q, e, r int32
	_, _ = x, y
	b = Fn623(m, l0, l1, l2, l3, l4, 1)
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
	e = b<<4 + 20252432
a:
	r = e
b:
	return r
c:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, t, 16943728)
	a = m.M
	return s
d:
	if 2147483646 < uint32(b+1073741823) {
		goto e
	}
	u = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == u {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = w + -1
	Fn2197(m, g)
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
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	y = Fn4137(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		x = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = k + 1
i:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	o = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = p + 1
j:
	Fn2197(m, c)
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
func Fn627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, s, t, u, f, g, v, w, d, x, k, h, l, n, c, y int32
	var o, p, i, j, q, e, r int32
	_, _ = x, y
	b = Fn623(m, l0, l1, l2, l3, l4, -1)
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
	e = b<<4 + 20252432
a:
	r = e
b:
	return r
c:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, t, 16943728)
	a = m.M
	return s
d:
	if 2147483646 < uint32(b+1073741823) {
		goto e
	}
	u = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == u {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = w + -1
	Fn2197(m, g)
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
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	y = Fn4137(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		x = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = k + 1
i:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	o = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = p + 1
j:
	Fn2197(m, c)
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
func Fn635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn638(m, l2, l3, Y)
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
func Fn660(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, d, 16929258)
	a = m.M
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+l1))))
	return f<<4 + 20252432
}
func Fn663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, f, g, l, b, e, n, o, h, p, i, q, j, r, s int32
	var d, t int32
	c = l0 + 24
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = m.G0
	b = l - 48
	m.G0 = b
	e = Fn505(m, l1, 0)
	a = m.M
	if e != -1 {
		goto c
	}
	n = Fn4117(m)
	a = m.M
	if n == 0 {
		goto b
	}
	Fn4127(m)
	a = m.M
	o = Fn516(m, l1, b+4, 0)
	a = m.M
	if o != 0 {
		d = -1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		goto d
	}
	j = 1
e:
	Fn515(m, b+4)
	a = m.M
	d = j
a:
	m.G0 = b + 48
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + -1
	return d
f:
	s = Fn12674(m, f, e, g)
	a = m.M
	d = base.B2i32(s != 0)
	goto a
b:
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, r, 17038282)
	a = m.M
	d = -1
	goto a
c:
	if uint32(e) < 256 {
		goto f
	}
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = -1
	q = Fn624(m, f, g, p, h, i, 1)
	a = m.M
	j = int32(uint32(q^i) >> 31)
	goto e
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, f, c, d, g, h, e, i, l, j, n int32
	if l2 == 0 {
		k = Fn668(m, l0, l1, 0)
		a = m.M
		return k
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if b == 20152128 {
		goto a
	}
	f = 20152128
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
	n = Fn668(m, l0, l1, l2)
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
func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn735(m, l2, l3, Y)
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
func Fn737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, w, x, n, o, p, b, y, f, g, z, A, d, B, q int32
	var h, r, s, c, C, t, u, i, j, v, e int32
	_, _ = B, C
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l < k {
		b = k
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	x = *(*int32)(unsafe.Add(a, uint32(w+8)))
	n = x - l
	o = 0
	if o < n {
		goto c
	}
	p = o
d:
	b = p
b:
	if 1029 < uint32(b+5) {
		goto e
	}
	e = b<<4 + 20252432
a:
	return e
c:
	p = n
	goto d
e:
	if 2147483646 < uint32(b+1073741823) {
		goto f
	}
	y = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = A + -1
	Fn2197(m, g)
	a = m.M
	h = g
h:
	r = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ r - r
	s = 8
	*(*int32)(unsafe.Add(a, uint32(h+s))) = int32(uint32(b)>>30)&2 | s
	e = h
	goto a
f:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto i
	}
	C = Fn4137(m)
	a = m.M
	e = 0
	goto a
g:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		B = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = q + 1
j:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto h
i:
	t = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < u {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = u + 1
k:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ t - t
l:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	v = int32(uint32(j) >> 30)
	if v != 0 {
		i = i + 4
		j = v
		goto l
	}
	e = c
	goto a
}
func Fn748(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn744(m, l0, l1-c)
	a = m.M
	return f
}
func Fn754(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+256)))
	if a == 0 {
		c = l0
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0+264)))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(a+20)))
	return e
a:
	return c
b:
	c = a + 16
	goto a
}
func Fn772(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, r, s, g, b, e, t, h, i, c, j, k, d, l, n int32
	var o, u, v, p int32
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 0 {
		goto e
	}
	Fn4734(m, 16905253, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return p
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = Fn762(m, l0+16, u, 1, 16841824)
	a = m.M
	p = v
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	if r == 0 {
		goto c
	}
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	b = Fn3052(m, 16935889)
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
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	if g != 0 {
		goto i
	}
	h = t
j:
	i = 0
	c = Fn3416(m, b, h, 1, i, i)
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
	Fn2144(m, b)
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
	Fn2144(m, c)
	a = m.M
	d = e
	goto a
i:
	h = g
	goto j
}
func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 < d {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2+16))))
		b = e<<4 + 20252432
		c = l2 + 1
	} else {
		b = 0
		c = l2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = Fn779(m, l0, l1)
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return c
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn791(m, l2, l3, Y)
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
func Fn793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c+87))))
	if d&8 == 0 {
		b = 20199428
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		f = Fn749(m, l0+16, e, l1, 0)
		a = m.M
		b = f
	}
	return b
}
func Fn796(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, d, 16929531)
	a = m.M
	return c
b:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1+16))))
	return e<<4 + 20252432
}
func Fn800(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = 17040621
	k = m.G0
	a = k - g
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = h
	d = Fn4648(m, h, f)
	b = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			l = *(*int32)(unsafe.Add(b, uint32(a)+12))
			*(*int32)(unsafe.Add(b, uint32(a)+4)) = l
			if d != 1 {
				o = Fn4650(m, a+8, a+4, 0, d)
				b = m.M
				e = o
			} else {
				n = Fn4649(m, a+8, a+4)
				b = m.M
				e = n
			}
		} else {
			e = 20198636
		}
	}
	m.G0 = a + 16
	m.G0 = c + 16
	return e
}
func Fn801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, h, f, b, n, o, p, q, r, c, i, s, j, e, g, d int32
	var k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l != 20154224 {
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
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, o, 16907759)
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
		d = p*24 + 20268852
		goto a
	}
f:
	if b == 0 {
		d = 20268832
		goto a
	}
	if !(uint32(b) < 2147483631) {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, r, 16928966)
		a = m.M
		d = q
		goto a
	}
	c = Fn2372(m, b+17)
	a = m.M
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = i + 1
h:
	Fn2197(m, c)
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
	j = Fn4137(m)
	a = m.M
	if j != 0 {
		e = j
		goto i
	}
	g = 0
	goto b
}
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i int32
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	b = 24
	f = *(*int32)(unsafe.Add(a, uint32(l0+b)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+b))))
	if g&1 != 0 {
		c = d
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		c = h
	}
	i = Fn3729(m, e, l0, c, l1, l2&2147483647, l3)
	a = m.M
	return i
}
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	f = Fn868(m, e, l0, l1, l2)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn876(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, a, f, g int32
	d = 0
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	g = Fn875(m, f, d, l0, l1)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn892(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn895(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = *(*int32)(unsafe.Add(b, _consts[7]))
	Fn4116(m, d, 16781601)
	b = m.M
	goto b
}
func Fn918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, c int32
	d = l2
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	}
	c = 16
	*(*int32)(unsafe.Add(a, uint32(l3+l0<<2+c))) = l1
	*(*uint8)(unsafe.Add(a, uint32(l4+l0+c))) = uint8(d)
	return
}
func Fn928(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn932(m *base.Module, l0 int32) {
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
			Fn2144(m, b)
			a = m.M
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(e+160)))
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn935(m *base.Module, l0 int32) {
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
			Fn2144(m, b)
			a = m.M
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(e+160)))
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn979(m *base.Module, l0 int32) int32 {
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
		b = Fn12581(m, d, f+12)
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
			c = Fn12581(m, e, i+12)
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
func Fn997(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = 17035134
	j = m.G0
	b = j - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn4648(m, h, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
			if d != 1 {
				n = Fn4650(m, b+8, b+4, 0, d)
				a = m.M
				e = n
			} else {
				l = Fn4649(m, b+8, b+4)
				a = m.M
				e = l
			}
		} else {
			e = 20198636
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn1033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1036(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, b, d, i, j, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = b + 12
	Fn2994(m, d)
	a = m.M
	i = Fn3065(m, d, 17037309, c)
	a = m.M
	if -1 < i {
		j = Fn3011(m, b+12)
		a = m.M
		e = j
	} else {
		Fn2998(m, b+12)
		a = m.M
		e = 0
	}
	m.G0 = b + 48
	m.G0 = c + 16
	return e
}
func Fn1064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h int32
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = Fn4103(m, g, 16955417, b)
	a = m.M
	m.G0 = b + c
	return h
}
func Fn1069(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	f = Fn873(m, 20292876, a+12, -2147483647, 0)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn1070(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	f = Fn873(m, 20301648, a+12, -2147483647, 0)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn1071(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	f = Fn873(m, 20292616, a+12, -2147483647, 0)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn1072(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	f = Fn873(m, 20287328, a+12, -2147483647, 0)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn1073(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	f = Fn873(m, 20280836, a+12, -2147483647, 0)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16950717
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = Fn4103(m, j, 16806973, b)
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
	l = Fn4245(m, 16950717, e, f, f)
	a = m.M
	if l == 0 {
		return 0
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn1092(m, l0, n)
	a = m.M
	return o
}
func Fn1095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, u, v, l, n, b, w, f, g, x, y, d, z, o, h, p int32
	var q, c, A, r, s, i, j, t, e int32
	_, _ = z, A
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k == -1 {
		u = Fn1648(m, 0)
		a = m.M
		return u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = Fn565(m, v)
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
	e = b<<4 + 20252432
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
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == w {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = y + -1
	Fn2197(m, g)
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
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	A = Fn4137(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		z = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = o + 1
i:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	r = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = s + 1
j:
	Fn2197(m, c)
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
func Fn1102(m *base.Module, l0 int32, l1 int32) {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn1104(m *base.Module, l0 int32, l1 int32) {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn1131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = *(*int32)(unsafe.Add(b, _consts[18]))
	h = m.G0
	d = h - c
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	j = Fn868(m, i, g, 16835664, a)
	b = m.M
	m.G0 = d + c
	m.G0 = a + 16
	return j
}
func Fn1143(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn1149(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch c {
	case 0:
		d = *(*int32)(unsafe.Add(a, _consts[20]))
		return d
	case 1:
		e = *(*int32)(unsafe.Add(a, uint32(b+16)))
		f = Fn2152(m, e)
		a = m.M
		return f
	default:
		g = Fn2152(m, b)
		a = m.M
		return g
	}
}
func Fn1152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, h, c, i, d, j, k, l, e, g, n, o, t, b, f int32
	var p, q int32
	if l1 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, r, 16949726)
	a = m.M
d:
	b = -1
a:
	f = b
b:
	if f < 0 {
		q = 0
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
f:
	q = l0
e:
	return q
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if s != 20429180 {
		goto g
	}
	h = l0 + 20
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	d = 0
	if c == d {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		b = d
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		b = d
		goto a
	}
	Fn2144(m, c)
	a = m.M
	f = 0
	goto b
g:
	if l1 != 20198636 {
		goto i
	}
	l = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e != 0 {
		goto j
	}
	f = 0
	goto b
i:
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, t, 16919396)
	a = m.M
	goto d
j:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		b = g
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		b = g
		goto a
	}
	Fn2144(m, e)
	a = m.M
	f = 0
	goto b
}
func Fn1153(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20198636
}
func Fn1155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20198636
}
func Fn1157(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20198636
}
func Fn1159(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20198636
}
func Fn1163(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
				Fn2144(m, g)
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
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1167(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
				Fn2144(m, g)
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
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1199(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
				Fn2144(m, g)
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
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1208(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch c {
	case 0:
		f = *(*int32)(unsafe.Add(a, _consts[20]))
		return f
	case 1:
		d = *(*int32)(unsafe.Add(a, uint32(b+16)))
		e = Fn2153(m, d)
		a = m.M
		return e
	default:
		g = Fn2152(m, b)
		a = m.M
		return g
	}
}
func Fn1223(m *base.Module, l0 int32) {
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
		y = *(*int32)(unsafe.Add(a, _consts[9]))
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
				Fn2144(m, b)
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
		F = *(*int32)(unsafe.Add(a, _consts[9]))
		s = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	t = H + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2375(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	return
}
func Fn1225(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1230(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, d, i, e, f, g int32
	b = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn2165(m, h)
	a = m.M
	if c == b {
		g = b
	} else {
		d = -1
		i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		e = Fn2165(m, i)
		a = m.M
		if e == d {
			f = d
		} else {
			f = e ^ c
		}
		g = f
	}
	return g
}
func Fn1235(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, d, g, h, t, u, i, j, b, k, v, l, c, w, n int32
	var o, p, q, r, x, s, y int32
	e = 0
	f = 20178496
	d = *(*int32)(unsafe.Add(a, _consts[21]))
	g = *(*int32)(unsafe.Add(a, _consts[22]))
	if d&4 == e {
		j = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[23]))
	t = *(*int32)(unsafe.Add(a, uint32(h+16)))
	u = *(*int32)(unsafe.Add(a, uint32(h+12)))
	i = t + u
	j = g + i<<2 + (i+3)&-4 + 4
c:
	b = Fn4221(m, j, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != e))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	k = *(*int32)(unsafe.Add(a, _consts[24]))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = k + 1
d:
	Fn2197(m, b)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if v&4 == 0 {
		goto a
	}
	Fn1893(m, b, f)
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
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
f:
	n = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn1240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, l, d, C, n, D, c, E, e, f, F, G, o, b, p, h int32
	var q, r, s, g, H, I, i, t, u, v, w, x, y, j, z, J int32
	var A, K, k int32
	B = m.G0
	l = 16
	d = B - l
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	n = 1
	D = m.G0
	c = D - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	if f == E {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = G + -1
	Fn2197(m, f)
	a = m.M
	b = f
d:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	p = n
	h = b + 16
	q = 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 4
	s = 1
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if q&s != 0 {
		i = s
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+85))))
	i = int32(uint32(I&64) >> 6)
f:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	u = p + -1
	if u != 0 {
		p = u
		h = h + 4
		q = i
		goto e
	}
	if i == 0 {
		k = b
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(v+3836)))
	x = w + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	z = b + -4
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y | J&3
	A = v + 3824
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	k = b
a:
	m.G0 = c + 16
	m.G0 = d + 16
	return k
b:
	k = 0
	goto a
c:
	o = Fn4222(m, 20216096, n)
	a = m.M
	if o != 0 {
		b = o
		goto d
	}
	goto b
	goto b
}
func Fn1245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, c, b, f int32
	d = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = Fn1218(m, g)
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
func Fn1246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, b, e, c int32
	d = 20198636
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if f != 1 {
		c = d
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if g != 20216096 {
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
func Fn1248(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, i, c, j, k, e, b, f, g int32
	d = *(*int32)(unsafe.Add(a, _consts[27]))
	if l0 != 0 {
		i = Fn862(m, d, l0)
		a = m.M
		c = i
	} else {
		h = Fn849(m, d)
		a = m.M
		c = h
	}
	if c != 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[0]))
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
					Fn2144(m, b)
					a = m.M
				}
			}
		}
		return 0
	}
	return -1
}
func Fn1251(m *base.Module, l0 int32) int32 {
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
	Fn2994(m, e)
	a = m.M
	j = Fn3065(m, e, 16997997, b)
	a = m.M
	if -1 < j {
		k = Fn3011(m, c+12)
		a = m.M
		f = k
	} else {
		Fn2998(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn1260(m *base.Module, l0 int32) int32 {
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
	Fn2994(m, e)
	a = m.M
	j = Fn3065(m, e, 16998025, b)
	a = m.M
	if -1 < j {
		k = Fn3011(m, c+12)
		a = m.M
		f = k
	} else {
		Fn2998(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn1264(m *base.Module, l0 int32) int32 {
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
	Fn2994(m, e)
	a = m.M
	j = Fn3065(m, e, 16997963, b)
	a = m.M
	if -1 < j {
		k = Fn3011(m, c+12)
		a = m.M
		f = k
	} else {
		Fn2998(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn1271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, b, k, l, n, e, o, p, d, f, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = Fn1254(m, l0, l1, c+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		h = b
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if k != 20180992 {
			if b != 20198636 {
				e = *(*int32)(unsafe.Add(a, _consts[27]))
				if b != 0 {
					p = Fn862(m, e, b)
					a = m.M
					d = p
				} else {
					o = Fn849(m, e)
					a = m.M
					d = o
				}
				if d == 0 {
				} else {
					Fn4105(m, d)
					a = m.M
				}
			} else {
				n = *(*int32)(unsafe.Add(a, _consts[27]))
				Fn4114(m, n)
				a = m.M
			}
		} else {
			l = *(*int32)(unsafe.Add(a, _consts[28]))
			Fn4114(m, l)
			a = m.M
		}
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
		h = 0
	}
	m.G0 = c + 16
	return h
}
func Fn1293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, d, c int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	if e != 2 {
		c = 20198636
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
func Fn1309(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	f = Fn3052(m, 17018170)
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
	ac = Fn4246(m, l1, 16785926, 1, 3, b)
	a = m.M
	if ac == 0 {
		r = e
		goto e
	}
o:
	c = Fn4220(m, 20181808)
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
	P = *(*int32)(unsafe.Add(a, _consts[9]))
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
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	if t != 0 {
		goto q
	}
	u = X
r:
	v = 0
	g = Fn3416(m, f, u, 1, v, v)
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
	Fn2144(m, f)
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
	Fn2144(m, g)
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
	D = *(*int32)(unsafe.Add(a, _consts[0]))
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
	j = Fn862(m, d, l0)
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
	Fn2144(m, d)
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
	Fn2144(m, j)
	a = m.M
	goto a
}
func Fn1325(m *base.Module, l0 int32) int32 {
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
	Fn2994(m, d)
	a = m.M
	i = Fn3065(m, d, 16997821, b)
	a = m.M
	if -1 < i {
		j = Fn3011(m, c+12)
		a = m.M
		e = j
	} else {
		Fn2998(m, c+12)
		a = m.M
		e = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return e
}
func Fn1330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, k, l, b, f, g, n, o, d, p, h, i int32
	e = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(0 <= j) {
		return 20150632
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = m.G0
	b = l - 32
	m.G0 = b
	f = Fn12346(m, k, b+8)
	a = m.M
	if f != 0 {
		d = f
		goto a
	}
	g = 59
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n != 2 {
		d = g
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if o&36 != 0 {
		d = g
		goto a
	}
	h = 1
b:
	m.G0 = b + 32
	if c != 0 {
		goto c
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = d
	h = p
	goto b
d:
	if h != 0 {
		goto e
	}
	i = 20150632
f:
	return i
c:
	Fn4781(m, c)
	a = m.M
	goto d
e:
	i = 20150616
	goto f
}
func Fn1340(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if 99 < uint32(c) {
		Fn2375(m, l0)
		a = m.M
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l0
	return
}
func Fn1344(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, F, G, H, g, I, h, J, p, i, K, j, c, q, r int32
	var s, t, k, u, v, w, l, x, y, L, d, e, z, A, B, f int32
	var C, D, N, E, n int32
	var O float64
	o = 0
	O = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	b = Fn5197(m, O, 114, o, 2, o)
	a = m.M
	if b == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[0]))
		G = Fn1132(m, F)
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
	B = A*24 + 20302276
h:
	n = B
c:
	Fn2365(m, b)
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
	f = Fn3042(m, e, 127)
	a = m.M
	if f != 0 {
		goto k
	}
	n = 0
	goto c
g:
	B = A<<5 + 20301252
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
func Fn1350(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = Fn2542(m, l1, 20515860, 20183072, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	d = 31
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(c) >> (uint(d) % 32))
	e = c >> (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e & 16917330
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e & 16843670
	return
}
func Fn1382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, i, g, c, h, j, a, d, k, l, n, e int32
	var o float64
	f = 0
	i = m.G0
	g = 16
	c = i - g
	m.G0 = c
	o = *(*float64)(unsafe.Add(b, uint32(l0+8)))
	*(*float64)(unsafe.Add(b, uint32(c))) = o
	h = 17035283
	j = m.G0
	a = j - g
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = h
	d = Fn4648(m, h, f)
	b = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			k = *(*int32)(unsafe.Add(b, uint32(a)+12))
			*(*int32)(unsafe.Add(b, uint32(a)+4)) = k
			if d != 1 {
				n = Fn4650(m, a+8, a+4, 0, d)
				b = m.M
				e = n
			} else {
				l = Fn4649(m, a+8, a+4)
				b = m.M
				e = l
			}
		} else {
			e = 20198636
		}
	}
	m.G0 = a + 16
	m.G0 = c + 16
	return e
}
func Fn1390(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1392(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = Fn1393(m, l0, l0)
	b = m.M
	if a != 0 {
		e = Fn571(m, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				Fn2144(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn1407(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, d, a, e int32
	c = 12
	f = *(*int32)(unsafe.Add(b, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(b, uint32(f+c)))
	if d != 0 {
		a = d
	} else {
		a = 20198636
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = e + 1
	}
	return a
}
func Fn1408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, a, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(b, uint32(e+16)))
	if c != 0 {
		a = c
	} else {
		a = 20198636
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn1409(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, f, a, e, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d+38))))
	if f != 1 {
		c = 20198636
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
func Fn1417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, c, i, j, k, g, h int32
	d = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = Fn1414(m, e, l1, d, 0)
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
	if c == 20193232 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if i&536870912 != 0 {
		goto a
	}
	j = Fn2627(m, c, 20193232)
	a = m.M
	if j != 0 {
		goto a
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	g = -1
d:
	h = g
	goto b
a:
	k = Fn1831(m, b, l1)
	a = m.M
	g = k
	goto d
}
func Fn1421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	c = Fn1412(m, l0, l1)
	a = m.M
	if -1 < c {
		b = 20198636
	} else {
		d = 0
		e = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, e, 16781359)
		a = m.M
		b = d
	}
	return b
}
func Fn1422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, o, f, e, g, c, d, p, q, h, i, j, k, l int32
	b = Fn1393(m, l0, l0)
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
	Fn4147(m, 16960581, 3269)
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
	Fn2144(m, b)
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
func Fn1423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, e, u, v, i, c, j, k, l, n, o, f, p, w, q int32
	var x, b, g, y, z, A, B, h, r, s int32
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if e == t {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = v + -1
	Fn2197(m, e)
	a = m.M
	c = e
e:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(k+3836)))
	n = l + 4
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	f = c + -8
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	p = c + -4
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o | w&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = j
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20193444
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
	if g == 20193232 {
		goto i
	}
	z = Fn2627(m, g, 20193232)
	a = m.M
	if z == 0 {
		goto b
	}
i:
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, A, 16792923)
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
	i = Fn4220(m, 20190240)
	a = m.M
	if i != 0 {
		c = i
		goto e
	}
	Fn1777(m, 20193444)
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
	Fn2144(m, b)
	a = m.M
	goto a
h:
	B = Fn1825(m, b, l0, 1, 0)
	a = m.M
	h = B
	goto c
b:
	Fn4147(m, 16960634, 4369)
	a = m.M
	h = -1
	goto c
}
func Fn1435(m *base.Module, l0 int64) int32 {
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
		b = 16906872
		goto a
	}
	return 16928294
a:
	return b
b:
	c = *(*int32)(unsafe.Add(d, uint32(base.I32_wrap_i64(l0)&7<<2)+uint32(_consts[34])))
	b = c
	goto a
}
func Fn1436(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	if c != 0 {
		a = c
	} else {
		a = 20198636
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn1444(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d int32
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = l1
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	b = c + l1&4095<<3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	return
}
func Fn1445(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c, f int32
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	b = e + l0&4095<<3
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if c == d {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c+68)))
		if f != l0 {
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 0
		}
	}
	return
}
func Fn1453(m *base.Module, l0 int32) int32 {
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
	Fn2994(m, d)
	a = m.M
	i = Fn3065(m, d, 16997943, b)
	a = m.M
	if -1 < i {
		j = Fn3011(m, c+12)
		a = m.M
		e = j
	} else {
		Fn2998(m, c+12)
		a = m.M
		e = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return e
}
func Fn1455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, d, u, v, h, b, i, j, k, l, n, o, e, p int32
	var w, q, x, r, s, t int32
	if l1 == 20198636 {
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
	Fn4147(m, 16960661, 68)
	a = m.M
	s = 0
e:
	t = s
	goto a
d:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if d == g {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = v + -1
	Fn2197(m, d)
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
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(k+3836)))
	n = l + 4
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	e = b + -8
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	p = b + -4
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o | w&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 223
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
	h = Fn4220(m, 20156008)
	a = m.M
	if h == 0 {
		r = g
		goto j
	}
	b = h
	goto g
}
func Fn1459(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, b, d, i, j, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = b + 12
	Fn2994(m, d)
	a = m.M
	i = Fn3065(m, d, 16999090, c)
	a = m.M
	if -1 < i {
		j = Fn3011(m, b+12)
		a = m.M
		e = j
	} else {
		Fn2998(m, b+12)
		a = m.M
		e = 0
	}
	m.G0 = b + 48
	m.G0 = c + 16
	return e
}
func Fn1460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1468(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, b, d, i, j, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = b + 12
	Fn2994(m, d)
	a = m.M
	i = Fn3065(m, d, 16999108, c)
	a = m.M
	if -1 < i {
		j = Fn3011(m, b+12)
		a = m.M
		e = j
	} else {
		Fn2998(m, b+12)
		a = m.M
		e = 0
	}
	m.G0 = b + 48
	m.G0 = c + 16
	return e
}
func Fn1470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1486(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+60)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20198636
}
func Fn1488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+40)))
	if c != 0 {
		a = c
	} else {
		a = 20198636
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn1490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+52)))
	if c != 0 {
		a = c
	} else {
		a = 20198636
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn1496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+64)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20309452
}
func Fn1510(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, j, f, g, k, l, n, h, o, p, i, q, r int32
	var s, t, u int32
	_ = s
	d = l0 + -8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		e = -4
		c = l0 + e
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		f = j & e
		*(*int32)(unsafe.Add(a, uint32(f))) = b
		g = b + 4
		k = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = k&3 | f
		l = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = l
		n = *(*int32)(unsafe.Add(a, _consts[9]))
		h = n + 3824
		o = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = o + -1
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = p & 1
	}
	i = l0 + 4
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(q+96)))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t+160)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, y, c, z, i, j, k, l, A, e, f, n, B, d, o int32
	var p, C, q, b, g, D, r, E, s, t, F, u, v, h int32
	if l1 != 0 {
		goto e
	}
	Fn4147(m, 16960771, 714)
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
	D = *(*int32)(unsafe.Add(a, _consts[0]))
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
	t = 20198636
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
		y = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, y, 16951298)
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
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, C, 16803312)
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
func Fn1557(m *base.Module, l0 int32) {
	a := m.M
	var w, x, j, k, l, y, b, n, o, z, i, A, B, p, q, C int32
	var r, D, E, d, e, s, t, F, u, f, g, G, c, h, v, H int32
	_, _, _, _, _, _ = z, A, B, C, D, H
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[39])))
	k = *(*int32)(unsafe.Add(a, _consts[40]))
	l = (int32(uint32(k)>>14)&1+base.B2i32(k&24 != w))<<3 + 20
	y = m.G0
	b = y - 400
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16801827
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = b + 160
	o = 128
	z = Fn4663(m, n, o, 16899760, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	i = b + 32
	A = Fn4663(m, i, o, 17051910, b)
	a = m.M
	B = Fn12638(m, i, l0)
	a = m.M
	p = Fn12685(m, i)
	a = m.M
	if 34 < p {
		goto c
	}
	q = p + -35
d:
	C = Fn12637(m, 32, l0)
	a = m.M
	r = q + 1
	if r != 0 {
		q = r
		goto d
	}
c:
	D = Fn12637(m, 61, l0)
	a = m.M
	E = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+309)) = uint16(E)
	d = 20
	e = l * j
	s = 3
e:
	t = base.I32_div_u_s(e, int32(10))
	F = t*246 + e + 48
	*(*uint8)(unsafe.Add(a, uint32(b+288+d))) = uint8(F)
	u = -1
	f = s + u
	g = d + u
	if d != 0 {
		goto f
	}
	c = g
	h = f
a:
	if uint32(e) < 10 {
		goto g
	}
	if -1 < c {
		d = c
		e = t
		s = h
		goto e
	}
g:
	if c < 0 {
		goto b
	}
	v = c + 1
	if v == 0 {
		goto b
	}
	base.MemoryFill(m, b+288, int32(32), v)
b:
	H = Fn12638(m, b+288, l0)
	a = m.M
	m.G0 = b + 400
	return
f:
	if f != 0 {
		c = g
		h = f
		goto a
	}
	if !(10 <= uint32(e)) {
		c = g
		h = f
		goto a
	}
	G = 44
	*(*uint8)(unsafe.Add(a, uint32(b+288+g))) = uint8(G)
	c = d + -2
	h = 3
	goto a
}
func Fn1562(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, B, C, k, d, D, E, F, e, c, b, l, n, o, f int32
	var p, G, q, H, r, s, t, u, v, i, g, w, h, I, x, y int32
	var j int32
	_, _, _ = B, F, H
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&2 == 0 {
		B = 0
		C = m.G0
		k = 16
		d = C - k
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d))) = 16960581
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 534
		D = *(*int32)(unsafe.Add(a, _consts[0]))
		E = *(*int32)(unsafe.Add(a, _consts[15]))
		F = Fn4108(m, D, E, 16879944, d)
		a = m.M
		m.G0 = d + k
		return -1
	}
	if l2 != 0 {
		goto d
	}
	Fn4147(m, 16960581, 508)
	a = m.M
	j = -1
a:
	return j
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = c + 1
	if e < b {
		goto b
	}
	if e < 33 {
		goto e
	}
	if b < e>>1 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = c + -1
	t = c + l1
	u = 0
	if u < t {
		goto f
	}
	v = u
g:
	if l1 < 0 {
		goto h
	}
	i = l1
i:
	if i < c {
		goto j
	}
	g = c
k:
	if s < g {
		goto l
	}
	w = s
	h = c<<2 + r + -4
m:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h+4))) = I
	x = w + -1
	if g <= x {
		w = x
		h = h + -4
		goto m
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + 1
n:
	*(*int32)(unsafe.Add(a, uint32(r+g<<2))) = l2
	j = 0
	goto a
b:
	l = -4
	n = (c + b>>3 + 7) & l
	if n-b < 1 {
		goto o
	}
	o = n
p:
	if b != 0 {
		goto q
	}
	f = 0
r:
	if 536870911 < uint32(f) {
		goto s
	}
	p = l0 + 12
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	q = Fn2364(m, G, f<<2)
	a = m.M
	if q != 0 {
		goto t
	}
s:
	if e <= b {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	goto c
o:
	o = c&l + 4
	goto p
q:
	f = o
	goto r
u:
	H = Fn4137(m)
	a = m.M
	j = -1
	goto a
f:
	v = t
	goto g
h:
	i = v
	goto i
j:
	g = i
	goto k
}
func Fn1595(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16960581
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 3284
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	J = Fn4108(m, H, I, 16879944, d)
	a = m.M
	m.G0 = d + n
	return 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 0 {
		goto h
	}
	l = 20309452
b:
	return l
h:
	if -1 < b {
		goto i
	}
	Fn4147(m, 16960884, 40)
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
	w = *(*int32)(unsafe.Add(a, _consts[9]))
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
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	e = N + b<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if f == L {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))) = P + -1
	Fn2197(m, f)
	a = m.M
	i = f
	goto e
o:
	p = Fn4137(m)
	a = m.M
	if p != 0 {
		c = p
		goto d
	}
	goto c
a:
	o = Fn4222(m, 20216096, b)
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
func Fn1596(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != 0 {
		c = l0 + 8
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = 0
		e = Fn2577(m, b, d)
		a = m.M
		return e
	}
	return 20309452
}
func Fn1608(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn1612(m *base.Module, l0 int32) {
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
		y = *(*int32)(unsafe.Add(a, _consts[9]))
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
				Fn2144(m, b)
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
		F = *(*int32)(unsafe.Add(a, _consts[9]))
		s = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	t = H + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2375(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	return
}
func Fn1623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, d int32
	b = 0
	e = Fn1576(m, l0, l1)
	a = m.M
	if e < b {
		d = b
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
		}
		d = l0
	}
	return d
}
func Fn1624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, d int32
	b = 0
	e = Fn1579(m, l0, l1)
	a = m.M
	if e < b {
		d = b
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
		}
		d = l0
	}
	return d
}
func Fn1639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, s, t, b, u, f, g, v, w, d, x, l, h, n, o, c int32
	var y, p, q, i, j, r, e, z int32
	_, _ = x, y
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k < 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = *(*int32)(unsafe.Add(a, uint32(s+8)))
	b = t - k
	if b < 0 {
		goto b
	}
	if 1029 < uint32(b+5) {
		goto c
	}
	e = b<<4 + 20252432
a:
	return e
b:
	z = Fn1648(m, 0)
	a = m.M
	return z
c:
	if 2147483646 < uint32(b+1073741823) {
		goto d
	}
	u = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == u {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = w + -1
	Fn2197(m, g)
	a = m.M
	h = g
f:
	n = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ n - n
	o = 8
	*(*int32)(unsafe.Add(a, uint32(h+o))) = int32(uint32(b)>>30)&2 | o
	e = h
	goto a
d:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto g
	}
	y = Fn4137(m)
	a = m.M
	e = 0
	goto a
e:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		x = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = l + 1
h:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto f
g:
	p = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < q {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = q + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ p - p
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	r = int32(uint32(j) >> 30)
	if r != 0 {
		i = i + 4
		j = r
		goto j
	}
	e = c
	goto a
}
func Fn1643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, u, v, n, b, w, f, g, x, y, d, z, o, h, p int32
	var q, c, A, r, s, i, j, t, e int32
	_, _ = z, A
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k == 0 {
		goto b
	}
	l = 8
	u = *(*int32)(unsafe.Add(a, uint32(k+l)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	n = v + 1
	if n <= u {
		b = n
		goto c
	}
b:
	b = 0
c:
	if 1029 < uint32(b+5) {
		goto d
	}
	e = b<<4 + 20252432
a:
	return e
d:
	if 2147483646 < uint32(b+1073741823) {
		goto e
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == w {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = y + -1
	Fn2197(m, g)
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
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	A = Fn4137(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		z = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = o + 1
i:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	r = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = s + 1
j:
	Fn2197(m, c)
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
func Fn1654(m *base.Module, l0 int32) int32 {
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
	Fn4147(m, 16960771, 604)
	a = m.M
	i = -1
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, E, 16900847)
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
	l = Fn507(m, l0)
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
	Fn2144(m, b)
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
func Fn1655(m *base.Module, l0 int32) int32 {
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
	Fn4147(m, 16960771, 604)
	a = m.M
	i = -1
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		x = i
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, F, 16791302)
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
	l = Fn507(m, l0)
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
	Fn2144(m, b)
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
func Fn1666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, b, i, j, k, d, e, f, l int32
	_, _ = g, k
	if l0 != 0 {
		d = 1
		e = -1
		if l2 == e {
			f = d
		} else {
			f = int32(uint32(l2^e)>>2) & d
		}
		l = Fn1661(m, l0, l1, base.B2i32(l2&3 != 0), f)
		a = m.M
		return l
	}
	g = 0
	h = m.G0
	c = 16
	b = h - c
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16960771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1470
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	k = Fn4108(m, i, j, 16879944, b)
	a = m.M
	m.G0 = b + c
	return 0
}
func Fn1674(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1665(m, l0, l1, 2, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 3 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[16]))
			Fn4116(m, f, 16789440)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1675(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1665(m, l0, l1, 4, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 5 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[16]))
			Fn4116(m, f, 16900755)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1665(m, l0, l1, 8, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 9 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[16]))
			Fn4116(m, f, 16900709)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1677(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1665(m, l0, l1, 4, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 5 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[16]))
			Fn4116(m, f, 16803396)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1678(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1665(m, l0, l1, 2, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 3 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[16]))
			Fn4116(m, f, 16803555)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1679(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1665(m, l0, l1, 4, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 5 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[16]))
			Fn4116(m, f, 16803672)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1680(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = Fn1665(m, l0, l1, 8, 31)
	b = m.M
	if d < c {
		a = c
	} else {
		if uint32(d) < 9 {
			a = 1
		} else {
			e = 0
			f = *(*int32)(unsafe.Add(b, _consts[16]))
			Fn4116(m, f, 16803591)
			b = m.M
			a = e
		}
	}
	return a
}
func Fn1715(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, f, c, b, g, h, d int32
	a = 0
	f = m.G0
	c = 16
	b = f - c
	m.G0 = b
	g = Fn1682(m, l0, b+12, a, a, a)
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
func Fn1722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = Fn2542(m, l1, 20516072, 20189480, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	d = 31
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(c) >> (uint(d) % 32))
	e = c >> (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e & 16917305
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e & 16843752
	return
}
func Fn1730(m *base.Module, l0 int32) {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn1736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, q, r, s, t, h, c, d, i, u, j, k, v, w, l, n int32
	var e, o, p, x, y, z, b, f int32
	g = 20199428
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
						z = Fn1713(m, l0, l1)
						a = m.M
						b = z
					} else {
						y = Fn1712(m, l0, l1)
						a = m.M
						b = y
					}
				} else {
					if n != 2 {
						x = Fn1712(m, l1, l0)
						a = m.M
						b = x
					} else {
						e = Fn1713(m, l0, l1)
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
				w = Fn1690(m, base.I64_extend_i32_s(u*(j-c&k))+base.I64_extend_i32_s(v*(j-d&k)))
				a = m.M
				b = w
			}
			f = b
		}
	}
	return f
}
func Fn1737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, q, r, s, t, h, c, d, i, u, j, k, v, w, l, n int32
	var x, e, o, p, y, z, b, f int32
	g = 20199428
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
						z = Fn1712(m, l0, l1)
						a = m.M
						b = z
					} else {
						y = Fn1713(m, l0, l1)
						a = m.M
						b = y
					}
				} else {
					if n != 2 {
						e = Fn1713(m, l0, l1)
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
						x = Fn1712(m, l1, l0)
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
				w = Fn1690(m, base.I64_extend_i32_s(u*(j-d&k))-base.I64_extend_i32_s(v*(j-c&k)))
				a = m.M
				b = w
			}
			f = b
		}
	}
	return f
}
func Fn1738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, t, u, v, w, h, i, j, k, l, n, x, o, p, y, z int32
	var b, A, B, q, c, C, D, E, r, s, d, e, f int32
	g = 20199428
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
	z = Fn1690(m, base.I64_extend_i32_s(x*(o-j&p))*base.I64_extend_i32_s(y*(o-l&p)))
	a = m.M
	e = z
c:
	f = e
b:
	return f
e:
	b = Fn1758(m, l0, l1)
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
	E = Fn1690(m, 0-base.I64_extend_i32_s(D*(1-c&3)))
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
	Fn2144(m, b)
	a = m.M
d:
	d = E
	goto a
}
func Fn1755(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, d, r, s, t, i, u, v, g, w, j, x, k, y, e, h int32
	var z, A, f, B, l, c, n, o int32
	var C, D, b float64
	var p int64
	q = m.G0
	d = q - 16
	m.G0 = d
	if l0 != 0 {
		goto c
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	b = float64(-1)
a:
	m.G0 = d + 16
	if base.F64_ne(b, float64(-1)) != 0 {
		goto d
	}
	g = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if j == g {
		k = g
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = x
e:
	if k != 0 {
		o = g
		goto f
	}
d:
	y = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if h == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))) = A + -1
	c = h
b:
	Fn2197(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+8))) = b
	n = c
h:
	o = n
f:
	return o
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if s&1 == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, t, 16951298)
		a = m.M
		b = float64(-1)
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(i)) {
		u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		b = base.F64_convert_i32_s(u * (1 - i&3))
		goto a
	}
	C = Fn1695(m, l0, d+8)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if !(p < 1025) {
		v = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, v, 16802109)
		a = m.M
		b = float64(-1)
		goto a
	}
	D = Fn12583(m, C, base.I32_wrap_i64(p))
	a = m.M
	b = D
	goto a
g:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		B = Fn4137(m)
		a = m.M
		n = B
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20182860
	l = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < l {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = l + 1
	c = f
	goto b
}
func Fn1762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, n, o, w, x, e, f, y, z, c, A, p, g, i, q, r int32
	var j, h, k, d int32
	var b, s, t, l, u int64
	_ = A
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = int32(uint32(v) >> 3)
	if n == 0 {
		return base.I32_wrap_i64(int64(0))<<4 + 20252432
	}
	o = n + -1
	w = *(*int32)(unsafe.Add(a, uint32(l0+o<<2+12)))
	b = base.I64_extend_i32_u(o)*30 + base.I64_extend_i32_u(32-base.I32_clz(w))
	if 1029 < uint64(b+5) {
		goto b
	}
	d = base.I32_wrap_i64(b)<<4 + 20252432
a:
	return d
b:
	if 2147483646 < uint64(b+1073741823) {
		goto c
	}
	x = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if f == x {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))) = z + -1
	Fn2197(m, f)
	a = m.M
	g = f
e:
	i = base.I32_wrap_i64(b)
	q = i >> 31
	*(*int32)(unsafe.Add(a, uint32(g+12))) = i ^ q - q
	r = 8
	*(*int32)(unsafe.Add(a, uint32(g+r))) = int32(uint32(i)>>30)&2 | r
	d = g
	goto a
c:
	s = b >> 63
	t = b ^ s - s
	if uint64(t) < 1152921504606846976 {
		goto f
	}
	j = 3
g:
	h = Fn1646(m, j)
	a = m.M
	if h != 0 {
		goto h
	}
	d = 0
	goto a
d:
	c = Fn2372(m, 16)
	a = m.M
	if c == 0 {
		A = Fn4137(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < p {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = p + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	g = c
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = j<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	k = h + 12
	l = t
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = base.I32_wrap_i64(l) & 1073741823
	u = int64(uint64(l) >> 30)
	if u != 0 {
		k = k + 4
		l = u
		goto j
	}
	d = h
	goto a
f:
	j = 2
	goto g
}
func Fn1780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, d, e, k, f, b, g, h, i, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if c != -1 {
		i = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[42]))
	d = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	if d != -1 {
		i = d
		goto b
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2144(m, b)
	a = m.M
a:
	return -3
b:
	l = Fn1778(m, l0, l1, i)
	a = m.M
	return l
}
func Fn1845(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, k, p, q, I, J, r, s, b, t, K, l, L, u, c int32
	var N, d, v, e, w, x, f, y, z, A, g, B, h, C, D, i int32
	var E, F, G, O, P, j, H, Q int32
	n = 0
	o = 20193232
	k = *(*int32)(unsafe.Add(a, _consts[43]))
	p = *(*int32)(unsafe.Add(a, _consts[44]))
	if k&4 == n {
		s = p
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[45]))
	I = *(*int32)(unsafe.Add(a, uint32(q+16)))
	J = *(*int32)(unsafe.Add(a, uint32(q+12)))
	r = I + J
	s = p + r<<2 + (r+3)&-4 + 4
i:
	b = Fn4221(m, s, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != n))<<3)
	a = m.M
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = o
	t = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < t {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = t + 1
j:
	Fn2197(m, b)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if K&4 == 0 {
		goto h
	}
	Fn1893(m, b, o)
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
	Fn2144(m, e)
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
	Fn2144(m, f)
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
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	if 79 < uint32(H) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47]))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))) = l0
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
	Fn2144(m, h)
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
	Fn2144(m, i)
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
	Fn2365(m, l0)
	a = m.M
	goto a
}
func Fn1857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var e, a, b, f, c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	b = Fn1781(m, l0, l1, l2, a+12)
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
func Fn1869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, B, C, k, D, b, E, c, h, F, G, H, l, n, d, I int32
	var o, p, J, q, K, r, s, L, t, u, v, N, e, w, x, y int32
	var f, g, i, z, A int32
	_ = L
	j = Fn12685(m, l1)
	a = m.M
	if -1 < j {
		goto g
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, C, 16900328)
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
	if h == 20193232 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if F&536870912 != 0 {
		goto a
	}
	G = Fn2627(m, h, 20193232)
	a = m.M
	if G != 0 {
		goto a
	}
	Fn4147(m, 16960634, 2568)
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
	Fn2144(m, b)
	a = m.M
e:
	return i
g:
	k = 0
	D = Fn3050(m, l1, j, 1, k, k)
	a = m.M
	b = D
	goto h
a:
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if H != 20225472 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if l != -1 {
		v = l
		goto f
	}
i:
	n = Fn2165(m, b)
	a = m.M
	if n != -1 {
		v = n
		goto f
	}
	d = Fn4125(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d+4)))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	if I == o {
		goto j
	}
	Fn4105(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	i = -1
	goto d
f:
	N = Fn1781(m, l0, b, v, c+12)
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
	if p != 20193232 {
		goto l
	}
	r = 17036955
	s = o
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	L = Fn4103(m, s, r, c)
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
	Fn2144(m, d)
	a = m.M
	goto b
l:
	J = Fn2627(m, p, 20193232)
	a = m.M
	if J != 0 {
		goto n
	}
	q = 17036996
o:
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	r = q
	s = K
	goto m
n:
	q = 17036955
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
func Fn1871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, v, w, h, x, b, y, d, z, i, j, c, A, k, l, B int32
	var n, C, o, p, D, q, f, r, s, E, e, t, u int32
	_ = D
	g = Fn12685(m, l1)
	a = m.M
	if -1 < g {
		goto d
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, w, 16900328)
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
	if z != 20225472 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if i != -1 {
		s = i
		goto b
	}
f:
	j = Fn2165(m, b)
	a = m.M
	if j != -1 {
		s = j
		goto b
	}
	c = Fn4125(m)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if A == k {
		goto g
	}
	Fn4105(m, c)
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
	Fn2144(m, b)
	a = m.M
c:
	return e
d:
	h = 0
	x = Fn3050(m, l1, g, 1, h, h)
	a = m.M
	b = x
	goto e
b:
	E = Fn1813(m, l0, b, s)
	a = m.M
	e = E
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l != 20193232 {
		goto h
	}
	o = 17036955
	p = k
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	D = Fn4103(m, p, o, d)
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
	Fn2144(m, c)
	a = m.M
	e = f
	goto a
h:
	B = Fn2627(m, l, 20193232)
	a = m.M
	if B != 0 {
		goto j
	}
	n = 17036996
k:
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	o = n
	p = C
	goto i
j:
	n = 17036955
	goto k
}
func Fn1873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d != 0 {
		e = d
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = b + 1
		}
		*(*int32)(unsafe.Add(a, uint32(c+8))) = b
		e = b
	}
	return e
}
func Fn1932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	if uint32(l2+-1) < 2 {
		goto a
	}
	c = Fn4245(m, 16803735, l2, 1, 2)
	a = m.M
	if c == 0 {
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		b = 20198636
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = e
b:
	f = Fn1824(m, l0, d, b)
	a = m.M
	return f
}
func Fn1936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, l, r, s, t, b, u, f, g, v, w, d, x, n, h, o int32
	var c, y, p, j, k, q, e int32
	_, _ = x, y
	i = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l == i {
		b = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if r != s {
		b = i
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	b = t
b:
	if 1024 < uint32(b) {
		goto c
	}
	e = b<<4 + 20252432
a:
	return e
c:
	if 1073741823 < uint32(b) {
		goto d
	}
	u = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == u {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = w + -1
	Fn2197(m, g)
	a = m.M
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	o = 8
	*(*int32)(unsafe.Add(a, uint32(h+o))) = o
	e = h
	goto a
d:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto g
	}
	y = Fn4137(m)
	a = m.M
	e = 0
	goto a
e:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		x = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < n {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = n + 1
h:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < p {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = p + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 16
	j = b
	k = c + 12
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = j & 1073741823
	q = int32(uint32(j) >> 30)
	if q != 0 {
		j = q
		k = k + 4
		goto j
	}
	e = c
	goto a
}
func Fn1949(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, c, g, h, f, k, a, d, l, n, o, e, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	g = Fn862(m, 20190240, l0)
	b = m.M
	if g != 0 {
		*(*int32)(unsafe.Add(b, uint32(c))) = g
		h = 17037769
		f = 0
		k = m.G0
		a = k - 16
		m.G0 = a
		*(*int32)(unsafe.Add(b, uint32(a))) = c
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = h
		d = Fn4648(m, h, f)
		b = m.M
		if d < f {
			e = f
		} else {
			if d != 0 {
				l = *(*int32)(unsafe.Add(b, uint32(a)+12))
				*(*int32)(unsafe.Add(b, uint32(a)+4)) = l
				if d != 1 {
					o = Fn4650(m, a+8, a+4, 0, d)
					b = m.M
					e = o
				} else {
					n = Fn4649(m, a+8, a+4)
					b = m.M
					e = n
				}
			} else {
				e = 20198636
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
func Fn1970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, d int32
	b = 0
	e = Fn1969(m, l0, l1)
	a = m.M
	if e < b {
		d = b
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
		}
		d = l0
	}
	return d
}
func Fn2011(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, d, i, b, e, j, k, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	if h&1 != 0 {
		d = 16997507
	} else {
		d = 16997492
	}
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = b + 12
	Fn2994(m, e)
	a = m.M
	j = Fn3065(m, e, d, c)
	a = m.M
	if -1 < j {
		k = Fn3011(m, b+12)
		a = m.M
		f = k
	} else {
		Fn2998(m, b+12)
		a = m.M
		f = 0
	}
	m.G0 = b + 48
	m.G0 = c + 16
	return f
}
func Fn2018(m *base.Module) int32 {
	a := m.M
	var d, e, p, q, f, r, g, s, h, t, u, i, v, j, w, k int32
	var x, l, b, n, o, c int32
	d = 0
	e = -1
	p = *(*int32)(unsafe.Add(a, _consts[50]))
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if f == d {
		g = d
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(f+4)))
		g = r
	}
	s = Fn4118(m, g, p)
	a = m.M
	if s != 0 {
		c = e
	} else {
		h = 0
		t = *(*int32)(unsafe.Add(a, _consts[51]))
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		i = *(*int32)(unsafe.Add(a, uint32(u+88)))
		if i == h {
			j = h
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(i+4)))
			j = v
		}
		w = Fn4118(m, j, t)
		a = m.M
		if w != 0 {
			c = e
		} else {
			k = 0
			x = *(*int32)(unsafe.Add(a, _consts[0]))
			l = x + 88
			b = *(*int32)(unsafe.Add(a, uint32(l)))
			*(*int32)(unsafe.Add(a, uint32(l))) = k
			if b == k {
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < n {
				} else {
					o = n + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = o
					if o != 0 {
					} else {
						Fn2144(m, b)
						a = m.M
					}
				}
			}
			c = 0
		}
	}
	return c
}
func Fn2057(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, v, 16798968)
	a = m.M
	return u
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if 1029 < uint32(b+5) {
		goto d
	}
	e = b<<4 + 20252432
a:
	return e
d:
	if 2147483646 < uint32(b+1073741823) {
		goto e
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == w {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = y + -1
	Fn2197(m, g)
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
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	A = Fn4137(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		z = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = k + 1
i:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	o = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = p + 1
j:
	Fn2197(m, c)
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
func Fn2058(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, g, 16798968)
	a = m.M
	return f
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if h != 0 {
		goto c
	}
	b = 20150632
d:
	return b
c:
	b = 20150616
	goto d
}
func Fn2059(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, v, 16798968)
	a = m.M
	return u
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if 1029 < uint32(b+5) {
		goto d
	}
	e = b<<4 + 20252432
a:
	return e
d:
	if 2147483646 < uint32(b+1073741823) {
		goto e
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == w {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = y + -1
	Fn2197(m, g)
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
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	A = Fn4137(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		z = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = k + 1
i:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	o = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = p + 1
j:
	Fn2197(m, c)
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
func Fn2060(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, j, 16798968)
	a = m.M
	return i
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	c = Fn12685(m, b)
	a = m.M
	if -1 < c {
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, l, 16900328)
	a = m.M
	e = k
d:
	return e
c:
	d = 0
	n = Fn3050(m, b, c, 1, d, d)
	a = m.M
	e = n
	goto d
}
func Fn2061(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, f, 16798968)
	a = m.M
	return e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	h = Fn1648(m, g)
	a = m.M
	return h
}
func Fn2065(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, g, 16798968)
	a = m.M
	return f
b:
	if b&10 != 0 {
		goto c
	}
	c = 20150632
d:
	return c
c:
	c = 20150616
	goto d
}
func Fn2066(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, g, 16798968)
	a = m.M
	return f
b:
	if b&12 != 0 {
		goto c
	}
	c = 20150632
d:
	return c
c:
	c = 20150616
	goto d
}
func Fn2067(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, g, 16798968)
	a = m.M
	return f
b:
	if b&14 != 0 {
		goto c
	}
	c = 20150632
d:
	return c
c:
	c = 20150616
	goto d
}
func Fn2074(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, d, e, j, k, l, f, n, q, o, g, h, r, s, p int32
	var b, t, u, v, w, x int32
	_, _ = r, v
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20197256 {
		goto c
	}
	i = 20197256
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
		*(*int32)(unsafe.Add(a, uint32(b))) = 16960996
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 128
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		u = *(*int32)(unsafe.Add(a, _consts[15]))
		v = Fn4108(m, t, u, 16879944, b)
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
func Fn2085(m *base.Module, l0 int32, l1 int32) int32 {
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
		b = 20198636
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	return b
}
func Fn2088(m *base.Module, l0 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = 20197680
		e = 1920
		f = *(*int32)(unsafe.Add(a, _consts[52]))
		b = f + 1
		*(*int32)(unsafe.Add(a, _consts[52])) = b
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	}
	return l0
}
func Fn2094(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, u, v, j, w, c, d, b, h, k, l, g, x, n, y, z int32
	var A, o, p, q, e, r, s, t int32
	var f int64
	_ = A
	i = Fn12685(m, l0)
	a = m.M
	if -1 < i {
		goto d
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, v, 16900328)
	a = m.M
	c = u
e:
	if c == 0 {
		return 0
	}
	d = 0
	b = Fn2624(m, 20198044, d)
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
	h = Fn1776(m)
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
	Fn2144(m, c)
	a = m.M
c:
	return r
d:
	j = 0
	w = Fn3050(m, l0, i, 1, j, j)
	a = m.M
	c = w
	goto e
b:
	Fn2144(m, b)
	a = m.M
	e = q
	goto a
f:
	g = 0
	x = Fn2092(m, b, h, c, g)
	a = m.M
	if x == 0 {
		n = b + 8
		y = *(*int32)(unsafe.Add(a, uint32(n)))
		Fn1787(m, y)
		a = m.M
		Fn2201(m, b)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(n)))
		A = Fn1911(m, 2, z)
		a = m.M
		Fn4215(m, b)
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
func Fn2095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	d = *(*int32)(unsafe.Add(a, uint32(c+3848)))
	if d != b {
		g = Fn2096(m, l0, l1)
		a = m.M
		return g
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, f, 16947143)
	a = m.M
	return e
}
func Fn2100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = 20197680
		e = 1920
		f = *(*int32)(unsafe.Add(a, _consts[52]))
		b = f + 1
		*(*int32)(unsafe.Add(a, _consts[52])) = b
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	}
	g = Fn2101(m, 0, l1, l2, l0)
	a = m.M
	return g
}
func Fn2105(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, d, e, j, k, l, f, n, q, o, g, h, r, s, p int32
	var b, t, u, v, w int32
	_, _ = r, v
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20198044 {
		goto c
	}
	i = 20198044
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
		*(*int32)(unsafe.Add(a, uint32(b))) = 16960855
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 833
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		u = *(*int32)(unsafe.Add(a, _consts[15]))
		v = Fn4108(m, t, u, 16879944, b)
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
func Fn2106(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, d, f, l, n, e, o, p, q, c, r, s, g, h, t, u int32
	var v, b, i, j, w int32
	_ = n
	k = m.G0
	d = k - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20198044 {
		goto c
	}
	l = Fn2627(m, f, 20198044)
	a = m.M
	if l != 0 {
		goto c
	}
	n = Fn4136(m)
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
	Fn2144(m, b)
	a = m.M
d:
	w = Fn3114(m, b, 0)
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
	q = Fn1799(m, e, 20280032, d+12)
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
	Fn2144(m, c)
	a = m.M
a:
	t = Fn4117(m)
	a = m.M
	if t != 0 {
		b = 0
		goto b
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, v, 16922882)
	a = m.M
	b = u
	goto b
}
func Fn2109(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, d, e, j, k, l, f, n, s, o, g, h, t, u, v int32
	var b, p, q, w, x, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20198044 {
		goto c
	}
	i = 20198044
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
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	b = Fn3052(m, 16885718)
	a = m.M
	if b == t {
		goto a
	}
	Fn4107(m, v, u, b)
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
	Fn2144(m, b)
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
func Fn2110(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, d, e, j, k, l, f, n, r, o, g, h, s, t, u int32
	var b, p, q, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20198044 {
		goto c
	}
	i = 20198044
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
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	b = Fn3052(m, 16885718)
	a = m.M
	if b == s {
		goto a
	}
	Fn4107(m, u, t, b)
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
	Fn2144(m, b)
	a = m.M
a:
	return 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	return v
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
	goto d
}
func Fn2134(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn2164(m *base.Module, l0 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = Fn4103(m, g, 17045220, b)
	a = m.M
	m.G0 = b + c
	return -1
}
func Fn2178(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = Fn4103(m, h, 16927284, b)
	a = m.M
	m.G0 = b + c
	return d
}
func Fn2189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d != 0 {
		goto b
	}
	c = 20198636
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
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, g, 16805556)
	a = m.M
	b = f
a:
	return b
}
func Fn2192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d != 0 {
		goto b
	}
	c = 20199428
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
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, g, 16805584)
	a = m.M
	b = f
a:
	return b
}
func Fn2196(m *base.Module, l0 int32) {
	b := m.M
	var a, e, f, c, d int32
	a = 476
	for {
		if a == 432 {
		} else {
			e = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
			f = Fn4809(m)
			b = m.M
			Fn2680(m, l0, e, 1, base.B2i32(l0 == f))
			b = m.M
		}
		c = -4
		d = a + c
		if d != c {
			a = d
			continue
		}
		break
		break
	}
	return
}
func Fn2198(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	_ = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	b = *(*int32)(unsafe.Add(a, _consts[54]))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, _consts[55]))
		d = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, 0, c)
		a = m.M
	}
	return
}
func Fn2341(m *base.Module, l0 int32) int32 {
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
		d = Fn12723(m, c)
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
func Fn2358(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	b = 0
	if l0 < b {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[56]))
		e = *(*int32)(unsafe.Add(a, _consts[57]))
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, d, l0)
		a = m.M
		c = f
	}
	return c
}
func Fn2359(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[56]))
	e = *(*int32)(unsafe.Add(a, _consts[58]))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, l1)
	a = m.M
	b = f
b:
	return b
}
func Fn2360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	b = 0
	if l1 < b {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[56]))
		e = *(*int32)(unsafe.Add(a, _consts[59]))
		f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, l1)
		a = m.M
		c = f
	}
	return c
}
func Fn2362(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	b = 0
	if l0 < b {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[60]))
		e = *(*int32)(unsafe.Add(a, _consts[61]))
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, d, l0)
		a = m.M
		c = f
	}
	return c
}
func Fn2363(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[60]))
	e = *(*int32)(unsafe.Add(a, _consts[62]))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, l1)
	a = m.M
	b = f
b:
	return b
}
func Fn2364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	b = 0
	if l1 < b {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[60]))
		e = *(*int32)(unsafe.Add(a, _consts[63]))
		f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, l1)
		a = m.M
		c = f
	}
	return c
}
func Fn2372(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	b = 0
	if l0 < b {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[64]))
		e = *(*int32)(unsafe.Add(a, _consts[65]))
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, d, l0)
		a = m.M
		c = f
	}
	return c
}
func Fn2373(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[66]))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, l1)
	a = m.M
	b = f
b:
	return b
}
func Fn2374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	b = 0
	if l1 < b {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[64]))
		e = *(*int32)(unsafe.Add(a, _consts[67]))
		f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, l1)
		a = m.M
		c = f
	}
	return c
}
func Fn2389(m *base.Module, l0 int32) {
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
		l = *(*int32)(unsafe.Add(a, _consts[9]))
		h = l + 3824
		n = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = n + -1
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o & 1
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if p == 0 {
	} else {
		Fn3367(m, l0)
		a = m.M
	}
	Fn515(m, l0+8)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(q+160)))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn2405(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if 5 < uint32(c) {
		Fn2375(m, l0)
		a = m.M
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = l0
	return
}
func Fn2406(m *base.Module, l0 int32) int32 {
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
		g = Fn1648(m, e)
		a = m.M
		return g
	}
	return 0
}
func Fn2411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, i, j, Q, R, g, S, r, k, s, t, f, T, u, v, l int32
	var n, w, b, o, U, V, x, y, c, z, W, X, A, p, B, C int32
	var D, E, Y, Z, F, aa, ab, h, ac, q, G, H, d, I, J, K int32
	var e, L, N, O int32
	_, _ = S, T
	if 1029 < uint32(l1+5) {
		goto g
	}
	b = l1<<4 + 20252432
b:
	if b == 0 {
		return 0
	}
	o = 0
	U = Fn2162(m, b, 20252432, o)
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
	z = Fn2162(m, c, 20252432, 0)
	a = m.M
	if z != 0 {
		A = z
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	X = Fn2162(m, c, W, 5)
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
	if F != 20252448 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = Fn531(m, aa, c)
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
	Fn2144(m, c)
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
	Fn2144(m, b)
	a = m.M
e:
	return L
g:
	if 2147483646 < uint32(l1+1073741823) {
		goto o
	}
	P = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	if j == P {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))) = R + -1
	Fn2197(m, j)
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
	f = Fn2372(m, 20)
	a = m.M
	if f != 0 {
		goto r
	}
	T = Fn4137(m)
	a = m.M
	b = 0
	goto b
p:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		S = Fn4137(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < r {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = r + 1
s:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	k = g
	goto q
r:
	u = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = v + 1
t:
	Fn2197(m, f)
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
	x = Fn531(m, V, b)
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
	Fn2144(m, c)
	a = m.M
f:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, Z, 16929394)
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
	h = Fn532(m, c, F)
	a = m.M
	if h == 0 {
		d = 0
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = Fn531(m, ac, h)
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
	Fn2144(m, h)
	a = m.M
	d = q
	goto c
}
func Fn2413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, k, s, t, u, v, w, x, y, z, f, g, h, i, A int32
	var d, B, c, C, e, l, n, o, p, b, q, D int32
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20189268 {
		goto c
	}
	if j != 20150792 {
		goto d
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	k = Fn2162(m, r, 20252432, 4)
	a = m.M
	switch k + 1 {
	case 0:
		b = k
		goto a
	default:
	case 2:
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = Fn2162(m, l1, w, 1)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = Fn2162(m, y, l1, 0)
	a = m.M
	f = x
	g = z
f:
	h = -1
	if f == h {
		b = h
		goto a
	}
	if g == -1 {
		b = h
		goto a
	}
	i = 0
	if f == i {
		b = i
		goto a
	}
	if g == 0 {
		b = i
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = Fn529(m, l1, A)
	a = m.M
	if d != 0 {
		goto g
	}
	q = -1
h:
	return q
d:
	D = Fn575(m, l0, l1, 3)
	a = m.M
	return D
a:
	q = b
	goto h
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = Fn2162(m, s, l1, 1)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	v = Fn2162(m, l1, u, 0)
	a = m.M
	f = t
	g = v
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = Fn536(m, d, B)
	a = m.M
	if c != 0 {
		goto i
	}
	e = -1
j:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	if c == 0 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		b = e
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		b = e
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = e
	goto a
i:
	C = Fn2162(m, c, 20252432, 2)
	a = m.M
	e = C
	goto j
}
func Fn2418(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = 17039009
	j = m.G0
	b = j - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn4648(m, h, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
			if d != 1 {
				n = Fn4650(m, b+8, b+4, 0, d)
				a = m.M
				e = n
			} else {
				l = Fn4649(m, b+8, b+4)
				a = m.M
				e = l
			}
		} else {
			e = 20198636
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn2428(m *base.Module, l0 int32) int32 {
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
func Fn2467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, g, h, r, s, t, i, u, J, v, j, k, K, L, w int32
	var e, N, O, P, Q, c, R, x, y, d, S, z, T, A, l, B int32
	var C, D, E, n, F, o, G, U, p, H, I, b int32
	_, _, _ = K, P, T
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20213584 {
		goto e
	}
	q = 20213584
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
		*(*int32)(unsafe.Add(a, uint32(e))) = 16960608
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 3086
		N = *(*int32)(unsafe.Add(a, _consts[0]))
		O = *(*int32)(unsafe.Add(a, _consts[15]))
		P = Fn4108(m, N, O, 16879944, e)
		a = m.M
		m.G0 = e + w
		return -1
	}
e:
	Q = m.G0
	c = Q - 16
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if R != 20225472 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if x != -1 {
		C = x
		goto d
	}
i:
	y = Fn2165(m, l1)
	a = m.M
	if y != -1 {
		C = y
		goto d
	}
	d = Fn4125(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if S == z {
		goto j
	}
	Fn4105(m, d)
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
	E = Fn2442(m, l0, l1, C, c+12)
	a = m.M
	if D <= E {
		goto n
	}
	b = -1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	T = Fn4103(m, z, 17037031, c)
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
	Fn2144(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(n))) = 20214372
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
	Fn2144(m, o)
	a = m.M
	b = p
	goto a
}
func Fn2475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, e, f, l, n, o, g, p, u, q, h, i, v, w, r int32
	var b, x, y, z, j, A, s, B, C, D, t, E, F, G, c int32
	_, _ = v, z
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20213584 {
		goto e
	}
	k = 20213584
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
		*(*int32)(unsafe.Add(a, uint32(b))) = 16960608
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3172
		x = *(*int32)(unsafe.Add(a, _consts[0]))
		y = *(*int32)(unsafe.Add(a, _consts[15]))
		z = Fn4108(m, x, y, 16879944, b)
		a = m.M
		m.G0 = b + r
		return -1
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20213584 {
		goto b
	}
	if j == 20214160 {
		goto b
	}
	A = Fn2627(m, j, 20213584)
	a = m.M
	if A != 0 {
		goto b
	}
	s = l1 + 4
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	C = Fn2627(m, B, 20214160)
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
	if t != 20190240 {
		goto n
	}
	E = Fn2477(m, l0, l1)
	a = m.M
	c = E
	goto a
j:
	D = Fn2476(m, l0, l1)
	a = m.M
	c = D
	goto a
n:
	if t == 20193232 {
		F = Fn2477(m, l0, l1)
		a = m.M
		c = F
		goto a
	}
	G = Fn2478(m, l0, l1)
	a = m.M
	c = G
	goto a
}
func Fn2479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, l, n, u, v, w, b, x, f, g, y, z, d, A, o, h int32
	var p, q, c, B, r, s, j, k, t, e int32
	_, _ = A, B
	i = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l == i {
		b = i
		goto b
	}
	n = 12
	u = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	v = *(*int32)(unsafe.Add(a, uint32(l+n)))
	if u != v {
		b = i
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = w
b:
	if 1029 < uint32(b+5) {
		goto c
	}
	e = b<<4 + 20252432
a:
	return e
c:
	if 2147483646 < uint32(b+1073741823) {
		goto d
	}
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == x {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = z + -1
	Fn2197(m, g)
	a = m.M
	h = g
f:
	p = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ p - p
	q = 8
	*(*int32)(unsafe.Add(a, uint32(h+q))) = int32(uint32(b)>>30)&2 | q
	e = h
	goto a
d:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto g
	}
	B = Fn4137(m)
	a = m.M
	e = 0
	goto a
e:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		A = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = o + 1
h:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto f
g:
	r = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < s {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = s + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	j = c + 12
	k = b ^ r - r
j:
	*(*int32)(unsafe.Add(a, uint32(j))) = k & 1073741823
	t = int32(uint32(k) >> 30)
	if t != 0 {
		j = j + 4
		k = t
		goto j
	}
	e = c
	goto a
}
func Fn2507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var c, a, d, g, h, e, b int32
	c = 20198636
	if l2 < 1 {
		b = c
		goto a
	}
	a = l1
	d = l2
b:
	g = *(*int32)(unsafe.Add(f, uint32(a)))
	h = Fn2490(m, l0, g)
	f = m.M
	if h != 0 {
		goto c
	}
	e = d + -1
	if e == 0 {
		b = c
		goto a
	}
	a = a + 4
	d = e
	goto b
a:
	return b
c:
	b = 0
	goto a
}
func Fn2513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, k, r, s, b, t, f, g, u, v, d, w, l, h, n, c int32
	var x, o, i, j, p, e int32
	_, _ = w, x
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(q+16)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if r == l0+32 {
		b = k
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b = k + s<<3 + 8
b:
	if 1024 < uint32(b) {
		goto c
	}
	e = b<<4 + 20252432
a:
	return e
c:
	if 1073741823 < uint32(b) {
		goto d
	}
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == t {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = v + -1
	Fn2197(m, g)
	a = m.M
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	n = 8
	*(*int32)(unsafe.Add(a, uint32(h+n))) = n
	e = h
	goto a
d:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto g
	}
	x = Fn4137(m)
	a = m.M
	e = 0
	goto a
e:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		w = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = l + 1
h:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = o + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 16
	i = b
	j = c + 12
j:
	*(*int32)(unsafe.Add(a, uint32(j))) = i & 1073741823
	p = int32(uint32(i) >> 30)
	if p != 0 {
		i = p
		j = j + 4
		goto j
	}
	e = c
	goto a
}
func Fn2515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, h, b, e, l, i, n, o, p, j, q, r, s, c, k int32
	var f int32
	g = 20198636
	if l2 < 1 {
		f = g
		goto b
	}
	d = l1
	h = l2
d:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if e == 20213584 {
		goto c
	}
	if e == 20214160 {
		goto c
	}
	l = Fn2627(m, e, 20213584)
	a = m.M
	if l != 0 {
		goto c
	}
	i = b + 4
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	o = Fn2627(m, n, 20214160)
	a = m.M
	if o == 0 {
		goto e
	}
c:
	if l0 != b {
		goto f
	}
	c = 0
a:
	if c != 0 {
		goto g
	}
	k = h + -1
	if k == 0 {
		f = g
		goto b
	}
	d = d + 4
	h = k
	goto d
b:
	return f
g:
	f = 0
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 20190240 {
		goto h
	}
	q = Fn2477(m, l0, b)
	a = m.M
	c = q
	goto a
f:
	p = Fn2476(m, l0, b)
	a = m.M
	c = p
	goto a
h:
	if j == 20193232 {
		r = Fn2477(m, l0, b)
		a = m.M
		c = r
		goto a
	}
	s = Fn2478(m, l0, b)
	a = m.M
	c = s
	goto a
}
func Fn2517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, i, c, j, x, k, e, f, b, g, y, l, n, o, p, q int32
	var r, h, s, z, t, A, d, u, v int32
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if w != 20214160 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		v = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	return l0
b:
	return v
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20213584 {
		e = c
		goto c
	}
	if c == 20214160 {
		e = c
		goto c
	}
	j = 20213584
	x = Fn2627(m, c, j)
	a = m.M
	if x != 0 {
		goto e
	}
	k = 20214160
f:
	e = k
c:
	f = 0
	b = Fn2624(m, e, f)
	a = m.M
	if b == f {
		d = f
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = g
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	y = Fn2476(m, b, l0)
	a = m.M
	if -1 < y {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		d = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		d = g
		goto a
	}
	Fn2144(m, b)
	a = m.M
	u = 0
h:
	v = u
	goto b
e:
	k = j
	goto f
a:
	u = d
	goto h
g:
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	s = b + -4
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r | z&3
	t = o + 3824
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	d = b
	goto a
}
func Fn2522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d != 0 {
		goto b
	}
	c = 20214836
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
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, g, 16805489)
	a = m.M
	b = f
a:
	return b
}
func Fn2531(m *base.Module, l0 int32) int32 {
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
	Fn2994(m, e)
	a = m.M
	j = Fn3065(m, e, 17037539, b)
	a = m.M
	if -1 < j {
		k = Fn3011(m, c+12)
		a = m.M
		f = k
	} else {
		Fn2998(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn2538(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = 17037635
	j = m.G0
	b = j - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn4648(m, h, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
			if d != 1 {
				n = Fn4650(m, b+8, b+4, 0, d)
				a = m.M
				e = n
			} else {
				l = Fn4649(m, b+8, b+4)
				a = m.M
				e = l
			}
		} else {
			e = 20198636
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn2548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, o, e, b, f, g, p, c, h, q, i, r, s, d int32
	var j, t int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if k&2 == 0 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	e = o + -1
	b = n + e*28
	f = b + 91548
	if 10 < uint32(e) {
		goto c
	}
	g = b + 97240
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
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
	r = Fn4809(m)
	a = m.M
	Fn2680(m, l0, l1, 1, base.B2i32(l0 == r))
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[71]))
	if l0 != s {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = d
	j = l1 + 120
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn2365(m, t)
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
func Fn2553(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, j, f, g, k, l, n, h, o, p, i, q, r int32
	var s, t, u int32
	_ = s
	d = l0 + -8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		e = -4
		c = l0 + e
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		f = j & e
		*(*int32)(unsafe.Add(a, uint32(f))) = b
		g = b + 4
		k = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = k&3 | f
		l = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = l
		n = *(*int32)(unsafe.Add(a, _consts[9]))
		h = n + 3824
		o = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = o + -1
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = p & 1
	}
	i = l0 + 4
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(q+96)))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t+160)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn2554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2558(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, j, f, g, k, l, n, h, o, p, i, q, r int32
	var s, t, u int32
	_ = s
	d = l0 + -8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		e = -4
		c = l0 + e
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		f = j & e
		*(*int32)(unsafe.Add(a, uint32(f))) = b
		g = b + 4
		k = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = k&3 | f
		l = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = l
		n = *(*int32)(unsafe.Add(a, _consts[9]))
		h = n + 3824
		o = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = o + -1
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = p & 1
	}
	i = l0 + 4
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(q+96)))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t+160)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn2559(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, d, e, f, k, c, g, l, n, h int32
	var o int64
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(j+12)))
	e = Fn12692(m, d, 46)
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
	Fn2994(m, g)
	a = m.M
	l = Fn3065(m, g, 17037260, b)
	a = m.M
	if -1 < l {
		n = Fn3011(m, c+12)
		a = m.M
		h = n
	} else {
		Fn2998(m, c+12)
		a = m.M
		h = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return h
}
func Fn2560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2573(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	if d == w {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = y + -1
	Fn2197(m, d)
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
	p = *(*int32)(unsafe.Add(a, _consts[9]))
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
	j = Fn4222(m, 20216096, 2)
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
	Fn2144(m, l0)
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
	Fn2144(m, l1)
	a = m.M
	e = f
	goto a
}
func Fn2599(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn2162(m, h, l1, 2)
	b = m.M
	if e == 0 {
		a = a + 4
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn2607(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, b, a, c, d, h, e int32
	g = *(*int32)(unsafe.Add(f, uint32(l1+180)))
	b = g + -1
	a = l0 + b*28
	c = a + 91548
	if 10 < uint32(b) {
		d = c
	} else {
		d = a + 97240
	}
	h = *(*int32)(unsafe.Add(f, uint32(a)+uint32(_consts[70])))
	if h == l1 {
		e = c
	} else {
		e = d
	}
	return e
}
func Fn2670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[9]))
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
	I = Fn2617(m, g, H)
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
	d = *(*int32)(unsafe.Add(a, _consts[74]))
	if 131070 < uint32(d) {
		b = c
		goto a
	}
	K = 5888
	i = d + 1
	j = *(*int32)(unsafe.Add(a, _consts[74]))
	if j == d {
		goto i
	}
	u = j
j:
	*(*int32)(unsafe.Add(a, _consts[74])) = u
	if j != d {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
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
	*(*int32)(unsafe.Add(a, uint32(l+f&4095<<2)+uint32(_consts[75]))) = l0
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
	*(*int32)(unsafe.Add(a, uint32(k+z&4095<<2)+uint32(_consts[75]))) = 0
	l = k
	f = A
	goto d
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	if e == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76]))) = e + 1
	L = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn2673(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, b, f, l, g, d, h, n, o, i, p, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if e&256 != 0 {
	} else {
		if e&l1 == l2 {
		} else {
			Fn2618(m, l0)
			a = m.M
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if c&256 != 0 {
	} else {
		if c&l1 == l2 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0+84))) = c&(l1^-1) | l2
			b = Fn2610(m, l0)
			a = m.M
			if b == 0 {
			} else {
				f = b + 8
				l = *(*int32)(unsafe.Add(a, uint32(f)))
				if l < 1 {
				} else {
					g = 0
					d = g
					h = g
					for {
						n = *(*int32)(unsafe.Add(a, uint32(b+12)))
						o = *(*int32)(unsafe.Add(a, uint32(n+d)))
						Fn2674(m, o, l1, l2)
						a = m.M
						i = h + 1
						p = *(*int32)(unsafe.Add(a, uint32(f)))
						if i < p {
							d = d + 4
							h = i
							continue
						}
						break
						break
					}
				}
				j = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < j {
				} else {
					k = j + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = k
					if k != 0 {
					} else {
						Fn2144(m, b)
						a = m.M
					}
				}
			}
		}
	}
	return
}
func Fn2675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, e, c int32
	a = Fn2676(m, l0, l1, l2)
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
func Fn2677(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, a, b, f, c int32
	e = 0
	a = Fn2676(m, l0, l1, e)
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
func Fn2719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20278472, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2722(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn2720(m, 20280216, a+12, 1)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn2724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2727(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+172)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20198636
}
func Fn2753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, f, s, t, u, v, l, c, w, g, h, x, y, d, z, n int32
	var i, o, b, A, p, j, k, q, e int32
	_, _ = z, A
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if r&2 == 0 {
		return 20255824
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	if f == 0 {
		return 20259984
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
	e = c<<4 + 20252432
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
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if h == w {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = y + -1
	Fn2197(m, h)
	a = m.M
	i = h
g:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c
	o = 8
	*(*int32)(unsafe.Add(a, uint32(i+o))) = o
	e = i
	goto a
e:
	b = Fn2372(m, 20)
	a = m.M
	if b != 0 {
		goto h
	}
	A = Fn4137(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		z = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = n + 1
i:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20189268
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = p + 1
j:
	Fn2197(m, b)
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
func Fn2778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, d, n, e, o, f, g, p, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn1653(m, l1, b+12)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		c = j
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, l, 16791302)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	if c != -1 {
		g = c
		goto b
	}
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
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
	p = Fn2779(m, l0, g)
	a = m.M
	h = p
d:
	return h
}
func Fn2784(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = b<<4 + 20252432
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
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == w {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = y + -1
	Fn2197(m, g)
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
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	A = Fn4137(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		z = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = o + 1
i:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	r = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = s + 1
j:
	Fn2197(m, c)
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
func Fn2797(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn2720(m, 20281632, a+12, 1)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn2802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, b, i, d, j, e, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[77])))
	c = Fn2637(m, l0, h, l1, 0)
	a = m.M
	if c != 0 {
		g = c
	} else {
		b = 0
		i = *(*int32)(unsafe.Add(a, _consts[0]))
		d = *(*int32)(unsafe.Add(a, uint32(i+88)))
		if d == b {
			e = b
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(d+4)))
			e = j
		}
		if e != 0 {
			f = b
		} else {
			f = 20199428
		}
		g = f
	}
	return g
}
func Fn2838(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn2720(m, 20280092, a+12, 1)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn2839(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn2720(m, 20280476, a+12, 1)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn2840(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn2720(m, 20276632, a+12, 1)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn2843(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn2720(m, 20279184, a+12, 1)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn2849(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn2720(m, 20279156, a+12, 1)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn2850(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn2720(m, 20278220, a+12, 1)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn2851(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20278752, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2852(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20279352, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2853(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20278980, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2854(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20278916, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20279244, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2856(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20278852, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2857(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20279276, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2858(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20278784, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20279452, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2860(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20279216, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2863(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20278816, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2864(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20279416, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2865(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn2720(m, 20279012, a+12, 1)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn2867(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20278884, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2870(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	e = Fn2720(m, 20278548, a+8, 2)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn2884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d != 0 {
		goto b
	}
	c = 20221412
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
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, g, 16805456)
	a = m.M
	b = f
a:
	return b
}
func Fn2907(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20309452
}
func Fn2919(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn2574(m, l0, l1)
	a = m.M
	if b != 0 {
		g = Fn3329(m, b)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
		return g
	}
	return 0
}
func Fn2925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, d, b, e, i, j, g, h, k, l, n, o, p, c int32
	f = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	b = Fn4395(m, 16903456)
	a = m.M
	if b == f {
		c = f
		goto a
	}
	e = Fn2166(m, b, 16788795)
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
	Fn2144(m, b)
	a = m.M
	c = p
	goto a
d:
	h = Fn859(m, e, d+8, 2, 0)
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
	Fn2144(m, e)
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
func Fn2928(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, a, b, c, d, e int32
	g = *(*int32)(unsafe.Add(f, uint32(l0+32)))
	if g != 0 {
		e = 20150616
	} else {
		a = 20150632
		b = *(*int32)(unsafe.Add(f, uint32(l0+28)))
		if b != 0 {
			c = 20150616
		} else {
			c = a
		}
		if b == 20221412 {
			d = a
		} else {
			d = c
		}
		e = d
	}
	return e
}
func Fn2943(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, a, b, c, d, e int32
	g = *(*int32)(unsafe.Add(f, uint32(l0+20)))
	if g != 0 {
		e = 20150616
	} else {
		a = 20150632
		b = *(*int32)(unsafe.Add(f, uint32(l0+16)))
		if b != 0 {
			c = 20150616
		} else {
			c = a
		}
		if b == 20221412 {
			d = a
		} else {
			d = c
		}
		e = d
	}
	return e
}
func Fn2951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, d, b, e, i, j, g, h, k, l, n, o, p, c int32
	f = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	b = Fn4395(m, 16903456)
	a = m.M
	if b == f {
		c = f
		goto a
	}
	e = Fn2166(m, b, 16788863)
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
	Fn2144(m, b)
	a = m.M
	c = p
	goto a
d:
	h = Fn859(m, e, d+8, 2, 0)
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
	Fn2144(m, e)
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
func Fn2953(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, a, b, c, d, e int32
	g = *(*int32)(unsafe.Add(f, uint32(l0+20)))
	if g != 0 {
		e = 20150616
	} else {
		a = 20150632
		b = *(*int32)(unsafe.Add(f, uint32(l0+16)))
		if b != 0 {
			c = 20150616
		} else {
			c = a
		}
		if b == 20221412 {
			d = a
		} else {
			d = c
		}
		e = d
	}
	return e
}
func Fn2962(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn2964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, f, g, e, h, i, j, b int32
	c = 20199428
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
			j = Fn2159(m, h, i, l2)
			a = m.M
			b = j
		}
	}
	return b
}
func Fn2971(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn2972(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, b, d, i, j, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = b + 12
	Fn2994(m, d)
	a = m.M
	i = Fn3065(m, d, 16998924, c)
	a = m.M
	if -1 < i {
		j = Fn3011(m, b+12)
		a = m.M
		e = j
	} else {
		Fn2998(m, b+12)
		a = m.M
		e = 0
	}
	m.G0 = b + 48
	m.G0 = c + 16
	return e
}
func Fn3010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = Fn2996(m, l0, c, 127)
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
	l = Fn3086(m, l1, C, Q+R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + S
	if l != c {
		goto o
	}
	n = 0
	goto c
d:
	T = Fn3109(m, l0, l1, D, C, 1, B, B)
	a = m.M
	n = T
	goto c
o:
	D = l1 + l
	goto d
}
func Fn3012(m *base.Module, l0 int32) int32 {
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
	Fn2144(m, b)
	a = m.M
a:
	n = Fn3036(m)
	a = m.M
	c = n
b:
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	if r != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79]))) = l0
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
	q = Fn3040(m, l)
	a = m.M
	c = q
	goto b
f:
	i = Fn3041(m, b, e)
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
	Fn2144(m, b)
	a = m.M
c:
	c = 0
	goto b
e:
	Fn2365(m, l0)
	a = m.M
	return c
}
func Fn3015(m *base.Module, l0 int32) int32 {
	if 30 < uint32(l0) {
		goto b
	}
	if int32(1)<<(uint(l0)%32)&1879063552 != 0 {
		goto a
	}
b:
	if uint32(l0+-8232) < 2 {
		goto a
	}
	if l0 != 133 {
		return 0
	}
a:
	return 1
}
func Fn3017(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[80]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[81]))))
		b = d
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[82]))))
	return e & 1
}
func Fn3035(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[80]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[81]))))
		b = d
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[83]))))
	return e & 1
}
func Fn3052(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, d, x, e, y, k, f, z, g, b, l, n, o, p, h, q int32
	var r, s, i, t, u, A, c, j, B, C, v, D int32
	if l0&3 == 0 {
		b = l0
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w != 0 {
		goto c
	}
	j = l0 - l0
d:
	if !(-1 < j) {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, C, 16900328)
		a = m.M
		return B
	}
	v = 0
	D = Fn3050(m, l0, j, 1, v, v)
	a = m.M
	return D
b:
	j = c - l0
	goto d
a:
	l = b + -5
	n = b + -4
e:
	o = 4
	p = l + o
	h = n + o
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = h
		goto e
	}
	s = p
	i = h
f:
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A != 0 {
		s = u
		i = i + t
		goto f
	}
	c = u
	goto b
c:
	d = l0 + 1
	if d&3 == 0 {
		b = d
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if x == 0 {
		c = d
		goto b
	}
	e = l0 + 2
	if e&3 == 0 {
		b = e
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if y == 0 {
		c = e
		goto b
	}
	k = 3
	f = l0 + k
	if f&k == 0 {
		b = f
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if z == 0 {
		c = f
		goto b
	}
	g = l0 + 4
	if g&3 != 0 {
		c = g
		goto b
	}
	b = g
	goto a
}
func Fn3071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	c = l0 + 20
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	d = Fn3065(m, l0, l1, l2)
	a = m.M
	if -1 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = f
	}
	m.G0 = b + 16
	return d
}
func Fn3177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	Fn3176(m, l0, l1)
	a = m.M
	if l1 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = c
			if c != 0 {
			} else {
				Fn2144(m, l1)
				a = m.M
			}
		}
	}
	return
}
func Fn3226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3229(m, l2, l3, Y)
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
func Fn3231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3234(m, l2, l3, ad)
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
func Fn3236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3239(m, l2, l3, ad)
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
func Fn3314(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	Fn2375(m, l0)
	a = m.M
	return
}
func Fn3316(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	Fn2375(m, l0)
	a = m.M
	return
}
func Fn3333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, d, b, e, k, f, l, g, n, c, o, p, h, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&16 == 0 {
		goto b
	}
	d = 16966638
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if e&64 == b {
		c = b
		goto a
	}
	k = Fn12685(m, d)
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
	n = Fn12675(m, g, d, f)
	a = m.M
	c = base.B2i32(n == 0)
a:
	if c != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		p = Fn2167(m, o, l1)
		a = m.M
		return p
	}
b:
	h = 0
	q = Fn2161(m, l0, l1, h, h)
	a = m.M
	return q
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	g = l
	goto d
}
func Fn3338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	e = *(*int32)(unsafe.Add(b, _consts[3]))
	f = Fn4103(m, e, 16981493, a)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn3342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, c, b, f int32
	d = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn1218(m, g)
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
func Fn3413(m *base.Module, l0 int32) int32 {
	var e, a, i, j, k, l, f, b, n, o, p, q, g, c, r, s int32
	var t, u, h, d int32
	e = -1
	a = 20233072
	i = Fn2608(m, a)
	if i != 0 {
		goto a
	}
	j = Fn2678(m, a)
	if 0 <= j {
		goto a
	}
	f = -1
e:
	if f < 0 {
		d = e
		goto b
	}
	b = 20233416
	n = Fn2608(m, b)
	if n != 0 {
		goto c
	}
	o = Fn2678(m, b)
	if 0 <= o {
		goto c
	}
	g = -1
f:
	if g < 0 {
		d = e
		goto b
	}
	c = 20233756
	r = Fn2608(m, c)
	if r != 0 {
		goto d
	}
	s = Fn2678(m, c)
	if 0 <= s {
		goto d
	}
	h = -1
g:
	d = h >> 31
b:
	return d
a:
	k = Fn2619(m, a)
	l = Fn4654(m, l0, k, a)
	f = l
	goto e
c:
	p = Fn2619(m, b)
	q = Fn4654(m, l0, p, b)
	g = q
	goto f
d:
	t = Fn2619(m, c)
	u = Fn4654(m, l0, t, c)
	h = u
	goto g
}
func Fn3437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, d, i int32
	var e, j int64
	_ = i
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	if b != 0 {
		e = Fn5114(m)
		a = m.M
		j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
		if e != j {
			c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))))
			if c != 0 {
				d = c
			} else {
				d = 1
			}
			*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = uint8(d)
			if c == 0 {
			} else {
				i = Fn4595(m, b+5576, -1, 1)
				a = m.M
			}
			*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = e
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = h + 1
		}
		return 20198636
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn4116(m, g, 16865825)
	a = m.M
	return f
}
func Fn3455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, c, h, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, d int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, t, 16887236)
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
	w = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, g, d, h, i, j, v, w, b, k, e, f, l, n, o int32
	var p, q, x, y, r, c, s int32
	if l1 == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, u, 16918208)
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
	x = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	u = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	u = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	u = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
	u = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, g, h, c, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, d int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, t, 16891746)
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
	w = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, t, 16915657)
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
	w = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, b, k, e, f, l, n, o int32
	var p, q, w, x, r, c int32
	if l1 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, t, 16916147)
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
	w = Fn4137(m)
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
	b = Fn2362(m, 8208)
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
func Fn3544(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, e, c, h, l, b, n, d, o, p, q, r, s, i, t, j int32
	var u, v, k, w, f int32
	_, _ = s, w
	g = 0
	e = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	r = *(*int32)(unsafe.Add(a, _consts[88]))
	s = Fn4108(m, c, r, 16857192, b+16)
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
	w = Fn12657(m, k, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3547(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	c = b + 41388
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))))
	if d == 4 {
		goto a
	}
	e = Fn4604(m, c, 1588, c)
	a = m.M
	if !(0 <= e) {
		return -1
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn586(m, g, l0, f)
	a = m.M
	return h
}
func Fn3556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3557(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn3597(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto b
	}
	g = Fn2627(m, d, 20198044)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4136(m)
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
	Fn2144(m, b)
	a = m.M
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn3598(m *base.Module, l0 int32) {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto b
	}
	g = Fn2627(m, d, 20198044)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4136(m)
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
	Fn2144(m, b)
	a = m.M
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn3599(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, i, j, k, c, d, b, l, n, o, p, h, e int32
	_ = j
	f = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 20198044 {
		goto a
	}
	i = Fn2627(m, g, 20198044)
	a = m.M
	if i != 0 {
		goto a
	}
	j = Fn4136(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		e = f
		goto b
	}
	d = 0
	b = Fn2642(m, d, 20230132, d, l0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	if b == 0 {
		e = f
		goto b
	}
	l = Fn2608(m, b)
	a = m.M
	if l != 0 {
		goto c
	}
	n = Fn2678(m, b)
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
	o = Fn2619(m, b)
	a = m.M
	p = Fn4654(m, l0, o, b)
	a = m.M
	h = p
	goto e
}
func Fn3641(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, d, k, t, u, l, v, b, w, e, n, o, f, x, y, z int32
	var c, A, g, p, q, h, B, C, D, i, E, F, r int32
	var j int64
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	if k == s {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79]))) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))) = u + -1
	b = k
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 127
	w = Fn2996(m, b, 256, 127)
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
	Fn2144(m, e)
	a = m.M
a:
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	if x != 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79]))) = b
	c = 0
b:
	if c == 0 {
		r = 0
		goto d
	}
	A = Fn3642(m, c, l0, 1)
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
	Fn2144(m, g)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	if B != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78]))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79]))) = c
l:
	return 0
d:
	return r
f:
	l = Fn2362(m, 36)
	a = m.M
	if l != 0 {
		b = l
		goto g
	}
	v = Fn4137(m)
	a = m.M
	c = v
	goto b
h:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(z)
	c = b
	goto b
i:
	Fn2365(m, b)
	a = m.M
	c = 0
	goto b
j:
	D = Fn3011(m, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	if E != 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78]))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))) = c
n:
	r = D
	goto d
e:
	goto l
k:
	Fn2365(m, c)
	a = m.M
	goto e
m:
	Fn2365(m, c)
	a = m.M
	goto n
}
func Fn3653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3668(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = 17037642
	k = m.G0
	b = k - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn4648(m, h, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			l = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
			if d != 1 {
				o = Fn4650(m, b+8, b+4, 0, d)
				a = m.M
				e = o
			} else {
				n = Fn4649(m, b+8, b+4)
				a = m.M
				e = n
			}
		} else {
			e = 20198636
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn3685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, d int32
	if l2 == 2 {
		goto a
	}
	b = 2
	e = Fn4245(m, 16859438, l2, b, b)
	a = m.M
	if e == 0 {
		return 0
	}
a:
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = Fn2171(m, f, g, c)
	a = m.M
	if h < 0 {
		goto b
	}
	d = 20198636
c:
	return d
b:
	d = c
	goto c
}
func Fn3687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, d, e, o, f, b, g, p, h, i, j, q, k, r, s int32
	var t, u, v, l int32
	_ = v
	if l2 == 2 {
		goto b
	}
	c = 2
	n = Fn4245(m, 16943105, l2, c, c)
	a = m.M
	if n == 0 {
		return 0
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	o = m.G0
	f = 16
	b = o - f
	m.G0 = b
	g = Fn524(m, d, e, f)
	a = m.M
	if g != 20199428 {
		l = g
		goto c
	}
	p = 0
	h = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, _consts[91])) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, 20199428)
	a = m.M
a:
	j = 4
	q = *(*int32)(unsafe.Add(a, uint32(e+j)))
	k = 12
	r = *(*int32)(unsafe.Add(a, uint32(q+k)))
	s = *(*int32)(unsafe.Add(a, uint32(d+j)))
	t = *(*int32)(unsafe.Add(a, uint32(s+k)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 17039941
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = Fn4103(m, u, 17045799, b)
	a = m.M
	l = p
c:
	m.G0 = b + 16
	return l
}
func Fn3698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, c, d, e int32
	if l2 == 2 {
		goto a
	}
	b = 2
	f = Fn4245(m, 16935848, l2, b, b)
	a = m.M
	if f == 0 {
		return 0
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn586(m, j, h, i)
	a = m.M
	if c < 0 {
		e = g
		goto b
	}
	if c != 0 {
		goto c
	}
	d = 20150632
d:
	e = d
b:
	return e
c:
	d = 20150616
	goto d
}
func Fn3699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, c, d, e int32
	if l2 == 2 {
		goto a
	}
	b = 2
	f = Fn4245(m, 16809092, l2, b, b)
	a = m.M
	if f == 0 {
		return 0
	}
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn589(m, j, h, i)
	a = m.M
	if c < 0 {
		e = g
		goto b
	}
	if c != 0 {
		goto c
	}
	d = 20150632
d:
	e = d
b:
	return e
c:
	d = 20150616
	goto d
}
func Fn3715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c int32
	if l2 == 3 {
		goto a
	}
	b = 3
	d = Fn4245(m, 16859408, l2, b, b)
	a = m.M
	if d == 0 {
		return 0
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = Fn2171(m, e, f, g)
	a = m.M
	if h != 0 {
		goto b
	}
	c = 20198636
c:
	return c
b:
	c = 0
	goto c
}
func Fn3742(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn2364(m, u, e<<2)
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
	v = Fn4137(m)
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
	Fn2144(m, l1)
	a = m.M
	r = -1
	goto e
}
func Fn3763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(d&-2+112)))
	if b == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		c = e + 114036
	} else {
		c = b + 16
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	return base.B2i32(f == 0)
}
func Fn3767(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, b, d, e int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if -1 < l0 {
		*(*int32)(unsafe.Add(a, uint32(c+124))) = l0
		return 0
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	b = Fn3052(m, 17003500)
	a = m.M
	if b == f {
	} else {
		Fn4107(m, c, g, b)
		a = m.M
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return -1
}
func Fn3790(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, b, f, g, o, p, q, h, r, c, s, t, i, u int32
	var j, d, v, w, e int32
	if l0 != 0 {
		goto d
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	b = Fn3052(m, 16885718)
	a = m.M
	if b == k {
		goto a
	}
	Fn4107(m, n, l, b)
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
	Fn2144(m, b)
	a = m.M
a:
	return -1
d:
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	if l0 != 0 {
		goto e
	}
	h = 0
f:
	if h == 0 {
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, r, 16927798)
		a = m.M
		return -1
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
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
	Fn4147(m, 16960581, 569)
	a = m.M
	e = -1
	goto c
h:
	w = Fn1566(m, c, l0)
	a = m.M
	e = w
	goto c
}
func Fn3803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, h, s, i, t, b, j, u, e, v, w, x, f, k int32
	var l, y, c, g, n, o, d int32
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	if l1 != 0 {
		goto c
	}
	h = 0
d:
	if h == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, s, 16927824)
		a = m.M
		return -1
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93])))
	t = m.G0
	b = t - 16
	m.G0 = b
	j = Fn3052(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if j != 0 {
		goto e
	}
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = *(*int32)(unsafe.Add(a, uint32(q+64)))
	h = base.B2i32(r != 0)
	goto d
e:
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn3054(m, u, b+12)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(i+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if v&32 != 0 {
		goto f
	}
	if e == 20193232 {
		goto g
	}
	w = Fn2627(m, e, 20193232)
	a = m.M
	if w == 0 {
		goto h
	}
g:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, x, 16792923)
	a = m.M
	c = -1
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < n {
		d = c
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		d = c
		goto a
	}
	Fn2144(m, g)
	a = m.M
	d = c
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < l {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
j:
	y = Fn1792(m, i, f, l1)
	a = m.M
	c = y
	goto b
h:
	Fn4147(m, 16960634, 2799)
	a = m.M
	c = -1
	goto b
}
func Fn3806(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b+87))))
	if c&64 == 0 {
		e = 0
		f = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, f, 16935915)
		a = m.M
		return e
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, d, b, l0)
	a = m.M
	return 0
}
func Fn3814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b+87))))
	if c&64 == 0 {
		e = 0
		f = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, f, 16935915)
		a = m.M
		return e
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, d, b, l1)
	a = m.M
	return 0
}
func Fn3924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, c, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b = d + 36
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = e + -1
	if l1 != 5 {
	} else {
		c = l0 + 60
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = f + -1
	}
	return
}
func Fn3942(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f int32
	var c int64
	b = Fn4220(m, 20237760)
	a = m.M
	if b == 0 {
	} else {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b+32))) = c
		*(*int64)(unsafe.Add(a, uint32(b+24))) = c
		*(*int64)(unsafe.Add(a, uint32(b+16))) = c
		*(*int64)(unsafe.Add(a, uint32(b+8))) = c
		Fn4215(m, b)
		a = m.M
	}
	if b != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		e = d + 28
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(d+32))) = f
		*(*int32)(unsafe.Add(a, uint32(e))) = b
		return 0
	}
	return -1
}
func Fn3966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, t, f, u, c, v, w, x, y, b, g, h, i, j, k int32
	var z, l, n, o, A, B, C, D, E, F, d, p, q int32
	var r int64
	e = Fn12685(m, l0)
	a = m.M
	if -1 < e {
		goto f
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, t, 16900328)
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
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, y, 16859799)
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
	Fn2144(m, c)
	a = m.M
d:
	return d
f:
	f = 0
	u = Fn3050(m, l0, e, 1, f, f)
	a = m.M
	c = u
	goto g
h:
	b = Fn4220(m, 20233416)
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
	i = Fn2165(m, c)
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
	z = Fn4702(m, b)
	a = m.M
	l = z ^ i
	n = -2
	if uint32(l) < uint32(n) {
		goto l
	}
	o = n
m:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = o
	A = Fn4217(m, c)
	a = m.M
	if A == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if B != 20216096 {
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
	D = Fn4217(m, l1)
	a = m.M
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if E != 20216096 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+-8)))
	if F == 0 {
		goto c
	}
b:
	Fn4215(m, b)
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
	Fn2144(m, b)
	a = m.M
	d = 0
	goto a
l:
	o = l
	goto m
}
func Fn3974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, z, A, B, i, f, C, D, E, j, F, G, k, c, d, H int32
	var I, l, b, n, o, p, q, r, s, t, u, g, v, J, w, K int32
	var e, x int32
	var y int64
	h = 4
	z = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&h != 0 {
		goto d
	}
	Fn4147(m, 16960884, 96)
	a = m.M
	i = -1
e:
	if i != 0 {
		goto f
	}
	if l2 == 0 {
		goto c
	}
	if l2 == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if f == 20193232 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if C&536870912 != 0 {
		goto b
	}
	D = Fn2627(m, f, 20193232)
	a = m.M
	if D != 0 {
		goto b
	}
g:
	Fn4147(m, 16960634, 4611)
	a = m.M
	j = -1
h:
	if j == 0 {
		goto c
	}
f:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, G, 16805298)
	a = m.M
	return F
c:
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if d == k {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = I + -1
	Fn2197(m, d)
	a = m.M
	b = d
j:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = y
	*(*int64)(unsafe.Add(a, uint32(b+8))) = y
	n = Fn4292(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = n
	if n != 0 {
		goto k
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		e = o
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		e = o
		goto a
	}
	Fn2144(m, b)
	a = m.M
	x = 0
l:
	return x
d:
	B = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	i = B
	goto e
b:
	E = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	j = E
	goto h
a:
	x = e
	goto l
i:
	l = Fn4220(m, 20233072)
	a = m.M
	if l == 0 {
		e = k
		goto a
	}
	b = l
	goto j
k:
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	v = b + -4
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | J&3
	w = r + 3824
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	e = b
	goto a
}
func Fn3982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, d, o, b, p, q, r, s, t, u, v, w, x, y, h int32
	var i, j, e, f, z, A, B, k, C, D, c, l int32
	_, _, _ = v, y, B
	if l2 == 3 {
		goto c
	}
	g = 3
	n = Fn4245(m, 16964112, l2, g, g)
	a = m.M
	if n == 0 {
		return 0
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if p == 20233416 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, q, 16949973)
	a = m.M
	c = -1
a:
	m.G0 = b + 48
	if c < 0 {
		goto e
	}
	l = 20198636
f:
	return l
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 20233756 {
		s = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, s, 16950012)
		a = m.M
		c = -1
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if t != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
		u = *(*int32)(unsafe.Add(a, _consts[87]))
		v = Fn4103(m, u, 16934989, b+32)
		a = m.M
		c = -1
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != w {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn4103(m, x, 16872855, b+16)
		a = m.M
		c = -1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(h+136)))
	if i != 0 {
		f = i
		goto b
	}
	j = 0
	e = Fn3962(m)
	a = m.M
	if e == j {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+136))) = e
	f = e
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f != z {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		A = *(*int32)(unsafe.Add(a, _consts[7]))
		B = Fn4103(m, A, 16787396, b)
		a = m.M
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k == 0 {
		C = Fn3972(m, d)
		a = m.M
		c = C
		goto a
	}
	D = Fn3970(m, d, k)
	a = m.M
	c = D
	goto a
e:
	l = 0
	goto f
}
func Fn4008(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20309500
}
func Fn4011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, r, b, d, i, e, s, t, j, k, f, l, u, v, c, w int32
	var n, g, o, x, y, p, z, q, A, B int32
	_ = w
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	if h != 0 {
		if l0 != h {
			b = l0 + 20
			d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			if d != 0 {
				i = d
			} else {
				i = 1
			}
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
			if d == 0 {
			} else {
				Fn4610(m, b)
				a = m.M
			}
			e = l0 + 24
			s = *(*int32)(unsafe.Add(a, uint32(e)))
			t = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			if s == t {
			} else {
				j = l0 + 3640
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				f = l0 + 16 + k*12
				*(*int32)(unsafe.Add(a, uint32(f+28))) = 2
				*(*int32)(unsafe.Add(a, uint32(f+24))) = l2
				*(*int32)(unsafe.Add(a, uint32(f+20))) = l1
				l = 1
				u = base.I32_rem_s(k+l, int32(300))
				*(*int32)(unsafe.Add(a, uint32(j))) = u
				v = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int32)(unsafe.Add(a, uint32(e))) = v + l
			}
			c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			w = base.B2i32(c == 1)
			if c == 1 {
				n = 0
			} else {
				n = c
			}
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
			if c == 1 {
			} else {
				Fn4611(m, b)
				a = m.M
			}
			g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			o = g + 64
			x = Fn12504(m, o)
			a = m.M
			if x != 0 {
				Fn4734(m, 16955572, 16953118)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				y = *(*int32)(unsafe.Add(a, uint32(g+8)))
				if y == 0 {
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(g+4)))
					z = *(*int32)(unsafe.Add(a, uint32(p+8)))
					if z != l0 {
					} else {
						q = p + 12
						A = *(*int32)(unsafe.Add(a, uint32(q)))
						*(*int32)(unsafe.Add(a, uint32(q))) = A | 4
					}
				}
				B = Fn12508(m, o)
				a = m.M
				if B != 0 {
					Fn4734(m, 16955572, 16953150)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					return 0
				}
			}
		} else {
			r = m.T0[l1].(func(*base.Module, int32) int32)(m, l2)
			a = m.M
			Fn2361(m, l2)
			a = m.M
			return r
		}
	} else {
		Fn4734(m, 16797927, 16865884)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn4056(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if c == 0 {
		} else {
			Fn2361(m, b)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	Fn2361(m, l0)
	a = m.M
	return
}
func Fn4076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, p, e, q, r, b, s, g, h, c, i, j, k, d, f int32
	var t, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 1 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[87]))
		Fn4116(m, p, 16908315)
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
	b = Fn4773(m, r)
	a = m.M
	s = Fn4774(m, b)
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
	Fn2144(m, b)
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
	c = Fn2105(m, b)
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
	Fn2144(m, b)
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
func Fn4078(m *base.Module, l0 int32, l1 int32) int32 {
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
		c = Fn3052(m, l1)
		a = m.M
		if c != 0 {
			k = Fn1799(m, e, c, f)
			a = m.M
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < g {
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = h
				if h != 0 {
				} else {
					Fn2144(m, c)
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
func Fn4080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			j = *(*int32)(unsafe.Add(a, _consts[87]))
			Fn4116(m, j, 16954805)
			a = m.M
			e = -1
		}
		f = e
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1769
	*(*int64)(unsafe.Add(a, uint32(h))) = f
	return 0
}
func Fn4090(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))) = 0
		c = Fn4809(m)
		a = m.M
		Fn2680(m, l0, 20234412, 1, base.B2i32(l0 == c))
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = 0
		e = Fn4809(m)
		a = m.M
		Fn2680(m, l0, 20234200, 1, base.B2i32(l0 == e))
		a = m.M
	}
	return
}
func Fn4100(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e int32
	c = l0 + 88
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4105(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, b, d, e int32
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4109(m *base.Module, l0 int32) {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4115(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, h, d, i, b, e, f int32
	c = Fn12685(m, l2)
	a = m.M
	if -1 < c {
		d = 0
		i = Fn3050(m, l2, c, 1, d, d)
		a = m.M
		b = i
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, h, 16900328)
		a = m.M
		b = g
	}
	if b == 0 {
	} else {
		Fn4107(m, l0, l1, b)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4116(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, i, d, j, b, e, f int32
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn12685(m, l1)
	a = m.M
	if -1 < c {
		d = 0
		j = Fn3050(m, l1, c, 1, d, d)
		a = m.M
		b = j
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, i, 16900328)
		a = m.M
		b = h
	}
	if b == 0 {
	} else {
		Fn4107(m, g, l0, b)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4127(m *base.Module) {
	a := m.M
	var c, g, d, b, e, f int32
	c = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + 88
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, s, f, d, b, c, i, j, g, k, l, n, o, p, e, q int32
	var r int32
	h = 0
	s = m.G0
	f = s - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	d = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	c = Fn3064(m, l2, l3)
	a = m.M
	if c == h {
	} else {
		Fn4107(m, l0, l1, c)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
	}
	Fn1102(m, g, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
	}
	Fn1104(m, g, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
	} else {
		o = n + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		if o != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	p = l0 + 88
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	if e == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = r
			if r != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	m.G0 = f + 16
	return 0
}
func Fn4135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, t, f, g, d, b, c, j, k, h, l, n, o, p, q, e int32
	var r, s int32
	i = 0
	t = m.G0
	f = t - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	d = g + 88
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	c = Fn3064(m, l1, l2)
	a = m.M
	if c == i {
	} else {
		Fn4107(m, g, l0, c)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
	}
	Fn1102(m, h, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	}
	Fn1104(m, h, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		if p != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	q = g + 88
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	if e == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = s
			if s != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	m.G0 = f + 16
	return 0
}
func Fn4147(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, g, b, h, p, q, e, i, d, j, k, c, l, n int32
	f = 0
	o = m.G0
	g = 16
	b = o - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, _consts[15]))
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
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	c = Fn3064(m, 16879944, b)
	a = m.M
	if c == 0 {
	} else {
		Fn4107(m, h, p, c)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	m.G0 = e + 16
	m.G0 = b + 16
	return
}
func Fn4151(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = Fn2542(m, l1, 20536832, 20234624, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	d = 31
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(c) >> (uint(d) % 32))
	e = c >> (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e & 16917192
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e & 16843708
	return
}
func Fn4163(m *base.Module, l0 int32) {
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
					Fn2365(m, d)
					a = m.M
				}
				e = *(*int32)(unsafe.Add(a, uint32(b)))
				Fn2365(m, b)
				a = m.M
				if e != 0 {
					b = e
					continue
				}
				break
				break
			}
		}
		Fn2365(m, l0)
		a = m.M
	}
	return
}
func Fn4194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = *(*int32)(unsafe.Add(e, uint32(l0)))
	if l1 != 1778 {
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
func Fn4198(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4206(m *base.Module) int32 {
	a := m.M
	var d, b, k, l, e, n, f, o, g, c, h, i, j int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	l = *(*int32)(unsafe.Add(a, uint32(k+3732)))
	if l == d {
		j = d
	} else {
		e = b + 88
		n = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		f = 2
		o = Fn4207(m, b, f, f)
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
					Fn2144(m, c)
					a = m.M
				}
			}
		}
		j = o
	}
	return j
}
func Fn4217(m *base.Module, l0 int32) int32 {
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
func Fn4229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, e, c, a, f int32
	b = 0
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int32)(unsafe.Add(d, uint32(a)+12)) = l2
	f = Fn4230(m, l0, b, b, l1, a+12, 1)
	d = m.M
	m.G0 = a + c
	return f
}
func Fn4240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l4
	e = Fn4239(m, l0, l1, 0, l2, l3, a+12)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn4300(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	f = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+76))) = uint8(f)
	return 0
}
func Fn4310(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, i, g, D, h, E, b, e, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, F, f, x, G, y, z, H, I, A, c, B int32
	var d int32
	C = m.G0
	i = 16
	g = C - i
	m.G0 = g
	D = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	if D != 0 {
		goto f
	}
	d = 1
b:
	m.G0 = g + 16
	return d + -1
f:
	h = Fn2165(m, l1)
	a = m.M
	if h == -1 {
		d = 0
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = E
	e = 0
g:
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if j != 20235928 {
		goto h
	}
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(b+12)))
	n = k << (uint(int32(uint32(h)>>(uint(e)%32))) % 32)
	if l&n == 0 {
		c = k
		goto a
	}
	o = b + base.I32_popcnt(l&int32(int64(n)+int64(int32(-1))))<<3
	p = *(*int32)(unsafe.Add(a, uint32(o+20)))
	q = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if q == 0 {
		B = p
		goto c
	}
	r = 0
	s = Fn2162(m, l1, q, 2)
	a = m.M
	if s < r {
		c = r
		goto a
	}
	t = 1
	if s == t {
		A = p
		goto d
	}
	c = t
a:
	d = c
	goto b
c:
	b = B
	e = e + 5
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = A
	c = 2
	goto a
h:
	if j != 20235716 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(h)>>(uint(e)%32))&31<<2+8)))
	if u != 0 {
		B = u
		goto c
	}
	d = 1
	goto b
i:
	v = 1
	w = b + 8
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if F < v {
		c = v
		goto a
	}
	f = b + 20
	x = 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	y = Fn2162(m, l1, G, 2)
	a = m.M
	if 0 <= y {
		goto k
	}
	d = 0
	goto b
e:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	A = I
	goto d
k:
	if y == 1 {
		goto e
	}
	z = x + 2
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if z < H {
		f = f + 8
		x = z
		goto j
	}
	c = 1
	goto a
	goto e
}
func Fn4340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, a, f int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	e = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	c = d + (e+-1)&base.I32_rotl(l1, int32(28))<<2
a:
	a = *(*int32)(unsafe.Add(b, uint32(c)))
	if a == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(a+8)))
	if f != l1 {
		c = a
		goto a
	}
b:
	return a
}
func Fn4346(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, s, g, i, t, j, e, k, l, n, f, u, o, p, d int32
	var c, v, q int32
	var r, w, x, y int64
	_, _, _ = t, u, v
	b = l0 + 3904
	r = Fn5114(m)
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
	e = 20198636
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
g:
	x = Fn5114(m)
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
	t = Fn4595(m, b, -1, 1)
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
	Fn4734(m, 16895892, 16955804)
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
	Fn4674(m, b, 1904, b)
	a = m.M
	goto a
m:
	o = 0
	goto n
b:
	Fn4734(m, 16895877, 16953874)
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
func Fn4347(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = l0 + 3848
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		e = d + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		if e != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn4348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b = *(*int32)(unsafe.Add(a, uint32(d+3848)))
	if b != 0 {
		g = Fn510(m, b, l0, l1)
		a = m.M
		return g
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	f = Fn12625(m, e)
	a = m.M
	Fn4723(m, f, 1, 16798323, 16782772, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, d, k, l, n, e, f, o, p, b, q, g, h, c int32
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(i+8)))
	d = *(*int32)(unsafe.Add(a, uint32(j+3848)))
	if d != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = Fn12625(m, k)
	a = m.M
	Fn4723(m, l, 1, 16798323, 16782772, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l0 != 0 {
		goto e
	}
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if f == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if o == 0 {
		goto b
	}
	c = -1
a:
	return c
e:
	b = Fn3052(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	c = -1
	goto a
b:
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, e, p, 16920368)
	a = m.M
	c = -1
	goto a
f:
	q = Fn510(m, d, b, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	c = q
	goto a
}
func Fn4358(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, u, v, k, w, b, l, x, c, y, g, z, A, B, h, n int32
	var C, d, o, p, i, D, f, q, r, e, s, t int32
	j = Fn12685(m, l0)
	a = m.M
	if -1 < j {
		goto e
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, v, 16900328)
	a = m.M
	b = u
f:
	if b == 0 {
		return 0
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l+8)))
	g = *(*int32)(unsafe.Add(a, uint32(y+3848)))
	if g != 0 {
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn4115(m, l, A, 16844668)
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
	Fn2144(m, b)
	a = m.M
d:
	return e
e:
	k = 0
	w = Fn3050(m, l0, j, 1, k, k)
	a = m.M
	b = w
	goto f
g:
	B = Fn508(m, g, b, c+12)
	a = m.M
	if B < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if n == 20198044 {
		e = h
		goto a
	}
	C = Fn2627(m, n, 20198044)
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
	Fn2144(m, d)
	a = m.M
c:
	i = Fn2091(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if i == 0 {
		goto b
	}
	D = Fn510(m, g, b, i)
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
	Fn2144(m, f)
	a = m.M
b:
	e = 0
	goto a
}
func Fn4363(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, p, h, i, c, j, k, l, d, n, e, f, q, g int32
	o = 0
	b = *(*int32)(unsafe.Add(a, _consts[98]))
	if b == o {
		g = l0
		goto a
	}
	p = Fn12685(m, b)
	a = m.M
	h = Fn12676(m, b, 46, p+1)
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
	*(*int32)(unsafe.Add(a, _consts[98])) = q
	g = b
a:
	return g
}
func Fn4391(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if i == n {
		goto b
	}
	b = Fn2166(m, i, 16860389)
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
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, f, s, 16920368)
	a = m.M
	c = r
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	t = Fn2184(m, b)
	a = m.M
	if t != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	v = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = Fn4108(m, f, x, 16927714, e)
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
	Fn2144(m, b)
	a = m.M
	c = g
	goto a
e:
	z = Fn868(m, f, b, 16985065, d)
	a = m.M
	g = z
	goto f
}
func Fn4395(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, d, i, b, j, e, f int32
	c = Fn12685(m, l0)
	a = m.M
	if -1 < c {
		d = 0
		i = Fn3050(m, l0, c, 1, d, d)
		a = m.M
		b = i
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, h, 16900328)
		a = m.M
		b = g
	}
	if b != 0 {
		j = Fn4396(m, b)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
		return j
	}
	return 0
}
func Fn4406(m *base.Module) int32 {
	b := m.M
	var d, e, a, c int32
	d = 0
	e = *(*int32)(unsafe.Add(b, _consts[9]))
	a = *(*int32)(unsafe.Add(b, uint32(e+3884)))
	if a == d {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
	}
	return a
}
func Fn4407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, g, h, d, i, b, j, e, f int32
	c = Fn12685(m, l0)
	a = m.M
	if -1 < c {
		d = 0
		i = Fn3050(m, l0, c, 1, d, d)
		a = m.M
		b = i
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, h, 16900328)
		a = m.M
		b = g
	}
	if b != 0 {
		j = Fn4398(m, b, l1, b, l3, l4)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
		return j
	}
	return 0
}
func Fn4409(m *base.Module) {
	a := m.M
	var b, c, d, e, f int32
	_, _ = c, e
	b = 0
	c = 1928
	d = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn4343(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[99])) = b
	e = 1916
	f = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = b
	Fn12725(m, f)
	a = m.M
	return
}
func Fn4417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = Fn4396(m, l0)
	b = m.M
	if a != 0 {
		e = Fn2167(m, a, l1)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				Fn2144(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn4427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, l, n, g, h, f, o, i, j, e, c, p, k int32
	var q, r, s, t int64
	_, _ = o, p
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	b = d + 3904
	q = Fn5114(m)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(d+3912)))
	if q != r {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[87]))
		Fn4116(m, n, 16896325)
		a = m.M
		return l
	}
	s = Fn5114(m)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(d+3912)))
	if s != t {
		goto c
	}
	g = d + 3920
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + -1
a:
	return 20198636
c:
	Fn4734(m, 16895892, 16955804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(d+3912))) = 0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o = base.B2i32(f == 1)
	if f == 1 {
		goto e
	}
	i = f
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	if f == 1 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j&1 == 0 {
		goto b
	}
	e = j
g:
	if e&2 == 0 {
		goto h
	}
	Fn4674(m, b, 1904, b)
	a = m.M
	goto a
e:
	i = 0
	goto f
b:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto b
h:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = base.B2i32(c == e&255)
	if c == e&255 {
		goto j
	}
	k = c
k:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	if c == e&255 {
		goto a
	}
	if c&1 != 0 {
		e = c
		goto g
	}
	goto i
j:
	k = 0
	goto k
}
func Fn4436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, d, n, e, o, f, g, p, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn1653(m, l1, b+12)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		c = j
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, l, 16791302)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	if c != -1 {
		g = c
		goto b
	}
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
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
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(p+3860))) = g
	h = 20198636
d:
	return h
}
func Fn4445(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, k, b, l, e, f, c, n, g, h, i int32
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d+8)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
		b = Fn3047(m, k, -1)
		a = m.M
		l = Fn4654(m, l0, 16846789, b)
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
					Fn2144(m, b)
					a = m.M
				}
			}
		}
		if l < 0 {
			i = -1
		} else {
			c = Fn1648(m, 168627794)
			a = m.M
			n = Fn4654(m, l0, 16890025, c)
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
						Fn2144(m, c)
						a = m.M
					}
				}
			}
			i = n >> 31
		}
		return i
	}
	Fn4734(m, 16905253, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b+87))))
	if c&32 != 0 {
		e = Fn4490(m, l1, l0, 0)
		a = m.M
		return e
	}
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, d, 16949892)
	a = m.M
	return -1
}
func Fn4495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b+87))))
	if c&32 != 0 {
		e = Fn4490(m, l1, l0, 1)
		a = m.M
		return e
	}
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, d, 16949892)
	a = m.M
	return -1
}
func Fn4499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(a))) = 0
	e = Fn4500(m, l3, l0, l1, l2, l3, 2, a)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn4502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(a))) = 0
	e = Fn4500(m, l3, l0, l1, l2, l3, 3, a)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn4503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	e = Fn4500(m, l3, l0, l1, l2, l3, 4, a)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn4518(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, l, e, f, g, h, c, i, n, j, o, k int32
	d = 0
	b = Fn2624(m, 20237428, d)
	a = m.M
	if b == d {
	} else {
		l = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
		if l&64 == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn4535(m *base.Module, l0 int32) {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	Fn2375(m, l0)
	a = m.M
	return
}
func Fn4536(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		if d != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	Fn2375(m, l0)
	a = m.M
	return
}
func Fn4544(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn4548(m *base.Module) int32 {
	a := m.M
	var f, g, e, h, i, t, u, j, k, b, l, v, c, w, n, o int32
	var p, q, r, x, s, y int32
	var d int64
	f = 0
	g = 20237760
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[105]))
	t = *(*int32)(unsafe.Add(a, uint32(i+16)))
	u = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = t + u
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4221(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = l + 1
d:
	Fn2197(m, b)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if v&4 == 0 {
		goto a
	}
	Fn1893(m, b, g)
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
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
e:
	n = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn4550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, c, i, e, j, f, k, g int32
	d = l0 + 20
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	b = h + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	if b != -1 {
		goto a
	}
	c = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if e == c {
		f = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = j
b:
	if f != 0 {
		g = c
		goto c
	}
a:
	k = Fn1648(m, b)
	a = m.M
	g = k
c:
	return g
}
func Fn4557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, e, s, t, i, b, j, k, l, n, f, o, u int32
	var p, v, q, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if c != 0 {
		goto a
	}
	g = 0
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	if e == h {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = t + -1
	Fn2197(m, e)
	a = m.M
	b = e
c:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(j+3836)))
	l = k + 4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	o = b + -4
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n | u&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = g
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	p = j + 3824
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	q = b
d:
	return q
a:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
e:
	return c
f:
	q = h
	goto d
b:
	i = Fn4220(m, 20187664)
	a = m.M
	if i == 0 {
		goto f
	}
	b = i
	goto c
}
func Fn4607(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, n, o, p, d, q, e, f, g int32
	var h, r int64
	_ = n
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[108]))
	if j != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[108])) = 1
		k = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
		if k != 0 {
		} else {
			l = 1
			*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(l)
		}
		c = 20244208
		n = Fn12477(m, c)
		a = m.M
		o = Fn12478(m, c, 20130272)
		a = m.M
		if o != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[110])) = c
		}
	}
	p = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	h = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	m.G0 = b + 16
	r = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	if h != r {
		f = Fn4595(m, l0, l1, l2)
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
func Fn4632(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2144(m, l0)
	a = m.M
	goto a
b:
	Fn4147(m, 16960581, 569)
	a = m.M
	d = -1
	goto c
e:
	n = Fn1566(m, b, l0)
	a = m.M
	d = n
	goto c
}
func Fn4655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, d, j, k, e, l, n, f, o, p, q, r, b, g, h int32
	_ = q
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto c
	}
	j = Fn2627(m, d, 20198044)
	a = m.M
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, k, 16923486)
	a = m.M
	b = -1
a:
	m.G0 = c + 16
	if l2 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if h != 0 {
		goto b
	}
	Fn2144(m, l2)
	a = m.M
b:
	return b
c:
	if l2 != 0 {
		goto d
	}
	e = -1
	l = Fn4117(m)
	a = m.M
	if l != 0 {
		b = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, n, 16986391)
	a = m.M
	b = e
	goto a
d:
	f = Fn2105(m, l0)
	a = m.M
	if f == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[15]))
		p = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c))) = p
		q = Fn4103(m, o, 16964383, c)
		a = m.M
		b = -1
		goto a
	}
	r = Fn1870(m, f, l1, l2)
	a = m.M
	b = r
	goto a
}
func Fn4657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, n, o, g, p, q, r, s, c, h int32
	var i int32
	_ = r
	b = Fn1648(m, l2)
	a = m.M
	j = m.G0
	d = j - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 20198044 {
		goto c
	}
	k = Fn2627(m, e, 20198044)
	a = m.M
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, l, 16923486)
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
	Fn2144(m, b)
	a = m.M
b:
	return c
c:
	if b != 0 {
		goto d
	}
	f = -1
	n = Fn4117(m)
	a = m.M
	if n != 0 {
		c = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, o, 16986391)
	a = m.M
	c = f
	goto a
d:
	g = Fn2105(m, l0)
	a = m.M
	if g == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[15]))
		q = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = q
		r = Fn4103(m, p, 16964383, d)
		a = m.M
		c = -1
		goto a
	}
	s = Fn1870(m, g, l1, b)
	a = m.M
	c = s
	goto a
}
func Fn4658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, f, o, b, p, d, g, q, r, h, s, t, i, u int32
	var v, w, x, c, j, k int32
	_ = w
	e = Fn12685(m, l2)
	a = m.M
	if -1 < e {
		goto d
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, n, 16900328)
	a = m.M
	b = l
e:
	p = m.G0
	d = p - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 20198044 {
		goto c
	}
	q = Fn2627(m, g, 20198044)
	a = m.M
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, r, 16923486)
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
	Fn2144(m, b)
	a = m.M
b:
	return c
d:
	f = 0
	o = Fn3050(m, l2, e, 1, f, f)
	a = m.M
	b = o
	goto e
c:
	if b != 0 {
		goto f
	}
	h = -1
	s = Fn4117(m)
	a = m.M
	if s != 0 {
		c = h
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, t, 16986391)
	a = m.M
	c = h
	goto a
f:
	i = Fn2105(m, l0)
	a = m.M
	if i == 0 {
		u = *(*int32)(unsafe.Add(a, _consts[15]))
		v = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		w = Fn4103(m, u, 16964383, d)
		a = m.M
		c = -1
		goto a
	}
	x = Fn1870(m, i, l1, b)
	a = m.M
	c = x
	goto a
}
func Fn4669(m *base.Module, l0 int32) {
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
func Fn4688(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	var c int64
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	c = -1
	*(*int64)(unsafe.Add(a, uint32(l0+28))) = c
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = c
	return
}
func Fn4699(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2144(m, l1)
	a = m.M
a:
	return c
b:
	Fn4147(m, 16960581, 569)
	a = m.M
	c = -1
	goto c
e:
	n = Fn1566(m, b, l1)
	a = m.M
	c = n
	goto c
}
func Fn4709(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, b, k, l, n, o, p, q, r int32
	var c, s, t, d int64
	e = 0
	f = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if f == e {
		g = 0
		h = 1
		*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(h)
		i = 20243040
		j = m.G0
		b = j - 16
		m.G0 = b
		k = *(*int32)(unsafe.Add(a, _consts[112]))
		l = *(*int32)(unsafe.Add(a, _consts[113]))
		n = *(*int32)(unsafe.Add(a, _consts[114]))
		o = *(*int32)(unsafe.Add(a, _consts[115]))
		p = *(*int32)(unsafe.Add(a, _consts[116]))
		if p == g {
		} else {
			base.MemoryCopy(m, i, int32(17302736), int32(182168))
			*(*int64)(unsafe.Add(a, _consts[117])) = 8750607829840520312
		}
		Fn4887(m, b, 20252344)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(b)))
		if q == 0 {
			*(*int32)(unsafe.Add(a, _consts[113])) = l
			*(*int32)(unsafe.Add(a, _consts[114])) = n
			*(*int32)(unsafe.Add(a, _consts[115])) = o
			Fn4688(m, 20248856)
			a = m.M
			r = Fn5115(m)
			a = m.M
			*(*int32)(unsafe.Add(a, _consts[112])) = k
			*(*int32)(unsafe.Add(a, _consts[118])) = r
			*(*int32)(unsafe.Add(a, _consts[116])) = 1
			d = 0
			*(*int64)(unsafe.Add(a, uint32(l0))) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
		} else {
			s = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
			t = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(l0))) = t
		}
		m.G0 = b + 16
		return
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	return
}
func Fn4714(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, o, b, p, q, r, c, C, d, e, s, f, t, u, v, g int32
	var D, h, i, w, j, x, y, z, k, E, l, n, A int32
	B = 1
	o = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b == 0 {
		d = o
		e = b
		goto a
	}
	if b != o&255 {
		d = o
		e = b
		goto a
	}
	p = l0 + 1
	q = 16999573
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if c == 0 {
		d = r
		e = c
		goto a
	}
	C = 1
	if c == r&255 {
		p = p + C
		q = q + C
		goto e
	}
	d = r
	e = c
a:
	if e-d&255 == 0 {
		A = B
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f == 0 {
		h = s
		i = f
		goto b
	}
	if f != s&255 {
		h = s
		i = f
		goto b
	}
	t = l0 + 1
	u = 16999437
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if g == 0 {
		h = v
		i = g
		goto b
	}
	D = 1
	if g == v&255 {
		t = t + D
		u = u + D
		goto f
	}
	h = v
	i = g
b:
	if i-h&255 == 0 {
		A = B
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j == 0 {
		l = w
		n = j
		goto c
	}
	if j != w&255 {
		l = w
		n = j
		goto c
	}
	x = l0 + 1
	y = 16999575
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if k == 0 {
		l = z
		n = k
		goto c
	}
	E = 1
	if k == z&255 {
		x = x + E
		y = y + E
		goto g
	}
	l = z
	n = k
c:
	A = base.B2i32(n-l&255 == 0)
d:
	return A
}
func Fn4739(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, c int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[0]))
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
	h = Fn4724(m)
	a = m.M
	if h < 0 {
		c = 120
	} else {
		c = l0
	}
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4775(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, w, c, d, x, y, j, b, k, l, n, o, p, g, q, z int32
	var r, A, e, s, B, t, f, u, v, C, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[122])))
	if i != 0 {
		h = i
		goto b
	}
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if d == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = y + -1
	Fn2197(m, d)
	a = m.M
	b = d
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, uint32(l+3836)))
	o = n + 4
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	q = b + -4
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p | z&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k
	r = l + 3824
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	e = b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[122]))) = e
	if e != 0 {
		h = e
		goto b
	}
	s = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	t = B + 88
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	if f == s {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[122])))
	h = C
b:
	return h
c:
	j = Fn4220(m, 20190240)
	a = m.M
	if j != 0 {
		b = j
		goto d
	}
	Fn1777(m, 20193444)
	a = m.M
	e = 0
	goto e
}
func Fn4796(m *base.Module) int32 {
	a := m.M
	var j, c, k, l, z, d, e, A, B, n, b, o, p, q, r, s int32
	var i, t, C, u, D, f, v, w, g, x, y, E, h int32
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if e == z {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = B + -1
	Fn2197(m, e)
	a = m.M
	b = e
d:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	i = b + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	t = b + -4
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | C&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = o
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20193444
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
	Fn2144(m, g)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(c+96)))
	h = E
a:
	return h
c:
	n = Fn4220(m, 20190240)
	a = m.M
	if n != 0 {
		b = n
		goto d
	}
	Fn1777(m, 20193444)
	a = m.M
	f = 0
	goto e
}
func Fn4807(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, i, d, j, k, e, b, l, n, o int32
	_ = j
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[108]))
	if g != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[108])) = 1
		h = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
		if h != 0 {
		} else {
			i = 1
			*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(i)
		}
		d = 20244208
		j = Fn12477(m, d)
		a = m.M
		k = Fn12478(m, d, 20130272)
		a = m.M
		if k != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[110])) = d
		}
	}
	e = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.G0 = c + 16
	b = l0 + 16
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l | 2
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = e
	n = *(*int32)(unsafe.Add(a, _consts[123]))
	if n != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[123])) = l0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o | 8
	}
	return
}
func Fn4830(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c, e, f int32
a:
	d = -1
	a = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[124])))
	if a == d {
		f = d
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[124])))
	if c == a {
		goto c
	}
	e = c
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[124]))) = e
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
func Fn4856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, h, c, r, s, t, u, j, v, w, x, y, z, A, b, i int32
	var B, C, e, d, f, k, D, E, F, g, l, n, o, p int32
	q = 0
	h = Fn12685(m, l1)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	if r == q {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	u = Fn3050(m, l1, h, s, t, 0)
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
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, C, 16791655)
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
	Fn2144(m, b)
	a = m.M
d:
	return n
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	if j != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
		w = Fn3079(m, l1, h, j, v)
		a = m.M
		b = w
		goto b
	}
	x = Fn4789(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(x+76)))
	z = Fn3094(m, y)
	a = m.M
	A = Fn3105(m, l1, h, z, 0)
	a = m.M
	b = A
	goto b
c:
	e = 0
	d = Fn4696(m)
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
	D = Fn3960(m, f, b, l3, l4, d, base.B2i32(k&33792 == 1024), i)
	a = m.M
	if D <= -1 {
		g = e
		goto a
	}
	E = Fn3535(m, f)
	a = m.M
	g = E
a:
	Fn4697(m, d)
	a = m.M
	l = g
h:
	n = l
	goto g
e:
	F = Fn3956(m, f, b, l3, l4, d, i)
	a = m.M
	g = F
	goto a
}
func Fn4859(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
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
func Fn4863(m *base.Module, l0 int32) int64 {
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
	Fn4147(m, 16960771, 1591)
	a = m.M
	d = -1
c:
	m.G0 = c + 16
	if d != -1 {
		goto a
	}
	n = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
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
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if r == q {
		s = q
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = D
g:
	E = Fn4118(m, s, B)
	a = m.M
	if E == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, F, 16803474)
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
	g = Fn507(m, l0)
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
	Fn2144(m, b)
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
	y = Fn1664(m, b, c+i, i, e, e, e)
	a = m.M
	j = int32(uint32(y) >> 31)
	goto i
j:
	t = -1
	goto k
}
func Fn4878(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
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
func Fn4880(m *base.Module, l0 int64, l1 int32, l2 int32) {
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
func Fn4881(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var B, c int32
	var h, b, i, j, k, l, C, D, n, E, F, e, o, p, q, r int64
	var s, t, f, u, v, w, x, a, g, y, z, A, G, H int64
	B = m.G0
	c = B - 16
	m.G0 = c
	switch l3 {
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
	*(*int64)(unsafe.Add(d, uint32(c+8))) = A + y
	G = A&g + z
	*(*uint32)(unsafe.Add(d, uint32(l2))) = uint32(G)
	H = *(*int64)(unsafe.Add(d, uint32(c)+8))
	*(*int64)(unsafe.Add(d, uint32(l1))) = H
	m.G0 = c + 16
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
	b = base.I64_div_s(l0, h)
	i = l0 - b*h
	j = i >> 63
	k = i ^ j - j
	if 500 < uint64(k) {
		goto h
	}
	if b&1 == 0 {
		a = b
		goto a
	}
	if k != 500 {
		a = b
		goto a
	}
h:
	if !(l0 < 0) {
		a = b + 1
		goto a
	}
	a = b + -1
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
func Fn4882(m *base.Module, l0 int64, l1 int32) {
	e := m.M
	var a, b, c, d, f int64
	a = 1000000000
	b = base.I64_div_s(l0, a)
	c = l0 - b*a
	d = c >> 63
	*(*int64)(unsafe.Add(e, uint32(l1))) = d + b
	f = d&a + c
	*(*uint32)(unsafe.Add(e, uint32(l1+8))) = uint32(f)
	return
}
func Fn4883(m *base.Module, l0 int64, l1 int32) int32 {
	e := m.M
	var a, b, c, d, f int64
	a = 1000000000
	b = base.I64_div_s(l0, a)
	c = l0 - b*a
	d = c >> 63
	*(*int64)(unsafe.Add(e, uint32(l1))) = d + b
	f = d&a + c
	*(*uint32)(unsafe.Add(e, uint32(l1+8))) = uint32(f)
	return 0
}
func Fn4927(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, g, a int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if d != 20189268 {
		a = c
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
		if 15 < uint32(e) {
			a = c
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l1+4)))
			if f != 20189268 {
				a = c
			} else {
				g = *(*int32)(unsafe.Add(b, uint32(l1+8)))
				a = base.B2i32(uint32(g) < 16)
			}
		}
	}
	return a
}
func Fn4928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, v, n, o, w, x, y, b, z, f, g, A, B, d, C int32
	var p, h, q, r, c, D, s, t, i, j, u, e int32
	_, _ = C, D
	k = 1
	l = 8
	v = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	n = 3
	o = 12
	w = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	y = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	b = (k-v&n)*w | (k-x&n)*y
	if 1029 < uint32(b+5) {
		goto b
	}
	e = b<<4 + 20252432
a:
	return e
b:
	if 2147483646 < uint32(b+1073741823) {
		goto c
	}
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == z {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = B + -1
	Fn2197(m, g)
	a = m.M
	h = g
e:
	q = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ q - q
	r = 8
	*(*int32)(unsafe.Add(a, uint32(h+r))) = int32(uint32(b)>>30)&2 | r
	e = h
	goto a
c:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto f
	}
	D = Fn4137(m)
	a = m.M
	e = 0
	goto a
d:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		C = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = p + 1
g:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto e
f:
	s = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = t + 1
h:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ s - s
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	u = int32(uint32(j) >> 30)
	if u != 0 {
		i = i + 4
		j = u
		goto i
	}
	e = c
	goto a
}
func Fn4929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, v, n, o, w, x, y, b, z, f, g, A, B, d, C int32
	var p, h, q, r, c, D, s, t, i, j, u, e int32
	_, _ = C, D
	k = 1
	l = 8
	v = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	n = 3
	o = 12
	w = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	y = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	b = (k - v&n) * w & ((k - x&n) * y)
	if 1029 < uint32(b+5) {
		goto b
	}
	e = b<<4 + 20252432
a:
	return e
b:
	if 2147483646 < uint32(b+1073741823) {
		goto c
	}
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == z {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = B + -1
	Fn2197(m, g)
	a = m.M
	h = g
e:
	q = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ q - q
	r = 8
	*(*int32)(unsafe.Add(a, uint32(h+r))) = int32(uint32(b)>>30)&2 | r
	e = h
	goto a
c:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto f
	}
	D = Fn4137(m)
	a = m.M
	e = 0
	goto a
d:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		C = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = p + 1
g:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto e
f:
	s = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = t + 1
h:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ s - s
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	u = int32(uint32(j) >> 30)
	if u != 0 {
		i = i + 4
		j = u
		goto i
	}
	e = c
	goto a
}
func Fn4930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, v, n, o, w, x, y, b, z, f, g, A, B, d, C int32
	var p, h, q, r, c, D, s, t, i, j, u, e int32
	_, _ = C, D
	k = 1
	l = 8
	v = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	n = 3
	o = 12
	w = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	y = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	b = (k-v&n)*w ^ (k-x&n)*y
	if 1029 < uint32(b+5) {
		goto b
	}
	e = b<<4 + 20252432
a:
	return e
b:
	if 2147483646 < uint32(b+1073741823) {
		goto c
	}
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == z {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = B + -1
	Fn2197(m, g)
	a = m.M
	h = g
e:
	q = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ q - q
	r = 8
	*(*int32)(unsafe.Add(a, uint32(h+r))) = int32(uint32(b)>>30)&2 | r
	e = h
	goto a
c:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto f
	}
	D = Fn4137(m)
	a = m.M
	e = 0
	goto a
d:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		C = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = p + 1
g:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto e
f:
	s = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = t + 1
h:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ s - s
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	u = int32(uint32(j) >> 30)
	if u != 0 {
		i = i + 4
		j = u
		goto i
	}
	e = c
	goto a
}
func Fn4931(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, f, g, a int32
	var d float64
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if e != 20182860 {
		a = c
	} else {
		d = *(*float64)(unsafe.Add(b, uint32(l0+8)))
		if base.F64_ne(d, d) != 0 {
			a = c
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l1+4)))
			if f != 20189268 {
				a = c
			} else {
				g = *(*int32)(unsafe.Add(b, uint32(l1+8)))
				a = base.B2i32(uint32(g) < 16)
			}
		}
	}
	return a
}
func Fn4937(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, f, g, a int32
	var d float64
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if e != 20189268 {
		a = c
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l0+8)))
		if 15 < uint32(f) {
			a = c
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(l1+4)))
			if g != 20182860 {
				a = c
			} else {
				d = *(*float64)(unsafe.Add(b, uint32(l1+8)))
				a = base.F64_eq(d, d)
			}
		}
	}
	return a
}
func Fn4943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, x, b, y, h, i, j, k, z, e, f, l, A int32
	var c, n, o, B, p, d, g, C, q, D, r, E, s int32
	t = *(*int32)(unsafe.Add(a, _consts[129]))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if l1 != 0 {
		goto d
	}
	Fn4147(m, 16960771, 714)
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
	C = *(*int32)(unsafe.Add(a, _consts[0]))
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
		x = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, x, 16951298)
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
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, B, 16803312)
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
func Fn4944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, x, b, y, h, i, j, k, z, e, f, l, A int32
	var c, n, o, B, p, d, g, C, q, D, r, E, s int32
	t = *(*int32)(unsafe.Add(a, _consts[129]))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if l0 != 0 {
		goto d
	}
	Fn4147(m, 16960771, 714)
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
	C = *(*int32)(unsafe.Add(a, _consts[0]))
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
		x = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, x, 16951298)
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
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, B, 16803312)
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
func Fn4945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, x, b, y, h, i, j, k, z, e, f, l, A int32
	var c, n, o, B, p, d, g, C, q, D, r, E, s int32
	t = *(*int32)(unsafe.Add(a, _consts[130]))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if l1 != 0 {
		goto d
	}
	Fn4147(m, 16960771, 714)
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
	C = *(*int32)(unsafe.Add(a, _consts[0]))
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
		x = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, x, 16951298)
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
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, B, 16803312)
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
func Fn4946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, x, b, y, h, i, j, k, z, e, f, l, A int32
	var c, n, o, B, p, d, g, C, q, D, r, E, s int32
	t = *(*int32)(unsafe.Add(a, _consts[130]))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if l0 != 0 {
		goto d
	}
	Fn4147(m, 16960771, 714)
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
	C = *(*int32)(unsafe.Add(a, _consts[0]))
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
		x = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, x, 16951298)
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
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, B, 16803312)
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
func Fn4947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, x, b, y, h, i, j, k, z, e, f, l, A int32
	var c, n, o, B, p, d, g, C, q, D, r, E, s int32
	t = *(*int32)(unsafe.Add(a, _consts[131]))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if l1 != 0 {
		goto d
	}
	Fn4147(m, 16960771, 714)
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
	C = *(*int32)(unsafe.Add(a, _consts[0]))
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
		x = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, x, 16951298)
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
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, B, 16803312)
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
func Fn4948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, x, b, y, h, i, j, k, z, e, f, l, A int32
	var c, n, o, B, p, d, g, C, q, D, r, E, s int32
	t = *(*int32)(unsafe.Add(a, _consts[131]))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if l0 != 0 {
		goto d
	}
	Fn4147(m, 16960771, 714)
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
	C = *(*int32)(unsafe.Add(a, _consts[0]))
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
		x = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, x, 16951298)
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
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, B, 16803312)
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
func Fn4955(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, c, d, b, j, e, f, g int32
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(h+8)))
	c = *(*int32)(unsafe.Add(a, uint32(i+3840)))
	if c != 0 {
		b = Fn3052(m, l0)
		a = m.M
		if b != 0 {
			j = Fn1799(m, c, b, l1)
			a = m.M
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < e {
			} else {
				f = e + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = f
				if f != 0 {
				} else {
					Fn2144(m, b)
					a = m.M
				}
			}
			g = j
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = 0
			g = -1
		}
		return g
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return d
}
func Fn5015(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	e = *(*int32)(unsafe.Add(b, _consts[2]))
	Fn5016(m, 20299796, e, l0, l1)
	b = m.M
	m.G0 = a + c
	return
}
func Fn5017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l3
	e = Fn5018(m, l0, l1, l2, l3)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn5019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, c, a, e, f int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	f = Fn5018(m, e, l0, l1, l2)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn5037(m *base.Module, l0 int32) {
	a := m.M
	var f, j, k, b, l, n, g, o, p, c, q, r, h, s, t, d int32
	var u, v, i, w, x, e, y, z int32
	_, _, _, _ = l, q, u, y
	f = 20537820
	j = Fn2609(m, f)
	a = m.M
	if j != 0 {
	} else {
		Fn2682(m, l0, f)
		a = m.M
		k = Fn4809(m)
		a = m.M
		if l0 != k {
		} else {
			b = 0
			*(*int32)(unsafe.Add(a, _consts[132])) = b
			l = 20537940
			n = *(*int32)(unsafe.Add(a, _consts[133]))
			Fn2365(m, n)
			a = m.M
			*(*int32)(unsafe.Add(a, _consts[134])) = b
			*(*int32)(unsafe.Add(a, _consts[133])) = b
		}
	}
	g = 20537608
	o = Fn2609(m, g)
	a = m.M
	if o != 0 {
	} else {
		Fn2682(m, l0, g)
		a = m.M
		p = Fn4809(m)
		a = m.M
		if l0 != p {
		} else {
			c = 0
			*(*int32)(unsafe.Add(a, _consts[135])) = c
			q = 20537728
			r = *(*int32)(unsafe.Add(a, _consts[136]))
			Fn2365(m, r)
			a = m.M
			*(*int32)(unsafe.Add(a, _consts[137])) = c
			*(*int32)(unsafe.Add(a, _consts[136])) = c
		}
	}
	h = 20538032
	s = Fn2609(m, h)
	a = m.M
	if s != 0 {
	} else {
		Fn2682(m, l0, h)
		a = m.M
		t = Fn4809(m)
		a = m.M
		if l0 != t {
		} else {
			d = 0
			*(*int32)(unsafe.Add(a, _consts[138])) = d
			u = 20538152
			v = *(*int32)(unsafe.Add(a, _consts[139]))
			Fn2365(m, v)
			a = m.M
			*(*int32)(unsafe.Add(a, _consts[140])) = d
			*(*int32)(unsafe.Add(a, _consts[139])) = d
		}
	}
	i = 20538244
	w = Fn2609(m, i)
	a = m.M
	if w != 0 {
	} else {
		Fn2682(m, l0, i)
		a = m.M
		x = Fn4809(m)
		a = m.M
		if l0 != x {
		} else {
			e = 0
			*(*int32)(unsafe.Add(a, _consts[141])) = e
			y = 20538364
			z = *(*int32)(unsafe.Add(a, _consts[142]))
			Fn2365(m, z)
			a = m.M
			*(*int32)(unsafe.Add(a, _consts[143])) = e
			*(*int32)(unsafe.Add(a, _consts[142])) = e
		}
	}
	return
}
func Fn5039(m *base.Module, l0 int32, l1 int32) {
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
	h = 20299796
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = m.G0
	b = z - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	A = Fn4110(m, i)
	a = m.M
	c = Fn3064(m, l0, l1)
	a = m.M
	if c == w {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[144]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = Fn4103(m, E, 17050044, b)
	a = m.M
	k = D
d:
	p = 1
	q = k
f:
	Fn4109(m, i)
	a = m.M
	r = Fn3115(m, c)
	a = m.M
	if r == 0 {
		goto g
	}
	O = Fn12638(m, r, y)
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
	Fn2144(m, e)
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
	Fn2144(m, c)
	a = m.M
a:
	Fn4100(m, i, A)
	a = m.M
	m.G0 = b + 32
	m.G0 = g + 16
	return
e:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	l = *(*int32)(unsafe.Add(a, uint32(I+3840)))
	if l == 0 {
		J = *(*int32)(unsafe.Add(a, _consts[87]))
		Fn4116(m, J, 16922840)
		a = m.M
		k = G
		goto d
	}
	K = Fn1799(m, l, h, b+24)
	a = m.M
	if K != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	L = *(*int32)(unsafe.Add(a, _consts[87]))
	N = Fn4103(m, L, 16970224, b+16)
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
	f = Fn873(m, 20302124, b+24, -2147483646, j)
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
	Fn2144(m, f)
	a = m.M
	e = d
	goto c
}
func Fn5044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, i, b, g, x, j, k, c, l, n, d, o, p, q, y, z int32
	var h, e, A, f, r, s, t, u, v int32
	w = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	b = Fn3052(m, 17018359)
	a = m.M
	if b != 0 {
		g = 0
		x = *(*int32)(unsafe.Add(a, _consts[5]))
		if i != 0 {
			j = i
		} else {
			j = x
		}
		k = 0
		c = Fn3416(m, b, j, 1, k, k)
		a = m.M
		if c != 0 {
			l = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < l {
				d = g
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = n
				if n != 0 {
					d = g
				} else {
					Fn2144(m, c)
					a = m.M
					d = g
				}
			}
		} else {
			d = -1
		}
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
		q = d
	} else {
		q = -1
	}
	if q < 0 {
		v = w
	} else {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[9]))
		h = y
		for {
			e = z + h
			A = 0
			*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145]))) = A
			f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
			r = *(*int32)(unsafe.Add(a, _consts[147]))
			if 1073741823 < r {
			} else {
				*(*int32)(unsafe.Add(a, _consts[147])) = r + 1
			}
			*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))) = 20198636
			if f == 0 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < s {
				} else {
					t = s + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = t
					if t != 0 {
					} else {
						Fn2144(m, f)
						a = m.M
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148]))) = 0
			u = h + 12
			if u != 49152 {
				h = u
				continue
			}
			break
			break
		}
		v = 20198636
	}
	return v
}
func Fn5048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, e int32
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(f+92)))
	b = g
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if d != 0 {
		b = d
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		return 20198636
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
c:
	return c
}
func Fn5051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h int32
	_ = f
	if uint32(l2) < 2 {
		goto a
	}
	b = 0
	d = Fn4245(m, 16795341, l2, b, 1)
	a = m.M
	if d == b {
		goto b
	}
a:
	if 1 <= l2 {
		goto c
	}
	c = 20198636
d:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[149]))
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, h, g, c)
	a = m.M
b:
	return 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = e
	goto d
}
func Fn5052(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[150]))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, _consts[150])) = a + 1
	}
	return 20275740
}
func Fn5065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, i, j, c, k, l, d int32
	_ = k
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&16 != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
		if l&3 != 0 {
			d = 20150616
		} else {
			d = 20150632
		}
		return d
	}
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 != 20198636 {
		i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		j = *(*int32)(unsafe.Add(a, uint32(i+12)))
		c = j
	} else {
		c = 16920033
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16951918
	k = Fn4103(m, h, 16847981, b)
	a = m.M
	m.G0 = b + 16
	return 0
}
func Fn5069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, d, n, e, o, f, g, p, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn1653(m, l1, b+12)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		c = j
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, l, 16791302)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	if c != -1 {
		g = c
		goto b
	}
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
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
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(p+3868))) = g
	h = 20198636
d:
	return h
}
func Fn5072(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var b, a, g, h, c, d, i, e int32
	_ = h
	b = 0
	a = 20198636
	g = *(*int32)(unsafe.Add(f, _consts[9]))
	h = base.B2i32(l1 == a)
	if l1 == a {
		c = b
	} else {
		c = 1942
	}
	if l1 == a {
		d = 0
	} else {
		d = l1
	}
	i = Fn4581(m, g, c, d)
	f = m.M
	if i < 0 {
		e = b
	} else {
		e = a
	}
	return e
}
func Fn5073(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, a, d int32
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	c = *(*int32)(unsafe.Add(b, uint32(e+80)))
	if c != 0 {
		a = c
	} else {
		a = 20198636
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn5077(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var b, a, g, h, c, d, i, e int32
	_ = h
	b = 0
	a = 20198636
	g = *(*int32)(unsafe.Add(f, _consts[9]))
	h = base.B2i32(l1 == a)
	if l1 == a {
		c = b
	} else {
		c = 1943
	}
	if l1 == a {
		d = 0
	} else {
		d = l1
	}
	i = Fn4593(m, g, c, d)
	f = m.M
	if i < 0 {
		e = b
	} else {
		e = a
	}
	return e
}
func Fn5078(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, a, d int32
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	c = *(*int32)(unsafe.Add(b, uint32(e+84)))
	if c != 0 {
		a = c
	} else {
		a = 20198636
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn5094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, d, o, e, f, g, p, q, h, r, i int32
	var s, t int32
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(j+3880)))
	switch k {
	case 0:
		b = 16894801
		c = Fn12685(m, b)
		a = m.M
		if -1 < c {
			d = 0
			o = Fn3050(m, b, c, 1, d, d)
			a = m.M
			e = o
		} else {
			l = 0
			n = *(*int32)(unsafe.Add(a, _consts[16]))
			Fn4116(m, n, 16900328)
			a = m.M
			e = l
		}
		return e
	case 1:
		f = 16893410
		g = Fn12685(m, f)
		a = m.M
		if -1 < g {
			h = 0
			r = Fn3050(m, f, g, 1, h, h)
			a = m.M
			i = r
		} else {
			p = 0
			q = *(*int32)(unsafe.Add(a, _consts[16]))
			Fn4116(m, q, 16900328)
			a = m.M
			i = p
		}
		return i
	default:
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[87]))
		Fn4116(m, t, 16933756)
		a = m.M
		return s
	}
}
func Fn5098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, c, k, b, l, d, e, f, n, g, h int32
	i = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 64424509440
	k = *(*int32)(unsafe.Add(a, _consts[151]))
	b = Fn3107(m, 16998179)
	a = m.M
	if b != 0 {
		d = Fn4832(m, k, b, i, c+8)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2144(m, b)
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
					Fn2144(m, d)
					a = m.M
				}
			}
		} else {
			n = *(*int32)(unsafe.Add(a, _consts[0]))
			Fn4836(m, n, 1)
			a = m.M
		}
	} else {
		l = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4836(m, l, 1)
		a = m.M
	}
	m.G0 = c + 16
	return 20198636
}
func Fn5099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, d, b, i, e, j, f, k, g int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto c
	}
	Fn4734(m, 16905253, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return g
b:
	k = Fn1648(m, d)
	a = m.M
	g = k
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	if d != -1 {
		goto b
	}
	b = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if e == b {
		f = b
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = j
e:
	if f != 0 {
		g = b
		goto a
	}
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	goto d
}
func Fn5111(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[108]))
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 1
	p = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if p != 0 {
		goto d
	}
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(q)
d:
	g = 20244208
	r = Fn12477(m, g)
	a = m.M
	s = Fn12478(m, g, 20130272)
	a = m.M
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = g
c:
	f = -1
	t = Fn12475(m, b+8)
	a = m.M
	if t != 0 {
		e = f
		goto a
	}
	u = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(h+8)))
	i = *(*int32)(unsafe.Add(a, uint32(v+3712)))
	if i == 0 {
		goto b
	}
	w = Fn12476(m, b+8, i)
	a = m.M
	if w == 0 {
		goto b
	}
	x = Fn12472(m, b+8)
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
	d = Fn12722(m, 8)
	a = m.M
	if d == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l1
	j = b + 8
	y = Fn12713(m, b+44, j, 2006, d)
	a = m.M
	z = Fn12472(m, j)
	a = m.M
	if y != 0 {
		Fn12725(m, d)
		a = m.M
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = A
	e = 0
	goto a
}
func Fn5131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if c != 0 {
		a = c
	} else {
		a = 20198636
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn5154(m *base.Module, l0 int32, l1 int32) int32 {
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
	return 20198636
a:
	x = Fn1648(m, n)
	a = m.M
	return x
c:
	h = *(*int32)(unsafe.Add(a, uint32(c+112)))
	if h == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+68)))
	if i != 0 {
		t = Fn4506(m, c, i, int32(uint32(e)>>1))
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
	w = Fn927(m, e, b+l)
	a = m.M
	d = w
	goto b
}
func Fn5218(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, b, i, j, o, p, f, q, k, r, s, c, g, t, u int32
	var h, v, w, d, x, y, l int32
	_ = x
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, e)
	a = m.M
	n = m.G0
	b = n - 32
	m.G0 = b
	i = Fn12346(m, l0, b+8)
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
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = f
	k = q
	goto b
d:
	if k != 0 {
		goto e
	}
	return 20198636
c:
	Fn4781(m, e)
	a = m.M
	goto d
e:
	r = *(*int32)(unsafe.Add(a, _consts[153]))
	if r != 0 {
		return 20275740
	}
	s = m.G0
	c = s - 16
	m.G0 = c
	g = Fn12545(m, 14)
	a = m.M
	if g == 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t != 0 {
		goto g
	}
f:
	u = Fn2366(m, 17504340)
	a = m.M
	d = u
h:
	if d != 0 {
		goto i
	}
j:
	x = Fn4137(m)
	a = m.M
	l = 0
k:
	m.G0 = c + 16
	return l
i:
	y = Fn3047(m, d, -1)
	a = m.M
	Fn2361(m, d)
	a = m.M
	l = y
	goto k
g:
	h = 0
	v = Fn5220(m, g, c+12, h, h, 2)
	a = m.M
	if v < h {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = w
	goto h
}
func Fn5231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, r, b, h, e, s, i, t, g, j, u, v int32
	var c, w, x, y, z, k, d, l, n, o, p, q, A, B, C int64
	_ = v
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, f)
	a = m.M
	r = m.G0
	b = r - 64
	m.G0 = b
	h = Fn12348(m, l0, b)
	a = m.M
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
		w = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l1)+16)) = w
		x = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = x
		y = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l1))) = y
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
		z = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l1)+48)) = z
		*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+100)) = e
		*(*int32)(unsafe.Add(a, uint32(l1)+84)) = e
		k = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		l = base.I64_div_u_s(k, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+104)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+48))
		o = base.I64_div_u_s(n, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+88)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)+40))
		q = base.I64_div_u_s(p, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = q
		A = p - q*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(A)
		B = n - o*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(B)
		C = k - l*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(C)
		*(*int32)(unsafe.Add(a, uint32(l1)+140)) = e
		*(*int64)(unsafe.Add(a, uint32(l1)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+116)) = c
		s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		i = (s + -2) & 255
		if 5 < uint32(i) {
			g = e
		} else {
			t = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[154]))))
			*(*int32)(unsafe.Add(a, uint32(l1+24))) = t
			g = e
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[29])) = h
		g = -1
	}
	m.G0 = b + 64
	if f != 0 {
		Fn4781(m, f)
		a = m.M
		if g != 0 {
			j = 0
			u = *(*int32)(unsafe.Add(a, _consts[155]))
			v = Fn4139(m, u, j, j)
			a = m.M
			return -1
		}
		return 0
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, f, g, j, a, d, h, k, c, l, i int32
	e = 2147483647
	if uint32(l2) < uint32(e) {
		goto b
	}
	f = e
a:
	g = 0
	*(*int32)(unsafe.Add(b, _consts[29])) = g
	j = m.G0
	a = j - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	d = Fn12360(m, l0, a+8, 1, a+4)
	b = m.M
	if d == g {
		goto c
	}
	if d == 76 {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(b, _consts[29])) = h
	c = -1
f:
	m.G0 = a + 16
	if -1 < c {
		goto g
	}
	l = *(*int32)(unsafe.Add(b, _consts[29]))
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
func Fn5247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn5258(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, s, b, t, c, i, f, u, j, v, g, k int32
	var d, w, x, y, z, l, e, n, o, p, q, r, A, B, C int64
	h = 0
	s = m.G0
	b = s - 144
	m.G0 = b
	if l0 < h {
		k = h
	} else {
		t = m.G0
		c = t - 64
		m.G0 = c
		i = Fn12348(m, l0, c)
		a = m.M
		if i == 0 {
			d = 0
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
			w = *(*int64)(unsafe.Add(a, uint32(c)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
			x = *(*int64)(unsafe.Add(a, uint32(c)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
			y = *(*int64)(unsafe.Add(a, uint32(c)))
			*(*int64)(unsafe.Add(a, uint32(b))) = y
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
			z = *(*int64)(unsafe.Add(a, uint32(c)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
			f = 0
			*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
			*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
			l = *(*int64)(unsafe.Add(a, uint32(c)+56))
			e = 1000000000
			n = base.I64_div_u_s(l, e)
			*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
			o = *(*int64)(unsafe.Add(a, uint32(c)+48))
			p = base.I64_div_u_s(o, e)
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
			q = *(*int64)(unsafe.Add(a, uint32(c)+40))
			r = base.I64_div_u_s(q, e)
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
			A = q - r*e
			*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(A)
			B = o - p*e
			*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(B)
			C = l - n*e
			*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(C)
			*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
			*(*int64)(unsafe.Add(a, uint32(b)+132)) = d
			*(*int64)(unsafe.Add(a, uint32(b)+124)) = d
			*(*int64)(unsafe.Add(a, uint32(b)+116)) = d
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
			j = (u + -2) & 255
			if 5 < uint32(j) {
				g = f
			} else {
				v = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[154]))))
				*(*int32)(unsafe.Add(a, uint32(b+24))) = v
				g = f
			}
		} else {
			*(*int32)(unsafe.Add(a, _consts[29])) = i
			g = -1
		}
		m.G0 = c + 64
		k = base.B2i32(g == 0)
	}
	m.G0 = b + 144
	return k
}
func Fn5270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, d, n, e, o, f, g, p, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn1653(m, l1, b+12)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		c = j
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, l, 16791302)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	if c != -1 {
		g = c
		goto b
	}
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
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
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(p+3736))) = g
	h = 20198636
d:
	return h
}
func Fn5271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, c, i, d, j, e, k, f int32
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	b = *(*int32)(unsafe.Add(a, uint32(h+3736)))
	if b != -1 {
		goto a
	}
	c = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if d == c {
		e = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = j
b:
	if e != 0 {
		f = g
		goto c
	}
a:
	k = Fn1648(m, b)
	a = m.M
	f = k
c:
	return f
}
func Fn5285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, l, n, f, b, o, p, B, q, C, r, D, g, h, E int32
	var F, d, G, s, i, t, u, c, H, v, w, j, k, x, e, y int32
	_, _ = G, H
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	l = A + 3788
	n = l
	f = -1
b:
	b = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if l != o {
		n = o
		f = b
		goto b
	}
	if b != -1 {
		goto c
	}
	p = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if q == p {
		r = p
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = C
d:
	if r != 0 {
		y = z
		goto e
	}
c:
	if 1029 < uint32(f+6) {
		goto f
	}
	e = b<<4 + 20252432
a:
	y = e
e:
	return y
f:
	if 2147483646 < uint32(f+1073741824) {
		goto g
	}
	D = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if h == D {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = F + -1
	Fn2197(m, h)
	a = m.M
	i = h
i:
	t = b >> 31
	*(*int32)(unsafe.Add(a, uint32(i+12))) = b ^ t - t
	u = 8
	*(*int32)(unsafe.Add(a, uint32(i+u))) = int32(uint32(b)>>30)&2 | u
	e = i
	goto a
g:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto j
	}
	H = Fn4137(m)
	a = m.M
	e = 0
	goto a
h:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		G = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = s + 1
k:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto i
j:
	v = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = w + 1
l:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	j = c + 12
	k = b ^ v - v
m:
	*(*int32)(unsafe.Add(a, uint32(j))) = k & 1073741823
	x = int32(uint32(k) >> 30)
	if x != 0 {
		j = j + 4
		k = x
		goto m
	}
	e = c
	goto a
}
func Fn5322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, i, c, d, e, f int32
	_ = h
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 20198044 {
		goto a
	}
	g = Fn2627(m, b, 20198044)
	a = m.M
	if g != 0 {
		goto a
	}
	h = Fn4136(m)
	a = m.M
	c = 0
b:
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if d == 0 {
		goto c
	}
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	if e != 0 {
		f = e
		goto d
	}
c:
	f = 0
d:
	return f
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto b
}
func Fn5323(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, i, j, d, e, b, f, g int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20198044 {
		goto b
	}
	h = Fn2627(m, c, 20198044)
	a = m.M
	if h != 0 {
		goto b
	}
	i = Fn4136(m)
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
	Fn2144(m, b)
	a = m.M
a:
	return 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = j
	goto c
}
func Fn5324(m *base.Module, l0 int32) {
	a := m.M
	var c, h, i, j, d, e, b, f, g int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20198044 {
		goto b
	}
	h = Fn2627(m, c, 20198044)
	a = m.M
	if h != 0 {
		goto b
	}
	i = Fn4136(m)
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
	Fn2144(m, b)
	a = m.M
a:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = j
	goto c
}
func Fn5392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5450(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, d, 16929262)
	a = m.M
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = *(*int32)(unsafe.Add(a, uint32(e+8)))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return g
}
func Fn5478(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, p, 16907759)
	a = m.M
	d = o
a:
	return d
c:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn1132(m, u)
	a = m.M
	return v
d:
	if f == 0 {
		goto e
	}
	if b == 1 {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		d = q*24 + 20268852
		goto a
	}
e:
	if b == 0 {
		d = 20268832
		goto a
	}
	if !(uint32(b) < 2147483631) {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, s, 16928966)
		a = m.M
		d = r
		goto a
	}
	c = Fn2372(m, b+17)
	a = m.M
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = j + 1
g:
	Fn2197(m, c)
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
	k = Fn4137(m)
	a = m.M
	if k != 0 {
		e = k
		goto h
	}
	g = 0
	goto b
}
func Fn5484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5489(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto b
	}
	g = Fn2627(m, d, 20198044)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4136(m)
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
	Fn2144(m, b)
	a = m.M
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn5490(m *base.Module, l0 int32) {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto b
	}
	g = Fn2627(m, d, 20198044)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4136(m)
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
	Fn2144(m, b)
	a = m.M
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn5505(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, e, i int32
	_ = i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(h+12)))
	d = Fn12692(m, c, 46)
	a = m.M
	if d != 0 {
		e = d + 1
	} else {
		e = c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = Fn4103(m, g, 16845640, b)
	a = m.M
	m.G0 = b + 16
	return 0
}
func Fn5543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, c, j, k int32
	_ = j
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if e&2 != 0 {
		k = Fn5544(m, l1, 2338)
		a = m.M
		return k
	}
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 != 20198636 {
		h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		i = *(*int32)(unsafe.Add(a, uint32(h+12)))
		c = i
	} else {
		c = 16920033
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16788568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16873826
	j = Fn4103(m, g, 16847981, b)
	a = m.M
	m.G0 = b + 16
	return 0
}
func Fn5546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, c, j, k int32
	_ = j
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if e&2 != 0 {
		k = Fn5547(m, l1, 2338)
		a = m.M
		return k
	}
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 != 20198636 {
		h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		i = *(*int32)(unsafe.Add(a, uint32(h+12)))
		c = i
	} else {
		c = 16920033
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16788568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16783774
	j = Fn4103(m, g, 16847981, b)
	a = m.M
	m.G0 = b + 16
	return 0
}
func Fn5552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, c, j, k int32
	_ = j
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if e&2 != 0 {
		k = Fn5544(m, l1, 2339)
		a = m.M
		return k
	}
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 != 20198636 {
		h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		i = *(*int32)(unsafe.Add(a, uint32(h+12)))
		c = i
	} else {
		c = 16920033
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16788568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16785422
	j = Fn4103(m, g, 16847981, b)
	a = m.M
	m.G0 = b + 16
	return 0
}
func Fn5554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, c, j, k int32
	_ = j
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if e&2 != 0 {
		k = Fn5547(m, l1, 2339)
		a = m.M
		return k
	}
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 != 20198636 {
		h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		i = *(*int32)(unsafe.Add(a, uint32(h+12)))
		c = i
	} else {
		c = 16920033
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16788568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16785410
	j = Fn4103(m, g, 16847981, b)
	a = m.M
	m.G0 = b + 16
	return 0
}
func Fn5566(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, j, f, g, e, c, k, h, i int32
	d = 0
	b = Fn2642(m, d, 20438388, d, d, d)
	a = m.M
	j = Fn4654(m, l0, 16867833, b)
	a = m.M
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	if 0 <= j {
		e = 0
		c = Fn2642(m, e, 20438408, e, e, e)
		a = m.M
		k = Fn4654(m, l0, 16871603, c)
		a = m.M
		if c == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = i
				if i != 0 {
				} else {
					Fn2144(m, c)
					a = m.M
				}
			}
		}
		return k >> 31
	}
	return -1
}
func Fn5576(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, e, c, h, l, b, n, d, o, p, q, r, s, i, t, j int32
	var u, v, k, w, f int32
	_, _ = s, w
	g = 0
	e = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	r = *(*int32)(unsafe.Add(a, _consts[88]))
	s = Fn4108(m, c, r, 16857192, b+16)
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
	w = Fn12657(m, k, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l2 == 2 {
		goto a
	}
	b = 2
	d = Fn4245(m, 16897054, l2, b, b)
	a = m.M
	if d == 0 {
		return 0
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn5608(m, l0, c, c)
	a = m.M
	return 20198636
}
func Fn5609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	if l2 == 3 {
		goto a
	}
	b = 3
	d = Fn4245(m, 16897036, l2, b, b)
	a = m.M
	if d == 0 {
		return 0
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn5608(m, l0, c, c)
	a = m.M
	return 20198636
}
func Fn5616(m *base.Module, l0 int32, l1 int32) {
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
func Fn5618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn5618(m, f, l1, l2)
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
func Fn5653(m *base.Module) int32 {
	a := m.M
	var g, e, c, h, i, n, b, o, d, p, q, r, s, t, j, u int32
	var k, v, w, l, x, f int32
	_, _ = t, x
	g = 0
	e = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if uint32(h) <= uint32(e) {
		f = g
		goto a
	}
	if uint32(e) < uint32(h+-16384) {
		f = g
		goto a
	}
	i = 16799846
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
	s = *(*int32)(unsafe.Add(a, _consts[88]))
	t = Fn4108(m, c, s, 16857192, b+16)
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
	x = Fn12657(m, l, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c int32
	d = Fn862(m, l0, l1)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b {
	} else {
		c = b + -1
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		if c != 0 {
		} else {
			Fn2144(m, l1)
			a = m.M
		}
	}
	return d
}
func Fn5701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5702(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5709(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, d, 16805678)
	a = m.M
	return c
a:
	e = Fn5747(m, l0, l1, 0, 20198636)
	a = m.M
	return e
}
func Fn5754(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn5790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5791(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = Fn4103(m, j, 16944285, b)
	a = m.M
	d = -1
c:
	m.G0 = b + 16
	if d == 1 {
		goto d
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, n, 17002373)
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
func Fn5810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, i, l, t, b, n, u, f, g, v, w, d, x, o, h, p int32
	var c, y, q, j, k, r, e int32
	_, _ = x, y
	s = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	i = s
	l = 0
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+i))))
	b = l<<8 | t
	n = i + -1
	if 0 < n {
		i = n
		l = b
		goto b
	}
	if 1024 < uint32(b) {
		goto c
	}
	e = b<<4 + 20252432
a:
	return e
c:
	if 1073741823 < uint32(b) {
		goto d
	}
	u = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == u {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = w + -1
	Fn2197(m, g)
	a = m.M
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	p = 8
	*(*int32)(unsafe.Add(a, uint32(h+p))) = p
	e = h
	goto a
d:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto g
	}
	y = Fn4137(m)
	a = m.M
	e = 0
	goto a
e:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		x = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = o + 1
h:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < q {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = q + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 16
	j = b
	k = c + 12
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = j & 1073741823
	r = int32(uint32(j) >> 30)
	if r != 0 {
		j = r
		k = k + 4
		goto j
	}
	e = c
	goto a
}
func Fn5816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, h, l, t, e, f, u, v, c, w, n, g, o, p, i, j int32
	var d int32
	var q, x, b, k, r int64
	_ = w
	s = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	h = s
	q = 0
b:
	x = int64(*(*uint8)(unsafe.Add(a, uint32(l1+-1+h))))
	b = q<<8 | x
	l = h + -1
	if 0 < l {
		h = l
		q = b
		goto b
	}
	if 1024 < uint64(b) {
		goto c
	}
	d = base.I32_wrap_i64(b)<<4 + 20252432
a:
	return d
c:
	if 1073741823 < uint64(b) {
		goto d
	}
	t = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if f == t {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))) = v + -1
	Fn2197(m, f)
	a = m.M
	g = f
f:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = base.I32_wrap_i64(b)
	o = 8
	*(*int32)(unsafe.Add(a, uint32(g+o))) = o
	d = g
	goto a
d:
	if uint64(b) < 1152921504606846976 {
		goto g
	}
	p = 3
h:
	i = Fn1646(m, p)
	a = m.M
	if i != 0 {
		goto i
	}
	d = 0
	goto a
e:
	c = Fn2372(m, 16)
	a = m.M
	if c == 0 {
		w = Fn4137(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = n + 1
j:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	g = c
	goto f
i:
	k = b
	j = i + 12
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_wrap_i64(k) & 1073741823
	r = int64(uint64(k) >> 30)
	if r != 0 {
		k = r
		j = j + 4
		goto k
	}
	d = i
	goto a
g:
	p = 2
	goto h
}
func Fn5820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, z, h, i, l, c, n, j, A, o, B, p, C, d, k, D int32
	var E, e, F, q, b, r, s int32
	var t, u, v, w, x, f float64
	var y int64
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+0))))
	h = g<<8&768 | z
	i = base.I32_extend8_s(g)
	l = 31
	c = int32(uint32(g)>>2) & l
	if c != l {
		goto c
	}
	if h != 0 {
		goto d
	}
	if -1 < i {
		goto e
	}
	t = math.Float64frombits(uint64(0xfff0000000000000))
f:
	f = t
a:
	if base.F64_ne(f, float64(-1)) != 0 {
		goto g
	}
	j = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if o == j {
		p = j
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = B
h:
	if p != 0 {
		s = j
		goto i
	}
g:
	C = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if k == C {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = E + -1
	b = k
b:
	Fn2197(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = f
	r = b
k:
	s = r
i:
	return s
c:
	u = base.F64_mul(base.F64_convert_i32_u(h), float64(0.0009765625))
	if c != 0 {
		goto l
	}
	v = u
m:
	if c != 0 {
		goto n
	}
	n = -14
o:
	w = Fn12583(m, v, n)
	a = m.M
	if i < 0 {
		goto p
	}
	x = w
q:
	f = x
	goto a
d:
	if -1 < i {
		goto r
	}
	y = -4503599627370496
s:
	f = base.F64_reinterpret_i64(base.I64_extend_i32_u(h)<<42 | y)
	goto a
e:
	t = math.Float64frombits(uint64(0x7ff0000000000000))
	goto f
r:
	y = 9218868437227405312
	goto s
l:
	v = base.F64_add(u, float64(1))
	goto m
n:
	n = c + -15
	goto o
p:
	x = base.F64_neg(w)
	goto q
j:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		F = Fn4137(m)
		a = m.M
		r = F
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20182860
	q = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < q {
		b = e
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = q + 1
	b = e
	goto b
}
func Fn5821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b float64
	var c, f, d, g, e, h, i int32
	b = Fn1341(m, l2)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto a
	}
	c = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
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
		Fn4116(m, h, 16802535)
		a = m.M
		return -1
	}
a:
	i = Fn1353(m, b, l1, 1)
	a = m.M
	return i
}
func Fn5822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b float32
	var i, j, f float64
	var g, q, k, r, l, s, d, h, t, u, e, v, n, c, o, p int32
	b = *(*float32)(unsafe.Add(a, uint32(l1)))
	if base.F32_ne(b, b) != 0 {
		goto b
	}
	f = base.F64_promote_f32(b)
c:
	if base.F64_ne(f, float64(-1)) != 0 {
		goto d
	}
	g = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if k == g {
		l = g
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = r
e:
	if l != 0 {
		p = g
		goto f
	}
d:
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if h == s {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = u + -1
	c = h
a:
	Fn2197(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+8))) = f
	o = c
h:
	p = o
f:
	return p
b:
	i = base.F64_promote_f32(b)
	if base.I32_reinterpret_f32(b)&4194304 != 0 {
		goto i
	}
	j = base.F64_reinterpret_i64(base.I64_reinterpret_f64(i) & -2251799813685249)
j:
	f = j
	goto c
i:
	j = i
	goto j
g:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		v = Fn4137(m)
		a = m.M
		o = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20182860
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < n {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n + 1
	c = e
	goto a
}
func Fn5823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b float64
	var f, l, g, n, h, o, p, i, d, q, r, s, j int32
	var c, k, e float32
	b = Fn1341(m, l2)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto c
	}
	f = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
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
		Fn4116(m, o, 16802535)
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
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, p, 16802984)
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
func Fn5824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g float64
	var e, n, h, o, i, p, c, f, q, r, d, s, j, b, k, l int32
	g = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(g, float64(-1)) != 0 {
		goto b
	}
	e = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if h == e {
		i = e
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = o
c:
	if i != 0 {
		l = e
		goto d
	}
b:
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if f == p {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = r + -1
	b = f
a:
	Fn2197(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = g
	k = b
f:
	l = k
d:
	return l
e:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		s = Fn4137(m)
		a = m.M
		k = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20182860
	j = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < j {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = j + 1
	b = d
	goto a
}
func Fn5825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c float64
	var d, g, e, h, f, i int32
	var b, j, k, l, n, o, p, q int64
	c = Fn1341(m, l2)
	a = m.M
	if base.F64_ne(c, float64(-1)) != 0 {
		goto a
	}
	d = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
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
		Fn4116(m, i, 16802535)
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
func Fn5832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, i, l, n, u, b, o, v, f, g, w, x, d, y, p, h int32
	var q, c, z, r, j, k, s, e int32
	_, _ = y, z
	t = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	i = l1
	l = 0
	n = t
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	b = l<<8 | u
	o = n + -1
	if 0 < o {
		i = i + 1
		l = b
		n = o
		goto b
	}
	if 1024 < uint32(b) {
		goto c
	}
	e = b<<4 + 20252432
a:
	return e
c:
	if 1073741823 < uint32(b) {
		goto d
	}
	v = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == v {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = x + -1
	Fn2197(m, g)
	a = m.M
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	q = 8
	*(*int32)(unsafe.Add(a, uint32(h+q))) = q
	e = h
	goto a
d:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto g
	}
	z = Fn4137(m)
	a = m.M
	e = 0
	goto a
e:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		y = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = p + 1
h:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = r + 1
i:
	Fn2197(m, c)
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
func Fn5837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, h, l, n, u, e, f, v, w, c, x, o, g, p, q, i int32
	var j, d int32
	var r, y, b, k, s int64
	_ = x
	t = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	h = l1
	l = t
	r = 0
b:
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	b = r<<8 | y
	n = l + -1
	if 0 < n {
		h = h + 1
		l = n
		r = b
		goto b
	}
	if 1024 < uint64(b) {
		goto c
	}
	d = base.I32_wrap_i64(b)<<4 + 20252432
a:
	return d
c:
	if 1073741823 < uint64(b) {
		goto d
	}
	u = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if f == u {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))) = w + -1
	Fn2197(m, f)
	a = m.M
	g = f
f:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = base.I32_wrap_i64(b)
	p = 8
	*(*int32)(unsafe.Add(a, uint32(g+p))) = p
	d = g
	goto a
d:
	if uint64(b) < 1152921504606846976 {
		goto g
	}
	q = 3
h:
	i = Fn1646(m, q)
	a = m.M
	if i != 0 {
		goto i
	}
	d = 0
	goto a
e:
	c = Fn2372(m, 16)
	a = m.M
	if c == 0 {
		x = Fn4137(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = o + 1
j:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	g = c
	goto f
i:
	k = b
	j = i + 12
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_wrap_i64(k) & 1073741823
	s = int64(uint64(k) >> 30)
	if s != 0 {
		k = s
		j = j + 4
		goto k
	}
	d = i
	goto a
g:
	q = 2
	goto h
}
func Fn5839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, z, h, i, k, c, l, n, A, o, B, p, C, d, j, D int32
	var E, e, F, q, b, r, s int32
	var t, u, v, w, x, f float64
	var y int64
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+0))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	h = g<<8&768 | z
	i = base.I32_extend8_s(g)
	k = 31
	c = int32(uint32(g)>>2) & k
	if c != k {
		goto c
	}
	if h != 0 {
		goto d
	}
	if -1 < i {
		goto e
	}
	t = math.Float64frombits(uint64(0xfff0000000000000))
f:
	f = t
a:
	if base.F64_ne(f, float64(-1)) != 0 {
		goto g
	}
	n = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if o == n {
		p = n
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = B
h:
	if p != 0 {
		s = 0
		goto i
	}
g:
	C = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if j == C {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = E + -1
	b = j
b:
	Fn2197(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = f
	r = b
k:
	s = r
i:
	return s
c:
	u = base.F64_mul(base.F64_convert_i32_u(h), float64(0.0009765625))
	if c != 0 {
		goto l
	}
	v = u
m:
	if c != 0 {
		goto n
	}
	l = -14
o:
	w = Fn12583(m, v, l)
	a = m.M
	if i < 0 {
		goto p
	}
	x = w
q:
	f = x
	goto a
d:
	if -1 < i {
		goto r
	}
	y = -4503599627370496
s:
	f = base.F64_reinterpret_i64(base.I64_extend_i32_u(h)<<42 | y)
	goto a
e:
	t = math.Float64frombits(uint64(0x7ff0000000000000))
	goto f
r:
	y = 9218868437227405312
	goto s
l:
	v = base.F64_add(u, float64(1))
	goto m
n:
	l = c + -15
	goto o
p:
	x = base.F64_neg(w)
	goto q
j:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		F = Fn4137(m)
		a = m.M
		r = F
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20182860
	q = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < q {
		b = e
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = q + 1
	b = e
	goto b
}
func Fn5840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b float64
	var c, f, d, g, e, h, i int32
	b = Fn1341(m, l2)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto a
	}
	c = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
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
		Fn4116(m, h, 16802535)
		a = m.M
		return -1
	}
a:
	i = Fn1353(m, b, l1, 0)
	a = m.M
	return i
}
func Fn5841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, j, s, k, t, l, u, d, g, v, w, e, x, n, b int32
	var o, p int32
	var c float32
	var q, r, h float64
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 8
	c = base.F32_reinterpret_i32(int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(i)%32)) ^ base.I32_rotr(f, i))
	if base.F32_ne(c, c) != 0 {
		goto b
	}
	h = base.F64_promote_f32(c)
c:
	if base.F64_ne(h, float64(-1)) != 0 {
		goto d
	}
	j = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if k == j {
		l = j
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = t
e:
	if l != 0 {
		p = 0
		goto f
	}
d:
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if g == u {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = w + -1
	b = g
a:
	Fn2197(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = h
	o = b
h:
	p = o
f:
	return p
b:
	q = base.F64_promote_f32(c)
	if base.I32_reinterpret_f32(c)&4194304 != 0 {
		goto i
	}
	r = base.F64_reinterpret_i64(base.I64_reinterpret_f64(q) & -2251799813685249)
j:
	h = r
	goto c
i:
	r = q
	goto j
g:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		x = Fn4137(m)
		a = m.M
		o = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20182860
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < n {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n + 1
	b = e
	goto a
}
func Fn5842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b float64
	var f, n, g, o, h, p, q, i, d, r, s, t, j, k int32
	var c, l, e float32
	b = Fn1341(m, l2)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto c
	}
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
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
		Fn4116(m, p, 16802535)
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
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, q, 16802984)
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
func Fn5843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, i, j, k, l, n int64
	var o float64
	var p, v, q, w, r, x, d, f, y, z, e, A, s, c, t, u int32
	b = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = 56
	h = 65280
	i = 40
	j = 16711680
	k = 24
	l = 4278190080
	n = 8
	o = base.F64_reinterpret_i64(b<<(uint(g)%64) | b&h<<(uint(i)%64) | (b&j<<(uint(k)%64) | b&l<<(uint(n)%64)) | (int64(uint64(b)>>(uint(n)%64))&l | int64(uint64(b)>>(uint(k)%64))&j | (int64(uint64(b)>>(uint(i)%64))&h | int64(uint64(b)>>(uint(g)%64)))))
	if base.F64_ne(o, float64(-1)) != 0 {
		goto b
	}
	p = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if q == p {
		r = p
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = w
c:
	if r != 0 {
		u = 0
		goto d
	}
b:
	x = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if f == x {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = z + -1
	c = f
a:
	Fn2197(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+8))) = o
	t = c
f:
	u = t
d:
	return u
e:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		A = Fn4137(m)
		a = m.M
		t = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20182860
	s = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < s {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = s + 1
	c = e
	goto a
}
func Fn5844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c float64
	var d, h, e, i, f, j, g int32
	var b, k, l, n, o, p, q, r int64
	c = Fn1341(m, l2)
	a = m.M
	if base.F64_ne(c, float64(-1)) != 0 {
		goto a
	}
	d = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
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
		Fn4116(m, j, 16802535)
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
func Fn5871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, z, h, i, l, c, n, j, A, o, B, p, C, d, k, D int32
	var E, e, F, q, b, r, s int32
	var t, u, v, w, x, f float64
	var y int64
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+0))))
	h = g<<8&768 | z
	i = base.I32_extend8_s(g)
	l = 31
	c = int32(uint32(g)>>2) & l
	if c != l {
		goto c
	}
	if h != 0 {
		goto d
	}
	if -1 < i {
		goto e
	}
	t = math.Float64frombits(uint64(0xfff0000000000000))
f:
	f = t
a:
	if base.F64_ne(f, float64(-1)) != 0 {
		goto g
	}
	j = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if o == j {
		p = j
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = B
h:
	if p != 0 {
		s = j
		goto i
	}
g:
	C = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if k == C {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = E + -1
	b = k
b:
	Fn2197(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = f
	r = b
k:
	s = r
i:
	return s
c:
	u = base.F64_mul(base.F64_convert_i32_u(h), float64(0.0009765625))
	if c != 0 {
		goto l
	}
	v = u
m:
	if c != 0 {
		goto n
	}
	n = -14
o:
	w = Fn12583(m, v, n)
	a = m.M
	if i < 0 {
		goto p
	}
	x = w
q:
	f = x
	goto a
d:
	if -1 < i {
		goto r
	}
	y = -4503599627370496
s:
	f = base.F64_reinterpret_i64(base.I64_extend_i32_u(h)<<42 | y)
	goto a
e:
	t = math.Float64frombits(uint64(0x7ff0000000000000))
	goto f
r:
	y = 9218868437227405312
	goto s
l:
	v = base.F64_add(u, float64(1))
	goto m
n:
	n = c + -15
	goto o
p:
	x = base.F64_neg(w)
	goto q
j:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		F = Fn4137(m)
		a = m.M
		r = F
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20182860
	q = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < q {
		b = e
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = q + 1
	b = e
	goto b
}
func Fn5872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b float64
	var c, f, d, g, e, h, i int32
	b = Fn1341(m, l2)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto a
	}
	c = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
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
		Fn4116(m, h, 16802535)
		a = m.M
		return -1
	}
a:
	i = Fn1353(m, b, l1, 1)
	a = m.M
	return i
}
func Fn5874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b float64
	var f, l, g, n, h, o, p, i, d, q, r, s, j int32
	var c, k, e float32
	b = Fn1341(m, l2)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto c
	}
	f = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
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
		Fn4116(m, o, 16802535)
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
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, p, 16802984)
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
func Fn5876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b float64
	var c, f, d, g, e, h int32
	b = Fn1341(m, l2)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto a
	}
	c = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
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
		Fn4116(m, h, 16802535)
		a = m.M
		return -1
	}
a:
	*(*float64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn5886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, s, t, u, b, v, f, g, w, x, d, y, l, h, n, o int32
	var c, z, p, q, i, j, r, e int32
	_, _ = y, z
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k == 0 {
		return 20252432
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	u = *(*int32)(unsafe.Add(a, uint32(k+8)))
	b = base.I32_div_s(s-t, u)
	if 1029 < uint32(b+5) {
		goto b
	}
	e = b<<4 + 20252432
a:
	return e
b:
	if 2147483646 < uint32(b+1073741823) {
		goto c
	}
	v = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == v {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = x + -1
	Fn2197(m, g)
	a = m.M
	h = g
e:
	n = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ n - n
	o = 8
	*(*int32)(unsafe.Add(a, uint32(h+o))) = int32(uint32(b)>>30)&2 | o
	e = h
	goto a
c:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto f
	}
	z = Fn4137(m)
	a = m.M
	e = 0
	goto a
d:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		y = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = l + 1
g:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto e
f:
	p = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = q + 1
h:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	i = c + 12
	j = b ^ p - p
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = j & 1073741823
	r = int32(uint32(j) >> 30)
	if r != 0 {
		i = i + 4
		j = r
		goto i
	}
	e = c
	goto a
}
func Fn5900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, u, i, l, f float64
	var j, v, n, w, o, x, p, d, y, g, k, z, A, h, B, q int32
	var e, r, s int32
	var t int64
	b = Fn1341(m, l1)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto c
	}
	j = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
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
	*(*int32)(unsafe.Add(a, _consts[29])) = x
	t = base.I64_reinterpret_f64(b)
	p = base.I32_wrap_i64(int64(uint64(t) >> 32))
	d = p & 2147483647
	if uint32(d) < 2146435072 {
		goto f
	}
	f = base.F64_add(base.F64_div(float64(1), b), base.F64_convert_i32_s(1-int32(uint32(p)>>30)&2))
a:
	y = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	if k == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = A + -1
	e = k
b:
	Fn2197(m, e)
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
	u = Fn12569(m, d, b)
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
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		B = Fn4137(m)
		a = m.M
		r = B
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20182860
	q = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < q {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = q + 1
	e = h
	goto b
}
func Fn5944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, l, n, o, p, d float64
	var j, w, q, x, r, y, s, e, z, g, k, A, B, h, C, t int32
	var f, u, v int32
	var i int64
	b = Fn1341(m, l1)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto c
	}
	j = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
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
	*(*int32)(unsafe.Add(a, _consts[29])) = y
	i = base.I64_reinterpret_f64(b)
	s = base.I32_wrap_i64(int64(uint64(i) >> 32))
	e = s & 2147483647
	if uint32(e) < 2146435072 {
		goto f
	}
	d = base.F64_add(base.F64_div(float64(1), b), base.F64_convert_i32_u(int32(uint32(s)>>30)&2))
a:
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	if k == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = B + -1
	f = k
b:
	Fn2197(m, f)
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
	n = Fn12569(m, e, b)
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
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		C = Fn4137(m)
		a = m.M
		u = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20182860
	t = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < t {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = t + 1
	f = h
	goto b
}
func Fn6061(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto b
	}
	g = Fn2627(m, d, 20198044)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4136(m)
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
	Fn2144(m, b)
	a = m.M
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn6062(m *base.Module, l0 int32) {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto b
	}
	g = Fn2627(m, d, 20198044)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4136(m)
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
	Fn2144(m, b)
	a = m.M
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn6064(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, o, p, q, h, e, f, r, d, i, s, t, j, u, v, k int32
	var w, x, y, z, b, c, A, l, n int32
	_, _ = p, y
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 20198044 {
		goto c
	}
	o = Fn2627(m, g, 20198044)
	a = m.M
	if o != 0 {
		goto c
	}
	p = Fn4136(m)
	a = m.M
	h = 0
e:
	e = 0
	f = Fn2642(m, e, 20449124, e, l0, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	r = m.G0
	d = r - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20198044 {
		goto d
	}
	s = Fn2627(m, i, 20198044)
	a = m.M
	if s != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, t, 16923486)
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
	c = Fn1648(m, 2048)
	a = m.M
	A = Fn4654(m, l0, 16989834, c)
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
	Fn2144(m, c)
	a = m.M
b:
	return A >> 31
d:
	if f != 0 {
		goto g
	}
	j = -1
	u = Fn4117(m)
	a = m.M
	if u != 0 {
		b = j
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, v, 16986391)
	a = m.M
	b = j
	goto a
g:
	k = Fn2105(m, l0)
	a = m.M
	if k == 0 {
		w = *(*int32)(unsafe.Add(a, _consts[15]))
		x = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = x
		y = Fn4103(m, w, 16964383, d)
		a = m.M
		b = -1
		goto a
	}
	z = Fn1870(m, k, 16918522, f)
	a = m.M
	b = z
	goto a
}
func Fn6075(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto b
	}
	g = Fn2627(m, d, 20198044)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4136(m)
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
	Fn2144(m, b)
	a = m.M
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn6076(m *base.Module, l0 int32) {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto b
	}
	g = Fn2627(m, d, 20198044)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4136(m)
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
	Fn2144(m, b)
	a = m.M
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn6078(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, o, p, q, h, e, f, r, d, i, s, t, j, u, v, k int32
	var w, x, y, z, b, c, A, l, n int32
	_, _ = p, y
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 20198044 {
		goto c
	}
	o = Fn2627(m, g, 20198044)
	a = m.M
	if o != 0 {
		goto c
	}
	p = Fn4136(m)
	a = m.M
	h = 0
e:
	e = 0
	f = Fn2642(m, e, 20449588, e, l0, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	r = m.G0
	d = r - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20198044 {
		goto d
	}
	s = Fn2627(m, i, 20198044)
	a = m.M
	if s != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, t, 16923486)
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
	c = Fn1648(m, 2048)
	a = m.M
	A = Fn4654(m, l0, 16989834, c)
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
	Fn2144(m, c)
	a = m.M
b:
	return A >> 31
d:
	if f != 0 {
		goto g
	}
	j = -1
	u = Fn4117(m)
	a = m.M
	if u != 0 {
		b = j
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, v, 16986391)
	a = m.M
	b = j
	goto a
g:
	k = Fn2105(m, l0)
	a = m.M
	if k == 0 {
		w = *(*int32)(unsafe.Add(a, _consts[15]))
		x = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = x
		y = Fn4103(m, w, 16964383, d)
		a = m.M
		b = -1
		goto a
	}
	z = Fn1870(m, k, 16918581, f)
	a = m.M
	b = z
	goto a
}
func Fn6129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, d, g, n, b, h, o, i, e, j, f int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = 6
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(l)
	d = c + 14
	g = 1
	if d == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f = n*24 + 20268852
a:
	m.G0 = c + 16
	return f
c:
	b = Fn2372(m, 18)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20154224
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = h + 1
e:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(o)
	e = b
f:
	if d == 0 {
		j = e
		goto b
	}
	base.MemoryCopy(m, e+16, d, g)
	f = e
	goto a
b:
	f = j
	goto a
d:
	i = Fn4137(m)
	a = m.M
	if i != 0 {
		e = i
		goto f
	}
	j = 0
	goto b
}
func Fn6133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, d, g, n, b, h, o, i, e, j, f int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = 31
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(l)
	d = c + 14
	g = 1
	if d == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f = n*24 + 20268852
a:
	m.G0 = c + 16
	return f
c:
	b = Fn2372(m, 18)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20154224
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = h + 1
e:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(o)
	e = b
f:
	if d == 0 {
		j = e
		goto b
	}
	base.MemoryCopy(m, e+16, d, g)
	f = e
	goto a
b:
	f = j
	goto a
d:
	i = Fn4137(m)
	a = m.M
	if i != 0 {
		e = i
		goto f
	}
	j = 0
	goto b
}
func Fn6139(m *base.Module, l0 int32) int32 {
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
	Fn12725(m, f)
	a = m.M
	Fn12725(m, e)
	a = m.M
	Fn12725(m, d)
	a = m.M
	Fn12725(m, b)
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
	Fn12725(m, i)
	a = m.M
	Fn12725(m, h)
	a = m.M
	Fn12725(m, g)
	a = m.M
	Fn12725(m, b)
	a = m.M
	goto b
	goto b
}
func Fn6187(m *base.Module, l0 int32) int32 {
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
	Fn2994(m, e)
	a = m.M
	j = Fn3065(m, e, 16998136, b)
	a = m.M
	if -1 < j {
		k = Fn3011(m, c+12)
		a = m.M
		f = k
	} else {
		Fn2998(m, c+12)
		a = m.M
		f = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return f
}
func Fn6191(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4610(m, e)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	w = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	k = Fn8232(m, v, c, w)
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
	Fn4611(m, e)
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
	C = *(*int32)(unsafe.Add(a, _consts[87]))
	D = Fn4103(m, C, 16787032, h)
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
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, F, 16907759)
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
	B = Fn4137(m)
	a = m.M
	goto b
m:
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, A, 16954925)
	a = m.M
	goto b
l:
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, z, 16898950)
	a = m.M
	goto b
k:
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, y, 16891659)
	a = m.M
	goto b
p:
	if c == 0 {
		goto q
	}
	if b == 1 {
		G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		f = G*24 + 20268852
		goto a
	}
q:
	if b == 0 {
		f = 20268832
		goto a
	}
	if !(uint32(b) < 2147483631) {
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, I, 16928966)
		a = m.M
		f = H
		goto a
	}
	d = Fn2372(m, b+17)
	a = m.M
	if d == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20154224
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < q {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = q + 1
s:
	Fn2197(m, d)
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
	r = Fn4137(m)
	a = m.M
	if r != 0 {
		g = r
		goto t
	}
	l = 0
	goto c
}
func Fn6193(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4610(m, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	j = Fn8232(m, I, e, J)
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
	Fn4611(m, b)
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
	Q = *(*int32)(unsafe.Add(a, _consts[87]))
	R = Fn4103(m, Q, 16787032, g)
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
	S = Fn4137(m)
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
	P = Fn4137(m)
	a = m.M
	goto a
m:
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, O, 16954925)
	a = m.M
	goto a
l:
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, N, 16898950)
	a = m.M
	goto a
k:
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, L, 16891659)
	a = m.M
	goto a
p:
	f = Fn3042(m, c<<1, 127)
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
	ae = *(*int32)(unsafe.Add(a, _consts[156]))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e+D))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(E)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, _consts[156]))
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
	V = *(*int32)(unsafe.Add(a, _consts[156]))
	w = e + l
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	n = 4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(x)>>(uint(n)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(W)
	y = 1
	X = *(*int32)(unsafe.Add(a, _consts[156]))
	z = 15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+x&z))))
	*(*uint8)(unsafe.Add(a, uint32(d+y))) = uint8(Y)
	A = 2
	Z = *(*int32)(unsafe.Add(a, _consts[156]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(w+y))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(B)>>(uint(n)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(d+A))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, _consts[156]))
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
func Fn6194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, h, i, b, e, j, k, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = 12
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = b + d
	Fn2994(m, e)
	a = m.M
	j = Fn3065(m, e, 16970242, c)
	a = m.M
	if -1 < j {
		k = Fn3011(m, b+12)
		a = m.M
		f = k
	} else {
		Fn2998(m, b+12)
		a = m.M
		f = 0
	}
	m.G0 = b + 48
	m.G0 = c + 16
	return f
}
func Fn6258(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, a, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0+52)))
	c = *(*int32)(unsafe.Add(b, uint32(e+(l1-20453904)>>3)))
	if c != 0 {
		a = c
	} else {
		a = 20198636
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn6275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, p, c, d, q, h, r, i, j, e, f, s, g int32
	var t, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn1653(m, l1, b+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		c = n
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, p, 16791302)
	a = m.M
	c = -1
b:
	m.G0 = b + 16
	if c != -1 {
		j = c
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
		k = d
		goto e
	}
	j = -1
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = 0
	if e == f {
		g = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+520)))
	if (s+-1)&-3 == 0 {
		g = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+532))) = j
	g = 1
a:
	t = Fn1648(m, g)
	a = m.M
	k = t
e:
	return k
}
func Fn6281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b, g int32
	c = 0
	d = Fn2163(m, l1)
	a = m.M
	if d < c {
		g = c
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		f = 0
		b = base.B2i32(d != f)
		if base.B2i32(e != f)&base.B2i32(uint32(b) < 2) != 1 {
		} else {
			*(*uint8)(unsafe.Add(a, uint32(e+56))) = uint8(b)
		}
		*(*uint8)(unsafe.Add(a, uint32(l0+44))) = uint8(b)
		g = 20198636
	}
	return g
}
func Fn6296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, c, e int32
	if l1 != 0 {
		b = Fn2163(m, l1)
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
	d = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn4116(m, d, 16912885)
	a = m.M
	return -1
}
func Fn6298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b int32
	if l1 != 0 {
		b = Fn2163(m, l1)
		a = m.M
		if 0 <= b {
			*(*int32)(unsafe.Add(a, uint32(l0+16))) = b
			return 0
		}
		return -1
	}
	c = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn4116(m, c, 16912885)
	a = m.M
	return -1
}
func Fn6300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b int32
	if l1 != 0 {
		b = Fn2163(m, l1)
		a = m.M
		if 0 <= b {
			*(*int32)(unsafe.Add(a, uint32(l0+20))) = b
			return 0
		}
		return -1
	}
	c = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn4116(m, c, 16912885)
	a = m.M
	return -1
}
func Fn6330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	if uint32(l2+-1) < 2 {
		goto a
	}
	c = Fn4245(m, 16897848, l2, 1, 2)
	a = m.M
	if c == 0 {
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		b = 20198636
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = e
b:
	f = Fn6331(m, l0, d, b)
	a = m.M
	return f
}
func Fn6332(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if c != 0 {
		a = c
	} else {
		a = 20198636
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn6345(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, e, p, g, h, c, i, j, d, k, l, n, o, q int32
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	b = Fn3052(m, 17017958)
	a = m.M
	if b != 0 {
		goto d
	}
	n = -1
e:
	if !(0 <= n) {
		return -1
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if q == 0 {
		goto b
	}
	return 1
d:
	e = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	if f != 0 {
		goto f
	}
	g = p
g:
	h = 0
	c = Fn3416(m, b, g, 1, h, h)
	a = m.M
	if c != 0 {
		goto h
	}
	d = -1
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	n = d
	goto e
h:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		d = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		d = e
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = e
	goto a
f:
	g = f
	goto g
b:
	return 0
}
func Fn6361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, r, 16805648)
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
	e = 16917258
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = Fn4103(m, w, e, c)
	a = m.M
	f = v
g:
	m.G0 = c + 16
	z = *(*int32)(unsafe.Add(a, uint32(f+56)))
	A = 20198636
	g = 0
	b = Fn4220(m, z)
	a = m.M
	if b == g {
		n = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[147]))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = h + 1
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
	j = Fn2362(m, 64)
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
	Fn2144(m, b)
	a = m.M
c:
	B = Fn4137(m)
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
	e = 16923433
	goto f
b:
	o = n
	goto k
j:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 34359738368
	Fn4215(m, b)
	a = m.M
	n = b
	goto b
}
func Fn6367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, c, j, k int32
	_ = j
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if e&32 != 0 {
		k = Fn6368(m, l0, l1)
		a = m.M
		return k
	}
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 != 20198636 {
		h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		i = *(*int32)(unsafe.Add(a, uint32(h+12)))
		c = i
	} else {
		c = 16920033
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16798665
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16963544
	j = Fn4103(m, g, 16847981, b)
	a = m.M
	m.G0 = b + 16
	return 0
}
func Fn6403(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2994(m, d)
	a = m.M
	h = Fn3065(m, d, 16956729, b)
	a = m.M
	if -1 < h {
		i = Fn3011(m, c+12)
		a = m.M
		e = i
	} else {
		Fn2998(m, c+12)
		a = m.M
		e = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return e
}
func Fn6408(m *base.Module, l0 int32) {
	a := m.M
	var h, d, k, e, f, l, b, n, o, c, g, i, j int32
	h = 16960329
	d = 16800297
	if l0 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 20155396 {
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
	l = Fn12679(m, h, f)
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
	Fn2144(m, g)
	a = m.M
d:
	Fn2365(m, c)
	a = m.M
	return
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, o, b)
	a = m.M
	c = n
	goto c
b:
	b = 16921896
	goto a
e:
	if h == f {
		c = e
		goto c
	}
	goto b
	goto b
}
func Fn6419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn6425(m *base.Module, l0 int32) {
	a := m.M
	var h, d, k, e, f, l, b, n, o, c, g, i, j int32
	h = 16960329
	d = 16800297
	if l0 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 20155396 {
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
	l = Fn12679(m, h, f)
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
	Fn2144(m, g)
	a = m.M
d:
	Fn2365(m, c)
	a = m.M
	return
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, o, b)
	a = m.M
	c = n
	goto c
b:
	b = 16921896
	goto a
e:
	if h == f {
		c = e
		goto c
	}
	goto b
	goto b
}
func Fn6433(m *base.Module, l0 int32) {
	a := m.M
	var h, d, k, e, f, l, b, n, o, c, g, i, j int32
	h = 16960329
	d = 16800297
	if l0 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 20155396 {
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
	l = Fn12679(m, h, f)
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
	Fn2144(m, g)
	a = m.M
d:
	Fn2365(m, c)
	a = m.M
	return
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, o, b)
	a = m.M
	c = n
	goto c
b:
	b = 16921896
	goto a
e:
	if h == f {
		c = e
		goto c
	}
	goto b
	goto b
}
func Fn6442(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, l, n, b, d, I, J, o, i, p, K, L, q, r, s, t int32
	var u, v, e, j, w, x, c, f, N, O, y, k, z, P, Q, A int32
	var B, C, D, E, F, g, G, H int32
	h = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	n = l + 16
	b = Fn4395(m, 16864592)
	a = m.M
	if b == 0 {
		e = h
		goto a
	}
	d = Fn2166(m, b, 16999404)
	a = m.M
	if d == 0 {
		goto g
	}
	I = Fn879(m, d, 16874846)
	a = m.M
	if I != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, J, 17015073)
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
	c = Fn4395(m, 16864592)
	a = m.M
	if c == w {
		g = j
		goto b
	}
	f = Fn2166(m, c, 17002192)
	a = m.M
	if f == 0 {
		goto j
	}
	N = Fn879(m, f, 16874846)
	a = m.M
	if N != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, O, 17015073)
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
	Fn2144(m, b)
	a = m.M
	e = v
	goto a
h:
	K = Fn880(m, d, 16874846)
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
	Fn2144(m, d)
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
	Fn2144(m, c)
	a = m.M
	g = F
	goto b
k:
	P = Fn880(m, f, 16874846)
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
	Fn2144(m, f)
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
func Fn6446(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, l, n, b, d, I, J, o, i, p, K, L, q, r, s, t int32
	var u, v, e, j, w, x, c, f, N, O, y, k, z, P, Q, A int32
	var B, C, D, E, F, g, G, H int32
	h = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	n = l + 24
	b = Fn4395(m, 16874607)
	a = m.M
	if b == 0 {
		e = h
		goto a
	}
	d = Fn2166(m, b, 16877919)
	a = m.M
	if d == 0 {
		goto g
	}
	I = Fn879(m, d, 16874846)
	a = m.M
	if I != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, J, 17015073)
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
	c = Fn4395(m, 16874607)
	a = m.M
	if c == w {
		g = j
		goto b
	}
	f = Fn2166(m, c, 16999543)
	a = m.M
	if f == 0 {
		goto j
	}
	N = Fn879(m, f, 16874846)
	a = m.M
	if N != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, O, 17015073)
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
	Fn2144(m, b)
	a = m.M
	e = v
	goto a
h:
	K = Fn880(m, d, 16874846)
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
	Fn2144(m, d)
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
	Fn2144(m, c)
	a = m.M
	g = F
	goto b
k:
	P = Fn880(m, f, 16874846)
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
	Fn2144(m, f)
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
func Fn6449(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6451(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, l, n, b, d, I, J, o, i, p, K, L, q, r, s, t int32
	var u, v, e, j, w, x, c, f, N, O, y, k, z, P, Q, A int32
	var B, C, D, E, F, g, G, H int32
	h = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	n = l + 24
	b = Fn4395(m, 16874607)
	a = m.M
	if b == 0 {
		e = h
		goto a
	}
	d = Fn2166(m, b, 16877919)
	a = m.M
	if d == 0 {
		goto g
	}
	I = Fn879(m, d, 16874846)
	a = m.M
	if I != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, J, 17015073)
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
	c = Fn4395(m, 16874607)
	a = m.M
	if c == w {
		g = j
		goto b
	}
	f = Fn2166(m, c, 17001813)
	a = m.M
	if f == 0 {
		goto j
	}
	N = Fn879(m, f, 16874846)
	a = m.M
	if N != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, O, 17015073)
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
	Fn2144(m, b)
	a = m.M
	e = v
	goto a
h:
	K = Fn880(m, d, 16874846)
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
	Fn2144(m, d)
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
	Fn2144(m, c)
	a = m.M
	g = F
	goto b
k:
	P = Fn880(m, f, 16874846)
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
	Fn2144(m, f)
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
func Fn6454(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, l, n, b, d, I, J, o, i, p, K, L, q, r, s, t int32
	var u, v, e, j, w, x, c, f, N, O, y, k, z, P, Q, A int32
	var B, C, D, E, F, g, G, H int32
	h = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	n = l + 60
	b = Fn4395(m, 16890195)
	a = m.M
	if b == 0 {
		e = h
		goto a
	}
	d = Fn2166(m, b, 16877936)
	a = m.M
	if d == 0 {
		goto g
	}
	I = Fn879(m, d, 16874846)
	a = m.M
	if I != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, J, 17015073)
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
	c = Fn4395(m, 16890195)
	a = m.M
	if c == w {
		g = j
		goto b
	}
	f = Fn2166(m, c, 17001800)
	a = m.M
	if f == 0 {
		goto j
	}
	N = Fn879(m, f, 16874846)
	a = m.M
	if N != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, O, 17015073)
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
	Fn2144(m, b)
	a = m.M
	e = v
	goto a
h:
	K = Fn880(m, d, 16874846)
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
	Fn2144(m, d)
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
	Fn2144(m, c)
	a = m.M
	g = F
	goto b
k:
	P = Fn880(m, f, 16874846)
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
	Fn2144(m, f)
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
func Fn6476(m *base.Module, l0 int32) {
	a := m.M
	var h, d, k, e, f, l, b, n, o, c, g, i, j int32
	h = 16960329
	d = 16800297
	if l0 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 20155396 {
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
	l = Fn12679(m, h, f)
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
	Fn2144(m, g)
	a = m.M
d:
	Fn2365(m, c)
	a = m.M
	return
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, o, b)
	a = m.M
	c = n
	goto c
b:
	b = 16921896
	goto a
e:
	if h == f {
		c = e
		goto c
	}
	goto b
	goto b
}
func Fn6492(m *base.Module, l0 int32) {
	a := m.M
	var h, d, k, e, f, l, b, n, o, c, g, i, j int32
	h = 16960329
	d = 16800297
	if l0 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 20155396 {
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
	l = Fn12679(m, h, f)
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
	Fn2144(m, g)
	a = m.M
d:
	Fn2365(m, c)
	a = m.M
	return
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, o, b)
	a = m.M
	c = n
	goto c
b:
	b = 16921896
	goto a
e:
	if h == f {
		c = e
		goto c
	}
	goto b
	goto b
}
func Fn6503(m *base.Module, l0 int32) {
	a := m.M
	var h, d, k, e, f, l, b, n, o, c, g, i, j int32
	h = 16960329
	d = 16800297
	if l0 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 20155396 {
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
	l = Fn12679(m, h, f)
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
	Fn2144(m, g)
	a = m.M
d:
	Fn2365(m, c)
	a = m.M
	return
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, o, b)
	a = m.M
	c = n
	goto c
b:
	b = 16921896
	goto a
e:
	if h == f {
		c = e
		goto c
	}
	goto b
	goto b
}
func Fn6516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6517(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0+20)))
	if a == 0 {
		goto a
	}
	if base.B2i32(a != 0)&base.B2i32(uint32(a) < 4) != 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn6533(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[157])))
	f = Fn12685(m, e)
	a = m.M
	if -1 < f {
		goto c
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, k, 16900328)
	a = m.M
	h = j
d:
	i = h
	goto a
c:
	g = 0
	l = Fn3050(m, e, f, 1, g, g)
	a = m.M
	h = l
	goto d
}
func Fn6536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0+20)))
	if a == 0 {
		goto a
	}
	if base.B2i32(a != 0)&base.B2i32(uint32(a) < 4) != 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn6542(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = 20198636
b:
	return d
}
func Fn6551(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = 20198636
b:
	return d
}
func Fn6591(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		a = 8
		d = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(l0)>>(uint(a)%32)))+uint32(_consts[158]))))
		e = int32(*(*uint8)(unsafe.Add(c, uint32(d<<(uint(a)%32)|l0&255)+uint32(_consts[159]))))
		b = e
	}
	return b<<4 + 18940960
}
func Fn6593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6595(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, d, h, b, e, i, j, f int32
	var k int64
	g = m.G0
	c = g - 16
	m.G0 = c
	d = 12
	k = *(*int64)(unsafe.Add(a, uint32(l0+d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = b + d
	Fn2994(m, e)
	a = m.M
	i = Fn3065(m, e, 16998372, c)
	a = m.M
	if -1 < i {
		j = Fn3011(m, b+12)
		a = m.M
		f = j
	} else {
		Fn2998(m, b+12)
		a = m.M
		f = 0
	}
	m.G0 = b + 48
	m.G0 = c + 16
	return f
}
func Fn6598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6599(m *base.Module, l0 int32) {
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
		y = *(*int32)(unsafe.Add(a, _consts[9]))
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
		F = *(*int32)(unsafe.Add(a, _consts[9]))
		q = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	r = H + 3752
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = s + -1
	}
	Fn2375(m, l0+(k<<17>>31-base.B2i32(k&24 != 0))<<3)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
	} else {
		u = t + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = u
		if u != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn6622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, g, p, q, f, r, h, s, i, j, t, c, u, k, v int32
	var w, d, l, n, e int32
	_ = w
	o = m.G0
	b = o - 16
	m.G0 = b
	g = Fn1653(m, l1, b+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, q, 16900847)
	a = m.M
b:
	m.G0 = b + 16
	if g != -1 {
		goto c
	}
	f = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
	u = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	k = Fn12311(m, g, 6, c)
	a = m.M
	Fn4273(m, u)
	a = m.M
	if -1 < k {
		d = k
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[155]))
	w = Fn4141(m, v)
	a = m.M
	d = -1
e:
	m.G0 = c + 16
	if d == -1 {
		e = j
		goto a
	}
	l = Fn1648(m, d)
	a = m.M
	if l != 0 {
		e = l
		goto a
	}
	Fn12440(m)
	a = m.M
	n = Fn12344(m, d)
	a = m.M
	if n != 0 {
		goto f
	}
g:
	e = 0
a:
	return e
f:
	*(*int32)(unsafe.Add(a, _consts[29])) = n
	goto g
}
func Fn6623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, w, f, o, x, y, j, p, q, c, z, g, h, A, B, d int32
	var C, r, i, s, b, D, t, k, l, u, e, v int32
	_, _ = C, D
	n = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	o = Fn1665(m, l1, f+14, 2, 31)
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
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, y, 16803555)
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
	e = c<<4 + 20252432
a:
	v = e
	goto d
e:
	if 1073741823 < uint32(c) {
		goto f
	}
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if h == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = B + -1
	Fn2197(m, h)
	a = m.M
	i = h
h:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c
	s = 8
	*(*int32)(unsafe.Add(a, uint32(i+s))) = s
	e = i
	goto a
f:
	b = Fn2372(m, 20)
	a = m.M
	if b != 0 {
		goto i
	}
	D = Fn4137(m)
	a = m.M
	e = 0
	goto a
g:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		C = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = r + 1
j:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20189268
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = t + 1
k:
	Fn2197(m, b)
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
func Fn6624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, w, f, p, x, y, j, k, q, c, z, g, h, A, B, d int32
	var C, r, i, s, b, D, t, l, n, u, e, v int32
	_, _ = C, D
	o = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	p = Fn1665(m, l1, f+12, 4, 31)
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
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, y, 16803672)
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
	e = c<<4 + 20252432
a:
	v = e
	goto d
e:
	if 1073741823 < uint32(c) {
		goto f
	}
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if h == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = B + -1
	Fn2197(m, h)
	a = m.M
	i = h
h:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c
	s = 8
	*(*int32)(unsafe.Add(a, uint32(i+s))) = s
	e = i
	goto a
f:
	b = Fn2372(m, 20)
	a = m.M
	if b != 0 {
		goto i
	}
	D = Fn4137(m)
	a = m.M
	e = 0
	goto a
g:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		C = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = r + 1
j:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20189268
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = t + 1
k:
	Fn2197(m, b)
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
func Fn6625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, w, f, o, x, y, j, p, q, c, z, g, h, A, B, d int32
	var C, r, i, s, b, D, t, k, l, u, e, v int32
	_, _ = C, D
	n = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	o = Fn1665(m, l1, f+14, 2, 31)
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
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, y, 16803555)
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
	e = c<<4 + 20252432
a:
	v = e
	goto d
e:
	if 1073741823 < uint32(c) {
		goto f
	}
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if h == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = B + -1
	Fn2197(m, h)
	a = m.M
	i = h
h:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c
	s = 8
	*(*int32)(unsafe.Add(a, uint32(i+s))) = s
	e = i
	goto a
f:
	b = Fn2372(m, 20)
	a = m.M
	if b != 0 {
		goto i
	}
	D = Fn4137(m)
	a = m.M
	e = 0
	goto a
g:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		C = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = r + 1
j:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20189268
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = t + 1
k:
	Fn2197(m, b)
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
func Fn6626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, w, f, p, x, y, j, k, q, c, z, g, h, A, B, d int32
	var C, r, i, s, b, D, t, l, n, u, e, v int32
	_, _ = C, D
	o = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	p = Fn1665(m, l1, f+12, 4, 31)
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
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, y, 16803672)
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
	e = c<<4 + 20252432
a:
	v = e
	goto d
e:
	if 1073741823 < uint32(c) {
		goto f
	}
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if h == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = B + -1
	Fn2197(m, h)
	a = m.M
	i = h
h:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c
	s = 8
	*(*int32)(unsafe.Add(a, uint32(i+s))) = s
	e = i
	goto a
f:
	b = Fn2372(m, 20)
	a = m.M
	if b != 0 {
		goto i
	}
	D = Fn4137(m)
	a = m.M
	e = 0
	goto a
g:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		C = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = r + 1
j:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	i = d
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20189268
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = t + 1
k:
	Fn2197(m, b)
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
func Fn6638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, k, d, e, l, b, n, o, f, h, i, j int32
	g = 16987733
	c = 16800297
	if l0 == 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 20155396 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e == 0 {
		goto d
	}
	l = Fn12679(m, g, e)
	a = m.M
	if l != 0 {
		goto b
	}
	f = d
c:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto e
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		j = i
		goto f
	}
e:
	j = 0
f:
	return j
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, o, b)
	a = m.M
	f = n
	goto c
b:
	b = 16921896
	goto a
d:
	if g == e {
		f = d
		goto c
	}
	goto b
	goto b
}
func Fn6639(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, e, k, f, g, l, b, n, o, c, d, i, j int32
	h = 16987733
	e = 16800297
	if l0 == 0 {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 20155396 {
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
	l = Fn12679(m, h, g)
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
	Fn2144(m, d)
	a = m.M
c:
	return 0
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, o, b)
	a = m.M
	c = n
	goto d
b:
	b = 16921896
	goto a
e:
	if h == g {
		c = f
		goto d
	}
	goto b
	goto b
}
func Fn6643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		*(*int32)(unsafe.Add(b, uint32(a+24))) = 3250
		*(*int64)(unsafe.Add(b, uint32(a+32))) = base.I64_extend_i32_s(d) * 1000000000
	}
	return a
}
func Fn6653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, i, e, j, f, k, b, g, l, c int32
	d = 8
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 4
	j = *(*int32)(unsafe.Add(a, uint32(l1+e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	k = m.G0
	b = k - 16
	m.G0 = b
	if uint32(f) < uint32(e) {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
		g = Fn12376(m, h, b+8, 1, f, b+4, b+2)
		a = m.M
		if g == 0 {
			l = *(*int32)(unsafe.Add(a, uint32(b)+4))
			c = l
		} else {
			*(*int32)(unsafe.Add(a, _consts[29])) = g
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[29])) = 58
		c = -1
	}
	m.G0 = b + 16
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = c
	return int32(uint32(c^-1) >> 31)
}
func Fn6656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, i, j, k, b, e, f, l, c int32
	d = 8
	g = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	k = m.G0
	b = k - 16
	m.G0 = b
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
		e = 0
		f = Fn12377(m, g, b+8, 1, e, b+4)
		a = m.M
		if f == e {
			l = *(*int32)(unsafe.Add(a, uint32(b)+4))
			c = l
		} else {
			*(*int32)(unsafe.Add(a, _consts[29])) = f
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[29])) = 58
		c = -1
	}
	m.G0 = b + 16
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = c
	return int32(uint32(c^-1) >> 31)
}
func Fn6658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, p, b, h, q, i, d, j, k, r, s, t, u int32
	var l, n, o int32
	_ = u
	e = 0
	c = Fn2163(m, l1)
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
	h = Fn4272(m)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	i = -1
	d = Fn12311(m, q, 3, b+16)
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
	s = Fn12311(m, r, 4, b)
	a = m.M
	if s == -1 {
		goto a
	}
g:
	Fn4273(m, h)
	a = m.M
	l = 0
h:
	m.G0 = b + 32
	if l == -1 {
		goto i
	}
	n = 20198636
j:
	o = n
b:
	return o
c:
	f = -1
	goto d
a:
	Fn4273(m, h)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[155]))
	u = Fn4141(m, t)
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
func Fn6671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f int32
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn4116(m, f, 16873912)
	a = m.M
	goto b
}
func Fn6672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, c int32
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	a = *(*int32)(unsafe.Add(b, uint32(d+804)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20198636
}
func Fn6693(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20198636
}
func Fn6703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6704(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6710(m *base.Module, l0 int32, l1 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 20198636
}
func Fn6713(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, o, c, p, d, q, i, j, e, k, l, r, f, s, n int32
	var t, u, v, w, g, x, y, z, A, B, C int32
	_ = w
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = 20463968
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
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = Fn4103(m, v, 16923199, c)
	a = m.M
	g = u
b:
	m.G0 = c + 16
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[87]))
		Fn4116(m, z, 17016601)
		a = m.M
		return y
	}
	A = *(*int32)(unsafe.Add(a, uint32(g+12)))
	B = *(*int32)(unsafe.Add(a, uint32(A+40)))
	C = Fn862(m, B, l0)
	a = m.M
	return C
}
func Fn6733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20198636
}
func Fn6737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, o, c, p, f, q, g, h, d, i, j, r, k, s, l int32
	var t, u, v, w, x, y, z, n int32
	_ = v
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = 20463968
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
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = Fn4103(m, u, 16923199, c)
	a = m.M
b:
	m.G0 = c + 16
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if w == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[87]))
		Fn4116(m, y, 17016601)
		a = m.M
		return x
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+58))))
	if z&1 != 0 {
		goto f
	}
	n = 20150632
g:
	return n
f:
	n = 20150616
	goto g
}
func Fn6739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, f, a, e, c int32
	d = 20198636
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
func Fn6740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+40)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20198636
}
func Fn6754(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1648(m, d)
	a = m.M
	return i
}
func Fn6760(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20198636
}
func Fn6761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+76)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20198636
}
func Fn6765(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20198636
}
func Fn6766(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+64)))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
		}
		return a
	}
	return 20198636
}
func Fn6768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, d, e, t, u, i, b, j, k, l, n, f, o, v, p int32
	var w, c, q, r, s int32
	g = 0
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	if e == h {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = u + -1
	Fn2197(m, e)
	a = m.M
	b = e
b:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	j = *(*int32)(unsafe.Add(a, _consts[9]))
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
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[160]))) = c
	if c != 0 {
		goto d
	}
	r = 16952822
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	if c != 0 {
		goto f
	}
	s = 16795582
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.B2i32(c == 0)
	return
h:
	c = h
	goto c
a:
	i = Fn4220(m, 20187664)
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
func Fn6841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, g, h, f int32
	_ = h
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, b)
	a = m.M
	d = Fn12373(m)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, _consts[29])) = d
		e = -1
	} else {
		e = 0
	}
	if b != 0 {
		Fn4781(m, b)
		a = m.M
		if -1 < e {
			f = 20198636
		} else {
			c = 0
			g = *(*int32)(unsafe.Add(a, _consts[155]))
			h = Fn4139(m, g, c, c)
			a = m.M
			f = c
		}
		return f
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, q, r, d, f, s, g, t, h, i, u, c, v, j int32
	var w, x, e, k, y, l, z, n, A int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = Fn1653(m, l1, b+12)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		d = p
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, r, 16791302)
	a = m.M
	d = -1
b:
	m.G0 = b + 16
	if d != -1 {
		i = d
		goto a
	}
	f = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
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
	v = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	j = Fn12311(m, i, 6, c)
	a = m.M
	Fn4273(m, v)
	a = m.M
	if -1 < j {
		e = j
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[155]))
	x = Fn4141(m, w)
	a = m.M
	e = -1
d:
	m.G0 = c + 16
	if e != -1 {
		goto e
	}
	k = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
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
	A = Fn1648(m, e)
	a = m.M
	return A
}
func Fn6864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, g, c, l, n, d, e, h, f, i, j int32
	b = 0
	k = m.G0
	g = 16
	c = k - g
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	n = Fn5018(m, l, 16786464, b, b)
	a = m.M
	m.G0 = c + g
	if n < 0 {
		return b
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = d
	Fn12408(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = d
	if e == d {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(e)))
		if h == 0 {
		} else {
			f = e + 4
			i = h
			for {
				Fn12455(m, i, 0)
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
	return 20198636
}
func Fn6877(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, h, e, c, f, a, g, i int32
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	if d != 0 {
		goto c
	}
	Fn4734(m, 16905253, 17037819)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = Fn1648(m, g)
	b = m.M
	return i
d:
	e = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[152])))
	if 0 < e {
		g = e
		goto b
	}
	c = int32(*(*int16)(unsafe.Add(b, _consts[162])))
	if c != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[29])) = 28
	a = -1
a:
	if 1 <= a {
		g = a
		goto b
	}
	return 20198636
c:
	h = *(*int32)(unsafe.Add(b, uint32(d+8)))
	goto d
e:
	if -2 < c {
		goto f
	}
	switch c&255 + -1 {
	case 0:
		f = 200809
		goto g
	case 1:
		goto h
	default:
	case 3:
		goto i
	case 5, 6:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	}
f:
	f = c
g:
	a = f
	goto a
k:
	a = 0
	goto a
j:
	a = 1
	goto a
l:
	a = 2147483647
	goto a
i:
	a = 65536
	goto a
h:
	a = 131072
	goto a
}
func Fn6878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, d, f, u, g, v, h, i, w, c, j, k int32
	var x, y, e, l, z, n, A, o, p int32
	_ = y
	q = m.G0
	b = q - 16
	m.G0 = b
	r = Fn1653(m, l1, b+12)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		d = r
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, t, 16791302)
	a = m.M
	d = -1
b:
	m.G0 = b + 16
	if d != -1 {
		i = d
		goto a
	}
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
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
	k = Fn12311(m, i, 1, c)
	a = m.M
	if k != j {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[155]))
	y = Fn4141(m, x)
	a = m.M
	e = j
e:
	m.G0 = c + 16
	if e != -1 {
		goto f
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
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
	p = 20150632
i:
	return p
d:
	e = (k ^ -1) & 1
	goto e
h:
	p = 20150616
	goto i
}
func Fn6880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, d, f, u, g, v, h, i, w, c, j, k int32
	var x, y, e, l, z, n, A, o, p int32
	_ = y
	q = m.G0
	b = q - 16
	m.G0 = b
	r = Fn1653(m, l1, b+12)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		d = r
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, t, 16791302)
	a = m.M
	d = -1
b:
	m.G0 = b + 16
	if d != -1 {
		i = d
		goto a
	}
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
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
	k = Fn12311(m, i, 3, c)
	a = m.M
	if j < k {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[155]))
	y = Fn4141(m, x)
	a = m.M
	e = j
e:
	m.G0 = c + 16
	if e != -1 {
		goto f
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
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
	p = 20150632
i:
	return p
d:
	e = int32(uint32(k^-1)>>2) & 1
	goto e
h:
	p = 20150616
	goto i
}
func Fn6884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, d, h int32
	c = 0
	e = *(*int32)(unsafe.Add(a, _consts[163]))
	if e == c {
		d = c
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[163]))
	g = m.T0[f].(func(*base.Module) int32)(m)
	a = m.M
	if b != 0 {
		goto b
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = Fn1648(m, d)
	a = m.M
	return h
c:
	d = g
	goto a
b:
	Fn4781(m, b)
	a = m.M
	goto c
}
func Fn6899(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, b, d, i, j, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = b + 12
	Fn2994(m, d)
	a = m.M
	i = Fn3065(m, d, 16998910, c)
	a = m.M
	if -1 < i {
		j = Fn3011(m, b+12)
		a = m.M
		e = j
	} else {
		Fn2998(m, b+12)
		a = m.M
		e = 0
	}
	m.G0 = b + 48
	m.G0 = c + 16
	return e
}
func Fn6926(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, e, o, f, p, q, c, r, g, d, s, t, h, b int32
	var i, j, u int32
	_ = q
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = l0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	e = n + 88
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	q = Fn4139(m, p, f, f)
	a = m.M
	c = 0
	r = m.G0
	g = 16
	d = r - g
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	Fn4120(m, 16946619, c, c)
	a = m.M
	m.G0 = d + g
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = l
	return u
}
func Fn6929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, j, b, k, l, n, d, e, o, f, p, g, q, r int32
	var s int32
	if l2 == 2 {
		goto b
	}
	c = 2
	h = Fn4245(m, 16868349, l2, c, c)
	a = m.M
	if h == 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn1653(m, i, b+12)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l == 0 {
		d = k
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, n, 16791302)
	a = m.M
	d = -1
c:
	m.G0 = b + 16
	if d != -1 {
		goto d
	}
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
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
	r = *(*int32)(unsafe.Add(a, _consts[164]))
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, s, r, q)
	a = m.M
a:
	return 0
}
func Fn6959(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, a, f, g int32
	_ = g
	d = 0
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = 16921558
	f = *(*int32)(unsafe.Add(b, _consts[165]))
	g = Fn4103(m, f, 17039294, a)
	b = m.M
	m.G0 = a + c
	return d
}
func Fn6960(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, a, f, g int32
	_ = g
	d = 0
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = 16796775
	f = *(*int32)(unsafe.Add(b, _consts[165]))
	g = Fn4103(m, f, 17039294, a)
	b = m.M
	m.G0 = a + c
	return d
}
func Fn6961(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, a, f, g int32
	_ = g
	d = 0
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = 16788791
	f = *(*int32)(unsafe.Add(b, _consts[165]))
	g = Fn4103(m, f, 17039294, a)
	b = m.M
	m.G0 = a + c
	return d
}
func Fn6967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, e, f, s, d, g, b, h, t, i, u, v, j, w, x int32
	var k, l, y, z, n, A, B, o, p, c int32
	_, _ = x, B
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if q != 0 {
		goto d
	}
	e = 20198636
e:
	f = 16796775
	s = m.G0
	d = s - 48
	m.G0 = d
	g = 20198636
	if e == g {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	b = Fn869(m, e, f, 16985065, d+32)
	a = m.M
	if b != 20198636 {
		goto f
	}
	c = b
a:
	m.G0 = d + 48
	return c
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	e = r
	goto e
f:
	if b == 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h == 20474960 {
		goto g
	}
	t = Fn2627(m, h, 20474960)
	a = m.M
	if t == 0 {
		goto h
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if i != -1 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if u == 0 {
		goto j
	}
	c = b
	goto a
b:
	Fn2144(m, b)
	a = m.M
	c = 0
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	n = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = Fn4103(m, A, 17044639, d+16)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = n
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		c = n
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	j = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = Fn4103(m, w, 16980265, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = j
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		goto b
	}
	c = j
	goto a
i:
	if uint32(i+-1) <= 4294967293 {
		goto c
	}
	c = b
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if v < 1 {
		goto c
	}
	c = b
	goto a
}
func Fn6968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, e, f, s, d, g, b, h, t, i, u, v, j, w, x int32
	var k, l, y, z, n, A, B, o, p, c int32
	_, _ = x, B
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if q != 0 {
		goto d
	}
	e = 20198636
e:
	f = 16788791
	s = m.G0
	d = s - 48
	m.G0 = d
	g = 20198636
	if e == g {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	b = Fn869(m, e, f, 16985065, d+32)
	a = m.M
	if b != 20198636 {
		goto f
	}
	c = b
a:
	m.G0 = d + 48
	return c
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	e = r
	goto e
f:
	if b == 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h == 20474960 {
		goto g
	}
	t = Fn2627(m, h, 20474960)
	a = m.M
	if t == 0 {
		goto h
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if i != -1 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if u == 0 {
		goto j
	}
	c = b
	goto a
b:
	Fn2144(m, b)
	a = m.M
	c = 0
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	n = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = Fn4103(m, A, 17044639, d+16)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = n
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		c = n
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	j = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = Fn4103(m, w, 16980265, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = j
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		goto b
	}
	c = j
	goto a
i:
	if uint32(i+-1) <= 4294967293 {
		goto c
	}
	c = b
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if v < 1 {
		goto c
	}
	c = b
	goto a
}
func Fn6998(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn873(m, 20292492, a+12, -2147483647, 0)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn7007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, j, k, c, l, d, n, e, o, f, p, q, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn1653(m, l1, b+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == 0 {
		c = i
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, k, 16791302)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	if c == -1 {
		d = 0
		n = *(*int32)(unsafe.Add(a, _consts[0]))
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
			q = *(*int32)(unsafe.Add(a, _consts[7]))
			Fn4116(m, q, 17002497)
			a = m.M
			g = p
		}
		return g
	}
	l = Fn7008(m, l0, c)
	a = m.M
	return l
}
func Fn7038(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn873(m, 20292492, a+12, -2147483647, 0)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn7040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, e, f, d int32
	if l1 != 0 {
		c = 24
	} else {
		c = 20
	}
	b = Fn2372(m, c)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
		}
		Fn2197(m, b)
		a = m.M
		return b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn1132(m, e)
	a = m.M
	return f
}
func Fn7043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, e, g, f, s, d, b, h, t, i, u, v, j, w, x int32
	var k, l, y, z, n, A, B, o, p, c int32
	_, _ = x, B
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if q == 0 {
		e = 20198636
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = r
d:
	g = 16796775
	f = 20198636
	s = m.G0
	d = s - 48
	m.G0 = d
	if e == f {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	b = Fn869(m, e, g, 16985065, d+32)
	a = m.M
	if b != 20198636 {
		goto e
	}
	c = b
a:
	m.G0 = d + 48
	return c
e:
	if b == 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h == 20474960 {
		goto f
	}
	t = Fn2627(m, h, 20474960)
	a = m.M
	if t == 0 {
		goto g
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if i != -1 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if u == 0 {
		goto i
	}
	c = b
	goto a
b:
	Fn2144(m, b)
	a = m.M
	c = 0
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	n = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = Fn4103(m, A, 17044639, d+16)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = n
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		c = n
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	j = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = Fn4103(m, w, 16980265, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = j
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		goto b
	}
	c = j
	goto a
h:
	if uint32(i+-1) <= 4294967293 {
		goto c
	}
	c = b
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if v < 1 {
		goto c
	}
	c = b
	goto a
}
func Fn7052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, e, g, f, s, d, b, h, t, i, u, v, j, w, x int32
	var k, l, y, z, n, A, B, o, p, c int32
	_, _ = x, B
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if q == 0 {
		e = 20198636
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = r
d:
	g = 16788791
	f = 20198636
	s = m.G0
	d = s - 48
	m.G0 = d
	if e == f {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	b = Fn869(m, e, g, 16985065, d+32)
	a = m.M
	if b != 20198636 {
		goto e
	}
	c = b
a:
	m.G0 = d + 48
	return c
e:
	if b == 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h == 20474960 {
		goto f
	}
	t = Fn2627(m, h, 20474960)
	a = m.M
	if t == 0 {
		goto g
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if i != -1 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if u == 0 {
		goto i
	}
	c = b
	goto a
b:
	Fn2144(m, b)
	a = m.M
	c = 0
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	n = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = Fn4103(m, A, 17044639, d+16)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = n
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		c = n
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	j = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = Fn4103(m, w, 16980265, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = j
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		goto b
	}
	c = j
	goto a
h:
	if uint32(i+-1) <= 4294967293 {
		goto c
	}
	c = b
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if v < 1 {
		goto c
	}
	c = b
	goto a
}
func Fn7063(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, a, c int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0+12))))
	if d != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0+20)))
		a = e
	} else {
		a = 20198636
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
	}
	return a
}
func Fn7072(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, e, f, d int32
	if l1 != 0 {
		c = 28
	} else {
		c = 24
	}
	b = Fn2372(m, c)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
		}
		Fn2197(m, b)
		a = m.M
		return b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn1132(m, e)
	a = m.M
	return f
}
func Fn7087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	i = Fn6957(m, b, c, d, e<<8|f<<16|g, 20198636, h, 20476700)
	a = m.M
	return i
}
func Fn7108(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, a, c int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0+12))))
	if d != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0+24)))
		a = e
	} else {
		a = 20198636
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
	}
	return a
}
func Fn7129(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[166]))
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		if d != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[167]))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	d = f
b:
	return d
}
func Fn7174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, c, j, k int32
	_ = j
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if e&16 != 0 {
		k = Fn3143(m, l1)
		a = m.M
		return k
	}
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 != 20198636 {
		h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		i = *(*int32)(unsafe.Add(a, uint32(h+12)))
		c = i
	} else {
		c = 16920033
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16945447
	j = Fn4103(m, g, 16847981, b)
	a = m.M
	m.G0 = b + 16
	return 0
}
func Fn7198(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = Fn7197(m, l0)
	b = m.M
	if a != 0 {
		e = Fn7199(m, a, l1)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				Fn2144(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn7210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	}
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	f = Fn7208(m, l0, l1, e)
	a = m.M
	if f < c {
		d = c
	} else {
		d = 20198636
	}
	return d
}
func Fn7211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	}
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	f = Fn7212(m, l0, l1, e)
	a = m.M
	if f < c {
		d = c
	} else {
		d = 20198636
	}
	return d
}
func Fn7222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	}
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	f = Fn7208(m, l0, l1, e)
	a = m.M
	if f < c {
		d = c
	} else {
		d = 20198636
	}
	return d
}
func Fn7241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7242(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7250(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, d, e, f, k, c, g, l, n, h int32
	var o int64
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(j+12)))
	e = Fn12692(m, d, 46)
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
	Fn2994(m, g)
	a = m.M
	l = Fn3065(m, g, 17037484, b)
	a = m.M
	if -1 < l {
		n = Fn3011(m, c+12)
		a = m.M
		h = n
	} else {
		Fn2998(m, c+12)
		a = m.M
		h = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return h
}
func Fn7251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7252(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7256(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = 17038980
	k = m.G0
	b = k - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn4648(m, h, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			l = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
			if d != 1 {
				o = Fn4650(m, b+8, b+4, 0, d)
				a = m.M
				e = o
			} else {
				n = Fn4649(m, b+8, b+4)
				a = m.M
				e = n
			}
		} else {
			e = 20198636
		}
	}
	m.G0 = b + 16
	m.G0 = c + 16
	return e
}
func Fn7270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, e, i int32
	_ = i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(h+12)))
	d = Fn12692(m, c, 46)
	a = m.M
	if d != 0 {
		e = d + 1
	} else {
		e = c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = Fn4103(m, g, 16845640, b)
	a = m.M
	m.G0 = b + 16
	return 0
}
func Fn7276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7277(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7282(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == l {
		goto b
	}
	b = Fn2167(m, l0, 20298564)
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
	r = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, f, r, 16920368)
	a = m.M
	c = q
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	s = Fn2184(m, b)
	a = m.M
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = Fn4108(m, f, w, 16927714, e)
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
	Fn2144(m, b)
	a = m.M
	c = g
	goto a
e:
	y = Fn868(m, f, b, 16898002, d)
	a = m.M
	g = y
	goto f
}
func Fn7284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, c, e, f, h int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = Fn2158(m, l0, 20276560, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			if f != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	if d != 0 {
		if d < 1 {
		} else {
			h = *(*int32)(unsafe.Add(a, _consts[7]))
			Fn4116(m, h, 17015398)
			a = m.M
		}
		return 0
	}
	return 20198636
}
func Fn7292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, d, 16805856)
	a = m.M
	return c
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	g = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn4116(m, g, 16876015)
	a = m.M
	return 0
}
func Fn7295(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	e = Fn873(m, 20286208, a+12, -2147483647, 0)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn7307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7308(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, a, e int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0+152)))
	a = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, c)
	b = m.M
	if a == c {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a+8))) = -1
		*(*int64)(unsafe.Add(b, uint32(a+16))) = 0
		e = 176
		*(*uint8)(unsafe.Add(b, uint32(a+12))) = uint8(e)
	}
	return a
}
func Fn7314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, d, 16805915)
	a = m.M
	return c
a:
	e = Fn7313(m, l0, l1)
	a = m.M
	return e
}
func Fn7322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < d {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
		b = 1
		if int32(uint32(g)>>(uint(b)%32))&b != 0 {
			c = 20150616
		} else {
			c = 20150632
		}
		return c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, f, 16925711)
	a = m.M
	return e
}
func Fn7323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < c {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
		if int32(uint32(f)>>2)&1 != 0 {
			b = 20150616
		} else {
			b = 20150632
		}
		return b
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, e, 16925711)
	a = m.M
	return d
}
func Fn7325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, l, c, n, o, b, f, g, p, q, d, r, h, i int32
	e = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(-1 < j) {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, l, 16925711)
		a = m.M
		return k
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = m.G0
	b = o - 32
	m.G0 = b
	f = Fn12346(m, n, b+8)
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
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = d
	h = r
	goto b
d:
	if h != 0 {
		goto e
	}
	i = 20150632
f:
	return i
c:
	Fn4781(m, c)
	a = m.M
	goto d
e:
	i = 20150616
	goto f
}
func Fn7361(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn5021(m, j)
	a = m.M
	if n == -1 {
		goto c
	}
	b = n + i
b:
	if 1024 < uint32(b) {
		goto d
	}
	e = b<<4 + 20252432
a:
	return e
c:
	return 0
d:
	if 1073741823 < uint32(b) {
		goto e
	}
	u = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == u {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = w + -1
	Fn2197(m, g)
	a = m.M
	h = g
g:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	p = 8
	*(*int32)(unsafe.Add(a, uint32(h+p))) = p
	e = h
	goto a
e:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	y = Fn4137(m)
	a = m.M
	e = 0
	goto a
f:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		x = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = o + 1
i:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = q + 1
j:
	Fn2197(m, c)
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
func Fn7365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, d, 16806037)
	a = m.M
	return c
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	g = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn4116(m, g, 16899753)
	a = m.M
	return 0
}
func Fn7410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, k, r, s, b, t, f, g, u, v, d, w, l, h, n, c int32
	var x, o, i, j, p, e int32
	_, _ = w, x
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(q+16)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if r == 0 {
		b = k
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	b = s + k
b:
	if 1024 < uint32(b) {
		goto c
	}
	e = b<<4 + 20252432
a:
	return e
c:
	if 1073741823 < uint32(b) {
		goto d
	}
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == t {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = v + -1
	Fn2197(m, g)
	a = m.M
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	n = 8
	*(*int32)(unsafe.Add(a, uint32(h+n))) = n
	e = h
	goto a
d:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto g
	}
	x = Fn4137(m)
	a = m.M
	e = 0
	goto a
e:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		w = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = l + 1
h:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = o + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 16
	i = b
	j = c + 12
j:
	*(*int32)(unsafe.Add(a, uint32(j))) = i & 1073741823
	p = int32(uint32(i) >> 30)
	if p != 0 {
		i = p
		j = j + 4
		goto j
	}
	e = c
	goto a
}
func Fn7433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != 0 {
		e = Fn2167(m, b, 20286236)
		a = m.M
		return e
	}
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn4116(m, d, 16950080)
	a = m.M
	return c
}
func Fn7438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, d, 16806037)
	a = m.M
	return c
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	g = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn4116(m, g, 16899753)
	a = m.M
	return 0
}
func Fn7468(m *base.Module, l0 int32, l1 int32) {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	return
}
func Fn7505(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, f, 16801249)
	a = m.M
	return e
}
func Fn7527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f int32
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if 1 <= c {
		goto a
	}
	b = 16801249
b:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, f, b)
	a = m.M
	return e
c:
	return 20150616
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if d == 0 {
		goto c
	}
	b = 16925711
	goto b
}
func Fn7528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f int32
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if 1 <= c {
		goto a
	}
	b = 16801249
b:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, f, b)
	a = m.M
	return e
c:
	return 20150616
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if d == 0 {
		goto c
	}
	b = 16925711
	goto b
}
func Fn7529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f int32
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if 1 <= c {
		goto a
	}
	b = 16801249
b:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, f, b)
	a = m.M
	return e
c:
	return 20150616
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if d == 0 {
		goto c
	}
	b = 16925711
	goto b
}
func Fn7532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if 0 < c {
		f = int32(*(*int8)(unsafe.Add(a, uint32(l0+33))))
		if f != 0 {
			b = 20150616
		} else {
			b = 20150632
		}
		return b
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, e, 16801249)
	a = m.M
	return d
}
func Fn7534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f int32
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if 1 <= c {
		goto a
	}
	b = 16801249
b:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, f, b)
	a = m.M
	return e
c:
	return 20150632
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if d == 0 {
		goto c
	}
	b = 16925711
	goto b
}
func Fn7548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7616(m *base.Module, l0 int32) int32 {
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
func Fn7628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7632(m *base.Module, l0 int32) {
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
	S = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn2144(m, c)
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
	Fn2144(m, e)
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
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	J = ab + 3824
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + -1
k:
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	K = ad + 3752
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L < 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = L + -1
l:
	Fn2375(m, l0+(E<<17>>31-base.B2i32(E&24 != 0))<<3)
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
	Fn2144(m, f)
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
	Fn2144(m, b)
	a = m.M
	if D != 0 {
		b = D
		goto h
	}
	goto a
	goto a
}
func Fn7651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, o, p, b, q, d, r, g, s, h, i, t, j, u int32
	var k, e, v, f int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = Fn1653(m, l1, c+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		b = n
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, p, 16791302)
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
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))))
	e = q
a:
	v = Fn1648(m, e)
	a = m.M
	f = v
b:
	return f
d:
	d = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
	t = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn7652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, q, r, s, d, f, t, g, u, h, b, v, w, i, j int32
	var k, x, y, e, l, z, n, A, o, B int32
	p = m.G0
	c = p - 16
	m.G0 = c
	q = Fn1653(m, l1, c+12)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 0 {
		d = q
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, s, 16791302)
	a = m.M
	d = -1
b:
	m.G0 = c + 16
	if d != -1 {
		b = d
		goto a
	}
	f = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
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
	v = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[80]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<8|b&127<<1)+uint32(_consts[81]))))
	i = w
d:
	j = i << 4
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[82]))))
	if x&64 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(k&65535<<2)+uint32(_consts[170])))
	e = y
f:
	if e != -1 {
		goto g
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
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
	B = Fn1648(m, e)
	a = m.M
	return B
e:
	e = k + b
	goto f
}
func Fn7677(m *base.Module, l0 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn4116(m, e, 16920629)
	a = m.M
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn1132(m, c)
	a = m.M
	return
c:
	b = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn4116(m, b, 16954829)
	a = m.M
	return
}
func Fn7714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7715(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, d, f, b, g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(e+4)))
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(c+152)))
	b = m.T0[f].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if b == d {
	} else {
		g = 0
		*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(g)
	}
	return b
}
func Fn7737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, e, s, t, u, i, v, w, x, y, z, A, f, g, B, C int32
	var c, D, n, h, o, p, j, k, d int32
	var b, l, q int64
	_, _ = v, D
	r = m.G0
	e = r - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, _consts[108]))
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 1
	t = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if t != 0 {
		goto c
	}
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(u)
c:
	i = 20244208
	v = Fn12477(m, i)
	a = m.M
	w = Fn12478(m, i, 20130272)
	a = m.M
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = i
b:
	x = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	b = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	m.G0 = e + 16
	if b == 4294967295 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[87]))
		Fn4116(m, z, 16794529)
		a = m.M
		return y
	}
	if 1024 < uint64(b) {
		goto d
	}
	d = base.I32_wrap_i64(b)<<4 + 20252432
a:
	return d
d:
	if 1073741823 < uint64(b) {
		goto e
	}
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == A {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = C + -1
	Fn2197(m, g)
	a = m.M
	h = g
g:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = base.I32_wrap_i64(b)
	o = 8
	*(*int32)(unsafe.Add(a, uint32(h+o))) = o
	d = h
	goto a
e:
	if uint64(b) < 1152921504606846976 {
		goto h
	}
	p = 3
i:
	j = Fn1646(m, p)
	a = m.M
	if j != 0 {
		goto j
	}
	d = 0
	goto a
f:
	c = Fn2372(m, 16)
	a = m.M
	if c == 0 {
		D = Fn4137(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = n + 1
k:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	h = c
	goto g
j:
	l = b
	k = j + 12
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = base.I32_wrap_i64(l) & 1073741823
	q = int64(uint64(l) >> 30)
	if q != 0 {
		l = q
		k = k + 4
		goto l
	}
	d = j
	goto a
h:
	p = 2
	goto i
}
func Fn7766(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, d, f, a, k, g, h, i, l, n, j int32
	_ = k
	c = l0 + 8
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if e&1 == 0 {
		goto a
	}
	d = e
c:
	if d&2 == 0 {
		goto d
	}
	Fn4674(m, c, 1904, c)
	b = m.M
	i = 0
e:
	if -1 < i {
		j = 20198636
		goto f
	}
	l = 0
	n = *(*int32)(unsafe.Add(b, _consts[87]))
	Fn4116(m, n, 16896584)
	b = m.M
	j = l
f:
	return j
b:
	i = h
	goto e
a:
	h = -1
	goto b
d:
	f = 0
	a = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	k = base.B2i32(a == d&255)
	if a == d&255 {
		goto g
	}
	g = a
h:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(g)
	if a == d&255 {
		h = f
		goto b
	}
	if a&1 != 0 {
		d = a
		goto c
	}
	goto a
g:
	g = f
	goto h
}
func Fn7767(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, d, f, a, k, g, h, i, l, n, j int32
	_ = k
	c = l0 + 8
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if e&1 == 0 {
		goto a
	}
	d = e
c:
	if d&2 == 0 {
		goto d
	}
	Fn4674(m, c, 1904, c)
	b = m.M
	i = 0
e:
	if -1 < i {
		j = 20198636
		goto f
	}
	l = 0
	n = *(*int32)(unsafe.Add(b, _consts[87]))
	Fn4116(m, n, 16896584)
	b = m.M
	j = l
f:
	return j
b:
	i = h
	goto e
a:
	h = -1
	goto b
d:
	f = 0
	a = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	k = base.B2i32(a == d&255)
	if a == d&255 {
		goto g
	}
	g = a
h:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(g)
	if a == d&255 {
		h = f
		goto b
	}
	if a&1 != 0 {
		d = a
		goto c
	}
	goto a
g:
	g = f
	goto h
}
func Fn7770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, i, f, j, g, h, b int32
	c = 0
	d = Fn4595(m, l0+8, base.I64_extend_i32_s(int32(-1))*1000000000, 11)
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
	h = 20150632
e:
	b = h
a:
	return b
b:
	e = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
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
	h = 20150616
	goto e
}
func Fn7771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, c, f, d, g, b, l, h, i, j, n, o int32
	_ = l
	if l2 == 3 {
		goto c
	}
	e = 3
	k = Fn4245(m, 16964112, l2, e, e)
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
	Fn4674(m, c, 1904, c)
	a = m.M
	j = 0
f:
	if !(j <= -1) {
		return 20198636
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn4116(m, o, 16896584)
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
func Fn7776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, i, e, p, j, k, d, l, c, q, n, f, r, s int32
	var o int32
	var t, u int64
	_, _ = p, q
	b = l0 + 8
	t = Fn5114(m)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if t != u {
		f = -1
		goto a
	}
	g = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + -1
d:
	f = 0
a:
	if -1 < f {
		o = 20198636
		goto e
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn4116(m, s, 16896552)
	a = m.M
	o = r
e:
	return o
c:
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 0
	i = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = base.B2i32(e == 1)
	if e == 1 {
		goto f
	}
	j = e
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	if e == 1 {
		f = i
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
	Fn4674(m, b, 1904, b)
	a = m.M
	goto d
f:
	j = i
	goto g
b:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto b
i:
	l = 0
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = base.B2i32(c == d&255)
	if c == d&255 {
		goto k
	}
	n = c
l:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	if c == d&255 {
		f = l
		goto a
	}
	if c&1 != 0 {
		d = c
		goto h
	}
	goto j
k:
	n = l
	goto l
}
func Fn7782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, o, f, g, h, b, i, p, j, q, k, l, c int32
	var n, r int64
	d = 0
	n = Fn5114(m)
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
	l = 20150632
g:
	c = l
a:
	return c
d:
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	g = Fn4595(m, l0+8, base.I64_extend_i32_s(int32(-1))*1000000000, 11)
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
	l = 20150616
	goto g
}
func Fn7783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, p, b, h, i, j, e, q, k, l, d, n, c, r, o, f int32
	var s, t int32
	var u, v int64
	_, _ = q, r
	if l2 == 3 {
		goto c
	}
	g = 3
	p = Fn4245(m, 16964112, l2, g, g)
	a = m.M
	if p == 0 {
		return 0
	}
c:
	b = l0 + 8
	u = Fn5114(m)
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
		return 20198636
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn4116(m, t, 16896552)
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
	Fn4674(m, b, 1904, b)
	a = m.M
	goto e
f:
	k = j
	goto g
b:
	Fn4734(m, 16895877, 16953874)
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
func Fn7796(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7797(m *base.Module, l0 int32) {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn7798(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = Fn12324(m, 20130276, b)
	a = m.M
	if F == p {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[155]))
	H = Fn4141(m, G)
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
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if j == K {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))) = N + -1
	c = j
a:
	Fn2197(m, c)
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
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, I, 16803517)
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
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		O = Fn4137(m)
		a = m.M
		u = O
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20182860
	t = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < t {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = t + 1
	c = f
	goto a
}
func Fn7799(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn12324(m, 20130276, c)
	a = m.M
	if K == u {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[155]))
	N = Fn4141(m, L)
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
	e = base.I32_wrap_i64(b)<<4 + 20252432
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
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, O, 16803517)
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
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if h == P {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = R + -1
	Fn2197(m, h)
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
	j = Fn1646(m, p)
	a = m.M
	if j != 0 {
		goto r
	}
	e = 0
	goto a
n:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		S = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = x + 1
s:
	Fn2197(m, d)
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
func Fn7815(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = Fn12324(m, 20130272, b)
	a = m.M
	if F == p {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[155]))
	H = Fn4141(m, G)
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
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if j == K {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))) = N + -1
	c = j
a:
	Fn2197(m, c)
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
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, I, 16803517)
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
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		O = Fn4137(m)
		a = m.M
		u = O
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20182860
	t = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < t {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = t + 1
	c = f
	goto a
}
func Fn7816(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn12324(m, 20130272, c)
	a = m.M
	if K == u {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[155]))
	N = Fn4141(m, L)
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
	e = base.I32_wrap_i64(b)<<4 + 20252432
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
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, O, 16803517)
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
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if h == P {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = R + -1
	Fn2197(m, h)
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
	j = Fn1646(m, p)
	a = m.M
	if j != 0 {
		goto r
	}
	e = 0
	goto a
n:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		S = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = x + 1
s:
	Fn2197(m, d)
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
func Fn7817(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn12324(m, 20130272, e)
	a = m.M
	S = *(*int64)(unsafe.Add(a, _consts[171]))
	T = *(*int64)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, _consts[172]))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + s
	c = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(T-S), float64(1e+09)), base.F64_convert_i32_s(I)), base.F64_convert_i32_s(J)))
	if c == -1 {
		K = 0
		L = *(*int32)(unsafe.Add(a, _consts[87]))
		Fn4116(m, L, 16948698)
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
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	if o == O {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = Q + -1
	f = o
d:
	Fn2197(m, f)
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
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		R = Fn4137(m)
		a = m.M
		v = R
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20182860
	u = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < u {
		f = j
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = u + 1
	f = j
	goto d
}
func Fn7818(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = Fn12324(m, 20130272, f)
	a = m.M
	W = *(*int64)(unsafe.Add(a, _consts[171]))
	X = *(*int64)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, _consts[172]))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + x
	d = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(X-W), float64(1e+09)), base.F64_convert_i32_s(O)), base.F64_convert_i32_s(P)))
	if d == -1 {
		Q = 0
		R = *(*int32)(unsafe.Add(a, _consts[87]))
		Fn4116(m, R, 16948698)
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
	h = base.I32_wrap_i64(c)<<4 + 20252432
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
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	if k == S {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11]))) = U + -1
	Fn2197(m, k)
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
	n = Fn1646(m, s)
	a = m.M
	if n != 0 {
		goto v
	}
	h = 0
	goto a
r:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		V = Fn4137(m)
		a = m.M
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = y + 1
w:
	Fn2197(m, g)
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
func Fn7819(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = Fn12324(m, 20130272, b)
	a = m.M
	if F == p {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[155]))
	H = Fn4141(m, G)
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
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if j == K {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))) = N + -1
	c = j
a:
	Fn2197(m, c)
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
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, I, 16803517)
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
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		O = Fn4137(m)
		a = m.M
		u = O
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20182860
	t = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < t {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = t + 1
	c = f
	goto a
}
func Fn7820(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn12324(m, 20130272, c)
	a = m.M
	if K == u {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[155]))
	N = Fn4141(m, L)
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
	e = base.I32_wrap_i64(b)<<4 + 20252432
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
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4116(m, O, 16803517)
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
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if h == P {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = R + -1
	Fn2197(m, h)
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
	j = Fn1646(m, p)
	a = m.M
	if j != 0 {
		goto r
	}
	e = 0
	goto a
n:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		S = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = x + 1
s:
	Fn2197(m, d)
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
func Fn7833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, c, g, d, h int32
	if uint32(l2+-1) < 2 {
		goto a
	}
	e = Fn4245(m, 16781353, l2, 1, 2)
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
	g = Fn2184(m, b)
	a = m.M
	if g != 0 {
		goto c
	}
	d = 20228640
d:
	h = Fn3353(m, d, b, c)
	a = m.M
	return h
c:
	d = 20228852
	goto d
}
func Fn7837(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7838(m *base.Module, l0 int32) {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn7863(m *base.Module, l0 int32) {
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
		p = *(*int32)(unsafe.Add(a, _consts[9]))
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
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, d, u, v, h, b, i, j, k, l, n, o, e, p int32
	var w, q, x, r, s, t int32
	if l1 == 20198636 {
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
	Fn4147(m, 16960661, 68)
	a = m.M
	s = 0
e:
	t = s
	goto a
d:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if d == g {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = v + -1
	Fn2197(m, d)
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
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(k+3836)))
	n = l + 4
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	e = b + -8
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	p = b + -4
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o | w&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 223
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
	h = Fn4220(m, 20156008)
	a = m.M
	if h == 0 {
		r = g
		goto j
	}
	b = h
	goto g
}
func Fn7881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, d, u, v, h, b, i, j, k, l, n, o, e, p int32
	var w, q, x, r, s, t int32
	if l1 == 20198636 {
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
	Fn4147(m, 16960661, 68)
	a = m.M
	s = 0
e:
	t = s
	goto a
d:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if d == g {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = v + -1
	Fn2197(m, d)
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
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(k+3836)))
	n = l + 4
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	e = b + -8
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	p = b + -4
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o | w&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 223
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
	h = Fn4220(m, 20156008)
	a = m.M
	if h == 0 {
		r = g
		goto j
	}
	b = h
	goto g
}
func Fn7901(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto b
	}
	g = Fn2627(m, d, 20198044)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4136(m)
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
	Fn2144(m, b)
	a = m.M
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn7902(m *base.Module, l0 int32) {
	a := m.M
	var d, g, h, i, c, b, e, f int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto b
	}
	g = Fn2627(m, d, 20198044)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4136(m)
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
	Fn2144(m, b)
	a = m.M
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = i
	goto c
}
func Fn7909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, j, k, c, l, d, n, e, o, f, p, q, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn1653(m, l1, b+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == 0 {
		c = i
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4116(m, k, 16791302)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	if c == -1 {
		d = 0
		n = *(*int32)(unsafe.Add(a, _consts[0]))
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
			q = *(*int32)(unsafe.Add(a, _consts[7]))
			Fn4116(m, q, 16794568)
			a = m.M
			g = p
		}
		return g
	}
	l = Fn7910(m, c)
	a = m.M
	return l
}
func Fn7935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, i, j, c, d, k, e, l, f, g int32
	if l2 == 2 {
		goto a
	}
	b = 2
	h = Fn4245(m, 16835816, l2, b, b)
	a = m.M
	if h == 0 {
		return 0
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = Fn577(m, i, j)
	a = m.M
	if c != -1 {
		goto b
	}
	d = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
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
	g = 20150632
e:
	return g
d:
	g = 20150616
	goto e
}
func Fn7936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, v, w, x, b, l, y, n, z, o, A, f, g, B, C, d int32
	var D, p, h, q, r, c, E, s, t, i, j, u, e int32
	_, _ = D, E
	if l2 == 2 {
		goto b
	}
	k = 2
	v = Fn4245(m, 16906755, l2, k, k)
	a = m.M
	if v == 0 {
		return 0
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = Fn575(m, w, x, 2)
	a = m.M
	if b != -1 {
		goto c
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = b<<4 + 20252432
a:
	return e
e:
	if 2147483646 < uint32(b+1073741823) {
		goto f
	}
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == A {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = C + -1
	Fn2197(m, g)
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
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto i
	}
	E = Fn4137(m)
	a = m.M
	e = 0
	goto a
g:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		D = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = p + 1
j:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto h
i:
	s = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = t + 1
k:
	Fn2197(m, c)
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
func Fn7937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, v, w, x, b, l, y, n, z, o, A, f, g, B, C, d int32
	var D, p, h, q, r, c, E, s, t, i, j, u, e int32
	_, _ = D, E
	if l2 == 2 {
		goto b
	}
	k = 2
	v = Fn4245(m, 16906763, l2, k, k)
	a = m.M
	if v == 0 {
		return 0
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = Fn575(m, w, x, 1)
	a = m.M
	if b != -1 {
		goto c
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = b<<4 + 20252432
a:
	return e
e:
	if 2147483646 < uint32(b+1073741823) {
		goto f
	}
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if g == A {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = C + -1
	Fn2197(m, g)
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
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto i
	}
	E = Fn4137(m)
	a = m.M
	e = 0
	goto a
g:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		D = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = p + 1
j:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto h
i:
	s = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = t + 1
k:
	Fn2197(m, c)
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
func Fn7940(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	if l1 == 20198636 {
		a = 20150616
	} else {
		a = 20150632
	}
	b = *(*int32)(unsafe.Add(c, uint32(a)))
	if 1073741823 < b {
	} else {
		*(*int32)(unsafe.Add(c, uint32(a))) = b + 1
	}
	return a
}
func Fn7941(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	if l1 == 20198636 {
		a = 20150632
	} else {
		a = 20150616
	}
	b = *(*int32)(unsafe.Add(c, uint32(a)))
	if 1073741823 < b {
	} else {
		*(*int32)(unsafe.Add(c, uint32(a))) = b + 1
	}
	return a
}
func Fn7943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	if l2 == 2 {
		goto a
	}
	b = 2
	c = Fn4245(m, 16954989, l2, b, b)
	a = m.M
	if c == 0 {
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn531(m, d, e)
	a = m.M
	return f
}
func Fn7944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, d, e, f, o, b, g, p, h, i, j, q, k, r, s int32
	var t, u, v, l int32
	_ = v
	if l2 == 2 {
		goto b
	}
	c = 2
	n = Fn4245(m, 16961556, l2, c, c)
	a = m.M
	if n == 0 {
		return 0
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1+e)))
	o = m.G0
	b = o - 16
	m.G0 = b
	g = Fn524(m, d, f, e)
	a = m.M
	if g != 20199428 {
		l = g
		goto c
	}
	p = 0
	h = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, _consts[91])) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, 20199428)
	a = m.M
a:
	j = 4
	q = *(*int32)(unsafe.Add(a, uint32(f+j)))
	k = 12
	r = *(*int32)(unsafe.Add(a, uint32(q+k)))
	s = *(*int32)(unsafe.Add(a, uint32(d+j)))
	t = *(*int32)(unsafe.Add(a, uint32(s+k)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 17022560
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = Fn4103(m, u, 17045799, b)
	a = m.M
	l = p
c:
	m.G0 = b + 16
	return l
}
func Fn7945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	if l2 == 2 {
		goto a
	}
	b = 2
	c = Fn4245(m, 16892539, l2, b, b)
	a = m.M
	if c == 0 {
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn532(m, d, e)
	a = m.M
	return f
}
func Fn7946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, e, n, b, f, o, g, h, i, p, j, q, r, s int32
	var t, u, k int32
	_ = u
	if l2 == 2 {
		goto b
	}
	c = 2
	l = Fn4245(m, 16892531, l2, c, c)
	a = m.M
	if l == 0 {
		return 0
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = m.G0
	b = n - 16
	m.G0 = b
	f = Fn524(m, d, e, 136)
	a = m.M
	if f != 20199428 {
		k = f
		goto c
	}
	o = 0
	g = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, _consts[91])) = h
	if h != 0 {
		goto a
	}
	Fn2144(m, 20199428)
	a = m.M
a:
	i = 4
	p = *(*int32)(unsafe.Add(a, uint32(e+i)))
	j = 12
	q = *(*int32)(unsafe.Add(a, uint32(p+j)))
	r = *(*int32)(unsafe.Add(a, uint32(d+i)))
	s = *(*int32)(unsafe.Add(a, uint32(r+j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16994487
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = Fn4103(m, t, 17045799, b)
	a = m.M
	k = o
c:
	m.G0 = b + 16
	return k
}
func Fn7947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, e, n, b, f, o, g, h, i, p, j, q, r, s int32
	var t, u, k int32
	_ = u
	if l2 == 2 {
		goto b
	}
	c = 2
	l = Fn4245(m, 16786493, l2, c, c)
	a = m.M
	if l == 0 {
		return 0
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = m.G0
	b = n - 16
	m.G0 = b
	f = Fn524(m, d, e, 116)
	a = m.M
	if f != 20199428 {
		k = f
		goto c
	}
	o = 0
	g = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, _consts[91])) = h
	if h != 0 {
		goto a
	}
	Fn2144(m, 20199428)
	a = m.M
a:
	i = 4
	p = *(*int32)(unsafe.Add(a, uint32(e+i)))
	j = 12
	q = *(*int32)(unsafe.Add(a, uint32(p+j)))
	r = *(*int32)(unsafe.Add(a, uint32(d+i)))
	s = *(*int32)(unsafe.Add(a, uint32(r+j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 17003599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = Fn4103(m, t, 17045799, b)
	a = m.M
	k = o
c:
	m.G0 = b + 16
	return k
}
func Fn7948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, e, n, b, f, o, g, h, i, p, j, q, r, s int32
	var t, u, k int32
	_ = u
	if l2 == 2 {
		goto b
	}
	c = 2
	l = Fn4245(m, 16786503, l2, c, c)
	a = m.M
	if l == 0 {
		return 0
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = m.G0
	b = n - 16
	m.G0 = b
	f = Fn524(m, d, e, 120)
	a = m.M
	if f != 20199428 {
		k = f
		goto c
	}
	o = 0
	g = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, _consts[91])) = h
	if h != 0 {
		goto a
	}
	Fn2144(m, 20199428)
	a = m.M
a:
	i = 4
	p = *(*int32)(unsafe.Add(a, uint32(e+i)))
	j = 12
	q = *(*int32)(unsafe.Add(a, uint32(p+j)))
	r = *(*int32)(unsafe.Add(a, uint32(d+i)))
	s = *(*int32)(unsafe.Add(a, uint32(r+j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 17003707
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = Fn4103(m, t, 17045799, b)
	a = m.M
	k = o
c:
	m.G0 = b + 16
	return k
}
func Fn7949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, e, n, b, f, o, g, h, i, p, j, q, r, s int32
	var t, u, k int32
	_ = u
	if l2 == 2 {
		goto b
	}
	c = 2
	l = Fn4245(m, 16943137, l2, c, c)
	a = m.M
	if l == 0 {
		return 0
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = m.G0
	b = n - 16
	m.G0 = b
	f = Fn524(m, d, e, 12)
	a = m.M
	if f != 20199428 {
		k = f
		goto c
	}
	o = 0
	g = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, _consts[91])) = h
	if h != 0 {
		goto a
	}
	Fn2144(m, 20199428)
	a = m.M
a:
	i = 4
	p = *(*int32)(unsafe.Add(a, uint32(e+i)))
	j = 12
	q = *(*int32)(unsafe.Add(a, uint32(p+j)))
	r = *(*int32)(unsafe.Add(a, uint32(d+i)))
	s = *(*int32)(unsafe.Add(a, uint32(r+j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 17051453
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = Fn4103(m, t, 17045799, b)
	a = m.M
	k = o
c:
	m.G0 = b + 16
	return k
}
func Fn7955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, e, n, b, f, o, g, h, i, p, j, q, r, s int32
	var t, u, k int32
	_ = u
	if l2 == 2 {
		goto b
	}
	c = 2
	l = Fn4245(m, 16796581, l2, c, c)
	a = m.M
	if l == 0 {
		return 0
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = m.G0
	b = n - 16
	m.G0 = b
	f = Fn524(m, d, e, 44)
	a = m.M
	if f != 20199428 {
		k = f
		goto c
	}
	o = 0
	g = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, _consts[91])) = h
	if h != 0 {
		goto a
	}
	Fn2144(m, 20199428)
	a = m.M
a:
	i = 4
	p = *(*int32)(unsafe.Add(a, uint32(e+i)))
	j = 12
	q = *(*int32)(unsafe.Add(a, uint32(p+j)))
	r = *(*int32)(unsafe.Add(a, uint32(d+i)))
	s = *(*int32)(unsafe.Add(a, uint32(r+j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16999290
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = Fn4103(m, t, 17045799, b)
	a = m.M
	k = o
c:
	m.G0 = b + 16
	return k
}
func Fn7956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, e, n, b, f, o, g, h, i, p, j, q, r, s int32
	var t, u, k int32
	_ = u
	if l2 == 2 {
		goto b
	}
	c = 2
	l = Fn4245(m, 16796539, l2, c, c)
	a = m.M
	if l == 0 {
		return 0
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = m.G0
	b = n - 16
	m.G0 = b
	f = Fn524(m, d, e, 48)
	a = m.M
	if f != 20199428 {
		k = f
		goto c
	}
	o = 0
	g = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, _consts[91])) = h
	if h != 0 {
		goto a
	}
	Fn2144(m, 20199428)
	a = m.M
a:
	i = 4
	p = *(*int32)(unsafe.Add(a, uint32(e+i)))
	j = 12
	q = *(*int32)(unsafe.Add(a, uint32(p+j)))
	r = *(*int32)(unsafe.Add(a, uint32(d+i)))
	s = *(*int32)(unsafe.Add(a, uint32(r+j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16999051
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = Fn4103(m, t, 17045799, b)
	a = m.M
	k = o
c:
	m.G0 = b + 16
	return k
}
func Fn7958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, e, n, b, f, o, g, h, i, p, j, q, r, s int32
	var t, u, k int32
	_ = u
	if l2 == 2 {
		goto b
	}
	c = 2
	l = Fn4245(m, 16963527, l2, c, c)
	a = m.M
	if l == 0 {
		return 0
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = m.G0
	b = n - 16
	m.G0 = b
	f = Fn524(m, d, e, 52)
	a = m.M
	if f != 20199428 {
		k = f
		goto c
	}
	o = 0
	g = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, _consts[91])) = h
	if h != 0 {
		goto a
	}
	Fn2144(m, 20199428)
	a = m.M
a:
	i = 4
	p = *(*int32)(unsafe.Add(a, uint32(e+i)))
	j = 12
	q = *(*int32)(unsafe.Add(a, uint32(p+j)))
	r = *(*int32)(unsafe.Add(a, uint32(d+i)))
	s = *(*int32)(unsafe.Add(a, uint32(r+j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 17051450
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = Fn4103(m, t, 17045799, b)
	a = m.M
	k = o
c:
	m.G0 = b + 16
	return k
}
func Fn7976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c int32
	if l2 == 3 {
		goto a
	}
	b = 3
	d = Fn4245(m, 16891699, l2, b, b)
	a = m.M
	if d == 0 {
		return 0
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = Fn510(m, e, f, g)
	a = m.M
	if h == -1 {
		goto b
	}
	c = 20198636
c:
	return c
b:
	c = 0
	goto c
}
func Fn7977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, c int32
	if l2 == 2 {
		goto a
	}
	b = 2
	d = Fn4245(m, 16891738, l2, b, b)
	a = m.M
	if d == 0 {
		return 0
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = Fn512(m, e, f)
	a = m.M
	if g == -1 {
		goto b
	}
	c = 20198636
c:
	return c
b:
	c = 0
	goto c
}
func Fn7978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	if l2 == 2 {
		goto a
	}
	b = 2
	c = Fn4245(m, 16785943, l2, b, b)
	a = m.M
	if c == 0 {
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn538(m, d, e, 20198636, 17039137)
	a = m.M
	return f
}
func Fn7979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	if l2 == 2 {
		goto a
	}
	b = 2
	c = Fn4245(m, 16785942, l2, b, b)
	a = m.M
	if c == 0 {
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn553(m, d, e, 20198636)
	a = m.M
	return f
}
func Fn7980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	if l2 == 2 {
		goto a
	}
	b = 2
	c = Fn4245(m, 16873104, l2, b, b)
	a = m.M
	if c == 0 {
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn2159(m, d, e, 2)
	a = m.M
	return f
}
func Fn7981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	if l2 == 2 {
		goto a
	}
	b = 2
	c = Fn4245(m, 16920710, l2, b, b)
	a = m.M
	if c == 0 {
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn2159(m, d, e, 3)
	a = m.M
	return f
}
func Fn7982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	if l2 == 2 {
		goto a
	}
	b = 2
	c = Fn4245(m, 16795320, l2, b, b)
	a = m.M
	if c == 0 {
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn2159(m, d, e, 0)
	a = m.M
	return f
}
func Fn7983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	if l2 == 2 {
		goto a
	}
	b = 2
	c = Fn4245(m, 16928630, l2, b, b)
	a = m.M
	if c == 0 {
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn2159(m, d, e, 1)
	a = m.M
	return f
}
func Fn7984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c, f, g int32
	if l2 == 2 {
		goto a
	}
	b = 2
	d = Fn4245(m, 16796501, l2, b, b)
	a = m.M
	if d == 0 {
		return 0
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1+c)))
	g = Fn2159(m, e, f, c)
	a = m.M
	return g
}
func Fn7985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	if l2 == 2 {
		goto a
	}
	b = 2
	c = Fn4245(m, 16930514, l2, b, b)
	a = m.M
	if c == 0 {
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn2159(m, d, e, 5)
	a = m.M
	return f
}
func Fn7988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	b = 0
	if b < l2 {
		goto a
	}
	d = Fn4245(m, 16893303, l2, 1, 2147483647)
	a = m.M
	if d == 0 {
		c = b
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn859(m, e, l1+4, l2+-1|-2147483648, l3)
	a = m.M
	c = f
b:
	return c
}
func Fn7991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if h == 20190240 {
		goto d
	}
	Fn4147(m, 16961155, 2949)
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
	n = Fn4245(m, 16865080, e, f, f)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16865080
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = Fn4103(m, k, 16806929, b)
	a = m.M
	c = j
	goto a
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	p = Fn7992(m, l0, o)
	a = m.M
	return p
}
func Fn7993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7994(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16865080
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = Fn4103(m, j, 16806973, b)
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
	l = Fn4245(m, 16865080, e, f, f)
	a = m.M
	if l == 0 {
		return 0
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn7992(m, l0, n)
	a = m.M
	return o
}
func Fn8002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if x == 20190240 {
		goto h
	}
	Fn4147(m, 16961155, 2949)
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
	C = Fn4245(m, 16865100, o, p, p)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16865100
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = Fn4103(m, A, 16806929, e)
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
	if D != 20216096 {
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
	b = Fn2567(m, g)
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
	s = Fn504(m, c, I)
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
	Fn2144(m, b)
	a = m.M
	k = 0
	goto d
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = Fn504(m, c, F)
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
func Fn8004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8005(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16865100
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = Fn4103(m, z, 16806973, e)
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
	B = Fn4245(m, 16865100, o, p, p)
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
	if C != 20216096 {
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
	b = Fn2567(m, f)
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
	s = Fn504(m, c, H)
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
	Fn2144(m, b)
	a = m.M
	j = 0
	goto c
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	F = Fn504(m, c, E)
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
func Fn8038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, q, c, i, r, f, s, t, u, g, j, k, v, d, h, l int32
	var n, e, o, p int32
	b = Fn1648(m, l2)
	a = m.M
	if b == 0 {
		return 0
	}
	q = m.G0
	c = q - 16
	m.G0 = c
	i = Fn3052(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if i != 0 {
		goto d
	}
	e = -1
a:
	m.G0 = c + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	return base.B2i32(e == 0)
d:
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn3054(m, r, c+12)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if s&32 != 0 {
		goto e
	}
	if f == 20193232 {
		goto f
	}
	t = Fn2627(m, f, 20193232)
	a = m.M
	if t == 0 {
		goto g
	}
f:
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, u, 16792923)
	a = m.M
	d = -1
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l {
		e = d
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	if n != 0 {
		e = d
		goto a
	}
	Fn2144(m, h)
	a = m.M
	e = d
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
i:
	v = Fn1792(m, l0, g, b)
	a = m.M
	d = v
	goto c
g:
	Fn4147(m, 16960634, 2799)
	a = m.M
	d = -1
	goto c
}
func Fn8063(m *base.Module, l0 int32) {
	a := m.M
	var j, b, e, c, k, f, g, h, l, n, o, i, d, p int32
	_ = p
	j = m.G0
	b = j - 16
	m.G0 = b
	if uint32(l0+-65) < 4294967232 {
		h = 19555536
		goto a
	}
	e = l0
	c = 19555536
b:
	k = Fn12685(m, c)
	a = m.M
	f = c + k + 1
	g = e + -1
	if g != 0 {
		e = g
		c = f
		goto b
	}
	h = f
a:
	l = Fn12543(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = m.G0
	i = 16
	d = o - i
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	p = Fn12717(m, n, 17054483, b)
	a = m.M
	m.G0 = d + i
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8064(m *base.Module, l0 int32) {
	a := m.M
	var j, b, e, c, k, f, g, h, l, n, o, i, d, p int32
	_ = p
	j = m.G0
	b = j - 16
	m.G0 = b
	if uint32(l0+-65) < 4294967232 {
		h = 19555536
		goto a
	}
	e = l0
	c = 19555536
b:
	k = Fn12685(m, c)
	a = m.M
	f = c + k + 1
	g = e + -1
	if g != 0 {
		e = g
		c = f
		goto b
	}
	h = f
a:
	l = Fn12543(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = m.G0
	i = 16
	d = o - i
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	p = Fn12717(m, n, 17054524, b)
	a = m.M
	m.G0 = d + i
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8066(m *base.Module, l0 int32) {
	a := m.M
	var j, b, e, c, k, f, g, h, l, n, o, i, d, p int32
	_ = p
	j = m.G0
	b = j - 16
	m.G0 = b
	if uint32(l0+-65) < 4294967232 {
		h = 19555536
		goto a
	}
	e = l0
	c = 19555536
b:
	k = Fn12685(m, c)
	a = m.M
	f = c + k + 1
	g = e + -1
	if g != 0 {
		e = g
		c = f
		goto b
	}
	h = f
a:
	l = Fn12543(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = m.G0
	i = 16
	d = o - i
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	p = Fn12717(m, n, 17054449, b)
	a = m.M
	m.G0 = d + i
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8067(m *base.Module, l0 int32) int32 {
	b := m.M
	var k, a, D, e, E, f, F, l, g, G, h, c, n, o, p, q int32
	var i, r, s, t, j, u, v, H, d, w, x, y, z, A, B, C int32
	var I, J int32
	if uint32(l0+-65) < 4294967232 {
		z = 19555536
		goto c
	}
	k = l0
	a = 19555536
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
	A = *(*int32)(unsafe.Add(b, _consts[173]))
	if A != 0 {
		C = A
		goto g
	}
	B = 20540192
	*(*int32)(unsafe.Add(b, _consts[173])) = B
	C = B
g:
	I = *(*int32)(unsafe.Add(b, uint32(C)+20))
	J = Fn12548(m, z, I)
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
func Fn8113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, c, g, d, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	b = 4
	f = *(*int32)(unsafe.Add(a, uint32(l0+b)))
	*(*int32)(unsafe.Add(a, uint32(l1+b))) = f
	c = 8
	g = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	*(*int32)(unsafe.Add(a, uint32(l1+c))) = g
	d = 12
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	*(*int32)(unsafe.Add(a, uint32(l1+d))) = h
	return
}
func Fn8132(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4942790177982912921
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = -6534734903820487822
	return
}
func Fn8137(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3926247204440088280
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = -644479594506691305
	return
}
func Fn8189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) {
	var a, c int32
	var d, b int64
	if l5 == 0 {
	} else {
		a = l4
		d = 0
		for {
			c = 0
			b = d + 64
			Fn8190(m, l1, l2, c, c, l3+b&4294967232, a)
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
func Fn8307(m *base.Module, l0 int32) int64 {
	b := m.M
	var c, e, a int64
	var d, f int32
	c = -1
	if l0 == 0 {
		a = c
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0+308)))
		if d == 0 {
			a = c
		} else {
			e = *(*int64)(unsafe.Add(b, uint32(l0+40)))
			f = *(*int32)(unsafe.Add(b, uint32(l0+48)))
			a = e - base.I64_extend_i32_s(f-d)
		}
	}
	return a
}
func Fn8319(m *base.Module, l0 int32, l1 float32) int32 {
	c := m.M
	var a, d, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *(*int32)(unsafe.Add(c, uint32(l0+516)))
		if d != 0 {
			b = a
		} else {
			if base.F32_ne(l1, l1) != 0 {
				b = a
			} else {
				if base.F32_lt(l1, float32(1)) != 0 {
					b = a
				} else {
					*(*float32)(unsafe.Add(c, uint32(l0+580))) = l1
					b = 1
				}
			}
		}
	}
	return b
}
func Fn8321(m *base.Module, l0 int32, l1 float32) int32 {
	c := m.M
	var a, d, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *(*int32)(unsafe.Add(c, uint32(l0+516)))
		if d != 0 {
			b = a
		} else {
			if base.F32_ne(l1, l1) != 0 {
				b = a
			} else {
				if base.F32_lt(l1, float32(1)) != 0 {
					b = a
				} else {
					*(*float32)(unsafe.Add(c, uint32(l0+604))) = l1
					b = 1
				}
			}
		}
	}
	return b
}
func Fn8327(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 17
		goto b
	default:
	case 3:
		a = l1
		b = 4498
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
		a = 8
		b = 4485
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
func Fn8383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 11
		goto b
	default:
	case 3:
		a = 10
		b = 4499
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
	f := m.M
	var c, d, g, a, b, e int32
	switch l1 + -15 {
	case 0:
		e = 33
		goto b
	default:
	case 3:
		a = 32
		b = 4520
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
func Fn8459(m *base.Module, l0 int32, l1 int32) int32 {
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
		f = int32(*(*uint8)(unsafe.Add(c, uint32(b)+uint32(_consts[174]))))
		a = a + f
		continue
		break
	}
	return a - l1
}
func Fn8460(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, b int32
	a = l1
	for {
		d = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
		b = int32(*(*uint8)(unsafe.Add(c, uint32(l0+72+d))))
		if 21 < uint32(b) {
			break
		}
		if int32(1)<<(uint(b)%32)&2098688 == 0 {
			break
		}
		a = a + 1
		continue
		break
	}
	return a
}
func Fn8471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, f, e, g int32
	b = 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>2)&7)+uint32(_consts[175]))))
	e = 3
	g = *(*int32)(unsafe.Add(a, uint32(f<<5|d<<(uint(e)%32)&24|int32(uint32(c)>>(uint(e)%32))&4)+uint32(_consts[176])))
	return b << (uint(c) % 32) & g
}
func Fn8474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, f, e, g int32
	b = 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>2)&7)+uint32(_consts[177]))))
	e = 3
	g = *(*int32)(unsafe.Add(a, uint32(f<<5|d<<(uint(e)%32)&24|int32(uint32(c)>>(uint(e)%32))&4)+uint32(_consts[176])))
	return b << (uint(c) % 32) & g
}
func Fn8481(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8523(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8674(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, _consts[178]))
	if e < f {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
		return
	}
	Fn8601(m, b)
	a = m.M
	return
}
func Fn8683(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, _consts[178]))
	if e < f {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
		return
	}
	Fn8601(m, b)
	a = m.M
	return
}
func Fn8684(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, _consts[179]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn8728(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		goto a
	default:
	}
	Fn12726(m, l1)
	a = m.M
a:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b {
		goto a
	}
	c = b + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if c != 0 {
		goto a
	}
	Fn2144(m, l1)
	a = m.M
	return
}
func Fn8731(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, g, e, h, i, j, b, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if -1 < d {
		if c == 0 {
			if d != 0 {
				i = 0
				j = *(*int32)(unsafe.Add(a, _consts[15]))
				Fn4116(m, j, 16907861)
				a = m.M
				b = i
			} else {
				b = 20275416
			}
		} else {
			e = 0
			h = Fn3050(m, c, d, 1, e, e)
			a = m.M
			b = h
		}
	} else {
		f = 0
		g = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, g, 16907809)
		a = m.M
		b = f
	}
	if b == 0 {
		Fn8544(m, 19763332)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)))
		if k == 0 {
		} else {
			Fn12726(m, c)
			a = m.M
		}
		return b
	}
}
func Fn8735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, f, g, e, h, i, j, b, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if -1 < d {
		if c == 0 {
			if d != 0 {
				i = 0
				j = *(*int32)(unsafe.Add(a, _consts[15]))
				Fn4116(m, j, 16907861)
				a = m.M
				b = i
			} else {
				b = 20275416
			}
		} else {
			e = 0
			h = Fn3050(m, c, d, 1, e, e)
			a = m.M
			b = h
		}
	} else {
		f = 0
		g = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, g, 16907809)
		a = m.M
		b = f
	}
	if b == 0 {
		Fn8544(m, 19763332)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		if k < 1 {
		} else {
			Fn12726(m, c)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		return
	}
}
func Fn8778(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, _consts[178]))
	if e < f {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
		return
	}
	Fn8601(m, b)
	a = m.M
	return
}
func Fn8840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var i, c, e, j, a int32
	var d, f, g, h int64
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	e = 20102848
	j = m.G0
	a = j - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19631679
	if l2 == 0 {
		g = 32
		h = base.I64_extend_i32_u(int32(4626)) << (uint(g) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = h | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = h | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(g)%64) | base.I64_extend_i32_u(a+16)
		Fn8594(m, 16779502, a+32, l4)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = l3
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = l2
		d = 32
		f = base.I64_extend_i32_u(int32(4626)) << (uint(d) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = f | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(int32(4672))<<(uint(d)%64) | base.I64_extend_i32_u(a+24)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(d)%64) | base.I64_extend_i32_u(a+16)
		Fn8594(m, 16779557, a+32, l4)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn8858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, f, g, h int32
	var e float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = b & 2097152
	e = *(*float64)(unsafe.Add(a, uint32(l0)))
	if b&268435456 != 0 {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
		h = Fn9390(m, l1, e, base.B2i32(c != 0), g)
		a = m.M
		return h
	}
	d = 0
	f = Fn9185(m, l1, e, base.B2i32(c != d), d)
	a = m.M
	return f
}
func Fn8877(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		Fn12726(m, d)
		a = m.M
	}
	if l0 == -1 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -1
		if b != 1 {
		} else {
			Fn12726(m, l0)
			a = m.M
		}
	}
	return
}
func Fn8885(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, b, i, t, d, u, j, k, l, n, e, v, w, o int32
	var p, c, x, y, q, r, s int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == -1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto e
	}
	b = g
	i = h
f:
	t = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, _consts[178]))
	if t < u {
		goto g
	}
	Fn8601(m, d)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + -1
	if n != 1 {
		goto h
	}
	Fn8865(m, b+12)
	a = m.M
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[178]))
	if v < w {
		goto i
	}
	Fn8601(m, e)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[178]))
	if x < y {
		goto j
	}
	Fn8601(m, c)
	a = m.M
k:
	s = i + -1
	if s != 0 {
		b = b + 36
		i = s
		goto f
	}
e:
	if f != 0 {
		Fn12726(m, g)
		a = m.M
	}
d:
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
a:
	goto k
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn8939(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, s, t, h, i, u, v, d, w, e, j int32
	var c, k, l, x, y, z, A, B, C, D, E, F int32
	var f, n int64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if o == 3 {
		goto e
	}
	p = m.G0
	b = p - 16
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	if q != g {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, _consts[178])) = r
	t = Fn4272(m)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	if h == i {
		goto f
	}
	Fn4273(m, t)
	a = m.M
	u = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = s
	v = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if v == u {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	d = *(*int32)(unsafe.Add(a, _consts[181]))
	if 2 < uint32(d) {
		goto h
	}
	w = Fn11390(m, d)
	a = m.M
	c = w
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + -1
	n = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if k != 1 {
		goto j
	}
	Fn11391(m, c)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	if f == n {
		goto k
	}
g:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	x = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, _consts[178])) = l
	y = Fn4272(m)
	a = m.M
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if z == 3 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Fn11404(m, l0+28, b+8)
	a = m.M
l:
	Fn4273(m, y)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = x
	B = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if B == A {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C != 1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D != 0 {
		goto b
	}
	m.G0 = b + 16
	return l0 + 24
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E != 1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F != 0 {
		goto c
	}
	return l0 + 24
b:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11405(m, b, b+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10203(m, b+8, 17063712, 20103702, 20103736)
	a = m.M
	goto d
h:
	e = d + -8
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 1
	if j <= -1 {
		goto d
	}
	c = e
	goto i
c:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, h, i, p, b, d, j, k, q, l, n, e, f, r, s int32
	var t, u, v, g, w int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 3 < uint32(o-c) {
		g = c
		goto a
	}
	h = 4
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	d = h + c
	if uint32(h) <= uint32(d) {
		goto b
	}
	j = 0
	Fn8633(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g + 4
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(w+g))) = 1819047278
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = v
	goto a
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = 8
	n = k << 1
	if uint32(d) < uint32(n) {
		goto d
	}
	e = d
e:
	if uint32(e) < uint32(l) {
		goto f
	}
	f = e
g:
	Fn8635(m, b+4, k, q, f, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = n
	goto e
f:
	f = l
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	m.G0 = b + 16
	goto c
}
func Fn9062(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, _consts[178]))
	if e < f {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
		return
	}
	Fn8601(m, b)
	a = m.M
	return
}
func Fn9070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, h, i, p, b, d, j, k, q, l, n, e, f, r, s int32
	var t, u, v, g, w int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 3 < uint32(o-c) {
		g = c
		goto a
	}
	h = 4
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	d = h + c
	if uint32(h) <= uint32(d) {
		goto b
	}
	j = 0
	Fn8633(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g + 4
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(w+g))) = 1819047278
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = v
	goto a
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = 8
	n = k << 1
	if uint32(d) < uint32(n) {
		goto d
	}
	e = d
e:
	if uint32(e) < uint32(l) {
		goto f
	}
	f = e
g:
	Fn8635(m, b+4, k, q, f, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = n
	goto e
f:
	f = l
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	m.G0 = b + 16
	goto c
}
func Fn9129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g int32
	var h int64
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4631))<<32 | h
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = Fn8682(m, e, f, 16780778, b+8)
	a = m.M
	m.G0 = b + c
	return g
}
func Fn9144(m *base.Module, l0 int32) {
	b := m.M
	var d, c, e, a, f int32
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(c+15)
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 16780778
	f = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(f)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn11145(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9159(m *base.Module, l0 int32) {
	b := m.M
	var g, c, e, h, a int32
	var d, f int64
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 19578216
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	e = 19578200
	h = m.G0
	a = h - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19631679
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 113
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19598176
	d = 32
	f = base.I64_extend_i32_u(int32(4626)) << (uint(d) % 64)
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(int32(4672))<<(uint(d)%64) | base.I64_extend_i32_u(a+24)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(d)%64) | base.I64_extend_i32_u(a+16)
	Fn8594(m, 16779557, a+32, 19598232)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(b+20)))
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9117(m, l0, g, d, e, h)
	a = m.M
	return
}
func Fn9271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if d == 3 {
		h = Fn9234(m, b+8, l1)
		a = m.M
		return h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = Fn9162(m, 19577860, 3, e, f)
	a = m.M
	return g
}
func Fn9282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, g, h, d, e, i, j, k int32
	c = 3
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if f != c {
		d = c
		e = 19577860
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)+16))
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = g
		e = h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = Fn9162(m, e, d, i, j)
	a = m.M
	return k
}
func Fn9310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[182])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, e, f)
	a = m.M
	return i
}
func Fn9335(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[178]))
	if e < f {
		goto b
	}
	Fn8601(m, b)
	a = m.M
	return
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn9359(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[178]))
	if e < f {
		goto b
	}
	Fn8601(m, b)
	a = m.M
	return
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn9360(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, d, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < 0 {
		goto b
	}
	c = 1
c:
	switch c {
	case 0, 2:
		goto a
	case 1:
		goto d
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto a
	}
	d = l0 + 8
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn12726(m, f)
	a = m.M
a:
	return
d:
	if b == 0 {
		goto a
	}
	d = l0 + 4
	goto e
b:
	c = b ^ -2147483648
	goto c
}
func Fn9361(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[178]))
	if e < f {
		goto b
	}
	Fn8601(m, b)
	a = m.M
	return
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn9388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, d, g, h, i int32
	var e float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = b & 2097152
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*float64)(unsafe.Add(a, uint32(f)))
	if b&268435456 != 0 {
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
		i = Fn9390(m, l1, e, base.B2i32(c != 0), h)
		a = m.M
		return i
	}
	d = 0
	g = Fn9185(m, l1, e, base.B2i32(c != d), d)
	a = m.M
	return g
}
func Fn9430(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = Fn12723(m, 112)
	b = m.M
	if a != 0 {
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		base.MemoryCopy(m, a+8, l0, int32(104))
		return a
	}
	Fn11121(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9599(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(b+20)))
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9089(m, l0, g, d, e, h)
	a = m.M
	return
}
func Fn9608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(b+20)))
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9057(m, l0, g, d, e, h)
	a = m.M
	return
}
func Fn9615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(b+20)))
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9027(m, l0, g, d, e, h)
	a = m.M
	return
}
func Fn9667(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	if l2 != 0 {
		goto b
	}
	c = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	return
c:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = Fn12723(m, l2)
	a = m.M
	if b == 0 {
		goto c
	}
	if l2 == 0 {
		c = b
		goto a
	}
	base.MemoryCopy(m, b, l1, l2)
	c = b
	goto a
}
func Fn9676(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		d = e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	return
}
func Fn9681(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c int32
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[178]))
	if d < e {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				Fn2144(m, l0)
				a = m.M
			}
		}
		return
	}
	Fn8601(m, l0)
	a = m.M
	return
}
func Fn9685(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(l0)
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = Fn8682(m, e, f, 16780778, a+8)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn9767(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if uint32(c) < 2 {
		goto a
	}
	switch c + -2 {
	default:
	case 1:
		goto b
	}
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20103324
	e = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20103384
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11145(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12726(m, g)
	a = m.M
	goto a
	goto a
}
func Fn9773(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	Fn9788(m, l0+24)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn12726(m, c)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Fn12726(m, e)
		a = m.M
	}
	return
}
func Fn9795(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	Fn11668(m, l0+8)
	a = m.M
	if l0 == -1 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -1
		if b != 1 {
		} else {
			Fn12726(m, l0)
			a = m.M
		}
	}
	return
}
func Fn9874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if d == 3 {
		h = Fn9808(m, b+8, l1)
		a = m.M
		return h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = Fn9162(m, 19577860, 3, e, f)
	a = m.M
	return g
}
func Fn9875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, b, g, h, i, d, e, j, k, l int32
	c = 3
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(f+8)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if g != c {
		d = c
		e = 19577860
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+16))
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = h
		e = i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = Fn9162(m, e, d, j, k)
	a = m.M
	return l
}
func Fn9918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[184])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, e, f)
	a = m.M
	return i
}
func Fn9947(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
	} else {
		a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if a == 0 {
		} else {
			d = a << 4
			if d+a == -25 {
			} else {
				Fn12726(m, c-d+-16)
				b = m.M
			}
		}
	}
	return
}
func Fn10056(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, g, b, h, f, n, c, d, e, o, i, j, k int32
	var p int64
	l = m.G0
	g = 16
	b = l - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	h = 17051792
	f = b + 8
	n = m.G0
	c = n - g
	m.G0 = c
	if f&1 == 0 {
		goto a
	}
	d = Fn12722(m, 8)
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(f) >> 1)
	i = 19578008
	j = d
c:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	m.G0 = c + 16
	m.G0 = b + 16
	return
d:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8591(m, c+4, h, f)
	a = m.M
	e = Fn12722(m, 12)
	a = m.M
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = p
	i = 19578024
	j = e
	goto c
}
func Fn10070(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(l0)
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = Fn8682(m, e, f, 17051441, a+8)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10084(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	_ = d
	b = Fn12723(m, 5)
	a = m.M
	if b != 0 {
		c = 5
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		d = 0
		e = int32(*(*uint8)(unsafe.Add(a, _consts[186])))
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(e)
		f = *(*int32)(unsafe.Add(a, _consts[187]))
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		return
	}
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10136(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = Fn12723(m, 112)
	b = m.M
	if a != 0 {
		c = 1
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 66
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn11121(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10137(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = Fn12723(m, 112)
	b = m.M
	if a != 0 {
		c = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 66
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn11121(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10187(m *base.Module, l0 int32) {
	a := m.M
	var e, b, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != -1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		Fn2144(m, b)
		a = m.M
		return
	}
a:
	return
b:
	Fn9637(m, l0)
	a = m.M
	goto a
}
func Fn10188(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = Fn12723(m, 112)
	b = m.M
	if a != 0 {
		c = 1
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 16
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn11121(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10189(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = Fn12723(m, 112)
	b = m.M
	if a != 0 {
		c = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 16
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn11121(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10193(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = Fn12723(m, 112)
	b = m.M
	if a != 0 {
		c = 1
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 14
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn11121(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10194(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = Fn12723(m, 112)
	b = m.M
	if a != 0 {
		c = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 14
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn11121(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10206(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = Fn12723(m, 112)
	b = m.M
	if a != 0 {
		c = 1
		*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 12
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn11121(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10207(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = Fn12723(m, 112)
	b = m.M
	if a != 0 {
		c = 0
		*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 12
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn11121(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10367(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, d, e, p, q, g, b, h, i, j, k, f, l, r, n, s int32
	var c int32
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	if e == o {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = p
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = q + -1
	Fn2197(m, e)
	a = m.M
	b = e
c:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	base.MemoryFill(m, b+16, int32(0), int32(8))
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	i = *(*int32)(unsafe.Add(a, uint32(h+3836)))
	j = i + 4
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	l = b + -4
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k | r&3
	n = h + 3824
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	c = b
d:
	if c != 0 {
		goto e
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
a:
	c = 0
	goto d
b:
	g = Fn4222(m, 20216096, 2)
	a = m.M
	if g != 0 {
		b = g
		goto c
	}
	goto a
	goto a
}
func Fn10368(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	if l0 == -2 {
		goto b
	}
	if !(4294967293 < uint32(l0+-1)) {
		Fn12726(m, l1)
		a = m.M
		return
	}
a:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b {
		goto a
	}
	c = b + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if c != 0 {
		goto a
	}
	Fn2144(m, l1)
	a = m.M
	goto a
}
func Fn10381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, e, t, u, v, c, f, w, g, x, h, y, i, z, j int32
	var A, k, B, l, C, n, D, o, d, b, E, p, q int32
	if l0&255 == 0 {
		goto e
	}
	if -1 < l2 {
		goto f
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, s, 16907809)
	a = m.M
	c = r
b:
	if c != 0 {
		q = c
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return q
e:
	if uint32(l2+-2) < 62 {
		goto g
	}
	f = Fn3049(m, l1, l2)
	a = m.M
	if f != 0 {
		p = f
		goto d
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l1 != 0 {
		e = 0
		t = Fn3050(m, l1, l2, 1, e, e)
		a = m.M
		c = t
		goto b
	}
	if l2 == 0 {
		c = 20275416
		goto b
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, v, 16907861)
	a = m.M
	c = u
	goto b
h:
	q = p
	goto c
i:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto h
g:
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, _consts[188])) = w
	if g != 0 {
		b = g
		goto a
	}
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, _consts[189])) = x
	if h != 0 {
		b = h
		goto a
	}
	y = 0
	i = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, _consts[190])) = y
	if i != 0 {
		b = i
		goto a
	}
	z = 0
	j = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, _consts[191])) = z
	if j != 0 {
		b = j
		goto a
	}
	A = 0
	k = *(*int32)(unsafe.Add(a, _consts[192]))
	*(*int32)(unsafe.Add(a, _consts[192])) = A
	if k != 0 {
		b = k
		goto a
	}
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[193]))
	*(*int32)(unsafe.Add(a, _consts[193])) = B
	if l != 0 {
		b = l
		goto a
	}
	C = 0
	n = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, _consts[194])) = C
	if n != 0 {
		b = n
		goto a
	}
	D = 0
	o = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = D
	if o != 0 {
		b = o
		goto a
	}
	d = Fn12722(m, 40)
	a = m.M
	if d == 0 {
		goto i
	}
	Fn11346(m, d)
	a = m.M
	b = d
a:
	E = Fn11347(m, b, l1, l2, 0)
	a = m.M
	Fn11297(m, b)
	a = m.M
	p = E
	goto d
}
func Fn10656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4766))<<32 | base.I64_extend_i32_u(l0+164)
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	g = Fn8682(m, e, f, 16780778, a+8)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn10743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var j, c, e, k, a, f int32
	var d, g, h, i int64
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	e = 19630168
	k = m.G0
	a = k - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	if l0&1 != 0 {
		f = 19781208
	} else {
		f = 19631679
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = f
	if l3 == 0 {
		h = 32
		i = base.I64_extend_i32_u(int32(4626)) << (uint(h) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = i | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = i | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(h)%64) | base.I64_extend_i32_u(a+16)
		Fn8594(m, 16779502, a+32, l5)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = l4
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = l3
		d = 32
		g = base.I64_extend_i32_u(int32(4626)) << (uint(d) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = g | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = g | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(int32(4672))<<(uint(d)%64) | base.I64_extend_i32_u(a+24)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(d)%64) | base.I64_extend_i32_u(a+16)
		Fn8594(m, 16779557, a+32, l5)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn10968(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, n, e, o, b, f, p, c int32
	var g, i, j, h, k, l int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 1 {
		f = 0
		p = m.G0
		c = p - 32
		m.G0 = c
		if uint32(l1) < uint32(f) {
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
			k = base.I64_extend_i32_u(int32(4630)) << 32
			*(*int64)(unsafe.Add(a, uint32(c)+24)) = k | base.I64_extend_i32_u(c+12)
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = k | base.I64_extend_i32_u(c+8)
			Fn8594(m, 16778741, c+16, l2)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if uint32(l1) < uint32(d) {
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
				l = base.I64_extend_i32_u(int32(4630)) << 32
				*(*int64)(unsafe.Add(a, uint32(c)+24)) = l | base.I64_extend_i32_u(c+12)
				*(*int64)(unsafe.Add(a, uint32(c)+16)) = l | base.I64_extend_i32_u(c+8)
				Fn8594(m, 16778798, c+16, l2)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				h = base.I64_extend_i32_u(int32(4630)) << 32
				if uint32(f) <= uint32(d) {
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
					*(*int64)(unsafe.Add(a, uint32(c)+24)) = h | base.I64_extend_i32_u(c+12)
					*(*int64)(unsafe.Add(a, uint32(c)+16)) = h | base.I64_extend_i32_u(c+8)
					Fn8594(m, 16778798, c+16, l2)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
					*(*int64)(unsafe.Add(a, uint32(c)+24)) = h | base.I64_extend_i32_u(c+12)
					*(*int64)(unsafe.Add(a, uint32(c)+16)) = h | base.I64_extend_i32_u(c+8)
					Fn8594(m, 16778123, c+16, l2)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		o = m.G0
		b = o - 32
		m.G0 = b
		if uint32(l1) < uint32(d) {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
			i = base.I64_extend_i32_u(int32(4630)) << 32
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
			Fn8594(m, 16778741, b+16, l2)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if uint32(l1) < uint32(e) {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
				j = base.I64_extend_i32_u(int32(4630)) << 32
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
				Fn8594(m, 16778798, b+16, l2)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				g = base.I64_extend_i32_u(int32(4630)) << 32
				if uint32(d) <= uint32(e) {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+12)
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+8)
					Fn8594(m, 16778798, b+16, l2)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+12)
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+8)
					Fn8594(m, 16778123, b+16, l2)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
func Fn11007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var i, c, e, j, a int32
	var d, f, g, h int64
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 19781384
	e = 19620624
	j = m.G0
	a = j - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19631679
	if l1 == 0 {
		g = 32
		h = base.I64_extend_i32_u(int32(4626)) << (uint(g) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = h | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = h | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(g)%64) | base.I64_extend_i32_u(a+16)
		Fn8594(m, 16779502, a+32, l3)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = l2
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
		d = 32
		f = base.I64_extend_i32_u(int32(4626)) << (uint(d) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = f | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(int32(4672))<<(uint(d)%64) | base.I64_extend_i32_u(a+24)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(d)%64) | base.I64_extend_i32_u(a+16)
		Fn8594(m, 16779557, a+32, l3)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn11008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, c, d, h, a int32
	var e, f int64
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	d = 19620340
	h = m.G0
	a = h - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19781208
	e = 32
	f = base.I64_extend_i32_u(int32(4626)) << (uint(e) % 64)
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(e)%64) | base.I64_extend_i32_u(a+16)
	Fn8594(m, 16779502, a+32, l2)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11009(m *base.Module, l0 int32) {
	b := m.M
	var g, c, d, h, a int32
	var e, f int64
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 19781384
	d = 19620640
	h = m.G0
	a = h - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19631679
	e = 32
	f = base.I64_extend_i32_u(int32(4626)) << (uint(e) % 64)
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(e)%64) | base.I64_extend_i32_u(a+16)
	Fn8594(m, 16779502, a+32, 19621688)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11142(m *base.Module, l0 int32) {
	b := m.M
	var g, c, d, h, a int32
	var e, f int64
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 19780516
	d = 19630152
	h = m.G0
	a = h - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19631679
	e = 32
	f = base.I64_extend_i32_u(int32(4626)) << (uint(e) % 64)
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(e)%64) | base.I64_extend_i32_u(a+16)
	Fn8594(m, 16779502, a+32, 19780524)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e int32
	if l2 == -1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	if c != 0 {
		return 1
	}
a:
	if l3 == 0 {
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l0, l3, l4)
	a = m.M
	return e
}
func Fn11151(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, c, d, h, a int32
	var e, f int64
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	d = 19630184
	h = m.G0
	a = h - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19631679
	e = 32
	f = base.I64_extend_i32_u(int32(4626)) << (uint(e) % 64)
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(e)%64) | base.I64_extend_i32_u(a+16)
	Fn8594(m, 16779502, a+32, 19630464)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11168(m *base.Module, l0 int32) {
	b := m.M
	var d, c, e, a, f int32
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c))) = base.I64_extend_i32_u(int32(4938))<<32 | base.I64_extend_i32_u(c+15)
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 16780778
	f = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(f)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn11145(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4665))<<32 | base.I64_extend_i32_u(a+4)
	e = Fn8682(m, l1, l2, 17051819, a+8)
	b = m.M
	m.G0 = a + c
	return e
}
func Fn11189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, e, d, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = b + l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = base.B2i32(uint32(c) < uint32(b)) | base.B2i32(uint32(e) < uint32(c))
	if d != 0 {
	} else {
		if l2 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			base.MemoryCopy(m, f+b, l1, l2)
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	}
	return d
}
func Fn11308(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch b + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12726(m, e)
	a = m.M
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto a
	}
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var i, c, e, j, a int32
	var d, f, g, h int64
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	e = 20102864
	j = m.G0
	a = j - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19781208
	if l2 == 0 {
		g = 32
		h = base.I64_extend_i32_u(int32(4626)) << (uint(g) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = h | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = h | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(g)%64) | base.I64_extend_i32_u(a+16)
		Fn8594(m, 16779502, a+32, l4)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = l3
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = l2
		d = 32
		f = base.I64_extend_i32_u(int32(4626)) << (uint(d) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = f | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(int32(4672))<<(uint(d)%64) | base.I64_extend_i32_u(a+24)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(d)%64) | base.I64_extend_i32_u(a+16)
		Fn8594(m, 16779557, a+32, l4)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn11363(m *base.Module, l0 int32) {
	b := m.M
	var g, c, e, h, a int32
	var d, f int64
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 19781384
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	e = 19761540
	h = m.G0
	a = h - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19631679
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 75
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19761924
	d = 32
	f = base.I64_extend_i32_u(int32(4626)) << (uint(d) % 64)
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(int32(4672))<<(uint(d)%64) | base.I64_extend_i32_u(a+24)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(d)%64) | base.I64_extend_i32_u(a+16)
	Fn8594(m, 16779557, a+32, 19761964)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11403(m *base.Module) int32 {
	a := m.M
	var F, c, d, e, G, b, H, f, I, J, p, q, K, L, N, h int32
	var r, O, i, s, t, u, P, j, Q, R, S, T, g, k, v, U int32
	var w, x, y, z, A, B, V, l, n, C, D, E, W, X, o int32
	_ = U
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[123]))
	if c != 0 {
		goto d
	}
	d = Fn2358(m, 8)
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	e = Fn4820(m, d)
	a = m.M
	Fn2361(m, d)
	a = m.M
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	b = Fn4780(m, G, 4)
	a = m.M
	if b == 0 {
		goto e
	}
	H = Fn5115(m)
	a = m.M
	f = b + 16
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I | 2
	*(*int32)(unsafe.Add(a, uint32(b+108))) = H
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[123]))
	if p == J {
		goto f
	}
	q = p + 16
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = K & -9
f:
	L = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = b
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N | 8
	*(*int32)(unsafe.Add(a, uint32(b+100))) = L
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124]))) = r + -1
	if r != 1 {
		goto g
	}
	Fn4675(m, h+114852)
	a = m.M
g:
	Fn2361(m, e)
	a = m.M
	i = b
h:
	Fn4273(m, i)
	a = m.M
	s = 1
	t = i
i:
	u = t + 100
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	j = *(*int32)(unsafe.Add(a, _consts[178]))
	if j <= -1 {
		goto j
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = j + 1
	R = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if R == Q {
		goto k
	}
	S = 0
	T = m.G0
	g = T - 16
	m.G0 = g
	k = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if k == 1 {
		goto l
	}
	v = k
m:
	*(*uint8)(unsafe.Add(a, _consts[180])) = uint8(v)
	if k != 1 {
		goto a
	}
	U = 0
	w = int32(*(*uint8)(unsafe.Add(a, _consts[196])))
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[196])) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(w)
	if w == x {
		goto n
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[197]))
	if z == y {
		goto o
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[198]))
	V = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int64)(unsafe.Add(a, _consts[199])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[197])) = A
	*(*uint8)(unsafe.Add(a, _consts[196])) = uint8(A)
	l = y
p:
	n = *(*int32)(unsafe.Add(a, uint32(B+l)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	if D != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
c:
	E = l + 4
	if z<<2 != E {
		l = E
		goto p
	}
	if V == 0 {
		goto a
	}
	Fn12725(m, B)
	a = m.M
a:
	m.G0 = g + 16
k:
	return s
e:
	Fn4734(m, 16916036, 16955695)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn5116(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == O {
		s = F
		t = c
		goto i
	}
	i = c
	goto h
j:
	X = m.G0
	o = X - 16
	m.G0 = o
	if j != -1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, o+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	v = S
	goto m
o:
	W = 0
	*(*uint8)(unsafe.Add(a, _consts[196])) = uint8(W)
	goto a
n:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11405(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, c, e, h, a int32
	var d, f int64
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	e = 19763284
	h = m.G0
	a = h - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19781208
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 95
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19764372
	d = 32
	f = base.I64_extend_i32_u(int32(4626)) << (uint(d) % 64)
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(int32(4672))<<(uint(d)%64) | base.I64_extend_i32_u(a+24)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(d)%64) | base.I64_extend_i32_u(a+16)
	Fn8594(m, 16779557, a+32, 19764420)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, e, f, t, u, d, v, j, g, k, l, c, w, n, o, h int32
	var i, p, b, x, q, r int32
	_, _ = v, w
	if 1029 < uint32(l1+5) {
		goto c
	}
	b = l1<<4 + 20252432
a:
	if b == 0 {
		return 0
	}
	x = Fn504(m, l0, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	return x
c:
	if 2147483646 < uint32(l1+1073741823) {
		goto d
	}
	s = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if f == s {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))) = t
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))) = u + -1
	Fn2197(m, f)
	a = m.M
	g = f
f:
	k = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(g+12))) = l1 ^ k - k
	l = 8
	*(*int32)(unsafe.Add(a, uint32(g+l))) = int32(uint32(l1)>>30)&2 | l
	b = g
	goto a
d:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto g
	}
	w = Fn4137(m)
	a = m.M
	b = 0
	goto a
e:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		v = Fn4137(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < j {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = j + 1
h:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	g = d
	goto f
g:
	n = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = o + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(l1)>>30)&2 | 16
	h = c + 12
	i = l1 ^ n - n
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = i & 1073741823
	p = int32(uint32(i) >> 30)
	if p != 0 {
		h = h + 4
		i = p
		goto j
	}
	b = c
	goto a
}
func Fn11502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	if l2&1 == 0 {
		d = Fn8682(m, l0, l1, 17063703, l2)
		a = m.M
		return d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, 17063703, int32(uint32(l2)>>1))
	a = m.M
	return c
}
func Fn11504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[200])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, e, f)
	a = m.M
	return i
}
func Fn11511(m *base.Module, l0 int32) {
	b := m.M
	var g, c, d, h, a int32
	var e, f int64
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 19781384
	d = 19766984
	h = m.G0
	a = h - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19631679
	e = 32
	f = base.I64_extend_i32_u(int32(4626)) << (uint(e) % 64)
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(e)%64) | base.I64_extend_i32_u(a+16)
	Fn8594(m, 16779502, a+32, 19768804)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11513(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, c, d, h, a int32
	var e, f int64
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	d = 19767388
	h = m.G0
	a = h - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19631679
	e = 32
	f = base.I64_extend_i32_u(int32(4626)) << (uint(e) % 64)
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(e)%64) | base.I64_extend_i32_u(a+16)
	Fn8594(m, 16779502, a+32, l2)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11635(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, g, b, k, l, n, o, p, h, q, r, s, d, i int32
	var j int32
	c = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(c)+316))
	f = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if f == 0 {
		goto c
	}
	g = f
	b = e
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	switch k + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	}
a:
	h = g + -1
	if h != 0 {
		g = h
		b = b + 20
		goto d
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if q == 0 {
		goto h
	}
	Fn12725(m, e)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)+324))
	if r == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+328))
	Fn12725(m, s)
	a = m.M
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)+308))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + -1
	if i != 1 {
		goto j
	}
	Fn9795(m, d)
	a = m.M
j:
	if l0 == -1 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + -1
	if j == 1 {
		Fn12726(m, l0)
		a = m.M
	}
k:
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn12725(m, p)
	a = m.M
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if o == 0 {
		goto a
	}
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if n != 0 {
		goto b
	}
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11643(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, s int64
	var t, g, h, i, c, u, j, v, w, x, y, z, e, A, k, B int32
	var f, C, l, n, o, d, D, p, E, b, F int32
	q = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	Fn11599(m, l1)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch t {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn12726(m, F)
	a = m.M
	return
a:
	Fn12725(m, b)
	a = m.M
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == 0 {
		goto j
	}
	o = n
	d = l
k:
	Fn11599(m, d)
	a = m.M
	Fn12085(m, d)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Fn12725(m, D)
	a = m.M
	p = o + -1
	if p != 0 {
		o = p
		d = d + 28
		goto k
	}
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 0 {
		goto b
	}
	b = l
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B == 0 {
		goto c
	}
	Fn12725(m, k)
	a = m.M
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn11599(m, f)
	a = m.M
	Fn12085(m, f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Fn12725(m, C)
	a = m.M
	b = f
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn11599(m, e)
	a = m.M
	Fn12085(m, e)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Fn12725(m, A)
	a = m.M
	b = e
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = z
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = x
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 0 {
		goto l
	}
	i = h
	c = g
m:
	Fn11599(m, c)
	a = m.M
	Fn12085(m, c)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Fn12725(m, u)
	a = m.M
	j = i + -1
	if j != 0 {
		i = j
		c = c + 28
		goto m
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v == 0 {
		goto b
	}
	b = g
	goto a
}
func Fn11660(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, d, g, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = -1
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, b+(f+d)&-8+8)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = e + d
	if e != 1 {
	} else {
		Fn9793(m, b, c)
		a = m.M
	}
	return
}
func Fn11674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, c, e, n, h, o, b, p, f, q, r, g, s, t, i, u int32
	var j, k, v, w, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	c = l1 + 36
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(e) <= uint32(l2) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h = 4
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = o + l2<<(uint(h)%32)
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	switch p {
	default:
		k = h
	case 2:
		goto e
	case 4, 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8, 9:
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+k))) = l3
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = v + 1
	return
c:
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(d+15)
	Fn8594(m, 16780778, d, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = 12
	goto i
b:
	i = n + 4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(i+e<<4) <= uint32(j) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	goto j
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g != s {
		goto k
	}
	Fn11551(m, b+4)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(t+g<<2))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 1
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != q {
		goto l
	}
	Fn11551(m, b+4)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(r+f<<2))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 1
	goto b
e:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8611(m, l2, e, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11732(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, d, e, f, j, a, k int32
	var g, h, i int64
	c = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(c) <= uint32(d) {
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
		k = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		*(*int32)(unsafe.Add(b, uint32(l0))) = k
		return
	}
	e = 0
	f = 19772512
	j = m.G0
	a = j - 32
	m.G0 = a
	if uint32(d) < uint32(e) {
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
		h = base.I64_extend_i32_u(int32(4630)) << 32
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = h | base.I64_extend_i32_u(a+12)
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = h | base.I64_extend_i32_u(a+8)
		Fn8594(m, 16778741, a+16, f)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if uint32(d) < uint32(c) {
			*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
			*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
			i = base.I64_extend_i32_u(int32(4630)) << 32
			*(*int64)(unsafe.Add(b, uint32(a)+24)) = i | base.I64_extend_i32_u(a+12)
			*(*int64)(unsafe.Add(b, uint32(a)+16)) = i | base.I64_extend_i32_u(a+8)
			Fn8594(m, 16778798, a+16, f)
			b = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			g = base.I64_extend_i32_u(int32(4630)) << 32
			if uint32(e) <= uint32(c) {
				*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
				*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
				*(*int64)(unsafe.Add(b, uint32(a)+24)) = g | base.I64_extend_i32_u(a+12)
				*(*int64)(unsafe.Add(b, uint32(a)+16)) = g | base.I64_extend_i32_u(a+8)
				Fn8594(m, 16778798, a+16, f)
				b = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
				*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
				*(*int64)(unsafe.Add(b, uint32(a)+24)) = g | base.I64_extend_i32_u(a+12)
				*(*int64)(unsafe.Add(b, uint32(a)+16)) = g | base.I64_extend_i32_u(a+8)
				Fn8594(m, 16778123, a+16, f)
				b = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func Fn11744(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if c == 255 {
	} else {
		if c == 2 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			d = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(b))) = d + -1
			if d != 1 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
				Fn11505(m, b, e)
				a = m.M
			}
		}
	}
	return
}
func Fn11749(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if c == 255 {
	} else {
		if c == 2 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0)))
			d = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(b))) = d + -1
			if d != 1 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				Fn11505(m, b, e)
				a = m.M
			}
		}
	}
	return
}
func Fn11760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	b = base.I32_ctz(e)
	f = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[202])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, c, f, g)
	a = m.M
	return j
}
func Fn11792(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if d == 2 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
		if c != 1 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			Fn11505(m, b, e)
			a = m.M
		}
	}
	return
}
func Fn11811(m *base.Module, l0 int32) {
	a := m.M
	var c, l, y, d, n, z, e, o, b, p, q, f, r, A, g, s int32
	var B, t, h, u, C, i, v, D, j, w, E, F, G, H, k, x int32
	var I int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1696))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + -1
	if l != 1 {
	} else {
		Fn9794(m, c)
		a = m.M
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1324)))
	if y == 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+1312))
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = n + -1
		if n != 1 {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)+1316))
			Fn11505(m, d, z)
			a = m.M
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+1700))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + -1
	if o != 1 {
	} else {
		Fn11635(m, e)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1704))
	if b == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = p + -1
		if p != 1 {
		} else {
			Fn11635(m, b)
			a = m.M
		}
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1344)))
	if q == 255 {
	} else {
		if q == 2 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+1332))
			r = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = r + -1
			if r != 1 {
			} else {
				A = *(*int32)(unsafe.Add(a, uint32(l0)+1336))
				Fn11505(m, f, A)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + -1
	if s != 1 {
	} else {
		Fn11635(m, g)
		a = m.M
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	if B == 2 {
	} else {
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1372)))
		if t == 255 {
		} else {
			if t == 2 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l0)+1360))
				u = *(*int32)(unsafe.Add(a, uint32(h)))
				*(*int32)(unsafe.Add(a, uint32(h))) = u + -1
				if u != 1 {
				} else {
					C = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
					Fn11505(m, h, C)
					a = m.M
				}
			}
		}
		i = *(*int32)(unsafe.Add(a, uint32(l0)+1376))
		v = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = v + -1
		if v != 1 {
		} else {
			Fn11635(m, i)
			a = m.M
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if D == -1 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
		w = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = w + -1
		if w != 1 {
		} else {
			Fn11635(m, j)
			a = m.M
		}
		E = *(*int32)(unsafe.Add(a, uint32(l0)+1392))
		if E == 0 {
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(l0)+1396))
			Fn12725(m, F)
			a = m.M
		}
		G = *(*int32)(unsafe.Add(a, uint32(l0)+1404))
		if G == 0 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
			Fn12725(m, H)
			a = m.M
		}
	}
	Fn11761(m, l0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1712))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x + -1
	if x != 1 {
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(l0)+1716))
		Fn11505(m, k, I)
		a = m.M
	}
	return
}
func Fn11839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, e, f, d, b int32
	c = 0
	if uint32(l3) <= uint32(l4) {
		b = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l4))))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
		if f != 1 {
			b = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
			d = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4 + d
			b = d
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11869(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0 + 1
	e = Fn9309(m, l1, 19776427, 7, l0, 4869, a+12, 4870)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn11872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, f, d, g, e, b int32
	c = 0
	if uint32(l3) <= uint32(l4) {
		b = c
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l4))))
	if f == d {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if g&255 != d {
		b = c
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4 + e
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, e, f, d, b int32
	c = 0
	if uint32(l3) <= uint32(l4) {
		b = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l4))))
		if e != f {
			b = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
			d = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4 + d
			b = d
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11911(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	b = Fn12723(m, 8)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		c = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, d, g, h, i, b int32
	var e int64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l3&255)+64)))
	c = l2 + f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(d) <= uint32(c) {
		i = m.G0
		b = i - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
		e = base.I64_extend_i32_u(int32(4630)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = e | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = e | base.I64_extend_i32_u(b+12)
		Fn8594(m, 16778292, b+16, 19774860)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		h = *(*int32)(unsafe.Add(a, uint32(g+c<<2)))
		return h
	}
}
func Fn11952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, g, h, i, b int32
	var e int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	c = int32(uint32(l1)>>(uint(f)%32)) + -2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) <= uint32(c) {
		i = m.G0
		b = i - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
		e = base.I64_extend_i32_u(int32(4630)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = e | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = e | base.I64_extend_i32_u(b+12)
		Fn8594(m, 16778292, b+16, 19774924)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = *(*int32)(unsafe.Add(a, uint32(g+c*12)+8))
		return h
	}
}
func Fn11962(m *base.Module, l0 int32) {
	a := m.M
	var c, d, g, b, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d + -1
	if d != 1 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn9793(m, c, g)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = e + -1
	if e != 1 {
	} else {
		Fn11668(m, b+8)
		a = m.M
		if b == -1 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b)+4))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + -1
			if f != 1 {
			} else {
				Fn12725(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn11996(m *base.Module, l0 int32) {
	a := m.M
	var h, j, i, k, l, n, d, o, y, z, p, A, e, q, B, b int32
	var C, D, r, s, t, f, E, F, u, G, H, I, g, v, J, c int32
	var w, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j + -1
	if j != 1 {
	} else {
		Fn11045(m, h)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k + -1
	if k != 1 {
	} else {
		Fn11045(m, i)
		a = m.M
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
	} else {
		d = l
		o = n
		for {
			y = *(*int32)(unsafe.Add(a, uint32(d)))
			if y == 0 {
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(d+4)))
				Fn12725(m, z)
				a = m.M
			}
			p = o + -1
			if p != 0 {
				d = d + 12
				o = p
				continue
			}
			break
			break
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
	} else {
		Fn12725(m, l)
		a = m.M
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = q + -1
		if q != 1 {
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			Fn9793(m, e, B)
			a = m.M
		}
	}
	b = l0 + 48
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn12725(m, D)
		a = m.M
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s == 0 {
	} else {
		t = s
		f = r
		for {
			E = *(*int32)(unsafe.Add(a, uint32(f)))
			if E == 0 {
			} else {
				F = *(*int32)(unsafe.Add(a, uint32(f+4)))
				Fn12725(m, F)
				a = m.M
			}
			u = t + -1
			if u != 0 {
				t = u
				f = f + 12
				continue
			}
			break
			break
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == 0 {
	} else {
		Fn12725(m, r)
		a = m.M
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H == 0 {
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn12725(m, I)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = v + -1
		if v != 1 {
		} else {
			J = *(*int32)(unsafe.Add(a, uint32(b)+44))
			Fn11041(m, g, J)
			a = m.M
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + -1
	if w != 1 {
	} else {
		Fn11668(m, c+8)
		a = m.M
		if c == -1 {
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(c)+4))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + -1
			if x != 1 {
			} else {
				Fn12725(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn12008(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if e == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
			Fn12726(m, g)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		Fn11668(m, b+8)
		a = m.M
		if b == -1 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(b)+4))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + -1
			if d != 1 {
			} else {
				Fn12725(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn12048(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var g, c, d, h, a int32
	var e, f int64
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	d = 19778732
	h = m.G0
	a = h - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19631679
	e = 32
	f = base.I64_extend_i32_u(int32(4626)) << (uint(e) % 64)
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(e)%64) | base.I64_extend_i32_u(a+16)
	Fn8594(m, 16779502, a+32, l2)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12176(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	var c, d, e int64
	b = Fn12723(m, 24)
	a = m.M
	if b != 0 {
		c = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		e = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b))) = e
		return b
	}
	Fn11121(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[204])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, e, f)
	a = m.M
	return i
}
func Fn12194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	var d int64
	b = Fn12723(m, 20)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
		d = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		return b
	}
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, i, b, j int32
	var k int64
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn12196(m, c+8, e, f, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = Fn12722(m, 20)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
		j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		k = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = k
		m.G0 = c + 16
		return b
	}
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = base.B2i32(uint32(6-a) < uint32(l2))
	if uint32(6-a) < uint32(l2) {
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, l0+a+4, l1, l2)
		}
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + l2
	}
	return c
}
func Fn12263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn12723(m, 8)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20104936
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12272(m *base.Module, l0 int32) {
	b := m.M
	var g, c, d, h, a int32
	var e, f int64
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 20105580
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	d = 20105208
	h = m.G0
	a = h - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19631679
	e = 32
	f = base.I64_extend_i32_u(int32(4626)) << (uint(e) % 64)
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(e)%64) | base.I64_extend_i32_u(a+16)
	Fn8594(m, 16779502, a+32, 20106100)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12334(m *base.Module, l0 int32) int32 {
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
	B = *(*int32)(unsafe.Add(b, _consts[206]))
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
			Fn12735(m, a, n, e, 1000000000, e, a+20)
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
		D = Fn12371(m, a+64, a+24, 1, a+60)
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
func Fn12386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, h, i, j, r, d, k, b, f, l, s, t, n, e, o int32
	var g int32
	var p int64
	q = m.G0
	c = q - 32
	m.G0 = c
	h = Fn12346(m, l0, c+8)
	a = m.M
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = h
	d = -1
a:
	m.G0 = c + 32
	if d == -1 {
		g = 0
		goto b
	}
	k = 0
	b = Fn12722(m, 40)
	a = m.M
	if b == k {
		n = k
		goto c
	}
	f = Fn12722(m, 4096)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f != 0 {
		goto f
	}
	Fn12725(m, b)
	a = m.M
	e = 0
d:
	if e != 0 {
		g = e
		goto b
	}
	Fn12440(m)
	a = m.M
	o = Fn12344(m, d)
	a = m.M
	if o != 0 {
		goto g
	}
h:
	g = 0
b:
	return g
e:
	p = *(*int64)(unsafe.Add(a, uint32(c)+24))
	i = 4
	j = Fn12365(m, l0, 1, l1, 2, p&-4194626, p, i, c+i)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, _consts[29])) = j
		d = -1
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = r
	goto a
c:
	e = n
	goto d
f:
	l = Fn12356(m, d, f, 4096, 0, b+28)
	a = m.M
	if l != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn12725(m, s)
		a = m.M
		Fn12725(m, b)
		a = m.M
		t = 0
		*(*int32)(unsafe.Add(a, _consts[29])) = l
		e = t
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	n = b
	goto c
g:
	*(*int32)(unsafe.Add(a, _consts[29])) = o
	goto h
}
func Fn12458(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, _consts[173]))
	if b != 0 {
		d = b
	} else {
		c = 20540192
		*(*int32)(unsafe.Add(a, _consts[173])) = c
		d = c
	}
	if 76 < uint32(l0) {
		e = 0
	} else {
		e = l0
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[207]))))
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = Fn12548(m, f+20130304, g)
	a = m.M
	return h
}
func Fn12459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	g = Fn12717(m, 20515272, 17058987, a)
	b = m.M
	m.G0 = d + c
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12478(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, e, b int32
	d = 28
	a = *(*int32)(unsafe.Add(c, uint32(l1)))
	if a < 0 {
		b = d
	} else {
		if a&2147483646 == 2 {
			b = d
		} else {
			e = *(*int32)(unsafe.Add(c, uint32(l0)))
			*(*int32)(unsafe.Add(c, uint32(l0))) = e&-2147483648 | a
			b = 0
		}
	}
	return b
}
func Fn12481(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g int32
	c = *(*int32)(unsafe.Add(a, _consts[208]))
	if c == 20541328 {
	} else {
		b = 20541328
		*(*int32)(unsafe.Add(a, _consts[208])) = b
		d = 0
		*(*int32)(unsafe.Add(a, _consts[209])) = d
		*(*int32)(unsafe.Add(a, _consts[210])) = 16777216
		*(*int32)(unsafe.Add(a, _consts[211])) = 16777216
		e = *(*int32)(unsafe.Add(a, _consts[212]))
		*(*int32)(unsafe.Add(a, _consts[213])) = e
		*(*int32)(unsafe.Add(a, _consts[214])) = 8388608
		*(*int32)(unsafe.Add(a, _consts[215])) = b
		*(*int32)(unsafe.Add(a, _consts[216])) = b
	}
	f = *(*int32)(unsafe.Add(a, _consts[217]))
	g = *(*int32)(unsafe.Add(a, uint32(f+l0<<2)))
	return g
}
func Fn12487(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = Fn12324(m, l2, c)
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
func Fn12504(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, i, l, n, F, f, o, j, p, G, g, q, b, r, H, I int32
	var s, J, K, t, u, h, v, w, L, N, O, c, x, y, z, A int32
	var k, d, B, C, e, D int32
	_ = N
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if E&15 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		goto g
	}
	l = 10
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	n = 0
	if i == n {
		D = n
		goto i
	}
f:
	F = m.G0
	f = F - 16
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&15 != 0 {
		g = o
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto j
	}
	p = 10
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	if j != 0 {
		goto l
	}
	e = 0
a:
	m.G0 = f + 16
	D = e
i:
	return D
g:
	l = i
	goto h
e:
	q = Fn12507(m, l0)
	a = m.M
	if q != 10 {
		e = q
		goto a
	}
	b = l0 + 4
	r = -100
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		goto b
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J == s {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	t = r + 2
	if t != 0 {
		r = t
		goto m
	}
b:
	u = Fn12507(m, l0)
	a = m.M
	if u != 10 {
		e = u
		goto a
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	v = h & 1073741823
	if v != 0 {
		goto o
	}
	w = 0
	if base.B2i32(h != w)&base.B2i32(g&4 == 0) == w {
		goto c
	}
o:
	if g&3 != 2 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[208]))
	if L == 20541328 {
		goto p
	}
	N = Fn12480(m, 20541328)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, _consts[218]))
	if v != O {
		goto d
	}
	e = 16
	goto a
j:
	p = j
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = G
	goto e
q:
	e = C
	goto a
c:
	C = Fn12507(m, l0)
	a = m.M
	if C == 10 {
		goto n
	}
	goto q
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == c {
		goto r
	}
	x = c
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	if c != c {
		goto d
	}
	y = h | -2147483648
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z == h {
		goto t
	}
	A = z
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	k = Fn12500(m, b, y, 20130276, 0, (g^-1)&128)
	a = m.M
v:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == d {
		goto w
	}
	B = d
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	if d != d {
		goto v
	}
	if k == 27 {
		goto c
	}
	if k != 0 {
		e = k
		goto a
	}
	goto c
r:
	x = c + 1
	goto s
t:
	A = y
	goto u
w:
	B = d + -1
	goto x
}
func Fn12511(m *base.Module, l0 int32) int32 {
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
func Fn12520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, j, k, x, l, c, y, z, A, B int64
	var C, D, E, X, d, F, Y, e, n, G, Z, f, o, H, aa, g int32
	var b, I, p, J, q, K, L, N, r, O, h, P, ab, Q, R, S int32
	var T, i, ac, U, V, ad, W, s, ae int32
	_ = X
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	C = -1
	if uint64(t+-67908586878892801) < 18310926899920143615 {
		s = C
	} else {
		D = 3
		u = t + -951868800
		v = 86400
		w = base.I64_div_s(u, v)
		j = u - w*v
		k = j>>63 + w
		x = 146097
		l = base.I64_div_s(k, x)
		c = k - l*x
		E = base.I32_wrap_i64(c)
		X = base.B2i32(c < 0)
		if c < 0 {
			d = E + 146097
		} else {
			d = E
		}
		F = 36524
		Y = base.I32_div_u_s(d, F)
		if uint32(d+-146096) < uint32(F) {
			e = D
		} else {
			e = Y
		}
		n = e*-36524 + d
		G = 1461
		Z = base.I32_div_s(n, G)
		if uint32(n+-36525) < uint32(G) {
			f = 24
		} else {
			f = Z
		}
		o = f*-1461 + n
		H = 365
		aa = base.I32_div_s(o, H)
		if uint32(o+-1460) < uint32(H) {
			g = D
		} else {
			g = aa
		}
		b = g*-365 + o
		y = base.I64_rem_s(k+3, int64(7))
		z = 32
		if c < 0 {
			A = (l<<(uint(z)%64) + -4294967296) >> (uint(z) % 64)
		} else {
			A = l
		}
		I = 0
		if g != 0 {
			p = I
		} else {
			if f != 0 {
				p = 1
			} else {
				p = base.B2i32(e == 0)
			}
		}
		J = 31
		if b < J {
			h = I
			P = b
		} else {
			q = 0
			K = J
			L = b
			for {
				N = q + 1
				r = L - K
				O = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[219]))))
				if O <= r {
					q = N
					K = O
					L = r
					continue
				}
				break
				break
			}
			h = N
			P = r
		}
		ab = base.B2i32(9 < uint32(h))
		B = A*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(ab)
		if uint64(B+-2147483548) < 18446744069414584320 {
			s = C
		} else {
			if b < 306 {
				Q = b + p + 59
			} else {
				Q = b + -306
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = Q
			R = base.I32_wrap_i64(y)
			if y < 0 {
				S = R + 7
			} else {
				S = R
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = S
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = P + 1
			T = base.I32_wrap_i64(j)
			if j < 0 {
				i = T + 86400
			} else {
				i = T
			}
			ac = base.I32_div_u_s(i, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(B) + 100
			U = 60
			V = base.I32_div_u_s(i, U)
			ad = base.I32_rem_u_s(V, U)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
			if 9 < uint32(h) {
				W = -10
			} else {
				W = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = W + h
			*(*int32)(unsafe.Add(a, uint32(l1))) = i - V*60
			s = 0
		}
	}
	if -1 < s {
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 20132022
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 0
		return l1
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = 61
	return ae
}
func Fn12521(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	if l2 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	}
	if l3 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	}
	if l4 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	}
	if l5 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 20132022
	}
	return
}
func Fn12531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, _consts[173]))
	if b != 0 {
		d = b
	} else {
		c = 20540192
		*(*int32)(unsafe.Add(a, _consts[173])) = c
		d = c
	}
	e = Fn12530(m, l0, l1, l2, l3, d)
	a = m.M
	return e
}
func Fn12533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, _consts[173]))
	if b != 0 {
		d = b
	} else {
		c = 20540192
		*(*int32)(unsafe.Add(a, _consts[173])) = c
		d = c
	}
	e = Fn12532(m, l0, l1, l2, l3, d)
	a = m.M
	return e
}
func Fn12543(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, i, j, f, g, h int32
	c = *(*int32)(unsafe.Add(a, _consts[173]))
	if c != 0 {
		e = c
	} else {
		d = 20540192
		*(*int32)(unsafe.Add(a, _consts[173])) = d
		e = d
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if b != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		j = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = Fn12547(m, i, j, l0)
		a = m.M
		if f != 0 {
			g = f
		} else {
			g = l0
		}
		h = g
	} else {
		h = l0
	}
	return h
}
func Fn12593(m *base.Module, l0 int64) int32 {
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
func Fn12604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l1
	e = Fn12603(m, l0, a+12, l2, 0)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn12607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, v, g, b, R, h, w, x, o, p, y, z, A, B, C, D int32
	var S, d, i, E, j, F, G, H, q, r, k, T, I, J, s, U int32
	var e, f, t, l, K, L, N, n, V, W, O, u, X, P, c int32
	_ = W
	Q = m.G0
	v = 16
	g = Q - v
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1
	b = g + 12
	R = m.G0
	h = R - v
	m.G0 = h
	if l0 == 0 {
		goto e
	}
	if 4 <= uint32(l2) {
		goto f
	}
	J = l0
	s = l2
g:
	if s == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	e = J
	f = s
	t = U
h:
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	K = -128
	if uint32(K) < uint32(l+K) {
		goto i
	}
	if l != 0 {
		goto j
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	c = l2 - f
a:
	m.G0 = h + 16
	m.G0 = g + 16
	return c
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	d = l0
	i = l2
	E = S
k:
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	F = -128
	if uint32(F) < uint32(j+F) {
		goto l
	}
	if j != 0 {
		goto m
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	c = l2 - i
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		c = 0
		goto a
	}
	o = w + 4
	p = x
	y = 0
n:
	if uint32(p) < 128 {
		B = 1
		goto o
	}
	z = -1
	A = Fn12605(m, h+12, p, 0)
	a = m.M
	if A == z {
		c = z
		goto a
	}
	B = A
o:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	D = B + y
	if C != 0 {
		o = o + 4
		p = C
		y = D
		goto n
	}
	c = D
	goto a
p:
	J = r
	s = k
	goto g
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	I = T + 4
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if 3 < uint32(k) {
		d = r
		i = k
		E = I
		goto k
	}
	goto p
l:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(j)
	r = d + 1
	k = i + -1
	goto c
m:
	H = -1
	q = Fn12605(m, d, j, 0)
	a = m.M
	if q == H {
		c = H
		goto a
	}
	r = d + q
	k = i - q
	goto c
b:
	c = l2
	goto a
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	P = X + 4
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if u != 0 {
		e = O
		f = u
		t = P
		goto h
	}
	goto b
i:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(l)
	O = e + 1
	u = f + -1
	goto d
j:
	N = -1
	n = Fn12605(m, h+12, l, 0)
	a = m.M
	if n == N {
		c = N
		goto a
	}
	if !(uint32(n) <= uint32(f)) {
		c = l2 - f
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	W = Fn12605(m, e, V, 0)
	a = m.M
	O = e + n
	u = f - n
	goto d
}
func Fn12615(m *base.Module, l0 int32) {
	c := m.M
	var b, a, d, e int32
	_ = e
	b = l0 + 68
	for {
		a = *(*int32)(unsafe.Add(c, uint32(b)))
		if a == a {
			d = 0
		} else {
			d = a
		}
		*(*int32)(unsafe.Add(c, uint32(b))) = d
		if a != a {
			continue
		}
		break
		break
	}
	if a&1073741824 == 0 {
	} else {
		e = Fn12712(m, b, 1, 0)
		c = m.M
	}
	return
}
func Fn12616(m *base.Module, l0 int32) {
	a := m.M
	var w, x, y, z, A, h, b, i, l, n, e, o, p, c, q, j int32
	var r, s, f, t, g, B, k, d, u, v, C int32
	_ = A
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if w < 0 {
		goto c
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[208]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if y == 20541328 {
		goto d
	}
	A = Fn12480(m, 20541328)
	a = m.M
d:
	h = *(*int32)(unsafe.Add(a, _consts[218]))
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
	Fn12492(m, b, s, 1)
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
	Fn12491(m, k, v, v)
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
func Fn12618(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, A, B, C, D, h, b, i, n, o, e, p, q, c, r int32
	var j, s, t, f, u, g, v, k, d, w, x, l int32
	_ = D
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if -1 < y {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = z
b:
	return int32(uint32(l)>>4) & 1
c:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[208]))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if B == 20541328 {
		goto d
	}
	D = Fn12480(m, 20541328)
	a = m.M
d:
	h = *(*int32)(unsafe.Add(a, _consts[218]))
	if C&-1073741825 == h {
		g = A
		goto a
	}
	b = l0 + 68
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto e
	}
	n = h
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = 1
	if i == 0 {
		g = o
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	p = h | 1073741824
	if e != 0 {
		goto g
	}
	q = p
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if e == 0 {
		g = o
		goto a
	}
	c = e
i:
	if c&1073741824 != 0 {
		t = c
		goto j
	}
	r = c | 1073741824
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == c {
		goto k
	}
	s = j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if j != c {
		goto m
	}
	t = r
j:
	Fn12492(m, b, t, 1)
	a = m.M
m:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto n
	}
	u = p
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if f != 0 {
		c = f
		goto i
	}
	g = 1
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		l = v
		goto b
	}
	k = l0 + 68
p:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == d {
		goto q
	}
	w = d
r:
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if d != d {
		goto p
	}
	if d&1073741824 == 0 {
		goto s
	}
	x = 1
	Fn12491(m, k, x, x)
	a = m.M
s:
	l = v
	goto b
e:
	n = i
	goto f
g:
	q = e
	goto h
k:
	s = r
	goto l
n:
	u = f
	goto o
q:
	w = 0
	goto r
}
func Fn12619(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, A, B, C, D, h, b, i, n, o, e, p, q, c, r int32
	var j, s, t, f, u, g, v, k, d, w, x, l int32
	_ = D
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if -1 < y {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = z
b:
	return int32(uint32(l)>>5) & 1
c:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[208]))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if B == 20541328 {
		goto d
	}
	D = Fn12480(m, 20541328)
	a = m.M
d:
	h = *(*int32)(unsafe.Add(a, _consts[218]))
	if C&-1073741825 == h {
		g = A
		goto a
	}
	b = l0 + 68
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto e
	}
	n = h
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = 1
	if i == 0 {
		g = o
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	p = h | 1073741824
	if e != 0 {
		goto g
	}
	q = p
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if e == 0 {
		g = o
		goto a
	}
	c = e
i:
	if c&1073741824 != 0 {
		t = c
		goto j
	}
	r = c | 1073741824
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == c {
		goto k
	}
	s = j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if j != c {
		goto m
	}
	t = r
j:
	Fn12492(m, b, t, 1)
	a = m.M
m:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto n
	}
	u = p
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if f != 0 {
		c = f
		goto i
	}
	g = 1
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		l = v
		goto b
	}
	k = l0 + 68
p:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == d {
		goto q
	}
	w = d
r:
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if d != d {
		goto p
	}
	if d&1073741824 == 0 {
		goto s
	}
	x = 1
	Fn12491(m, k, x, x)
	a = m.M
s:
	l = v
	goto b
e:
	n = i
	goto f
g:
	q = e
	goto h
k:
	s = r
	goto l
n:
	u = f
	goto o
q:
	w = 0
	goto r
}
func Fn12625(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[29])) = 8
	y = -1
d:
	return y
c:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[208]))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if C == 20541328 {
		goto e
	}
	E = Fn12480(m, 20541328)
	a = m.M
e:
	i = *(*int32)(unsafe.Add(a, _consts[218]))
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
	Fn12492(m, b, t, 1)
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
	Fn12491(m, l, x, x)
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
func Fn12626(m *base.Module, l0 int32) {
	a := m.M
	var D, E, g, r, s, h, i, t, j, k, d, u, F, G, H, l int32
	var b, n, v, e, w, x, c, y, o, z, A, f, B, I, p, J int32
	var K, L, C, q int32
	_, _, _ = E, H, L
	D = *(*int32)(unsafe.Add(a, _consts[208]))
	if D == 20541328 {
		goto c
	}
	E = Fn12480(m, 20541328)
	a = m.M
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, _consts[218]))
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
	F = *(*int32)(unsafe.Add(a, _consts[208]))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if F == 20541328 {
		goto g
	}
	H = Fn12480(m, 20541328)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, _consts[218]))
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
	Fn12492(m, b, A, 1)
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
	I = *(*int32)(unsafe.Add(a, _consts[208]))
	if I == 20541328 {
		goto s
	}
	p = 20541328
	*(*int32)(unsafe.Add(a, _consts[208])) = p
	J = 0
	*(*int32)(unsafe.Add(a, _consts[209])) = J
	*(*int32)(unsafe.Add(a, _consts[210])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[211])) = 16777216
	K = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, _consts[213])) = K
	*(*int32)(unsafe.Add(a, _consts[214])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[215])) = p
	*(*int32)(unsafe.Add(a, _consts[216])) = p
s:
	L = 20541328
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	q = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = q
	if q == C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q)+112)) = l0
t:
	*(*int32)(unsafe.Add(a, _consts[220])) = l0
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
	k = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = k
	if k == j {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = l0
y:
	*(*int32)(unsafe.Add(a, _consts[220])) = l0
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
func Fn12634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
	e = Fn12717(m, l0, l1, l2)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn12637(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn12636(m, l1, b)
	a = m.M
	return g
}
func Fn12652(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l1
	e = Fn12717(m, 20515544, l0, l1)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn12657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, c, g, a, d, e, h int32
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	g = m.G0
	a = g - 144
	m.G0 = a
	if l1 != 0 {
		d = l0
	} else {
		d = a + 142
	}
	*(*int32)(unsafe.Add(b, uint32(a)+132)) = d
	e = 0
	*(*int32)(unsafe.Add(b, uint32(a)+136)) = l1 - base.B2i32(l1 != e)
	base.MemoryFill(m, a, e, int32(128))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 5770
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = a + 132
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 143
	h = Fn12717(m, a, l2, l3)
	b = m.M
	m.G0 = a + 144
	m.G0 = c + 16
	return h
}
func Fn12658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	d = Fn12661(m, l0, 2147483647, l1, l2)
	b = m.M
	m.G0 = a + 16
	return d
}
func Fn12659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, H, I, d, q, r, J, K, j, L, s, N, b, e, h, t int32
	var O, P, k, l, u, v, c, f, n, w, x, Q, R, g, S, y int32
	var i, T, z, A, B, C, U, D, V, E, F, o, W, p int32
	_ = P
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 5762
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = m.G0
	d = I - 32
	m.G0 = d
	q = Fn12346(m, H, d+8)
	a = m.M
	if q != 0 {
		j = q
		goto a
	}
	r = 59
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J != 2 {
		j = r
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if K&36 != 0 {
		j = r
		goto a
	}
	s = 1
e:
	m.G0 = d + 32
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = -1
b:
	N = m.G0
	b = N - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = h - e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	P = base.B2i32(h == e)
	if h == e {
		goto f
	}
	k = b
g:
	if h == e {
		goto h
	}
	l = 2
i:
	u = Fn12322(m, O, k, l)
	a = m.M
	v = t + l2
	if u == v {
		goto c
	}
	c = u
	f = k
	n = l
	w = v
j:
	if -1 < c {
		goto k
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q | 32
	if n == 2 {
		p = x
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = l2 - R
d:
	m.G0 = b + 16
	return p
a:
	L = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = j
	s = L
	goto e
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o + W
	p = l2
	goto d
f:
	k = b | 8
	goto g
h:
	l = 1
	goto i
k:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = base.B2i32(uint32(g) < uint32(c))
	if uint32(g) < uint32(c) {
		goto l
	}
	y = 0
m:
	i = f + y
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(g) < uint32(c) {
		goto n
	}
	z = 0
o:
	A = c - z
	*(*int32)(unsafe.Add(a, uint32(i))) = T + A
	if uint32(g) < uint32(c) {
		goto p
	}
	B = 4
q:
	C = f + B
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = U - A
	D = w - c
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	E = n - S
	F = Fn12322(m, V, i, E)
	a = m.M
	if D != F {
		c = F
		f = i
		n = E
		w = D
		goto j
	}
	goto c
l:
	y = 8
	goto m
n:
	z = g
	goto o
p:
	B = 12
	goto q
}
func Fn12665(m *base.Module, l0 int32, l1 int64) {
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
func Fn12675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.M
	var a, b, c, e, f, g, h, i, d int32
	a = 0
	if l2 == a {
		d = a
		goto a
	}
	b = l0
	c = l1
	e = l2
b:
	f = int32(*(*uint8)(unsafe.Add(j, uint32(b))))
	g = int32(*(*uint8)(unsafe.Add(j, uint32(c))))
	if f != g {
		goto c
	}
	h = 1
	i = e + -1
	if i != 0 {
		b = b + h
		c = c + h
		e = i
		goto b
	}
	d = a
a:
	return d
c:
	d = f - g
	goto a
}
func Fn12676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12697(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12703(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, f, b, g, c, d int32
	a = 0
a:
	f = *(*int32)(unsafe.Add(e, uint32(l0+a)))
	if f != 0 {
		a = a + 4
		goto a
	}
	b = l0 + (a+0)>>2<<2
b:
	g = *(*int32)(unsafe.Add(e, uint32(b)))
	if g == l1 {
		d = b
		goto c
	}
	c = b + -4
	if uint32(l0) <= uint32(c) {
		b = c
		goto b
	}
	d = 0
c:
	return d
}
func Fn12704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, i, d, e, j, n, k, f, l, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		g = l0
		goto a
	}
	b = l0
	c = h
b:
	if c == 0 {
		goto c
	}
	i = l1 + -4
d:
	d = i + 4
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto e
	}
	if e != c {
		i = d
		goto d
	}
e:
	if e != 0 {
		goto f
	}
	j = 0
g:
	k = j
h:
	if k == 0 {
		g = b
		goto a
	}
	f = b + 4
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l != 0 {
		b = f
		c = l
		goto b
	}
	g = f
a:
	return (g - l0) >> 2
c:
	n = Fn12700(m, l1)
	a = m.M
	k = l1 + n<<2
	goto h
f:
	j = d
	goto g
}
func Fn12708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12722(m *base.Module, l0 int32) int32 {
	var a int32
	a = Fn12723(m, l0)
	return a
}
func Fn12732(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 == 0 {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l1 << (uint(c) % 64)
			b = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-l3))%64)) | l2<<(uint(c)%64)
		}
	} else {
		a = 0
		b = l1 << (uint(base.I64_extend_i32_u(l3+-64)) % 64)
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn12733(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
func Fn12739(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.M
	var d, c, a int32
	var e, f int64
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	Fn12738(m, a, l1, l2, l3, l4, 0)
	b = m.M
	e = *(*int64)(unsafe.Add(b, uint32(a)+8))
	f = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	m.G0 = a + c
	return
}
