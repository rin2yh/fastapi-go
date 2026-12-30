//go:build !arm64 && !amd64

package p117

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116"
	"math"
	"unsafe"
)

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
	h = 17022690
	i = Fn12685(m, h)
	a = m.M
	if -1 < i {
		goto d
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, s, 16900328)
	a = m.M
	b = r
e:
	if b == 0 {
		e = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = *(*int32)(unsafe.Add(a, uint32(w+8)))
	l = Fn1567(m, x, b)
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
	Fn2144(m, b)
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
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return e
d:
	d = 0
	j = Fn3050(m, h, i, 1, d, d)
	a = m.M
	if j == d {
		k = d
		goto g
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn3053(m, u, j, t)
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
	Fn4116(m, z, 16847170)
	a = m.M
	g = y
c:
	e = g
	goto a
h:
	c = Fn4698(m, l5, 24)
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
	if o == 20158236 {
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
	t = Fn89(m, l0, p, q, h, r, j, 16894345, b)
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
	if o != 20158236 {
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
	t = Fn89(m, l0, p, q, h, r, j, 16894390, b)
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
	q = 16999288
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
	u = 17050643
	G = m.G0
	e = G - 16
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H == b {
		goto g
	}
	I = Fn4117(m)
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
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = Fn12625(m, k)
	a = m.M
	Fn4723(m, l, 1, 16873717, 16867111, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = Fn12625(m, i)
	a = m.M
	Fn4723(m, j, 1, 16873717, 16871403, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn515(m *base.Module, l0 int32) {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn519(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn563(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, k, 17000182)
	a = m.M
	return j
c:
	b = Fn507(m, l0)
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
	n = Fn1682(m, b, c+12, d, d, d)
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
	Fn2144(m, b)
	a = m.M
a:
	return g
d:
	e = 0
	o = Fn1683(m, b, l1, 1, c+12, e, e, e)
	a = m.M
	f = o
	goto e
f:
	g = 0
	goto g
}
func Fn592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, N, O, P, Q, i, j, r, s, t, k, u, R, v, l, n int32
	var S, f, T, b, w, U, V, x, y, z, A, B, W, X, Y, C int32
	var o, D, d, Z, aa, g, ab, c, E, ac, ad, F, G, H, I, J int32
	var ae, af, ag, K, p, L, e, ah, q int32
	_, _ = T, ab
	h = -1
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if h < O {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+84)))
	if -1 < Q {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if i != 0 {
		goto i
	}
	j = l0
j:
	if j != l1 {
		goto k
	}
	n = 1
g:
	return n
f:
	S = m.G0
	f = S - 16
	m.G0 = f
	T = Fn2158(m, l0, 20277132, f+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b == 0 {
		goto c
	}
	w = 4
	U = *(*int32)(unsafe.Add(a, uint32(b+w)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&w != 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if B == z {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if W != 0 {
		d = z
		goto a
	}
m:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, A, Y, 16809518)
	a = m.M
	d = X
a:
	m.G0 = f + 16
	if d == 0 {
		q = h
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Z == 20227892 {
		goto n
	}
	aa = m.G0
	g = aa - 16
	m.G0 = g
	ab = Fn2158(m, l1, 20277132, g+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c == 0 {
		goto d
	}
	E = 4
	ac = *(*int32)(unsafe.Add(a, uint32(c+E)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&E != 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	J = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if J == H {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if ae != 0 {
		e = H
		goto b
	}
p:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, I, ag, 16888066)
	a = m.M
	e = af
b:
	m.G0 = g + 16
	if e == 0 {
		q = h
		goto h
	}
n:
	ah = Fn591(m, l0, l1)
	a = m.M
	q = ah
h:
	return q
e:
	n = l
	goto g
i:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if t < 1 {
		l = s
		goto e
	}
	k = i + 16
	u = t
q:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R == l1 {
		goto r
	}
	v = u + -1
	if v == 0 {
		l = s
		goto e
	}
	k = k + 4
	u = v
	goto q
s:
	l = base.B2i32(l1 == 20217688)
	goto e
k:
	r = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if r != 0 {
		j = r
		goto j
	}
	goto s
r:
	n = 1
	goto g
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		d = -1
		goto a
	}
	o = -1
	D = C + o
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		d = o
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = o
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = -1
		goto b
	}
	p = -1
	L = K + p
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = p
		goto b
	}
	Fn2144(m, c)
	a = m.M
	e = p
	goto b
}
func Fn594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, N, O, P, Q, i, j, r, s, t, k, u, R, v, l, n int32
	var S, f, T, b, w, U, V, x, y, z, A, B, W, X, Y, C int32
	var o, D, d, Z, aa, g, ab, c, E, ac, ad, F, G, H, I, J int32
	var ae, af, ag, K, p, L, e, ah, q int32
	_, _ = T, ab
	h = -1
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if h < O {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+84)))
	if -1 < Q {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if i != 0 {
		goto i
	}
	j = l0
j:
	if j != l1 {
		goto k
	}
	n = 1
g:
	return n
f:
	S = m.G0
	f = S - 16
	m.G0 = f
	T = Fn2158(m, l0, 20277132, f+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b == 0 {
		goto c
	}
	w = 4
	U = *(*int32)(unsafe.Add(a, uint32(b+w)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&w != 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if B == z {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if W != 0 {
		d = z
		goto a
	}
m:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, A, Y, 16809518)
	a = m.M
	d = X
a:
	m.G0 = f + 16
	if d == 0 {
		q = h
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Z == 20227892 {
		goto n
	}
	aa = m.G0
	g = aa - 16
	m.G0 = g
	ab = Fn2158(m, l1, 20277132, g+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c == 0 {
		goto d
	}
	E = 4
	ac = *(*int32)(unsafe.Add(a, uint32(c+E)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&E != 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	J = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if J == H {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if ae != 0 {
		e = H
		goto b
	}
p:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, I, ag, 16888066)
	a = m.M
	e = af
b:
	m.G0 = g + 16
	if e == 0 {
		q = h
		goto h
	}
n:
	ah = Fn591(m, l0, l1)
	a = m.M
	q = ah
h:
	return q
e:
	n = l
	goto g
i:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if t < 1 {
		l = s
		goto e
	}
	k = i + 16
	u = t
q:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R == l1 {
		goto r
	}
	v = u + -1
	if v == 0 {
		l = s
		goto e
	}
	k = k + 4
	u = v
	goto q
s:
	l = base.B2i32(l1 == 20217688)
	goto e
k:
	r = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if r != 0 {
		j = r
		goto j
	}
	goto s
r:
	n = 1
	goto g
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		d = -1
		goto a
	}
	o = -1
	D = C + o
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		d = o
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = o
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = -1
		goto b
	}
	p = -1
	L = K + p
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = p
		goto b
	}
	Fn2144(m, c)
	a = m.M
	e = p
	goto b
}
func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, c, d, g, p, h, q, i, e int32
	_ = o
	if l3 == 0 {
		goto e
	}
	j = m.G0
	b = j - 16
	m.G0 = b
	f = 1
	if l3 == 0 {
		c = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if k == 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16892693
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = Fn4103(m, n, 16806973, b)
	a = m.M
	c = l
b:
	m.G0 = b + 16
	if c == 0 {
		return 0
	}
e:
	d = l2 & 2147483647
	if uint32(d) < 2 {
		goto f
	}
	g = 0
	p = Fn4245(m, 16892693, d, g, 1)
	a = m.M
	if p != 0 {
		goto a
	}
	e = g
c:
	return e
d:
	e = 20150632
	goto c
a:
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn2163(m, q)
	a = m.M
	if i < h {
		e = h
		goto c
	}
	if i == 0 {
		goto d
	}
	return 20150616
f:
	if d == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn646(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, b, c, d, i, j int32
	_ = f
	e = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if e < 1 {
	} else {
		f = 0
		g = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, g, 16811666)
		a = m.M
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4836(m, h, 1)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i+160)))
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, c, D, h, i, j, k, E, e, f, l, F, d, n int32
	var o, G, p, b, q, H, r, I, s, g, J, t, u, K, v, L int32
	var w, x, y, z int32
	if l1 != 0 {
		goto g
	}
	Fn4147(m, 16960771, 714)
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
	H = *(*int32)(unsafe.Add(a, _consts[7]))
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
	return 20198636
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
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951298)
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
	Fn4116(m, G, 16803312)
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
func Fn747(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	if f != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = l0
	return
b:
	return
c:
	Fn2365(m, l0)
	a = m.M
	goto b
}
func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, c, B, h, i, j, k, C, e, f, l, D, d, n int32
	var o, E, p, b, q, F, r, G, s, t, u, v, w, x, H, g int32
	if l1 != 0 {
		goto f
	}
	Fn4147(m, 16960771, 714)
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
	F = *(*int32)(unsafe.Add(a, _consts[7]))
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
	return 20198636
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
		A = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, A, 16951298)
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
	Fn4116(m, E, 16803312)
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
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		v = Fn868(m, l0, l1, l2, l3)
		a = m.M
		n = v
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		s = *(*int32)(unsafe.Add(a, uint32(r+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = s
		e = 0
		t = *(*int32)(unsafe.Add(a, _consts[8]))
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
					Fn2144(m, d)
					a = m.M
				}
			}
		}
		c = Fn3064(m, 16927714, b)
		a = m.M
		if c == 0 {
		} else {
			Fn4107(m, l0, t, c)
			a = m.M
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < k {
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = l
				if l != 0 {
				} else {
					Fn2144(m, c)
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
func Fn880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, i, b, j, c, p, k, l, n, d, q, e, f, g, s int32
	var t, o int32
	h = 16800297
	if l0 == 0 {
		g = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 20155396 {
		g = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == 0 {
		g = h
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l1 == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c == 0 {
		e = j
		f = c
		goto b
	}
	if c != j&255 {
		e = j
		f = c
		goto b
	}
	p = 1
	k = l1 + p
	l = b + p
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if d == 0 {
		e = n
		f = d
		goto b
	}
	q = 1
	if d == n&255 {
		k = k + q
		l = l + q
		goto f
	}
	e = n
	f = d
b:
	if f-e&255 != 0 {
		goto c
	}
	o = i
e:
	return o
a:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, t, g)
	a = m.M
	o = s
	goto e
c:
	g = 16921896
	goto a
d:
	if l1 == b {
		o = i
		goto e
	}
	goto c
	goto c
}
func Fn977(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c != 20158236 {
		f = *(*int32)(unsafe.Add(a, uint32(c+160)))
		m.T0[f].(func(*base.Module, int32))(m, l0)
		a = m.M
		return
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if 99 < uint32(d) {
		Fn2375(m, l0)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = l0
	return
}
func Fn1029(m *base.Module, l0 int32) {
	a := m.M
	var g, d, h, e, y, i, j, z, A, B, k, C, D, b, l, n int32
	var c, o, p, E, q, r, f, s, F, t, G, u, H, I, v, J int32
	var K, w, x int32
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
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(E+84)))
	r = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	if f == 0 {
	} else {
		s = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+s)))
		t = F & s
		*(*int32)(unsafe.Add(a, uint32(t))) = f
		G = 0
		*(*int32)(unsafe.Add(a, uint32(r))) = G
		u = f + 4
		H = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = H&3 | t
		I = *(*int32)(unsafe.Add(a, _consts[0]))
		v = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	w = K + 3752
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(w))) = x + -1
	}
	Fn2375(m, l0+(q<<17>>31-base.B2i32(q&24 != 0))<<3)
	a = m.M
	return
}
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, d, j, k, e, l, n, f, g, b int32
	c = 20199428
	if uint32(l2+-4) < 4294967294 {
		b = c
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if h != 20160200 {
			b = c
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			if i != 20160200 {
				b = c
			} else {
				d = 8
				j = *(*int32)(unsafe.Add(a, uint32(l0+d)))
				k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
				if j != k {
					f = 0
				} else {
					e = 12
					l = *(*int32)(unsafe.Add(a, uint32(l0+e)))
					n = *(*int32)(unsafe.Add(a, uint32(l1+e)))
					f = base.B2i32(l == n)
				}
				if f == base.B2i32(l2 == 2) {
					g = 20150616
				} else {
					g = 20150632
				}
				b = g
			}
		}
	}
	return b
}
func Fn1063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, d, e, s, t, u, f, v, J, w, g, h, K, i, j int32
	var x, k, l, y, z, A, n, B, L, C, o, p, N, q, O, b int32
	var D, P, E, F, G, Q, H, R, S, T, U, V, I int32
	_ = V
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20160736 {
		goto f
	}
	r = 20160736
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
	if j == 20160736 {
		goto k
	}
	x = 20160736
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
	D = Fn524(m, i, q, 60)
	a = m.M
	if D != 20199428 {
		I = D
		goto p
	}
	P = 0
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, _consts[13])) = F
	if F != 0 {
		goto e
	}
	Fn2144(m, 20199428)
	a = m.M
e:
	G = 4
	Q = *(*int32)(unsafe.Add(a, uint32(q+G)))
	H = 12
	R = *(*int32)(unsafe.Add(a, uint32(Q+H)))
	S = *(*int32)(unsafe.Add(a, uint32(i+G)))
	T = *(*int32)(unsafe.Add(a, uint32(S+H)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16781250
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = Fn4103(m, U, 17045799, b)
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
func Fn1083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, j, b, d, k, l, n, o, p, c, e, f, q, r int32
	var s int32
	_ = p
	if l0 == 20161920 {
		goto e
	}
	if l2 == 0 {
		goto a
	}
	g = 148
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	if h == i {
		goto c
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if e == 1 {
		goto d
	}
	f = 1
	q = Fn4245(m, 16950717, e, f, f)
	a = m.M
	if q != 0 {
		goto d
	}
	return 0
c:
	j = m.G0
	b = j - 16
	m.G0 = b
	d = 1
	if l2 == 0 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if k == 20190240 {
		goto f
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	c = 0
b:
	m.G0 = b + 16
	if c != 0 {
		goto a
	}
	return 0
e:
	if l2 == 0 {
		goto a
	}
	goto c
f:
	l = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if l == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16950717
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = Fn4103(m, o, 16806929, b)
	a = m.M
	c = n
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	s = Fn1092(m, l0, r)
	a = m.M
	return s
}
func Fn1097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, B, c, C, i, j, k, l, D, f, g, n, E, d, o int32
	var p, F, q, b, h, G, r, H, s, I, t, J, u, v, w, x int32
	var y, e int32
	if l1 != 0 {
		goto e
	}
	Fn4147(m, 16960771, 714)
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
	G = *(*int32)(unsafe.Add(a, _consts[7]))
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
		e = 20198636
		goto a
	}
	t = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = Fn565(m, J)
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
	e = 20198636
a:
	return e
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&1 == 0 {
		B = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, B, 16951298)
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
	Fn4116(m, F, 16803312)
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
func Fn1106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, G, H, p, I, d, q, J, g, h, K, L, r, s, t int32
	var j, u, v, b, N, O, P, Q, w, x, y, z, k, A, R, B int32
	var S, i, c, T, C, l, U, D, V, W, X, Y, Z, e, E, F int32
	var f int32
	_ = T
	n = 0
	o = Fn12685(m, l0)
	a = m.M
	if -1 < o {
		goto e
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, H, 16900328)
	a = m.M
	d = G
f:
	if d == 0 {
		f = n
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
g:
	J = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if h == J {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = L + -1
	Fn2197(m, h)
	a = m.M
	b = h
i:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	N = *(*int32)(unsafe.Add(a, uint32(d+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+85))))
	if O&64 != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+85))))
	if Q&64 == 0 {
		i = b
		goto b
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	A = b + -4
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | R&3
	B = w + 3824
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	c = b
k:
	if c == 0 {
		f = n
		goto a
	}
	T = 0
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	if c != 0 {
		goto l
	}
	U = Fn865(m, l, C)
	a = m.M
	e = U
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		f = e
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		f = e
		goto a
	}
	Fn2144(m, c)
	a = m.M
	f = e
a:
	return f
e:
	p = 0
	I = Fn3050(m, l0, o, 1, p, p)
	a = m.M
	d = I
	goto f
b:
	c = i
	goto k
h:
	r = Fn4222(m, 20216096, 2)
	a = m.M
	if r != 0 {
		b = r
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		i = j
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	if v != 0 {
		i = j
		goto b
	}
	Fn2144(m, l1)
	a = m.M
	i = j
	goto b
l:
	D = 4
	V = *(*int32)(unsafe.Add(a, uint32(c+D)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&D == 0 {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4115(m, l, Y, 16924592)
		a = m.M
		e = X
		goto c
	}
	Z = Fn860(m, l, C, c, 0)
	a = m.M
	e = Z
	goto c
}
func Fn1150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, d, o, H, p, I, e, J, f, g, K, L, q, b, r int32
	var i, s, t, u, h, N, O, j, v, w, x, y, z, A, k, B int32
	var P, C, Q, l, n, D, E, R, F int32
	G = m.G0
	c = G - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	p = 3
	I = m.G0
	e = I - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	J = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if g == J {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = L + -1
	Fn2197(m, g)
	a = m.M
	b = g
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	r = p
	i = b + 16
	s = 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t + 4
	u = 1
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	if s&u != 0 {
		j = u
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(h+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+85))))
	j = int32(uint32(O&64) >> 6)
g:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	w = r + -1
	if w != 0 {
		r = w
		i = i + 4
		s = j
		goto f
	}
	if j == 0 {
		l = b
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	B = b + -4
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | P&3
	C = x + 3824
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	l = b
b:
	m.G0 = e + 16
	F = l
i:
	m.G0 = c + 16
	return F
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
j:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
k:
	R = Fn2574(m, n, d)
	a = m.M
	F = R
	goto i
c:
	l = 0
	goto b
d:
	q = Fn4222(m, 20216096, p)
	a = m.M
	if q != 0 {
		b = q
		goto e
	}
	goto c
	goto c
}
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, d, b, e, f int32
	if l1 != 0 {
		c = Fn570(m, l1)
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
						Fn2144(m, b)
						a = m.M
					}
				}
			}
			return 0
		}
		return -1
	}
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, g, 16949671)
	a = m.M
	return -1
}
func Fn1196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4116(m, u, 16889855)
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
	b = Fn507(m, l1)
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
	E = *(*int32)(unsafe.Add(a, _consts[7]))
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
	i = Fn1656(m, b)
	a = m.M
	if i != -1 {
		c = i
		goto e
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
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
	z = Fn4118(m, k, y)
	a = m.M
	if z == x {
		goto a
	}
	Fn4109(m, f)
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
	Fn2144(m, b)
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
	D = Fn4108(m, f, h, 16871016, e)
	a = m.M
	goto a
l:
	l = -2147483648
	goto m
}
func Fn1233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, b, j, e, k, l, n, c, g, f int32
	h = 0
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16934524
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = m.G0
	e = j - d
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	l = Fn5018(m, k, 16965180, 16847754, b)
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
func Fn1301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, b, j, e, k, l, n, c, g, f int32
	h = 0
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16934498
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = m.G0
	e = j - d
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	l = Fn5018(m, k, 16965180, 16847754, b)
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
func Fn1313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, b, j, e, k, l, n, c, g, f int32
	h = 0
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16934532
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = m.G0
	e = j - d
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	l = Fn5018(m, k, 16965180, 16847754, b)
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
func Fn1321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, C, n, D, i, E, o, p, F, G, q, H, d, I, j, b int32
	var f, r, s, t, h, u, v, w, x, k, y, z, c, g, A, B int32
	var e int32
	l = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if n == l {
		i = l
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(n+4)))
	i = D
f:
	if l1 != 0 {
		goto g
	}
	if i != 0 {
		e = -1
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, E, 16902938)
	a = m.M
	return -1
b:
	return e
g:
	o = -1
	if i != 0 {
		e = o
		goto b
	}
	p = Fn12685(m, l0)
	a = m.M
	if -1 < p {
		goto h
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, G, 16900328)
	a = m.M
	d = F
i:
	if d == 0 {
		e = o
		goto b
	}
	if l1 != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16925952)
	a = m.M
	g = -1
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		e = g
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		e = g
		goto b
	}
	Fn2144(m, d)
	a = m.M
	e = g
	goto b
h:
	q = 0
	H = Fn3050(m, l0, p, 1, q, q)
	a = m.M
	d = H
	goto i
j:
	j = -1
	b = Fn2167(m, l1, 20302124)
	a = m.M
	if b == 0 {
		c = j
		goto a
	}
	f = Fn2152(m, d)
	a = m.M
	if f != 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		c = j
		goto a
	}
	s = -1
	t = r + s
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		c = s
		goto a
	}
	Fn2144(m, b)
	a = m.M
	g = -1
	goto c
a:
	g = c
	goto c
k:
	h = Fn862(m, b, f)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	if h == 0 {
		c = j
		goto a
	}
	k = 0
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		c = k
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		c = k
		goto a
	}
	Fn2144(m, h)
	a = m.M
	c = k
	goto a
}
func Fn1327(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, d, f, g, e int32
	b = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	d = Fn873(m, 20290124, c+12, -2147483647, b)
	a = m.M
	if d != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
			e = b
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
				e = b
			} else {
				Fn2144(m, d)
				a = m.M
				e = b
			}
		}
	} else {
		e = -1
	}
	m.G0 = c + 16
	return e
}
func Fn1343(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c != 20182860 {
		f = *(*int32)(unsafe.Add(a, uint32(c+160)))
		m.T0[f].(func(*base.Module, int32))(m, l0)
		a = m.M
		return
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if 99 < uint32(d) {
		Fn2375(m, l0)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = l0
	return
}
func Fn1381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b float64
	var d, h, e, i, f, j, c, g int32
	b = Fn1341(m, l0)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto a
	}
	d = 0
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	e = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if e == d {
		f = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = i
b:
	if f != 0 {
		return 0
	}
a:
	if !(uint64(base.I64_reinterpret_f64(b)<<1) <= 18437736874454810623) {
		return 20150632
	}
	j = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = j
	if base.F64_eq(base.F64_trunc(b), b) != 0 {
		goto c
	}
	c = 20150632
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
e:
	return c
c:
	c = 20150616
	goto d
}
func Fn1439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, b, j, e, k, l, n, o, c, g, f int32
	h = 0
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16934540
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = m.G0
	e = j - d
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	l = Fn5018(m, k, 16965180, 16847754, b)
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
func Fn1450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g int32
	c = l1 + 64
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l2))) = d + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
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
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	}
	return l1
}
func Fn1478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, b, j, e, k, l, c, g, f int32
	h = 0
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16966672
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = m.G0
	e = j - d
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	l = Fn5018(m, k, 16965180, 16847754, b)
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
func Fn1489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = l0 + 40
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = l0 + 52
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		s = Fn1569(m, l0, c, j)
		a = m.M
		return s
	}
	n = 0
	o = m.G0
	d = 16
	b = o - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16960581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 768
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = Fn4108(m, p, q, 16879944, b)
	a = m.M
	m.G0 = b + d
	return 0
}
func Fn1585(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16960581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3235
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = Fn4108(m, l, n, 16879944, b)
	a = m.M
	m.G0 = b + d
	return -1
c:
	e = 0
	c = Fn1586(m, l0, e, e)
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
	Fn2144(m, c)
	a = m.M
a:
	return 0
}
func Fn1631(m *base.Module, l0 int32, l1 int32) int32 {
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
		return 20198636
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
	t = 20198636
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
	o = Fn2364(m, w, e<<2)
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
	x = Fn4137(m)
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
	Fn2144(m, l1)
	a = m.M
	s = -1
	goto f
g:
	t = 0
	goto h
}
func Fn1642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, B, c, C, g, h, i, j, D, e, f, k, E, d, l int32
	var n, F, o, b, p, G, q, H, r, s, t, u, v, w, x, y int32
	if l1 != 0 {
		goto g
	}
	Fn4147(m, 16960771, 714)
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
	G = *(*int32)(unsafe.Add(a, _consts[7]))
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
	return 20198636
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
		B = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, B, 16951298)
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
	Fn4116(m, F, 16803312)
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
func Fn1645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, B, c, C, g, h, i, j, D, e, f, k, E, d, l int32
	var n, F, o, b, p, G, q, H, r, s, t, u, v, I, w, x int32
	var y int32
	if l1 != 0 {
		goto g
	}
	Fn4147(m, 16960771, 714)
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
	G = *(*int32)(unsafe.Add(a, _consts[7]))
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
	return 20198636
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
		B = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, B, 16951298)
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
	Fn4116(m, F, 16803312)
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
func Fn1659(m *base.Module, l0 int32, l1 int32) int32 {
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
		g = *(*int32)(unsafe.Add(a, _consts[8]))
		h = Fn4103(m, g, 16976927, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn1685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var h, a, c, i, d, j, e, k, f, g int32
	h = m.G0
	a = h - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	if l3 != 10 {
		d = 0
		j = Fn1683(m, l2, l3, l4, d, d, l0, a+12)
		b = m.M
		e = j
	} else {
		c = 0
		i = Fn1682(m, l2, c, c, l0, a+12)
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
func Fn1691(m *base.Module, l0 int32) {
	a := m.M
	var c, p, j, y, z, A, f, g, B, C, d, D, q, h, k, r int32
	var s, l, i, n, e, t, u int32
	var b, v, w, o, x int64
	_ = D
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = c + 8
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 1 {
		*(*int32)(unsafe.Add(a, uint32(p))) = 2 - j&3 | j&-8
		return
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b = 0 - base.I64_extend_i32_s((1-j&3)*z)
	if 1029 < uint64(b+5) {
		goto c
	}
	e = base.I32_wrap_i64(b)<<4 + 20252432
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	return
c:
	if uint64(b+-1073741824) < 18446744071562067969 {
		goto d
	}
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	if g == A {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = C + -1
	Fn2197(m, g)
	a = m.M
	h = g
f:
	k = base.I32_wrap_i64(b)
	r = k >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = k ^ r - r
	s = 8
	*(*int32)(unsafe.Add(a, uint32(h+s))) = int32(uint32(k)>>30)&2 | s
	e = h
	goto a
d:
	v = b >> 63
	w = b ^ v - v
	if uint64(w) < 1152921504606846976 {
		goto g
	}
	l = 3
h:
	i = Fn1646(m, l)
	a = m.M
	if i != 0 {
		goto i
	}
	e = 0
	goto a
e:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		D = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	q = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = q + 1
j:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = l<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	n = i + 12
	o = w
k:
	*(*int32)(unsafe.Add(a, uint32(n))) = base.I32_wrap_i64(o) & 1073741823
	x = int64(uint64(o) >> 30)
	if x != 0 {
		n = n + 4
		o = x
		goto k
	}
	e = i
	goto a
g:
	l = 2
	goto h
}
func Fn1731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, p, q, r, s, t, d, e, u, v, i, c, w, j, f int32
	var b, k, l, n, o int32
	_, _ = s, w
	g = 0
	if !(g < l1) {
		h = 0
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, p, 16908101)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l2))) = h
		return h
	}
	if l1 < 536870909 {
		goto c
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, r, 16870112)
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
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if e == t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = v + -1
	Fn2197(m, e)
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
	c = Fn2372(m, i<<2+12)
	a = m.M
	if c == 0 {
		w = Fn4137(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	j = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = j + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto f
g:
	i = l1
	goto h
}
func Fn1733(m *base.Module, l0 int32) int32 {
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
	l = Fn1662(m, l0)
	b = m.M
	return l
c:
	if a == 0 {
		goto a
	}
	j = e
	goto d
}
func Fn1740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, h, i, j, k, l, e, n, f, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = 20199428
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
			l = Fn1706(m, l0, l1, b+12)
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
func Fn1782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, c, g, a, e, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = Fn1781(m, l0, l1, l2, c+12)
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
func Fn1784(m *base.Module, l0 int32) int32 {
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
	if i == 20193232 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if L&536870912 != 0 {
		goto b
	}
	N = Fn2627(m, i, 20193232)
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
func Fn1797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var i, c, j, a, f, g, h, d, e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = Fn1781(m, l0, l1, l2, c+12)
	b = m.M
	if j != -3 {
		a = *(*int32)(unsafe.Add(b, uint32(c)+12))
		if a != 0 {
			g = 1
			h = *(*int32)(unsafe.Add(b, uint32(a)))
			if 1073741823 < h {
				d = g
				e = a
			} else {
				*(*int32)(unsafe.Add(b, uint32(a))) = h + 1
				d = g
				e = a
			}
		} else {
			f = 0
			d = f
			e = f
		}
	} else {
		d = -1
		e = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = e
	m.G0 = c + 16
	return d
}
func Fn1798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var i, c, j, a, f, g, h, d, e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = Fn1781(m, l0, l1, l2, c+12)
	b = m.M
	if j != -3 {
		a = *(*int32)(unsafe.Add(b, uint32(c)+12))
		if a != 0 {
			g = 1
			h = *(*int32)(unsafe.Add(b, uint32(a)))
			if 1073741823 < h {
				d = g
				e = a
			} else {
				*(*int32)(unsafe.Add(b, uint32(a))) = h + 1
				d = g
				e = a
			}
		} else {
			f = 0
			d = f
			e = f
		}
	} else {
		d = -1
		e = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = e
	m.G0 = c + 16
	return d
}
func Fn1850(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, d, h, i, j, c, k, l, n, o, p, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(g+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if h == 0 {
		c = d
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b+16)))
		j = *(*int32)(unsafe.Add(a, uint32(b+12)))
		c = (i+j)<<2 + d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 1 {
		f = c
	} else {
		l = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
		o = base.I32_div_u_s(int32(2)<<(uint(n)%32), int32(3))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
		if p != 0 {
			e = 8
		} else {
			e = 12
		}
		f = int32(int64(c)+int64(int32(1)<<(uint(l)%32))) + o*e + 20
	}
	return f
}
func Fn1878(m *base.Module, l0 int32) {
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
func Fn1962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var k, e, c, f, d, a, g, h, i, l, n, j int32
	k = m.G0
	e = 16
	c = k - e
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l1+8)))
	d = l1 + e
	if d == 0 {
		goto a
	}
	if l2 != 0 {
		goto a
	}
	if f == 1 {
		i = d
		goto b
	}
a:
	a = 0
	g = 1
	h = Fn4244(m, d, f, l2, a, 20197008, g, g, a, a, c+12)
	b = m.M
	if h == a {
		j = a
		goto c
	}
	i = h
b:
	l = *(*int32)(unsafe.Add(b, uint32(i)))
	n = Fn2001(m, l, 284)
	b = m.M
	j = n
c:
	m.G0 = c + 16
	return j
}
func Fn2056(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4116(m, h, 16798968)
	a = m.M
	return g
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if b == 0 {
		return 20198636
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
c:
	return b
}
func Fn2135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, q, e, f, r, s, t, g, u, D, v, h, i, j, w int32
	var k, l, x, y, z, n, A, E, B, o, p, C, F, G, H, b int32
	c = 20199428
	if l2&-2 != 2 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198424 {
		goto f
	}
	q = 20198424
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto g
	}
	f = d
h:
	if f != q {
		goto i
	}
	i = 1
d:
	if i == 0 {
		b = c
		goto a
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20198424 {
		goto j
	}
	w = 20198424
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto k
	}
	l = j
l:
	if l != w {
		goto m
	}
	p = 1
e:
	if p == 0 {
		b = c
		goto a
	}
j:
	C = 8
	F = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	G = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	H = Fn2159(m, F, G, l2)
	a = m.M
	b = H
a:
	return b
b:
	i = h
	goto d
g:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if t < 1 {
		h = s
		goto b
	}
	g = e + 16
	u = t
n:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D == q {
		goto o
	}
	v = u + -1
	if v == 0 {
		h = s
		goto b
	}
	g = g + 4
	u = v
	goto n
p:
	h = 0
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if r != 0 {
		f = r
		goto h
	}
	goto p
o:
	i = 1
	goto d
c:
	p = o
	goto e
k:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if z < 1 {
		o = y
		goto c
	}
	n = k + 16
	A = z
q:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if E == w {
		goto r
	}
	B = A + -1
	if B == 0 {
		o = y
		goto c
	}
	n = n + 4
	A = B
	goto q
s:
	o = 0
	goto c
m:
	x = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if x != 0 {
		l = x
		goto l
	}
	goto s
r:
	p = 1
	goto e
}
func Fn2142(m *base.Module, l0 int32) int32 {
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
func Fn2147(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, c, d, h, i int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b = Fn2372(m, e)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		d = *(*int32)(unsafe.Add(a, _consts[27]))
		if d == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, _consts[28]))
			i = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 0, h)
			a = m.M
		}
		return b
	}
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = Fn1132(m, f)
	a = m.M
	return g
}
func Fn2166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, i, d, j, k, e, l, b, n, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if c == 0 {
		d = Fn12685(m, l1)
		a = m.M
		if -1 < d {
			e = 0
			l = Fn3050(m, l1, d, 1, e, e)
			a = m.M
			b = l
		} else {
			j = 0
			k = *(*int32)(unsafe.Add(a, _consts[1]))
			Fn4116(m, k, 16900328)
			a = m.M
			b = j
		}
		if b != 0 {
			n = Fn2167(m, l0, b)
			a = m.M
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
			return n
		}
		return 0
	}
	i = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return i
}
func Fn2206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, g, h, i, d, j, e, f int32
	_ = h
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	if c == 0 {
		goto a
	}
	b = 0
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	h = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, 2, g)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[7]))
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
	*(*int32)(unsafe.Add(a, _consts[28])) = l1
	*(*int32)(unsafe.Add(a, _consts[27])) = l0
	f = 0
c:
	return f
}
func Fn2238(m *base.Module, l0 int32) {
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
	i = Fn12373(m)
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
	Fn2215(m, 21, 17058115, 0)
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
	o = Fn12325(m, 20130276, e, b, e)
	a = m.M
	m.G0 = b + j
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[23])) = i
	goto a
h:
	k = h
	goto i
}
func Fn2245(m *base.Module) {
	a := m.M
	var e, b, f, g, h, d, c int32
	_ = h
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	if f != 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[30]))
		if g != 0 {
		} else {
			Fn2216(m, 20205664)
			a = m.M
		}
		h = 0
		d = *(*int32)(unsafe.Add(a, _consts[31]))
		if uint32(d+-1) < 2147483646 {
			c = d
		} else {
			c = 1
		}
		*(*int32)(unsafe.Add(a, _consts[29])) = c
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		Fn2252(m, 17053999, b)
		a = m.M
	}
	m.G0 = b + 16
	return
}
func Fn2302(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, d, i, j, h, k, l, e, n int32
	b = *(*int32)(unsafe.Add(a, _consts[32]))
	if 512 < uint32(l1) {
		e = 0
		n = Fn2226(m, b, l1, e, e, e)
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
	i = Fn2226(m, b, l1, d, d, d)
	a = m.M
	return i
}
func Fn2330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, d, i, j, h, k, l, e, n int32
	b = *(*int32)(unsafe.Add(a, _consts[32]))
	if 512 < uint32(l1) {
		e = 0
		n = Fn2226(m, b, l1, e, e, e)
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
	i = Fn2226(m, b, l1, d, d, d)
	a = m.M
	return i
}
func Fn2334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, d, i, j, h, k, l, e, n int32
	b = *(*int32)(unsafe.Add(a, _consts[32]))
	if 512 < uint32(l1) {
		e = 0
		n = Fn2226(m, b, l1, e, e, e)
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
	i = Fn2226(m, b, l1, d, d, d)
	a = m.M
	return i
}
func Fn2346(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, l, b, h, n, o, p, q, i, r, s, t, c, u, v int32
	var w, x, e, f, j, k, y, z int32
	if l1 == 0 {
		goto c
	}
	d = 16930684
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	l = m.G0
	b = l - 16
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-4))))
	if h != g&255 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-3))))
	if n != 253 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-2))))
	if o != 253 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1))))
	if p != 253 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-7))))
	i = 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-8))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-6))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-5))))
	c = l1 + (q<<(uint(i)%32)|r<<16|s)<<(uint(i)%32) + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u != 253 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if v != 253 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if w != 253 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if x == 253 {
		goto e
	}
b:
	Fn2380(m, l1)
	a = m.M
	Fn4734(m, d, 16912588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
f:
	e = l1 + -8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = -2459565876494606883
	j = 8
	k = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32)) ^ base.I32_rotr(f, j) + 4
	if k == 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(221), k)
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[z].(func(*base.Module, int32, int32))(m, y, e)
	a = m.M
	goto c
e:
	m.G0 = b + 16
	goto f
a:
	Fn2380(m, l1)
	a = m.M
	Fn4734(m, d, 16912610)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2380(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = base.I32_extend8_s(h)
	Fn4738(m, d, 17049063, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, c, p, q, d, r, f, s, g, h, i, j, e, k, t int32
	var l, u, v, n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	c = Fn1653(m, l1, b+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, q, 16900847)
	a = m.M
b:
	m.G0 = b + 16
	if c != -1 {
		goto c
	}
	d = 0
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	f = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if f == d {
		g = d
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f+4)))
	g = s
d:
	if g == 0 {
		e = d
		goto a
	}
	n = d
e:
	return n
a:
	k = l0 + 16
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t - e
	l = l0 + 8
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u + v*e
	n = 20198636
	goto e
c:
	h = 0
	if c < h {
		e = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c < i {
		goto f
	}
	j = i
g:
	e = j
	goto a
f:
	j = c
	goto g
}
func Fn2429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, p, d, e, q, r, s, f, t, F, u, g, h, v, w, i int32
	var j, x, y, z, k, A, G, B, l, n, o, H, C, I, J, K int32
	var D, L, N, O, b, E int32
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 20213584 {
		goto b
	}
	if c == 20214160 {
		goto b
	}
	p = 20213584
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto h
	}
	e = c
i:
	if e != p {
		goto j
	}
	h = 1
f:
	if h != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = 20214160
	i = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if i != 0 {
		goto k
	}
	j = v
l:
	if j != w {
		goto m
	}
	n = 1
g:
	if n == 0 {
		return 20199428
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 20213584 {
		goto c
	}
	if o == 20214160 {
		goto c
	}
	H = Fn2627(m, o, 20213584)
	a = m.M
	if H != 0 {
		goto c
	}
	C = l1 + 4
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	J = Fn2627(m, I, 20214160)
	a = m.M
	if J == 0 {
		goto n
	}
c:
	if l0 != l1 {
		goto o
	}
	b = 0
a:
	if b == 0 {
		goto p
	}
	return 0
d:
	h = g
	goto f
h:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if s < 1 {
		g = r
		goto d
	}
	f = d + 16
	t = s
q:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F == p {
		goto r
	}
	u = t + -1
	if u == 0 {
		g = r
		goto d
	}
	f = f + 4
	t = u
	goto q
s:
	g = 0
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if q != 0 {
		e = q
		goto i
	}
	goto s
r:
	h = 1
	goto f
e:
	n = l
	goto g
k:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if z < 1 {
		l = y
		goto e
	}
	k = i + 16
	A = z
t:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == w {
		goto u
	}
	B = A + -1
	if B == 0 {
		l = y
		goto e
	}
	k = k + 4
	A = B
	goto t
v:
	l = 0
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if x != 0 {
		j = x
		goto l
	}
	goto v
u:
	n = 1
	goto g
p:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = E + 1
w:
	return l0
n:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 20190240 {
		goto x
	}
	L = Fn2477(m, l0, l1)
	a = m.M
	b = L
	goto a
o:
	K = Fn2476(m, l0, l1)
	a = m.M
	b = K
	goto a
x:
	if D == 20193232 {
		N = Fn2477(m, l0, l1)
		a = m.M
		b = N
		goto a
	}
	O = Fn2478(m, l0, l1)
	a = m.M
	b = O
	goto a
}
func Fn2533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, c, B, h, i, j, k, C, e, f, l, D, d, n int32
	var o, E, p, b, q, F, r, G, s, t, u, v, w, x, H, g int32
	if l1 != 0 {
		goto f
	}
	Fn4147(m, 16960771, 714)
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
	F = *(*int32)(unsafe.Add(a, _consts[7]))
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
	return 20198636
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
		A = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, A, 16951298)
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
	Fn4116(m, E, 16803312)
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
func Fn2609(m *base.Module, l0 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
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
func Fn2627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, h, d, i, k, j, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if b != 0 {
		goto b
	}
	c = l0
c:
	if c != l1 {
		goto d
	}
	return 1
a:
	return e
b:
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h < 1 {
		e = g
		goto a
	}
	d = b + 16
	i = h
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == l1 {
		goto f
	}
	j = i + -1
	if j == 0 {
		e = g
		goto a
	}
	d = d + 4
	i = j
	goto e
g:
	e = base.B2i32(l1 == 20217688)
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(c+128)))
	if f != 0 {
		c = f
		goto c
	}
	goto g
f:
	return 1
}
func Fn2661(m *base.Module, l0 int32) int32 {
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
	d = 16917258
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = Fn4103(m, j, d, b)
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
	d = 16923433
	goto b
}
func Fn2699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, i, b, f, j, k, l, n, d, o, c, g, p, q, h int32
	_ = n
	e = l2 & 2147483647
	if l0 != 20217284 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	i = m.G0
	b = i - 16
	m.G0 = b
	f = 1
	if l3 == 0 {
		d = f
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if j == 0 {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16917849
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = Fn4103(m, l, 16806973, b)
	a = m.M
	d = k
c:
	m.G0 = b + 16
	if d != 0 {
		goto b
	}
	return 0
d:
	return h
a:
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = Fn850(m, p, l0, l1, e, l3)
	a = m.M
	h = q
	goto d
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(o+4)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		h = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	return c
}
func Fn2735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2764(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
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
	return 20198636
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
	A = Fn579(m, b)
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
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = Fn4103(m, E, 16857824, d)
	a = m.M
	g = D
a:
	m.G0 = d + 16
	return g
j:
	c = Fn4220(m, 20160736)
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
func Fn2792(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, f, d, n, g, o, h, p, i, q, r, c, j, s, t int32
	var k, e int32
	l = m.G0
	b = l - 16
	m.G0 = b
	f = Fn2634(m, l0, 20280804, 0)
	a = m.M
	if f != 0 {
		e = f
	} else {
		d = 0
		n = *(*int32)(unsafe.Add(a, _consts[7]))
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
			Fn2994(m, j)
			a = m.M
			s = Fn3065(m, j, 16997680, b)
			a = m.M
			if -1 < s {
				t = Fn3011(m, c+12)
				a = m.M
				k = t
			} else {
				Fn2998(m, c+12)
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
func Fn2814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, H, 16924280)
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
	A = 20198636
f:
	B = A
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	I = Fn4245(m, 16964325, e, n, n)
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
func Fn2823(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, d, h, e, i, f, j, k, l, n int32
	_ = n
	g = m.G0
	b = g - 16
	m.G0 = b
	c = Fn2634(m, l0, 20277100, 0)
	a = m.M
	if c != 0 {
	} else {
		d = 0
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		e = *(*int32)(unsafe.Add(a, uint32(h+88)))
		if e == d {
			f = d
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(e+4)))
			f = i
		}
		if f != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			k = *(*int32)(unsafe.Add(a, uint32(j+12)))
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 20277100
			l = *(*int32)(unsafe.Add(a, _consts[20]))
			n = Fn4103(m, l, 16943546, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2824(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, d, h, e, i, f, j, k, l, n int32
	_ = n
	g = m.G0
	b = g - 16
	m.G0 = b
	c = Fn2634(m, l0, 20276792, 0)
	a = m.M
	if c != 0 {
	} else {
		d = 0
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		e = *(*int32)(unsafe.Add(a, uint32(h+88)))
		if e == d {
			f = d
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(e+4)))
			f = i
		}
		if f != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			k = *(*int32)(unsafe.Add(a, uint32(j+12)))
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 20276792
			l = *(*int32)(unsafe.Add(a, _consts[20]))
			n = Fn4103(m, l, 16943546, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2825(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, d, h, e, i, f, j, k, l, n int32
	_ = n
	g = m.G0
	b = g - 16
	m.G0 = b
	c = Fn2634(m, l0, 20276880, 0)
	a = m.M
	if c != 0 {
	} else {
		d = 0
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		e = *(*int32)(unsafe.Add(a, uint32(h+88)))
		if e == d {
			f = d
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(e+4)))
			f = i
		}
		if f != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			k = *(*int32)(unsafe.Add(a, uint32(j+12)))
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 20276880
			l = *(*int32)(unsafe.Add(a, _consts[20]))
			n = Fn4103(m, l, 16943546, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, E, o, b, p, F, h, q, G, H, I, J, e, K, g, r int32
	var s, c, d, L, N, t, O, P, Q, R, S, T, u, v, i, w int32
	var x, y, j, k, U, V, z, A, f, W, X, Y, B, Z, C, aa int32
	var D, l int32
	n = 0
	E = m.G0
	o = 16
	b = E - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	p = 2
	F = m.G0
	h = F - o
	m.G0 = h
	q = 4
	G = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&q != 0 {
		goto c
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, J, 16924280)
	a = m.M
	f = I
a:
	m.G0 = h + 16
	if f == 0 {
		l = n
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, W, X)
	a = m.M
	if Y != -1 {
		goto d
	}
	B = 0
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if C == B {
		D = B
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = aa
e:
	if D != 0 {
		l = n
		goto b
	}
d:
	l = 20198636
b:
	m.G0 = b + 16
	return l
c:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn4245(m, 16965751, e, p, p)
	a = m.M
	if K == 0 {
		f = 0
		goto a
	}
	g = 1
	if e < g {
		f = g
		goto a
	}
	r = e & 3
	if uint32(e) < 4 {
		w = 0
		x = b
		goto f
	}
	s = 0
	c = l1 + 28
	d = b
g:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	t = 4
	O = *(*int32)(unsafe.Add(a, uint32(d+t)))
	P = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	R = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = *(*int32)(unsafe.Add(a, uint32(d+12)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	u = 16
	v = d + u
	i = s + t
	if e&2147483644 != i {
		s = i
		c = c + u
		d = v
		goto g
	}
	if r == 0 {
		f = g
		goto a
	}
	w = i
	x = v
f:
	y = r
	j = w<<2 + l1 + 16
	k = x
h:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	z = 4
	A = y + -1
	if A != 0 {
		y = A
		j = j + z
		k = k + z
		goto h
	}
	f = g
	goto a
}
func Fn2912(m *base.Module, l0 int32, l1 int32) int32 {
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
		return 20221412
	}
	c = Fn849(m, e)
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
func Fn2913(m *base.Module, l0 int32, l1 int32) int32 {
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
		return 20221412
	}
	c = Fn849(m, e)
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
func Fn2914(m *base.Module, l0 int32, l1 int32) int32 {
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
		return 20221412
	}
	c = Fn849(m, e)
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
func Fn2930(m *base.Module, l0 int32, l1 int32) int32 {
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
		return 20198636
	}
	c = Fn849(m, e)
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
func Fn2931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if e == 0 {
		return 20309452
	}
	c = Fn849(m, e)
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
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c
	g = c
	goto a
}
func Fn2963(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, e, n, o, p, q, r, c, f, s, t, g, h, u, d int32
	var i, v, w, j, k int32
	l = m.G0
	b = l - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	if n != p {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		h = b + 16
		u = m.G0
		d = u - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
		i = d + 12
		Fn2994(m, i)
		a = m.M
		v = Fn3065(m, i, 16838800, h)
		a = m.M
		if -1 < v {
			w = Fn3011(m, d+12)
			a = m.M
			j = w
		} else {
			Fn2998(m, d+12)
			a = m.M
			j = 0
		}
		m.G0 = d + 48
		k = j
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(e+8)))
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		r = m.G0
		c = r - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		f = c + 12
		Fn2994(m, f)
		a = m.M
		s = Fn3065(m, f, 16838792, b)
		a = m.M
		if -1 < s {
			t = Fn3011(m, c+12)
			a = m.M
			g = t
		} else {
			Fn2998(m, c+12)
			a = m.M
			g = 0
		}
		m.G0 = c + 48
		k = g
	}
	m.G0 = b + 32
	return k
}
func Fn2967(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, e, n, o, p, q, r, c, f, s, t, g, h, u, d int32
	var i, v, w, j, k int32
	l = m.G0
	b = l - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	if n != p {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		h = b + 16
		u = m.G0
		d = u - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
		i = d + 12
		Fn2994(m, i)
		a = m.M
		v = Fn3065(m, i, 16838698, h)
		a = m.M
		if -1 < v {
			w = Fn3011(m, d+12)
			a = m.M
			j = w
		} else {
			Fn2998(m, d+12)
			a = m.M
			j = 0
		}
		m.G0 = d + 48
		k = j
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(e+8)))
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		r = m.G0
		c = r - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		f = c + 12
		Fn2994(m, f)
		a = m.M
		s = Fn3065(m, f, 16838688, b)
		a = m.M
		if -1 < s {
			t = Fn3011(m, c+12)
			a = m.M
			g = t
		} else {
			Fn2998(m, c+12)
			a = m.M
			g = 0
		}
		m.G0 = c + 48
		k = g
	}
	m.G0 = b + 32
	return k
}
func Fn3091(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, e, s, t, u, v, k, w, x, d, l, y, z, A, B, C int32
	var D, E, n, j, f, F, b, g, G, H, I, J, K, L, o, h int32
	var N, i, O, p, q, P, Q, R, S, T, U, c int32
	_, _ = O, R
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if s != r {
		t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
		u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
		v = Fn3092(m, l0, t, u)
		a = m.M
		return v
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if k != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
		x = Fn3093(m, l0, k, w)
		a = m.M
		return x
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	l = 1
	if d == 0 {
		j = l
		goto c
	}
	y = Fn12698(m, d, 17243816)
	a = m.M
	if y == 0 {
		j = l
		goto c
	}
	z = Fn12698(m, d, 17243844)
	a = m.M
	if z != 0 {
		goto d
	}
	f = 2
b:
	F = m.G0
	b = F - 48
	m.G0 = b
	g = Fn3074(m, l0, b+44)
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
	A = Fn12698(m, d, 17243908)
	a = m.M
	if A == 0 {
		f = 3
		goto b
	}
	B = Fn12698(m, d, 17243940)
	a = m.M
	if B == 0 {
		f = 4
		goto b
	}
	C = Fn12698(m, d, 17243968)
	a = m.M
	if C == 0 {
		f = 5
		goto b
	}
	D = Fn12698(m, d, 17244036)
	a = m.M
	if D == 0 {
		f = 6
		goto b
	}
	E = Fn12698(m, d, 17244092)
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
	H = Fn12700(m, g)
	a = m.M
	if G != H {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, J, 16867040)
		a = m.M
		Fn2365(m, g)
		a = m.M
		c = I
		goto a
	}
	K = Fn5227(m, g, b+40, b+36, b+32, 0, f)
	a = m.M
	Fn2365(m, g)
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
	R = Fn4137(m)
	a = m.M
	c = 0
	goto a
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T = Fn742(m, S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2361(m, U)
	a = m.M
	c = T
	goto a
h:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, Q, 16868445)
	a = m.M
	c = P
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = 16928606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 1
	h = 0
	N = *(*int32)(unsafe.Add(a, _consts[40]))
	i = Fn867(m, N, 16835663, b)
	a = m.M
	if i == h {
		c = h
		goto a
	}
	O = Fn3806(m, i)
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
	Fn2144(m, i)
	a = m.M
	c = h
	goto a
}
func Fn3103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, q, r, s, e, i, j, k, t, f, b, u, v, w, x int32
	var y, c, l, z, n, g, h, d, A int32
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&16 != 0 {
		goto d
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	e = Fn3052(m, 16885718)
	a = m.M
	if e == q {
		goto b
	}
	Fn4107(m, s, r, e)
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
	Fn2144(m, e)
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
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, v, 16907759)
	a = m.M
	d = u
a:
	return d
e:
	A = Fn3099(m, l0, l1, 128)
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
		d = w*24 + 20268852
		goto a
	}
i:
	if b == 0 {
		d = 20268832
		goto a
	}
	if !(uint32(b) < 2147483631) {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, y, 16928966)
		a = m.M
		d = x
		goto a
	}
	c = Fn2372(m, b+17)
	a = m.M
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	l = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < l {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = l + 1
k:
	Fn2197(m, c)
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
	n = Fn4137(m)
	a = m.M
	if n != 0 {
		g = n
		goto l
	}
	h = 0
	goto c
}
func Fn3104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, s, t, e, j, k, h, l, u, f, b, v, w, x int32
	var y, z, c, n, A, o, g, i, d, B int32
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if q&16 != 0 {
		goto d
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	e = Fn3052(m, 16885718)
	a = m.M
	if e == r {
		goto b
	}
	Fn4107(m, t, s, e)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h&28 != 4 {
		goto e
	}
	if h&32 == 0 {
		goto f
	}
	if h&64 != 0 {
		goto g
	}
	l = 28
h:
	f = l0 + l
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < b {
		goto j
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, w, 16907759)
	a = m.M
	d = v
a:
	return d
e:
	B = Fn3099(m, l0, l1, 256)
	a = m.M
	return B
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = u
	goto i
g:
	l = 20
	goto h
j:
	if f == 0 {
		goto k
	}
	if b == 1 {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		d = x*24 + 20268852
		goto a
	}
k:
	if b == 0 {
		d = 20268832
		goto a
	}
	if !(uint32(b) < 2147483631) {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, z, 16928966)
		a = m.M
		d = y
		goto a
	}
	c = Fn2372(m, b+17)
	a = m.M
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < n {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n + 1
m:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b+16))) = uint8(A)
	g = c
n:
	if f == 0 {
		i = g
		goto c
	}
	if b == 0 {
		i = g
		goto c
	}
	base.MemoryCopy(m, g+16, f, b)
	d = g
	goto a
c:
	d = i
	goto a
l:
	o = Fn4137(m)
	a = m.M
	if o != 0 {
		g = o
		goto n
	}
	i = 0
	goto c
}
func Fn3108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, r, s, t, u, j, v, w, c, k, x, y, z, A, B int32
	var C, D, l, i, f, E, b, F, G, H, I, J, n, K, g, L int32
	var h, N, o, p, O, P, Q, R, S, T, U, d int32
	_, _ = N, Q
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if r != q {
		s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
		t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
		u = Fn3050(m, l0, l1, s, t, 0)
		a = m.M
		return u
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if j != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
		w = Fn3079(m, l0, l1, j, v)
		a = m.M
		return w
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	k = 1
	if c == 0 {
		i = k
		goto c
	}
	x = Fn12698(m, c, 17243816)
	a = m.M
	if x == 0 {
		i = k
		goto c
	}
	y = Fn12698(m, c, 17243844)
	a = m.M
	if y != 0 {
		goto d
	}
	f = 2
b:
	E = m.G0
	b = E - 48
	m.G0 = b
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1))))
	if F != 0 {
		goto e
	}
	G = Fn12685(m, l0)
	a = m.M
	if l1 == G {
		goto f
	}
e:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, I, 16912549)
	a = m.M
	d = H
a:
	m.G0 = b + 48
	return d
c:
	f = i
	goto b
d:
	z = Fn12698(m, c, 17243908)
	a = m.M
	if z == 0 {
		f = 3
		goto b
	}
	A = Fn12698(m, c, 17243940)
	a = m.M
	if A == 0 {
		f = 4
		goto b
	}
	B = Fn12698(m, c, 17243968)
	a = m.M
	if B == 0 {
		f = 5
		goto b
	}
	C = Fn12698(m, c, 17244036)
	a = m.M
	if C == 0 {
		f = 6
		goto b
	}
	D = Fn12698(m, c, 17244092)
	a = m.M
	if D != 0 {
		goto g
	}
	l = 7
h:
	i = l
	goto c
g:
	l = 8
	goto h
f:
	J = Fn5224(m, l0, b+44, b+40, b+36, 0, f)
	a = m.M
	switch J + 3 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	}
	Q = Fn4137(m)
	a = m.M
	d = 0
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T = Fn3047(m, R, S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2361(m, U)
	a = m.M
	d = T
	goto a
i:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, P, 16868445)
	a = m.M
	d = O
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = 16928606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	g = 0
	L = *(*int32)(unsafe.Add(a, _consts[42]))
	h = Fn867(m, L, 16835669, b)
	a = m.M
	if h == g {
		d = g
		goto a
	}
	N = Fn3806(m, h)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		d = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	if p != 0 {
		d = g
		goto a
	}
	Fn2144(m, h)
	a = m.M
	d = g
	goto a
}
func Fn3140(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, r, s, t, e, j, k, h, l, u, f, b, v, w, x int32
	var y, z, c, n, A, o, g, i, d, B int32
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if q&16 != 0 {
		goto d
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	e = Fn3052(m, 16885718)
	a = m.M
	if e == r {
		goto b
	}
	Fn4107(m, t, s, e)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h&28 != 4 {
		goto e
	}
	if h&32 == 0 {
		goto f
	}
	if h&64 != 0 {
		goto g
	}
	l = 28
h:
	f = l0 + l
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < b {
		goto j
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, w, 16907759)
	a = m.M
	d = v
a:
	return d
e:
	B = Fn3099(m, l0, 0, 256)
	a = m.M
	return B
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = u
	goto i
g:
	l = 20
	goto h
j:
	if f == 0 {
		goto k
	}
	if b == 1 {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		d = x*24 + 20268852
		goto a
	}
k:
	if b == 0 {
		d = 20268832
		goto a
	}
	if !(uint32(b) < 2147483631) {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, z, 16928966)
		a = m.M
		d = y
		goto a
	}
	c = Fn2372(m, b+17)
	a = m.M
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < n {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n + 1
m:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b+16))) = uint8(A)
	g = c
n:
	if f == 0 {
		i = g
		goto c
	}
	if b == 0 {
		i = g
		goto c
	}
	base.MemoryCopy(m, g+16, f, b)
	d = g
	goto a
c:
	d = i
	goto a
l:
	o = Fn4137(m)
	a = m.M
	if o != 0 {
		g = o
		goto n
	}
	i = 0
	goto c
}
func Fn3141(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, q, r, s, e, i, j, k, t, f, b, u, v, w, x int32
	var y, c, l, z, n, g, h, d, A int32
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&16 != 0 {
		goto d
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	e = Fn3052(m, 16885718)
	a = m.M
	if e == q {
		goto b
	}
	Fn4107(m, s, r, e)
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
	Fn2144(m, e)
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
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, v, 16907759)
	a = m.M
	d = u
a:
	return d
e:
	A = Fn3099(m, l0, 0, 128)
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
		d = w*24 + 20268852
		goto a
	}
i:
	if b == 0 {
		d = 20268832
		goto a
	}
	if !(uint32(b) < 2147483631) {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, y, 16928966)
		a = m.M
		d = x
		goto a
	}
	c = Fn2372(m, b+17)
	a = m.M
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	l = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < l {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = l + 1
k:
	Fn2197(m, c)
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
	n = Fn4137(m)
	a = m.M
	if n != 0 {
		g = n
		goto l
	}
	h = 0
	goto c
}
func Fn3321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, c, B, h, i, j, k, C, e, f, l, D, d, n int32
	var o, E, p, b, q, F, r, G, s, t, u, v, w, x, H, g int32
	if l1 != 0 {
		goto f
	}
	Fn4147(m, 16960771, 714)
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
	F = *(*int32)(unsafe.Add(a, _consts[7]))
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
	return 20198636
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
		A = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, A, 16951298)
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
	Fn4116(m, E, 16803312)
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
func Fn3427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, b, A, l, B, h, C, n, o, D, i, d, j, E, p int32
	var e, q, r, c, s, t, f, F, u, k, G, H, v, g, w, x int32
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	l = A + 88
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	h = 16
	C = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	n = *(*int32)(unsafe.Add(a, _consts[43]))
	o = b + h
	D = m.G0
	i = D - h
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	d = Fn3064(m, 16949066, o)
	a = m.M
	if d != 0 {
		j = 0
		E = *(*int32)(unsafe.Add(a, _consts[43]))
		if n != 0 {
			p = n
		} else {
			p = E
		}
		e = Fn3416(m, d, p, 1, l0, 0)
		a = m.M
		if e != 0 {
			q = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < q {
				c = j
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = r
				if r != 0 {
					c = j
				} else {
					Fn2144(m, e)
					a = m.M
					c = j
				}
			}
		} else {
			c = -1
		}
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
			f = c
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
				f = c
			} else {
				Fn2144(m, d)
				a = m.M
				f = c
			}
		}
	} else {
		f = -1
	}
	m.G0 = i + 16
	if -1 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		F = m.G0
		u = 16
		k = F - u
		m.G0 = k
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
		Fn4120(m, 16981736, b, 0)
		a = m.M
		m.G0 = k + u
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	v = H + 88
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = B
	if g == G {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	m.G0 = b + 32
	return
}
func Fn3441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l1 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16889239)
		a = m.M
		return s
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+h)))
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
	w = Fn4137(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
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
	c = Fn2362(m, 8208)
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
func Fn3468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var t, u, g, h, d, i, j, v, w, c, k, e, f, l, n, o int32
	var p, q, x, y, r, b, s int32
	if l0 == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, u, 16925393)
		a = m.M
		return t
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(v) < uint32(j) {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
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
	b = x
e:
	if b == 0 {
		return 0
	}
	s = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+s))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	y = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2362(m, 8208)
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
func Fn3469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16906771)
		a = m.M
		return s
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+h)))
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
	w = Fn4137(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 13
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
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
	c = Fn2362(m, 8208)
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
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16899631)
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
	w = Fn4137(m)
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
	c = Fn2362(m, 8208)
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
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16789694)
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
	w = Fn4137(m)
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
	c = Fn2362(m, 8208)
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
func Fn3485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16875268)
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
	w = Fn4137(m)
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
	c = Fn2362(m, 8208)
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
func Fn3493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16874158)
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
	w = Fn4137(m)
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
	c = Fn2362(m, 8208)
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
func Fn3494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16874238)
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
	w = Fn4137(m)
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
	c = Fn2362(m, 8208)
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
func Fn3495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16874316)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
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
	w = Fn4137(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 11
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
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
	c = Fn2362(m, 8208)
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
func Fn3496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16873169)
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
	w = Fn4137(m)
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
	c = Fn2362(m, 8208)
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
func Fn3500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16916661)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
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
	w = Fn4137(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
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
	c = Fn2362(m, 8208)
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
func Fn3501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16893340)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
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
	w = Fn4137(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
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
	c = Fn2362(m, 8208)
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
func Fn3502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16912310)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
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
	w = Fn4137(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 18
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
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
	c = Fn2362(m, 8208)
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
func Fn3506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16794695)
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
	w = Fn4137(m)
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
	c = Fn2362(m, 8208)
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
func Fn3511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l1 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16788597)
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
	w = Fn4137(m)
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
	c = Fn2362(m, 8208)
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
func Fn3512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, u, g, d, h, i, j, v, w, c, k, e, f, l, n, o int32
	var p, q, x, y, r, b, s int32
	if l1 == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, u, 16925190)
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
	x = Fn4137(m)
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
	c = Fn2362(m, 8208)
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
func Fn3514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, u, v, g, h, d, i, j, w, x, b, k, e, f, l int32
	var n, o, p, q, y, z, r, c int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16887756)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, v, 16887801)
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
	y = Fn4137(m)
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
func Fn3517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16899985)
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
	w = Fn4137(m)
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
	c = Fn2362(m, 8208)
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
func Fn3531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16872911)
		a = m.M
		return s
	}
	g = 32
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+h)))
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
	w = Fn4137(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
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
	c = Fn2362(m, 8208)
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
func Fn3532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16959988)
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
	w = Fn4137(m)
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
	c = Fn2362(m, 8208)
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
func Fn3533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, t, 16924980)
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
	w = Fn4137(m)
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
	c = Fn2362(m, 8208)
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
func Fn3575(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn1132(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[7]))
		A = Fn1132(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4137(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn1132(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2362(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3671(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 20150616
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	o = 3
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	I = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	if h == I {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = K + -1
	Fn2197(m, h)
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
	Q = Fn2574(m, f, e)
	a = m.M
	E = Q
	goto i
b:
	n = 0
	goto a
d:
	p = Fn4222(m, 20216096, o)
	a = m.M
	if p != 0 {
		b = p
		goto e
	}
	goto b
	goto b
}
func Fn3690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, d, c, i, j, k, b, l, n, o, e, p, f, q int32
	_ = p
	if uint32(l2+-1) < 2 {
		goto b
	}
	g = Fn4245(m, 16803053, l2, 1, 2)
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
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != 20198636 {
		goto c
	}
	e = 16920033
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(b))) = 16803053
	p = Fn4103(m, l, 16847981, b)
	a = m.M
	m.G0 = b + 16
	return 0
a:
	q = Fn521(m, h, f)
	a = m.M
	return q
c:
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	o = *(*int32)(unsafe.Add(a, uint32(n+12)))
	e = o
	goto d
}
func Fn3700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, f, r, s, b, t, u, g, v, w, d, c, h, i, j, k int32
	var l, n, e, o, x, p, y int32
	if uint32(l2+-1) < 2 {
		goto b
	}
	q = Fn4245(m, 16865655, l2, 1, 2)
	a = m.M
	if q != 0 {
		goto c
	}
	return 0
a:
	if b != 0 {
		goto d
	}
	g = 0
e:
	if g != 0 {
		goto f
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, w, 16927757)
	a = m.M
	return v
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = s
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 1 {
		b = f
		goto a
	}
	r = Fn571(m, f)
	a = m.M
	return r
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = Fn4220(m, 20186576)
	a = m.M
	if c == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
h:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
i:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(j+3836)))
	l = k + 4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	e = c + -8
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	o = c + -4
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n | x&3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = d
	p = j + 3824
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(l))) = e
g:
	return c
d:
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+64)))
	g = base.B2i32(u != 0)
	goto e
}
func Fn3703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, e, b, f, p, q, g, r, h, d, s, i, c, j, t int32
	var k, l int32
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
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
		s = Fn3778(m)
		a = m.M
		return s
	}
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	c = Fn3780(m, i)
	a = m.M
	if c != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if j != 0 {
		goto g
	}
	return 20198636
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
	k = 20198636
j:
	return k
i:
	k = 0
	goto j
}
func Fn3754(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = 20162340
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if l2 < d-e {
		goto g
	}
	j = 16918590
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
	l = Fn3115(m, f)
	a = m.M
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	r = Fn4108(m, l0, i, j, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	if i != s {
		goto a
	}
	c = Fn4125(m)
	a = m.M
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	v = Fn4118(m, c, u)
	a = m.M
	if v == t {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if w != 0 {
		goto b
	}
	x = Fn2171(m, c, 20294932, f)
	a = m.M
b:
	Fn4105(m, c)
	a = m.M
a:
	m.G0 = b + 16
d:
	return
e:
	h = 20162344
	goto f
g:
	j = 16912013
	goto h
}
func Fn3775(m *base.Module, l0 int32) int32 {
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
func Fn3779(m *base.Module) int32 {
	a := m.M
	var c, i, e, b, f, j, k, g, l, h, n, d int32
	c = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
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
func Fn3796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = Fn3792(m, l1)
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
				Fn2144(m, b)
				a = m.M
			}
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		g = Fn3797(m, l0, c, l1, l2)
		a = m.M
		return g
	}
	return 0
}
func Fn3798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = Fn3792(m, l1)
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
				Fn2144(m, b)
				a = m.M
			}
		}
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		g = Fn3799(m, l0, c, l1, l2)
		a = m.M
		return g
	}
	return 0
}
func Fn3801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, t, d, c, u, v, h, i, j, k, f, l, n, o, p, w int32
	var x, y, b, g, q, r, s, z int32
	_ = y
	e = 0
	t = m.G0
	d = t - 32
	m.G0 = d
	c = Fn3792(m, l1)
	a = m.M
	if c == e {
		b = e
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(c+4)))
		if u != 20216096 {
			v = Fn2158(m, c, 20283076, d+28)
			a = m.M
			if -1 < v {
				j = *(*int32)(unsafe.Add(a, uint32(d)+28))
				if j != 0 {
					k = Fn2163(m, j)
					a = m.M
					f = *(*int32)(unsafe.Add(a, uint32(d)+28))
					l = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < l {
					} else {
						n = l + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = n
						if n != 0 {
						} else {
							Fn2144(m, f)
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
								Fn2144(m, c)
								a = m.M
							}
						}
						if k != 0 {
							b = 0
						} else {
							w = 0
							x = *(*int32)(unsafe.Add(a, _consts[45]))
							*(*int32)(unsafe.Add(a, uint32(d)+20)) = 17039827
							*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
							y = Fn4103(m, x, 16847041, d+16)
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
						Fn2144(m, c)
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
				Fn2144(m, b)
				a = m.M
			}
		}
		z = Fn3797(m, l0, g, l1, l2)
		a = m.M
		return z
	}
	return 0
}
func Fn3802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, t, d, c, u, v, h, i, j, k, f, l, n, o, p, w int32
	var x, y, b, g, q, r, s, z int32
	_ = y
	e = 0
	t = m.G0
	d = t - 32
	m.G0 = d
	c = Fn3792(m, l1)
	a = m.M
	if c == e {
		b = e
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(c+4)))
		if u != 20216096 {
			v = Fn2158(m, c, 20283076, d+28)
			a = m.M
			if -1 < v {
				j = *(*int32)(unsafe.Add(a, uint32(d)+28))
				if j != 0 {
					k = Fn2163(m, j)
					a = m.M
					f = *(*int32)(unsafe.Add(a, uint32(d)+28))
					l = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < l {
					} else {
						n = l + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = n
						if n != 0 {
						} else {
							Fn2144(m, f)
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
								Fn2144(m, c)
								a = m.M
							}
						}
						if k != 0 {
							b = 0
						} else {
							w = 0
							x = *(*int32)(unsafe.Add(a, _consts[45]))
							*(*int32)(unsafe.Add(a, uint32(d)+20)) = 17039843
							*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
							y = Fn4103(m, x, 16847041, d+16)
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
						Fn2144(m, c)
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
				Fn2144(m, b)
				a = m.M
			}
		}
		z = Fn3799(m, l0, g, l1, l2)
		a = m.M
		return z
	}
	return 0
}
func Fn3805(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, o, d, f, c, p, g, h, i, j, q, r, s int32
	var e int32
	_ = s
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	if l0 != 0 {
		d = l0
	} else {
		d = 16798100
	}
	f = b + 12
	c = Fn3052(m, d)
	a = m.M
	if c != 0 {
		p = Fn1799(m, o, c, f)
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
		i = p
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
		i = -1
	}
	if i < 0 {
		e = k
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if j != 0 {
			e = j
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			q = 0
			r = *(*int32)(unsafe.Add(a, _consts[45]))
			s = Fn4103(m, r, 17043047, b)
			a = m.M
			e = q
		}
	}
	m.G0 = b + 16
	return e
}
func Fn3839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, v, d, w, x, y, k, l, g, z, h, e, A, n, b int32
	var o, i, B, C, p, D, q, r, f, j, s, t int32
	var E, F, G, H, I int64
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	d = Fn3916(m, v, l2, 1)
	a = m.M
	if d != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		x = *(*int32)(unsafe.Add(a, uint32(w+728)))
		y = Fn3914(m, x, d)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = l
			if l != 0 {
			} else {
				Fn2144(m, d)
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
		C = Fn3828(m, b, B+1)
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
func Fn3927(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn3943(m *base.Module, l0 int32) int32 {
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
func Fn3960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var x, c, y, z, A, h, B, C, i, d, D, b, j, E, F, k int32
	var G, H, e, l, f, n, o, p, I, J, g, q, r, K, L, s int32
	var t, u, v int32
	var w int64
	x = m.G0
	c = x - 32
	m.G0 = c
	y = Fn4191(m, l0, l1, c+12)
	a = m.M
	if y != 0 {
		goto d
	}
	v = -1
e:
	m.G0 = c + 32
	return v
d:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l3 != -1 {
		i = l3
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	if h != 0 {
		goto f
	}
	Fn4734(m, 16905253, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = 0
	D = m.G0
	b = D - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z | A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	j = b + 28
	E = Fn3826(m, j, 3, 20)
	a = m.M
	if d <= E {
		goto g
	}
	t = -1
h:
	m.G0 = b + 48
	if t != 0 {
		goto i
	}
	u = -1
j:
	v = u
	goto e
k:
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
	i = C
	goto c
f:
	B = *(*int32)(unsafe.Add(a, uint32(h+8)))
	goto k
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch F + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
a:
	s = 1
o:
	Fn3827(m, j)
	a = m.M
	t = s
	goto h
b:
	s = 0
	goto o
n:
	r = 4
	K = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	L = Fn3630(m, K, l4, b+r)
	a = m.M
	if L != 0 {
		goto a
	}
	goto b
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l < 1 {
		goto a
	}
	f = e + 8
	n = l
	o = 0
p:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 0 {
		g = n
		goto q
	}
	I = Fn3629(m, p, l4, b+4)
	a = m.M
	if I == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	g = J
q:
	q = o + 1
	if q < g {
		f = f + 4
		n = g
		o = q
		goto p
	}
	goto a
l:
	k = 4
	G = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	H = Fn3628(m, G, l4, b+k)
	a = m.M
	if H != 0 {
		goto a
	}
	goto b
i:
	u = d
	goto j
}
func Fn3987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, c int32
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&8 != 0 {
		i = Fn4021(m, l0, l1, 8, 1755, l2)
		a = m.M
		c = i
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		g = *(*int32)(unsafe.Add(a, _consts[8]))
		h = Fn4103(m, g, 16980960, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn4030(m *base.Module, l0 int32, l1 int32) {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
			h = *(*int32)(unsafe.Add(a, _consts[48]))
			Fn4116(m, h, 16954805)
			a = m.M
			d = -1
		}
		e = d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l4
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = e
	return
}
func Fn4046(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4062(m *base.Module, l0 int32) {
	a := m.M
	var ay, F, az, G, d, H, v, aA, l, I, aB, J, e, K, L, aC int32
	var N, O, aD, P, f, Q, w, aE, n, R, aF, S, g, T, U, aG int32
	var aH, o, aI, x, V, aJ, W, X, p, Y, q, aK, r, aL, Z, aM int32
	var aN, aO, aP, b, aa, ab, aQ, ac, h, ad, y, aR, s, ae, aS, af int32
	var i, ag, ah, aT, ai, aj, aU, ak, j, al, z, aV, t, am, aW, an int32
	var k, ao, ap, aX, c, A, aq, B, aY, aZ, ar, as, C, at, a0, a1 int32
	var u, a2, au, D, av, a3, a4, aw, a5, ax, a6, a7 int32
	var E, a8 int64
	_, _, _, _, _, _ = aI, aJ, aK, aL, aP, a2
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ay != 0 {
		goto d
	}
	F = l0 + 8
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1 <= az {
		goto e
	}
	l = 0
f:
	I = l0 + 4
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if aB <= l {
		goto g
	}
	J = l
	e = l<<3 + l0 + 12
h:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K == 0 {
		goto i
	}
	Fn2361(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
i:
	Fn4071(m, e)
	a = m.M
	L = J + 1
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	if L < aC {
		J = L
		e = e + 8
		goto h
	}
g:
	Fn2361(m, l0)
	a = m.M
	return
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if N != 0 {
		goto j
	}
	O = l0 + 8
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1 <= aD {
		goto k
	}
	n = 0
l:
	R = l0 + 4
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if aF <= n {
		goto m
	}
	S = n
	g = n<<3 + l0 + 12
n:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T == 0 {
		goto o
	}
	Fn2361(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
o:
	Fn4071(m, g)
	a = m.M
	U = S + 1
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if U < aG {
		S = U
		g = g + 8
		goto n
	}
m:
	Fn2361(m, l0)
	a = m.M
	return
e:
	G = 0
	d = l0 + 12
p:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H == 0 {
		goto q
	}
	Fn2361(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
q:
	Fn4071(m, d)
	a = m.M
	v = G + 1
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	if v < aA {
		G = v
		d = d + 8
		goto p
	}
	l = v
	goto f
j:
	E = *(*int64)(unsafe.Add(a, uint32(N+8)))
	aH = m.G0
	o = aH - 16
	m.G0 = o
	if E < 0 {
		goto r
	}
	aI = 920
	x = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if x != 0 {
		goto s
	}
	V = 1
t:
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(V)
	if x == 0 {
		goto u
	}
	aJ = Fn4595(m, 20243960, -1, 0)
	a = m.M
u:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[50]))
	if X == W {
		q = W
		goto a
	}
	p = X
v:
	a8 = *(*int64)(unsafe.Add(a, uint32(p+3648)))
	if E != a8 {
		goto w
	}
	q = p
a:
	aK = 920
	r = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	aL = base.B2i32(r == 1)
	if r == 1 {
		goto x
	}
	Z = r
y:
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(Z)
	if r == 1 {
		goto z
	}
	Fn4611(m, 20243960)
	a = m.M
z:
	if q != 0 {
		b = q
		goto b
	}
r:
	aM = Fn4117(m)
	a = m.M
	if aM != 0 {
		b = 0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = E
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[51]))
	aP = Fn4103(m, aO, 16945370, o)
	a = m.M
	b = aN
b:
	m.G0 = o + 16
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if aa != 0 {
		goto A
	}
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	P = 0
	f = l0 + 12
B:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == 0 {
		goto C
	}
	Fn2361(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
C:
	Fn4071(m, f)
	a = m.M
	w = P + 1
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if w < aE {
		P = w
		f = f + 8
		goto B
	}
	n = w
	goto l
D:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if ai != 0 {
		goto E
	}
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	V = x
	goto t
F:
	q = 0
	goto a
w:
	Y = *(*int32)(unsafe.Add(a, uint32(p+3644)))
	if Y != 0 {
		p = Y
		goto v
	}
	goto F
x:
	Z = 0
	goto y
A:
	if b != aa {
		goto D
	}
	ab = l0 + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1 <= aQ {
		goto G
	}
	s = 0
H:
	ae = l0 + 4
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aS <= s {
		goto I
	}
	af = s
	i = s<<3 + l0 + 12
J:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if ag == 0 {
		goto K
	}
	Fn2361(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
K:
	Fn4071(m, i)
	a = m.M
	ah = af + 1
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ah < aT {
		af = ah
		i = i + 8
		goto J
	}
I:
	Fn2361(m, l0)
	a = m.M
	return
G:
	ac = 0
	h = l0 + 12
L:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad == 0 {
		goto M
	}
	Fn2361(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
M:
	Fn4071(m, h)
	a = m.M
	y = ac + 1
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if y < aR {
		ac = y
		h = h + 8
		goto L
	}
	s = y
	goto H
N:
	c = b + 20
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A != 0 {
		goto O
	}
	aq = 1
P:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aq)
	if A == 0 {
		goto Q
	}
	Fn4610(m, c)
	a = m.M
Q:
	B = b + 24
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aY == aZ {
		goto R
	}
	ar = b + 3640
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	C = b + 16 + as*12
	*(*int32)(unsafe.Add(a, uint32(C+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(C+24))) = l0
	*(*int32)(unsafe.Add(a, uint32(C+20))) = 1761
	at = 1
	a0 = base.I32_rem_s(as+at, int32(300))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a1 + at
R:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a2 = base.B2i32(u == 1)
	if u == 1 {
		goto S
	}
	au = u
T:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(au)
	if u == 1 {
		goto U
	}
	Fn4611(m, c)
	a = m.M
U:
	D = *(*int32)(unsafe.Add(a, uint32(b+8)))
	av = D + 64
	a3 = Fn12504(m, av)
	a = m.M
	if a3 != 0 {
		goto V
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if a4 == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if a5 != b {
		goto c
	}
	ax = aw + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 | 4
c:
	a7 = Fn12508(m, av)
	a = m.M
	if a7 != 0 {
		goto W
	}
	return
E:
	if b != ai {
		goto N
	}
	aj = l0 + 8
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1 <= aU {
		goto X
	}
	t = 0
Y:
	am = l0 + 4
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if aW <= t {
		goto Z
	}
	an = t
	k = t<<3 + l0 + 12
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if ao == 0 {
		goto ab
	}
	Fn2361(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
ab:
	Fn4071(m, k)
	a = m.M
	ap = an + 1
	aX = *(*int32)(unsafe.Add(a, uint32(am)))
	if ap < aX {
		an = ap
		k = k + 8
		goto aa
	}
Z:
	Fn2361(m, l0)
	a = m.M
	return
X:
	ak = 0
	j = l0 + 12
ac:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if al == 0 {
		goto ad
	}
	Fn2361(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
ad:
	Fn4071(m, j)
	a = m.M
	z = ak + 1
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if z < aV {
		ak = z
		j = j + 8
		goto ac
	}
	t = z
	goto Y
O:
	aq = A
	goto P
S:
	au = 0
	goto T
W:
	Fn4734(m, 16955572, 16953150)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn4734(m, 16955572, 16953118)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4075(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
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
	f = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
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
	return
}
func Fn4126(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, e, b, f, d, g, c, h int32
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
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
func Fn4128(m *base.Module, l0 int32) {
	a := m.M
	var h, i, d, b, c, e, f, g int32
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	d = *(*int32)(unsafe.Add(a, uint32(i+92)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if l0 == 20198636 {
		c = h
	} else {
		c = l0
	}
	if c == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = e + 1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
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
	return
}
func Fn4132(m *base.Module) {
	a := m.M
	var h, c, i, d, e, b, j, f, g int32
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	i = *(*int32)(unsafe.Add(a, uint32(c+92)))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == h {
	} else {
		if d == 20198636 {
		} else {
			e = c + 88
			b = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = 0
			j = *(*int32)(unsafe.Add(a, uint32(b+4)))
			Fn4107(m, c, j, b)
			a = m.M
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
	}
	return
}
func Fn4140(m *base.Module, l0 int32, l1 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	if n == E {
		goto j
	}
	if n != 27 {
		goto k
	}
	H = Fn6923(m)
	a = m.M
	if H != 0 {
		goto a
	}
k:
	I = Fn5259(m, n)
	a = m.M
	e = I
l:
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	l = Fn4647(m, 17037604, k)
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
	Fn2144(m, e)
	a = m.M
d:
	if l == 0 {
		goto a
	}
	f = Fn861(m, l0, l, 0)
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
	Fn2144(m, l)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn4107(m, G, K, f)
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
	Fn2144(m, f)
	a = m.M
a:
	m.G0 = k + 64
	return 0
i:
	L = 0
	g = *(*int32)(unsafe.Add(a, _consts[23]))
	o = Fn12685(m, l1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	if N == L {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	Q = Fn3050(m, l1, o, O, P, 0)
	a = m.M
	c = Q
f:
	if c == 0 {
		goto c
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = g
	Y = m.G0
	b = Y - 64
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	if g == X {
		goto n
	}
	if g != 27 {
		goto o
	}
	aa = Fn6923(m)
	a = m.M
	if aa != 0 {
		goto b
	}
o:
	ab = Fn5259(m, g)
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
	ad = Fn4647(m, 17037609, b+16)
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
	Fn2144(m, d)
	a = m.M
g:
	if i == 0 {
		goto b
	}
	j = Fn861(m, l0, i, 0)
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
	Fn2144(m, i)
	a = m.M
h:
	if j == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn4107(m, Z, af, j)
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
	Fn2144(m, j)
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
	Fn2144(m, c)
	a = m.M
c:
	return 0
j:
	J = Fn3052(m, 16864160)
	a = m.M
	e = J
	goto l
m:
	v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	if v != 0 {
		R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
		S = Fn3079(m, l1, o, v, R)
		a = m.M
		c = S
		goto f
	}
	T = Fn4789(m, h)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(T+76)))
	V = Fn3094(m, U)
	a = m.M
	W = Fn3105(m, l1, o, V, 0)
	a = m.M
	c = W
	goto f
n:
	ac = Fn3052(m, 16864160)
	a = m.M
	d = ac
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ae = Fn4647(m, 17037604, b)
	a = m.M
	i = ae
	goto r
}
func Fn4184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	y := m.M
	var d, x, f, a, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, b, u, e, v, w, c int32
	d = 2147483647
	if l0 < 0 {
		c = d
		goto c
	}
	if 254 < uint32(l0) {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(y, uint32(l0)+uint32(_consts[52]))))
	if l0 != x {
		c = d
		goto c
	}
d:
	switch l0 {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		f = 0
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
	f = -1
e:
	a = f
a:
	switch l0 {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		t = 0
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
	t = -1
Q:
	b = t
b:
	if a < 0 {
		c = d
		goto c
	}
	if b < 0 {
		c = d
		goto c
	}
	u = b - a
	if l2 != 0 {
		goto al
	}
	e = 0
am:
	if l0&2147483646 != 264 {
		goto an
	}
	v = e
ao:
	if l0 != 263 {
		goto ap
	}
	w = e
aq:
	c = w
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
	s = 1
	b = l1&s + s
	goto b
aj:
	r = 1
	b = l1&r + r
	goto b
ai:
	q = 1
	b = l1&q + q
	goto b
Z:
	p = 1
	b = l1&p + p
	goto b
ah:
	o = 1
	b = l1&o + o
	goto b
ag:
	n = 1
	b = l1&n + n
	goto b
af:
	l = 1
	b = l1&l + l
	goto b
ae:
	k = 1
	b = l1&k + k
	goto b
ad:
	j = 1
	b = l1&j + j
	goto b
ac:
	i = 1
	b = l1&i + i
	goto b
Y:
	h = 1
	b = l1&h + h
	goto b
ak:
	g = 1
	b = l1&g + g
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
	e = u
	goto am
an:
	v = u
	goto ao
ap:
	w = v
	goto aq
}
func Fn4201(m *base.Module, l0 int32) {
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
func Fn4231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		k = Fn4230(m, l0, l0+16, j, l1, b+12, 0)
		a = m.M
		d = k
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, i, 16924329)
		a = m.M
		d = h
	}
	m.G0 = b + 16
	return d
}
func Fn4234(m *base.Module, l0 int32, l1 int32) int32 {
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
		Fn2365(m, p)
		a = m.M
	}
	return l0
}
func Fn4237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, c, h int32
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	if l3 != 20198636 {
		f = *(*int32)(unsafe.Add(a, uint32(l3+4)))
		g = *(*int32)(unsafe.Add(a, uint32(f+12)))
		c = g
	} else {
		c = 16920033
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	h = Fn4103(m, e, 16847981, b)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn4248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, e, h, i, j, f, b, k, l, n, o, p, q, r, d int32
	_, _, _ = i, n, r
	g = m.G0
	c = g - 16
	m.G0 = c
	e = 1
	if l1 == 0 {
		d = e
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		if h == 20190240 {
			o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
			if o == 0 {
				d = e
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = l0
				p = 0
				q = *(*int32)(unsafe.Add(a, _consts[8]))
				r = Fn4103(m, q, 16806929, c)
				a = m.M
				d = p
			}
		} else {
			i = 0
			j = m.G0
			f = 16
			b = j - f
			m.G0 = b
			*(*int32)(unsafe.Add(a, uint32(b))) = 16961155
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2949
			k = *(*int32)(unsafe.Add(a, _consts[7]))
			l = *(*int32)(unsafe.Add(a, _consts[6]))
			n = Fn4108(m, k, l, 16879944, b)
			a = m.M
			m.G0 = b + f
			d = 0
		}
	}
	m.G0 = c + 16
	return d
}
func Fn4249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, e, h, i, j, f, b, k, l, n, o, p, q, r, d int32
	_, _, _ = i, n, r
	g = m.G0
	c = g - 16
	m.G0 = c
	e = 1
	if l1 == 0 {
		d = e
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		if h == 20216096 {
			o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
			if o == 0 {
				d = e
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = l0
				p = 0
				q = *(*int32)(unsafe.Add(a, _consts[8]))
				r = Fn4103(m, q, 16806393, c)
				a = m.M
				d = p
			}
		} else {
			i = 0
			j = m.G0
			f = 16
			b = j - f
			m.G0 = b
			*(*int32)(unsafe.Add(a, uint32(b))) = 16961155
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2967
			k = *(*int32)(unsafe.Add(a, _consts[7]))
			l = *(*int32)(unsafe.Add(a, _consts[6]))
			n = Fn4108(m, k, l, 16879944, b)
			a = m.M
			m.G0 = b + f
			d = 0
		}
	}
	m.G0 = c + 16
	return d
}
func Fn4259(m *base.Module) {
	a := m.M
	var e, c, f, g, h, i, b, j, k, l, n, d, o, p, q int32
	_, _, _ = g, l, p
	e = m.G0
	c = e - 16
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if f != 0 {
	} else {
		g = 0
		h = 1
		*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(h)
		i = m.G0
		b = i - 32
		m.G0 = b
		j = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
		if j != 0 {
		} else {
			k = 1
			*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(k)
			*(*int32)(unsafe.Add(a, uint32(b+16))) = 17002683
			*(*int32)(unsafe.Add(a, uint32(b))) = 17001840
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16999354
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16963019
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17000072
			l = Fn4663(m, 20515728, 73, 16847792, b)
			a = m.M
		}
		m.G0 = b + 32
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16967800
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20515728
		*(*int32)(unsafe.Add(a, uint32(c))) = 17001846
		n = m.G0
		d = n - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
		o = *(*int32)(unsafe.Add(a, uint32(d)+12))
		p = Fn12661(m, 20537056, 300, 16847961, o)
		a = m.M
		q = 0
		*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(q)
		m.G0 = d + 16
	}
	m.G0 = c + 16
	return
}
func Fn4260(m *base.Module) int32 {
	a := m.M
	var e, c, f, g, h, i, b, j, k, l, n, d, o, p, q int32
	_, _, _ = g, l, p
	e = m.G0
	c = e - 16
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if f != 0 {
	} else {
		g = 0
		h = 1
		*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(h)
		i = m.G0
		b = i - 32
		m.G0 = b
		j = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
		if j != 0 {
		} else {
			k = 1
			*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(k)
			*(*int32)(unsafe.Add(a, uint32(b+16))) = 17002683
			*(*int32)(unsafe.Add(a, uint32(b))) = 17001840
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16999354
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16963019
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17000072
			l = Fn4663(m, 20515728, 73, 16847792, b)
			a = m.M
		}
		m.G0 = b + 32
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16967800
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20515728
		*(*int32)(unsafe.Add(a, uint32(c))) = 17001846
		n = m.G0
		d = n - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
		o = *(*int32)(unsafe.Add(a, uint32(d)+12))
		p = Fn12661(m, 20537056, 300, 16847961, o)
		a = m.M
		q = 0
		*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(q)
		m.G0 = d + 16
	}
	m.G0 = c + 16
	return 20537056
}
func Fn4301(m *base.Module, l0 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, _consts[56]))
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4107(m, W, V, N)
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
	if z != 20235928 {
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
	if z != 20235716 {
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
func Fn4323(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = *(*int32)(unsafe.Add(a, _consts[57]))
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4107(m, P, O, l1)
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
	j = Fn2165(m, l1)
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
	if l != 20235928 {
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
	u = Fn2162(m, l1, s, 2)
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
	if l != 20235716 {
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
	A = Fn2162(m, l1, J, 2)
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
func Fn4334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, b, i, j, k, l, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = m.T0[f].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(g+c&(h+-1)<<2)))
	if d == 0 {
		goto a
	}
	b = d
c:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if i != c {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	if l == 0 {
		goto b
	}
	return b
a:
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		b = e
		goto c
	}
	goto a
	goto a
}
func Fn4338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4369(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	if base.B2i32(h&256 != 0) == 0 {
		d = c
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	j = Fn4103(m, i, 16810184, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
}
func Fn4392(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, f, g, r, h, c, s, i, j, k, t, u, l, d, v int32
	var n, o, p, w, e int32
	q = m.G0
	b = q - 16
	m.G0 = b
	f = -1
	g = l0 + 3844
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = b + 12
	c = Fn3052(m, 16964015)
	a = m.M
	if c != 0 {
		s = Fn1799(m, r, c, h)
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
		k = s
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		k = -1
	}
	if k < 1 {
		e = f
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+3872))) = t
		u = *(*int32)(unsafe.Add(a, uint32(g)))
		l = b + 12
		d = Fn3052(m, 16963999)
		a = m.M
		if d != 0 {
			v = Fn1799(m, u, d, l)
			a = m.M
			n = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < n {
			} else {
				o = n + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = o
				if o != 0 {
				} else {
					Fn2144(m, d)
					a = m.M
				}
			}
			p = v
		} else {
			*(*int32)(unsafe.Add(a, uint32(l))) = 0
			p = -1
		}
		if p < 1 {
			e = f
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(l0+3876))) = w
			e = 0
		}
	}
	m.G0 = b + 16
	return e
}
func Fn4422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, v, g, w, h, i, x, y, j, z, k, A, l, B, n, c int32
	var o, p, C, D, q, r, E, b, F, s, G, d, H, I, e, J int32
	var t, u int32
	f = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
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
		x = *(*int32)(unsafe.Add(a, _consts[60]))
		y = *(*int32)(unsafe.Add(a, _consts[7]))
		j = *(*int32)(unsafe.Add(a, uint32(y+88)))
		if j == i {
			k = i
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(j+4)))
			k = z
		}
		A = Fn4118(m, k, x)
		a = m.M
		if A == 0 {
			C = 0
			D = *(*int32)(unsafe.Add(a, _consts[7]))
			Fn4836(m, D, C)
			a = m.M
		} else {
			l = 0
			B = *(*int32)(unsafe.Add(a, _consts[7]))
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
						Fn2144(m, c)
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
				Fn2144(m, l2)
				a = m.M
			}
		}
	}
	Fn4760(m, l1)
	a = m.M
	E = 0
	b = *(*int32)(unsafe.Add(a, _consts[7]))
	if b == E {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(b+120)))
		if F == 0 {
		} else {
			Fn4009(m, b)
			a = m.M
		}
		s = b + 16
		G = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = G & -17
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b+32))) = d
		*(*int32)(unsafe.Add(a, _consts[0])) = d
		*(*int32)(unsafe.Add(a, _consts[7])) = d
		H = *(*int32)(unsafe.Add(a, uint32(b+8)))
		Fn4269(m, H, b, d)
		a = m.M
	}
	if l0 == 0 {
	} else {
		Fn4781(m, l0)
		a = m.M
	}
	I = m.G0
	e = I - 16
	m.G0 = e
	if l1 == 0 {
		Fn4734(m, 16913949, 17037819)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		J = *(*int32)(unsafe.Add(a, _consts[7]))
		if l1 == J {
			*(*int32)(unsafe.Add(a, uint32(e))) = l1
			Fn4738(m, 16913949, 16791537, e)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			t = 0
			Fn4763(m, l1, t, t)
			a = m.M
			u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
			if l1 != u+114856 {
				Fn2361(m, l1)
				a = m.M
			} else {
				base.MemoryCopy(m, l1, int32(17484064), int32(840))
				*(*int32)(unsafe.Add(a, uint32(u+3700))) = l1
			}
			m.G0 = e + 16
			return
		}
	}
}
func Fn4432(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if l1 != 20198636 {
		goto f
	}
	j = 16920033
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16889347
	A = Fn4103(m, x, 16847981, b)
	a = m.M
	m.G0 = b + 16
	return 0
e:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = Fn4385(m, l1)
	a = m.M
	if n < k {
		t = k
		goto d
	}
	if n != 0 {
		goto h
	}
	return 20198636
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
	E = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn4115(m, l, E, 16844668)
	a = m.M
	e = D
a:
	m.G0 = c + 16
	t = e
	goto d
i:
	F = Fn508(m, g, l1, c+12)
	a = m.M
	if F < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if o == 20198044 {
		e = h
		goto a
	}
	G = Fn2627(m, o, 20198044)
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
	Fn2144(m, d)
	a = m.M
c:
	i = Fn2091(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if i == 0 {
		goto b
	}
	H = Fn510(m, g, l1, i)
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
	Fn2144(m, f)
	a = m.M
b:
	e = 0
	goto a
}
func Fn4434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, i, j, b, k, l, n, d, o, p, e, f int32
	_ = o
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&16 != 0 {
		p = Fn4386(m, l1, c+12)
		a = m.M
		if p != 0 {
			e = 20150632
		} else {
			e = 20150616
		}
		f = e
	} else {
		j = m.G0
		b = j - 16
		m.G0 = b
		k = *(*int32)(unsafe.Add(a, _consts[8]))
		if l1 != 20198636 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			n = *(*int32)(unsafe.Add(a, uint32(l+12)))
			d = n
		} else {
			d = 16920033
		}
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16859831
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
		*(*int32)(unsafe.Add(a, uint32(b))) = 16889359
		o = Fn4103(m, k, 16847981, b)
		a = m.M
		m.G0 = b + 16
		f = 0
	}
	m.G0 = c + 32
	return f
}
func Fn4439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, d, e, k, l, n, f, o, w, p, g, h, q, x, y int32
	var z, r, s, i, A, t, B, u, b, C, v int32
	_ = y
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 20198044 {
		goto c
	}
	j = 20198044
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
	C = Fn1648(m, b)
	a = m.M
	v = C
i:
	return v
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20198044 {
		goto e
	}
	x = Fn2627(m, q, 20198044)
	a = m.M
	if x != 0 {
		goto e
	}
	y = Fn4136(m)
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
	s = Fn2103(m, l1)
	a = m.M
	if s != -1 {
		b = s
		goto a
	}
	i = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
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
func Fn4440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, d, e, k, l, n, f, o, w, p, g, h, q, x, y int32
	var z, r, s, i, A, t, B, u, b, C, v int32
	_ = y
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 20198044 {
		goto c
	}
	j = 20198044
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
	C = Fn1648(m, b)
	a = m.M
	v = C
i:
	return v
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20198044 {
		goto e
	}
	x = Fn2627(m, q, 20198044)
	a = m.M
	if x != 0 {
		goto e
	}
	y = Fn4136(m)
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
	s = Fn2103(m, l1)
	a = m.M
	if s != -1 {
		b = s
		goto a
	}
	i = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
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
func Fn4603(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var i, b, d, e, c, f, j, g, k, l, h int32
	_ = k
	i = m.G0
	b = i - 16
	m.G0 = b
b:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d == 0 {
		goto c
	}
	e = 1
	if d != e {
		goto a
	}
	h = e
d:
	m.G0 = b + 16
	return h
a:
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(j)
	g = 1
	k = Fn4673(m, l0, b+15, g, l1, 0, l2)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = base.B2i32(l == g)
	goto d
c:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 0 {
		goto e
	}
	f = 2
f:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	if c != 0 {
		goto b
	}
	goto a
e:
	f = c
	goto f
}
func Fn4639(m *base.Module) int32 {
	a := m.M
	var o, e, j, p, q, k, g, r, h, i, b, s, c, f, t, u int32
	var v, w, x, l, n, y, z, A, d int32
	_, _ = w, A
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	j = *(*int32)(unsafe.Add(a, _consts[61]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if p&8 == o {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(j+28)))
	k = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[62])))
	if k != 0 {
		goto d
	}
c:
	g = 0
	r = Fn850(m, e, 20214160, g, g, g)
	a = m.M
	return r
d:
	h = 20214160
	i = 0
	b = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, i, i, i)
	a = m.M
	s = m.G0
	c = s - 64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if b != 0 {
		goto e
	}
	if f == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if t != 0 {
		d = 0
		goto a
	}
f:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	w = Fn4108(m, e, v, 16878702, c+16)
	a = m.M
	d = u
a:
	m.G0 = c + 64
	return d
e:
	if f == 0 {
		d = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if x == 0 {
		d = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	A = Fn4133(m, e, z, 16797469, c+48)
	a = m.M
	d = y
	goto a
}
func Fn4662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, l, n, c, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e = l1 & 255
	if d == e {
		k = b
		goto a
	}
	f = b
	g = d
d:
	h = g & 255
	i = h + -32
	if 26 < uint32(i) {
		goto e
	}
	if int32(1)<<(uint(i)%32)&67112961 != 0 {
		goto b
	}
e:
	if h == 9 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, n, 16802958)
	a = m.M
	return l
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + base.B2i32(l1 != 0)
	return 1
c:
	k = c
	goto a
b:
	c = f + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j != e {
		f = c
		g = j
		goto d
	}
	goto c
	goto c
}
func Fn4691(m *base.Module, l0 int32, l1 int32) {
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
func Fn4750(m *base.Module, l0 int32) {
	a := m.M
	var b, i, d, e, c, f, g int32
	var h int64
	b = Fn3052(m, 16913629)
	a = m.M
	if b != 0 {
		i = Fn4396(m, b)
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
				Fn2144(m, c)
				a = m.M
			}
		}
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16923291
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16913596
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn4751(m *base.Module, l0 int32) {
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
	c = Fn12550(m, h, h)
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
	i = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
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
	k = 16968949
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 17057503
	t = m.G0
	p = 16
	n = t - p
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5038(m, 20299796, u, 16859377, b)
	a = m.M
	m.G0 = n + p
a:
	m.G0 = b + 16
	return
}
func Fn4766(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+3704)))
	if c == 0 {
		e = 0
		b = *(*int32)(unsafe.Add(a, _consts[7]))
		if b == e {
			h = *(*int32)(unsafe.Add(a, _consts[5]))
			i = Fn12625(m, h)
			a = m.M
			Fn4723(m, i, 1, 16888661, 17037819, -1)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b+8)))
			if f == l0 {
				*(*int32)(unsafe.Add(a, uint32(l0+3704))) = b
				return 0
			}
			g = *(*int32)(unsafe.Add(a, _consts[48]))
			Fn4116(m, g, 16866224)
			a = m.M
			return -1
		}
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[64]))
		Fn4116(m, d, 16903935)
		a = m.M
		return -1
	}
}
func Fn4792(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	if l0 == 0 {
		d = *(*int32)(unsafe.Add(a, _consts[5]))
		e = Fn12625(m, d)
		a = m.M
		Fn4723(m, e, 1, 16791564, 17037819, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = b
		*(*int32)(unsafe.Add(a, _consts[7])) = b
		Fn4763(m, l0, 1, b)
		a = m.M
		c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if l0 != c+114856 {
			Fn2361(m, l0)
			a = m.M
			return
		}
		base.MemoryCopy(m, l0, int32(17484064), int32(840))
		*(*int32)(unsafe.Add(a, uint32(c+3700))) = l0
		return
	}
}
func Fn4806(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, n, c, o, p, q, r, e, s, f, g, t, h int32
	var i, u, v, j, w int32
	_ = r
	k = 0
	b = *(*int32)(unsafe.Add(a, _consts[7]))
	if b == k {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if l != 0 {
	}
	d = b + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n & -17
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = c
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, _consts[7])) = c
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn4267(m, o, b, c)
	a = m.M
b:
	if l0 == 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if q != 0 {
		goto e
	}
	Fn3722(m, l0)
	a = m.M
e:
	Fn4268(m, l0)
	a = m.M
	r = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = l0
	e = 8
	s = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 1
	f = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g&e != 0 {
		j = g
		goto f
	}
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[65]))
	if h == t {
		goto g
	}
	i = h + 16
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u & -9
g:
	*(*int32)(unsafe.Add(a, _consts[65])) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	j = v | 8
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = j | 16
	w = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if w == 0 {
		goto a
	}
	Fn4010(m, l0)
	a = m.M
a:
	return b
d:
	Fn4734(m, 16899731, 16914460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn4734(m, 16899731, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, E, l, f, n, o, p, h, F, c, i, G, H, I, J int32
	var q, r, d, K, s, L, t, j, u, v, N, e, w, x, y, z int32
	var O, A, g, B, C, D int32
	_ = L
	b = Fn1649(m, l1)
	a = m.M
	if b != 0 {
		goto g
	}
	k = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	l = E + 88
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if f == k {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	return 1
g:
	p = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	F = m.G0
	c = F - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(h+p)))
	if i == 20213584 {
		goto b
	}
	if i == 20214160 {
		goto b
	}
	G = Fn2627(m, i, 20213584)
	a = m.M
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h+4)))
	I = Fn2627(m, H, 20214160)
	a = m.M
	if I != 0 {
		goto b
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	e = -1
a:
	m.G0 = c + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	y = 1
	switch e + y {
	case 0:
		goto h
	default:
	case 2:
		D = y
		goto i
	}
	D = 0
i:
	return D
b:
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if J != 20225472 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if q != -1 {
		v = q
		goto f
	}
j:
	r = Fn2165(m, b)
	a = m.M
	if r != -1 {
		v = r
		goto f
	}
	d = Fn4125(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if K == s {
		goto k
	}
	Fn4105(m, d)
	a = m.M
	e = -1
	goto a
f:
	N = Fn2442(m, h, b, v, c+12)
	a = m.M
	e = N
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	L = Fn4103(m, s, 17037031, c)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		e = -1
		goto a
	}
	j = -1
	u = t + j
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		e = j
		goto a
	}
	Fn2144(m, d)
	a = m.M
	e = j
	goto a
h:
	z = 0
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	A = O + 88
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	if g == z {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	return 1
}
func Fn4894(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var d, i, b, e, j, k, f, l, g, n, o, h int32
	var c, p int64
	_ = o
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[23])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l0
	c = *(*int64)(unsafe.Add(a, uint32(b+8)))
	if uint64(c+-67908586878892801) < 18310926899920143615 {
		goto a
	}
	e = 0
	Fn12521(m, c, e, l1+32, l1+36, e, l1+40)
	a = m.M
	p = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	j = Fn12519(m, c+p, l1)
	a = m.M
	if -1 < j {
		f = l1
		goto b
	}
a:
	k = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = 61
	f = k
b:
	if f != 0 {
		h = d
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
d:
	g = 0
	n = *(*int32)(unsafe.Add(a, _consts[66]))
	o = Fn4139(m, n, g, g)
	a = m.M
	h = -1
c:
	m.G0 = b + 16
	return h
}
func Fn4906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, c, i, j int32
	if l0&-2 != 20220880 {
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
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(h)
	c = l2 + 2
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i&7<<1)+uint32(_consts[67]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	return
b:
	b = -57
	goto c
}
func Fn4949(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn4950(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn4989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, h, c, i, j, k, d, l, n int32
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(f+56)))
	b = g + -1
	if 2 < uint32(b) {
		c = 16886778
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[68])))
		c = h
	}
	Fn4116(m, e, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	k = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	d = 1
	l = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Fn4157(m, i, j, k+d, l, n+d)
	a = m.M
	return
}
func Fn5031(m *base.Module) int32 {
	a := m.M
	var c, d, n, o, p, k, e, q, r, G, h, s, t, u, v, w int32
	var f, b, H, I, x, i, y, z, l, J, K, L, N, O, j, A int32
	var B, C, D, E, F, g int32
	c = 0
	d = Fn1558(m, c)
	a = m.M
	if d == c {
		f = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[69]))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto c
	}
	p = o
	k = n + 8
j:
	e = Fn3052(m, p)
	a = m.M
	if e != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		f = c
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		goto d
	}
	f = c
a:
	b = f
l:
	if b == 0 {
		g = c
		goto b
	}
	if b == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&2 != 0 {
		goto n
	}
m:
	Fn4147(m, 16960581, 3235)
	a = m.M
	l = -1
e:
	if l != 0 {
		goto o
	}
	if b == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&2 != 0 {
		goto q
	}
p:
	Fn4147(m, 16960581, 3284)
	a = m.M
	j = 0
r:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		g = j
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		F = j
		goto f
	}
	g = j
b:
	return g
c:
	f = d
	goto a
s:
	if 1073741823 < h {
		goto g
	}
	v = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w != 0 {
		p = w
		k = k + 8
		goto j
	}
	goto c
d:
	Fn2144(m, d)
	a = m.M
	b = 0
	goto l
k:
	G = Fn1567(m, d, e)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < G {
		goto s
	}
	if 1073741823 < h {
		goto h
	}
	s = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto h
	}
	Fn2144(m, e)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		f = c
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		f = c
		goto a
	}
	goto d
f:
	Fn2144(m, b)
	a = m.M
	g = F
	goto b
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		g = c
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = 0
	if D != 0 {
		g = E
		goto b
	}
	F = E
	goto f
n:
	x = 0
	i = Fn1586(m, b, x, x)
	a = m.M
	if i == 0 {
		l = -1
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto i
	}
	Fn2144(m, i)
	a = m.M
i:
	l = 0
	goto e
q:
	L = *(*int32)(unsafe.Add(a, uint32(b+12)))
	N = *(*int32)(unsafe.Add(a, uint32(b+8)))
	O = Fn2575(m, L, N)
	a = m.M
	j = O
	goto r
}
func Fn5050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, d, p, q, b, r, c, s, t, h, i, e, u, v, j int32
	var k, f, l, n int32
	_, _ = t, v
	if l2 == 3 {
		goto b
	}
	g = 3
	o = Fn4245(m, 16895614, l2, g, g)
	a = m.M
	if o == 0 {
		return 0
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	q = m.G0
	b = q - 16
	m.G0 = b
	r = Fn5009(m, 20299796, b+12)
	a = m.M
	if -1 < r {
		goto c
	}
	c = Fn4125(m)
	a = m.M
	Fn2143(m, d)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = Fn12646(m, 17054656, 16, 1, s)
	a = m.M
	Fn2143(m, c)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	m.G0 = b + 16
	return 20198636
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		Fn2143(m, d)
		a = m.M
		u = *(*int32)(unsafe.Add(a, _consts[5]))
		v = Fn12646(m, 17054656, 16, 1, u)
		a = m.M
		goto a
	}
	if e != 20198636 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, _consts[70])) = k
	if k != 0 {
		goto a
	}
	Fn2144(m, 20198636)
	a = m.M
	goto a
d:
	Fn4849(m, e, b, d, p)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
}
func Fn5097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4244(m, l1, l2, d, l3, 20428368, i, i, d, d, e+12)
	a = m.M
	if j == d {
		u = d
		goto e
	}
	k = j
d:
	l = 20198636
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
	Fn2144(m, c)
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
	Fn4116(m, B, 16927605)
	a = m.M
	s = -1
	goto h
g:
	z = Fn2184(m, b)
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
func Fn5107(m *base.Module, l0 int64, l1 int32) {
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
	F = *(*int32)(unsafe.Add(a, _consts[71]))
	if F == 0 {
		goto i
	}
	t = b + 8
	G = m.G0
	d = G - 16
	m.G0 = d
	H = Fn12324(m, 20130272, d)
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
	J = Fn12324(m, 20130276, e)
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
func Fn5121(m *base.Module) int32 {
	a := m.M
	var g, h, i, e, j, f, b, k, c, d, l int32
	_ = j
	g = *(*int32)(unsafe.Add(a, _consts[72]))
	if g != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[72])) = 1
		h = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
		if h != 0 {
		} else {
			i = 1
			*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(i)
		}
		e = 20244208
		*(*int32)(unsafe.Add(a, _consts[74])) = 0
		j = Fn12478(m, e, 20130276)
		a = m.M
		f = 28
		b = *(*int32)(unsafe.Add(a, _consts[75]))
		if b < 0 {
			c = f
		} else {
			if b&2147483646 == 2 {
				c = f
			} else {
				k = *(*int32)(unsafe.Add(a, _consts[74]))
				*(*int32)(unsafe.Add(a, _consts[74])) = k&-2147483648 | b
				c = 0
			}
		}
		if c != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[71])) = e
		}
	}
	d = Fn2358(m, 1)
	a = m.M
	if d == 0 {
	} else {
		l = 0
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
	}
	return d
}
func Fn5127(m *base.Module, l0 int32) int32 {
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
	Fn12516(m)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	Fn12517(m)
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
func Fn5130(m *base.Module, l0 int32) {
	a := m.M
	var g, d, h, e, y, i, j, z, A, B, k, C, D, b, l, n int32
	var c, o, p, E, q, r, f, s, F, t, G, u, H, I, v, J int32
	var K, w, x int32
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
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(E+84)))
	r = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	if f == 0 {
	} else {
		s = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+s)))
		t = F & s
		*(*int32)(unsafe.Add(a, uint32(t))) = f
		G = 0
		*(*int32)(unsafe.Add(a, uint32(r))) = G
		u = f + 4
		H = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = H&3 | t
		I = *(*int32)(unsafe.Add(a, _consts[0]))
		v = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	w = K + 3752
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(w))) = x + -1
	}
	Fn2375(m, l0+(q<<17>>31-base.B2i32(q&24 != 0))<<3)
	a = m.M
	return
}
func Fn5142(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(b, _consts[23])) = p
	q = Fn12336(m, l0, a+5+e+10, l)
	b = m.M
	if -1 < q {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, _consts[23]))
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
func Fn5169(m *base.Module) int32 {
	a := m.M
	var k, e, f, l, n, d, o, g, p, h, i, c, b, q, j int32
	_, _, _, _, _ = k, l, n, o, q
	k = 5744
	e = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if e != 0 {
		goto c
	}
	f = 1
d:
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(f)
	if e == 0 {
		goto e
	}
	l = Fn4595(m, 20248784, -1, 0)
	a = m.M
e:
	n = 5744
	d = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	o = base.B2i32(d == 1)
	if d == 1 {
		goto f
	}
	g = d
g:
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(g)
	p = *(*int32)(unsafe.Add(a, _consts[79]))
	if d == 1 {
		goto a
	}
	h = 20248784
	i = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if i&1 == 0 {
		goto b
	}
	c = i
h:
	if c&2 == 0 {
		goto i
	}
	Fn4674(m, h, 1904, h)
	a = m.M
a:
	return p
c:
	f = e
	goto d
f:
	g = 0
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
	b = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	q = base.B2i32(b == c&255)
	if b == c&255 {
		goto k
	}
	j = b
l:
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(j)
	if b == c&255 {
		goto a
	}
	if b&1 != 0 {
		c = b
		goto h
	}
	goto j
k:
	j = 0
	goto l
}
func Fn5314(m *base.Module, l0 int32, l1 int32) int32 {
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
		n = Fn4595(m, b, -1, 1)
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
	Fn4674(m, b, 1904, b)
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
	Fn4734(m, 16895877, 16953874)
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
func Fn5315(m *base.Module, l0 int32, l1 int32) int32 {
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
		n = Fn4595(m, b, -1, 1)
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
	Fn4674(m, b, 1904, b)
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
	Fn4734(m, 16895877, 16953874)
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
func Fn5319(m *base.Module, l0 int32, l1 int32) int32 {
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
		n = Fn4595(m, b, -1, 1)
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
	Fn4674(m, b, 1904, b)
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
	Fn4734(m, 16895877, 16953874)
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
func Fn5382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, D, E, o, F, c, p, G, f, g, H, I, q, r, s int32
	var i, t, u, b, J, K, L, N, v, w, x, y, j, z, O, A int32
	var P, h, d, k, B, C, e int32
	l = 0
	n = Fn12685(m, l1)
	a = m.M
	if -1 < n {
		goto d
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, E, 16900328)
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
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	if g == G {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))) = I + -1
	Fn2197(m, g)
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
	k = Fn5388(m, l0, d, 0)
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
	Fn2144(m, d)
	a = m.M
	e = k
a:
	return e
d:
	o = 0
	F = Fn3050(m, l1, n, 1, o, o)
	a = m.M
	c = F
	goto e
b:
	d = h
	goto j
g:
	q = Fn4222(m, 20216096, 2)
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
	Fn2144(m, c)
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
	Fn2144(m, l2)
	a = m.M
	h = i
	goto b
}
func Fn5443(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, d, n, g, h, o, p, q, i, r, s, t, j int32
	var u, k, l int32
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
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if t == 0 {
	} else {
		Fn3367(m, l0)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j == 0 {
	} else {
		Fn2365(m, j)
		a = m.M
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn5483(m *base.Module, l0 int32) {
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
				Fn2144(m, b)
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
	Fn2375(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
	} else {
		x = w + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = x
		if x != 0 {
		} else {
			Fn2144(m, c)
			a = m.M
		}
	}
	return
}
func Fn5487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, c, B, h, i, j, k, C, e, f, l, D, d, n int32
	var o, E, p, b, q, F, r, G, s, t, u, v, w, x, H, g int32
	if l1 != 0 {
		goto f
	}
	Fn4147(m, 16960771, 714)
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
	F = *(*int32)(unsafe.Add(a, _consts[7]))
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
	return 20198636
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
		A = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, A, 16951298)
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
	Fn4116(m, E, 16803312)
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
func Fn5518(m *base.Module, l0 int32) {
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
		Fn2365(m, l)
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
	Fn2375(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = w
		if w != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn5522(m *base.Module, l0 int32) {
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
		Fn2365(m, k)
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
	Fn2375(m, l0+(l<<17>>31-base.B2i32(l&24 != 0))<<3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
	} else {
		v = u + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = v
		if v != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn5593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, b, e, f, g, h, i, j, c int32
	_ = l
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto b
	}
	k = Fn2627(m, d, 20198044)
	a = m.M
	if k != 0 {
		goto b
	}
	l = Fn4136(m)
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
func Fn5601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn4244(m, l2, l3, b, l4, 20441432, d, d, b, b, c+12)
	a = m.M
	if f == b {
		goto c
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	h = *(*int32)(unsafe.Add(a, uint32(g+12)))
	i = *(*int32)(unsafe.Add(a, uint32(h+8)))
	Fn4116(m, i, 17017835)
	a = m.M
c:
	m.G0 = c + 16
	return 0
}
func Fn5740(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, d, w, n, o, p, x, i, q, r, e, j, y, g, s int32
	var z, A, t, B, C, u, D, E, F, G, f, k, c, H, I, J int32
	var K, v, h int32
	_ = F
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = Fn1776(m)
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
	if s == 20198044 {
		goto d
	}
	z = Fn2627(m, s, 20198044)
	a = m.M
	if z != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, A, 16923486)
	a = m.M
	f = -1
a:
	m.G0 = g + 16
	if f < 0 {
		h = j
		goto b
	}
	k = 0
	c = Fn2642(m, k, 20441716, k, l0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	if c == 0 {
		h = j
		goto b
	}
	H = Fn2608(m, c)
	a = m.M
	if H != 0 {
		goto e
	}
	I = Fn2678(m, c)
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
	d = Fn3052(m, 17021626)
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
	Fn2144(m, b)
	a = m.M
c:
	e = i
	goto i
l:
	x = Fn4149(m, 16781721, 0, b)
	a = m.M
	i = x
	goto f
k:
	w = Fn1870(m, b, 16966913, d)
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
	Fn2144(m, d)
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
	B = Fn4117(m)
	a = m.M
	if B != 0 {
		f = t
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, C, 16986391)
	a = m.M
	f = t
	goto a
m:
	u = Fn2105(m, l0)
	a = m.M
	if u == 0 {
		D = *(*int32)(unsafe.Add(a, _consts[6]))
		E = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(g))) = E
		F = Fn4103(m, D, 16964383, g)
		a = m.M
		f = -1
		goto a
	}
	G = Fn1870(m, u, 16781728, e)
	a = m.M
	f = G
	goto a
e:
	J = Fn2619(m, c)
	a = m.M
	K = Fn4654(m, l0, J, c)
	a = m.M
	v = K
	goto j
}
func Fn5751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = Fn4244(m, l1, l2, d, l3, 20442184, o, o, d, d, i+12)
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
	Fn4674(m, r, 2441, b+4)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if O != 0 {
		n = 20198636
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
	h = Fn2363(m, e, 4)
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
	Fn2365(m, T)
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
	n = 20198636
b:
	m.G0 = b + 16
	J = n
f:
	m.G0 = i + 16
	return J
j:
	Y = Fn4137(m)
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
func Fn5789(m *base.Module, l0 int32) int32 {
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
		f = Fn12692(m, e, 46)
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
		Fn2994(m, h)
		a = m.M
		s = Fn3065(m, h, 17037326, b)
		a = m.M
		if -1 < s {
			t = Fn3011(m, c+12)
			a = m.M
			i = t
		} else {
			Fn2998(m, c+12)
			a = m.M
			i = 0
		}
		m.G0 = c + 48
		j = i
	} else {
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[48]))
		Fn4116(m, o, 16947183)
		a = m.M
		j = n
	}
	m.G0 = b + 16
	return j
}
func Fn5878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, d, n, c, e, f, o, g, p, h, q, i, r, j int32
	var s, t int64
	var u, v, w, x, k float64
	l = m.G0
	b = l - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if d == 20158236 {
		goto d
	}
	n = Fn2627(m, d, 20158236)
	a = m.M
	if n == 0 {
		goto e
	}
d:
	s = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
a:
	x = *(*float64)(unsafe.Add(a, uint32(b)+8))
	k = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(k, float64(-1)) != 0 {
		goto b
	}
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if h == g {
		i = g
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = q
f:
	if i == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, r, 16785209)
	a = m.M
	j = -1
g:
	m.G0 = b + 16
	return j
e:
	c = Fn974(m, l2)
	a = m.M
	if c == 0 {
		goto h
	}
	u = *(*float64)(unsafe.Add(a, uint32(c+16)))
	v = *(*float64)(unsafe.Add(a, uint32(c+8)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(b))) = v
	goto a
h:
	o = Fn4117(m)
	a = m.M
	if o != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	w = Fn1341(m, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = w
	goto a
b:
	*(*float32)(unsafe.Add(a, uint32(l1)+4)) = base.F32_demote_f64(x)
	*(*float32)(unsafe.Add(a, uint32(l1))) = base.F32_demote_f64(k)
	j = 0
	goto g
}
func Fn5880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, d, n, c, e, f, o, g, p, h, q, i, r, j int32
	var s, t int64
	var u, v, w, x, k float64
	l = m.G0
	b = l - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if d == 20158236 {
		goto d
	}
	n = Fn2627(m, d, 20158236)
	a = m.M
	if n == 0 {
		goto e
	}
d:
	s = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
a:
	x = *(*float64)(unsafe.Add(a, uint32(b)+8))
	k = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(k, float64(-1)) != 0 {
		goto b
	}
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if h == g {
		i = g
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = q
f:
	if i == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, r, 16785209)
	a = m.M
	j = -1
g:
	m.G0 = b + 16
	return j
e:
	c = Fn974(m, l2)
	a = m.M
	if c == 0 {
		goto h
	}
	u = *(*float64)(unsafe.Add(a, uint32(c+16)))
	v = *(*float64)(unsafe.Add(a, uint32(c+8)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(b))) = v
	goto a
h:
	o = Fn4117(m)
	a = m.M
	if o != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	w = Fn1341(m, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = w
	goto a
b:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(l1))) = k
	j = 0
	goto g
}
func Fn5884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5895(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, e, f, o, c, g, p, q, h, i, r, s, d, j, t int32
	var u, k, l int32
	n = m.G0
	b = n - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20198636 {
		i = 12
		r = *(*int32)(unsafe.Add(a, uint32(l0+i)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		s = m.G0
		d = s - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
		j = d + i
		Fn2994(m, j)
		a = m.M
		t = Fn3065(m, j, 17036793, b)
		a = m.M
		if -1 < t {
			u = Fn3011(m, d+12)
			a = m.M
			k = u
		} else {
			Fn2998(m, d+12)
			a = m.M
			k = 0
		}
		m.G0 = d + 48
		l = k
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
		f = b + 16
		o = m.G0
		c = o - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		g = c + 12
		Fn2994(m, g)
		a = m.M
		p = Fn3065(m, g, 17037249, f)
		a = m.M
		if -1 < p {
			q = Fn3011(m, c+12)
			a = m.M
			h = q
		} else {
			Fn2998(m, c+12)
			a = m.M
			h = 0
		}
		m.G0 = c + 48
		l = h
	}
	m.G0 = b + 32
	return l
}
func Fn5896(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, d, f, g, k, l, c, h, n, o, i, e int32
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 20198636 {
		g = 12
		k = *(*int32)(unsafe.Add(a, uint32(l0+g)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		l = m.G0
		c = l - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		h = c + g
		Fn2994(m, h)
		a = m.M
		n = Fn3065(m, h, 17036793, b)
		a = m.M
		if -1 < n {
			o = Fn3011(m, c+12)
			a = m.M
			i = o
		} else {
			Fn2998(m, c+12)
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
func Fn5897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var k, e, c, f, d, a, g, h, i, l, n, j int32
	k = m.G0
	e = 16
	c = k - e
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l1+8)))
	d = l1 + e
	if d == 0 {
		goto a
	}
	if l2 != 0 {
		goto a
	}
	if f == 1 {
		i = d
		goto b
	}
a:
	a = 0
	g = 1
	h = Fn4244(m, d, f, l2, a, 20445312, g, g, a, a, c+12)
	b = m.M
	if h == a {
		j = a
		goto c
	}
	i = h
b:
	l = *(*int32)(unsafe.Add(b, uint32(i)))
	n = Fn5898(m, l0, l)
	b = m.M
	j = n
c:
	m.G0 = c + 16
	return j
}
func Fn5918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	*(*int32)(unsafe.Add(a, uint32(l4+12))) = l1
	*(*int32)(unsafe.Add(a, uint32(l4+8))) = c
	d = Fn5922(m, l0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	e = -1
	if d == c {
		b = e
	} else {
		f = Fn5922(m, l0, l2)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l4+4))) = f
		if f == 0 {
			b = e
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
			}
			*(*int32)(unsafe.Add(a, uint32(l4+8))) = l3
			b = 0
		}
	}
	return b
}
func Fn5924(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[80]))))
	if R&4 == v {
		f = g
		goto a
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	l = S + -48
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	w = d + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[80]))))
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
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W<<(uint(y)%32))+uint32(_consts[80]))))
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
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[80]))))
	if ab&4 == B {
		f = g
		goto a
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	D = ac + -48
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	E = 2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+E))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad<<(uint(E)%32))+uint32(_consts[80]))))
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
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[80]))))
	if ai&I == H {
		f = g
		goto a
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	K = aj + -48
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	L = b + 5
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[80]))))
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
func Fn5936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, n, e, D, o, E, p, q, F, r, G, s, H, f, I, J int32
	var K, L, N, O, i, g, d, t, u, j, v, w, x, y, c, h int32
	var P, z, k, b, A, B, Q, R, l, S float64
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C != 20182860 {
		goto d
	}
	P = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	k = P
c:
	b = base.F64_ceil(k)
	H = m.G0
	f = H - 16
	m.G0 = f
	A = base.F64_abs(b)
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto e
	}
	I = Fn1648(m, base.I32_trunc_sat_f64_s(b))
	a = m.M
	c = I
a:
	m.G0 = f + 16
	h = c
b:
	return h
d:
	n = Fn2634(m, l1, 20277400, 0)
	a = m.M
	if n != 0 {
		h = n
		goto b
	}
	e = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if o == e {
		p = e
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = E
f:
	if p != 0 {
		h = e
		goto b
	}
	z = Fn1341(m, l1)
	a = m.M
	if base.F64_ne(z, float64(-1)) != 0 {
		k = z
		goto c
	}
	q = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if r == q {
		s = q
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = G
g:
	if s != 0 {
		h = e
		goto b
	}
	k = float64(-1)
	goto c
e:
	if base.F64_ne(A, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, K, 16870035)
		a = m.M
		c = J
		goto a
	}
	if base.F64_eq(b, b) == 0 {
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, N, 16870076)
		a = m.M
		c = L
		goto a
	}
	if base.F64_lt(b, float64(0)) != 0 {
		goto h
	}
	B = b
i:
	Q = Fn12581(m, B, f+12)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = O + -1
	g = base.I32_div_s(i, int32(30))
	d = Fn1646(m, g+1)
	a = m.M
	if d != 0 {
		goto j
	}
	c = 0
	goto a
h:
	B = base.F64_neg(b)
	goto i
j:
	if i < -29 {
		goto k
	}
	t = 2
	R = Fn12583(m, Q, i-g*30+1)
	a = m.M
	l = R
	u = g + t
	j = g<<(uint(t)%32) + d + 12
l:
	v = base.I32_trunc_sat_f64_u(l)
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	S = Fn12583(m, base.F64_sub(l, base.F64_convert_i32_u(v)), 30)
	a = m.M
	w = u + -1
	if 1 < w {
		l = S
		u = w
		j = j + -4
		goto l
	}
k:
	if base.F64_lt(b, float64(0)) == 0 {
		c = d
		goto a
	}
	x = d + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 2 - y&3 | y&-8
	c = d
	goto a
}
func Fn5949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, n, e, D, o, E, p, q, F, r, G, s, H, f, I, J int32
	var K, L, N, O, i, g, d, t, u, j, v, w, x, y, c, h int32
	var P, z, k, b, A, B, Q, R, l, S float64
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C != 20182860 {
		goto d
	}
	P = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	k = P
c:
	b = base.F64_floor(k)
	H = m.G0
	f = H - 16
	m.G0 = f
	A = base.F64_abs(b)
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto e
	}
	I = Fn1648(m, base.I32_trunc_sat_f64_s(b))
	a = m.M
	c = I
a:
	m.G0 = f + 16
	h = c
b:
	return h
d:
	n = Fn2634(m, l1, 20278252, 0)
	a = m.M
	if n != 0 {
		h = n
		goto b
	}
	e = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if o == e {
		p = e
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = E
f:
	if p != 0 {
		h = e
		goto b
	}
	z = Fn1341(m, l1)
	a = m.M
	if base.F64_ne(z, float64(-1)) != 0 {
		k = z
		goto c
	}
	q = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if r == q {
		s = q
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = G
g:
	if s != 0 {
		h = e
		goto b
	}
	k = float64(-1)
	goto c
e:
	if base.F64_ne(A, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, K, 16870035)
		a = m.M
		c = J
		goto a
	}
	if base.F64_eq(b, b) == 0 {
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, N, 16870076)
		a = m.M
		c = L
		goto a
	}
	if base.F64_lt(b, float64(0)) != 0 {
		goto h
	}
	B = b
i:
	Q = Fn12581(m, B, f+12)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = O + -1
	g = base.I32_div_s(i, int32(30))
	d = Fn1646(m, g+1)
	a = m.M
	if d != 0 {
		goto j
	}
	c = 0
	goto a
h:
	B = base.F64_neg(b)
	goto i
j:
	if i < -29 {
		goto k
	}
	t = 2
	R = Fn12583(m, Q, i-g*30+1)
	a = m.M
	l = R
	u = g + t
	j = g<<(uint(t)%32) + d + 12
l:
	v = base.I32_trunc_sat_f64_u(l)
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	S = Fn12583(m, base.F64_sub(l, base.F64_convert_i32_u(v)), 30)
	a = m.M
	w = u + -1
	if 1 < w {
		l = S
		u = w
		j = j + -4
		goto l
	}
k:
	if base.F64_lt(b, float64(0)) == 0 {
		c = d
		goto a
	}
	x = d + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 2 - y&3 | y&-8
	c = d
	goto a
}
func Fn5963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, d, k, e, f, g int32
	var l, h, c float64
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != 20182860 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	c = l
a:
	if uint64(base.I64_reinterpret_f64(c)&9223372036854775807+-1) < 4503599627370495 {
		goto c
	}
	f = 20150632
d:
	g = f
e:
	return g
b:
	h = Fn1341(m, l1)
	a = m.M
	if base.F64_ne(h, float64(-1)) != 0 {
		c = h
		goto a
	}
	b = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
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
	f = 20150616
	goto d
}
func Fn6033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, b, e, f, g, h, i, j, c int32
	_ = l
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto b
	}
	k = Fn2627(m, d, 20198044)
	a = m.M
	if k != 0 {
		goto b
	}
	l = Fn4136(m)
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
func Fn6171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 112
	m.G0 = b
	e = b + 68
	h = b + 24
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, v, 16904423)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8215(m, b, J, K, L, N)
	a = m.M
	Fn515(m, b+24)
	a = m.M
	Fn515(m, b+68)
	a = m.M
	l = 16
	if b != 0 {
	}
	c = Fn2372(m, 33)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 112
	return r
e:
	w = Fn514(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, x, 16951514)
		a = m.M
		goto b
	}
	i = -1
	y = Fn516(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[81]))
		Fn4116(m, A, 16887575)
		a = m.M
		Fn515(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D, 16904423)
	a = m.M
a:
	Fn515(m, e)
	a = m.M
	goto b
l:
	E = Fn514(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, F, 16951514)
		a = m.M
		goto a
	}
	j = 0
	G = Fn516(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn4116(m, I, 16887575)
	a = m.M
	Fn515(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4137(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 112
	m.G0 = b
	e = b + 68
	h = b + 24
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, v, 16904423)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8216(m, b, J, K, L, N)
	a = m.M
	Fn515(m, b+24)
	a = m.M
	Fn515(m, b+68)
	a = m.M
	l = 20
	if b != 0 {
	}
	c = Fn2372(m, 37)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+36))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 112
	return r
e:
	w = Fn514(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, x, 16951514)
		a = m.M
		goto b
	}
	i = -1
	y = Fn516(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[81]))
		Fn4116(m, A, 16887575)
		a = m.M
		Fn515(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D, 16904423)
	a = m.M
a:
	Fn515(m, e)
	a = m.M
	goto b
l:
	E = Fn514(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, F, 16951514)
		a = m.M
		goto a
	}
	j = 0
	G = Fn516(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn4116(m, I, 16887575)
	a = m.M
	Fn515(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4137(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 128
	m.G0 = b
	e = b + 84
	h = b + 40
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, v, 16904423)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8217(m, b, J, K, L, N)
	a = m.M
	Fn515(m, b+40)
	a = m.M
	Fn515(m, b+84)
	a = m.M
	l = 28
	if b != 0 {
	}
	c = Fn2372(m, 45)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+44))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 128
	return r
e:
	w = Fn514(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, x, 16951514)
		a = m.M
		goto b
	}
	i = -1
	y = Fn516(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[81]))
		Fn4116(m, A, 16887575)
		a = m.M
		Fn515(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D, 16904423)
	a = m.M
a:
	Fn515(m, e)
	a = m.M
	goto b
l:
	E = Fn514(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, F, 16951514)
		a = m.M
		goto a
	}
	j = 0
	G = Fn516(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn4116(m, I, 16887575)
	a = m.M
	Fn515(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4137(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 128
	m.G0 = b
	e = b + 84
	h = b + 40
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, v, 16904423)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8218(m, b, J, K, L, N)
	a = m.M
	Fn515(m, b+40)
	a = m.M
	Fn515(m, b+84)
	a = m.M
	l = 32
	if b != 0 {
	}
	c = Fn2372(m, 49)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+48))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 128
	return r
e:
	w = Fn514(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, x, 16951514)
		a = m.M
		goto b
	}
	i = -1
	y = Fn516(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[81]))
		Fn4116(m, A, 16887575)
		a = m.M
		Fn515(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D, 16904423)
	a = m.M
a:
	Fn515(m, e)
	a = m.M
	goto b
l:
	E = Fn514(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, F, 16951514)
		a = m.M
		goto a
	}
	j = 0
	G = Fn516(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn4116(m, I, 16887575)
	a = m.M
	Fn515(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4137(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 144
	m.G0 = b
	e = b + 100
	h = b + 56
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, v, 16904423)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn8219(m, b, J, K, L, N)
	a = m.M
	Fn515(m, b+56)
	a = m.M
	Fn515(m, b+100)
	a = m.M
	l = 48
	if b != 0 {
	}
	c = Fn2372(m, 65)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+64))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 144
	return r
e:
	w = Fn514(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, x, 16951514)
		a = m.M
		goto b
	}
	i = -1
	y = Fn516(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[81]))
		Fn4116(m, A, 16887575)
		a = m.M
		Fn515(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D, 16904423)
	a = m.M
a:
	Fn515(m, e)
	a = m.M
	goto b
l:
	E = Fn514(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, F, 16951514)
		a = m.M
		goto a
	}
	j = 0
	G = Fn516(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn4116(m, I, 16887575)
	a = m.M
	Fn515(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4137(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 128
	m.G0 = b
	e = b + 84
	h = b + 40
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, v, 16904423)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8221(m, b, J, K, L, N)
	a = m.M
	Fn515(m, b+40)
	a = m.M
	Fn515(m, b+84)
	a = m.M
	l = 28
	if b != 0 {
	}
	c = Fn2372(m, 45)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+44))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 128
	return r
e:
	w = Fn514(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, x, 16951514)
		a = m.M
		goto b
	}
	i = -1
	y = Fn516(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[81]))
		Fn4116(m, A, 16887575)
		a = m.M
		Fn515(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D, 16904423)
	a = m.M
a:
	Fn515(m, e)
	a = m.M
	goto b
l:
	E = Fn514(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, F, 16951514)
		a = m.M
		goto a
	}
	j = 0
	G = Fn516(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn4116(m, I, 16887575)
	a = m.M
	Fn515(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4137(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 128
	m.G0 = b
	e = b + 84
	h = b + 40
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, v, 16904423)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8222(m, b, J, K, L, N)
	a = m.M
	Fn515(m, b+40)
	a = m.M
	Fn515(m, b+84)
	a = m.M
	l = 32
	if b != 0 {
	}
	c = Fn2372(m, 49)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+48))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 128
	return r
e:
	w = Fn514(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, x, 16951514)
		a = m.M
		goto b
	}
	i = -1
	y = Fn516(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[81]))
		Fn4116(m, A, 16887575)
		a = m.M
		Fn515(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D, 16904423)
	a = m.M
a:
	Fn515(m, e)
	a = m.M
	goto b
l:
	E = Fn514(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, F, 16951514)
		a = m.M
		goto a
	}
	j = 0
	G = Fn516(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn4116(m, I, 16887575)
	a = m.M
	Fn515(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4137(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 144
	m.G0 = b
	e = b + 100
	h = b + 56
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, v, 16904423)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn8223(m, b, J, K, L, N)
	a = m.M
	Fn515(m, b+56)
	a = m.M
	Fn515(m, b+100)
	a = m.M
	l = 48
	if b != 0 {
	}
	c = Fn2372(m, 65)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+64))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 144
	return r
e:
	w = Fn514(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, x, 16951514)
		a = m.M
		goto b
	}
	i = -1
	y = Fn516(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[81]))
		Fn4116(m, A, 16887575)
		a = m.M
		Fn515(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D, 16904423)
	a = m.M
a:
	Fn515(m, e)
	a = m.M
	goto b
l:
	E = Fn514(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, F, 16951514)
		a = m.M
		goto a
	}
	j = 0
	G = Fn516(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn4116(m, I, 16887575)
	a = m.M
	Fn515(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4137(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 128
	m.G0 = b
	e = b + 84
	h = b + 40
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, v, 16904423)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8225(m, b, J, K, L, N)
	a = m.M
	Fn515(m, b+40)
	a = m.M
	Fn515(m, b+84)
	a = m.M
	l = 32
	if b != 0 {
	}
	c = Fn2372(m, 49)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+48))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 128
	return r
e:
	w = Fn514(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, x, 16951514)
		a = m.M
		goto b
	}
	i = -1
	y = Fn516(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[81]))
		Fn4116(m, A, 16887575)
		a = m.M
		Fn515(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D, 16904423)
	a = m.M
a:
	Fn515(m, e)
	a = m.M
	goto b
l:
	E = Fn514(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, F, 16951514)
		a = m.M
		goto a
	}
	j = 0
	G = Fn516(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn4116(m, I, 16887575)
	a = m.M
	Fn515(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4137(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, b, e, f, g, h, i, j, c int32
	_ = l
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20198044 {
		goto b
	}
	k = Fn2627(m, d, 20198044)
	a = m.M
	if k != 0 {
		goto b
	}
	l = Fn4136(m)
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
func Fn6210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, u, v, h, i, j, w, f, k, b, e, l, n, c, o, p int32
	var q, r, x, s, t, d, y int32
	_ = x
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
g:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	h = Fn860(m, v, l2, l3, u)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	if j != 0 {
		goto c
	}
	Fn2144(m, l2)
	a = m.M
c:
	if h != 0 {
		goto a
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	k = Fn4110(m, f)
	a = m.M
	b = Fn1776(m)
	a = m.M
	if b == w {
		goto b
	}
	e = Fn925(m, 16961100, l0, l1)
	a = m.M
	if e != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	Fn4131(m, k)
	a = m.M
i:
	d = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+520)))
	switch y {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	}
a:
	return h
h:
	c = Fn1402(m, f, e, b, 0)
	a = m.M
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
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l1
	Fn4100(m, f, k)
	a = m.M
	x = Fn5136(m, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(d+520))) = 2
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(d+304))) = 36
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(d+520))) = 2
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(d+304))) = 44
	goto a
}
func Fn6273(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = 20198636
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
		n = 20198636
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
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, y, 16907759)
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
		e = z*24 + 20268852
		goto a
	}
i:
	if b == 0 {
		e = 20268832
		goto a
	}
	if !(uint32(b) < 2147483631) {
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, B, 16928966)
		a = m.M
		e = A
		goto a
	}
	d = Fn2372(m, b+17)
	a = m.M
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20154224
	r = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = r + 1
k:
	Fn2197(m, d)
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
	s = Fn4137(m)
	a = m.M
	if s != 0 {
		g = s
		goto l
	}
	l = 0
	goto c
}
func Fn6335(m *base.Module, l0 int32) {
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
		Fn3367(m, l0)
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
				Fn2144(m, c)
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
				Fn2144(m, f)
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
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	y = l0 + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		Fn6339(m, z)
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
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn6374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
				Fn2144(m, b)
				a = m.M
			}
		}
		return 0
	}
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, g, 16912732)
	a = m.M
	return -1
}
func Fn6376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, d, h, b, e, f int32
	if l1 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
		}
		d = l0 + 12
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		b = h & -2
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
		return 0
	}
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, g, 16912732)
	a = m.M
	return -1
}
func Fn6378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, d, h, b, e, f int32
	if l1 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
		}
		d = l0 + 16
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		b = h & -2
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
		return 0
	}
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, g, 16912732)
	a = m.M
	return -1
}
func Fn6444(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6452(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6455(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, v, w, x, i, y, b, j, d, e, z, A, k, c, l, n int32
	var o, p, q, f, r, B, s, C, g, t, u int32
	_ = w
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 20198044 {
		goto a
	}
	v = Fn2627(m, h, 20198044)
	a = m.M
	if v != 0 {
		goto a
	}
	w = Fn4136(m)
	a = m.M
	i = 0
c:
	y = *(*int32)(unsafe.Add(a, uint32(i+4)))
	b = Fn2147(m, y)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	if e == j {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = A + -1
	Fn2197(m, e)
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
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20193444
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
	k = Fn4220(m, 20190240)
	a = m.M
	if k != 0 {
		c = k
		goto e
	}
	Fn1777(m, 20193444)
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
	Fn2144(m, b)
	a = m.M
b:
	return 0
}
func Fn6617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6641(m *base.Module, l0 int32) int32 {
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
	Fn2994(m, h)
	a = m.M
	p = Fn3065(m, h, 16998559, b)
	a = m.M
	if -1 < p {
		q = Fn3011(m, c+12)
		a = m.M
		i = q
	} else {
		Fn2998(m, c+12)
		a = m.M
		i = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return i
}
func Fn6673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, b, c, e, f, g int32
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	d = i + 804
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 == 20198636 {
		c = h
	} else {
		c = l1
	}
	if c == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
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
	return 20198636
}
func Fn6691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6711(m *base.Module, l0 int32) {
	a := m.M
	var l, b, e, c, f, d, n, g, h, o, p, q, i, r, s, t int32
	var u, j, k int32
	_ = t
	l = Fn2150(m, l0)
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
		Fn3367(m, l0)
		a = m.M
		t = Fn6712(m, l0)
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, f, 16805826)
	a = m.M
	return e
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[48]))
		Fn4116(m, h, 17016601)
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
func Fn6729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, s, c, t, d, u, j, k, e, l, n, v, f, w, o int32
	var x, y, z, A, g, p, q, B, r, h, C, D int32
	_ = A
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = 20463968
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
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = Fn4103(m, z, 16923199, c)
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
	if h != 20198636 {
		goto g
	}
f:
	C = Fn849(m, r)
	a = m.M
	return C
g:
	D = Fn862(m, r, h)
	a = m.M
	return D
}
func Fn6742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, s, t, g, b, c, h, u, v, i, w, x, y, z, A, j int32
	var k, l, n, d, o, B, p, C, D, e, q, r int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if f == 0 {
		return 20198636
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+57))))
	if s != 0 {
		t = Fn2461(m, f)
		a = m.M
		return t
	}
	g = 0
	b = Fn2461(m, g)
	a = m.M
	if b == g {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h == 20213584 {
		goto e
	}
	u = Fn2627(m, h, 20213584)
	a = m.M
	if u == 0 {
		goto f
	}
e:
	v = Fn2470(m, b, c)
	a = m.M
	e = v
c:
	if e != 0 {
		goto g
	}
	return b
a:
	return 0
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if i == 20214160 {
		goto h
	}
	w = Fn2627(m, i, 20214160)
	a = m.M
	if w == 0 {
		goto d
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 1 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if y != 20214160 {
		goto b
	}
	z = Fn4225(m, b)
	a = m.M
	if z != 0 {
		goto b
	}
	A = Fn4225(m, c)
	a = m.M
	if A == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(j+3836)))
	l = k + 4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	d = b + -8
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	o = b + -4
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n | B&3
	p = j + 3824
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(l))) = d
b:
	D = Fn2470(m, b, c)
	a = m.M
	e = D
	goto c
d:
	Fn4147(m, 16960608, 3121)
	a = m.M
	e = -1
	goto c
}
func Fn6757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, s, c, t, d, u, j, k, e, l, n, v, f, w, o int32
	var x, y, z, A, g, p, q, B, r, h, C, D int32
	_ = A
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = 20463968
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
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = Fn4103(m, z, 16923199, c)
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
	if h != 20198636 {
		goto g
	}
f:
	C = Fn849(m, r)
	a = m.M
	return C
g:
	D = Fn862(m, r, h)
	a = m.M
	return D
}
func Fn6798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, e, h, f, c, i, j, d int32
	_, _ = i, j
	if uint32(l2) < 2 {
		goto d
	}
	b = 0
	g = Fn4245(m, 16786690, l2, b, 1)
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
	f = Fn2163(m, h)
	a = m.M
	if f < e {
		d = e
		goto a
	}
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4764(m, c)
	a = m.M
	i = Fn8061(m, 11)
	a = m.M
	if c != 0 {
		goto e
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return d
c:
	d = 20198636
	goto a
b:
	j = Fn8061(m, 11)
	a = m.M
	goto c
e:
	Fn4781(m, c)
	a = m.M
	goto c
}
func Fn6799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, e, l, n, b, o, p, q, r, s, c, t, f, u int32
	var g, v, w, x, d, y, h int32
	_, _, _, _, _ = l, r, u, x, y
	i = *(*int32)(unsafe.Add(a, _consts[72]))
	if i != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[72])) = 1
		j = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
		if j != 0 {
		} else {
			k = 1
			*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(k)
		}
		e = 20244208
		l = Fn12477(m, e)
		a = m.M
		n = Fn12478(m, e, 20130272)
		a = m.M
		if n != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[71])) = e
		}
	}
	b = Fn2358(m, 1)
	a = m.M
	if b == 0 {
	} else {
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	}
	if b != 0 {
		r = Fn4595(m, b, -1, 0)
		a = m.M
		s = m.G0
		c = s - 16
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		t = Fn5109(m, 3386, b, c+12)
		a = m.M
		if t != 0 {
			g = -1
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+12))
			u = Fn12714(m, f)
			a = m.M
			g = f
		}
		m.G0 = c + 16
		if g != -1 {
			x = Fn4595(m, b, -1, 0)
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
				Fn4611(m, b)
				a = m.M
			}
			Fn2361(m, b)
			a = m.M
			return 20198636
		}
		Fn2361(m, b)
		a = m.M
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[48]))
		Fn4116(m, w, 16955991)
		a = m.M
		return v
	}
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = Fn1132(m, p)
	a = m.M
	return q
}
func Fn6836(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn12434(m, l1, c, 1)
	a = m.M
	m.G0 = b + 32
	return h
}
func Fn6837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn12434(m, l2, c, d)
	a = m.M
	e = k
d:
	m.G0 = b + 32
	return e
c:
	l = Fn12389(m, l1, l2, c, d)
	a = m.M
	e = l
	goto d
}
func Fn6838(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn12434(m, l1, c, 0)
	a = m.M
	m.G0 = b + 32
	return h
}
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, p, q, r, c, s, t, u, d, g, v, h, w, i, j, x int32
	var k, e, y, b, z, A, B, l, n, o int32
	_ = B
	if l2 == 2 {
		goto a
	}
	f = 2
	p = Fn4245(m, 16904108, l2, f, f)
	a = m.M
	if p == 0 {
		return 0
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = m.G0
	c = r - 16
	m.G0 = c
	s = Fn1653(m, q, c+12)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == 0 {
		d = s
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, u, 16791302)
	a = m.M
	d = -1
b:
	m.G0 = c + 16
	if d != -1 {
		goto c
	}
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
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
	k = Fn2163(m, x)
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
	z = Fn12316(m, d, 2, b)
	a = m.M
	if -1 < z {
		l = e
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[66]))
	B = Fn4141(m, A)
	a = m.M
	l = -1
f:
	m.G0 = b + 16
	if l < 0 {
		goto g
	}
	n = 20198636
h:
	o = n
e:
	return o
g:
	n = e
	goto h
}
func Fn6923(m *base.Module) int32 {
	a := m.M
	var n, b, e, h, o, p, q, r, s, f, i, c, j, t, k, g int32
	var l, d, u, v, w, x, y int32
	_ = s
	n = 0
	b = *(*int32)(unsafe.Add(a, _consts[7]))
	e = b + 12
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h&16 == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o & -17
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3732)))
	if r == p {
		goto b
	}
	s = Fn4207(m, b, -1, 0)
	a = m.M
b:
	if h&8 == 0 {
		goto d
	}
	f = 0
	i = b + 104
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	j = b + 12
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t & -9
	if c == f {
		d = f
		goto a
	}
	Fn4113(m, b, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		d = -1
		goto a
	}
	g = -1
	l = k + g
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		d = g
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = g
a:
	if !(0 <= d) {
		return -1
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(b+8)))
	v = Fn5115(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[84]))
	if base.B2i32(v == w) == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[85]))
	if u != x {
		goto c
	}
	y = Fn6924(m, b)
	a = m.M
	if !(0 <= y) {
		return -1
	}
c:
	return 0
}
func Fn6995(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = 16897951
	l = 16
	n = d + l
	s = m.G0
	b = s - l
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = Fn4648(m, k, i)
	a = m.M
	if e < i {
		f = i
	} else {
		if e != 0 {
			t = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
			if e != 1 {
				v = Fn4650(m, b+8, b+4, 0, e)
				a = m.M
				f = v
			} else {
				u = Fn4649(m, b+8, b+4)
				a = m.M
				f = u
			}
		} else {
			f = 20198636
		}
	}
	m.G0 = b + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	o = 16985540
	j = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	g = Fn4648(m, o, j)
	a = m.M
	if g < j {
		h = j
	} else {
		if g != 0 {
			x = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
			if g != 1 {
				z = Fn4650(m, c+8, c+4, 0, g)
				a = m.M
				h = z
			} else {
				y = Fn4649(m, c+8, c+4)
				a = m.M
				h = y
			}
		} else {
			h = 20198636
		}
	}
	m.G0 = c + 16
	m.G0 = d + 32
	return h
}
func Fn7136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 20198636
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
	y = Fn4235(m, l1+16, x, l2, 0, 16874585, 20479500, g+12)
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
	if d == 20198636 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if l == 20474464 {
		goto c
	}
	B = Fn2627(m, l, 20474464)
	a = m.M
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = Fn4103(m, F, 17046881, b)
	a = m.M
	f = E
a:
	m.G0 = b + 16
	q = f
	goto g
b:
	Fn4147(m, 16961155, 1435)
	a = m.M
	k = 0
	goto e
c:
	H = Fn4868(m, z, b+8, b+4, 2)
	a = m.M
	if H == -1 {
		f = 0
		goto a
	}
	I = base.B2i32(d == 20198636)
	if d == 20198636 {
		goto h
	}
	n = 3518
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = Fn7078(m, l0, n, K, J, d)
	a = m.M
	if I == 0 {
		goto j
	}
	f = e
	goto a
h:
	n = 3517
	goto i
j:
	if e == 0 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	h = Fn873(m, 20290480, b+8, -2147483646, 0)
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
	Fn2144(m, e)
	a = m.M
	f = h
	goto a
}
func Fn7283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = Fn4244(m, l2, l3, a, l4, 20483176, a, 1, a, a, c+12)
	b = m.M
	if e == a {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(b, uint32(l1+448)))
	g = *(*int32)(unsafe.Add(b, uint32(f+12)))
	h = *(*int32)(unsafe.Add(b, uint32(g+4)))
	Fn4116(m, h, 16915039)
	b = m.M
c:
	m.G0 = c + 16
	return 0
}
func Fn7285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, D, c, p, d, q, r, e, E, f, g, s, t, h, F, G int32
	var u, i, H, k, v, b, I, l, w, j, x, y, z, A, B, C int32
	var n int32
	o = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	p = Fn2158(m, l0, 20276560, c+12)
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
	Fn2144(m, d)
	a = m.M
b:
	m.G0 = c + 16
	if p < 0 {
		n = o
		goto d
	}
	if p != 0 {
		n = 20198636
		goto d
	}
	e = 0
	E = m.G0
	f = E - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0
	g = Fn873(m, 20290124, f+12, -2147483647, e)
	a = m.M
	if g != 0 {
		goto f
	}
	h = -1
c:
	m.G0 = f + 16
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	u = G + 88
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	H = Fn2171(m, l0, 20276560, 20150616)
	a = m.M
	if i == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[7]))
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
	C = 20198636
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
	Fn2144(m, g)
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
	Fn1104(m, b, i)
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
	Fn2144(m, j)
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
	Fn2144(m, b)
	a = m.M
	goto a
h:
	C = B
	goto i
}
func Fn7333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, b int32
	a = 0
	d = *(*int32)(unsafe.Add(c, uint32(l0+152)))
	b = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, a)
	c = m.M
	if b == a {
		return a
	}
	*(*int32)(unsafe.Add(c, uint32(b+8))) = 20268832
	return b
}
func Fn7362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, q, r, b, f, s, g, h, i, c, d, j, k, t, e int32
	var l, n int32
	if -1 < l1 {
		goto c
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, p, 16907759)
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
	Fn2144(m, e)
	a = m.M
b:
	return 0
c:
	if l1 == 0 {
		c = 20268832
		goto a
	}
	if !(uint32(l1) < 2147483631) {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, r, 16928966)
		a = m.M
		c = q
		goto a
	}
	b = Fn2372(m, l1+17)
	a = m.M
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20154224
	f = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < f {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = f + 1
f:
	Fn2197(m, b)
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
	g = Fn4137(m)
	a = m.M
	if g != 0 {
		h = g
		goto g
	}
	i = 0
	goto h
}
func Fn7375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn4244(m, l2, l3, b, l4, 20485544, d, d, b, b, c+12)
	a = m.M
	if f == b {
		goto c
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	h = *(*int32)(unsafe.Add(a, uint32(g+12)))
	i = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Fn4116(m, i, 16913635)
	a = m.M
c:
	m.G0 = c + 16
	return 0
}
func Fn7378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn2362(m, d)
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
	Fn2144(m, b)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	k = Fn1132(m, j)
	a = m.M
	h = k
	goto a
}
func Fn7519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, H, I, J, K, L, j, r, N, b, k, s, t, O, u int32
	var v, w, e, l, f, c, P, Q, x, y, z, n, h, A, i, B int32
	var R, o, S, p, g, C, D, T, E, U, V, W, X, q, d int32
	F = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if !(0 < F) {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, H, 16801249)
		a = m.M
		return G
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if I != 0 {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, K, 16925711)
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
	b = Fn3012(m, N)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 1
	if b == j {
		e = j
		goto a
	}
	k = Fn2995(m, 0)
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
	Fn2144(m, b)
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
	Fn4116(m, Q, 16908232)
	a = m.M
	d = P
b:
	return d
a:
	l = e
	goto c
g:
	O = Fn3004(m, k, b)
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
	Fn2144(m, b)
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
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, X, 16944782)
	a = m.M
	q = W
d:
	d = q
	goto b
l:
	V = Fn3058(m, f, c)
	a = m.M
	d = V
	goto b
k:
	U = Fn3057(m, f, c)
	a = m.M
	d = U
	goto b
j:
	switch c {
	case 0:
		q = 20275416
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
	g = Fn3042(m, c, p)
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
	z = y*24 + 20302276
t:
	d = z
	goto b
s:
	z = y<<5 + 20301252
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
func Fn7533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, i int32
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if 0 < c {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
		if f == 0 {
			b = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			if b != 0 {
				i = Fn2167(m, b, 20295244)
				a = m.M
				return i
			}
			return 20198636
		}
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, h, 16925711)
		a = m.M
		return g
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, e, 16801249)
	a = m.M
	return d
}
func Fn7541(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn4221(m, l, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != g))<<3)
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
	Fn2197(m, b)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if A&4 == 0 {
		goto a
	}
	Fn1893(m, b, c)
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
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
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
func Fn7552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, h, c, f, g, e int32
	b = Fn571(m, l1)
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
	Fn2144(m, b)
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
func Fn7557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7568(m *base.Module, l0 int32) int32 {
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
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto d
	}
	C = Fn4137(m)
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
	f = b<<4 + 20252432
a:
	return f
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	v = Fn531(m, n, D)
	a = m.M
	if v != 0 {
		goto g
	}
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	t = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = t + 1
h:
	Fn2197(m, c)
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
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	if i == E {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26]))) = G + -1
	Fn2197(m, i)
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
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto m
	}
	I = Fn4137(m)
	a = m.M
	f = 0
	goto a
k:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		H = Fn4137(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	w = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = w + 1
n:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto l
m:
	z = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < A {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = A + 1
o:
	Fn2197(m, d)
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
func Fn7571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, y, z, b, A, B, f, g, h, C, D, i, E, F int32
	var j, k, l, G, H, n, e, I, o, J, p, q, K, L, r, s int32
	var N, O, t, d, u, v int32
	w = m.G0
	c = w - 16
	m.G0 = c
	x = Fn1653(m, l1, c+12)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 0 {
		b = x
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, z, 16791302)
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
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[90]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<8|b&127<<1)+uint32(_consts[91]))))
	f = B
d:
	g = f << 4
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[87]))))
	if C&64 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(h&65535<<2)+uint32(_consts[88])))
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
	u = 20150632
i:
	v = u
j:
	return v
c:
	e = 0
	I = *(*int32)(unsafe.Add(a, _consts[7]))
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
	q = *(*int32)(unsafe.Add(a, _consts[86]))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if K&64 == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(q&65535<<2)+uint32(_consts[88])))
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
	E = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[90]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<8|b&127<<1)+uint32(_consts[91]))))
	j = F
o:
	k = j << 4
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))))
	if G&64 == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l&65535<<2)+uint32(_consts[88])))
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
	s = *(*int32)(unsafe.Add(a, _consts[89]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if N&64 == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(s&65535<<2)+uint32(_consts[88])))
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
	u = 20150616
	goto i
}
func Fn7736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, j, b, u, e, k, v, w, x, y, z, A, l, h, B, f int32
	var n, d, o, C, D, p, E, F, q, g, r, G, H, s, I, J int32
	var c, K, L, i int32
	_ = J
	t = m.G0
	j = 16
	b = t - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	u = m.G0
	e = u - j
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	k = 4
	v = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&k != 0 {
		goto e
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, y, 16924329)
	a = m.M
	l = x
f:
	m.G0 = e + 16
	if l != 0 {
		goto g
	}
	i = 0
d:
	m.G0 = b + 16
	return i
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = m.G0
	f = B - 16
	m.G0 = f
	if 4294967232 <= uint32(h+-65) {
		goto h
	}
	c = -1
a:
	m.G0 = f + 16
	if c != 0 {
		goto i
	}
	i = 20198636
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	A = Fn4230(m, l1, l1+16, z, 16890779, e+12, 0)
	a = m.M
	l = A
	goto f
i:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, L, 16929704)
	a = m.M
	i = K
	goto d
h:
	n = h << 3
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[97]))
	if o == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if C != 20189268 {
		goto b
	}
	D = Fn2162(m, d, o, 2)
	a = m.M
	if D == 1 {
		c = 0
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[98]))
	if p == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if E != 20189268 {
		goto c
	}
	F = Fn2162(m, d, p, 2)
	a = m.M
	if F == 1 {
		c = 0
		goto a
	}
c:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93]))) = q
	*(*int32)(unsafe.Add(a, _consts[94])) = q
	Fn4274(m)
	a = m.M
	g = 0
	r = *(*int32)(unsafe.Add(a, _consts[95]))
	if r == -1 {
		c = g
		goto a
	}
	G = Fn4809(m)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(h)
	H = Fn5242(m, r, f+15, 1)
	a = m.M
	if -1 < H {
		c = g
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[23]))
	I = *(*int32)(unsafe.Add(a, _consts[96]))
	if I != 0 {
		goto j
	}
	if s == 6 {
		c = g
		goto a
	}
j:
	J = Fn4275(m, G, 3497, s, 1)
	a = m.M
	c = g
	goto a
}
func Fn7779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, b, n, g, c, o, d, h, p, e, i, q, r, j int32
	var k, s, t int64
	_ = q
	f = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	n = m.G0
	g = 16
	c = n - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	o = Fn4230(m, l1, f, f, 16916107, c+12, 1)
	a = m.M
	m.G0 = c + g
	if o != 0 {
		d = l0 + 8
		k = Fn5114(m)
		a = m.M
		s = *(*int64)(unsafe.Add(a, uint32(l0+16)))
		if k != s {
			e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			if e != 0 {
				i = e
			} else {
				i = 1
			}
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i)
			if e == 0 {
			} else {
				q = Fn4595(m, d, -1, 1)
				a = m.M
			}
			*(*int64)(unsafe.Add(a, uint32(l0+16))) = k
		} else {
			h = l0 + 24
			p = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
		}
		t = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0+16))) = t
		r = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(l0+24))) = r + -1
		j = 20198636
	} else {
		j = 0
	}
	m.G0 = b + 32
	return j
}
func Fn7830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, c, i, j, k, b, l, n, o, f, p, d, q, r, g int32
	_ = p
	if l2 == 2 {
		goto a
	}
	e = 2
	h = Fn4245(m, 16905999, l2, e, e)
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
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != 20198636 {
		goto c
	}
	f = 16920033
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16798665
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(b))) = 16905999
	p = Fn4103(m, l, 16847981, b)
	a = m.M
	m.G0 = b + 16
	return 0
b:
	d = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = Fn1816(m, c, q, 4240, d)
	a = m.M
	if r < d {
		goto e
	}
	g = 20198636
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
func Fn7831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, d, i, j, k, e, l, q, n, f, g, o, r, p int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 20228184 {
		goto a
	}
	h = 20228184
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
	if o == 20228640 {
		goto a
	}
	if o != 20228852 {
		r = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, r, 16906020)
		a = m.M
		return -1
	}
a:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p != 20198636 {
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
func Fn7847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, A, b, k, B, C, l, D, n, E, o, F, p, g, q, r int32
	var G, d, i, H, I, J, K, s, t, e, L, u, N, v, j, w int32
	var x, O, c, y, z, f int32
	_ = N
	h = 0
	if l0 == h {
		f = h
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A == 0 {
		f = h
		goto a
	}
	b = Fn3353(m, 20228184, l1, 0)
	a = m.M
	if b != 0 {
		goto f
	}
	k = 0
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	l = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if l == k {
		n = k
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = D
g:
	E = Fn4118(m, n, B)
	a = m.M
	if E != 0 {
		goto h
	}
	return -1
a:
	return f
f:
	G = m.G0
	d = G - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20213584 {
		goto c
	}
	if i == 20214160 {
		goto c
	}
	H = Fn2627(m, i, 20213584)
	a = m.M
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = Fn2627(m, I, 20214160)
	a = m.M
	if J != 0 {
		goto c
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	c = -1
b:
	m.G0 = d + 16
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		f = c
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		f = c
		goto a
	}
	Fn2144(m, b)
	a = m.M
	f = c
	goto a
h:
	o = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	p = F + 88
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if g == o {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	return 0
c:
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if K != 20225472 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if s != -1 {
		x = s
		goto e
	}
i:
	t = Fn2165(m, b)
	a = m.M
	if t != -1 {
		x = t
		goto e
	}
	e = Fn4125(m)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e+4)))
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	if L == u {
		goto j
	}
	Fn4105(m, e)
	a = m.M
	c = -1
	goto b
e:
	O = Fn2442(m, l0, b, x, d+12)
	a = m.M
	c = O
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	N = Fn4103(m, u, 17037031, d)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		c = -1
		goto b
	}
	j = -1
	w = v + j
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		c = j
		goto b
	}
	Fn2144(m, e)
	a = m.M
	c = j
	goto b
}
func Fn7867(m *base.Module, l0 int32) {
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
		Fn3367(m, l0)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7877(m *base.Module, l0 int32) {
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
		Fn3367(m, l0)
		a = m.M
	}
	t = Fn7878(m, l0)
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
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8009(m *base.Module, l0 int32, l1 int32) int32 {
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
		t = Fn2574(m, e, d)
		a = m.M
		l = t
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		i = 17037668
		h = 0
		p = m.G0
		b = p - 16
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
		f = Fn4648(m, i, h)
		a = m.M
		if f < h {
			g = h
		} else {
			if f != 0 {
				q = *(*int32)(unsafe.Add(a, uint32(b)+12))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
				if f != 1 {
					s = Fn4650(m, b+8, b+4, 0, f)
					a = m.M
					g = s
				} else {
					r = Fn4649(m, b+8, b+4)
					a = m.M
					g = r
				}
			} else {
				g = 20198636
			}
		}
		m.G0 = b + 16
		l = g
	}
	m.G0 = c + 16
	return l
}
func Fn8026(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4147(m, 16960771, 763)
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
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if ae != ac {
	}
m:
	o = 0
	af = *(*int32)(unsafe.Add(a, _consts[7]))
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
	I = 20150632
o:
	return I
h:
	c = Fn507(m, l1)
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
	Fn4147(m, 16960771, 763)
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
	Fn2144(m, b)
	a = m.M
f:
	F = C
	goto k
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&1 == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, O, 16951298)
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
		Fn4116(m, Q, 16791257)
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
	Fn4116(m, S, 16900796)
	a = m.M
	goto a
p:
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if T == 20189268 {
		b = c
		goto d
	}
	U = Fn1647(m, c)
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
	Fn2144(m, c)
	a = m.M
g:
	b = U
	goto d
q:
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&1 == 0 {
		X = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, X, 16951298)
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
		Fn4116(m, Z, 16791257)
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
	Fn4116(m, ab, 16900796)
	a = m.M
	goto b
}
func Fn8027(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4147(m, 16960771, 763)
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
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if ae != ac {
	}
m:
	o = 0
	af = *(*int32)(unsafe.Add(a, _consts[7]))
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
	I = 20150632
o:
	return I
h:
	c = Fn507(m, l1)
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
	Fn4147(m, 16960771, 763)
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
	Fn2144(m, b)
	a = m.M
f:
	F = C
	goto k
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&1 == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, O, 16951298)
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
		Fn4116(m, Q, 16791257)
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
	Fn4116(m, S, 16900796)
	a = m.M
	goto a
p:
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if T == 20189268 {
		b = c
		goto d
	}
	U = Fn1647(m, c)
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
	Fn2144(m, c)
	a = m.M
g:
	b = U
	goto d
q:
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&1 == 0 {
		X = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, X, 16951298)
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
		Fn4116(m, Z, 16791257)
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
	Fn4116(m, ab, 16900796)
	a = m.M
	goto b
}
func Fn8028(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4147(m, 16960771, 763)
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
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if ae != ac {
	}
m:
	o = 0
	af = *(*int32)(unsafe.Add(a, _consts[7]))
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
	I = 20150632
o:
	return I
h:
	c = Fn507(m, l1)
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
	Fn4147(m, 16960771, 763)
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
	Fn2144(m, b)
	a = m.M
f:
	F = C
	goto k
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&1 == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, O, 16951298)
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
		Fn4116(m, Q, 16791257)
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
	Fn4116(m, S, 16900796)
	a = m.M
	goto a
p:
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if T == 20189268 {
		b = c
		goto d
	}
	U = Fn1647(m, c)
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
	Fn2144(m, c)
	a = m.M
g:
	b = U
	goto d
q:
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&1 == 0 {
		X = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, X, 16951298)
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
		Fn4116(m, Z, 16791257)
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
	Fn4116(m, ab, 16900796)
	a = m.M
	goto b
}
func Fn8029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, Z, aa, ab, ac, z, e, ad, ae, n, A, o, B, p, af, C int32
	var D, ag, q, E, c, ah, ai, F, G, b, aj, ak, al, H, f, am int32
	var an, r, I, s, J, t, ao, K, L, ap, u, N, O, P, v, aq int32
	var ar, as, w, at, Q, au, R, S, g, av, j, k, aw, ax, h, ay int32
	var T, l, U, d, az, V, x, y, W, i, X int32
	_, _ = ay, az
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	if Z&16777216 == 0 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
	Fn4147(m, 16960771, 763)
	a = m.M
b:
	q = -1
d:
	E = q
k:
	v = E
l:
	if v != -1 {
		S = v
		goto m
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if as != aq {
	}
n:
	w = 0
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if Q == w {
		R = w
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = au
o:
	if R != 0 {
		X = w
		goto p
	}
	S = -1
m:
	g = S & 4095
	if 1024 < uint32(g) {
		goto q
	}
	i = g<<4 + 20252432
a:
	X = i
p:
	return X
i:
	c = Fn507(m, l1)
	a = m.M
	if c != 0 {
		goto r
	}
	b = 0
e:
	if b == 0 {
		goto n
	}
	if b != 0 {
		goto s
	}
	Fn4147(m, 16960771, 763)
	a = m.M
c:
	u = -1
f:
	N = u
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	v = N
	goto l
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&1 == 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, ac, 16951298)
		a = m.M
		goto b
	}
	z = 8
	e = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	if !(uint32(z) < uint32(e&-5)) {
		ad = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		E = ad * (1 - e&3)
		goto k
	}
	if e&3 == 2 {
		ae = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, ae, 16791257)
		a = m.M
		goto b
	}
	n = int32(uint32(e) >> 3)
	A = *(*int32)(unsafe.Add(a, uint32(l1+n<<2+8)))
	if uint32(e) < 16 {
		q = A
		goto d
	}
	o = n<<2 + l1 + 4
	B = n + -1
	p = A
u:
	if 3 < uint32(p) {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	C = af | p<<30
	D = B + -1
	if 0 < D {
		o = o + -4
		B = D
		p = C
		goto u
	}
	q = C
	goto d
v:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ag, 16900796)
	a = m.M
	goto b
r:
	ah = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ah == 20189268 {
		b = c
		goto e
	}
	ai = Fn1647(m, c)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	b = ai
	goto e
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&1 == 0 {
		al = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, al, 16951298)
		a = m.M
		goto c
	}
	H = 8
	f = *(*int32)(unsafe.Add(a, uint32(b+H)))
	if !(uint32(H) < uint32(f&-5)) {
		am = *(*int32)(unsafe.Add(a, uint32(b+12)))
		N = am * (1 - f&3)
		goto t
	}
	if f&3 == 2 {
		an = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, an, 16791257)
		a = m.M
		goto c
	}
	r = int32(uint32(f) >> 3)
	I = *(*int32)(unsafe.Add(a, uint32(b+r<<2+8)))
	if uint32(f) < 16 {
		u = I
		goto f
	}
	s = r<<2 + b + 4
	J = r + -1
	t = I
w:
	if 3 < uint32(t) {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	K = ao | t<<30
	L = J + -1
	if 0 < L {
		s = s + -4
		J = L
		t = K
		goto w
	}
	u = K
	goto f
x:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ap, 16900796)
	a = m.M
	goto c
q:
	if 1073741823 < uint32(g) {
		goto y
	}
	av = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	if k == av {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26]))) = ax + -1
	Fn2197(m, k)
	a = m.M
	l = k
A:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = g
	U = 8
	*(*int32)(unsafe.Add(a, uint32(l+U))) = U
	i = l
	goto a
y:
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto B
	}
	az = Fn4137(m)
	a = m.M
	i = 0
	goto a
z:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		ay = Fn4137(m)
		a = m.M
		i = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	T = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = T + 1
C:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	l = h
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	V = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < V {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = V + 1
D:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 16
	x = g
	y = d + 12
E:
	*(*int32)(unsafe.Add(a, uint32(y))) = x & 1073741823
	W = int32(uint32(x) >> 30)
	if W != 0 {
		x = W
		y = y + 4
		goto E
	}
	i = d
	goto a
}
func Fn8030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, Z, aa, ab, ac, z, e, ad, ae, n, A, o, B, p, af, C int32
	var D, ag, q, E, c, ah, ai, F, G, b, aj, ak, al, H, f, am int32
	var an, r, I, s, J, t, ao, K, L, ap, u, N, O, P, v, aq int32
	var ar, as, w, at, Q, au, R, S, g, av, j, k, aw, ax, h, ay int32
	var T, l, U, d, az, V, x, y, W, i, X int32
	_, _ = ay, az
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	if Z&16777216 == 0 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
	Fn4147(m, 16960771, 763)
	a = m.M
b:
	q = -1
d:
	E = q
k:
	v = E
l:
	if v != -1 {
		S = v
		goto m
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if as != aq {
	}
n:
	w = 0
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if Q == w {
		R = w
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = au
o:
	if R != 0 {
		X = w
		goto p
	}
	S = -1
m:
	g = S & 61440
	if 1024 < uint32(g) {
		goto q
	}
	i = g<<4 + 20252432
a:
	X = i
p:
	return X
i:
	c = Fn507(m, l1)
	a = m.M
	if c != 0 {
		goto r
	}
	b = 0
e:
	if b == 0 {
		goto n
	}
	if b != 0 {
		goto s
	}
	Fn4147(m, 16960771, 763)
	a = m.M
c:
	u = -1
f:
	N = u
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	v = N
	goto l
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&1 == 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, ac, 16951298)
		a = m.M
		goto b
	}
	z = 8
	e = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	if !(uint32(z) < uint32(e&-5)) {
		ad = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		E = ad * (1 - e&3)
		goto k
	}
	if e&3 == 2 {
		ae = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, ae, 16791257)
		a = m.M
		goto b
	}
	n = int32(uint32(e) >> 3)
	A = *(*int32)(unsafe.Add(a, uint32(l1+n<<2+8)))
	if uint32(e) < 16 {
		q = A
		goto d
	}
	o = n<<2 + l1 + 4
	B = n + -1
	p = A
u:
	if 3 < uint32(p) {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	C = af | p<<30
	D = B + -1
	if 0 < D {
		o = o + -4
		B = D
		p = C
		goto u
	}
	q = C
	goto d
v:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ag, 16900796)
	a = m.M
	goto b
r:
	ah = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ah == 20189268 {
		b = c
		goto e
	}
	ai = Fn1647(m, c)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	b = ai
	goto e
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&1 == 0 {
		al = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, al, 16951298)
		a = m.M
		goto c
	}
	H = 8
	f = *(*int32)(unsafe.Add(a, uint32(b+H)))
	if !(uint32(H) < uint32(f&-5)) {
		am = *(*int32)(unsafe.Add(a, uint32(b+12)))
		N = am * (1 - f&3)
		goto t
	}
	if f&3 == 2 {
		an = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, an, 16791257)
		a = m.M
		goto c
	}
	r = int32(uint32(f) >> 3)
	I = *(*int32)(unsafe.Add(a, uint32(b+r<<2+8)))
	if uint32(f) < 16 {
		u = I
		goto f
	}
	s = r<<2 + b + 4
	J = r + -1
	t = I
w:
	if 3 < uint32(t) {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	K = ao | t<<30
	L = J + -1
	if 0 < L {
		s = s + -4
		J = L
		t = K
		goto w
	}
	u = K
	goto f
x:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ap, 16900796)
	a = m.M
	goto c
q:
	if 1073741823 < uint32(g) {
		goto y
	}
	av = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	if k == av {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26]))) = ax + -1
	Fn2197(m, k)
	a = m.M
	l = k
A:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = g
	U = 8
	*(*int32)(unsafe.Add(a, uint32(l+U))) = U
	i = l
	goto a
y:
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto B
	}
	az = Fn4137(m)
	a = m.M
	i = 0
	goto a
z:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		ay = Fn4137(m)
		a = m.M
		i = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	T = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = T + 1
C:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	l = h
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	V = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < V {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = V + 1
D:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 16
	x = g
	y = d + 12
E:
	*(*int32)(unsafe.Add(a, uint32(y))) = x & 1073741823
	W = int32(uint32(x) >> 30)
	if W != 0 {
		x = W
		y = y + 4
		goto E
	}
	i = d
	goto a
}
func Fn8054(m *base.Module, l0 int32, l1 int32) int32 {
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
		t = Fn4230(m, l1, l1+16, s, 16971054, c+12, 0)
		a = m.M
		i = t
	} else {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, r, 16924329)
		a = m.M
		i = q
	}
	m.G0 = c + 16
	if i == 0 {
		e = f
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(b)+28))
		j = Fn3114(m, u, 0)
		a = m.M
		if j == 0 {
			e = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			v = *(*int32)(unsafe.Add(a, _consts[5]))
			w = m.G0
			k = 16
			d = w - k
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
			x = Fn12717(m, v, 17054632, b)
			a = m.M
			m.G0 = d + k
			e = 20198636
		}
	}
	m.G0 = b + 32
	return e
}
func Fn8071(m *base.Module, l0 int32) int64 {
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
	o = Fn12324(m, 20130272, c)
	a = m.M
	u = *(*int64)(unsafe.Add(a, _consts[99]))
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, _consts[100]))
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
	s = *(*int32)(unsafe.Add(a, _consts[75]))
	g = Fn12342(m, s, 1, d+8)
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
		*(*int32)(unsafe.Add(a, _consts[23])) = g
	}
	m.G0 = d + 16
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	return base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i64_s(x), float64(1e+09)), base.F64_convert_i32_s(t)))
}
func Fn8117(m *base.Module) int32 {
	a := m.M
	var e, c, h, f, b, i, d int32
	var g int64
	e = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	c = Fn12723(m, e)
	a = m.M
	if c == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if h&3 == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), e)
a:
	if c == 0 {
		goto d
	}
	g = base.I64_extend_i32_u(int32(4))
	f = base.I32_wrap_i64(g * g)
	b = Fn12723(m, f)
	a = m.M
	if b == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if i&3 == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	base.MemoryFill(m, b, int32(0), f)
b:
	if b == 0 {
		goto c
	}
	d = Fn12723(m, 16)
	a = m.M
	if d == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int64)(unsafe.Add(a, uint32(b))) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 1167088121787636990
	return d
d:
	return 0
c:
	Fn12726(m, c)
	a = m.M
	goto d
e:
	Fn12726(m, b)
	a = m.M
	goto c
	goto c
}
func Fn8180(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, d, h, i, e, c, j, k int32
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = (g + -8) & 255
	if uint32(d) < 6 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))))
		m.G0 = b + 16
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961452
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	i = m.G0
	e = 16
	c = i - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	j = Fn12717(m, h, 17055801, b)
	a = m.M
	m.G0 = c + e
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8181(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, d, h, i, e, c, j, k int32
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = (g + -8) & 255
	if uint32(d) < 4 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))))
		m.G0 = b + 16
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 234
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961452
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	i = m.G0
	e = 16
	c = i - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	j = Fn12717(m, h, 17055801, b)
	a = m.M
	m.G0 = c + e
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn8203(m, l1, l2, 1, l3, q, int64(uint64(p&(q^-1))>>63)+z, b)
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
func Fn8247(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, k, g, l, h, d, n, o, p, i, b, q, r, s int32
	var j int64
	_ = r
	if l1 == 0 {
	} else {
		c = l0
		for {
			e = *(*int32)(unsafe.Add(a, uint32(c+516)))
			if e != 0 {
				c = e
				continue
			}
			break
			break
		}
		f = c + 592
		k = *(*int32)(unsafe.Add(a, uint32(f)))
		g = l1 + -8
		l = *(*int32)(unsafe.Add(a, uint32(g)))
		h = l + 8
		d = k - h
		*(*int32)(unsafe.Add(a, uint32(f))) = d
		n = *(*int32)(unsafe.Add(a, uint32(c+600)))
		if uint32(n) < 2 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(c+596)))
			p = m.G0
			i = 48
			b = p - i
			m.G0 = b
			j = *(*int64)(unsafe.Add(a, uint32(c+560)))
			*(*int32)(unsafe.Add(a, uint32(b+40))) = l2
			*(*int32)(unsafe.Add(a, uint32(b+28))) = o
			*(*int32)(unsafe.Add(a, uint32(b+24))) = d
			*(*int32)(unsafe.Add(a, uint32(b+20))) = h
			*(*int32)(unsafe.Add(a, uint32(b+16))) = 45
			*(*float64)(unsafe.Add(a, uint32(b+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(d), base.F32_convert_i64_u(j)))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			q = *(*int32)(unsafe.Add(a, _consts[5]))
			r = Fn12634(m, q, 17058643, b)
			a = m.M
			m.G0 = b + i
		}
		s = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		m.T0[s].(func(*base.Module, int32))(m, g)
		a = m.M
	}
	return
}
func Fn8255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, g, c, h, i, d, j, e int32
	b = l0 + 248
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if g != 0 {
		goto a
	}
	c = 4455
b:
	h = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0+168, l0+164, f)
	a = m.M
	if h != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn8260(m, l0, i)
	a = m.M
	if d != 0 {
		e = d
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4459
	j = Fn8261(m, l0, l1, l2, l3)
	a = m.M
	e = j
d:
	return e
a:
	c = 4454
	goto b
}
func Fn8325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn8326(m, l0, j, l1, l2, i, k, l3, base.B2i32(l == c), 1, c)
	a = m.M
	m.G0 = b + d
	return n
}
func Fn8413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b int32
	switch l1 + -15 {
	case 0:
		b = 39
		goto a
	default:
	case 6:
		goto b
	case 21:
		goto c
	}
	if l1 != 28 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == 0 {
		b = 59
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	b = -1
a:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4524
	return 39
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 39
	return 46
}
func Fn8420(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(d, uint32(c)+uint32(_consts[103]))))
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
func Fn8458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var v, c, h, n, a, w, i, o, p, q, x, j, e, k, l, r int32
	var s, t, d, f, y, g int32
	var u int64
	v = m.G0
	c = v - 16
	m.G0 = c
	if uint32(l1) <= uint32(l0) {
		goto f
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	n = 4
	if uint32(n) < uint32(l1) {
		goto g
	}
	a = n
h:
	if a != 16 {
		goto i
	}
	w = Fn12723(m, l0)
	b = m.M
	j = w
j:
	if j != 0 {
		goto k
	}
	k = 48
d:
	if k != 0 {
		g = h
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l == 0 {
		g = h
		goto b
	}
	if l0 == 0 {
		goto l
	}
	base.MemoryFill(m, l, int32(0), l0)
l:
	g = l
b:
	m.G0 = c + 16
	return g
f:
	r = 1
	if l0 != 0 {
		goto m
	}
	d = 0
e:
	f = Fn12723(m, d)
	b = m.M
	if f == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f+-4))))
	if y&3 == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryFill(m, f, int32(0), d)
c:
	g = f
	goto b
g:
	a = l1
	goto h
a:
	k = e
	goto d
i:
	i = 28
	if a&3 != 0 {
		e = i
		goto a
	}
	o = int32(uint32(a) >> 2)
	if o == 0 {
		e = i
		goto a
	}
	if 1 < uint32(base.I32_popcnt(o)) {
		e = i
		goto a
	}
	if !(uint32(l0) <= uint32(-64-a)) {
		k = 48
		goto d
	}
	p = 16
	if uint32(p) < uint32(a) {
		goto n
	}
	q = p
o:
	x = Fn12731(m, q, l0)
	b = m.M
	j = x
	goto j
n:
	q = a
	goto o
k:
	*(*int32)(unsafe.Add(b, uint32(c+12))) = j
	e = 0
	goto a
m:
	u = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(r)
	s = base.I32_wrap_i64(u)
	if uint32(r|l0) < 65536 {
		d = s
		goto e
	}
	if base.I32_wrap_i64(int64(uint64(u)>>32)) != 0 {
		goto p
	}
	t = s
q:
	d = t
	goto e
p:
	t = -1
	goto q
}
func Fn8565(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, h, c, e, i, j, k, f, l int32
	var n, o, p, q int64
	d = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(d)
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(h)
	c = b + 36
	e = b + 47
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch i {
	default:
	case 1:
		goto a
	case 2:
		goto b
	case 3:
		goto c
	}
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	if k == f {
		goto d
	}
	l = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(l)
c:
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 48
	return
b:
	Fn8594(m, 19763090, 113, 19763536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8624(m, 19763448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19763048, 85, 19763536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8572(m *base.Module, l0 int32) {
	b := m.M
	var d, e, c, a int32
	d = 0
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19602384
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19601556
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	Fn8607(m, l0, 20217688, 4607, 4608, 4609, 17061944, d, a+4, 19579800, 10, 19579680, 28, c)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8574(m *base.Module, l0 int32) {
	b := m.M
	var d, c, a int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19606232
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8607(m, l0, 20217688, 4610, 4608, 4609, 17060306, 1, a+4, 19579831, 12, 19579680, 28, 112)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8575(m *base.Module, l0 int32) {
	b := m.M
	var d, f, c, a, e int32
	d = 0
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19602532
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19601600
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	e = 4
	Fn8607(m, l0, 20217688, 4611, 4612, 4609, 17060119, d, a+e, 20102547, e, 19579680, 28, c)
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
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19605080
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn8607(m, l0, 20217688, 4613, 4608, 4609, 17060315, 1, a+4, 19579843, 3, 19579680, 28, 100)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8577(m *base.Module, l0 int32) {
	b := m.M
	var d, e, c, a, f int32
	d = 0
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19606780
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	Fn8607(m, l0, f, 4614, 4608, 4609, 17062879, 1, a+4, 19580037, 19, 19579680, 28, 64)
	b = m.M
	m.G0 = a + c
	return
}
func Fn8578(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a, f int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19602100
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, f, 4615, 4608, 4609, 17062951, c, a+4, 19580001, 18, 19579680, 28, 80)
	b = m.M
	m.G0 = a + d
	return
}
func Fn8603(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19605348
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, 20217688, 4627, 4608, 4609, 17063321, c, a+4, 19579810, 21, 19579680, 28, 8)
	b = m.M
	m.G0 = a + d
	return
}
func Fn8610(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, u, v, w, x, b, d, h, y, i, j, k, l, n, o, z int32
	var e, f, p, q, r, A, s, t, B, C, D, g int32
	_, _ = y, B
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	if c <= -1 {
		goto c
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = c + 1
	v = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if v == u {
		goto d
	}
	w = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if d == 1 {
		goto e
	}
	h = d
f:
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(h)
	if d != 1 {
		goto a
	}
	y = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	if i == j {
		goto g
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[107]))
	if l == k {
		goto h
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[108]))
	z = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, _consts[109])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[107])) = n
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(n)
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
	Fn2144(m, f)
	a = m.M
b:
	r = e + 4
	if l<<2 != r {
		e = r
		goto i
	}
	if z == 0 {
		goto a
	}
	Fn12725(m, o)
	a = m.M
a:
	m.G0 = b + 16
d:
	s = 0
	t = Fn3050(m, 19595380, 17, 1, s, s)
	a = m.M
	if t != 0 {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[104]))
		*(*int32)(unsafe.Add(a, _consts[104])) = C + -1
		return t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G0
	g = D - 16
	m.G0 = g
	if c != -1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, g+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = w
	goto f
h:
	A = 0
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(A)
	goto a
g:
	Fn10203(m, b+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8616(m *base.Module, l0 int32) {
	a := m.M
	var n, o, f, p, g, d, q, r, s, t, c, h, i, u, v, w int32
	var x, j, y, k, b, z, e, l int32
	var A, B, C, D int64
	n = 0
	o = m.G0
	f = o - 16
	m.G0 = f
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	g = p + 88
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, _consts[110]))
	if r == 2 {
		goto c
	}
	s = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = s
	i = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + 15
	u = *(*int32)(unsafe.Add(a, _consts[110]))
	if u != 2 {
		goto d
	}
	Fn4273(m, i)
	a = m.M
	v = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = h
	w = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if w == v {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = c + 16
c:
	x = *(*int32)(unsafe.Add(a, _consts[111]))
	if q == x {
		goto e
	}
	j = 0
	y = m.G0
	k = 48
	b = y - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(z)
	Fn11411(m, b+36, b+47)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + k
f:
	m.G0 = f + 16
	return
e:
	Fn8570(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = Fn12722(m, 8)
	a = m.M
	if e != 0 {
		goto g
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn11406(m, c+4)
	a = m.M
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(e))) = 19765396
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	goto f
}
func Fn8617(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 8
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, u, v, w, x, b, d, h, y, i, j, k, l, n, o, z int32
	var e, f, p, q, r, A, s, t, B, C, D, g int32
	_, _ = y, B
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	if c <= -1 {
		goto c
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = c + 1
	v = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if v == u {
		goto d
	}
	w = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if d == 1 {
		goto e
	}
	h = d
f:
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(h)
	if d != 1 {
		goto a
	}
	y = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	if i == j {
		goto g
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[107]))
	if l == k {
		goto h
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[108]))
	z = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, _consts[109])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[107])) = n
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(n)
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
	Fn2144(m, f)
	a = m.M
b:
	r = e + 4
	if l<<2 != r {
		e = r
		goto i
	}
	if z == 0 {
		goto a
	}
	Fn12725(m, o)
	a = m.M
a:
	m.G0 = b + 16
d:
	s = 0
	t = Fn3050(m, 19595380, 17, 1, s, s)
	a = m.M
	if t != 0 {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[104]))
		*(*int32)(unsafe.Add(a, _consts[104])) = C + -1
		return t
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G0
	g = D - 16
	m.G0 = g
	if c != -1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, g+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = w
	goto f
h:
	A = 0
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(A)
	goto a
g:
	Fn10203(m, b+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8639(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a, f int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[45]))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19601668
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19601468
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, f, 4635, 4608, 4609, 17018635, c, a+4, 19579735, 22, 19579757, 43, 40)
	b = m.M
	m.G0 = a + d
	return
}
func Fn8646(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 8
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8650(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	}
	b = Fn12723(m, 8)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19765972
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
		return
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8664(m *base.Module, l0 int32) {
	a := m.M
	var x, e, h, f, i, j, s, k, c, y, d, l, b, z, n, t int32
	var A, B, C, D, g, o, u, p, q, r, E, v, F, G int32
	var w int64
	x = m.G0
	e = x - 16
	m.G0 = e
	h = 4
	f = e + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	c = 4
	y = m.G0
	d = y - 16
	m.G0 = d
	l = 1
	w = base.I64_extend_i32_u(c) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(w)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = c
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = d + 16
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E != 1 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == 0 {
		goto i
	}
	Fn8571(m, v, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(w)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = c
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(c) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	z = Fn12730(m, d+12, 4, b)
	a = m.M
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == 0 {
		goto a
	}
	t = c * i
	if t == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, t)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	u = 0
m:
	p = b
	q = u
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	u = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = c
	goto d
k:
	A = Fn12728(m, j, b)
	a = m.M
	g = A
	goto b
n:
	if uint32(c) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	B = Fn12730(m, d+8, 4, b)
	a = m.M
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = C
	goto b
o:
	D = Fn12722(m, b)
	a = m.M
	g = D
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	m.G0 = e + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8668(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 12
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8712(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, d, j, e, f, k, l, n, g, o, s, p, h, i, t, c int32
	var u, q, b int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if d == 20193232 {
		b = l0
		goto a
	}
	j = 20193232
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto d
	}
	f = d
e:
	if f != j {
		goto f
	}
	i = 1
c:
	if i != 0 {
		b = l0
		goto a
	}
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741824 <= c {
		b = t
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = c + 1
	if c == 1073741823 {
		b = u
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = c
	if c != 0 {
		b = q
		goto a
	}
	Fn2144(m, 20193232)
	a = m.M
	b = q
a:
	return b
b:
	i = h
	goto c
d:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if n < 1 {
		h = l
		goto b
	}
	g = e + 16
	o = n
g:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == j {
		goto h
	}
	p = o + -1
	if p == 0 {
		h = l
		goto b
	}
	g = g + 4
	o = p
	goto g
i:
	h = 0
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if k != 0 {
		f = k
		goto e
	}
	goto i
h:
	i = 1
	goto c
}
func Fn8721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, e, f, g, j, d, c, k, l, n, h int32
	var o, p, q, r int64
	i = m.G0
	b = i - 48
	m.G0 = b
	e = Fn2152(m, l1)
	a = m.M
	if e != 0 {
		goto a
	}
	f = 16
	g = b + f
	j = m.G0
	d = j - f
	m.G0 = d
	c = Fn4125(m)
	a = m.M
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, _consts[110]))
	if l == 2 {
		goto c
	}
	Fn8564(m, d+15)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, _consts[111]))
	if k == n {
		goto d
	}
	Fn8565(m, g, c)
	a = m.M
e:
	m.G0 = d + 16
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	h = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 48
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	h = 0
	goto f
d:
	Fn8570(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8566(m, g)
	a = m.M
	goto e
}
func Fn8782(m *base.Module) {
	a := m.M
	var d, e, c, f, g, h, i, b, j int32
	_ = g
	d = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	switch d {
	default:
	case 2:
		goto a
	case 3:
		goto b
	}
	e = 2
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(e)
	c = Fn12723(m, 112)
	a = m.M
	if c == 0 {
		goto c
	}
	f = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	g = 0
	h = 3
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(h)
	*(*int32)(unsafe.Add(a, _consts[114])) = c
b:
	return
a:
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19763090
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19764604
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11145(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d int32
	var e int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + 1
	if c < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn8861(m, l0, l3)
		a = m.M
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+232)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+228)) = l2
		e = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+236)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+216)) = e
		*(*uint8)(unsafe.Add(a, uint32(l0)+244)) = uint8(d)
		return
	}
}
func Fn8791(m *base.Module, l0 int32) {
	a := m.M
	var x, e, h, f, i, j, s, k, c, y, d, l, b, z, n, t int32
	var A, B, C, D, g, o, u, p, q, r, E, v, F, G int32
	var w int64
	x = m.G0
	e = x - 16
	m.G0 = e
	h = 4
	f = e + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	c = 4
	y = m.G0
	d = y - 16
	m.G0 = d
	l = 1
	w = base.I64_extend_i32_u(c) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(w)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = c
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = d + 16
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E != 1 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == 0 {
		goto i
	}
	Fn8571(m, v, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(w)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = c
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(c) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	z = Fn12730(m, d+12, 4, b)
	a = m.M
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == 0 {
		goto a
	}
	t = c * i
	if t == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, t)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	u = 0
m:
	p = b
	q = u
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	u = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = c
	goto d
k:
	A = Fn12728(m, j, b)
	a = m.M
	g = A
	goto b
n:
	if uint32(c) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	B = Fn12730(m, d+8, 4, b)
	a = m.M
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = C
	goto b
o:
	D = Fn12722(m, b)
	a = m.M
	g = D
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	m.G0 = e + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8807(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a, f int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19605204
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, f, 4651, 4608, 4609, 17063115, c, a+4, 19579921, 26, 19579680, 28, 48)
	b = m.M
	m.G0 = a + d
	return
}
func Fn8811(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, w, x, y, z, c, e, j, A, k, l, n, o, p, q, B int32
	var f, g, r, s, t, C, u, h, D, E, v, F, G, H, b, I int32
	var J, K, i int32
	_, _ = A, I
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	if d <= -1 {
		goto d
	}
	w = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = d + 1
	x = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if x == w {
		goto e
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if e == 1 {
		goto f
	}
	j = e
g:
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(j)
	if e != 1 {
		goto a
	}
	A = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(k)
	if k == l {
		goto h
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[107]))
	if o == n {
		goto i
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[108]))
	B = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, _consts[109])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[107])) = p
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(p)
	f = n
j:
	g = *(*int32)(unsafe.Add(a, uint32(q+f)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	t = f + 4
	if o<<2 != t {
		f = t
		goto j
	}
	if B == 0 {
		goto a
	}
	Fn12725(m, q)
	a = m.M
a:
	m.G0 = c + 16
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if -1 < h {
		goto k
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, E, 16907809)
	a = m.M
	b = D
b:
	if b != 0 {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[104]))
		*(*int32)(unsafe.Add(a, _consts[104])) = J + -1
		return b
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G0
	i = K - 16
	m.G0 = i
	if d != -1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, i+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(C)
	goto a
h:
	Fn10203(m, c+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if u != 0 {
		v = 0
		F = Fn3050(m, u, h, 1, v, v)
		a = m.M
		b = F
		goto b
	}
	if h == 0 {
		b = 20275416
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, H, 16907861)
	a = m.M
	b = G
	goto b
l:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i, y int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(p-d) {
		goto d
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	k = 0
	Fn8633(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = Fn8682(m, l0, 19618064, l1, l2)
	a = m.M
	return y
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(n) {
		goto i
	}
	h = g
j:
	Fn8635(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = o
	goto h
i:
	h = n
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = c + 16
	goto f
}
func Fn8842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, g, f, o, d, e, h, i, j, k, p, b, q int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		m.G0 = c + 16
		return l0 + 4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	g = 4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + g
	f = c + g
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(f)+8))
		e = *(*int32)(unsafe.Add(a, uint32(f)+4))
		if e == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = i
				if i != 0 {
				} else {
					Fn2144(m, e)
					a = m.M
				}
			}
		}
		if d == 0 {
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
	}
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19576004
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19576020
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11145(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8864(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19604340
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19601644
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, 20217688, 4654, 4655, 4609, 17063712, c, a+4, 19580120, 21, 19579680, 28, 264)
	b = m.M
	m.G0 = a + d
	return
}
func Fn8893(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, h, d, e, i, j, g, k, l, n, b int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if -1 < e {
		if d == 0 {
			if e != 0 {
				l = 0
				n = *(*int32)(unsafe.Add(a, _consts[6]))
				Fn4116(m, n, 16907861)
				a = m.M
				b = l
			} else {
				b = 20275416
			}
		} else {
			g = 0
			k = Fn3050(m, d, e, 1, g, g)
			a = m.M
			b = k
		}
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, j, 16907809)
		a = m.M
		b = i
	}
	if b == 0 {
		Fn8544(m, 19763332)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if h == 0 {
		} else {
			Fn12726(m, d)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
}
func Fn8926(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 36
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8940(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, k, A, B, l, n, g, o, f, C, D, p, q, r, E, s int32
	var c, F, G, t, u, H, I, d, J, K, v, w, h, L, N, b int32
	var i, x, O, y, j, P, Q, R, S, T, e, U int32
	var V, W, X, Y int64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if z != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 2 {
		goto c
	}
	if k != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = B
h:
	Fn12725(m, s)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if c == 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[104]))
	if F < G {
		goto i
	}
	Fn8601(m, c)
	a = m.M
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if H < 1 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn12725(m, I)
	a = m.M
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if d == 0 {
		goto b
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[104]))
	if J < K {
		goto k
	}
	Fn8601(m, d)
	a = m.M
l:
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != L {
		goto e
	}
	N = m.G0
	b = N - 16
	m.G0 = b
	i = 4
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = x << 1
	if uint32(i) < uint32(y) {
		goto m
	}
	j = i
n:
	Fn8635(m, b+i, x, O, j, 4, 36)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if P != 1 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, Q, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == 0 {
		goto p
	}
	g = l
	o = n
q:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[104]))
	if C < D {
		goto r
	}
	Fn8601(m, f)
	a = m.M
d:
	r = o + -1
	if r != 0 {
		g = g + 4
		o = r
		goto q
	}
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 0 {
		goto c
	}
	s = l
	goto h
r:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
	goto d
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
b:
	goto l
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = T + h*36
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Y
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = U
	return
m:
	j = y
	goto n
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	m.G0 = b + 16
	goto e
}
func Fn8961(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, h, u, v, w, i, j, x, y, d, z, e, k int32
	var c, l, n, A, B, C, D, E, F, G, H, I, o, J, f, p int32
	var g, q int64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if r == 3 {
		goto e
	}
	s = m.G0
	b = s - 16
	m.G0 = b
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	if t != h {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = u
	w = Fn4272(m)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	if i == j {
		goto f
	}
	Fn4273(m, w)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = v
	y = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if y == x {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	d = *(*int32)(unsafe.Add(a, _consts[115]))
	if 2 < uint32(d) {
		goto h
	}
	z = Fn11390(m, d)
	a = m.M
	c = z
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + -1
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if l != 1 {
		goto j
	}
	Fn11391(m, c)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	if g == q {
		goto k
	}
g:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	A = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = n
	B = Fn4272(m)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if C == 3 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Fn11404(m, l0+28, b+8)
	a = m.M
l:
	Fn4273(m, B)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = A
	E = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if E == D {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F != 1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if G != 0 {
		goto b
	}
	m.G0 = b + 16
	o = l0 + 24
n:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
o:
	return f
c:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H != 1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if I != 0 {
		goto c
	}
	o = l0 + 24
	goto n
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
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if k <= -1 {
		goto d
	}
	c = e
	goto i
}
func Fn8974(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a, f int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19606848
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, f, 4660, 4661, 4609, 17063004, c, a+4, 19579947, 36, 19579680, 28, 72)
	b = m.M
	m.G0 = a + d
	return
}
func Fn9016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, b, q, e, d, r, c, f, j, k, s, l, n, g, h int32
	var t, u, v, w, x, i, y, z int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 1 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if p == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != e {
		i = e
		goto b
	}
	d = 1
	r = m.G0
	c = r - 16
	m.G0 = c
	f = d + e
	if uint32(d) <= uint32(f) {
		goto d
	}
	j = 0
	Fn8633(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8594(m, 19779544, 81, 19613216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = 93
	*(*uint8)(unsafe.Add(a, uint32(y+i))) = uint8(z)
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = x
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = 8
	n = k << 1
	if uint32(f) < uint32(n) {
		goto f
	}
	g = f
g:
	if uint32(g) < uint32(l) {
		goto h
	}
	h = g
i:
	Fn8635(m, c+4, k, s, h, d, d)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, u, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = n
	goto g
h:
	h = l
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	m.G0 = c + 16
	goto e
}
func Fn9018(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, b, q, e, d, r, c, f, j, k, s, l, n, g, h int32
	var t, u, v, w, x, i, y, z int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 1 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if p == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != e {
		i = e
		goto b
	}
	d = 1
	r = m.G0
	c = r - 16
	m.G0 = c
	f = d + e
	if uint32(d) <= uint32(f) {
		goto d
	}
	j = 0
	Fn8633(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = 125
	*(*uint8)(unsafe.Add(a, uint32(y+i))) = uint8(z)
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = x
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = 8
	n = k << 1
	if uint32(f) < uint32(n) {
		goto f
	}
	g = f
g:
	if uint32(g) < uint32(l) {
		goto h
	}
	h = g
i:
	Fn8635(m, c+4, k, s, h, d, d)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, u, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = n
	goto g
h:
	h = l
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	m.G0 = c + 16
	goto e
}
func Fn9064(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, b, q, e, d, r, c, f, j, k, s, l, n, g, h int32
	var t, u, v, w, x, i, y, z int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 1 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if p == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != e {
		i = e
		goto b
	}
	d = 1
	r = m.G0
	c = r - 16
	m.G0 = c
	f = d + e
	if uint32(d) <= uint32(f) {
		goto d
	}
	j = 0
	Fn8633(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8594(m, 19779544, 81, 19615888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = 125
	*(*uint8)(unsafe.Add(a, uint32(y+i))) = uint8(z)
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = x
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = 8
	n = k << 1
	if uint32(f) < uint32(n) {
		goto f
	}
	g = f
g:
	if uint32(g) < uint32(l) {
		goto h
	}
	h = g
i:
	Fn8635(m, c+4, k, s, h, d, d)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, u, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = n
	goto g
h:
	h = l
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	m.G0 = c + 16
	goto e
}
func Fn9163(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a, h, c, d, i, e, f, j int32
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 9
	d = h
	for {
		i = int32(*(*uint8)(unsafe.Add(b, uint32(d&15)+uint32(_consts[116]))))
		*(*uint8)(unsafe.Add(b, uint32(a+8+c+-2))) = uint8(i)
		e = c + -1
		f = int32(uint32(d) >> 4)
		if f != 0 {
			c = e
			d = f
			continue
		}
		break
		break
	}
	j = Fn9165(m, l1, 1, 20106596, 2, a+8+e+-1, 9-e)
	b = m.M
	m.G0 = a + 16
	return j
}
func Fn9184(m *base.Module, l0 int32, l1 int32) {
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
	Fn2144(m, l0)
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
func Fn9187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, h, d, e, i, j, g, k, l, n, b int32
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if -1 < e {
		if d == 0 {
			if e != 0 {
				l = 0
				n = *(*int32)(unsafe.Add(a, _consts[6]))
				Fn4116(m, n, 16907861)
				a = m.M
				b = l
			} else {
				b = 20275416
			}
		} else {
			g = 0
			k = Fn3050(m, d, e, 1, g, g)
			a = m.M
			b = k
		}
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, j, 16907809)
		a = m.M
		b = i
	}
	if b == 0 {
		Fn8544(m, 19763332)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if h == 0 {
		} else {
			Fn12726(m, d)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
}
func Fn9217(m *base.Module, l0 int32) {
	b := m.M
	var d, e, c, a int32
	d = 0
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19601784
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	Fn8607(m, l0, 20217688, 4677, 4678, 4609, 17060056, d, a+4, 19579719, c, 19579680, 28, 80)
	b = m.M
	m.G0 = a + c
	return
}
func Fn9353(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a, f int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[117]))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19602628
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, f, 4723, 4724, 4609, 17062720, c, a+4, 19579708, 11, 19579680, 28, 60)
	b = m.M
	m.G0 = a + d
	return
}
func Fn9382(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, g, c, p, b, h, i, j, q, r, k, s, l, t, e int32
	var u, d, v int32
	var n, w int64
	f = 0
	o = m.G0
	g = 16
	c = o - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967296
	p = m.G0
	b = p - g
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < f {
		i = h ^ -2147483648
	} else {
		i = 1
	}
	switch i {
	default:
		j = 8
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 + j
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4727))<<32 | base.I64_extend_i32_u(b+4)
		q = Fn8682(m, c, 19618064, 16780778, b+j)
		a = m.M
		e = q
	case 1:
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4728))<<32 | base.I64_extend_i32_u(b+4)
		r = Fn8682(m, c, 19618064, 16780778, b+8)
		a = m.M
		e = r
	case 2:
		k = 8
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 + k
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4729))<<32 | base.I64_extend_i32_u(b+4)
		s = Fn8682(m, c, 19618064, 16780778, b+k)
		a = m.M
		e = s
	case 3:
		l = 4
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 + l
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(b+l)
		t = Fn8682(m, c, 19618064, 16780778, b+8)
		a = m.M
		e = t
	}
	m.G0 = b + 16
	if e == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
		w = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = w
		m.G0 = c + 16
		return
	}
	u = m.G0
	d = u - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 15
	n = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(n)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(n)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9452(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, d, h, i int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if f == 3 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20511240
		Fn9434(m, 20511244, b+12)
		a = m.M
	}
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[119]))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	if d < g {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		i = *(*int32)(unsafe.Add(a, _consts[119]))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
		m.G0 = b + 16
		return
	}
}
func Fn9453(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, d, h, i int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if f == 3 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504544
		Fn9434(m, 20504548, b+12)
		a = m.M
	}
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[121]))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	if d < g {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		i = *(*int32)(unsafe.Add(a, _consts[121]))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
		m.G0 = b + 16
		return
	}
}
func Fn9461(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, d, h, i int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if f == 3 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504632
		Fn9434(m, 20504636, b+12)
		a = m.M
	}
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[123]))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	if d < g {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		i = *(*int32)(unsafe.Add(a, _consts[123]))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
		m.G0 = b + 16
		return
	}
}
func Fn9465(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, d, h, i int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if f == 3 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504616
		Fn9434(m, 20504620, b+12)
		a = m.M
	}
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[125]))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	if d < g {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		i = *(*int32)(unsafe.Add(a, _consts[125]))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
		m.G0 = b + 16
		return
	}
}
func Fn9484(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, h, d, e, i, j, g, k, l, n, b int32
	c = *(*int32)(unsafe.Add(a, _consts[57]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if -1 < e {
		if d == 0 {
			if e != 0 {
				l = 0
				n = *(*int32)(unsafe.Add(a, _consts[6]))
				Fn4116(m, n, 16907861)
				a = m.M
				b = l
			} else {
				b = 20275416
			}
		} else {
			g = 0
			k = Fn3050(m, d, e, 1, g, g)
			a = m.M
			b = k
		}
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, j, 16907809)
		a = m.M
		b = i
	}
	if b == 0 {
		Fn8544(m, 19763332)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if h == 0 {
		} else {
			Fn12726(m, d)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
}
func Fn9495(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 12
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9556(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19601908
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19606600
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, 20217688, 4734, 4735, 4609, 17063712, c, a+4, 19580082, 17, 19579680, 28, 56)
	b = m.M
	m.G0 = a + d
	return
}
func Fn9582(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19605620
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, 20217688, 4738, 4739, 4609, 17063712, c, a+4, 19580099, 21, 19579680, 28, 240)
	b = m.M
	m.G0 = a + d
	return
}
func Fn9588(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, h, d, e, i, j, g, k, l, n, b int32
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if -1 < e {
		if d == 0 {
			if e != 0 {
				l = 0
				n = *(*int32)(unsafe.Add(a, _consts[6]))
				Fn4116(m, n, 16907861)
				a = m.M
				b = l
			} else {
				b = 20275416
			}
		} else {
			g = 0
			k = Fn3050(m, d, e, 1, g, g)
			a = m.M
			b = k
		}
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, j, 16907809)
		a = m.M
		b = i
	}
	if b == 0 {
		Fn8544(m, 19763332)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if h == 0 {
		} else {
			Fn12726(m, d)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
}
func Fn9590(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a, f int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[117]))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19602444
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, f, 4741, 4742, 4609, 17063278, c, a+4, 19579989, 12, 19579680, 28, 40)
	b = m.M
	m.G0 = a + d
	return
}
func Fn9621(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, d, e, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < d {
			} else {
				e = d + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = e
				if e != 0 {
				} else {
					Fn2144(m, c)
					a = m.M
				}
			}
		}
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
	}
	return
}
func Fn9654(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, a, i, c, d, f, j, e, g, k int32
	h = m.G0
	a = h - 16
	m.G0 = a
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	c = 3
	d = i
	for {
		f = 15
		j = int32(*(*uint8)(unsafe.Add(b, uint32(d&f)+uint32(_consts[116]))))
		*(*uint8)(unsafe.Add(b, uint32(a+14+c+-2))) = uint8(j)
		e = c + -1
		g = int32(uint32(d)>>4) & f
		if g != 0 {
			c = e
			d = g
			continue
		}
		break
		break
	}
	k = Fn9165(m, l1, 1, 20106596, 2, a+14+e+-1, 3-e)
	b = m.M
	m.G0 = a + 16
	return k
}
func Fn9655(m *base.Module, l0 int32) {
	b := m.M
	var d, e, c, a, f int32
	d = 0
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19604624
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	Fn8607(m, l0, f, 4750, 4608, 4609, 17060136, 1, a+4, 19580067, 15, 19579680, 28, 56)
	b = m.M
	m.G0 = a + c
	return
}
func Fn9660(m *base.Module, l0 int32) {
	a := m.M
	var z, d, h, f, i, j, s, k, e, t, A, c, l, u, b, B int32
	var n, v, C, D, E, F, g, o, w, p, q, r, G, x, H, I int32
	var y int64
	z = m.G0
	d = z - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 8
	t = 56
	A = m.G0
	c = A - 16
	m.G0 = c
	l = 1
	u = 4
	y = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(y)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = u
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G != 1 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == 0 {
		goto i
	}
	Fn8571(m, x, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(y)
	if !(uint32(b) <= 2147483640) {
		p = 0
		q = l
		r = u
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = Fn12730(m, c+12, e, b)
	a = m.M
	if B != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	v = t * i
	if v == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, v)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	w = 0
m:
	p = b
	q = w
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	w = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	C = Fn12728(m, j, b)
	a = m.M
	g = C
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	D = Fn12730(m, c+8, e, b)
	a = m.M
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = E
	goto b
o:
	F = Fn12722(m, b)
	a = m.M
	g = F
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9665(m *base.Module, l0 int32) {
	b := m.M
	var c, f, d, a, e int32
	c = 0
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	e = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, 20217688, 4752, 4753, 4609, 16847653, c, a+4, 19580056, 11, c, a, 72)
	b = m.M
	m.G0 = a + d
	return
}
func Fn9668(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == -1 {
		goto b
	}
	if b != 0 {
		goto c
	}
	d = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
d:
	Fn8571(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
c:
	c = Fn12723(m, b)
	a = m.M
	if c == 0 {
		goto d
	}
	if b == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, e, b)
	d = c
	goto a
}
func Fn9677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, F, G, H, I, e, j, r, J, s, t, u, v, w, x, K int32
	var k, l, y, z, A, L, N, f, g, O, P, d, Q, B, h, C int32
	var D, n, o, b, R, S, T, p int32
	var c, q, E int64
	_, _, _ = J, Q, R
	i = *(*int32)(unsafe.Add(a, _consts[104]))
	if i <= -1 {
		goto d
	}
	F = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = i + 1
	G = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if G == F {
		goto e
	}
	H = 0
	I = m.G0
	e = I - 16
	m.G0 = e
	j = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if j == 1 {
		goto f
	}
	r = j
g:
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(r)
	if j != 1 {
		goto b
	}
	J = 0
	s = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	t = 1
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(s)
	if s == t {
		goto h
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[107]))
	if v == u {
		goto i
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[108]))
	K = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, _consts[109])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[107])) = w
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(w)
	k = u
j:
	l = *(*int32)(unsafe.Add(a, uint32(x+k)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if z != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	A = k + 4
	if v<<2 != A {
		k = A
		goto j
	}
	if K == 0 {
		goto b
	}
	Fn12725(m, x)
	a = m.M
b:
	m.G0 = e + 16
e:
	c = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+44)))
	if 1024 < uint64(c) {
		goto k
	}
	b = base.I32_wrap_i64(c)<<4 + 20252432
a:
	if b != 0 {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[104]))
		*(*int32)(unsafe.Add(a, _consts[104])) = S + -1
		return b
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G0
	p = T - 16
	m.G0 = p
	if i != -1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = H
	goto g
i:
	L = 0
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(L)
	goto b
h:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if 1073741823 < uint64(c) {
		goto m
	}
	N = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	if g == N {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = P + -1
	Fn2197(m, g)
	a = m.M
	h = g
o:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = base.I32_wrap_i64(c)
	C = 8
	*(*int32)(unsafe.Add(a, uint32(h+C))) = C
	b = h
	goto a
m:
	if uint64(c) < 1152921504606846976 {
		goto p
	}
	D = 3
q:
	n = Fn1646(m, D)
	a = m.M
	if n != 0 {
		goto r
	}
	b = 0
	goto a
n:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		Q = Fn4137(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	B = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = B + 1
s:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto o
r:
	q = c
	o = n + 12
t:
	*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_wrap_i64(q) & 1073741823
	E = int64(uint64(q) >> 30)
	if E != 0 {
		q = E
		o = o + 4
		goto t
	}
	b = n
	goto a
p:
	D = 2
	goto q
l:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9728(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19605848
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19605124
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, 20217688, 4763, 4764, 4609, 17059994, c, a+4, 19579665, 15, 19579680, 28, 80)
	b = m.M
	m.G0 = a + d
	return
}
func Fn9744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, j, b, f, k, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		i = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if e != 0 {
		goto c
	}
	return 0
a:
	return i
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	b = j
	f = e << 2
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if g != 0 {
		i = g
		goto a
	}
	h = f + -4
	if h != 0 {
		b = b + 4
		f = h
		goto d
	}
	return 0
}
func Fn9763(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, b, h, i, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == -1 {
		goto a
	}
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		Fn12726(m, f)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto b
	}
	Fn9786(m, l0+28)
	a = m.M
	return
a:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[104]))
	if !(h < i) {
		Fn8601(m, b)
		a = m.M
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn9764(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < 1 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn12726(m, c)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d < 1 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		Fn12726(m, e)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f < 1 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		Fn12726(m, g)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h < 1 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		Fn12726(m, i)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j < 1 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		Fn12726(m, k)
		a = m.M
	}
	Fn12726(m, l0)
	a = m.M
	return
}
func Fn9775(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d, g, h, i, j int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, _consts[104]))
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
	} else {
		Fn8601(m, b)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn12726(m, h)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Fn12726(m, j)
		a = m.M
	}
	return
}
func Fn9782(m *base.Module, l0 int32) {
	a := m.M
	var c, e, k, l, f, d, g, b, h, i, n, o, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e + -1
	if e != 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn12725(m, l)
	a = m.M
e:
	if c == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + -1
	if f != 1 {
		goto a
	}
	Fn12725(m, c)
	a = m.M
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == -1 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g + -1
	if g == 1 {
		Fn12726(m, d)
		a = m.M
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h + -1
	if h != 1 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if uint32(i) < 2 {
		goto b
	}
	switch i + -2 {
	default:
	case 1:
		goto g
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
b:
	if b == -1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + -1
	if j != 1 {
		goto d
	}
	Fn12725(m, b)
	a = m.M
d:
	goto c
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12725(m, o)
	a = m.M
	goto b
}
func Fn9790(m *base.Module, l0 int32) {
	a := m.M
	var d, e, r, s, f, g, b, h, i, j, t, u, k, l, c, n int32
	var v, o, w, x, p, q int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + -1
	if e != 1 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn9793(m, r, s)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g + -1
	if g != 1 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
		if h == 255 {
		} else {
			if h == 2 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(b)+56))
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				*(*int32)(unsafe.Add(a, uint32(i))) = j + -1
				if j != 1 {
				} else {
					t = *(*int32)(unsafe.Add(a, uint32(b)+56))
					u = *(*int32)(unsafe.Add(a, uint32(b+60)))
					Fn11505(m, t, u)
					a = m.M
				}
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)+88))
		l = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if l == 0 {
		} else {
			c = k
			n = l
			for {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				Fn12725(m, v)
				a = m.M
				o = n + -1
				if o != 0 {
					c = c + 4
					n = o
					continue
				}
				break
				break
			}
		}
		w = *(*int32)(unsafe.Add(a, uint32(b)+84))
		if w == 0 {
		} else {
			Fn12725(m, k)
			a = m.M
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+96))
		Fn12725(m, x)
		a = m.M
		if b == -1 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(b)+4))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + -1
			if p != 1 {
			} else {
				Fn12725(m, b)
				a = m.M
			}
		}
	}
	if l0 == -1 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q + -1
		if q != 1 {
		} else {
			Fn12726(m, l0)
			a = m.M
		}
	}
	return
}
func Fn9793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, h, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
	} else {
		m.T0[d].(func(*base.Module, int32))(m, l0+(b+-1)&-8+8)
		a = m.M
	}
	if l0 == -1 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + -1
		if e != 1 {
		} else {
			f = 4
			if uint32(f) < uint32(b) {
				c = b
			} else {
				c = f
			}
			h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			g = 0
			if (c+h+7)&(g-c) == g {
			} else {
				Fn12726(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn9801(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, g, h, c, i, k, l, j, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
	} else {
		f = e
		b = d
		for {
			g = *(*int32)(unsafe.Add(a, uint32(b)))
			h = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(g))) = h + -1
			if h != 1 {
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(b)))
				Fn9752(m, c+8)
				a = m.M
				if c == -1 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + -1
					if i != 1 {
					} else {
						Fn12725(m, c)
						a = m.M
					}
				}
			}
			k = *(*int32)(unsafe.Add(a, uint32(b+4)))
			if k < 1 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(b+8)))
				Fn12726(m, l)
				a = m.M
			}
			j = f + -1
			if j != 0 {
				f = j
				b = b + 16
				continue
			}
			break
			break
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
	} else {
		Fn12726(m, d)
		a = m.M
	}
	return
}
func Fn9966(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, b, h, i, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == -1 {
		goto a
	}
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn12726(m, f)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto b
	}
	Fn9786(m, l0+12)
	a = m.M
	return
a:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[104]))
	if !(h < i) {
		Fn8601(m, b)
		a = m.M
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn10021(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, d, h, i int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if f == 3 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504280
		Fn9434(m, 20504284, b+12)
		a = m.M
	}
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[127]))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	if d < g {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		i = *(*int32)(unsafe.Add(a, _consts[127]))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
		m.G0 = b + 16
		return
	}
}
func Fn10029(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, d, h, i int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if f == 3 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504384
		Fn9434(m, 20504388, b+12)
		a = m.M
	}
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[129]))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	if d < g {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		i = *(*int32)(unsafe.Add(a, _consts[129]))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
		m.G0 = b + 16
		return
	}
}
func Fn10031(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, d, h, i int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if f == 3 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504176
		Fn9434(m, 20504180, b+12)
		a = m.M
	}
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[131]))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	if d < g {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		i = *(*int32)(unsafe.Add(a, _consts[131]))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
		m.G0 = b + 16
		return
	}
}
func Fn10040(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, d, h, i int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if f == 3 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504376
		Fn9434(m, 20504380, b+12)
		a = m.M
	}
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[133]))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	if d < g {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		i = *(*int32)(unsafe.Add(a, _consts[133]))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
		m.G0 = b + 16
		return
	}
}
func Fn10067(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 76
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10076(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 8
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10090(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 72
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != -1 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = Fn8815(m, l1, j, k)
		a = m.M
		c = l
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+4)
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = Fn8682(m, g, h, 17006832, b+8)
		a = m.M
		c = i
	}
	m.G0 = b + 16
	return c
}
func Fn10124(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 80
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10165(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var Q, f, q, i, r, o, s, t, g, u, R, v, w, S, c, x int32
	var y, d, z, A, h, T, e, b, B, C int32
	var p, D, E, F, U, G, H, I, J, K int64
	var j, k, l, L, n, N, O, P float64
	Q = m.G0
	f = Q - 48
	m.G0 = f
	if base.F64_ne(l2, l2) != 0 {
		goto e
	}
	p = base.I64_trunc_sat_f64_s(base.F64_floor(l2))
	j = base.F64_mul(base.F64_abs(base.F64_sub(l2, base.F64_trunc(l2))), float64(1e+06))
	D = base.I64_reinterpret_f64(j)
	q = base.I32_wrap_i64(int64(uint64(D)>>52)) & 2047
	if 1074 < uint32(q) {
		O = j
		goto b
	}
	if 1021 < uint32(q) {
		goto f
	}
	P = base.F64_mul(j, float64(0))
g:
	i = base.I32_trunc_sat_f64_u(P)
	if p < 0 {
		goto h
	}
	E = 4294967295
	if uint64(p) < uint64(E) {
		goto i
	}
	F = E
j:
	r = base.I32_wrap_i64(F)
	if uint32(i) < 1000000 {
		t = i
		g = r
		goto k
	}
	o = base.I32_div_u_s(i, int32(1000000))
	s = o + r
	if uint32(s) < uint32(o) {
		goto c
	}
	t = i - o*1000000
	g = s
k:
	if 86399 < uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	u = 60
	R = base.I32_rem_u_s(g, u)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(R)
	v = 3600
	w = base.I32_div_u_s(g, v)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(w)
	S = base.I32_div_u_s((g-w*v)&65535, u)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(S)
a:
	m.G0 = f + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19579394
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 24
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -2147483577
	h = f + 8
	T = m.G0
	e = T - 48
	m.G0 = e
	b = Fn12722(m, 72)
	a = m.M
	if b == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < B {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	C = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	G = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = e + 48
	goto a
b:
	P = O
	goto g
f:
	k = base.F64_abs(j)
	l = base.F64_sub(base.F64_add(base.F64_add(k, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), k)
	if base.F64_gt(l, float64(0.5)) == 0 {
		goto n
	}
	n = base.F64_add(base.F64_add(k, l), float64(-1))
d:
	if D < 0 {
		goto o
	}
	N = n
p:
	O = N
	goto b
n:
	L = base.F64_add(k, l)
	if base.F64_le(l, float64(-0.5)) == 0 {
		n = L
		goto d
	}
	n = base.F64_add(L, float64(1))
	goto d
o:
	N = base.F64_neg(n)
	goto p
q:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = Fn12722(m, 72)
	a = m.M
	if d == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
s:
	A = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 43
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19610477
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
h:
	c = Fn12722(m, 72)
	a = m.M
	if c == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
t:
	y = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 34
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19579360
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
i:
	F = p
	goto j
l:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10178(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != -1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < 0 {
		goto c
	}
	d = 2
d:
	switch d {
	case 0, 1:
		goto a
	case 2:
		goto e
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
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
e:
	if c == 0 {
		goto a
	}
	Fn12726(m, b)
	a = m.M
	return
c:
	d = c ^ -2147483648
	goto d
}
func Fn10192(m *base.Module, l0 int32) {
	a := m.M
	var k, c, f, b, h, l, i, e, d, n, o, g, p, j, q, r int32
	k = m.G0
	c = k - 16
	m.G0 = c
	f = 4
	b = c + f
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = h << 1
	if uint32(f) < uint32(i) {
		goto b
	}
	e = f
c:
	if 1073741823 < uint32(e) {
		goto d
	}
	d = e << 2
	if uint32(d) < 2147483645 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
a:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p != 1 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto g
	}
	Fn8571(m, j, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = i
	goto c
e:
	if h == 0 {
		goto h
	}
	n = Fn12728(m, l, d)
	a = m.M
	g = n
i:
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto a
h:
	o = Fn12722(m, d)
	a = m.M
	g = o
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	m.G0 = c + 16
	return
g:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10260(m *base.Module, l0 int32) {
	a := m.M
	var z, d, h, f, i, j, t, k, e, l, A, c, n, u, b, B int32
	var o, v, C, D, E, F, g, p, w, q, r, s, G, x, H, I int32
	var y int64
	z = m.G0
	d = z - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = i << 1
	if uint32(h) < uint32(t) {
		goto e
	}
	k = h
f:
	e = 8
	l = 16
	A = m.G0
	c = A - l
	m.G0 = c
	n = 1
	u = 4
	y = base.I64_extend_i32_u(l) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(y)>>32)) == 0 {
		goto g
	}
	q = 0
	r = n
	s = u
c:
	*(*int32)(unsafe.Add(a, uint32(f+s))) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	m.G0 = c + 16
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G != 1 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == 0 {
		goto i
	}
	Fn8571(m, x, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = t
	goto f
g:
	b = base.I32_wrap_i64(y)
	if !(uint32(b) <= 2147483640) {
		q = 0
		r = n
		s = u
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = Fn12730(m, c+12, e, b)
	a = m.M
	if B != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto a
	}
	v = l * i
	if v == 0 {
		goto l
	}
	base.MemoryCopy(m, o, j, v)
l:
	Fn12725(m, j)
	a = m.M
	p = o
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	w = 0
m:
	q = b
	r = w
	s = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	w = n
	goto m
b:
	if g != 0 {
		p = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	p = e
	goto d
k:
	C = Fn12728(m, j, b)
	a = m.M
	g = C
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	D = Fn12730(m, c+8, e, b)
	a = m.M
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = E
	goto b
o:
	F = Fn12722(m, b)
	a = m.M
	g = F
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10338(m *base.Module, l0 int32) {
	a := m.M
	var z, d, h, f, i, j, s, k, e, t, A, c, l, u, b, B int32
	var n, v, C, D, E, F, g, o, w, p, q, r, G, x, H, I int32
	var y int64
	z = m.G0
	d = z - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 8
	t = 72
	A = m.G0
	c = A - 16
	m.G0 = c
	l = 1
	u = 4
	y = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(y)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = u
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G != 1 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == 0 {
		goto i
	}
	Fn8571(m, x, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(y)
	if !(uint32(b) <= 2147483640) {
		p = 0
		q = l
		r = u
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = Fn12730(m, c+12, e, b)
	a = m.M
	if B != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	v = t * i
	if v == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, v)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	w = 0
m:
	p = b
	q = w
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	w = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	C = Fn12728(m, j, b)
	a = m.M
	g = C
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	D = Fn12730(m, c+8, e, b)
	a = m.M
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = E
	goto b
o:
	F = Fn12722(m, b)
	a = m.M
	g = F
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10467(m *base.Module, l0 int32) {
	a := m.M
	var p, g, b, d, h, i, q, c, j, r, k, l, e, f, s, t int32
	var u, v, w, n, o, x, y int32
	var z, A int64
	_ = x
	p = m.G0
	g = 16
	b = p - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967296
	d = b + 4
	h = 10
	i = 1
	q = m.G0
	c = q - g
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = 8
	l = j << 1
	if uint32(h) < uint32(l) {
		e = l
	} else {
		e = h
	}
	if uint32(e) < uint32(k) {
		f = k
	} else {
		f = e
	}
	Fn8635(m, c+4, j, r, f, i, i)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		v = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(d))) = f
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
		m.G0 = c + 16
		z = *(*int64)(unsafe.Add(a, uint32(b)+4))
		*(*int64)(unsafe.Add(a, uint32(l0))) = z
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		o = w + n
		x = 0
		A = *(*int64)(unsafe.Add(a, _consts[134]))
		*(*int64)(unsafe.Add(a, uint32(o))) = A
		y = int32(*(*uint16)(unsafe.Add(a, _consts[135])))
		*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(y)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n + 10
		m.G0 = b + 16
		return
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10612(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19604416
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, 20217688, 4901, 4902, 4609, 17063712, c, a+4, 19579904, 17, 19579680, 28, 248)
	b = m.M
	m.G0 = a + d
	return
}
func Fn10624(m *base.Module, l0 int32) {
	a := m.M
	var h, c, d, e, i, b int32
	var f, g, j, k int64
	h = m.G0
	c = h - 32
	m.G0 = c
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	d = m.Wasi_snapshot_preview1.Random_get(m, c+8, int32(16))
	a = m.M
	if d == 0 {
		j = *(*int64)(unsafe.Add(a, uint32(c)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		k = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = c + 32
		return
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(d)
	e = 30
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 20104576
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20104560
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + e
	g = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(g)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(g)%64) | base.I64_extend_i32_u(b)
	Fn8594(m, 16780435, b+16, 20104608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10627(m *base.Module, l0 int32) {
	a := m.M
	var x, e, h, f, i, j, s, k, c, y, d, l, b, z, n, t int32
	var A, B, C, D, g, o, u, p, q, r, E, v, F, G int32
	var w int64
	x = m.G0
	e = x - 16
	m.G0 = e
	h = 4
	f = e + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	c = 4
	y = m.G0
	d = y - 16
	m.G0 = d
	l = 1
	w = base.I64_extend_i32_u(c) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(w)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = c
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = d + 16
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E != 1 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == 0 {
		goto i
	}
	Fn8571(m, v, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(w)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = c
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(c) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	z = Fn12730(m, d+12, 4, b)
	a = m.M
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == 0 {
		goto a
	}
	t = c * i
	if t == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, t)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	u = 0
m:
	p = b
	q = u
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	u = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = c
	goto d
k:
	A = Fn12728(m, j, b)
	a = m.M
	g = A
	goto b
n:
	if uint32(c) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	B = Fn12730(m, d+8, 4, b)
	a = m.M
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = C
	goto b
o:
	D = Fn12722(m, b)
	a = m.M
	g = D
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	m.G0 = e + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10634(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19605888
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, 20217688, 4905, 4906, 4609, 17063712, c, a+4, 19579860, 17, 19579680, 28, 216)
	b = m.M
	m.G0 = a + d
	return
}
func Fn10639(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a, f int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[117]))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19605164
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, f, 4741, 4742, 4609, 17063252, c, a+4, 19580019, 18, 19579680, 28, 40)
	b = m.M
	m.G0 = a + d
	return
}
func Fn10642(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19602288
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19602256
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, 20217688, 4908, 4909, 4609, 17063712, c, a+4, 19579846, 14, 19579680, 28, 32)
	b = m.M
	m.G0 = a + d
	return
}
func Fn10750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, b, h, i, d, e int32
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == -1 {
		goto a
	}
	switch c {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
a:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[104]))
	if h < i {
		goto d
	}
	Fn8601(m, b)
	a = m.M
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn12726(m, g)
	a = m.M
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn10753(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, b, h, i, d, e int32
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == -1 {
		goto a
	}
	switch c {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
a:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[104]))
	if h < i {
		goto d
	}
	Fn8601(m, b)
	a = m.M
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn12726(m, g)
	a = m.M
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn10761(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, g, d, h, e, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 4294967293 < uint32(b) {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			Fn12726(m, f+(c^-1)<<2&-8)
			a = m.M
		}
		if b == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
			Fn12726(m, g)
			a = m.M
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if h == 0 {
		} else {
			Fn12726(m, d)
			a = m.M
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if i == 0 {
		} else {
			Fn12726(m, e)
			a = m.M
		}
	}
	return
}
func Fn10763(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 20
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, f, h, r, s, t, d, e, u, v, i, b, j, k, l, n int32
	var g, o, w, p, x, c int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h + 1
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if e == t {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = v + -1
	Fn2197(m, e)
	a = m.M
	b = e
d:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	base.MemoryFill(m, b+16, int32(0), int32(12))
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(j+3836)))
	l = k + 4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	o = b + -4
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n | w&3
	p = j + 3824
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	c = b
e:
	if c != 0 {
		goto f
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
a:
	c = 0
	goto e
c:
	i = Fn4222(m, 20216096, 3)
	a = m.M
	if i != 0 {
		b = i
		goto d
	}
	goto a
	goto a
}
func Fn10830(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19601948
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, 20217688, 4913, 4914, 4609, 17063712, c, a+4, 19579877, 27, 19579680, 28, 232)
	b = m.M
	m.G0 = a + d
	return
}
func Fn10867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		Fn11121(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
		}
		d = -1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2147483711
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		return
	}
}
func Fn10943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, g, h, i, f, j, k, l, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(b) < uint32(e) {
		goto c
	}
	if b == e {
		goto a
	}
d:
	Fn11158(m, d, e, 0, b, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if -1 < b {
		goto e
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, i, 16907809)
	a = m.M
	c = h
b:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	return
c:
	g = int32(*(*int8)(unsafe.Add(a, uint32(d+b))))
	if g <= -65 {
		goto d
	}
	goto a
f:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if d != 0 {
		f = 0
		j = Fn3050(m, d, b, 1, f, f)
		a = m.M
		c = j
		goto b
	}
	if b == 0 {
		c = 20275416
		goto b
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, l, 16907861)
	a = m.M
	c = k
	goto b
}
func Fn10995(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 40
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11028(m *base.Module, l0 int32) {
	a := m.M
	var u, b, h, f, o, v, p, i, d, w, e, j, c, x, y, z int32
	var A, g, q, r, k, l, n, B, s, C, D int32
	var t int64
	u = m.G0
	b = u - 16
	m.G0 = b
	h = 4
	f = b + h
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = o << 1
	if uint32(h) < uint32(p) {
		goto d
	}
	i = h
e:
	d = 4
	w = m.G0
	e = w - 16
	m.G0 = e
	j = 1
	t = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(i)
	if base.I32_wrap_i64(int64(uint64(t)>>32)) == 0 {
		goto f
	}
	k = 0
	l = j
	n = d
a:
	*(*int32)(unsafe.Add(a, uint32(f+n))) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	m.G0 = e + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != 1 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		goto h
	}
	Fn8571(m, s, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = p
	goto e
f:
	c = base.I32_wrap_i64(t)
	if !(uint32(c) <= 2147483644) {
		k = 0
		l = j
		n = d
		goto a
	}
	if o == 0 {
		goto i
	}
	x = Fn12728(m, v, c)
	a = m.M
	g = x
b:
	if g != 0 {
		q = g
		goto c
	}
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	r = j
k:
	k = c
	l = r
	n = 8
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	r = 0
	goto k
i:
	if c == 0 {
		q = d
		goto c
	}
	if uint32(d) <= uint32(c) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	y = Fn12730(m, e+12, 4, c)
	a = m.M
	if y != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = z
	goto b
l:
	A = Fn12722(m, c)
	a = m.M
	g = A
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	m.G0 = b + 16
	return
h:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11029(m *base.Module, l0 int32) {
	a := m.M
	var u, b, h, f, o, v, p, i, d, w, e, j, c, x, y, z int32
	var A, g, q, r, k, l, n, B, s, C, D int32
	var t int64
	u = m.G0
	b = u - 16
	m.G0 = b
	h = 4
	f = b + h
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = o << 1
	if uint32(h) < uint32(p) {
		goto d
	}
	i = h
e:
	d = 4
	w = m.G0
	e = w - 16
	m.G0 = e
	j = 1
	t = base.I64_extend_i32_u(int32(12)) * base.I64_extend_i32_u(i)
	if base.I32_wrap_i64(int64(uint64(t)>>32)) == 0 {
		goto f
	}
	k = 0
	l = j
	n = d
a:
	*(*int32)(unsafe.Add(a, uint32(f+n))) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	m.G0 = e + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != 1 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		goto h
	}
	Fn8571(m, s, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = p
	goto e
f:
	c = base.I32_wrap_i64(t)
	if !(uint32(c) <= 2147483644) {
		k = 0
		l = j
		n = d
		goto a
	}
	if o == 0 {
		goto i
	}
	x = Fn12728(m, v, c)
	a = m.M
	g = x
b:
	if g != 0 {
		q = g
		goto c
	}
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	r = j
k:
	k = c
	l = r
	n = 8
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	r = 0
	goto k
i:
	if c == 0 {
		q = d
		goto c
	}
	if uint32(d) <= uint32(c) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	y = Fn12730(m, e+12, 4, c)
	a = m.M
	if y != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = z
	goto b
l:
	A = Fn12722(m, c)
	a = m.M
	g = A
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	m.G0 = b + 16
	return
h:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11041(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, h, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
	} else {
		m.T0[d].(func(*base.Module, int32))(m, l0+(b+-1)&-8+8)
		a = m.M
	}
	if l0 == -1 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + -1
		if e != 1 {
		} else {
			f = 4
			if uint32(f) < uint32(b) {
				c = b
			} else {
				c = f
			}
			h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			g = 0
			if (c+h+7)&(g-c) == g {
			} else {
				Fn12726(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn11044(m *base.Module, l0 int32) {
	a := m.M
	var u, b, h, f, o, v, p, i, d, w, e, j, c, x, y, z int32
	var A, g, q, r, k, l, n, B, s, C, D int32
	var t int64
	u = m.G0
	b = u - 16
	m.G0 = b
	h = 4
	f = b + h
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = o << 1
	if uint32(h) < uint32(p) {
		goto d
	}
	i = h
e:
	d = 4
	w = m.G0
	e = w - 16
	m.G0 = e
	j = 1
	t = base.I64_extend_i32_u(int32(8)) * base.I64_extend_i32_u(i)
	if base.I32_wrap_i64(int64(uint64(t)>>32)) == 0 {
		goto f
	}
	k = 0
	l = j
	n = d
a:
	*(*int32)(unsafe.Add(a, uint32(f+n))) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	m.G0 = e + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != 1 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		goto h
	}
	Fn8571(m, s, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = p
	goto e
f:
	c = base.I32_wrap_i64(t)
	if !(uint32(c) <= 2147483644) {
		k = 0
		l = j
		n = d
		goto a
	}
	if o == 0 {
		goto i
	}
	x = Fn12728(m, v, c)
	a = m.M
	g = x
b:
	if g != 0 {
		q = g
		goto c
	}
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	r = j
k:
	k = c
	l = r
	n = 8
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	r = 0
	goto k
i:
	if c == 0 {
		q = d
		goto c
	}
	if uint32(d) <= uint32(c) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	y = Fn12730(m, e+12, 4, c)
	a = m.M
	if y != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = z
	goto b
l:
	A = Fn12722(m, c)
	a = m.M
	g = A
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	m.G0 = b + 16
	return
h:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11102(m *base.Module, l0 int32) {
	a := m.M
	var u, b, h, f, n, v, o, i, d, w, e, p, c, x, y, z int32
	var A, g, q, r, j, k, l, B, s, C, D int32
	var t int64
	u = m.G0
	b = u - 16
	m.G0 = b
	h = 4
	f = b + h
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = n << 1
	if uint32(h) < uint32(o) {
		goto d
	}
	i = h
e:
	d = 1
	w = m.G0
	e = w - 16
	m.G0 = e
	p = 4
	t = base.I64_extend_i32_u(int32(9)) * base.I64_extend_i32_u(i)
	if base.I32_wrap_i64(int64(uint64(t)>>32)) == 0 {
		goto f
	}
	j = 0
	k = d
	l = p
a:
	*(*int32)(unsafe.Add(a, uint32(f+l))) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	m.G0 = e + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != 1 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		goto h
	}
	Fn8571(m, s, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = o
	goto e
f:
	c = base.I32_wrap_i64(t)
	if !(uint32(c) <= 2147483647) {
		j = 0
		k = d
		l = p
		goto a
	}
	if n == 0 {
		goto i
	}
	x = Fn12728(m, v, c)
	a = m.M
	g = x
b:
	if g != 0 {
		q = g
		goto c
	}
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	r = d
k:
	j = c
	k = r
	l = 8
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	r = 0
	goto k
i:
	if c == 0 {
		q = d
		goto c
	}
	if uint32(d) <= uint32(c) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	y = Fn12730(m, e+12, 4, c)
	a = m.M
	if y != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = z
	goto b
l:
	A = Fn12722(m, c)
	a = m.M
	g = A
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	m.G0 = b + 16
	return
h:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11103(m *base.Module, l0 int32) {
	a := m.M
	var u, b, h, f, o, v, p, i, d, w, e, j, c, x, y, z int32
	var A, g, q, r, k, l, n, B, s, C, D int32
	var t int64
	u = m.G0
	b = u - 16
	m.G0 = b
	h = 4
	f = b + h
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = o << 1
	if uint32(h) < uint32(p) {
		goto d
	}
	i = h
e:
	d = 4
	w = m.G0
	e = w - 16
	m.G0 = e
	j = 1
	t = base.I64_extend_i32_u(int32(20)) * base.I64_extend_i32_u(i)
	if base.I32_wrap_i64(int64(uint64(t)>>32)) == 0 {
		goto f
	}
	k = 0
	l = j
	n = d
a:
	*(*int32)(unsafe.Add(a, uint32(f+n))) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	m.G0 = e + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != 1 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		goto h
	}
	Fn8571(m, s, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = p
	goto e
f:
	c = base.I32_wrap_i64(t)
	if !(uint32(c) <= 2147483644) {
		k = 0
		l = j
		n = d
		goto a
	}
	if o == 0 {
		goto i
	}
	x = Fn12728(m, v, c)
	a = m.M
	g = x
b:
	if g != 0 {
		q = g
		goto c
	}
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	r = j
k:
	k = c
	l = r
	n = 8
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	r = 0
	goto k
i:
	if c == 0 {
		q = d
		goto c
	}
	if uint32(d) <= uint32(c) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	y = Fn12730(m, e+12, 4, c)
	a = m.M
	if y != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = z
	goto b
l:
	A = Fn12722(m, c)
	a = m.M
	g = A
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	m.G0 = b + 16
	return
h:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, b, c, d, e, f, g int32
	if -1 < l3 {
		if l1 == 0 {
			i = Fn12723(m, l3)
			a = m.M
			b = i
		} else {
			h = Fn12728(m, l2, l3)
			a = m.M
			b = h
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			d = 0
		} else {
			c = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
			d = c
		}
		e = d
		f = 8
		g = l3
	} else {
		e = 1
		f = 4
		g = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+f))) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return
}
func Fn11131(m *base.Module, l0 int32) {
	a := m.M
	var p, b, d, f, q, g, h, c, r, s, e, i, j, k, l, n int32
	var t, o, u, v int32
	p = m.G0
	b = p - 16
	m.G0 = b
	d = b + 4
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = f << 1
	h = 8
	if uint32(h) < uint32(g) {
		c = g
	} else {
		c = h
	}
	if -1 < c {
		if f == 0 {
			s = Fn12722(m, c)
			a = m.M
			e = s
		} else {
			r = Fn12728(m, q, c)
			a = m.M
			e = r
		}
		if e != 0 {
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
			j = 0
		} else {
			i = 1
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
			j = i
		}
		k = j
		l = 8
		n = c
	} else {
		k = 1
		l = 4
		n = 0
	}
	*(*int32)(unsafe.Add(a, uint32(d+l))) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t != 1 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
		m.G0 = b + 16
		return
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		Fn8632(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn8571(m, o, u)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn11136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, o, d, p, c, f, j, k, q, l, g, n, h, r, s, t int32
	var u, v, e, w, i, x int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(o-d) {
		goto d
	}
	p = m.G0
	c = p - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	j = 0
	Fn8633(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = Fn8682(m, l0, 19624072, l1, l2)
	a = m.M
	return x
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = v
	goto b
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = k << 1
	if uint32(f) < uint32(l) {
		goto g
	}
	g = f
h:
	n = 8
	if uint32(n) < uint32(g) {
		goto i
	}
	h = n
j:
	Fn11123(m, c+4, k, q, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r != 1 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = l
	goto h
i:
	h = g
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = c + 16
	goto f
}
func Fn11137(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	a = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(a) < uint32(c) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(e) < uint32(a) {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = c
	f = e - a
	if a != c {
		goto c
	}
	if e == a {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = f + c
a:
	return
c:
	if e == a {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	base.MemoryCopy(m, g+c, g+a, f)
	goto b
}
func Fn11138(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, d int32
	var h int64
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != -1 {
		f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
		h = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		return
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != 0 {
		goto b
	}
	d = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
c:
	Fn8571(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = Fn12723(m, b)
	a = m.M
	if c == 0 {
		goto c
	}
	if b == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, g, b)
	d = c
	goto a
}
func Fn11161(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, e, f, a int32
	b = 0
	c = int32(uint32(l0) >> 8)
	switch c + -22 {
	case 0:
		a = base.B2i32(l0 == 5760)
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		a = b
	case 10:
		f = int32(*(*uint8)(unsafe.Add(d, uint32(l0&255)+uint32(_consts[136]))))
		a = int32(uint32(f&2) >> 1)
	case 26:
		a = base.B2i32(l0 == 12288)
	default:
		if c != 0 {
			a = b
		} else {
			e = int32(*(*uint8)(unsafe.Add(d, uint32(l0&255)+uint32(_consts[136]))))
			a = e
		}
	}
	return a & 1
}
func Fn11187(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a, h, c, d, i, e, f, j int32
	g = m.G0
	a = g - 16
	m.G0 = a
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	c = 5
	d = h
	for {
		i = int32(*(*uint8)(unsafe.Add(b, uint32(d&15)+uint32(_consts[116]))))
		*(*uint8)(unsafe.Add(b, uint32(a+12+c+-2))) = uint8(i)
		e = c + -1
		f = int32(uint32(d)>>4) & 4095
		if f != 0 {
			c = e
			d = f
			continue
		}
		break
		break
	}
	j = Fn9165(m, l1, 1, 20106596, 2, a+12+e+-1, 5-e)
	b = m.M
	m.G0 = a + 16
	return j
}
func Fn11194(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a, h, c, d, i, e, f, j int32
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 9
	d = h
	for {
		i = int32(*(*uint8)(unsafe.Add(b, uint32(d&15)+uint32(_consts[137]))))
		*(*uint8)(unsafe.Add(b, uint32(a+8+c+-2))) = uint8(i)
		e = c + -1
		f = int32(uint32(d) >> 4)
		if f != 0 {
			c = e
			d = f
			continue
		}
		break
		break
	}
	j = Fn9165(m, l1, 1, 20106596, 2, a+8+e+-1, 9-e)
	b = m.M
	m.G0 = a + 16
	return j
}
func Fn11233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, i, j, b, d, e, f, g, h int32
	c = 0
	if c <= l3 {
		if l1 == 0 {
			j = Fn12723(m, l3)
			a = m.M
			b = j
		} else {
			i = Fn12728(m, l2, l3)
			a = m.M
			b = i
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			e = 0
		} else {
			d = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
			e = d
		}
		f = e
		g = 8
		h = l3
	} else {
		f = 1
		g = 4
		h = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return
}
func Fn11265(m *base.Module, l0 int32) {
	a := m.M
	var r, b, f, c, l, s, n, d, g, o, e, t, u, h, p, i int32
	var j, k, v, q, w, x int32
	r = m.G0
	b = r - 16
	m.G0 = b
	f = 4
	c = b + f
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = l << 1
	if uint32(f) < uint32(n) {
		d = n
	} else {
		d = f
	}
	g = 1
	o = 4
	if uint32(d) <= 1073741823 {
		e = d << 2
		if uint32(e) <= 2147483644 {
			if l == 0 {
				u = Fn12722(m, e)
				a = m.M
				h = u
			} else {
				t = Fn12728(m, s, e)
				a = m.M
				h = t
			}
			if h != 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				p = 0
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
				p = g
			}
			i = e
			j = p
			k = 8
		} else {
			i = 0
			j = g
			k = o
		}
	} else {
		i = 0
		j = g
		k = o
	}
	*(*int32)(unsafe.Add(a, uint32(c+k))) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != 1 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
		m.G0 = b + 16
		return
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		Fn8632(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn8571(m, q, w)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn11338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i, y int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(p-d) {
		goto d
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	k = 0
	Fn8633(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = Fn8682(m, l0, 19761120, l1, l2)
	a = m.M
	return y
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(n) {
		goto i
	}
	h = g
j:
	Fn11339(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = o
	goto h
i:
	h = n
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = c + 16
	goto f
}
func Fn11342(m *base.Module, l0 int32) {
	b := m.M
	var c, e, d, a int32
	c = 0
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19760720
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 19619716
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn8607(m, l0, 20217688, 4944, 4945, 4609, 17018890, c, a+4, 19759516, 13, 19759529, 5, 24)
	b = m.M
	m.G0 = a + d
	return
}
func Fn11353(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, c, d int32
	e = 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == e {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		return
	}
	if b == 0 {
		d = e
		goto a
	}
	c = Fn12723(m, b)
	a = m.M
	if c == 0 {
		goto b
	}
	if b == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, f, b)
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
b:
	Fn8571(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11355(m *base.Module, l0 int32) {
	a := m.M
	var z, d, h, f, i, j, s, k, e, t, A, c, l, u, b, B int32
	var n, v, C, D, E, F, g, o, w, p, q, r, G, x, H, I int32
	var y int64
	z = m.G0
	d = z - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 8
	t = 32
	A = m.G0
	c = A - 16
	m.G0 = c
	l = 1
	u = 4
	y = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(y)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = u
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G != 1 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == 0 {
		goto i
	}
	Fn8571(m, x, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(y)
	if !(uint32(b) <= 2147483640) {
		p = 0
		q = l
		r = u
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = Fn12730(m, c+12, e, b)
	a = m.M
	if B != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	v = t * i
	if v == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, v)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	w = 0
m:
	p = b
	q = w
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	w = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	C = Fn12728(m, j, b)
	a = m.M
	g = C
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	D = Fn12730(m, c+8, e, b)
	a = m.M
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = E
	goto b
o:
	F = Fn12722(m, b)
	a = m.M
	g = F
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11356(m *base.Module, l0 int32) {
	a := m.M
	var z, d, h, f, i, j, t, k, e, l, A, c, n, u, b, B int32
	var o, v, C, D, E, F, g, p, w, q, r, s, G, x, H, I int32
	var y int64
	z = m.G0
	d = z - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = i << 1
	if uint32(h) < uint32(t) {
		goto e
	}
	k = h
f:
	e = 8
	l = 16
	A = m.G0
	c = A - l
	m.G0 = c
	n = 1
	u = 4
	y = base.I64_extend_i32_u(l) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(y)>>32)) == 0 {
		goto g
	}
	q = 0
	r = n
	s = u
c:
	*(*int32)(unsafe.Add(a, uint32(f+s))) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	m.G0 = c + 16
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G != 1 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == 0 {
		goto i
	}
	Fn8571(m, x, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = t
	goto f
g:
	b = base.I32_wrap_i64(y)
	if !(uint32(b) <= 2147483640) {
		q = 0
		r = n
		s = u
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = Fn12730(m, c+12, e, b)
	a = m.M
	if B != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto a
	}
	v = l * i
	if v == 0 {
		goto l
	}
	base.MemoryCopy(m, o, j, v)
l:
	Fn12725(m, j)
	a = m.M
	p = o
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	w = 0
m:
	q = b
	r = w
	s = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	w = n
	goto m
b:
	if g != 0 {
		p = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	p = e
	goto d
k:
	C = Fn12728(m, j, b)
	a = m.M
	g = C
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	D = Fn12730(m, c+8, e, b)
	a = m.M
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = E
	goto b
o:
	F = Fn12722(m, b)
	a = m.M
	g = F
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11411(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, d, h, i, b, j, k, c, l int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch e {
	default:
	case 1:
		goto a
	case 2:
		goto b
	case 3:
		goto c
	}
	f = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(d)
	if g == d {
		goto d
	}
	h = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
c:
	return
b:
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763090
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19763536
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8672(m, 19631636, 43, 19763448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19763048
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19763536
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11145(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i, y int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(p-d) {
		goto d
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	k = 0
	Fn8633(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = Fn8682(m, l0, 19766200, l1, l2)
	a = m.M
	return y
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(n) {
		goto i
	}
	h = g
j:
	Fn11412(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = o
	goto h
i:
	h = n
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = c + 16
	goto f
}
func Fn11442(m *base.Module, l0 int32) {
	a := m.M
	var y, e, h, f, i, j, s, k, c, z, d, l, t, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	e = y - 16
	m.G0 = e
	h = 4
	f = e + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	c = 8
	z = m.G0
	d = z - 16
	m.G0 = d
	l = 1
	t = 4
	x = base.I64_extend_i32_u(c) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = t
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = d + 16
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483640) {
		p = 0
		q = l
		r = t
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(c) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	A = Fn12730(m, d+12, c, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == 0 {
		goto a
	}
	u = c * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = c
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(c) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	C = Fn12730(m, d+8, c, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = e + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11443(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 12
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11448(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, h, d, e, i, j, g, k, l, n, b int32
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if -1 < e {
		if d == 0 {
			if e != 0 {
				l = 0
				n = *(*int32)(unsafe.Add(a, _consts[6]))
				Fn4116(m, n, 16907861)
				a = m.M
				b = l
			} else {
				b = 20275416
			}
		} else {
			g = 0
			k = Fn3050(m, d, e, 1, g, g)
			a = m.M
			b = k
		}
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, j, 16907809)
		a = m.M
		b = i
	}
	if b == 0 {
		Fn8544(m, 19763332)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if h == 0 {
		} else {
			Fn12726(m, d)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
}
func Fn11450(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, h, d, e, i, j, g, k, l, n, b int32
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if -1 < e {
		if d == 0 {
			if e != 0 {
				l = 0
				n = *(*int32)(unsafe.Add(a, _consts[6]))
				Fn4116(m, n, 16907861)
				a = m.M
				b = l
			} else {
				b = 20275416
			}
		} else {
			g = 0
			k = Fn3050(m, d, e, 1, g, g)
			a = m.M
			b = k
		}
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, j, 16907809)
		a = m.M
		b = i
	}
	if b == 0 {
		Fn8544(m, 19763332)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if h == 0 {
		} else {
			Fn12726(m, d)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
}
func Fn11453(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 20
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11454(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, t, k, e, l, z, c, n, b, A, o int32
	var u, B, C, D, E, g, p, v, q, r, s, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = i << 1
	if uint32(h) < uint32(t) {
		goto e
	}
	k = h
f:
	e = 4
	l = 16
	z = m.G0
	c = z - l
	m.G0 = c
	n = 1
	x = base.I64_extend_i32_u(l) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	q = 0
	r = n
	s = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+s))) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = t
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		q = 0
		r = n
		s = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto a
	}
	u = l * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, o, j, u)
l:
	Fn12725(m, j)
	a = m.M
	p = o
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	v = 0
m:
	q = b
	r = v
	s = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = n
	goto m
b:
	if g != 0 {
		p = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	p = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11455(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 8
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11456(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, w, c, x, j, y, z, A, k, l, B, C, e, D, f, n int32
	var d, o, p, E, F, G, H, I, J, K, L, N, g, h, q, O int32
	var r, s, P, t, b, Q int32
	var i, u, R, S, T, U int64
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if v == 3 {
		goto e
	}
	w = m.G0
	c = w - 16
	m.G0 = c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	if x != j {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = y
	A = Fn4272(m)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(k)
	if k == l {
		goto f
	}
	Fn4273(m, A)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = z
	C = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if C == B {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	e = *(*int32)(unsafe.Add(a, _consts[115]))
	if 2 < uint32(e) {
		goto h
	}
	D = Fn11390(m, e)
	a = m.M
	d = D
i:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + -1
	u = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if o != 1 {
		goto j
	}
	Fn11391(m, d)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	if i == u {
		goto k
	}
g:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(p)
	E = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = p
	F = Fn4272(m)
	a = m.M
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if G == 3 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	Fn11404(m, l1+28, c+8)
	a = m.M
l:
	Fn4273(m, F)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = E
	I = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if I == H {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if J != 1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if K != 0 {
		goto b
	}
	m.G0 = c + 16
	g = l1 + 24
n:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		r = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	r = O
o:
	s = 0
	P = m.G0
	t = 48
	b = P - t
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(s)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(Q)
	Fn11411(m, b+36, b+47)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + t
	return
c:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if L != 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if N != 0 {
		goto c
	}
	g = l1 + 24
	goto n
b:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11405(m, c, c+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10203(m, c+8, 17063712, 20103702, 20103736)
	a = m.M
	goto d
h:
	f = e + -8
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	if n <= -1 {
		goto d
	}
	d = f
	goto i
}
func Fn11483(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, h, d, e, i, j, g, k, l, n, b int32
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if -1 < e {
		if d == 0 {
			if e != 0 {
				l = 0
				n = *(*int32)(unsafe.Add(a, _consts[6]))
				Fn4116(m, n, 16907861)
				a = m.M
				b = l
			} else {
				b = 20275416
			}
		} else {
			g = 0
			k = Fn3050(m, d, e, 1, g, g)
			a = m.M
			b = k
		}
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, j, 16907809)
		a = m.M
		b = i
	}
	if b == 0 {
		Fn8544(m, 19763332)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if h == 0 {
		} else {
			Fn12726(m, d)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
}
func Fn11495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i, y int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(p-d) {
		goto d
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	k = 0
	Fn8633(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = Fn8682(m, l0, 19766384, l1, l2)
	a = m.M
	return y
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(n) {
		goto i
	}
	h = g
j:
	Fn11492(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = o
	goto h
i:
	h = n
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = c + 16
	goto f
}
func Fn11505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, h, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
	} else {
		m.T0[d].(func(*base.Module, int32))(m, l0+(b+-1)&-8+8)
		a = m.M
	}
	if l0 == -1 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + -1
		if e != 1 {
		} else {
			f = 4
			if uint32(f) < uint32(b) {
				c = b
			} else {
				c = f
			}
			h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			g = 0
			if (c+h+7)&(g-c) == g {
			} else {
				Fn12726(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn11518(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 12
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11551(m *base.Module, l0 int32) {
	a := m.M
	var x, e, h, f, i, j, s, k, c, y, d, l, b, z, n, t int32
	var A, B, C, D, g, o, u, p, q, r, E, v, F, G int32
	var w int64
	x = m.G0
	e = x - 16
	m.G0 = e
	h = 4
	f = e + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	c = 4
	y = m.G0
	d = y - 16
	m.G0 = d
	l = 1
	w = base.I64_extend_i32_u(c) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(w)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = c
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = d + 16
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E != 1 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == 0 {
		goto i
	}
	Fn8571(m, v, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(w)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = c
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(c) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	z = Fn12730(m, d+12, 4, b)
	a = m.M
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == 0 {
		goto a
	}
	t = c * i
	if t == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, t)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	u = 0
m:
	p = b
	q = u
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	u = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = c
	goto d
k:
	A = Fn12728(m, j, b)
	a = m.M
	g = A
	goto b
n:
	if uint32(c) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	B = Fn12730(m, d+8, 4, b)
	a = m.M
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = C
	goto b
o:
	D = Fn12722(m, b)
	a = m.M
	g = D
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	m.G0 = e + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11575(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 8
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11582(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 28
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11593(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 24
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11594(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 20
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11603(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, u, k, l, n, c, v, o, w, x, y, z, A, e int32
	var B, p, C, f, D, q, r, s, d, E, t, F, b, G, H, I int32
	var g, J int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = h + -7
	if uint32(h) < uint32(i) {
		goto f
	}
	j = i
g:
	switch j {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
c:
	return
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	Fn12726(m, J)
	a = m.M
	goto c
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 0 {
		goto c
	}
	g = 8
	goto d
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H == 0 {
		goto c
	}
	g = 8
	goto d
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G == 0 {
		goto c
	}
	g = 8
	goto d
h:
	Fn11599(m, l0)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch u {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	}
b:
	g = 24
	goto d
f:
	j = 0
	goto g
a:
	Fn12725(m, b)
	a = m.M
	goto b
p:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto r
	}
	s = r
	d = q
s:
	Fn11599(m, d)
	a = m.M
	Fn12085(m, d)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Fn12725(m, E)
	a = m.M
	t = s + -1
	if t != 0 {
		s = t
		d = d + 28
		goto s
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F == 0 {
		goto b
	}
	b = q
	goto a
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto e
	}
	Fn12725(m, p)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn11599(m, f)
	a = m.M
	Fn12085(m, f)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Fn12725(m, D)
	a = m.M
	b = f
	goto a
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn11599(m, e)
	a = m.M
	Fn12085(m, e)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Fn12725(m, B)
	a = m.M
	b = e
	goto a
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = A
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = y
	goto a
q:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto t
	}
	n = l
	c = k
u:
	Fn11599(m, c)
	a = m.M
	Fn12085(m, c)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Fn12725(m, v)
	a = m.M
	o = n + -1
	if o != 0 {
		n = o
		c = c + 28
		goto u
	}
t:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 0 {
		goto b
	}
	b = k
	goto a
}
func Fn11652(m *base.Module, l0 int32) {
	a := m.M
	var y, c, g, f, h, q, r, i, d, z, b, j, s, e, A, k int32
	var t, B, u, l, v, n, o, p, C, w, D, E int32
	var x int64
	y = m.G0
	c = y - 16
	m.G0 = c
	g = 4
	f = c + g
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = h << 1
	if uint32(g) < uint32(r) {
		goto d
	}
	i = g
e:
	d = 64
	z = m.G0
	b = z - 16
	m.G0 = b
	j = 1
	s = 4
	x = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(i)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto f
	}
	n = 0
	o = j
	p = s
b:
	*(*int32)(unsafe.Add(a, uint32(f+p))) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	m.G0 = b + 16
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != 1 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto h
	}
	Fn8571(m, w, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = r
	goto e
f:
	e = base.I32_wrap_i64(x)
	if !(uint32(e) <= 2147483584) {
		n = 0
		o = j
		p = s
		goto b
	}
	if h == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	A = Fn12730(m, b+12, d, e)
	a = m.M
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto a
	}
	t = d * h
	if t == 0 {
		goto j
	}
	base.MemoryCopy(m, k, q, t)
j:
	Fn12725(m, q)
	a = m.M
	l = k
c:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	v = 0
k:
	n = e
	o = v
	p = 8
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	v = j
	goto k
l:
	if u != 0 {
		l = u
		goto c
	}
	goto a
i:
	if e == 0 {
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	B = Fn12730(m, b+8, d, e)
	a = m.M
	if B != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	goto l
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	m.G0 = c + 16
	return
h:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11669(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, t, k, e, l, z, c, n, b, A, o int32
	var u, B, C, D, E, g, p, v, q, r, s, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = i << 1
	if uint32(h) < uint32(t) {
		goto e
	}
	k = h
f:
	e = 4
	l = 16
	z = m.G0
	c = z - l
	m.G0 = c
	n = 1
	x = base.I64_extend_i32_u(l) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	q = 0
	r = n
	s = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+s))) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = t
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		q = 0
		r = n
		s = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto a
	}
	u = l * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, o, j, u)
l:
	Fn12725(m, j)
	a = m.M
	p = o
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	v = 0
m:
	q = b
	r = v
	s = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = n
	goto m
b:
	if g != 0 {
		p = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	p = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11897(m *base.Module, l0 int32) {
	a := m.M
	var z, d, h, f, i, j, t, k, e, l, A, c, n, u, b, B int32
	var o, v, C, D, E, F, g, p, w, q, r, s, G, x, H, I int32
	var y int64
	z = m.G0
	d = z - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = i << 1
	if uint32(h) < uint32(t) {
		goto e
	}
	k = h
f:
	e = 8
	l = 16
	A = m.G0
	c = A - l
	m.G0 = c
	n = 1
	u = 4
	y = base.I64_extend_i32_u(l) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(y)>>32)) == 0 {
		goto g
	}
	q = 0
	r = n
	s = u
c:
	*(*int32)(unsafe.Add(a, uint32(f+s))) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	m.G0 = c + 16
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G != 1 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == 0 {
		goto i
	}
	Fn8571(m, x, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = t
	goto f
g:
	b = base.I32_wrap_i64(y)
	if !(uint32(b) <= 2147483640) {
		q = 0
		r = n
		s = u
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = Fn12730(m, c+12, e, b)
	a = m.M
	if B != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto a
	}
	v = l * i
	if v == 0 {
		goto l
	}
	base.MemoryCopy(m, o, j, v)
l:
	Fn12725(m, j)
	a = m.M
	p = o
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	w = 0
m:
	q = b
	r = w
	s = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	w = n
	goto m
b:
	if g != 0 {
		p = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	p = e
	goto d
k:
	C = Fn12728(m, j, b)
	a = m.M
	g = C
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	D = Fn12730(m, c+8, e, b)
	a = m.M
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = E
	goto b
o:
	F = Fn12722(m, b)
	a = m.M
	g = F
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11904(m *base.Module, l0 int32) {
	a := m.M
	var z, d, h, f, i, j, s, k, e, t, A, c, l, u, b, B int32
	var n, v, C, D, E, F, g, o, w, p, q, r, G, x, H, I int32
	var y int64
	z = m.G0
	d = z - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 8
	t = 32
	A = m.G0
	c = A - 16
	m.G0 = c
	l = 1
	u = 4
	y = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(y)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = u
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G != 1 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == 0 {
		goto i
	}
	Fn8571(m, x, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(y)
	if !(uint32(b) <= 2147483640) {
		p = 0
		q = l
		r = u
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = Fn12730(m, c+12, e, b)
	a = m.M
	if B != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	v = t * i
	if v == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, v)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	w = 0
m:
	p = b
	q = w
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	w = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	C = Fn12728(m, j, b)
	a = m.M
	g = C
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	D = Fn12730(m, c+8, e, b)
	a = m.M
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = E
	goto b
o:
	F = Fn12722(m, b)
	a = m.M
	g = F
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11905(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 20
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11908(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 56
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11909(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 24
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11916(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, r, k, e, s, z, c, t, b, A, l int32
	var u, B, C, D, E, g, n, v, o, p, q, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = i << 1
	if uint32(h) < uint32(r) {
		goto e
	}
	k = h
f:
	e = 1
	s = 2
	z = m.G0
	c = z - 16
	m.G0 = c
	t = 4
	x = base.I64_extend_i32_u(s) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	o = 0
	p = e
	q = t
c:
	*(*int32)(unsafe.Add(a, uint32(f+q))) = o
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = r
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483647) {
		o = 0
		p = e
		q = t
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		goto a
	}
	u = s * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, l, j, u)
l:
	Fn12725(m, j)
	a = m.M
	n = l
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	v = 0
m:
	o = b
	p = v
	q = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = e
	goto m
b:
	if g != 0 {
		n = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	n = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11922(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, r, k, e, s, z, c, t, b, A, l int32
	var u, B, C, D, E, g, n, v, o, p, q, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = i << 1
	if uint32(h) < uint32(r) {
		goto e
	}
	k = h
f:
	e = 1
	s = 2
	z = m.G0
	c = z - 16
	m.G0 = c
	t = 4
	x = base.I64_extend_i32_u(s) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	o = 0
	p = e
	q = t
c:
	*(*int32)(unsafe.Add(a, uint32(f+q))) = o
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = r
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483647) {
		o = 0
		p = e
		q = t
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		goto a
	}
	u = s * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, l, j, u)
l:
	Fn12725(m, j)
	a = m.M
	n = l
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	v = 0
m:
	o = b
	p = v
	q = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = e
	goto m
b:
	if g != 0 {
		n = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	n = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12067(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, t, k, e, l, z, c, n, b, A, o int32
	var u, B, C, D, E, g, p, v, q, r, s, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = i << 1
	if uint32(h) < uint32(t) {
		goto e
	}
	k = h
f:
	e = 4
	l = 16
	z = m.G0
	c = z - l
	m.G0 = c
	n = 1
	x = base.I64_extend_i32_u(l) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	q = 0
	r = n
	s = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+s))) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = t
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		q = 0
		r = n
		s = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto a
	}
	u = l * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, o, j, u)
l:
	Fn12725(m, j)
	a = m.M
	p = o
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	v = 0
m:
	q = b
	r = v
	s = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = n
	goto m
b:
	if g != 0 {
		p = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	p = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i, y int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(p-d) {
		goto d
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	k = 0
	Fn8633(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = Fn8682(m, l0, 20089820, l1, l2)
	a = m.M
	return y
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(n) {
		goto i
	}
	h = g
j:
	Fn12063(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = o
	goto h
i:
	h = n
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = c + 16
	goto f
}
func Fn12076(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, e, g, b, h, i, c int32
	var j, k, l int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		i = m.G0
		c = i - 16
		m.G0 = c
		*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(c+15)
		Fn8594(m, 16780778, c, 19830436)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = -1
		d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		if d != 0 {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
			g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			b = g + e*28
			j = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(l0))) = j
			k = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
			l = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
			h = *(*int32)(unsafe.Add(a, uint32(b)+24))
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		return
	}
}
func Fn12086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d int32
	var e, f, g int64
	if l2 == 0 {
		c = 1
		goto a
	}
	b = Fn12723(m, l2)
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
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, o, p, d, e, f, h, i, j, k, l, g, n, q int32
	c = 0
	b = -432
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	if l2 != o {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	d = 0
	if l2 == d {
		g = d
		goto a
	}
	e = l1
	f = p
	h = l2
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		goto e
	}
	k = 1
	l = h + -1
	if l != 0 {
		e = e + k
		f = f + k
		h = l
		goto d
	}
	g = d
a:
	if g == 0 {
		goto f
	}
c:
	n = b + 16
	if n != 0 {
		c = c + 1
		b = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(q)
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20025148
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c<<4 + 20025164
	return
e:
	g = i - j
	goto a
}
func Fn12143(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 36
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12153(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 112
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12155(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 88
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12174(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 152
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12179(m *base.Module, l0 int32) {
	a := m.M
	var y, d, h, f, i, j, s, k, e, t, z, c, l, b, A, n int32
	var u, B, C, D, E, g, o, v, p, q, r, F, w, G, H int32
	var x int64
	y = m.G0
	d = y - 16
	m.G0 = d
	h = 4
	f = d + h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = i << 1
	if uint32(h) < uint32(s) {
		goto e
	}
	k = h
f:
	e = 4
	t = 40
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	x = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(k)
	if base.I32_wrap_i64(int64(uint64(x)>>32)) == 0 {
		goto g
	}
	p = 0
	q = l
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+r))) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	m.G0 = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto i
	}
	Fn8571(m, w, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = s
	goto f
g:
	b = base.I32_wrap_i64(x)
	if !(uint32(b) <= 2147483644) {
		p = 0
		q = l
		r = e
		goto c
	}
	if i == 0 {
		goto j
	}
	if uint32(e) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	A = Fn12730(m, c+12, 4, b)
	a = m.M
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	u = t * i
	if u == 0 {
		goto l
	}
	base.MemoryCopy(m, n, j, u)
l:
	Fn12725(m, j)
	a = m.M
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	v = 0
m:
	p = b
	q = v
	r = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	v = l
	goto m
b:
	if g != 0 {
		o = g
		goto d
	}
	goto a
j:
	if b != 0 {
		goto n
	}
	o = e
	goto d
k:
	B = Fn12728(m, j, b)
	a = m.M
	g = B
	goto b
n:
	if uint32(e) <= uint32(b) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn12730(m, c+8, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = D
	goto b
o:
	E = Fn12722(m, b)
	a = m.M
	g = E
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	m.G0 = d + 16
	return
i:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, i, j, b, d, e, f, g, h int32
	c = 0
	if c <= l3 {
		if l1 == 0 {
			j = Fn12723(m, l3)
			a = m.M
			b = j
		} else {
			i = Fn12728(m, l2, l3)
			a = m.M
			b = i
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			e = 0
		} else {
			d = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
			e = d
		}
		f = e
		g = 8
		h = l3
	} else {
		f = 1
		g = 4
		h = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return
}
func Fn12207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i, y int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(p-d) {
		goto d
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	k = 0
	Fn8633(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = Fn8682(m, l0, 19618064, l1, l2)
	a = m.M
	return y
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(n) {
		goto i
	}
	h = g
j:
	Fn8635(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = o
	goto h
i:
	h = n
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = c + 16
	goto f
}
func Fn12224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, i, j, b, d, e, f, g, h int32
	c = 0
	if c <= l3 {
		if l1 == 0 {
			j = Fn12723(m, l3)
			a = m.M
			b = j
		} else {
			i = Fn12728(m, l2, l3)
			a = m.M
			b = i
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			e = 0
		} else {
			d = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
			e = d
		}
		f = e
		g = 8
		h = l3
	} else {
		f = 1
		g = 4
		h = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return
}
func Fn12234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, c, f, h, d, i, j, k, e, l int32
	_ = i
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	c = Fn12360(m, 2, b+8, 1, b+4)
	a = m.M
	if c == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = h
	} else {
		if c == 76 {
			f = 8
		} else {
			f = c
		}
		*(*int32)(unsafe.Add(a, _consts[23])) = f
		d = -1
	}
	m.G0 = b + 16
	if d != -1 {
		l = 255
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		return
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[23]))
	k = *(*int32)(unsafe.Add(a, _consts[140]))
	if k == 20103312 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[140])) = 20103312
	}
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0+3))) = uint8(e)
	return
}
func Fn12235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, d, j, b, g, h, i, k, c, l, n, o, e, p int32
	_ = l
	f = 16
	if uint32(l3) < uint32(f) {
		d = l3
	} else {
		d = f
	}
	j = m.G0
	b = j - 16
	m.G0 = b
	g = -1
	if g < d {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
		i = Fn12360(m, 2, l2, d, b+12)
		a = m.M
		if i == h {
			k = *(*int32)(unsafe.Add(a, uint32(b)+12))
			c = k
		} else {
			*(*int32)(unsafe.Add(a, _consts[23])) = i
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[23])) = 28
		c = g
	}
	m.G0 = b + 16
	if c != -1 {
		p = 255
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		return
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	o = *(*int32)(unsafe.Add(a, _consts[140]))
	if o == 20103312 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[140])) = 20103312
	}
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0+3))) = uint8(e)
	return
}
func Fn12261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, o, d, p, c, f, j, k, q, l, g, n, h, r, s, t int32
	var u, v, e, w, i, x int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(o-d) {
		goto d
	}
	p = m.G0
	c = p - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	j = 0
	Fn8633(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = Fn8682(m, l0, 20103560, l1, l2)
	a = m.M
	return x
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = v
	goto b
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = k << 1
	if uint32(f) < uint32(l) {
		goto g
	}
	g = f
h:
	n = 8
	if uint32(n) < uint32(g) {
		goto i
	}
	h = n
j:
	Fn12224(m, c+4, k, q, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r != 1 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = l
	goto h
i:
	h = g
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = c + 16
	goto f
}
func Fn12304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i, y int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(p-d) {
		goto d
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	k = 0
	Fn8633(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = Fn8682(m, l0, 20107028, l1, l2)
	a = m.M
	return y
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(n) {
		goto i
	}
	h = g
j:
	Fn12274(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = o
	goto h
i:
	h = n
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = c + 16
	goto f
}
func Fn12322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, d, e, f, h, c int32
	g = m.G0
	a = g - 16
	m.G0 = a
	d = -1
	if d < l2 {
		e = 0
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
		f = Fn12360(m, l0, l1, l2, a+12)
		b = m.M
		if f == e {
			h = *(*int32)(unsafe.Add(b, uint32(a)+12))
			c = h
		} else {
			*(*int32)(unsafe.Add(b, _consts[23])) = f
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(b, _consts[23])) = 28
		c = d
	}
	m.G0 = a + 16
	return c
}
func Fn12323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, c, d, e int32
	var f, g, h, k int64
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn12341(m, j, b+8)
	a = m.M
	if c == 0 {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
		f = *(*int64)(unsafe.Add(a, uint32(b)+8))
		g = 1000000000
		h = base.I64_div_u_s(f, g)
		*(*int64)(unsafe.Add(a, uint32(l1))) = h
		k = f - h*g
		*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(k)
		e = d
	} else {
		*(*int32)(unsafe.Add(a, _consts[23])) = c
		e = -1
	}
	m.G0 = b + 16
	return e
}
func Fn12324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, c, d, e int32
	var f, g, h, k int64
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn12342(m, j, 1, b+8)
	a = m.M
	if c == 0 {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
		f = *(*int64)(unsafe.Add(a, uint32(b)+8))
		g = 1000000000
		h = base.I64_div_u_s(f, g)
		*(*int64)(unsafe.Add(a, uint32(l1))) = h
		k = f - h*g
		*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(k)
		e = d
	} else {
		*(*int32)(unsafe.Add(a, _consts[23])) = c
		e = -1
	}
	m.G0 = b + 16
	return e
}
func Fn12448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, d, e, g, c int32
	f = m.G0
	a = f - 16
	m.G0 = a
	if l3 == 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
		d = 0
		e = Fn12377(m, l0, a+8, 1, d, a+4)
		b = m.M
		if e == d {
			g = *(*int32)(unsafe.Add(b, uint32(a)+4))
			c = g
		} else {
			*(*int32)(unsafe.Add(b, _consts[23])) = e
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(b, _consts[23])) = 58
		c = -1
	}
	m.G0 = a + 16
	return c
}
func Fn12512(m *base.Module, l0 int32) int32 {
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
	l = Fn12712(m, l0, j, 0)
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
func Fn12535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var h, a, e, i, c, j, f, d, k, g int32
	h = m.G0
	a = h - 16
	m.G0 = a
	if l0 != 0 {
		goto b
	}
	c = 16888567
a:
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	j = m.G0
	f = 16
	d = j - f
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a
	k = Fn12661(m, l1, l2, 16859377, a)
	b = m.M
	m.G0 = d + f
	g = k + 1
c:
	m.G0 = a + 16
	return g
b:
	e = 17063712
	if l0&-5 == 1 {
		c = e
		goto a
	}
	if 4294967259 < uint32(l0+-1152) {
		c = e
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(b, _consts[23])) = 28
	g = i
	goto c
}
func Fn12554(m *base.Module, l0 float64) float64 {
	var k, f int32
	var d, a, g, l, n, o, b, p, q, i, r, j, c, s, h, t float64
	var v, w float64
	var e, u int64
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>52)) & 2047
	if 1023 < uint32(k) {
		goto e
	}
	d = base.F64_add(l0, float64(-1))
	a = base.F64_add(d, base.F64_sqrt(base.F64_add(base.F64_mul(d, d), base.F64_add(d, d))))
	e = base.I64_reinterpret_f64(a)
	if 4601133429810003967 < e {
		goto f
	}
	if uint64(e) < 13830554455654793216 {
		goto g
	}
	if base.F64_eq(a, float64(-1)) != 0 {
		s = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	h = base.F64_div(base.F64_sub(a, a), float64(0))
a:
	return h
e:
	if 1048 < uint32(k) {
		goto h
	}
	t = float64(-1)
	v = Fn12586(m, base.F64_add(base.F64_add(l0, l0), base.F64_div(t, base.F64_add(l0, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), t))))))
	return v
b:
	h = s
	goto a
c:
	i = base.F64_div(b, base.F64_add(b, float64(2)))
	r = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	j = base.F64_mul(i, i)
	c = base.F64_mul(j, j)
	s = base.F64_add(base.F64_mul(p, float64(0.6931471803691238)), base.F64_add(b, base.F64_sub(base.F64_add(base.F64_mul(i, base.F64_add(r, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), q), r)))
	goto b
d:
	g = base.F64_add(a, float64(1))
	u = base.I64_reinterpret_f64(g)
	f = base.I32_wrap_i64(int64(uint64(u)>>32)) + 614242
	if 1129316351 < uint32(f) {
		n = float64(0)
		goto i
	}
	if 1074790399 < uint32(f) {
		goto j
	}
	l = base.F64_sub(a, base.F64_add(g, float64(-1)))
k:
	n = base.F64_div(l, g)
i:
	o = base.F64_convert_i32_s(int32(uint32(f)>>20) + -1023)
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(f&1048575+1072079006)<<32|u&4294967295), float64(-1))
	p = o
	q = base.F64_add(base.F64_mul(o, float64(1.9082149292705877e-10)), n)
	goto c
f:
	if uint64(e) <= 9218868437227405311 {
		goto d
	}
	h = a
	goto a
g:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(e)>>31)))) {
		h = a
		goto a
	}
	if 13822319959671308288 <= uint64(e) {
		goto d
	}
	b = a
	p = float64(0)
	q = float64(0)
	goto c
j:
	l = base.F64_add(base.F64_sub(a, g), float64(1))
	goto k
h:
	w = Fn12586(m, l0)
	return base.F64_add(w, float64(0.6931471805599453))
}
func Fn12656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn12668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn12667(m, a, l2, 1, 4294967295)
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
func Fn12669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn12667(m, a, l2, 1, 2147483648)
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
func Fn12705(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn12700(m, l1)
	a = m.M
	q = l1 + v<<2
	goto j
h:
	p = f
	goto i
l:
	w = Fn12700(m, l0)
	a = m.M
	l = l0 + w<<2
	goto q
o:
	t = j
	goto p
}
func Fn12730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, n, v, w, o, x, g, j, c, L, e, h, f, p, y, z int32
	var A, B, C, b, i, q, N, O, k, D, E, P, Q, F, R, d int32
	var r, s, G, H, I, J, S, t, u, l int32
	if l1 != 16 {
		goto e
	}
	K = Fn12723(m, l2)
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
	*(*int32)(unsafe.Add(a, _consts[23])) = 48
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
	h = Fn12723(m, c+e+12)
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
	Fn12729(m, H, I)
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
	Fn12729(m, f, i)
	a = m.M
	d = b
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	l = 0
	goto a
}
func Fn12736(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
