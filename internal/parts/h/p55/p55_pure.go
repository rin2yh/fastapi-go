//go:build !arm64 && !amd64

package p55

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p54"
	"math"
	"unsafe"
)

func Fn74(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, q, r, s, e, t, c, u, j, k, l, v, d, n, w, x int32
	var y, z, A, f, g, B, C, o, D, E, F, G, H, b, h, p int32
	_ = A
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != q {
		e = i
		goto c
	}
	r = Fn64(m, l0)
	a = m.M
	if r < 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = s
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(t+e<<2)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 1 {
		p = 0
		goto a
	}
	j = 8
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = e + 1
	k = 4
	l = *(*int32)(unsafe.Add(a, uint32(c+k)))
	v = m.G0
	d = v - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l+k)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if w&j != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = Fn4454(m, z, 16920993, d)
	a = m.M
	f = y
f:
	m.G0 = d + 16
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	return 0
a:
	return p
g:
	g = Fn75(m, l0, f)
	a = m.M
	if g != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	return 0
e:
	f = l + 16
	goto f
h:
	B = *(*int32)(unsafe.Add(a, uint32(c+12)))
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	o = 20
	D = *(*int32)(unsafe.Add(a, uint32(c+o)))
	E = *(*int32)(unsafe.Add(a, uint32(c+24)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	if g != 0 {
		goto i
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, H, 16898901)
	a = m.M
	h = G
b:
	p = h
	goto a
i:
	b = Fn5197(m, F, 36)
	a = m.M
	if b == 0 {
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 26
	*(*int32)(unsafe.Add(a, uint32(b+32))) = E
	*(*int32)(unsafe.Add(a, uint32(b+28))) = D
	*(*int32)(unsafe.Add(a, uint32(b+24))) = C
	*(*int32)(unsafe.Add(a, uint32(b+20))) = B
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	h = b
	goto b
}
func Fn137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, f, x, y, z, A, B, g, C, D, E, b, h, c, i, j int32
	var k, F, d, l, n, o, p, G, H, q, r, I, e, s, t, u int32
	var v, J int32
	_, _ = G, J
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != 26 {
		goto b
	}
	f = l1 + 4
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = Fn3444(m, x, 16787782)
	a = m.M
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = Fn3444(m, z, 16936750)
	a = m.M
	if A == 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = 8
	C = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<2+-4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+g)))
	if E == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	c = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if c <= i {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	k = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	l = -5
	if b == l {
		goto d
	}
	n = b + 1
e:
	o = -5
	if j == o {
		goto f
	}
	p = j + 1
g:
	G = Fn89(m, l0, h, c, n, c, p, 16975941, k)
	a = m.M
	m.G0 = d + 16
	return 0
a:
	return 0
c:
	H = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	q = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	r = 0
	I = m.G0
	e = I - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	s = -5
	if b == s {
		goto h
	}
	t = b + 1
i:
	u = -5
	if q == u {
		goto j
	}
	v = q + 1
k:
	J = Fn89(m, l0, h, i, t, H, v, 16975941, r)
	a = m.M
	m.G0 = e + 16
	goto a
d:
	n = l
	goto e
f:
	p = o
	goto g
h:
	t = s
	goto i
j:
	v = u
	goto k
}
func Fn147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, v, f, g, h, i, j, w, x, y, z, k, c, l, A int32
	var n, o, B, p, q, C, d, r, s, t, u, D int32
	_ = D
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e < 2 {
		goto a
	}
	if l2 != 0 {
		goto b
	}
	f = -1
c:
	g = 2
	h = 4
	i = *(*int32)(unsafe.Add(a, uint32(b+e<<(uint(g)%32)+h)))
	j = *(*int32)(unsafe.Add(a, uint32(i+24)))
	w = *(*int32)(unsafe.Add(a, uint32(i+20)))
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	k = *(*int32)(unsafe.Add(a, uint32(z+f<<(uint(g)%32))))
	c = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if c == x {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto e
	}
d:
	n = k + 4
f:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	B = *(*int32)(unsafe.Add(a, uint32(o+28)))
	p = *(*int32)(unsafe.Add(a, uint32(o+32)))
	q = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	r = -5
	if j == r {
		goto g
	}
	s = j + 1
h:
	t = -5
	if p == t {
		goto i
	}
	u = p + 1
j:
	D = Fn89(m, l0, y, w, s, B, u, 16923518, q)
	a = m.M
	m.G0 = d + 16
a:
	return 0
b:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = v + -1
	goto c
e:
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = A + l<<2 + -4
	goto f
g:
	s = r
	goto h
i:
	u = t
	goto j
}
func Fn153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, j, u, d, k, v, w, x, y, z, g, b, A, B, C int32
	var l, n, o, p, q, D, r, s, E, F, t, G, H, I, J, K int32
	var c, h, e int32
	_, _ = z, A
	f = 0
	i = 4
	j = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	u = m.G0
	d = u - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(j+i)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if v&8 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Fn4454(m, y, 16920993, d)
	a = m.M
	g = x
f:
	m.G0 = d + 16
	if g == 0 {
		e = f
		goto a
	}
	b = Fn442(m, l0, l1)
	a = m.M
	if b != 0 {
		goto g
	}
	A = Fn91(m, l0, 0)
	a = m.M
	return 0
a:
	return e
e:
	g = j + 16
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	C = *(*int32)(unsafe.Add(a, uint32(B+8)))
	l = Fn1701(m, C, b)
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
		goto h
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
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if D != 117 {
		s = 0
		goto c
	}
	r = Fn75(m, l0, 16783728)
	a = m.M
	if r != 0 {
		s = r
		goto c
	}
	return 0
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	F = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	t = 20
	G = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	H = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	if b != 0 {
		goto i
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, K, 16791637)
	a = m.M
	h = J
d:
	e = h
	goto a
i:
	c = Fn5197(m, I, 36)
	a = m.M
	if c == 0 {
		h = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	*(*int32)(unsafe.Add(a, uint32(c+32))) = H
	*(*int32)(unsafe.Add(a, uint32(c+28))) = G
	*(*int32)(unsafe.Add(a, uint32(c+24))) = F
	*(*int32)(unsafe.Add(a, uint32(c+20))) = E
	*(*int32)(unsafe.Add(a, uint32(c+8))) = s
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	h = c
	goto d
}
func Fn288(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, d, i, j, A, k, l, n, o, B, C, p, D, q int32
	var r, E, F, G, f, H, s, I, t, u, v, J, b, K, w, L int32
	var x, N, y, e, z, O int32
	g = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h == 4000 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != 0 {
		goto e
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if C != 0 {
		e = 0
		goto a
	}
	p = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	q = Fn165(m, l0)
	a = m.M
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if r != E {
		f = r
		goto f
	}
	F = Fn64(m, l0)
	a = m.M
	if F < 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = G
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(H+f<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I != 11 {
		t = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	t = s
h:
	u = t
i:
	if u == 0 {
		goto b
	}
	v = Fn165(m, l0)
	a = m.M
	if v == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn5197(m, J, 8)
	a = m.M
	if b == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b+4))) = v
j:
	if b == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if K == 0 {
		e = b
		goto a
	}
k:
	w = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if x == w {
		y = w
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = N
l:
	if y == 0 {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
m:
	e = 0
a:
	z = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = O + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, B, 16891482)
	a = m.M
	goto d
e:
	d = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(c+788)))
	j = 8192
	if uint32(i+j) < uint32(d) {
		o = 0
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if A != 0 {
		l = 1
		n = i
		goto o
	}
	Fn4007(m, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c+788)))
	l = base.B2i32(uint32(d) <= uint32(k+j))
	n = k
o:
	o = l & base.B2i32(uint32(n+-16384) <= uint32(d))
n:
	m.G0 = d
	if o == 0 {
		goto d
	}
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
	goto i
}
func Fn293(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, c, e, o, p, G, q, r, s, t, H, I, u, g, J int32
	var K, L, h, N, v, O, w, i, x, P, Q, R, j, S, b, T int32
	var U, y, z, V, W, A, X, Y, Z, aa, B, d, k, ab, C, ac int32
	var D, ad, E, f, F, ae int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if I != 0 {
		f = 0
		goto a
	}
	u = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != J {
		h = g
		goto h
	}
	K = Fn64(m, l0)
	a = m.M
	if K < 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = L
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(N+h<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O != 54 {
		w = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	w = v
j:
	i = w
k:
	if i == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != P {
		j = x
		goto l
	}
	Q = Fn64(m, l0)
	a = m.M
	if Q < 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = R
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(S+j<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T != 1 {
		B = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	y = Fn793(m, U)
	a = m.M
	if y != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
b:
	if d == 0 {
		goto e
	}
	k = Fn138(m, l0, i, d)
	a = m.M
	if k == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ab == 0 {
		f = k
		goto a
	}
o:
	C = 0
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if D == C {
		E = C
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = ad
p:
	if E == 0 {
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
q:
	f = 0
a:
	F = l0 + 88
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + -1
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, H, 16891482)
	a = m.M
	goto d
g:
	e = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(c+788)))
	p = 8192
	if uint32(o+p) < uint32(e) {
		t = 0
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if G != 0 {
		r = 1
		s = o
		goto s
	}
	Fn4007(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c+788)))
	r = base.B2i32(uint32(e) <= uint32(q+p))
	s = q
s:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(e))
r:
	m.G0 = e
	if t == 0 {
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto b
f:
	d = B
	goto b
n:
	z = Fn75(m, l0, y)
	a = m.M
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		d = 0
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	W = *(*int32)(unsafe.Add(a, uint32(b+16)))
	A = 20
	X = *(*int32)(unsafe.Add(a, uint32(b+A)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+24)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	aa = Fn3795(m, z, 1, V, W, X, Y, Z)
	a = m.M
	B = aa
	goto f
}
func Fn316(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, c, d, o, p, P, q, r, s, t, Q, R, u, e, S int32
	var T, U, g, V, v, W, w, x, y, z, X, Y, Z, A, h, B int32
	var aa, C, i, ab, ac, ad, ae, j, af, ag, ah, b, D, ai, E, F int32
	var aj, ak, al, k, am, G, an, H, I, ao, J, ap, K, aq, L, ar int32
	var N, f, O, as int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != 0 {
		goto i
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		goto c
	}
	u = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != S {
		g = e
		goto j
	}
	T = Fn64(m, l0)
	a = m.M
	if T < 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = U
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(V+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if W != 7 {
		w = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	w = v
l:
	x = w
m:
	if x == 0 {
		goto d
	}
	y = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	if z == 4000 {
		goto n
	}
	X = Fn5331(m)
	a = m.M
	Y = Fn4006(m, X, 1)
	a = m.M
	if Y == 0 {
		goto o
	}
n:
	Fn95(m, l0)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Z != 0 {
		goto a
	}
	A = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	B = Fn352(m, l0)
	a = m.M
	if B != 0 {
		b = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	aa = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aa != 0 {
		goto a
	}
	C = Fn74(m, l0)
	a = m.M
	if C == 0 {
		goto p
	}
	i = Fn110(m, l0, C, 2)
	a = m.M
	if i == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ab == 0 {
		b = i
		goto b
	}
q:
	ac = Fn4469(m)
	a = m.M
	if ac == 0 {
		b = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	b = 0
b:
	D = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ai + -1
	if b == 0 {
		goto d
	}
	E = 8
	F = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if F != aj {
		k = F
		goto r
	}
	ak = Fn64(m, l0)
	a = m.M
	if ak < 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = al
r:
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(am+k<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	if an != E {
		H = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	H = G
t:
	I = H
u:
	if I == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao == 0 {
		f = b
		goto e
	}
	J = 0
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	K = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if K == J {
		L = J
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = aq
v:
	if L == 0 {
		f = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	f = 0
e:
	O = l0 + 88
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = as + -1
	return f
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, Q, 16891482)
	a = m.M
	goto h
i:
	d = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(c+788)))
	p = 8192
	if uint32(o+p) < uint32(d) {
		t = 0
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if P != 0 {
		r = 1
		s = o
		goto x
	}
	Fn4007(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c+788)))
	r = base.B2i32(uint32(d) <= uint32(q+p))
	s = q
x:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(d))
w:
	m.G0 = d
	if t == 0 {
		goto h
	}
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		goto c
	}
	N = Fn352(m, l0)
	a = m.M
	if N != 0 {
		f = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	x = 0
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	ad = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ad != 0 {
		goto a
	}
	ae = Fn70(m, l0, 7)
	a = m.M
	if ae == 0 {
		goto f
	}
	j = Fn318(m, l0)
	a = m.M
	if j == 0 {
		goto f
	}
	af = Fn70(m, l0, 8)
	a = m.M
	if af == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ag == 0 {
		b = j
		goto b
	}
	ah = Fn4469(m)
	a = m.M
	if ah == 0 {
		b = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = 0
	goto u
}
func Fn322(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, d, o, p, G, q, r, s, t, H, I, u, c, J int32
	var K, L, g, N, v, O, w, h, P, x, Q, R, S, i, T, y int32
	var U, z, j, V, A, W, X, Y, B, C, Z, D, aa, ab, E, ac int32
	var ad, k, e, f, F, ae int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if I != 0 {
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != J {
		g = c
		goto h
	}
	K = Fn64(m, l0)
	a = m.M
	if K < 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = L
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(N+g<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O != 651 {
		w = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	w = v
j:
	h = w
k:
	if h != 0 {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	P = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if P != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != Q {
		i = x
		goto l
	}
	R = Fn64(m, l0)
	a = m.M
	if R < 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = S
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(T+i<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if U != 650 {
		z = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	z = y
n:
	j = z
o:
	if j != 0 {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	V = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if V != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != W {
		B = A
		goto p
	}
	X = Fn64(m, l0)
	a = m.M
	if X < 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = Y
p:
	C = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(Z+B<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if aa != 1 {
		k = C
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = Fn793(m, ab)
	a = m.M
	if E != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
f:
	if e != 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
a:
	f = 0
b:
	F = l0 + 88
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + -1
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, H, 16891482)
	a = m.M
	goto e
g:
	d = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = 8192
	if uint32(o+p) < uint32(d) {
		t = 0
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if G != 0 {
		r = 1
		s = o
		goto t
	}
	Fn4007(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b+788)))
	r = base.B2i32(uint32(d) <= uint32(q+p))
	s = q
t:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(d))
s:
	m.G0 = d
	if t == 0 {
		goto e
	}
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto f
c:
	e = k
	goto f
r:
	ac = Fn9534(m, E, 16777762)
	a = m.M
	if ac != 0 {
		k = C
		goto c
	}
	ad = Fn74(m, l0)
	a = m.M
	k = ad
	goto c
}
func Fn335(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, d, f, k, l, J, n, o, p, q, K, r, L, s, t int32
	var u, v, N, O, w, P, x, y, z, A, Q, R, g, S, T, U int32
	var B, C, V, W, h, X, Y, b, D, Z, aa, e, ab, ac, E, ad int32
	var F, ae, G, af, H, c, I, ag int32
	i = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
	if j == 4000 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto h
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if L != 0 {
		c = r
		goto b
	}
	s = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto i
	}
	N = Fn5331(m)
	a = m.M
	O = Fn4006(m, N, 1)
	a = m.M
	if O == 0 {
		goto j
	}
i:
	Fn95(m, l0)
	a = m.M
j:
	w = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if P != 0 {
		b = w
		goto a
	}
	x = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = Fn334(m, l0)
	a = m.M
	if z == 0 {
		goto c
	}
	A = Fn344(m, l0)
	a = m.M
	if A == 0 {
		goto c
	}
	Q = Fn70(m, l0, 17)
	a = m.M
	if Q == 0 {
		goto c
	}
	R = Fn70(m, l0, 12)
	a = m.M
	if R == 0 {
		goto c
	}
	g = Fn119(m, l0, z, A)
	a = m.M
	if g == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if S == 0 {
		b = g
		goto a
	}
k:
	T = Fn4469(m)
	a = m.M
	if T == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	b = 0
a:
	D = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + -1
	if b == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn3888(m, 1, aa)
	a = m.M
	if e == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = b
m:
	if e == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac == 0 {
		c = e
		goto b
	}
n:
	E = 0
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if F == E {
		G = E
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ae
o:
	if G == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	c = 0
b:
	I = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + -1
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, K, 16891482)
	a = m.M
	goto f
h:
	f = m.G0
	k = *(*int32)(unsafe.Add(a, uint32(d+788)))
	l = 8192
	if uint32(k+l) < uint32(f) {
		q = 0
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if J != 0 {
		o = 1
		p = k
		goto r
	}
	Fn4007(m, d)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d+788)))
	o = base.B2i32(uint32(f) <= uint32(n+l))
	p = n
r:
	q = o & base.B2i32(uint32(p+-16384) <= uint32(f))
q:
	m.G0 = f
	if q == 0 {
		goto f
	}
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if af != 0 {
		c = r
		goto b
	}
	H = Fn344(m, l0)
	a = m.M
	if H != 0 {
		c = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	goto p
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	U = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if U != 0 {
		b = w
		goto a
	}
	B = Fn334(m, l0)
	a = m.M
	if B == 0 {
		goto d
	}
	C = Fn344(m, l0)
	a = m.M
	if C == 0 {
		goto d
	}
	V = Fn70(m, l0, 17)
	a = m.M
	if V == 0 {
		goto d
	}
	W = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if W == 0 {
		goto d
	}
	h = Fn119(m, l0, B, C)
	a = m.M
	if h == 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if X == 0 {
		b = h
		goto a
	}
s:
	Y = Fn4469(m)
	a = m.M
	if Y == 0 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	goto g
}
func Fn383(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, d, f, k, l, J, n, o, p, q, K, r, L, s, t int32
	var u, v, N, O, w, P, x, y, z, A, Q, R, g, S, T, U int32
	var B, C, V, W, h, X, Y, b, D, Z, aa, e, ab, ac, E, ad int32
	var F, ae, G, af, H, c, I, ag int32
	i = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
	if j == 4000 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto h
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if L != 0 {
		c = r
		goto b
	}
	s = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto i
	}
	N = Fn5331(m)
	a = m.M
	O = Fn4006(m, N, 1)
	a = m.M
	if O == 0 {
		goto j
	}
i:
	Fn95(m, l0)
	a = m.M
j:
	w = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if P != 0 {
		b = w
		goto a
	}
	x = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = Fn382(m, l0)
	a = m.M
	if z == 0 {
		goto c
	}
	A = Fn390(m, l0)
	a = m.M
	if A == 0 {
		goto c
	}
	Q = Fn70(m, l0, 17)
	a = m.M
	if Q == 0 {
		goto c
	}
	R = Fn70(m, l0, 12)
	a = m.M
	if R == 0 {
		goto c
	}
	g = Fn119(m, l0, z, A)
	a = m.M
	if g == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if S == 0 {
		b = g
		goto a
	}
k:
	T = Fn4469(m)
	a = m.M
	if T == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	b = 0
a:
	D = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + -1
	if b == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn3888(m, 1, aa)
	a = m.M
	if e == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = b
m:
	if e == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac == 0 {
		c = e
		goto b
	}
n:
	E = 0
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if F == E {
		G = E
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ae
o:
	if G == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	c = 0
b:
	I = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + -1
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, K, 16891482)
	a = m.M
	goto f
h:
	f = m.G0
	k = *(*int32)(unsafe.Add(a, uint32(d+788)))
	l = 8192
	if uint32(k+l) < uint32(f) {
		q = 0
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if J != 0 {
		o = 1
		p = k
		goto r
	}
	Fn4007(m, d)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d+788)))
	o = base.B2i32(uint32(f) <= uint32(n+l))
	p = n
r:
	q = o & base.B2i32(uint32(p+-16384) <= uint32(f))
q:
	m.G0 = f
	if q == 0 {
		goto f
	}
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if af != 0 {
		c = r
		goto b
	}
	H = Fn390(m, l0)
	a = m.M
	if H != 0 {
		c = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	goto p
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	U = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if U != 0 {
		b = w
		goto a
	}
	B = Fn382(m, l0)
	a = m.M
	if B == 0 {
		goto d
	}
	C = Fn390(m, l0)
	a = m.M
	if C == 0 {
		goto d
	}
	V = Fn70(m, l0, 17)
	a = m.M
	if V == 0 {
		goto d
	}
	W = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if W == 0 {
		goto d
	}
	h = Fn119(m, l0, B, C)
	a = m.M
	if h == 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if X == 0 {
		b = h
		goto a
	}
s:
	Y = Fn4469(m)
	a = m.M
	if Y == 0 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	goto g
}
func Fn393(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, e, q, r, Q, s, t, u, v, R, w, S, x, i int32
	var T, U, V, j, W, y, X, z, A, B, C, Y, c, D, E, Z int32
	var f, aa, ab, F, k, ac, G, ad, ae, d, H, l, n, I, af, g int32
	var ag, ah, ai, J, K, aj, L, ak, N, al, O, h, P, am int32
	_, _ = ac, aj
	o = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	if p == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if S != 0 {
		h = w
		goto a
	}
	x = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != T {
		j = i
		goto h
	}
	U = Fn64(m, l0)
	a = m.M
	if U < 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = V
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(W+j<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if X != 4 {
		z = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	z = y
j:
	A = z
k:
	if A == 0 {
		goto e
	}
	B = 0
	C = 5
	Y = Fn68(m, B, C, l0, C)
	a = m.M
	if Y == B {
		goto e
	}
	c = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	E = 16871725
	Z = m.G0
	f = Z - 16
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aa == c {
		goto l
	}
	ab = Fn4469(m)
	a = m.M
	if ab != 0 {
		goto f
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if F != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	k = 0
	ac = Fn89(m, l0, D, k, k, k, -1, E, c)
	a = m.M
f:
	m.G0 = f + 16
	L = 0
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	N = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if N == L {
		O = L
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = al
n:
	if O == 0 {
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
a:
	P = l0 + 88
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = am + -1
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, R, 16891482)
	a = m.M
	goto d
g:
	e = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(b+788)))
	r = 8192
	if uint32(q+r) < uint32(e) {
		v = 0
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if Q != 0 {
		t = 1
		u = q
		goto p
	}
	Fn4007(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b+788)))
	t = base.B2i32(uint32(e) <= uint32(s+r))
	u = s
p:
	v = t & base.B2i32(uint32(u+-16384) <= uint32(e))
o:
	m.G0 = e
	if v == 0 {
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	h = w
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto k
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if G != 0 {
		d = G
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+(F+-1)<<2)))
	d = ae
q:
	H = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if H != -1 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != I {
		goto s
	}
	g = 0
b:
	ag = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+20)))
	J = ag + 1
	if J != 0 {
		goto t
	}
	K = -1
u:
	aj = Fn89(m, l0, D, ah, g, ai, K, E, c)
	a = m.M
	goto f
r:
	g = H + 1
	goto b
s:
	if I == 0 {
		g = n - 0
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l+2708)))
	g = n - af
	goto b
t:
	K = J
	goto u
}
func Fn401(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, c, k, l, E, n, o, p, q, F, G, r, e, H int32
	var I, J, f, K, s, L, t, u, g, N, v, w, O, P, Q, h int32
	var R, x, S, y, z, T, A, U, B, V, C, d, D, W int32
	i = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
	if j == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto e
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G != 0 {
		d = 0
		goto a
	}
	r = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != H {
		f = e
		goto f
	}
	I = Fn64(m, l0)
	a = m.M
	if I < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = J
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if L != 7 {
		t = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	t = s
h:
	u = t
i:
	if u == 0 {
		goto b
	}
	g = Fn238(m, l0)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		goto b
	}
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if w != O {
		h = w
		goto j
	}
	P = Fn64(m, l0)
	a = m.M
	if P < 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Q
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S != v {
		y = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	y = x
l:
	z = y
m:
	if z == 0 {
		goto b
	}
	if g == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T == 0 {
		d = g
		goto a
	}
n:
	A = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if B == A {
		C = A
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = V
o:
	if C == 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	d = 0
a:
	D = l0 + 88
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = W + -1
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, F, 16891482)
	a = m.M
	goto d
e:
	c = m.G0
	k = *(*int32)(unsafe.Add(a, uint32(b+788)))
	l = 8192
	if uint32(k+l) < uint32(c) {
		q = 0
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if E != 0 {
		o = 1
		p = k
		goto r
	}
	Fn4007(m, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b+788)))
	o = base.B2i32(uint32(c) <= uint32(n+l))
	p = n
r:
	q = o & base.B2i32(uint32(p+-16384) <= uint32(c))
q:
	m.G0 = c
	if q == 0 {
		goto d
	}
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = 0
	goto m
}
func Fn403(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, d, h, i, b, e, j, k, C, l, n, o, p, D, q, E int32
	var r, F, s, G, c, t, u, H, I, v, J, w, K, x, y, L int32
	var f, z, N, O, g, A, P int32
	B = m.G0
	d = B - 16
	m.G0 = d
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if E != 0 {
		g = q
		goto c
	}
	r = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Fn165(m, l0)
	a = m.M
	if s == 0 {
		goto d
	}
	G = m.G0
	c = G - 16
	m.G0 = c
	t = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if u == 4000 {
		goto h
	}
	H = Fn5331(m)
	a = m.M
	I = Fn4006(m, H, 1)
	a = m.M
	if I == 0 {
		goto i
	}
h:
	Fn95(m, l0)
	a = m.M
i:
	v = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J != 0 {
		f = v
		goto e
	}
	w = l0 + 8
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Fn70(m, l0, 698)
	a = m.M
	if x == 0 {
		goto f
	}
	y = Fn261(m, l0)
	a = m.M
	if y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	L = Fn96(m, l0, c)
	a = m.M
	f = L
e:
	z = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = N + -1
	m.G0 = c + 16
	O = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if O != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	g = 19666912
c:
	A = l0 + 88
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = P + -1
	m.G0 = d + 16
	return g
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, D, 16891482)
	a = m.M
	goto b
g:
	e = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(e) {
		p = 0
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if C != 0 {
		n = 1
		o = j
		goto k
	}
	Fn4007(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(e) <= uint32(l+k))
	o = l
k:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(e))
j:
	m.G0 = e
	if p == 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	g = q
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	f = v
	goto e
}
func Fn404(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, d, h, i, b, e, j, k, C, l, n, o, p, D, q, E int32
	var r, F, s, G, c, t, u, H, I, v, J, w, K, x, y, L int32
	var f, z, N, O, g, A, P int32
	B = m.G0
	d = B - 16
	m.G0 = d
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if E != 0 {
		g = q
		goto c
	}
	r = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Fn162(m, l0)
	a = m.M
	if s == 0 {
		goto d
	}
	G = m.G0
	c = G - 16
	m.G0 = c
	t = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if u == 4000 {
		goto h
	}
	H = Fn5331(m)
	a = m.M
	I = Fn4006(m, H, 1)
	a = m.M
	if I == 0 {
		goto i
	}
h:
	Fn95(m, l0)
	a = m.M
i:
	v = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J != 0 {
		f = v
		goto e
	}
	w = l0 + 8
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Fn70(m, l0, 698)
	a = m.M
	if x == 0 {
		goto f
	}
	y = Fn261(m, l0)
	a = m.M
	if y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	L = Fn96(m, l0, c)
	a = m.M
	f = L
e:
	z = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = N + -1
	m.G0 = c + 16
	O = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if O != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	g = 19666912
c:
	A = l0 + 88
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = P + -1
	m.G0 = d + 16
	return g
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, D, 16891482)
	a = m.M
	goto b
g:
	e = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(e) {
		p = 0
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if C != 0 {
		n = 1
		o = j
		goto k
	}
	Fn4007(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(e) <= uint32(l+k))
	o = l
k:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(e))
j:
	m.G0 = e
	if p == 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	g = q
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	f = v
	goto e
}
func Fn466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, ar, d, A, f, B, j, C, D, k, E, F, l, G, H, n int32
	var I, J, o, K, L, as, at, N, O, P, au, av, Q, R, aw, p int32
	var ax, q, ay, S, r, az, x, e, T, U, V, W, y, X, Y, Z int32
	var z, aa, ab, aA, g, h, i, aB, aC, ac, s, ad, ae, t, af, ag int32
	var u, ah, ai, v, aj, ak, w, al, am, aD, aE, an, ao, ap, aq int32
	var c int64
	_, _, _ = ar, av, aB
	b = Fn2580(m, 1, 12376)
	a = m.M
	if b != 0 {
		goto q
	}
	ar = Fn4493(m)
	a = m.M
r:
	if b == 0 {
		aq = 0
		goto m
	}
	f = Fn2579(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if B == 0 {
		goto t
	}
	Fn2582(m, B)
	a = m.M
t:
	j = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if j == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	Fn2323(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if k == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if l == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto e
	}
	Fn2323(m, l)
	a = m.M
e:
	n = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if n == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto f
	}
	Fn2323(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if o == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto g
	}
	Fn2323(m, o)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if as != 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if at == 0 {
		goto n
	}
u:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		goto n
	}
	Fn2582(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if O == 0 {
		goto v
	}
	Fn2582(m, O)
	a = m.M
v:
	P = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if P == 0 {
		goto w
	}
	Fn2582(m, P)
	a = m.M
w:
	Fn2582(m, b)
	a = m.M
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = Fn1228(m, au)
	a = m.M
	return 0
m:
	return aq
q:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b+2736))) = d
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 10
	*(*int64)(unsafe.Add(a, uint32(b+452))) = c
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b+448))) = A
	*(*int32)(unsafe.Add(a, uint32(b+48))) = d
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 8
	*(*int64)(unsafe.Add(a, uint32(b+460))) = c
	*(*int32)(unsafe.Add(a, uint32(b+2292))) = d
	*(*int32)(unsafe.Add(a, uint32(b+480))) = d
	*(*int64)(unsafe.Add(a, uint32(b+472))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = d
	*(*int64)(unsafe.Add(a, uint32(b+2284))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2740))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2700))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2692))) = c
	*(*int32)(unsafe.Add(a, uint32(b+2732))) = d
	*(*int64)(unsafe.Add(a, uint32(b+2724))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2716))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b+2752))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b+2812))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2804))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2796))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2788))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2780))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2772))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2764))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2756))) = c
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b+460))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+456))) = l2
	Q = 36
	*(*int32)(unsafe.Add(a, uint32(b+Q))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f + 1024
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	if l2|l3 != 0 {
		goto x
	}
	R = Q
y:
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = R
	if l1 == 0 {
		goto o
	}
	if l1&3 == 0 {
		e = l1
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aw != 0 {
		goto z
	}
	h = l1 - l1
A:
	i = Fn2579(m, h+1)
	a = m.M
	if i != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 15
	aB = Fn4493(m)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b+2700))) = i
	if i != 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if ac == 0 {
		goto E
	}
	Fn2582(m, ac)
	a = m.M
E:
	s = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if s == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		goto h
	}
	Fn2323(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if t == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto i
	}
	Fn2323(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if u == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto j
	}
	Fn2323(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if v == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto k
	}
	Fn2323(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if w == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		goto l
	}
	Fn2323(m, w)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if aD != 0 {
		goto F
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aE == 0 {
		goto p
	}
F:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an == 0 {
		goto p
	}
	Fn2582(m, an)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if ao == 0 {
		goto G
	}
	Fn2582(m, ao)
	a = m.M
G:
	ap = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ap == 0 {
		goto H
	}
	Fn2582(m, ap)
	a = m.M
H:
	Fn2582(m, b)
	a = m.M
	return 0
x:
	R = 35
	goto y
o:
	aq = b
	goto m
b:
	h = g - l1
	goto A
a:
	T = e + -5
	U = e + -4
I:
	V = 4
	W = T + V
	y = U + V
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = y
		goto I
	}
	Z = W
	z = y
J:
	aa = 1
	ab = Z + aa
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aA != 0 {
		Z = ab
		z = z + aa
		goto J
	}
	g = ab
	goto b
z:
	p = l1 + 1
	if p&3 == 0 {
		e = p
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ax == 0 {
		g = p
		goto b
	}
	q = l1 + 2
	if q&3 == 0 {
		e = q
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ay == 0 {
		g = q
		goto b
	}
	S = 3
	r = l1 + S
	if r&S == 0 {
		e = r
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if az == 0 {
		g = r
		goto b
	}
	x = l1 + 4
	if x&3 != 0 {
		g = x
		goto b
	}
	e = x
	goto a
B:
	if h == 0 {
		goto K
	}
	base.MemoryCopy(m, i, l1, h)
K:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(i+h))) = uint8(aC)
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b+2692))) = 2
	goto o
}
func Fn469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, E, d, F, e, G, o, f, H, i, b, p, q, r, s int32
	var j, t, u, v, k, w, x, I, c, g, y, z, J, A, B, h int32
	var C, D, K, L int32
	_ = K
	if l1 == 0 {
		goto c
	}
	l = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if l1&3 == 0 {
		b = l1
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E != 0 {
		goto d
	}
	g = l1 - l1
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g-base.B2i32(0 < g)))))
	z = g + base.B2i32(y != 10)
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	A = J - n
	B = z + A
	h = Fn2581(m, n, B+1)
	a = m.M
	if h != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if C == 0 {
		goto g
	}
	Fn2582(m, C)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 15
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 0
	return -1
c:
	return 0
f:
	D = h + A
	K = Fn9535(m, D, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = 0
	if y == 10 {
		goto h
	}
	L = 10
	*(*uint16)(unsafe.Add(a, uint32(h+B+-1))) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = D + z
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = h
	goto c
b:
	g = c - l1
	goto e
a:
	p = b + -5
	q = b + -4
i:
	r = 4
	s = p + r
	j = q + r
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = j
		goto i
	}
	v = s
	k = j
j:
	w = 1
	x = v + w
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I != 0 {
		v = x
		k = k + w
		goto j
	}
	c = x
	goto b
d:
	d = l1 + 1
	if d&3 == 0 {
		b = d
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if F == 0 {
		c = d
		goto b
	}
	e = l1 + 2
	if e&3 == 0 {
		b = e
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if G == 0 {
		c = e
		goto b
	}
	o = 3
	f = l1 + o
	if f&o == 0 {
		b = f
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if H == 0 {
		c = f
		goto b
	}
	i = l1 + 4
	if i&3 != 0 {
		c = i
		goto b
	}
	b = i
	goto a
}
func Fn475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, aq, d, A, f, B, j, C, D, k, E, F, l, G, H, n int32
	var I, J, o, K, L, ar, as, N, O, P, at, au, Q, av, p, aw int32
	var q, ax, R, r, ay, x, e, S, T, U, V, y, W, X, Y, z int32
	var Z, aa, az, g, h, i, aA, aB, ab, s, ac, ad, t, ae, af, u int32
	var ag, ah, v, ai, aj, w, ak, al, aC, aD, am, an, ao, ap int32
	var c int64
	_, _, _ = aq, au, aA
	b = Fn2580(m, 1, 12376)
	a = m.M
	if b != 0 {
		goto p
	}
	aq = Fn4493(m)
	a = m.M
q:
	if b == 0 {
		return 0
	}
	f = Fn2579(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if B == 0 {
		goto s
	}
	Fn2582(m, B)
	a = m.M
s:
	j = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if j == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	Fn2323(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if k == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if l == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto e
	}
	Fn2323(m, l)
	a = m.M
e:
	n = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if n == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto f
	}
	Fn2323(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if o == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto g
	}
	Fn2323(m, o)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if ar != 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if as == 0 {
		goto m
	}
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		goto m
	}
	Fn2582(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if O == 0 {
		goto u
	}
	Fn2582(m, O)
	a = m.M
u:
	P = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if P == 0 {
		goto v
	}
	Fn2582(m, P)
	a = m.M
v:
	Fn2582(m, b)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	au = Fn1228(m, at)
	a = m.M
	return 0
p:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b+2736))) = d
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 10
	*(*int64)(unsafe.Add(a, uint32(b+452))) = c
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b+448))) = A
	*(*int32)(unsafe.Add(a, uint32(b+48))) = d
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 8
	*(*int64)(unsafe.Add(a, uint32(b+460))) = c
	*(*int32)(unsafe.Add(a, uint32(b+2292))) = d
	*(*int32)(unsafe.Add(a, uint32(b+480))) = d
	*(*int64)(unsafe.Add(a, uint32(b+472))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = d
	*(*int64)(unsafe.Add(a, uint32(b+2284))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2740))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2700))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2692))) = c
	*(*int32)(unsafe.Add(a, uint32(b+2732))) = d
	*(*int64)(unsafe.Add(a, uint32(b+2724))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2716))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b+2752))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b+2812))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2804))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2796))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2788))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2780))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2772))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2764))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2756))) = c
	goto q
r:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f + 1024
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	if l1 == Q {
		goto n
	}
	if l1&3 == 0 {
		e = l1
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if av != 0 {
		goto w
	}
	h = l1 - l1
x:
	i = Fn2579(m, h+1)
	a = m.M
	if i != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 15
	aA = Fn4493(m)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b+2700))) = i
	if i != 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if ab == 0 {
		goto A
	}
	Fn2582(m, ab)
	a = m.M
A:
	s = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if s == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto h
	}
	Fn2323(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if t == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto i
	}
	Fn2323(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if u == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto j
	}
	Fn2323(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if v == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto k
	}
	Fn2323(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if w == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto l
	}
	Fn2323(m, w)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if aC != 0 {
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aD == 0 {
		goto o
	}
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am == 0 {
		goto o
	}
	Fn2582(m, am)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if an == 0 {
		goto C
	}
	Fn2582(m, an)
	a = m.M
C:
	ao = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ao == 0 {
		goto D
	}
	Fn2582(m, ao)
	a = m.M
D:
	Fn2582(m, b)
	a = m.M
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = 41
	*(*int32)(unsafe.Add(a, uint32(b+2692))) = 2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b+2724))) = l0
	return b
b:
	h = g - l1
	goto x
a:
	S = e + -5
	T = e + -4
F:
	U = 4
	V = S + U
	y = T + U
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = y
		goto F
	}
	Y = V
	z = y
G:
	Z = 1
	aa = Y + Z
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if az != 0 {
		Y = aa
		z = z + Z
		goto G
	}
	g = aa
	goto b
w:
	p = l1 + 1
	if p&3 == 0 {
		e = p
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aw == 0 {
		g = p
		goto b
	}
	q = l1 + 2
	if q&3 == 0 {
		e = q
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ax == 0 {
		g = q
		goto b
	}
	R = 3
	r = l1 + R
	if r&R == 0 {
		e = r
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ay == 0 {
		g = r
		goto b
	}
	x = l1 + 4
	if x&3 != 0 {
		g = x
		goto b
	}
	e = x
	goto a
y:
	if h == 0 {
		goto H
	}
	base.MemoryCopy(m, i, l1, h)
H:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(i+h))) = uint8(aB)
	goto z
}
func Fn518(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, t, c, u, h, i, j, v, k, w, l, e, n, o, f, d int32
	var x, p, q, r, s, b int32
	g = 0
	t = m.G0
	c = t - 48
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(u+80)))
	if h == g {
		b = g
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		if i == 0 {
			b = g
		} else {
			j = 0
			v = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+4, j)
			a = m.M
			if v != -1 {
				f = 1
				d = *(*int32)(unsafe.Add(a, uint32(c)+8))
				if d == 0 {
					b = f
				} else {
					x = *(*int32)(unsafe.Add(a, uint32(d+4)))
					p = *(*int32)(unsafe.Add(a, uint32(x+80)))
					if p == 0 {
					} else {
						q = *(*int32)(unsafe.Add(a, uint32(p+4)))
						if q == 0 {
						} else {
							m.T0[q].(func(*base.Module, int32, int32))(m, d, c+4)
							a = m.M
						}
					}
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
					r = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < r {
						b = f
					} else {
						s = r + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = s
						if s != 0 {
							b = f
						} else {
							Fn2323(m, d)
							a = m.M
							b = f
						}
					}
				}
			} else {
				k = 0
				w = *(*int32)(unsafe.Add(a, _consts[4]))
				l = w + 88
				e = *(*int32)(unsafe.Add(a, uint32(l)))
				*(*int32)(unsafe.Add(a, uint32(l))) = k
				if e == k {
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < n {
					} else {
						o = n + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = o
						if o != 0 {
						} else {
							Fn2323(m, e)
							a = m.M
						}
					}
				}
				b = j
			}
		}
	}
	m.G0 = c + 48
	return b
}
func Fn626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, g, t, u, v, h, e, f, i, w, x, j, k, y int32
	var z, A, l, n, o, d, p, q, b int32
	_ = v
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(s+112)))
	if g != 0 {
		h = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l1))) = h
		if h == 0 {
			e = 0
			f = *(*int32)(unsafe.Add(a, _consts[4]))
			i = *(*int32)(unsafe.Add(a, uint32(f+88)))
			if i == e {
				b = e
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(i+4)))
				if w == 0 {
					b = e
				} else {
					x = 0
					j = *(*int32)(unsafe.Add(a, _consts[9]))
					k = *(*int32)(unsafe.Add(a, uint32(f+88)))
					if k != 0 {
						z = *(*int32)(unsafe.Add(a, uint32(k+4)))
						A = Fn4470(m, z, j)
						a = m.M
						l = A
					} else {
						y = Fn4470(m, 0, j)
						a = m.M
						l = y
					}
					if l != 0 {
						n = 0
						o = f + 88
						d = *(*int32)(unsafe.Add(a, uint32(o)))
						*(*int32)(unsafe.Add(a, uint32(o))) = n
						if d == n {
						} else {
							p = *(*int32)(unsafe.Add(a, uint32(d)))
							if 1073741823 < p {
							} else {
								q = p + -1
								*(*int32)(unsafe.Add(a, uint32(d))) = q
								if q != 0 {
								} else {
									Fn2323(m, d)
									a = m.M
								}
							}
						}
						b = x
					} else {
						b = -1
					}
				}
			}
		} else {
			b = 1
		}
	} else {
		t = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = t
		*(*int32)(unsafe.Add(a, uint32(c))) = l0
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		v = Fn4454(m, u, 17030150, c)
		a = m.M
		b = -1
	}
	m.G0 = c + 16
	return b
}
func Fn658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, f, ai, z, g, A, aj, B, C, D, ak, al, am, an, E, j int32
	var F, G, b, H, ao, I, ap, J, K, aq, L, r, N, O, ar, P int32
	var as, Q, at, R, au, S, av, k, T, U, l, aw, n, V, W, o int32
	var ax, p, X, Y, Z, q, ay, aa, e, c, d, az, s, w, aA, ab int32
	var ac, ad, x, y, t, h, i, u, ae, aB, af, ag, v int32
	ah = m.G0
	f = ah - 48
	m.G0 = f
	ai = m.G0
	z = ai - 16
	m.G0 = z
	g = Fn509(m, l2)
	a = m.M
	if g != 0 {
		goto l
	}
	b = -1
d:
	m.G0 = z + 16
	if b != -1 {
		goto m
	}
	H = 0
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(ao+88)))
	if I == H {
		J = H
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ap
n:
	if J == 0 {
		goto h
	}
	K = 0
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	L = aq + 88
	r = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if r == K {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	if O != 0 {
		goto e
	}
	Fn2323(m, r)
	a = m.M
e:
	ar = Fn524(m, l2, f+4, 0)
	a = m.M
	if ar != 0 {
		v = -1
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P != 0 {
		goto o
	}
	R = 1
p:
	Fn519(m, f+4)
	a = m.M
	v = R
f:
	m.G0 = f + 48
	return v
q:
	S = 0
	if l0&3 == S {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if av != b&255 {
		goto r
	}
	h = l0
	i = l1
b:
	u = h
	ae = i
s:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aB != b&255 {
		goto t
	}
	ag = u
u:
	v = base.B2i32(ag != 0)
	goto f
h:
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, au, 17018645)
	a = m.M
	v = -1
	goto f
m:
	if uint32(b) < 256 {
		goto q
	}
	goto h
l:
	A = Fn1792(m, g)
	a = m.M
	if A != -1 {
		j = A
		goto j
	}
	aj = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if C == aj {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if D == 0 {
		goto g
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	am = Fn4470(m, D, al)
	a = m.M
	if am == ak {
		goto g
	}
	Fn4460(m, B)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if an&3 == 2 {
		goto v
	}
	E = 2147483647
w:
	j = E
j:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		b = j
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		b = j
		goto d
	}
	Fn2323(m, g)
	a = m.M
	b = j
	goto d
g:
	j = -1
	goto j
v:
	E = -2147483648
	goto w
o:
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = -1
	at = Fn653(m, l0, l1, as, P, Q, 1)
	a = m.M
	R = int32(uint32(at^Q) >> 31)
	goto p
c:
	ag = 0
	goto u
a:
	if e == 0 {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if az == b&255 {
		y = c
		t = d
		goto k
	}
	if uint32(d) < 4 {
		y = c
		t = d
		goto k
	}
	s = c
	w = d
x:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	ab = aA ^ b&255*16843009
	ac = -2139062144
	if (16843008-ab|ab)&ac != ac {
		h = s
		i = w
		goto b
	}
	ad = s + 4
	x = w + -4
	if 3 < uint32(x) {
		s = ad
		w = x
		goto x
	}
	y = ad
	t = x
k:
	if t == 0 {
		goto c
	}
	h = y
	i = t
	goto b
i:
	e = base.B2i32(l1 != S)
	c = l0
	d = l1
	goto a
r:
	k = l1 + -1
	T = 0
	U = base.B2i32(k != T)
	l = l0 + 1
	if l&3 == T {
		e = U
		c = l
		d = k
		goto a
	}
	if k == 0 {
		e = U
		c = l
		d = k
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aw == b&255 {
		h = l
		i = k
		goto b
	}
	n = l1 + -2
	V = 0
	W = base.B2i32(n != V)
	o = l0 + 2
	if o&3 == V {
		e = W
		c = o
		d = n
		goto a
	}
	if n == 0 {
		e = W
		c = o
		d = n
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ax == b&255 {
		h = o
		i = n
		goto b
	}
	p = l1 + -3
	X = 0
	Y = base.B2i32(p != X)
	Z = 3
	q = l0 + Z
	if q&Z == X {
		e = Y
		c = q
		d = p
		goto a
	}
	if p == 0 {
		e = Y
		c = q
		d = p
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ay == b&255 {
		h = q
		i = p
		goto b
	}
	aa = l1 + -4
	e = base.B2i32(aa != 0)
	c = l0 + 4
	d = aa
	goto a
t:
	af = ae + -1
	if af != 0 {
		u = u + 1
		ae = af
		goto s
	}
	goto c
	goto c
}
func Fn670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, t, c, f, u, g, h, i, d, j, k int32
	var l, e, n, v int32
	if !(-1 < l1) {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, p, 16883941)
		a = m.M
		return o
	}
	b = Fn2328(m, 19573120)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	if -1 < l1 {
		goto c
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, r, 16883995)
	a = m.M
	d = q
a:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = d
	if d != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j <= 1073741823 {
		goto e
	}
	return 0
c:
	if l1 == 0 {
		d = 19690960
		goto a
	}
	if !(uint32(l1) < 2147483631) {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, t, 16905618)
		a = m.M
		d = s
		goto a
	}
	c = Fn2589(m, l1+17)
	a = m.M
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < f {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = f + 1
g:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l1+16))) = uint8(u)
	h = c
h:
	i = h
i:
	d = i
	goto a
f:
	g = Fn4493(m)
	a = m.M
	if g != 0 {
		h = g
		goto h
	}
	i = 0
	goto i
d:
	l = 16
	e = d + l
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	*(*int32)(unsafe.Add(a, uint32(b+l))) = e
	n = 8
	v = *(*int32)(unsafe.Add(a, uint32(d+n)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(b+n))) = l1
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	base.MemoryCopy(m, e, l0, l1)
b:
	return b
e:
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		return 0
	}
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn678(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, k, B, C, D, l, d, j, E, n, o, g, p, q, h int32
	var r, s, t, F, u, v, w, G, H, e, I, c, x, J, K, i int32
	var y, z, f int32
	A = m.G0
	b = A - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if k != 0 {
		goto e
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return f
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(F+12)))
	v = Fn9547(m, u, 46)
	a = m.M
	if v != 0 {
		goto f
	}
	w = u
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = Fn799(m, G, H, 1, 16780998)
	a = m.M
	if e != 0 {
		goto h
	}
	f = 0
	goto a
i:
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13])))
	if C == 0 {
		goto c
	}
	D = 0
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	d = Fn3310(m, 16912778)
	a = m.M
	if d != 0 {
		goto j
	}
	t = -1
k:
	if t != 0 {
		f = D
		goto a
	}
	goto c
e:
	B = *(*int32)(unsafe.Add(a, uint32(k+8)))
	goto i
j:
	j = 0
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	if l != 0 {
		goto l
	}
	n = E
m:
	o = 0
	g = Fn3700(m, d, n, 1, o, o)
	a = m.M
	if g != 0 {
		goto n
	}
	h = -1
b:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	t = h
	goto k
n:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		h = j
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		h = j
		goto b
	}
	Fn2323(m, g)
	a = m.M
	h = j
	goto b
l:
	n = l
	goto m
f:
	w = v + 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	I = m.G0
	c = I - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	x = c + 12
	Fn3245(m, x)
	a = m.M
	J = Fn3325(m, x, 17017149, b)
	a = m.M
	if -1 < J {
		goto o
	}
	Fn3249(m, c+12)
	a = m.M
	i = 0
p:
	m.G0 = c + 48
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		f = i
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		f = i
		goto a
	}
	Fn2323(m, e)
	a = m.M
	f = i
	goto a
o:
	K = Fn3264(m, c+12)
	a = m.M
	i = K
	goto p
}
func Fn680(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, e, f, n, o, p, g, q, H, r, h, i, I, J, s int32
	var c, K, L, N, t, u, j, v, w, O, P, x, y, b, z, Q int32
	var A, B, C, D, E, k, F, R, G, S int32
	_, _ = I, N
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19573120 {
		goto d
	}
	l = 19573120
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto e
	}
	f = d
f:
	if f != l {
		goto g
	}
	i = 1
b:
	if i == 0 {
		I = 0
		J = m.G0
		s = 16
		c = J - s
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c))) = 16937400
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3185
		K = *(*int32)(unsafe.Add(a, _consts[4]))
		L = *(*int32)(unsafe.Add(a, _consts[12]))
		N = Fn4459(m, K, L, 16855515, c)
		a = m.M
		m.G0 = c + s
		return 0
	}
d:
	t = 19573408
	u = 0
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	if j&4 == u {
		y = v
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	O = *(*int32)(unsafe.Add(a, uint32(w+16)))
	P = *(*int32)(unsafe.Add(a, uint32(w+12)))
	x = O + P
	y = v + x<<2 + (x+3)&-4 + 4
h:
	b = Fn4589(m, y, (int32(uint32(j)>>14)&1+base.B2i32(j&24 != u))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = t
	z = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < z {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = z + 1
i:
	Fn2386(m, b)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if Q&4 == 0 {
		goto c
	}
	Fn2054(m, b, t)
	a = m.M
c:
	if b != 0 {
		goto j
	}
	return 0
a:
	i = h
	goto b
e:
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if p < 1 {
		h = o
		goto a
	}
	g = e + 16
	q = p
k:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H == l {
		goto l
	}
	r = q + -1
	if r == 0 {
		h = o
		goto a
	}
	g = g + 4
	q = r
	goto k
m:
	h = 0
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if n != 0 {
		f = n
		goto f
	}
	goto m
l:
	i = 1
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < A {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = A + 1
n:
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	F = b + -4
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | R&3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
	G = B + 3824
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	return b
}
func Fn771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, b, i, j, d, k int32
	if l0 != 0 {
		if uint32(l0) < 2147483631 {
			c = l0 + 17
			if l1 == 0 {
				h = Fn2589(m, c)
				a = m.M
				b = h
			} else {
				g = Fn2590(m, 1, c)
				a = m.M
				b = g
			}
			if b != 0 {
				*(*int32)(unsafe.Add(a, uint32(b+4))) = 19575216
				d = *(*int32)(unsafe.Add(a, _consts[11]))
				if 1073741823 < d {
				} else {
					*(*int32)(unsafe.Add(a, _consts[11])) = d + 1
				}
				Fn2386(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
				*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
				if l1 != 0 {
				} else {
					k = 0
					*(*uint8)(unsafe.Add(a, uint32(b+l0+16))) = uint8(k)
				}
				return b
			}
			i = *(*int32)(unsafe.Add(a, _consts[4]))
			j = Fn1228(m, i)
			a = m.M
			return j
		}
		e = 0
		f = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, f, 16905618)
		a = m.M
		return e
	}
	return 19690960
}
func Fn772(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, f, A, g, B, n, h, C, i, c, o, p, q, r, j, s int32
	var t, u, k, v, w, D, e, d, E, F, G, b, H, I, x, y int32
	var l int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 0 {
		goto d
	}
	d = l0 - l0
e:
	if !(uint32(d) < 2147483631) {
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, F, 16876307)
		a = m.M
		return E
	}
	switch d {
	case 0:
		l = 19690960
		goto c
	case 1:
		goto f
	default:
	}
	b = Fn2589(m, d+17)
	a = m.M
	if b != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = Fn1228(m, H)
	a = m.M
	return I
b:
	d = e - l0
	goto e
a:
	o = c + -5
	p = c + -4
h:
	q = 4
	r = o + q
	j = p + q
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = j
		goto h
	}
	u = r
	k = j
i:
	v = 1
	w = u + v
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if D != 0 {
		u = w
		k = k + v
		goto i
	}
	e = w
	goto b
d:
	f = l0 + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A == 0 {
		e = f
		goto b
	}
	g = l0 + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B == 0 {
		e = g
		goto b
	}
	n = 3
	h = l0 + n
	if h&n == 0 {
		c = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C == 0 {
		e = h
		goto b
	}
	i = l0 + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	c = i
	goto a
c:
	return l
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	return G*24 + 19690980
g:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19575216
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = x + 1
j:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	y = d + 1
	if y == 0 {
		l = b
		goto c
	}
	base.MemoryCopy(m, b+16, l0, y)
	l = b
	goto c
}
func Fn794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, f, C, D, o, d, E, F, G, p, H, I, J, K, b, L int32
	var q, N, g, O, h, P, i, Q, j, c, r, s, t, u, k, v int32
	var w, x, l, y, z, R, e, A, S, T, n int32
	_, _, _ = C, G, K
	B = m.G0
	f = B - 16
	m.G0 = f
	if l1 != 0 {
		goto e
	}
	C = 0
	D = m.G0
	o = 16
	d = D - o
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16937540
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1352
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	G = Fn4459(m, E, F, 16855515, d)
	a = m.M
	m.G0 = d + o
c:
	n = -1
d:
	m.G0 = f + 16
	return n
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if H&8 == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(p+12)))
		*(*int32)(unsafe.Add(a, uint32(f))) = I
		J = *(*int32)(unsafe.Add(a, _consts[0]))
		K = Fn4454(m, J, 16920993, f)
		a = m.M
		goto c
	}
	b = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if l2 != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = L
		n = 0
		goto d
	}
	q = 0
	if b&3 == q {
		c = b
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if N != 0 {
		goto f
	}
	A = b - b
g:
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if A == S {
		n = q
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, T, 16888779)
	a = m.M
	goto c
b:
	A = e - b
	goto g
a:
	r = c + -5
	s = c + -4
h:
	t = 4
	u = r + t
	k = s + t
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = k
		goto h
	}
	x = u
	l = k
i:
	y = 1
	z = x + y
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if R != 0 {
		x = z
		l = l + y
		goto i
	}
	e = z
	goto b
f:
	g = l0 + 17
	if g&3 == 0 {
		c = g
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if O == 0 {
		e = g
		goto b
	}
	h = l0 + 18
	if h&3 == 0 {
		c = h
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if P == 0 {
		e = h
		goto b
	}
	i = l0 + 19
	if i&3 == 0 {
		c = i
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Q == 0 {
		e = i
		goto b
	}
	j = l0 + 20
	if j&3 != 0 {
		e = j
		goto b
	}
	c = j
	goto a
}
func Fn811(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, x, y, f, c, z, A, B, g, h, d, i, j, C, D int32
	var k, l, b, n, E, o, p, q, r, s, e, t, F, u, G int32
	_, _ = x, B
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&8 != 0 {
		g = 19575504
		h = 0
		d = *(*int32)(unsafe.Add(a, _consts[21]))
		i = *(*int32)(unsafe.Add(a, _consts[22]))
		if d&4 == h {
			l = i
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[23]))
			C = *(*int32)(unsafe.Add(a, uint32(j+16)))
			D = *(*int32)(unsafe.Add(a, uint32(j+12)))
			k = C + D
			l = i + k<<2 + (k+3)&-4 + 4
		}
		b = Fn4589(m, l, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != h))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = g
			n = *(*int32)(unsafe.Add(a, _consts[24]))
			if 1073741823 < n {
			} else {
				*(*int32)(unsafe.Add(a, _consts[24])) = n + 1
			}
			Fn2386(m, b)
			a = m.M
			E = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
			if E&4 == 0 {
			} else {
				Fn2054(m, b, g)
				a = m.M
			}
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
			o = *(*int32)(unsafe.Add(a, uint32(l0)))
			if 1073741823 < o {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
			}
			p = *(*int32)(unsafe.Add(a, _consts[20]))
			q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
			r = q + 4
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			e = b + -8
			*(*int32)(unsafe.Add(a, uint32(s))) = e
			t = b + -4
			F = *(*int32)(unsafe.Add(a, uint32(t)))
			*(*int32)(unsafe.Add(a, uint32(t))) = s | F&3
			*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
			u = p + 3824
			G = *(*int32)(unsafe.Add(a, uint32(u)))
			*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
			*(*int32)(unsafe.Add(a, uint32(e))) = q
			*(*int32)(unsafe.Add(a, uint32(r))) = e
			return b
		}
		return 0
	}
	x = 0
	y = m.G0
	f = 16
	c = y - f
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16937540
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3632
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = Fn4459(m, z, A, 16855515, c)
	a = m.M
	m.G0 = c + f
	return 0
}
func Fn900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, l, O, P, q, Q, r, R, b, s, S, d, t, T, U, V int32
	var W, X, Y, n, u, v, w, x, i, y, z, A, B, Z, aa, ab int32
	var ac, C, D, ad, c, ae, j, af, ag, ah, ai, aj, E, ak, F, al int32
	var am, G, an, g, H, ao, e, k, ap, o, I, aq, ar, as, J, K int32
	var p, L, at, au, f, N int32
	_, _, _, _, _, _, _, _ = Y, ac, aj, an, aq, ar, at, au
	h = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if O&8 == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l+28)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	if q != 0 {
		Q = Fn898(m, l0, q, l1, l2, l3)
		a = m.M
		m.G0 = h
		return Q
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(l+64)))
	if r != 0 {
		goto j
	}
	R = m.G0
	b = R - 32
	m.G0 = b
	s = l1 + 4
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if S != 19619052 {
		goto b
	}
	d = Fn2268(m, l1)
	a = m.M
	if d != 0 {
		goto k
	}
	Fn4460(m, l0)
	a = m.M
b:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = Fn4459(m, l0, ab, 16904090, b)
	a = m.M
c:
	m.G0 = b + 32
	m.G0 = h
	return 0
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(C) <= uint32(h) {
		goto e
	}
	if uint32(h) < uint32(C+-16384) {
		goto e
	}
	D = 16796784
	ad = m.G0
	c = ad - 112
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(c) < uint32(ae) {
		goto l
	}
	j = l0 + 44
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af != 0 {
		F = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	ah = base.I32_div_s(ag-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[25]))
	aj = Fn4459(m, l0, ai, 16832682, c+16)
	a = m.M
	E = -1
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + E
	F = E
m:
	m.G0 = c + 112
	if F != 0 {
		N = 0
		goto n
	}
e:
	g = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	H = 0
	ao = m.G0
	e = ao - 64
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if g != 0 {
		goto o
	}
	if k == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ap != 0 {
		f = 0
		goto a
	}
p:
	o = 0
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	if l1 == o {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	aq = Fn4459(m, l0, I, 16854222, e+16)
	a = m.M
	f = o
a:
	m.G0 = e + 64
	N = f
n:
	m.G0 = h
	return N
k:
	t = Fn2340(m, l1, d, b+28)
	a = m.M
	if -1 < t {
		goto r
	}
	Fn4460(m, l0)
	a = m.M
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
	goto b
r:
	if t == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = Fn2373(m, T)
	a = m.M
	if U == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = Fn4459(m, l0, X, 16977571, b+16)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	if v != 0 {
		goto g
	}
	Fn2323(m, n)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
	goto c
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	am = base.I32_div_s(al-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	G = c + 32
	an = Fn9512(m, G, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if k == 0 {
		f = g
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if as == 0 {
		f = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto h
	}
	Fn2323(m, g)
	a = m.M
h:
	p = 0
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	if l1 == p {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l1
	at = Fn4489(m, l0, L, 16794399, e+48)
	a = m.M
	f = p
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	ar = Fn4459(m, l0, I, 16854176, e)
	a = m.M
	f = o
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
	au = Fn4489(m, l0, L, 16794356, e+32)
	a = m.M
	f = p
	goto a
}
func Fn936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, b, n, c, d, e, f, g, o, h, p int32
	if l0 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i != 19576388 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, k, 16797640)
	a = m.M
	return -1
b:
	if l1 == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, l, 16872929)
	a = m.M
	return -1
d:
	b = l0 + -8
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[20]))
	d = *(*int32)(unsafe.Add(a, uint32(c+3836)))
	e = d + 4
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	g = l0 + -4
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f | o&3
	h = c + 3824
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = b
e:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = l1
	return 0
}
func Fn992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aS, b, aT, R, s, S, f, t, T, u, U, V, W, d, X, g int32
	var h, aU, aV, Y, aW, aX, v, Z, aa, ab, ac, ad, w, ae, x, af int32
	var aY, ag, ah, i, aZ, ai, a0, a1, aj, ak, al, a2, y, am, an, a3 int32
	var z, a4, A, ao, j, c, a5, ap, aq, B, C, ar, as, at, D, au int32
	var av, aw, k, a6, ax, a7, ay, a8, az, l, E, n, a9, o, F, G int32
	var aA, aB, p, aC, e, H, aD, I, aE, aF, aG, aH, J, aI, K, aJ int32
	var aK, L, aL, aM, aN, q, ba, aO, N, aP, aQ, O, bb, P, aR, bc int32
	var Q, r int32
	aS = m.G0
	b = aS - 32
	m.G0 = b
	if -1 < l1 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	r = aT
a:
	m.G0 = b + 32
	return r
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if R == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(R+68)))
	if s == 0 {
		goto d
	}
	S = 2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = s + int32(uint32(l1)>>1)*f
	T = t + S
	u = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32(f) < 3 {
		i = u
		goto e
	}
	U = f + -2
	V = 3
	W = U & V
	if uint32((f+-3)&255) < uint32(V) {
		ab = T
		ac = u
		ad = S
		goto j
	}
	d = 32
	X = u
	g = 0
k:
	h = t + g
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	Y = 4
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h+Y))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	v = int32(int64(aU<<(uint(d)%32)) | int64(int32(int64(aV<<(uint(d+-8)%32))|int64(int32(int64(aW<<(uint(d+-16)%32))|int64(int32(int64(aX<<(uint(d+-24)%32))|int64(X))))))))
	Z = g + Y
	if U&-4 != Z {
		d = d + 32
		X = v
		g = Z
		goto k
	}
	if W == 0 {
		i = v
		goto e
	}
	aa = g + 6
	ab = aa + t
	ac = v
	ad = aa
j:
	w = ab + 1
	ae = ac
	x = ad<<3 + -8
	af = W
l:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ag = int32(int64(aY<<(uint(x)%32)) | int64(ae))
	ah = af + -1
	if ah != 0 {
		w = w + 1
		ae = ag
		x = x + 8
		af = ah
		goto l
	}
	i = ag
e:
	if i != 0 {
		goto m
	}
	ai = -1
n:
	r = ai
	goto a
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a0<<1 <= l1 {
		r = -1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1
	aj = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	ak = aj + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	al = 8
	a2 = *(*int32)(unsafe.Add(a, uint32(aj+al)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak + a2
	y = b + al
	am = b + 12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an <= l1 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	G = a3
p:
	if G <= l1 {
		goto q
	}
	aA = b + 24
	aB = b + 20
	p = G
r:
	if 1 <= p {
		goto s
	}
	Q = -1
f:
	r = Q
	goto a
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	ai = i + aZ + -2
	goto n
q:
	bc = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Q = bc
	goto f
g:
	Q = aR
	goto f
o:
	z = b + 24
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ao = b + 20
	j = an
	c = a4
t:
	if uint32(A) <= uint32(c) {
		aR = -1
		goto g
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch int32(uint32(a5)>>3)&15 + -11 {
	case 0:
		k = 1
		goto b
	case 1:
		goto u
	case 2, 3:
		goto v
	default:
	}
	k = 0
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ax = a6 + k
	*(*int32)(unsafe.Add(a, uint32(ao))) = ax
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	if uint32(a7) < 248 {
		goto w
	}
	ay = -1
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ay
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	az = 1
	l = c + az
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	E = a8<<(uint(az)%32)&14 + j + 2
	*(*int32)(unsafe.Add(a, uint32(am))) = E
	if uint32(A) <= uint32(l) {
		F = l
		goto h
	}
	n = l
y:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if a9 <= -1 {
		F = n
		goto h
	}
	o = n + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	if uint32(o) < uint32(A) {
		n = o
		goto y
	}
	F = o
h:
	if E <= l1 {
		j = E
		c = F
		goto t
	}
	G = j
	goto p
u:
	k = 2
	goto b
v:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aq = ap & 63
	if ap&64 == 0 {
		D = aq
		goto z
	}
	B = 6
	C = c + 2
	ar = aq
A:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	at = int32(int64(as&63<<(uint(B)%32)) | int64(ar))
	if as&64 != 0 {
		B = B + 6
		C = C + 1
		ar = at
		goto A
	}
	D = at
z:
	au = 1
	av = int32(uint32(D) >> (uint(au) % 32))
	if D&au != 0 {
		goto B
	}
	aw = av
C:
	k = aw
	goto b
B:
	aw = 0 - av
	goto C
w:
	ay = ax
	goto x
D:
	aR = P
	goto g
s:
	aC = *(*int32)(unsafe.Add(a, uint32(aA)))
	e = aC + 1
	H = aC + -2
E:
	aD = e + -2
	*(*int32)(unsafe.Add(a, uint32(aA))) = aD
	I = -1
	aE = e + I
	aF = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	if I < aF {
		e = aE
		H = H + I
		goto E
	}
	switch int32(uint32(aF)>>3)&15 + -11 {
	case 0:
		q = -1
		goto c
	case 1:
		goto F
	case 2, 3:
		goto G
	default:
	}
	q = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = p
	ba = *(*int32)(unsafe.Add(a, uint32(aB)))
	aO = ba + q
	*(*int32)(unsafe.Add(a, uint32(aB))) = aO
	N = H
H:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aQ = -1
	if aQ < aP {
		N = N + aQ
		goto H
	}
	O = p - aP<<1&14 + -2
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e+-3))))
	if uint32(bb) < 248 {
		goto I
	}
	P = -1
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = P
	if l1 < O {
		p = O
		goto r
	}
	goto D
F:
	q = -2
	goto c
G:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aH = aG & 63
	if aG&64 == 0 {
		L = aH
		goto K
	}
	J = e
	aI = aH
	K = 6
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aK = int32(int64(aJ&63<<(uint(K)%32)) | int64(aI))
	if aJ&64 != 0 {
		J = J + 1
		aI = aK
		K = K + 6
		goto L
	}
	L = aK
K:
	aL = 1
	aM = int32(uint32(L) >> (uint(aL) % 32))
	if L&aL != 0 {
		goto M
	}
	aN = 0 - aM
N:
	q = aN
	goto c
M:
	aN = aM
	goto N
I:
	P = aO
	goto J
}
func Fn1058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, d, e, j, k, l, f, n, u, o, g, h, b, p, q int32
	var r, v, s, w, t int32
	var x, y int64
	var z, A, B float64
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 19579228 {
		goto d
	}
	i = 19579228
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
	x = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	return
h:
	b = Fn1056(m, l1)
	a = m.M
	if b == 0 {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(b+16)))
	A = *(*float64)(unsafe.Add(a, uint32(b+8)))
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
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	return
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
j:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == i {
		goto k
	}
	o = n + -1
	if o == 0 {
		g = k
		goto a
	}
	f = f + 4
	n = o
	goto j
l:
	g = 0
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto f
	}
	goto l
k:
	h = 1
	goto b
i:
	r = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if s == r {
		t = r
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = w
m:
	if t != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
		return
	}
	B = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	return
}
func Fn1073(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, N, O, P, l, p, Q, R, n, S, w, h, x int32
	var q, r, y, e, f, g, b, z, A, c, d, s, B, C, D, E float64
	var i, t, F, j, u, G, k, o float64
	var v, H, I, J int64
	_ = L
	K = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = K
	q = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	r = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(r)<<1) {
		goto f
	}
	if uint64(base.I64_reinterpret_f64(q)<<1) <= 18437736874454810623 {
		goto g
	}
f:
	y = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(base.F64_abs(r), y) != 0 {
		o = y
		goto a
	}
	if base.F64_ne(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		o = math.Float64frombits(uint64(0x7ff8000000000000))
		goto a
	}
	o = math.Float64frombits(uint64(0x7ff0000000000000))
a:
	P = 0
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	if p == P {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29]))) = R + -1
	h = p
c:
	Fn2386(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = o
	x = h
i:
	return x
g:
	e = base.F64_abs(r)
	f = base.F64_abs(q)
	L = base.B2i32(uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)))
	if uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)) {
		goto j
	}
	g = f
k:
	v = base.I64_reinterpret_f64(g)
	H = int64(uint64(v) >> 52)
	if H == 2047 {
		G = g
		goto d
	}
	if uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)) {
		goto l
	}
	b = e
m:
	if base.B2i32(v == 0) == 0 {
		goto n
	}
	k = b
b:
	if uint64(base.I64_reinterpret_f64(k)<<1) < 18437736874454810624 {
		o = k
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = 68
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, O, 16905819)
	a = m.M
	return N
d:
	k = G
	goto b
j:
	g = e
	goto k
l:
	b = f
	goto m
n:
	I = base.I64_reinterpret_f64(b)
	J = int64(uint64(I) >> 52)
	if J == 2047 {
		k = b
		goto b
	}
	if !(base.I32_wrap_i64(J)-base.I32_wrap_i64(H) < 65) {
		k = base.F64_add(e, f)
		goto b
	}
	if uint64(I) < 6908521828386340864 {
		goto o
	}
	z = float64(1.90109156629516e-211)
	c = base.F64_mul(g, z)
	d = base.F64_mul(b, z)
	s = float64(5.260135901548374e+210)
e:
	B = base.F64_mul(d, d)
	C = base.F64_mul(c, c)
	D = float64(1.34217729e+08)
	E = base.F64_mul(c, D)
	i = base.F64_add(E, base.F64_sub(c, E))
	t = base.F64_sub(c, i)
	F = base.F64_mul(d, D)
	j = base.F64_add(F, base.F64_sub(d, F))
	u = base.F64_sub(d, j)
	G = base.F64_mul(s, base.F64_sqrt(base.F64_add(B, base.F64_add(C, base.F64_add(base.F64_add(base.F64_mul(t, t), base.F64_add(base.F64_mul(base.F64_add(i, i), t), base.F64_sub(base.F64_mul(i, i), C))), base.F64_add(base.F64_mul(u, u), base.F64_add(base.F64_mul(base.F64_add(j, j), u), base.F64_sub(base.F64_mul(j, j), B))))))))
	goto d
o:
	if 2580562586483294207 < uint64(v) {
		c = g
		d = b
		s = float64(1)
		goto e
	}
	A = float64(5.260135901548374e+210)
	c = base.F64_mul(g, A)
	d = base.F64_mul(b, A)
	s = float64(1.90109156629516e-211)
	goto e
h:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		S = Fn4493(m)
		a = m.M
		x = S
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19603868
	w = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < w {
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = w + 1
	h = n
	goto c
}
func Fn1082(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, b, e, q, r, f, g, s, c, h, t, u, i, j, v, k int32
	var w, d, l, x, y, n, o int32
	p = m.G0
	b = p - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(e+4)))
		r = *(*int32)(unsafe.Add(a, uint32(q+84)))
		f = r << 3 >> 31 & e
	} else {
		f = 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 19638760 {
		j = 12
		v = *(*int32)(unsafe.Add(a, uint32(g+j)))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16977880
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16920322
		k = b + 16
		w = m.G0
		d = w - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		l = d + j
		Fn3245(m, l)
		a = m.M
		x = Fn3325(m, l, 16978033, k)
		a = m.M
		if -1 < x {
			y = Fn3264(m, d+12)
			a = m.M
			n = y
		} else {
			Fn3249(m, d+12)
			a = m.M
			n = 0
		}
		m.G0 = d + 48
		o = n
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16977880
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = 16920322
		s = m.G0
		c = s - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		h = c + 12
		Fn3245(m, h)
		a = m.M
		t = Fn3325(m, h, 16980036, b)
		a = m.M
		if -1 < t {
			u = Fn3264(m, c+12)
			a = m.M
			i = u
		} else {
			Fn3249(m, c+12)
			a = m.M
			i = 0
		}
		m.G0 = c + 48
		o = i
	}
	m.G0 = b + 32
	return o
}
func Fn1087(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, b, e, q, r, f, g, s, c, h, t, u, i, j, v, k int32
	var w, d, l, x, y, n, o int32
	p = m.G0
	b = p - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(e+4)))
		r = *(*int32)(unsafe.Add(a, uint32(q+84)))
		f = r << 3 >> 31 & e
	} else {
		f = 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 19638760 {
		j = 12
		v = *(*int32)(unsafe.Add(a, uint32(g+j)))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16977880
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16847957
		k = b + 16
		w = m.G0
		d = w - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		l = d + j
		Fn3245(m, l)
		a = m.M
		x = Fn3325(m, l, 16978033, k)
		a = m.M
		if -1 < x {
			y = Fn3264(m, d+12)
			a = m.M
			n = y
		} else {
			Fn3249(m, d+12)
			a = m.M
			n = 0
		}
		m.G0 = d + 48
		o = n
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16977880
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = 16847957
		s = m.G0
		c = s - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		h = c + 12
		Fn3245(m, h)
		a = m.M
		t = Fn3325(m, h, 16980036, b)
		a = m.M
		if -1 < t {
			u = Fn3264(m, c+12)
			a = m.M
			i = u
		} else {
			Fn3249(m, c+12)
			a = m.M
			i = 0
		}
		m.G0 = c + 48
		o = i
	}
	m.G0 = b + 32
	return o
}
func Fn1089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, d, c, e, f, k, l, n, g, o, v, p, h, i, q int32
	var w, j, x, y, r, z, s, A, B, C, D, E, F, t int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto d
	}
	f = d
e:
	if f != c {
		goto f
	}
	i = 1
c:
	if i != 0 {
		goto b
	}
	q = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j == q {
		r = q
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	y = *(*int32)(unsafe.Add(a, uint32(x+84)))
	r = y << 3 >> 31 & j
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = 12
	A = *(*int32)(unsafe.Add(a, uint32(z+s)))
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+s)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	D = Fn4454(m, w, 16798936, b)
	a = m.M
	t = -1
h:
	m.G0 = b + 16
	return t
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = Fn5520(m, l1, E, l2)
	a = m.M
	t = F
	goto h
a:
	i = h
	goto c
d:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if n < 1 {
		h = l
		goto a
	}
	g = e + 16
	o = n
i:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v == c {
		goto j
	}
	p = o + -1
	if p == 0 {
		h = l
		goto a
	}
	g = g + 4
	o = p
	goto i
k:
	h = base.B2i32(c == 19638760)
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if k != 0 {
		f = k
		goto e
	}
	goto k
j:
	i = 1
	goto c
}
func Fn1090(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, b, e, q, r, f, g, s, c, h, t, u, i, j, v, k int32
	var w, d, l, x, y, n, o int32
	p = m.G0
	b = p - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(e+4)))
		r = *(*int32)(unsafe.Add(a, uint32(q+84)))
		f = r << 3 >> 31 & e
	} else {
		f = 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 19638760 {
		j = 12
		v = *(*int32)(unsafe.Add(a, uint32(g+j)))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16977880
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16889543
		k = b + 16
		w = m.G0
		d = w - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		l = d + j
		Fn3245(m, l)
		a = m.M
		x = Fn3325(m, l, 16978033, k)
		a = m.M
		if -1 < x {
			y = Fn3264(m, d+12)
			a = m.M
			n = y
		} else {
			Fn3249(m, d+12)
			a = m.M
			n = 0
		}
		m.G0 = d + 48
		o = n
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16977880
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = 16889543
		s = m.G0
		c = s - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		h = c + 12
		Fn3245(m, h)
		a = m.M
		t = Fn3325(m, h, 16980036, b)
		a = m.M
		if -1 < t {
			u = Fn3264(m, c+12)
			a = m.M
			i = u
		} else {
			Fn3249(m, c+12)
			a = m.M
			i = 0
		}
		m.G0 = c + 48
		o = i
	}
	m.G0 = b + 32
	return o
}
func Fn1093(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, b, e, q, r, f, g, s, c, h, t, u, i, j, v, k int32
	var w, d, l, x, y, n, o int32
	p = m.G0
	b = p - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(e+4)))
		r = *(*int32)(unsafe.Add(a, uint32(q+84)))
		f = r << 3 >> 31 & e
	} else {
		f = 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 19638760 {
		j = 12
		v = *(*int32)(unsafe.Add(a, uint32(g+j)))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16977880
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16843337
		k = b + 16
		w = m.G0
		d = w - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		l = d + j
		Fn3245(m, l)
		a = m.M
		x = Fn3325(m, l, 16978033, k)
		a = m.M
		if -1 < x {
			y = Fn3264(m, d+12)
			a = m.M
			n = y
		} else {
			Fn3249(m, d+12)
			a = m.M
			n = 0
		}
		m.G0 = d + 48
		o = n
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16977880
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = 16843337
		s = m.G0
		c = s - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		h = c + 12
		Fn3245(m, h)
		a = m.M
		t = Fn3325(m, h, 16980036, b)
		a = m.M
		if -1 < t {
			u = Fn3264(m, c+12)
			a = m.M
			i = u
		} else {
			Fn3249(m, c+12)
			a = m.M
			i = 0
		}
		m.G0 = c + 48
		o = i
	}
	m.G0 = b + 32
	return o
}
func Fn1106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, x, h, c, b, y, i, j, k, l, f, n, z, o, A int32
	var p, q, B, C, d, r, D, E, F, s, g, t, u, e int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if v&8 != 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, x, 16949182)
		a = m.M
		return w
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 0
	b = Fn2863(m, 19580204, c)
	a = m.M
	if b == c {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if y&64 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(i+3836)))
	k = j + 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	n = b + -4
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l | z&3
	o = i + 3824
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(k))) = f
b:
	if b == 0 {
		e = c
		goto a
	}
	if l0 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	q = Fn9540(m, h)
	a = m.M
	if -1 < q {
		goto d
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, C, 16876201)
	a = m.M
	g = B
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	if g != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		e = c
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		e = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return e
d:
	d = 0
	r = Fn3308(m, h, q, 1, d, d)
	a = m.M
	if r == d {
		s = d
		goto g
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[20]))
	F = Fn3312(m, E, r, D)
	a = m.M
	s = F
g:
	g = s
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	e = b
	goto a
}
func Fn1114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, f, g, c, h, d, i, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e int32
	_ = u
	j = m.G0
	b = j - 16
	m.G0 = b
	f = 12
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = 20
	d = *(*int32)(unsafe.Add(a, uint32(c+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+f)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+h))))
	if k&1 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+24)))
	n = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, l1, l, l2)
	a = m.M
	e = n
a:
	m.G0 = b + 16
	return e
c:
	if l2 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&32 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if q == 0 {
		goto b
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Fn4454(m, t, 16804541, b)
	a = m.M
	e = s
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(c+24)))
	w = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, v)
	a = m.M
	e = w
	goto a
}
func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn1223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, g, e, h, i, o, p, q, j, r, z, s, k, l, A int32
	var B, t, C, D, u, E, n, v, f, d, w, x, b int32
	_ = B
	y = m.G0
	c = y - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[31]))
	if g == e {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto e
	}
	i = g
f:
	if i != e {
		goto g
	}
	l = 1
d:
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16839426
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = Fn4454(m, A, 16954339, c)
	a = m.M
	b = -1
a:
	m.G0 = c + 16
	return b
c:
	t = Fn9540(m, l1)
	a = m.M
	if -1 < t {
		goto h
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, D, 16876201)
	a = m.M
	n = C
i:
	if n != 0 {
		goto j
	}
	b = -1
	goto a
b:
	l = k
	goto d
e:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if q < 1 {
		k = p
		goto b
	}
	j = h + 16
	r = q
k:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == e {
		goto l
	}
	s = r + -1
	if s == 0 {
		k = p
		goto b
	}
	j = j + 4
	r = s
	goto k
m:
	k = base.B2i32(e == 19638760)
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if o != 0 {
		i = o
		goto f
	}
	goto m
l:
	l = 1
	goto d
j:
	v = l0 + 52
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	d = 0
	if f == d {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		b = d
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		b = d
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = d
	goto a
h:
	u = 0
	E = Fn3308(m, l1, t, 1, u, u)
	a = m.M
	n = E
	goto i
}
func Fn1224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, g, e, h, i, o, p, q, j, r, z, s, k, l, A int32
	var B, t, C, D, u, E, n, v, f, d, w, x, b int32
	_ = B
	y = m.G0
	c = y - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[31]))
	if g == e {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto e
	}
	i = g
f:
	if i != e {
		goto g
	}
	l = 1
d:
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16839458
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = Fn4454(m, A, 16954339, c)
	a = m.M
	b = -1
a:
	m.G0 = c + 16
	return b
c:
	t = Fn9540(m, l1)
	a = m.M
	if -1 < t {
		goto h
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, D, 16876201)
	a = m.M
	n = C
i:
	if n != 0 {
		goto j
	}
	b = -1
	goto a
b:
	l = k
	goto d
e:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if q < 1 {
		k = p
		goto b
	}
	j = h + 16
	r = q
k:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == e {
		goto l
	}
	s = r + -1
	if s == 0 {
		k = p
		goto b
	}
	j = j + 4
	r = s
	goto k
m:
	k = base.B2i32(e == 19638760)
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if o != 0 {
		i = o
		goto f
	}
	goto m
l:
	l = 1
	goto d
j:
	v = l0 + 52
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	d = 0
	if f == d {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		b = d
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		b = d
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = d
	goto a
h:
	u = 0
	E = Fn3308(m, l1, t, 1, u, u)
	a = m.M
	n = E
	goto i
}
func Fn1225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, g, e, h, i, o, p, q, j, r, z, s, k, l, A int32
	var B, t, C, D, u, E, n, v, f, d, w, x, b int32
	_ = B
	y = m.G0
	c = y - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[31]))
	if g == e {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto e
	}
	i = g
f:
	if i != e {
		goto g
	}
	l = 1
d:
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16839239
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = Fn4454(m, A, 16954339, c)
	a = m.M
	b = -1
a:
	m.G0 = c + 16
	return b
c:
	t = Fn9540(m, l1)
	a = m.M
	if -1 < t {
		goto h
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, D, 16876201)
	a = m.M
	n = C
i:
	if n != 0 {
		goto j
	}
	b = -1
	goto a
b:
	l = k
	goto d
e:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if q < 1 {
		k = p
		goto b
	}
	j = h + 16
	r = q
k:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == e {
		goto l
	}
	s = r + -1
	if s == 0 {
		k = p
		goto b
	}
	j = j + 4
	r = s
	goto k
m:
	k = base.B2i32(e == 19638760)
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if o != 0 {
		i = o
		goto f
	}
	goto m
l:
	l = 1
	goto d
j:
	v = l0 + 52
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	d = 0
	if f == d {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		b = d
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		b = d
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = d
	goto a
h:
	u = 0
	E = Fn3308(m, l1, t, 1, u, u)
	a = m.M
	n = E
	goto i
}
func Fn1256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, k, c, d, l, e, b, f, g int32
	if l1 == 0 {
		h = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, h, 16926561)
		a = m.M
		return -1
	}
	if l1 == 19619644 {
		d = 0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&64 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, k, 16854825)
	a = m.M
	return -1
b:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+32))) = uint8(l)
	e = l0 + 28
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if b == 0 {
		goto a
	}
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
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	d = l1
	goto b
}
func Fn1371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, w, e, x, f, y, z, A, g, B, C, h, D, i, E, j int32
	var F, G, k, H, l, I, J, K, n, o, L, N, c, O, P, p int32
	var b, q, r, s, t, u, v int32
	if l1 != 0 {
		goto c
	}
	d = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	e = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if e == d {
		f = d
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = x
d:
	if f == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[32]))
		A = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4458(m, A, z, y)
		a = m.M
	}
	g = 0
	B = *(*int32)(unsafe.Add(a, _consts[32]))
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if h == g {
		i = g
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = D
e:
	E = Fn4470(m, i, B)
	a = m.M
	if E != 0 {
		goto f
	}
	j = 0
	F = *(*int32)(unsafe.Add(a, _consts[33]))
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if k == j {
		l = j
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = H
g:
	I = Fn4470(m, l, F)
	a = m.M
	if I == 0 {
		goto a
	}
f:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(J)
a:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+34))) = uint8(u)
	v = u
h:
	return v
c:
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if K != 19602516 {
		v = l1
		goto h
	}
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o != 0 {
		goto i
	}
	L = Fn888(m, n)
	a = m.M
	c = L
j:
	if c == 0 {
		goto b
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	p = P + 88
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	if b == O {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if t != 0 {
		goto a
	}
	Fn2323(m, l1)
	a = m.M
	goto a
i:
	N = Fn903(m, n, o)
	a = m.M
	c = N
	goto j
}
func Fn1427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, u, v, w, x, j, b, f, y, z, A, d, g, B, C, D int32
	var e, E, F, h, k, G, l, i, H, n, I, J, o, p, c, q int32
	var r, s int32
	_, _, _ = v, x, G
	if l3 != 0 {
		t = 0
		*(*int32)(unsafe.Add(a, _consts[26])) = 60
		return t
	}
	u = Fn9498(m, l2)
	a = m.M
	if u == 0 {
		goto d
	}
	v = Fn9469(m, l2)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[34]))
	if w == 19951440 {
		goto e
	}
	x = Fn9334(m, 19951440)
	a = m.M
e:
	Fn9497(m, l2, 19951440)
	a = m.M
d:
	if l1+-1 < 1 {
		c = l0
		goto a
	}
	j = l1
	b = l0
f:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f == y {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d = z
h:
	switch d + 1 {
	case 0:
		c = b
		goto a
	default:
	case 14:
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	if d == 10 {
		goto j
	}
	o = b + 1
	p = j + -1
	if p < 2 {
		c = o
		goto a
	}
	j = p
	b = o
	goto f
a:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	if q != 1 {
		goto k
	}
	Fn9496(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = 0
	Fn9470(m, l2)
	a = m.M
l:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
	if c == l0 {
		s = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = c - l0
	s = l0
m:
	return s
j:
	c = b + 1
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g == B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e = C
o:
	if e == 10 {
		goto c
	}
	if e == -1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if 0 <= E {
		goto p
	}
	h = 1
q:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k != 0 {
		i = k
		goto r
	}
	G = Fn9477(m, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l == 0 {
		goto s
	}
	i = l
r:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if uint32(H+-8) < uint32(i) {
		goto t
	}
s:
	if h != 0 {
		goto b
	}
	Fn9470(m, l2)
	a = m.M
c:
	J = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(J)
	c = b + 1
	goto a
g:
	A = Fn9478(m, l2)
	a = m.M
	d = A
	goto h
n:
	D = Fn9478(m, l2)
	a = m.M
	e = D
	goto o
b:
	goto c
p:
	F = Fn9469(m, l2)
	a = m.M
	h = base.B2i32(F == 0)
	goto q
t:
	n = i + -1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(e)
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I & -17
	if h != 0 {
		goto u
	}
	Fn9470(m, l2)
	a = m.M
u:
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = q + -1
	goto l
}
func Fn1475(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, f, j, c, e, k, l, d, n, o, g, b, h int32
	var p float64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i != 19603868 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		h = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	return l0
a:
	return h
c:
	p = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[20]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if e == j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = l + -1
	b = e
b:
	Fn2386(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = p
	h = b
	goto a
d:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = Fn1228(m, n)
		a = m.M
		return o
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19603868
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < g {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = g + 1
	b = d
	goto b
}
func Fn1482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, f, j, c, e, k, l, d, n, o, g, b, h int32
	var p float64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i != 19603868 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		h = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	return l0
a:
	return h
c:
	p = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[20]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if e == j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = l + -1
	b = e
b:
	Fn2386(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = p
	h = b
	goto a
d:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = Fn1228(m, n)
		a = m.M
		return o
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19603868
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < g {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = g + 1
	b = d
	goto b
}
func Fn1494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, f, j, c, e, k, l, d, n, o, g, b, h int32
	var p float64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i != 19603868 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		h = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	return l0
a:
	return h
c:
	p = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[20]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if e == j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = l + -1
	b = e
b:
	Fn2386(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = p
	h = b
	goto a
d:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = Fn1228(m, n)
		a = m.M
		return o
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19603868
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < g {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = g + 1
	b = d
	goto b
}
func Fn1508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, b int32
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+32)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+38))))
	if o != 2 {
		b = 0
		goto a
	}
	p = Fn4551(m, n, l1, l2)
	a = m.M
	b = p
a:
	return b
}
func Fn1561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, e, v, w, x, y, z, A, B, C, i, D, b, j, E, F int32
	var k, l, G, n, o, H, f, g, I, c, p, J, K, q, r, L int32
	var s, t, N, h, d int32
	_ = y
	u = m.G0
	e = u - 16
	m.G0 = e
	if l1 != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		if z == 19571784 {
			if l1 != 19571608 {
				g = 0
				*(*uint8)(unsafe.Add(a, uint32(l0+25))) = uint8(g)
				I = m.G0
				c = I - 16
				m.G0 = c
				p = 12
				J = *(*int32)(unsafe.Add(a, uint32(l0+p)))
				K = *(*int32)(unsafe.Add(a, uint32(J)))
				q = *(*int32)(unsafe.Add(a, _consts[20]))
				Fn5327(m, q)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
				r = K & -2
				L = Fn4954(m, r, 7, c+p)
				a = m.M
				if g <= L {
					s = *(*int32)(unsafe.Add(a, uint32(c)+12))
					if s&64 != 0 {
						t = s & -65
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
						N = Fn4953(m, r, 7, t)
						a = m.M
						h = N
					} else {
						h = 0
					}
				} else {
					h = -1
				}
				Fn5328(m, q)
				a = m.M
				m.G0 = c + 16
				d = h
			} else {
				B = 1
				*(*uint8)(unsafe.Add(a, uint32(l0+25))) = uint8(B)
				C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
				if C != 0 {
					i = 0
					D = m.G0
					b = D - 16
					m.G0 = b
					j = 12
					E = *(*int32)(unsafe.Add(a, uint32(l0+j)))
					F = *(*int32)(unsafe.Add(a, uint32(E)))
					k = *(*int32)(unsafe.Add(a, _consts[20]))
					Fn5327(m, k)
					a = m.M
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
					l = F & -2
					G = Fn4954(m, l, 7, b+j)
					a = m.M
					if i <= G {
						n = *(*int32)(unsafe.Add(a, uint32(b)+12))
						if n&64 == 0 {
							o = n | 64
							*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
							H = Fn4953(m, l, 7, o)
							a = m.M
							f = H
						} else {
							f = 0
						}
					} else {
						f = -1
					}
					Fn5328(m, k)
					a = m.M
					m.G0 = b + 16
					d = f
				} else {
					d = 0
				}
			}
		} else {
			A = *(*int32)(unsafe.Add(a, _consts[0]))
			Fn4467(m, A, 16868251)
			a = m.M
			d = -1
		}
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		w = *(*int32)(unsafe.Add(a, uint32(v+12)))
		*(*int32)(unsafe.Add(a, uint32(e))) = w
		x = *(*int32)(unsafe.Add(a, _consts[35]))
		y = Fn4454(m, x, 16925978, e)
		a = m.M
		d = -1
	}
	m.G0 = e + 16
	return d
}
func Fn1655(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, u, v, f, g, w, h, x, y, i, z, j, A, d, B int32
	var C, k, D, l, E, n, F, o, c, p, q, r, s, t int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 2147483647 {
		goto d
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, v, 16905544)
	a = m.M
	return u
c:
	return t
a:
	t = 0
	goto c
d:
	f = Fn508(m, b, e)
	a = m.M
	if f != 0 {
		g = l0 + 8
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
		return f
	}
	h = 0
	x = *(*int32)(unsafe.Add(a, _consts[36]))
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if i == h {
		j = h
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = z
e:
	A = Fn4470(m, j, x)
	a = m.M
	if A != 0 {
		goto f
	}
	d = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if k == d {
		l = d
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = D
g:
	E = Fn4470(m, l, B)
	a = m.M
	if E == 0 {
		t = d
		goto c
	}
f:
	n = 0
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	o = F + 88
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if c == n {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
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
}
func Fn1657(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, z, h, i, j, k, A, B, l, C, D, b, n, o int32
	var c, p, q, E, r, s, e, t, F, u, G, v, H, I, w, J int32
	var K, x, y int32
	f = 0
	g = -4
	d = l0 + g
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	h = z & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	l = B + 3824
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + -1
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == f {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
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
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(E+84)))
	s = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
	} else {
		t = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+t)))
		u = F & t
		*(*int32)(unsafe.Add(a, uint32(u))) = e
		G = 0
		*(*int32)(unsafe.Add(a, uint32(s))) = G
		v = e + 4
		H = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = H&3 | u
		I = *(*int32)(unsafe.Add(a, _consts[20]))
		w = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	x = K + 3752
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = y + -1
	}
	Fn2592(m, l0+(r<<17>>31-base.B2i32(r&24 != 0))<<3)
	a = m.M
	return
}
func Fn1660(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, z, h, i, j, k, A, B, l, C, D, b, n, o int32
	var c, p, q, E, r, s, e, t, F, u, G, v, H, I, w, J int32
	var K, x, y int32
	f = 0
	g = -4
	d = l0 + g
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	h = z & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	l = B + 3824
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + -1
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == f {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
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
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(E+84)))
	s = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
	} else {
		t = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+t)))
		u = F & t
		*(*int32)(unsafe.Add(a, uint32(u))) = e
		G = 0
		*(*int32)(unsafe.Add(a, uint32(s))) = G
		v = e + 4
		H = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = H&3 | u
		I = *(*int32)(unsafe.Add(a, _consts[20]))
		w = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	x = K + 3752
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = y + -1
	}
	Fn2592(m, l0+(r<<17>>31-base.B2i32(r&24 != 0))<<3)
	a = m.M
	return
}
func Fn1743(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, y, h, i, j, k, z, A, l, B, C, b, n, o int32
	var c, p, D, E, q, r, e, s, F, t, G, u, H, I, v, J int32
	var K, w, x int32
	f = 0
	g = -4
	d = l0 + g
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	l = A + 3824
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = B + -1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == f {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if 9 < uint32(p) {
		E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		q = *(*int32)(unsafe.Add(a, uint32(E+84)))
		r = l0 + -8
		e = *(*int32)(unsafe.Add(a, uint32(r)))
		if e == 0 {
		} else {
			s = -4
			F = *(*int32)(unsafe.Add(a, uint32(l0+s)))
			t = F & s
			*(*int32)(unsafe.Add(a, uint32(t))) = e
			G = 0
			*(*int32)(unsafe.Add(a, uint32(r))) = G
			u = e + 4
			H = *(*int32)(unsafe.Add(a, uint32(u)))
			*(*int32)(unsafe.Add(a, uint32(u))) = H&3 | t
			I = *(*int32)(unsafe.Add(a, _consts[20]))
			v = I + 3824
			J = *(*int32)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(v))) = J + -1
		}
		K = *(*int32)(unsafe.Add(a, _consts[20]))
		w = K + 3752
		x = *(*int32)(unsafe.Add(a, uint32(w)))
		if x < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(w))) = x + -1
		}
		Fn2592(m, l0+(q<<17>>31-base.B2i32(q&24 != 0))<<3)
		a = m.M
		return
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = l0
	return
}
func Fn1768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, f, d, c, p, b, g, h, i, j, k, q, l, n, r int32
	var s, t int32
	e = l0 + 8
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o < 1 {
		goto a
	}
	f = 0
	d = f
	c = f
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(p+d)))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	h = Fn2344(m, b, l1, 2)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	if h < 1 {
		goto e
	}
	k = 0
	q = Fn1708(m, l0, c, c+1, k)
	a = m.M
	if q != 0 {
		goto f
	}
	l = 19619644
g:
	return l
a:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, t, 16784932)
	a = m.M
	return s
e:
	if h == 0 {
		goto h
	}
	return 0
f:
	l = k
	goto g
h:
	n = c + 1
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if n < r {
		d = d + 4
		c = n
		goto c
	}
	goto a
	goto a
}
func Fn1772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var o, f, p, c, a, g, j, h, k, l, q, n, d, e, r, i int32
	o = m.G0
	f = o - 16
	m.G0 = f
	if l3 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l3+8)))
	c = p + l2
b:
	a = 0
	g = Fn4625(m, l1, l2, a, l3, 19609492, a, a, a, a, f+8)
	b = m.M
	if g == a {
		i = a
		goto c
	}
	j = 0
	if c != 0 {
		goto e
	}
	d = 19619644
	e = j
a:
	r = Fn1720(m, l0, d, e)
	b = m.M
	i = r
c:
	m.G0 = f + 16
	return i
d:
	if l1 == 0 {
		c = l2
		goto b
	}
	if l2 != 0 {
		c = l2
		goto b
	}
	d = 19619644
	e = 0
	goto a
e:
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		goto f
	}
	k = 19619644
g:
	l = 0
	q = *(*int32)(unsafe.Add(b, uint32(g+4)))
	n = Fn2345(m, q)
	b = m.M
	if n < l {
		i = l
		goto c
	}
	d = k
	e = n
	goto a
f:
	if c == 1 {
		d = h
		e = j
		goto a
	}
	k = h
	goto g
}
func Fn1863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var p, e, a, q, d, f, g, b, j, h, i, r, k, l, s, n int32
	var t, o int32
	p = m.G0
	e = p - 16
	m.G0 = e
	a = *(*int32)(unsafe.Add(c, uint32(l1+8)))
	if l2 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(c, uint32(l2+8)))
	f = l1 + 16
	g = q + a
a:
	b = 0
	j = Fn4625(m, f, a, l2, b, 19610692, b, 2, b, b, e+8)
	c = m.M
	if j == b {
		o = b
		goto c
	}
	h = j
	i = g
d:
	if 1 <= a {
		goto e
	}
	k = 0
	l = i
f:
	if l == 0 {
		n = 0
		goto g
	}
	s = *(*int32)(unsafe.Add(c, uint32(h+4)))
	n = s
g:
	t = Fn1864(m, l0, k, n)
	c = m.M
	o = t
c:
	m.G0 = e + 16
	return o
b:
	d = l1 + 16
	if d == 0 {
		f = d
		g = a
		goto a
	}
	if uint32(a) < 3 {
		h = d
		i = a
		goto d
	}
	f = d
	g = a
	goto a
e:
	r = *(*int32)(unsafe.Add(c, uint32(h)))
	k = r
	l = i + -1
	goto f
}
func Fn1907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, e, q, r, s, t, f, g, h, i, j, k, l, u, v int32
	var n, w, x, d, y, z, o, b int32
	p = m.G0
	c = p - 16
	m.G0 = c
	e = 19620436
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&1 == 0 {
		b = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&1 == 0 {
		b = e
		goto a
	}
	f = 8
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	if g&-8 != f {
		goto b
	}
	h = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	if i&-8 != h {
		goto b
	}
	j = 12
	k = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	if (i^g)&3 != 0 {
		goto c
	}
	u = base.I32_div_s(l, k)
	v = Fn1784(m, u)
	a = m.M
	b = v
a:
	m.G0 = c + 16
	return b
b:
	d = 0
	y = Fn1893(m, l0, l1, c+12, d)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y < d {
		goto d
	}
	o = z
e:
	b = o
	goto a
c:
	n = -1
	w = base.I32_div_s(l+n, k)
	x = Fn1784(m, w^n)
	a = m.M
	b = x
	goto a
d:
	o = d
	goto e
}
func Fn1914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, j, t, c, u, I, J, K, L, k, v, l, w, N, x, O int32
	var f, g, P, Q, d, R, y, h, n, z, A, o, i, p, e int32
	var B, q, C, D, E, b, F, G, r, H int64
	_ = R
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = int32(uint32(s) >> 3)
	if j == 0 {
		return base.I32_wrap_i64(int64(0))<<4 + 19674560
	}
	t = j & 3
	if 32 <= uint32(s) {
		goto b
	}
	v = 0
	C = 0
c:
	l = v<<2 + l0 + 12
	w = t
	D = C
d:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	E = D + base.I64_extend_i32_u(base.I32_popcnt(N))
	x = w + -1
	if x != 0 {
		l = l + 4
		w = x
		D = E
		goto d
	}
	b = E
e:
	if 1029 < uint64(b+5) {
		goto f
	}
	e = base.I32_wrap_i64(b)<<4 + 19674560
a:
	return e
b:
	c = l0 + 24
	u = 0
	B = 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	J = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	K = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	q = B + base.I64_extend_i32_u(base.I32_popcnt(I)) + base.I64_extend_i32_u(base.I32_popcnt(J)) + base.I64_extend_i32_u(base.I32_popcnt(K)) + base.I64_extend_i32_u(base.I32_popcnt(L))
	k = u + 4
	if j&536870908 != k {
		c = c + 16
		u = k
		B = q
		goto g
	}
	if t == 0 {
		b = q
		goto e
	}
	v = k
	C = q
	goto c
f:
	if 2147483646 < uint64(b+1073741823) {
		goto h
	}
	O = 0
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	if g == O {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))) = Q + -1
	Fn2386(m, g)
	a = m.M
	h = g
j:
	n = base.I32_wrap_i64(b)
	z = n >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = n ^ z - z
	A = 8
	*(*int32)(unsafe.Add(a, uint32(h+A))) = int32(uint32(n)>>30)&2 | A
	e = h
	goto a
h:
	F = b >> 63
	G = b ^ F - F
	if uint64(G) < 1152921504606846976 {
		goto k
	}
	o = 3
l:
	i = Fn1781(m, o)
	a = m.M
	if i != 0 {
		goto m
	}
	e = 0
	goto a
i:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		R = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	y = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = y + 1
n:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = o<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	p = i + 12
	r = G
o:
	*(*int32)(unsafe.Add(a, uint32(p))) = base.I32_wrap_i64(r) & 1073741823
	H = int64(uint64(r) >> 30)
	if H != 0 {
		p = p + 4
		r = H
		goto o
	}
	e = i
	goto a
k:
	o = 2
	goto l
}
func Fn1917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, q, f, O, r, s, t, u, b, P, Q, R, S, h, i, T int32
	var U, v, g, V, w, n, e, x, y, c, z, W, j, k, X, Y int32
	var A, B, C, o, D, E, d, Z, aa, ab, ac, F, G, H, I, p int32
	var J, ad, K, ae, l, L int32
	_, _ = R, V
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if N != 19610276 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < q {
		c = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	c = l0
b:
	z = 19674576
	W = 0
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	if k == W {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43]))) = Y + -1
	Fn2386(m, k)
	a = m.M
	d = k
i:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = z
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+85))))
	if aa&64 != 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, _consts[44]))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+85))))
	if ac&64 == 0 {
		l = d
		goto a
	}
j:
	F = *(*int32)(unsafe.Add(a, _consts[20]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	p = d + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	J = d + -4
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | ad&3
	K = F + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	L = d
k:
	return L
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(f) {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = f & 3
	s = O * (1 - r)
	if uint32(s+-1025) < 4294966266 {
		u = r
		goto c
	}
	t = s<<4 + 19674560
	if t != 0 {
		c = t
		goto b
	}
	return 0
c:
	b = int32(uint32(f) >> 3)
	if b < 536870909 {
		goto m
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, Q, 16845704)
	a = m.M
	e = P
d:
	if e != 0 {
		goto n
	}
	return 0
l:
	u = f & 3
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = u | f&-8
	x = b << 2
	if x == 0 {
		goto o
	}
	y = 12
	base.MemoryCopy(m, e+y, l0+y, x)
o:
	c = e
	goto b
m:
	R = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto e
	}
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	if i == S {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40]))) = U + -1
	Fn2386(m, i)
	a = m.M
	n = i
p:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = b<<3 | base.B2i32(b == 0)
	e = n
	goto d
e:
	if 1 < uint32(b) {
		goto q
	}
	v = 1
r:
	g = Fn2589(m, v<<2+12)
	a = m.M
	if g == 0 {
		V = Fn4493(m)
		a = m.M
		e = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	w = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = w + 1
s:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	n = g
	goto p
q:
	v = b
	goto r
a:
	L = l
	goto k
h:
	A = Fn4590(m, 19637168, 2)
	a = m.M
	if A != 0 {
		d = A
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	o = 0
	D = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < D {
		l = o
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, _consts[45])) = E
	if E != 0 {
		l = o
		goto a
	}
	Fn2323(m, z)
	a = m.M
	l = o
	goto a
}
func Fn2033(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, z, h, i, j, k, A, B, l, C, D, b, n, o int32
	var c, p, q, E, r, s, e, t, F, u, G, v, H, I, w, J int32
	var K, x, y int32
	f = 0
	g = -4
	d = l0 + g
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	h = z & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	l = B + 3824
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + -1
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == f {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c == 0 {
	} else {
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
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(E+84)))
	s = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
	} else {
		t = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+t)))
		u = F & t
		*(*int32)(unsafe.Add(a, uint32(u))) = e
		G = 0
		*(*int32)(unsafe.Add(a, uint32(s))) = G
		v = e + 4
		H = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = H&3 | u
		I = *(*int32)(unsafe.Add(a, _consts[20]))
		w = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	x = K + 3752
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = y + -1
	}
	Fn2592(m, l0+(r<<17>>31-base.B2i32(r&24 != 0))<<3)
	a = m.M
	return
}
func Fn2050(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, h, i, w, x, j, k, b, l, y, n, o, p int32
	var q, r, e, s, z, t, u, v, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		f = 19611520
		g = 0
		d = *(*int32)(unsafe.Add(a, _consts[46]))
		h = *(*int32)(unsafe.Add(a, _consts[47]))
		if d&4 == g {
			k = h
		} else {
			i = *(*int32)(unsafe.Add(a, _consts[48]))
			w = *(*int32)(unsafe.Add(a, uint32(i+16)))
			x = *(*int32)(unsafe.Add(a, uint32(i+12)))
			j = w + x
			k = h + j<<2 + (j+3)&-4 + 4
		}
		b = Fn4589(m, k, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != g))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = f
			l = *(*int32)(unsafe.Add(a, _consts[49]))
			if 1073741823 < l {
			} else {
				*(*int32)(unsafe.Add(a, _consts[49])) = l + 1
			}
			Fn2386(m, b)
			a = m.M
			y = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
			if y&4 == 0 {
			} else {
				Fn2054(m, b, f)
				a = m.M
			}
		}
		if b != 0 {
			n = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < n {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
			}
			o = *(*int32)(unsafe.Add(a, _consts[20]))
			p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
			q = p + 4
			r = *(*int32)(unsafe.Add(a, uint32(q)))
			e = b + -8
			*(*int32)(unsafe.Add(a, uint32(r))) = e
			s = b + -4
			z = *(*int32)(unsafe.Add(a, uint32(s)))
			*(*int32)(unsafe.Add(a, uint32(s))) = r | z&3
			t = 8
			*(*int32)(unsafe.Add(a, uint32(b+t))) = c
			*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
			u = *(*int32)(unsafe.Add(a, uint32(c+t)))
			*(*int32)(unsafe.Add(a, uint32(b+24))) = u
			*(*int32)(unsafe.Add(a, uint32(b+12))) = u
			v = o + 3824
			A = *(*int32)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
			*(*int32)(unsafe.Add(a, uint32(e))) = p
			*(*int32)(unsafe.Add(a, uint32(q))) = e
			return b
		}
		return 0
	}
	return 19619644
}
func Fn2052(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, h, i, w, x, j, k, b, l, y, n, o, p int32
	var q, r, e, s, z, t, u, v, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		f = 19611732
		g = 0
		d = *(*int32)(unsafe.Add(a, _consts[50]))
		h = *(*int32)(unsafe.Add(a, _consts[51]))
		if d&4 == g {
			k = h
		} else {
			i = *(*int32)(unsafe.Add(a, _consts[52]))
			w = *(*int32)(unsafe.Add(a, uint32(i+16)))
			x = *(*int32)(unsafe.Add(a, uint32(i+12)))
			j = w + x
			k = h + j<<2 + (j+3)&-4 + 4
		}
		b = Fn4589(m, k, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != g))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = f
			l = *(*int32)(unsafe.Add(a, _consts[53]))
			if 1073741823 < l {
			} else {
				*(*int32)(unsafe.Add(a, _consts[53])) = l + 1
			}
			Fn2386(m, b)
			a = m.M
			y = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
			if y&4 == 0 {
			} else {
				Fn2054(m, b, f)
				a = m.M
			}
		}
		if b != 0 {
			n = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < n {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
			}
			o = *(*int32)(unsafe.Add(a, _consts[20]))
			p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
			q = p + 4
			r = *(*int32)(unsafe.Add(a, uint32(q)))
			e = b + -8
			*(*int32)(unsafe.Add(a, uint32(r))) = e
			s = b + -4
			z = *(*int32)(unsafe.Add(a, uint32(s)))
			*(*int32)(unsafe.Add(a, uint32(s))) = r | z&3
			t = 8
			*(*int32)(unsafe.Add(a, uint32(b+t))) = c
			*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
			u = *(*int32)(unsafe.Add(a, uint32(c+t)))
			*(*int32)(unsafe.Add(a, uint32(b+24))) = u
			*(*int32)(unsafe.Add(a, uint32(b+12))) = u
			v = o + 3824
			A = *(*int32)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
			*(*int32)(unsafe.Add(a, uint32(e))) = p
			*(*int32)(unsafe.Add(a, uint32(q))) = e
			return b
		}
		return 0
	}
	return 19619644
}
func Fn2059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, d, l, e, b, n, o, p, g, q, r, c, h, i, s int32
	var t, u, f int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(j+16)))
	d = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+-12)))
	if e != 0 {
		goto c
	}
	b = Fn2060(m, l0, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	return -1
a:
	return f
b:
	u = Fn2061(m, l0, d, l1, l2)
	a = m.M
	f = u
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if s == d {
		goto b
	}
	t = Fn2058(m, e, l1, l2)
	a = m.M
	return t
d:
	n = *(*int32)(unsafe.Add(a, uint32(b+28)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(o+16)))
	g = l0 + p
	if n != g {
		goto e
	}
	q = Fn2061(m, l0, g, l1, l2)
	a = m.M
	c = q
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		f = c
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		f = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return c
e:
	r = Fn2058(m, b, l1, l2)
	a = m.M
	c = r
	goto f
}
func Fn2116(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, q, h, i, j, c, k, d, l, n, o, r int32
	var p int64
	e = l0 + 56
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
	Fn1976(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	Fn2582(m, q)
	a = m.M
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = p
	*(*int64)(unsafe.Add(a, uint32(l0+36))) = p
	h = l0 + 32
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	if i == j {
	} else {
		c = i
		for {
			k = *(*int32)(unsafe.Add(a, uint32(c+8)))
			d = *(*int32)(unsafe.Add(a, uint32(c)))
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
			Fn2582(m, c)
			a = m.M
			if k != 0 {
				c = k
				continue
			}
			break
			break
		}
	}
	o = l0 + 52
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
	return 0
}
func Fn2134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, e, q, f, g, r, s, t, h, u, I, v, i, c, w, x int32
	var J, y, z, d, K, A, j, k, B, C, D, l, E, L, F, n int32
	var o, b, N, G, H int32
	p = 19614920
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == p {
		y = p
		z = l1
		goto g
	}
	q = 19614920
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto h
	}
	g = e
i:
	if g != q {
		goto j
	}
	c = 1
e:
	if c != 0 {
		goto k
	}
	w = l0
l:
	if c != 0 {
		goto m
	}
	x = l1
n:
	J = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = J
	z = w
g:
	d = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if d == 19614240 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if K&536870912 != 0 {
		goto b
	}
	A = 19614240
	j = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if j != 0 {
		goto o
	}
	k = d
p:
	if k != A {
		goto q
	}
	o = 1
f:
	if o != 0 {
		goto b
	}
	return 19620436
c:
	c = i
	goto e
h:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if t < 1 {
		i = s
		goto c
	}
	h = f + 16
	u = t
r:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I == q {
		goto s
	}
	v = u + -1
	if v == 0 {
		i = s
		goto c
	}
	h = h + 4
	u = v
	goto r
t:
	i = 0
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if r != 0 {
		g = r
		goto i
	}
	goto t
s:
	c = 1
	goto e
k:
	w = l1
	goto l
m:
	x = l0
	goto n
b:
	b = Fn903(m, y, l0)
	a = m.M
	if b == 0 {
		goto a
	}
	N = Fn2135(m, b, l1)
	a = m.M
	if N <= -1 {
		goto u
	}
	return b
d:
	o = n
	goto f
o:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if D < 1 {
		n = C
		goto d
	}
	l = j + 16
	E = D
v:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L == A {
		goto w
	}
	F = E + -1
	if F == 0 {
		n = C
		goto d
	}
	l = l + 4
	E = F
	goto v
x:
	n = 0
	goto d
q:
	B = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if B != 0 {
		k = B
		goto p
	}
	goto x
w:
	o = 1
	goto f
a:
	return 0
u:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, g, h, A, B, i, j, b, k, C, l, n, o, p int32
	var q, d, r, D, s, E, t, u, F, v, w, x, G, y, z int32
	e = 0
	f = 19616524
	c = *(*int32)(unsafe.Add(a, _consts[54]))
	g = *(*int32)(unsafe.Add(a, _consts[55]))
	if c&4 == e {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, _consts[56]))
		A = *(*int32)(unsafe.Add(a, uint32(h+16)))
		B = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = A + B
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4589(m, j, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = f
		k = *(*int32)(unsafe.Add(a, _consts[57]))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, _consts[57])) = k + 1
		}
		Fn2386(m, b)
		a = m.M
		C = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
		if C&4 == 0 {
		} else {
			Fn2054(m, b, f)
			a = m.M
		}
	}
	if b != 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[20]))
		o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
		p = o + 4
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		d = b + -8
		*(*int32)(unsafe.Add(a, uint32(q))) = d
		r = b + -4
		D = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = q | D&3
		*(*int32)(unsafe.Add(a, uint32(b+20))) = l
		*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
		s = n + 3824
		E = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
		*(*int32)(unsafe.Add(a, uint32(d))) = o
		*(*int32)(unsafe.Add(a, uint32(p))) = d
		t = b + 16
		u = base.B2i32(l2 != 512)
		if t != 0 {
			if u != 1 {
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(t))) = l0
			*(*int32)(unsafe.Add(a, uint32(b+32))) = u
			v = b + 24
			*(*int32)(unsafe.Add(a, uint32(v))) = l1
			*(*int32)(unsafe.Add(a, uint32(b+20))) = l
			w = b + 28
			x = 1
			*(*int32)(unsafe.Add(a, uint32(w))) = x
			*(*int64)(unsafe.Add(a, uint32(b+52))) = 0
			*(*int32)(unsafe.Add(a, uint32(b+36))) = x
			*(*int32)(unsafe.Add(a, uint32(b+40))) = 16974846
			*(*int32)(unsafe.Add(a, uint32(b+48))) = w
			*(*int32)(unsafe.Add(a, uint32(b+44))) = -1 & v
		} else {
			F = *(*int32)(unsafe.Add(a, _consts[58]))
			Fn4467(m, F, 16890042)
			a = m.M
		}
		G = Fn2162(m, b, 0)
		a = m.M
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = z
			if z != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		return G
	}
	return 0
}
func Fn2263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, F, f, G, H, I, q, r, J, g, K, d, h, L, N, O int32
	var s, t, P, i, Q, R, j, S, T, U, u, v, V, k, W, X int32
	var l, Y, Z, aa, w, x, ab, n, ac, ad, o, ae, af, ag, y, z int32
	var ah, p, A, ai, B, e, C, D, E, b int32
	c = -1
	F = 19702160
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if G&32 != 0 {
		goto h
	}
	if f == 19614240 {
		goto i
	}
	H = Fn2866(m, f, 19614240)
	a = m.M
	if H == 0 {
		goto j
	}
i:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, I, 16789825)
	a = m.M
	g = -1
c:
	if g != 0 {
		b = c
		goto a
	}
	K = 19700160
	if l3 != 0 {
		goto k
	}
	d = 19619644
l:
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if L&32 != 0 {
		goto m
	}
	if h == 19614240 {
		goto n
	}
	N = Fn2866(m, h, 19614240)
	a = m.M
	if N == 0 {
		goto o
	}
n:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, O, 16789825)
	a = m.M
	i = -1
d:
	if i != 0 {
		b = c
		goto a
	}
	Q = 19702504
	R = 19619644
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if S&32 != 0 {
		goto p
	}
	if j == 19614240 {
		goto q
	}
	T = Fn2866(m, j, 19614240)
	a = m.M
	if T == 0 {
		goto r
	}
q:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, U, 16789825)
	a = m.M
	k = -1
e:
	if k != 0 {
		b = c
		goto a
	}
	W = 19701812
	X = 19619644
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if Y&32 != 0 {
		goto s
	}
	if l == 19614240 {
		goto t
	}
	Z = Fn2866(m, l, 19614240)
	a = m.M
	if Z == 0 {
		goto u
	}
t:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aa, 16789825)
	a = m.M
	n = -1
f:
	if n != 0 {
		b = c
		goto a
	}
	ac = 19703684
	ad = 19619644
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if ae&32 != 0 {
		goto v
	}
	if o == 19614240 {
		goto w
	}
	af = Fn2866(m, o, 19614240)
	a = m.M
	if af == 0 {
		goto x
	}
w:
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, ag, 16789825)
	a = m.M
	p = -1
g:
	if p != 0 {
		b = c
		goto a
	}
	A = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ai != 19646544 {
		b = A
		goto a
	}
	B = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(B))) = l2
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	b = A
a:
	return b
h:
	q = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < q {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = q + 1
z:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < r {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + 1
A:
	J = Fn1946(m, l1, F, l2)
	a = m.M
	g = J
	goto c
j:
	Fn4503(m, 16937485, 2799)
	a = m.M
	g = -1
	goto c
k:
	d = l3
	goto l
m:
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < s {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = s + 1
B:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
C:
	P = Fn1946(m, l1, K, d)
	a = m.M
	i = P
	goto d
o:
	Fn4503(m, 16937485, 2799)
	a = m.M
	i = -1
	goto d
p:
	u = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < u {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = u + 1
D:
	v = *(*int32)(unsafe.Add(a, _consts[62]))
	if 1073741823 < v {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = v + 1
E:
	V = Fn1946(m, l1, Q, R)
	a = m.M
	k = V
	goto e
r:
	Fn4503(m, 16937485, 2799)
	a = m.M
	k = -1
	goto e
s:
	w = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < w {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = w + 1
F:
	x = *(*int32)(unsafe.Add(a, _consts[62]))
	if 1073741823 < x {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = x + 1
G:
	ab = Fn1946(m, l1, W, X)
	a = m.M
	n = ab
	goto f
u:
	Fn4503(m, 16937485, 2799)
	a = m.M
	n = -1
	goto f
v:
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < y {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = y + 1
H:
	z = *(*int32)(unsafe.Add(a, _consts[62]))
	if 1073741823 < z {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = z + 1
I:
	ah = Fn1946(m, l1, ac, ad)
	a = m.M
	p = ah
	goto g
x:
	Fn4503(m, 16937485, 2799)
	a = m.M
	p = -1
	goto g
}
func Fn2269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, o, f, g, b, p, q, d, h, i, j, k, r, e int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == 0 {
		goto b
	}
	c = l2
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if n&48 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, o, 16974061)
	a = m.M
	return -1
a:
	return e
b:
	e = 0
	goto a
e:
	f = -1
	g = 0
	b = Fn2236(m, c, l0, l1, g)
	a = m.M
	if b == g {
		e = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Fn2354(m, l0, p, b)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 0 {
		goto f
	}
	if 1073741823 < d {
		e = f
		goto a
	}
	h = -1
	i = d + h
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		e = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return -1
f:
	if 1073741823 < d {
		goto c
	}
	j = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	k = c + 16
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r != 0 {
		c = k
		goto d
	}
	goto b
	goto b
}
func Fn2295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, b, k, K, L, N, o, p, c, O, q, r, P, s, Q, t int32
	var u, R, v, w, x, S, e, y, z, A, h, i, f, T, U, l int32
	var V, B, W, C, g, j, D, E, F, n, G, H, I, d int32
	_ = R
	J = m.G0
	b = J - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 19614240 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if K&536870912 != 0 {
		goto b
	}
	L = Fn2866(m, k, 19614240)
	a = m.M
	if L != 0 {
		goto b
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
e:
	m.G0 = b + 16
	if f < 1 {
		d = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if U != 19608144 {
		d = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	if l != 0 {
		goto h
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return d
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N != 19646544 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if o != -1 {
		x = o
		goto f
	}
i:
	p = Fn2347(m, l1)
	a = m.M
	if p != -1 {
		x = p
		goto f
	}
	c = Fn4477(m)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if O == q {
		goto j
	}
	Fn4456(m, c)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
	goto e
f:
	S = Fn1934(m, l0, l1, x, b+12)
	a = m.M
	if S != -3 {
		goto k
	}
	h = 0
	i = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	f = i
	goto e
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 19614240 {
		goto l
	}
	t = 17017318
	u = q
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	R = Fn4454(m, u, t, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
	goto c
l:
	P = Fn2866(m, r, 19614240)
	a = m.M
	if P != 0 {
		goto n
	}
	s = 17017359
o:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s
	u = Q
	goto m
n:
	s = 17017318
	goto o
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		y = 0
		h = y
		i = y
		goto d
	}
	z = 1
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		h = e
		i = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	h = e
	i = z
	goto d
h:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(l+836)))
	if B != 0 {
		goto p
	}
	C = 0
q:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C == 0 {
		goto r
	}
	j = 0
	if g == j {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		d = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		d = j
		goto a
	}
	Fn2323(m, g)
	a = m.M
	return 0
p:
	W = Fn2687(m, B, V)
	a = m.M
	C = W
	goto q
r:
	F = Fn1684(m, l, g, l1, l0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto g
	}
	Fn2323(m, n)
	a = m.M
g:
	if F != 0 {
		goto s
	}
	I = -1
t:
	d = I
	goto a
s:
	I = 1
	goto t
}
func Fn2467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, f, g, d, l, n, o int32
	var p, q, h, e, r, b, c, i, s int64
	_, _, _ = l, n, o
	if l2 == 0 {
		goto b
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(j)
b:
	k = 0
	p = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, _consts[65])) = p + 1
	if l0 == k {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if f != 0 {
		goto c
	}
	g = 4096
d:
	if f != 0 {
		goto e
	}
	d = -4096
f:
	if (l0+l1+g+-1)&d-d&l0 < 1 {
		goto a
	}
	l = 0
	q = *(*int64)(unsafe.Add(a, _consts[67]))
	h = base.I64_extend_i32_u(l1)
	e = q + h
	*(*int64)(unsafe.Add(a, _consts[67])) = e
	r = *(*int64)(unsafe.Add(a, _consts[68]))
	b = r
g:
	if e <= b {
		goto h
	}
	n = 0
	c = *(*int64)(unsafe.Add(a, _consts[68]))
	if c == b {
		goto i
	}
	i = c
j:
	*(*int64)(unsafe.Add(a, _consts[68])) = i
	if c != b {
		b = c
		goto g
	}
h:
	o = 0
	s = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, _consts[69])) = s + h
a:
	return 1
c:
	g = 65536
	goto d
e:
	d = -65536
	goto f
i:
	i = e
	goto j
}
func Fn2516(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, k, b, l, D, e, E, n, o, p, F, G, H, I, q, c int32
	var J, K, L, r, g, h, f, i, j, s, t, u, v, d, w, x int32
	var y, z, A, N, O, P, Q, R, B int64
	_, _ = H, J
	C = m.G0
	k = 16
	b = C - k
	m.G0 = b
	l = l0 ^ 991
	D = m.G0
	e = D - k
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, _consts[70]))
	n = Fn9195(m, E, 1, e+8)
	a = m.M
	if n == 0 {
		o = 0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
		y = *(*int64)(unsafe.Add(a, uint32(e)+8))
		z = 1000000000
		A = base.I64_div_u_s(y, z)
		*(*int64)(unsafe.Add(a, uint32(b))) = A
		N = y - A*z
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(N)
		p = o
	} else {
		*(*int32)(unsafe.Add(a, _consts[26])) = n
		p = -1
	}
	m.G0 = e + 16
	if p != 0 {
		H = 0
		I = m.G0
		q = 16
		c = I - q
		m.G0 = c
		J = Fn9177(m, 19551284, c)
		a = m.M
		P = *(*int64)(unsafe.Add(a, _consts[71]))
		Q = *(*int64)(unsafe.Add(a, uint32(c)))
		K = *(*int32)(unsafe.Add(a, _consts[72]))
		L = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = c + q
		R = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(Q-P), float64(1e+09)), base.F64_convert_i32_s(K)), base.F64_convert_i32_s(L))), int64(1000000))
		B = R
	} else {
		O = *(*int64)(unsafe.Add(a, uint32(b)))
		F = *(*int32)(unsafe.Add(a, uint32(b)+8))
		G = base.I32_div_s(F, int32(1000000))
		B = O*1000 + base.I64_extend_i32_u(G)
	}
	r = base.I32_wrap_i64(B)
	g = l ^ r
	h = base.B2i32(l == r)
	f = 1
	i = g
	for {
		if h&1 != 0 {
			j = 17
		} else {
			j = i
		}
		s = 16
		t = (int32(uint32(j)>>(uint(s)%32)) ^ j) * 2146121005
		u = (int32(uint32(t)>>15) ^ t) * -2073254261
		v = 1
		d = int32(uint32(u)>>(uint(s)%32)) ^ u + v
		w = base.B2i32(d == 0)
		x = f + v
		if uint32(f) <= uint32((int32(uint32(g)>>17)^g)&15) {
			h = w
			f = x
			i = d
			continue
		}
		if d == 0 {
			h = w
			f = x
			i = d
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return d
}
func Fn2539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, c, d, g, b, h, p, q, i, r, j, s, t, k, l int32
	var u, f int32
	var n int64
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[73]))
	if l1 == 1 {
		c = l2
		goto b
	}
	n = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(l2)
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != 0 {
		f = o
		goto a
	}
	c = base.I32_wrap_i64(n)
b:
	if 512 < uint32(c) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e+(c+3)&-4+196)))
	g = d + 16
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b != 0 {
		goto d
	}
	h = 0
	p = Fn2438(m, e, c, 1, h, h)
	a = m.M
	return p
a:
	return f
c:
	l = 0
	u = Fn2438(m, e, c, 1, l, l)
	a = m.M
	f = u
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	i = d + 24
	r = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	j = 1
	s = r + j
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	if t&j != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		return b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if k == 0 {
		f = b
		goto a
	}
	base.MemoryFill(m, b, int32(0), k)
	return b
}
func Fn2543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, c, d, g, b, h, p, q, i, r, j, s, t, k, l int32
	var u, f int32
	var n int64
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[73]))
	if l1 == 1 {
		c = l2
		goto b
	}
	n = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(l2)
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != 0 {
		f = o
		goto a
	}
	c = base.I32_wrap_i64(n)
b:
	if 512 < uint32(c) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e+(c+3)&-4+196)))
	g = d + 16
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b != 0 {
		goto d
	}
	h = 0
	p = Fn2438(m, e, c, 1, h, h)
	a = m.M
	return p
a:
	return f
c:
	l = 0
	u = Fn2438(m, e, c, 1, l, l)
	a = m.M
	f = u
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	i = d + 24
	r = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	j = 1
	s = r + j
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	if t&j != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		return b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if k == 0 {
		f = b
		goto a
	}
	base.MemoryFill(m, b, int32(0), k)
	return b
}
func Fn2547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, c, d, g, b, h, p, q, i, r, j, s, t, k, l int32
	var u, f int32
	var n int64
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[73]))
	if l1 == 1 {
		c = l2
		goto b
	}
	n = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(l2)
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != 0 {
		f = o
		goto a
	}
	c = base.I32_wrap_i64(n)
b:
	if 512 < uint32(c) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e+(c+3)&-4+196)))
	g = d + 16
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b != 0 {
		goto d
	}
	h = 0
	p = Fn2438(m, e, c, 1, h, h)
	a = m.M
	return p
a:
	return f
c:
	l = 0
	u = Fn2438(m, e, c, 1, l, l)
	a = m.M
	f = u
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	i = d + 24
	r = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	j = 1
	s = r + j
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	if t&j != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		return b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if k == 0 {
		f = b
		goto a
	}
	base.MemoryFill(m, b, int32(0), k)
	return b
}
func Fn2612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, p, b, j, g, q, f, k, r, s, t, u, v, w, l, h int32
	var x, c, e, y, z, n, o, d int32
	var A int64
	i = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	A = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	j = 16
	g = b + j
	q = m.G0
	f = q - j
	m.G0 = f
	if l1 == i {
		goto a
	}
	k = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if s&k == 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if g == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if u&536870912 == 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	w = Fn4610(m, l1+16, v, l2, 0, 16846970, g, f+12)
	a = m.M
	l = w
e:
	m.G0 = f + 16
	if l == 0 {
		d = i
		goto b
	}
	h = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	if c == h {
		d = h
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c+52))) = e
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = Fn524(m, y, c+8, 284)
	a = m.M
	if z <= -1 {
		goto f
	}
	d = c
b:
	m.G0 = b + 32
	return d
a:
	Fn4503(m, 16938006, 1435)
	a = m.M
	l = 0
	goto e
c:
	if g != 0 {
		goto d
	}
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		d = e
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		d = e
		goto b
	}
	Fn2323(m, c)
	a = m.M
	d = e
	goto b
}
func Fn2628(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, y, z, A, B, d, k, f, l, C, c, n, D, o, p, E int32
	var q, F, G, H, I, J, g, r, s, h, t, i, j, u, v, w int32
	var x, b int32
	_ = J
	e = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	z = Fn2344(m, y, 19674560, 4)
	a = m.M
	if z != 1 {
		b = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = Fn547(m, A, B)
	a = m.M
	if d == 0 {
		b = e
		goto a
	}
	k = 16
	f = l0 + k
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G0
	c = C - k
	m.G0 = c
	n = Fn540(m, l, 19674576, 4)
	a = m.M
	if n != 19620436 {
		g = n
		goto d
	}
	D = 0
	o = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, _consts[75])) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, _consts[44]))
	q = 12
	F = *(*int32)(unsafe.Add(a, uint32(E+q)))
	G = *(*int32)(unsafe.Add(a, uint32(l+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+q)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 17003085
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = Fn4454(m, I, 17025835, c)
	a = m.M
	g = D
d:
	m.G0 = c + 16
	if g != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		b = e
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	h = 0
	if s == h {
		w = h
		x = d
		goto c
	}
	b = h
a:
	return b
c:
	Fn2323(m, x)
	a = m.M
	b = w
	goto a
e:
	t = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		b = i
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		b = i
		goto a
	}
	w = i
	x = j
	goto c
}
func Fn2640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, ab, o, p, ac, ad, i, ae, A, q, B, C, e, af, D int32
	var E, s, t, F, j, G, ag, H, ah, ai, aj, ak, al, am, an, ao int32
	var u, v, w, x, ap, k, aq, f, ar, l, I, J, K, L, c, N int32
	var O, as, g, P, at, Q, R, S, au, T, av, aw, ax, ay, az, d int32
	var y, aA, h, U, aB, V, W, X, aC, Y, aD, aE, aF, aG, aH, r int32
	var Z, aa, aI, aJ, n int32
	_, _, _, _ = ae, af, az, aH
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z == 19610276 {
		goto d
	}
	if z == 19571784 {
		goto d
	}
	b = Fn595(m, l0, l1, 2)
	a = m.M
	if b != -1 {
		goto h
	}
	return 0
d:
	G = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	H = Fn2344(m, ag, 19674560, 4)
	a = m.M
	switch H + 1 {
	case 0:
		c = H
		goto a
	default:
	case 2:
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	am = Fn2344(m, l1, al, 1)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ao = Fn2344(m, an, l1, 0)
	a = m.M
	u = am
	v = ao
j:
	w = -1
	if u == w {
		c = w
		goto a
	}
	if v == -1 {
		c = w
		goto a
	}
	x = 0
	if u == x {
		c = x
		goto a
	}
	if v == 0 {
		c = x
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = Fn545(m, l1, ap)
	a = m.M
	if k != 0 {
		goto k
	}
	N = -1
l:
	switch N + 1 {
	case 0:
		n = G
		goto b
	case 1:
		goto m
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = m.G0
	g = as - 16
	m.G0 = g
	P = Fn540(m, l1, O, 4)
	a = m.M
	if P != 19620436 {
		d = P
		goto n
	}
	at = 0
	Q = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, _consts[75])) = R
	if R != 0 {
		goto e
	}
	Fn2323(m, 19620436)
	a = m.M
e:
	S = 4
	au = *(*int32)(unsafe.Add(a, uint32(O+S)))
	T = 12
	av = *(*int32)(unsafe.Add(a, uint32(au+T)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+T)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 17003085
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = av
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	az = Fn4454(m, ay, 17025835, g)
	a = m.M
	d = at
n:
	m.G0 = g + 16
	if d == 0 {
		n = G
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if y != 19674576 {
		goto o
	}
	return d
h:
	if 1029 < uint32(b+5) {
		goto p
	}
	j = b<<4 + 19674560
c:
	return j
p:
	if 2147483646 < uint32(b+1073741823) {
		goto q
	}
	ab = 0
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	if p == ab {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40]))) = ad + -1
	Fn2386(m, p)
	a = m.M
	q = p
s:
	B = b >> 31
	*(*int32)(unsafe.Add(a, uint32(q+12))) = b ^ B - B
	C = 8
	*(*int32)(unsafe.Add(a, uint32(q+C))) = int32(uint32(b)>>30)&2 | C
	j = q
	goto c
q:
	e = Fn2589(m, 20)
	a = m.M
	if e != 0 {
		goto t
	}
	af = Fn4493(m)
	a = m.M
	j = 0
	goto c
r:
	i = Fn2589(m, 16)
	a = m.M
	if i == 0 {
		ae = Fn4493(m)
		a = m.M
		j = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	A = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = A + 1
u:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	q = i
	goto s
t:
	D = b >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	E = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = E + 1
v:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(b)>>30)&2 | 16
	s = e + 12
	t = b ^ D - D
w:
	*(*int32)(unsafe.Add(a, uint32(s))) = t & 1073741823
	F = int32(uint32(t) >> 30)
	if F != 0 {
		s = s + 4
		t = F
		goto w
	}
	j = e
	goto c
b:
	return n
m:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aJ, 16905944)
	a = m.M
	n = aI
	goto b
a:
	N = c
	goto l
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ai = Fn2344(m, ah, l1, 1)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ak = Fn2344(m, l1, aj, 0)
	a = m.M
	u = ai
	v = ak
	goto j
k:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = Fn552(m, k, aq)
	a = m.M
	if f != 0 {
		goto x
	}
	l = -1
y:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto f
	}
	Fn2323(m, k)
	a = m.M
f:
	if f == 0 {
		c = l
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		c = l
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		c = l
		goto a
	}
	Fn2323(m, f)
	a = m.M
	c = l
	goto a
x:
	ar = Fn2344(m, f, 19674560, 2)
	a = m.M
	l = ar
	goto y
o:
	aA = m.G0
	h = aA - 16
	m.G0 = h
	U = Fn540(m, d, y, 116)
	a = m.M
	if U != 19620436 {
		r = U
		goto z
	}
	aB = 0
	V = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, _consts[75])) = W
	if W != 0 {
		goto g
	}
	Fn2323(m, 19620436)
	a = m.M
g:
	X = 4
	aC = *(*int32)(unsafe.Add(a, uint32(y+X)))
	Y = 12
	aD = *(*int32)(unsafe.Add(a, uint32(aC+Y)))
	aE = *(*int32)(unsafe.Add(a, uint32(d+X)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+Y)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 16984757
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aD
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = Fn4454(m, aG, 17025835, h)
	a = m.M
	r = aB
z:
	m.G0 = h + 16
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		n = r
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		n = r
		goto b
	}
	Fn2323(m, d)
	a = m.M
	return r
}
func Fn2664(m *base.Module, l0 int32) {
	a := m.M
	var j, k, e, l, f, t, n, o, u, v, w, p, x, y, z, q int32
	var d, g, c, h, r, s, b, A, i, B, C int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
	} else {
		l = -4
		f = l0 + l
		t = *(*int32)(unsafe.Add(a, uint32(f)))
		n = t & l
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = e + 4
		u = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = u&3 | n
		v = 0
		*(*int32)(unsafe.Add(a, uint32(k))) = v
		w = *(*int32)(unsafe.Add(a, _consts[20]))
		p = w + 3824
		x = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = x + -1
		y = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = y & 1
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if z == 0 {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if j < 1 {
		i = q
	} else {
		d = j
		g = q
		for {
			c = *(*int32)(unsafe.Add(a, uint32(g)))
			if c == 0 {
				b = d
			} else {
				if c == 19635428 {
					b = d
				} else {
					h = d + -1
					r = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < r {
						b = h
					} else {
						s = r + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = s
						if s != 0 {
							b = h
						} else {
							Fn2323(m, c)
							a = m.M
							b = h
						}
					}
				}
			}
			if 0 < b {
				d = b
				g = g + 8
				continue
			}
			break
			break
		}
		A = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		i = A
	}
	if i == l0+32 {
	} else {
		Fn2582(m, i)
		a = m.M
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+160)))
	m.T0[C].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn2692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, t, f, g, u, v, w, h, x, K, y, i, j, z, A, k int32
	var l, B, C, D, n, E, L, F, o, p, N, O, G, b, P, Q int32
	var R, d, H, S, e, q, r, s, I, J, T int32
	_, _ = N, R
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19634640 {
		goto a
	}
	if c == 19635216 {
		goto a
	}
	t = 19634640
	f = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if f != 0 {
		goto f
	}
	g = c
g:
	if g != t {
		goto h
	}
	j = 1
d:
	if j != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = 19635216
	k = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if k != 0 {
		goto i
	}
	l = z
j:
	if l != A {
		goto k
	}
	p = 1
e:
	if p == 0 {
		N = 0
		O = m.G0
		G = 16
		b = O - G
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937459
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3131
		P = *(*int32)(unsafe.Add(a, _consts[4]))
		Q = *(*int32)(unsafe.Add(a, _consts[12]))
		R = Fn4459(m, P, Q, 16855515, b)
		a = m.M
		m.G0 = b + G
		return -1
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if H < d {
		I = d
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = S + d<<3
	q = d
m:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == 0 {
		goto n
	}
	if r != 19635428 {
		goto o
	}
n:
	s = q + 1
	if s <= H {
		e = e + 8
		q = s
		goto m
	}
	I = s
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
	return 0
b:
	j = i
	goto d
f:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if w < 1 {
		i = v
		goto b
	}
	h = f + 16
	x = w
p:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == t {
		goto q
	}
	y = x + -1
	if y == 0 {
		i = v
		goto b
	}
	h = h + 4
	x = y
	goto p
r:
	i = 0
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if u != 0 {
		g = u
		goto g
	}
	goto r
q:
	j = 1
	goto d
c:
	p = o
	goto e
i:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if D < 1 {
		o = C
		goto c
	}
	n = k + 16
	E = D
s:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if L == A {
		goto t
	}
	F = E + -1
	if F == 0 {
		o = C
		goto c
	}
	n = n + 4
	E = F
	goto s
u:
	o = 0
	goto c
k:
	B = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if B != 0 {
		l = B
		goto j
	}
	goto u
t:
	p = 1
	goto e
o:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + J
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	T = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = T
	return J
}
func Fn2723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, g, h, t, u, i, c, v, j, w, x, k, e, l int32
	var n, y, o, f, p, q, z, d int32
	_ = y
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if s != 19646544 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if g != -1 {
		q = g
		goto c
	}
d:
	h = Fn2347(m, l1)
	a = m.M
	if h != -1 {
		q = h
		goto c
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	i = u + 88
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if v == j {
		goto e
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	k = x + 88
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	if e == w {
		goto b
	}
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
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	z = Fn2663(m, l0, l1, q, b+12)
	a = m.M
	d = z
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	y = Fn4454(m, j, 17017394, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		d = -1
		goto a
	}
	f = -1
	p = o + f
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		d = f
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = f
	goto a
}
func Fn2730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, g, p, d, F, h, q, r, s, e, t, G, u, i, j, b int32
	var k, H, v, w, x, y, z, A, l, B, I, C, J, f, n, c int32
	var D, E int32
	if l2 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
g:
	if l2 < 1 {
		c = l0
		goto b
	}
	g = l1
	p = l2
	d = l0
h:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	h = Fn2705(m, d, F)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	if h == 0 {
		goto i
	}
	s = p + -1
	if s == 0 {
		c = h
		goto b
	}
	g = g + 4
	p = s
	d = h
	goto h
b:
	Fn2713(m, l0, c)
	a = m.M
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
	return 19619644
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19634640 {
		i = e
		goto e
	}
	if e == 19635216 {
		i = e
		goto e
	}
	t = 19634640
	G = Fn2866(m, e, t)
	a = m.M
	if G != 0 {
		goto j
	}
	u = 19635216
k:
	i = u
e:
	j = 0
	b = Fn2863(m, i, j)
	a = m.M
	if b == j {
		f = j
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = k
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	H = Fn2697(m, b, l0)
	a = m.M
	if -1 < H {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		f = k
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		f = k
		goto a
	}
	Fn2323(m, b)
	a = m.M
	n = 0
m:
	if n != 0 {
		c = n
		goto b
	}
	return 0
i:
	return 0
j:
	u = t
	goto k
a:
	n = f
	goto m
l:
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	l = b + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	B = b + -4
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | I&3
	C = x + 3824
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	f = b
	goto a
}
func Fn2750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, i, c, f, g, b, d, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if -1 < e {
		goto c
	}
	h = e + l0
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if -1 < h {
		goto a
	}
	i = l3 >> 31
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
a:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if -1 < c {
		goto e
	}
	f = c + l0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if -1 < f {
		b = f
		goto b
	}
	g = l3 >> 31
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	b = g
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if -1 < l3 {
		goto g
	}
	if b < d {
		goto h
	}
	return 0
c:
	if e < l0 {
		goto a
	}
	i = l3>>31 + l0
	goto d
e:
	if c < l0 {
		b = c
		goto b
	}
	g = l3>>31 + l0
	goto f
g:
	if d < b {
		goto i
	}
	return 0
h:
	j = base.I32_div_s(d+(b^-1), 0-l3)
	return j + 1
i:
	k = base.I32_div_s(b+(d^-1), l3)
	return k + 1
}
func Fn2753(m *base.Module, l0 int32) {
	a := m.M
	var i, c, j, d, C, k, l, D, E, F, n, G, H, e, o, p int32
	var f, q, r, g, s, t, b, I, J, K, u, v, h, w, L, x int32
	var N, y, O, P, z, Q, R, A, B int32
	i = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
	} else {
		j = -4
		d = l0 + j
		C = *(*int32)(unsafe.Add(a, uint32(d)))
		k = C & j
		*(*int32)(unsafe.Add(a, uint32(k))) = c
		l = c + 4
		D = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = D&3 | k
		E = 0
		*(*int32)(unsafe.Add(a, uint32(i))) = E
		F = *(*int32)(unsafe.Add(a, _consts[20]))
		n = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = G + -1
		H = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = H & 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(e))) = p
		if p != 0 {
		} else {
			Fn2323(m, e)
			a = m.M
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
	} else {
		r = q + -1
		*(*int32)(unsafe.Add(a, uint32(f))) = r
		if r != 0 {
		} else {
			Fn2323(m, f)
			a = m.M
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
	} else {
		t = s + -1
		*(*int32)(unsafe.Add(a, uint32(g))) = t
		if t != 0 {
		} else {
			Fn2323(m, g)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, _consts[20]))
	I = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	if I != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		u = *(*int32)(unsafe.Add(a, uint32(K+84)))
		v = l0 + -8
		h = *(*int32)(unsafe.Add(a, uint32(v)))
		if h == 0 {
		} else {
			w = -4
			L = *(*int32)(unsafe.Add(a, uint32(l0+w)))
			x = L & w
			*(*int32)(unsafe.Add(a, uint32(x))) = h
			N = 0
			*(*int32)(unsafe.Add(a, uint32(v))) = N
			y = h + 4
			O = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(y))) = O&3 | x
			P = *(*int32)(unsafe.Add(a, _consts[20]))
			z = P + 3824
			Q = *(*int32)(unsafe.Add(a, uint32(z)))
			*(*int32)(unsafe.Add(a, uint32(z))) = Q + -1
		}
		R = *(*int32)(unsafe.Add(a, _consts[20]))
		A = R + 3752
		B = *(*int32)(unsafe.Add(a, uint32(A)))
		if B < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
		}
		Fn2592(m, l0+(u<<17>>31-base.B2i32(u&24 != 0))<<3)
		a = m.M
		return
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = l0
	return
}
func Fn2796(m *base.Module, l0 int32) {
	a := m.M
	var p, c, g, h, i, d, b, q, r, s, j, t, e, k, f, u int32
	var l, n, v, w, x, o, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p != 19637168 {
		goto a
	}
	c = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h < 1 {
		e = g
		goto b
	}
	i = h
	d = l0 + 16
c:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto a
	}
	q = Fn4585(m, b)
	a = m.M
	if q == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if r != 19637168 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+-8)))
	if s != 0 {
		goto a
	}
d:
	j = i + -1
	if j != 0 {
		i = j
		d = d + 4
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	e = t
b:
	k = -4
	f = l0 + k
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	l = u & k
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	n = e + 4
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v&3 | l
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	o = x + 3824
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y + -1
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z & 1
a:
	return
}
func Fn2819(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, y, h, i, j, k, z, A, l, B, C, b, n, o int32
	var c, p, D, E, q, r, e, s, F, t, G, u, H, I, v, J int32
	var K, w, x int32
	f = 0
	g = -4
	d = l0 + g
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	l = A + 3824
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = B + -1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == f {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	if 9 < uint32(p) {
		E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		q = *(*int32)(unsafe.Add(a, uint32(E+84)))
		r = l0 + -8
		e = *(*int32)(unsafe.Add(a, uint32(r)))
		if e == 0 {
		} else {
			s = -4
			F = *(*int32)(unsafe.Add(a, uint32(l0+s)))
			t = F & s
			*(*int32)(unsafe.Add(a, uint32(t))) = e
			G = 0
			*(*int32)(unsafe.Add(a, uint32(r))) = G
			u = e + 4
			H = *(*int32)(unsafe.Add(a, uint32(u)))
			*(*int32)(unsafe.Add(a, uint32(u))) = H&3 | t
			I = *(*int32)(unsafe.Add(a, _consts[20]))
			v = I + 3824
			J = *(*int32)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(v))) = J + -1
		}
		K = *(*int32)(unsafe.Add(a, _consts[20]))
		w = K + 3752
		x = *(*int32)(unsafe.Add(a, uint32(w)))
		if x < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(w))) = x + -1
		}
		Fn2592(m, l0+(q<<17>>31-base.B2i32(q&24 != 0))<<3)
		a = m.M
		return
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = l0
	return
}
func Fn2839(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, D, E, i, f, j, k, F, l, n, o, G, d, e, H, I int32
	var p, b, q, r, s, t, u, g, v, J, w, K, c, L, N, O int32
	var x, h, y, z, P, A, B int32
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if C&2 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[20]))
	E = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	i = E + -1
	f = D + i*28
	j = f + 91548
	if 10 < uint32(i) {
		goto c
	}
	k = f + 97240
d:
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	if F == l0 {
		goto e
	}
	l = k
f:
	n = l + 20
g:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		B = o
		goto a
	}
	G = 0
	d = *(*int32)(unsafe.Add(a, _consts[20]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	if e == G {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = I + -1
	Fn2386(m, e)
	a = m.M
	b = e
i:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	v = b + -4
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | J&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = q
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q
	w = r + 3824
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	c = b
j:
	if c != 0 {
		goto k
	}
	return 0
b:
	n = l0 + 180
	goto g
c:
	k = j
	goto d
e:
	l = j
	goto f
a:
	return B
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if L&2 == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	O = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	x = O + -1
	h = N + x*28
	y = h + 91548
	if 10 < uint32(x) {
		goto m
	}
	z = h + 97240
n:
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	if P == l0 {
		goto o
	}
	A = z
p:
	*(*int32)(unsafe.Add(a, uint32(A+20))) = c
	return c
h:
	p = Fn4588(m, 19611248)
	a = m.M
	if p != 0 {
		b = p
		goto i
	}
	Fn1928(m, 19614452)
	a = m.M
	c = 0
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l0+180))) = c
	B = c
	goto a
m:
	z = y
	goto n
o:
	A = y
	goto p
}
func Fn2848(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	b = *(*int32)(unsafe.Add(a, _consts[20]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	if c != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
		if d != 0 {
			e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
			if e != 0 {
				f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
				if f != 0 {
					g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
					if g != 0 {
						h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
						if h != 0 {
							i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
							if i != 0 {
								j = *(*int32)(unsafe.Add(a, _consts[90]))
								Fn4467(m, j, 16904524)
								a = m.M
								return -1
							}
							*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = l0
							return 7
						}
						*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = l0
						return 6
					}
					*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = l0
					return 5
				}
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = l0
				return 4
			}
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = l0
			return 3
		}
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l0
		return 2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = l0
	return 1
}
func Fn2850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, E, F, G, c, H, n, I, J, K, o, L, p, q, g int32
	var r, N, O, s, P, t, d, Q, h, i, u, v, w, e, R, x int32
	var y, z, j, A, k, f, B, S, T, C, U, V, l int32
	_, _ = J, Q
	D = m.G0
	b = D - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if F < 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, G, 16893359)
	a = m.M
	l = -1
b:
	m.G0 = b + 16
	return l
e:
	if uint32(l0) <= 7 {
		goto f
	}
	n = 16935272
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = Fn4454(m, I, n, b)
	a = m.M
	l = -1
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(l1+192)))
	if K != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if o&4096 == 0 {
		goto a
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l1+206))))
	if 999 < uint32(L) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+168)))
	q = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if q < 1 {
		t = o
		goto i
	}
	g = p + 16
	r = q
j:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = Fn2851(m, c, N)
	a = m.M
	if O == 0 {
		goto a
	}
	s = r + -1
	if s != 0 {
		g = g + 4
		r = s
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	t = P
i:
	if t&256 == 0 {
		goto k
	}
l:
	d = *(*int32)(unsafe.Add(a, _consts[91]))
	if 131070 < uint32(d) {
		goto a
	}
	Q = 5888
	h = d + 1
	i = *(*int32)(unsafe.Add(a, _consts[91]))
	if i == d {
		goto m
	}
	u = i
n:
	*(*int32)(unsafe.Add(a, _consts[91])) = u
	if i != d {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, _consts[20]))
	w = *(*int32)(unsafe.Add(a, uint32(l1+192)))
	if w != 0 {
		z = w
		j = v
		A = h
		goto c
	}
	k = v
	f = h
d:
	*(*int32)(unsafe.Add(a, uint32(l1+192))) = f
	B = l1 + 206
	S = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	T = S + 1
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(k+f&4095<<2)+uint32(_consts[92]))) = l1
a:
	C = l1 + 204
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	V = int32(int64(U) | int64(int32(1)<<(uint(l0)%32)))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(V)
	l = 0
	goto b
f:
	c = *(*int32)(unsafe.Add(a, _consts[20]))
	H = *(*int32)(unsafe.Add(a, uint32(c+l0<<2)+uint32(_consts[93])))
	if H != 0 {
		goto h
	}
	n = 16935125
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(j+z&4095<<2)+uint32(_consts[92]))) = 0
	k = j
	f = A
	goto d
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = e + 1
	R = 0
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	y = *(*int32)(unsafe.Add(a, uint32(l1+192)))
	if y == R {
		k = x
		f = e
		goto d
	}
	z = y
	j = x
	A = e
	goto c
m:
	u = h
	goto n
}
func Fn2867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, j, g, q, k, r, c, d, B, C, h, s, n, D, E, F int32
	var G, H, e, I, J, K, L, o, t, u, v, i, l, w, b, N int32
	var x, O, p, y, z, f int32
	_ = G
	A = m.G0
	j = A - 16
	m.G0 = j
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = 12
	k = j + q
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	c = *(*int32)(unsafe.Add(a, uint32(g+192)))
	d = r + (c^int32(uint32(l1)>>3))&4095*q
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	if B != c {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	if C != l1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	if h != 0 {
		goto h
	}
	n = 1
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = n
f:
	i = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if i != 1 {
		goto i
	}
	f = 0
a:
	m.G0 = j + 16
	return f
d:
	if c != 0 {
		e = c
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(g+206))))
	if 999 < uint32(D) {
		e = c
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if E != 19646544 {
		e = c
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < F {
		e = c
		goto c
	}
	G = Fn2851(m, r, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g+192)))
	e = H
c:
	I = Fn2871(m, g, l1, k)
	a = m.M
	if -1 < I {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto f
h:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(s < 1073741824) {
		n = h | 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	n = h
	goto e
j:
	if e == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if J != 19646544 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < K {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96]))) = L & -2
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95]))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97]))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	if v != 0 {
		goto b
	}
	Fn2323(m, o)
	a = m.M
b:
	goto f
i:
	if i&1 == 0 {
		goto l
	}
	l = i & -2
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		b = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	b = l
g:
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	x = *(*int32)(unsafe.Add(a, uint32(N+136)))
	if x != 0 {
		goto m
	}
	f = b
	goto a
l:
	if i != 0 {
		b = i
		goto g
	}
	f = 0
	goto a
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, O)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		f = p
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		f = p
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = p
	goto a
}
func Fn2885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, d, g, h, i, j, e, k, l, n, o, p, q, c int32
	_, _ = j, q
	f = m.G0
	b = f - 32
	m.G0 = b
	if l0 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if g == 19 {
			e = -1
			k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
			switch k + e {
			case 0:
				l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				*(*int32)(unsafe.Add(a, uint32(l2))) = l
				c = 0
			default:
				o = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*int32)(unsafe.Add(a, uint32(b))) = o
				p = *(*int32)(unsafe.Add(a, _consts[12]))
				q = Fn4454(m, p, 17017203, b)
				a = m.M
				c = e
			case 8:
				n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				*(*int32)(unsafe.Add(a, uint32(l2))) = n + l1
				c = 0
			}
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
			i = *(*int32)(unsafe.Add(a, _consts[12]))
			j = Fn4454(m, i, 16949123, b+16)
			a = m.M
			c = -1
		}
	} else {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = d
		c = d
	}
	m.G0 = b + 32
	return c
}
func Fn2907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, c, o, g, h, d, i, j, p, e, q, k, r, s int32
	var t, u, f int32
	_ = u
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if n&2 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if o == l1 {
		f = c
		goto b
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	h = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if h < 2 {
		goto a
	}
	d = g + 20
	i = h + -1
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if p&2 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+448)))
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if q == l1 {
		f = e
		goto b
	}
c:
	k = i + -1
	if k != 0 {
		d = d + 4
		i = k
		goto e
	}
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Fn4454(m, t, 16899538, b)
	a = m.M
	f = s
b:
	m.G0 = b + 16
	return f
}
func Fn2959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, e, g, d, h, i, j, k, l, n, o, p, q, b int32
	_ = q
	f = m.G0
	c = f - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g != 0 {
		goto b
	}
	d = 0
	if l2 == d {
		b = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&32 == 0 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if j == 0 {
		b = d
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(e+148)))
	if k == 1176 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, l, 17011244)
	a = m.M
d:
	b = -1
a:
	m.G0 = c + 16
	return b
c:
	n = *(*int32)(unsafe.Add(a, uint32(e+156)))
	if n != 1177 {
		b = 0
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn4454(m, p, 17011318, c)
	a = m.M
	goto d
}
func Fn2964(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, f, i, d, g, j, e, k, l, n, c int32
	_ = n
	h = m.G0
	b = h - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if f&16384 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if i != 0 {
		goto b
	}
	e = 16855556
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = Fn4454(m, l, e, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	if f&16 == 0 {
		goto d
	}
	if d == -1 {
		goto e
	}
	e = 16888082
	goto c
d:
	if d <= 7 {
		goto f
	}
	c = 0
	goto a
e:
	c = 0
	goto a
f:
	g = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if g < j+d {
		c = g
		goto a
	}
	e = 16868553
	goto c
}
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n, o, e, p, d int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 19637168 {
		c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if uint32(c+-1) < 2 {
			n = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			if c != 2 {
				e = 19619644
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l1+20)))
				e = o
			}
			p = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, n, e)
			a = m.M
			d = p
		} else {
			*(*int64)(unsafe.Add(a, uint32(b))) = 8589934593
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
			j = 0
			k = *(*int32)(unsafe.Add(a, _consts[0]))
			l = Fn4454(m, k, 16914224, b)
			a = m.M
			d = j
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, i, 16900653)
		a = m.M
		d = h
	}
	m.G0 = b + 16
	return d
}
func Fn3088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n, o, e, p, d int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 19637168 {
		c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if uint32(c+-1) < 2 {
			n = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			if c != 2 {
				e = 19619644
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l1+20)))
				e = o
			}
			p = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, n, l0, e)
			a = m.M
			d = p
		} else {
			*(*int64)(unsafe.Add(a, uint32(b))) = 8589934593
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
			j = 0
			k = *(*int32)(unsafe.Add(a, _consts[0]))
			l = Fn4454(m, k, 16914224, b)
			a = m.M
			d = j
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, i, 16900653)
		a = m.M
		d = h
	}
	m.G0 = b + 16
	return d
}
func Fn3125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, i, A, B, C, D, j, k, l, E, f, c int32
	var n, F, h, o, p, G, H, I, J, q, K, L, N, d, r, s int32
	var e, t, O, u, P, v, Q, g int32
	_, _ = C, N
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 19637168 {
		goto e
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, z, 16900653)
	a = m.M
	g = y
b:
	m.G0 = b + 16
	return g
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if i != 1 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17038680
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[0]))
		C = Fn4454(m, B, 16914567, b)
		a = m.M
		g = A
		goto b
	}
	D = 0
	j = 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	E = m.G0
	f = E - j
	m.G0 = f
	c = Fn509(m, k)
	a = m.M
	if c != 0 {
		goto f
	}
	e = -1
c:
	m.G0 = f + 16
	if e != -1 {
		goto g
	}
	t = 0
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if u == t {
		v = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = P
h:
	if v != 0 {
		g = D
		goto b
	}
g:
	Q = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	g = Q
	goto b
f:
	n = Fn1792(m, c)
	a = m.M
	if n != -1 {
		d = n
		goto d
	}
	F = 0
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if o == F {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if p == 0 {
		goto a
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	I = Fn4470(m, p, H)
	a = m.M
	if I == G {
		goto a
	}
	Fn4460(m, h)
	a = m.M
	if l != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if J&3 == 2 {
		goto j
	}
	q = 2147483647
k:
	d = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		e = d
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		e = d
		goto c
	}
	Fn2323(m, c)
	a = m.M
	e = d
	goto c
a:
	d = -1
	goto d
i:
	K = *(*int32)(unsafe.Add(a, uint32(k+4)))
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	N = Fn4459(m, h, l, 16846570, f)
	a = m.M
	goto a
j:
	q = -2147483648
	goto k
}
func Fn3128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, o, A, h, i, B, C, e, D, p, j, q, r, d, E int32
	var s, t, k, l, u, b, F, G, f, v, w, n, x, y, g int32
	_, _ = D, E
	z = m.G0
	c = z - 16
	m.G0 = c
	o = -1
	if 1029 < uint32(l1+5) {
		goto d
	}
	b = l1<<4 + 19674560
a:
	if b == 0 {
		g = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	if l2 != 0 {
		goto e
	}
	F = Fn2970(m, 19700000, c+4, 2)
	a = m.M
	f = F
f:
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
	if f == 0 {
		g = o
		goto b
	}
	n = 0
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		g = n
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		g = n
		goto b
	}
	Fn2323(m, f)
	a = m.M
	g = n
b:
	m.G0 = c + 16
	return g
d:
	if 2147483646 < uint32(l1+1073741823) {
		goto g
	}
	A = 0
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	if i == A {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40]))) = C + -1
	Fn2386(m, i)
	a = m.M
	j = i
i:
	q = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = l1 ^ q - q
	r = 8
	*(*int32)(unsafe.Add(a, uint32(j+r))) = int32(uint32(l1)>>30)&2 | r
	b = j
	goto a
g:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto j
	}
	E = Fn4493(m)
	a = m.M
	b = 0
	goto a
h:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		D = Fn4493(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = p + 1
k:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto i
j:
	s = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	t = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = t + 1
l:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(l1)>>30)&2 | 16
	k = d + 12
	l = l1 ^ s - s
m:
	*(*int32)(unsafe.Add(a, uint32(k))) = l & 1073741823
	u = int32(uint32(l) >> 30)
	if u != 0 {
		k = k + 4
		l = u
		goto m
	}
	b = d
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	G = Fn2970(m, 19703516, c+4, 3)
	a = m.M
	f = G
	goto f
}
func Fn3131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, b, d, n, o, p, q, r, g, s, h, t, i, u, e int32
	var j, k, c int32
	_ = r
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	d = Fn2876(m, l0, 19699824, l1, b+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == f {
		if d != 0 {
			e = Fn2345(m, d)
			a = m.M
			j = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < j {
				c = e
			} else {
				k = j + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = k
				if k != 0 {
					c = e
				} else {
					Fn2323(m, d)
					a = m.M
					c = e
				}
			}
		} else {
			g = 0
			s = *(*int32)(unsafe.Add(a, _consts[4]))
			h = *(*int32)(unsafe.Add(a, uint32(s+88)))
			if h == g {
				i = g
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(h+4)))
				i = t
			}
			if i != 0 {
				c = -1
			} else {
				u = Fn595(m, l0, l1, 3)
				a = m.M
				c = u
			}
		}
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		p = *(*int32)(unsafe.Add(a, uint32(o+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		r = Fn4454(m, q, 16843499, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn3132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, e, o, p, q, r, f, d, s, g, t, h int32
	var i, c int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 19637168 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, n, 16900653)
	a = m.M
	c = l
a:
	m.G0 = b + 16
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if e != 1 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17038680
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = Fn4454(m, p, 16914567, b)
		a = m.M
		c = o
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	f = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, r)
	a = m.M
	if f != -1 {
		goto c
	}
	d = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if g == d {
		h = d
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = t
d:
	if h != 0 {
		c = d
		goto a
	}
c:
	if f != 0 {
		goto e
	}
	i = 19571624
f:
	c = i
	goto a
e:
	i = 19571608
	goto f
}
func Fn3142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	b = 0
a:
	return b
}
func Fn3144(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, aa, j, c, h, v, w, o, p, x, y, z, A, B, C, b int32
	var D, ab, i, ac, k, l, ad, ae, E, d, F, q, G, H, I, n int32
	var af, ag, r, J, K, L, N, O, P, s, Q, ah, R, ai, e, S int32
	var T, t, u, U, V, W, X, Y, Z, f int32
	g = 0
	aa = m.G0
	j = aa - 16
	m.G0 = j
	c = Fn4798(m, 16879333)
	a = m.M
	if c == g {
		b = g
		goto a
	}
	h = Fn2348(m, c, 16872680)
	a = m.M
	if h != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		b = g
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	o = 0
	if w == o {
		B = o
		C = c
		goto c
	}
	b = o
a:
	if b == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	D = 1
	ab = m.G0
	i = ab - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	ac = 0
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	if l == ac {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))) = ae + -1
	Fn2386(m, l)
	a = m.M
	d = l
k:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	F = D
	q = d + 16
	G = 0
l:
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H + 4
	I = 1
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	if G&I != 0 {
		r = I
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+85))))
	r = int32(uint32(ag&64) >> 6)
m:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
n:
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	K = F + -1
	if K != 0 {
		F = K
		q = q + 4
		G = r
		goto l
	}
	if r == 0 {
		e = d
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[20]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	s = d + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = s
	Q = d + -4
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | ah&3
	R = L + 3824
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	e = d
d:
	m.G0 = i + 16
	if e != 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		f = g
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	t = 0
	if T == t {
		Y = b
		Z = t
		goto e
	}
	f = t
b:
	m.G0 = j + 16
	return f
c:
	Fn2323(m, C)
	a = m.M
	b = B
	goto a
i:
	p = Fn506(m, h, l0)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		b = p
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		b = p
		goto a
	}
	B = p
	C = h
	goto c
e:
	Fn2323(m, Y)
	a = m.M
	f = Z
	goto b
o:
	u = Fn591(m, e)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		f = u
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		f = u
		goto b
	}
	Y = e
	Z = u
	goto e
h:
	e = 0
	goto d
j:
	E = Fn4590(m, 19637168, D)
	a = m.M
	if E != 0 {
		d = E
		goto k
	}
	goto h
	goto h
}
func Fn3151(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, l, e, n, f, o, g, p, h, q, i, r, j, k, s int32
	var b int32
	d = 0
	c = -1
	l = Fn2882(m, d, 19643084, d, d, d)
	a = m.M
	if l == 0 {
		b = c
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = l
		e = 0
		n = Fn2882(m, e, 19643104, e, e, e)
		a = m.M
		if n == 0 {
			b = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = n
			f = 0
			o = Fn2882(m, f, 19643124, f, f, f)
			a = m.M
			if o == 0 {
				b = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = o
				g = 0
				p = Fn2882(m, g, 19643144, g, g, g)
				a = m.M
				if p == 0 {
					b = c
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))) = p
					h = 0
					q = Fn2882(m, h, 19643164, h, h, h)
					a = m.M
					if q == 0 {
						b = c
					} else {
						*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104]))) = q
						i = 0
						r = Fn2882(m, i, 19643184, i, i, i)
						a = m.M
						if r == 0 {
							b = c
						} else {
							*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = r
							j = 0
							k = Fn2882(m, j, 19643204, j, j, j)
							a = m.M
							if k == 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = k
							}
							if k != 0 {
								s = 0
							} else {
								s = -1
							}
							b = s
						}
					}
				}
			}
		}
	}
	return b
}
func Fn3160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, e, f, y, c, g, l, n, z, A, o, p, b, q int32
	var B, r, s, t, u, v, h, w, C, x, D, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		i = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	return d
a:
	return i
c:
	k = 24
	e = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	f = 0
	y = *(*int32)(unsafe.Add(a, _consts[20]))
	c = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	g = *(*int32)(unsafe.Add(a, uint32(c+84)))
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if g&4 == f {
		p = l
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+444)))
	z = *(*int32)(unsafe.Add(a, uint32(n+16)))
	A = *(*int32)(unsafe.Add(a, uint32(n+12)))
	o = z + A
	p = l + o<<2 + (o+3)&-4 + 4
d:
	b = Fn4589(m, p, (int32(uint32(g)>>14)&1+base.B2i32(g&k != f))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
e:
	Fn2386(m, b)
	a = m.M
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if B&4 == 0 {
		goto b
	}
	Fn2054(m, b, c)
	a = m.M
b:
	if b == 0 {
		i = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
f:
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	w = b + -4
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | C&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	x = s + 3824
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	i = b
	goto a
}
func Fn3250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	var c, d, e, f, g, h, i, j, k, q, l, n, r, o, p int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l1 + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&64 != 0 {
		i = 127
	} else {
		e = 2
		f = int32(uint32(d)>>(uint(e)%32)) & 7
		if f == e {
			g = 65535
		} else {
			g = 1114111
		}
		if f == 1 {
			h = 255
		} else {
			h = g
		}
		i = h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j&32 == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l1+28)))
		l = q
	} else {
		if j&64 != 0 {
			k = 20
		} else {
			k = 28
		}
		l = l1 + k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l
	n = 16
	r = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	o = 8
	p = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = p
	*(*int32)(unsafe.Add(a, uint32(l0+n))) = p
	*(*int32)(unsafe.Add(a, uint32(l0+o))) = int32(uint32(r)>>2) & 7
	return
}
func Fn3253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, i, f, j, k, c, d, l, n, e int32
	b = l1
	if !(uint32(b) < 1114112) {
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, g, 17019123)
		a = m.M
		return -1
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(h) < uint32(b) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < i-f {
		c = f
		goto a
	}
c:
	j = Fn3247(m, l0, 1, b)
	a = m.M
	if 0 <= j {
		goto d
	}
	return -1
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch l + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d+c<<2))) = b
	e = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = e + 1
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = k
	goto a
f:
	*(*uint16)(unsafe.Add(a, uint32(d+c<<1))) = uint16(b)
	e = c
	goto b
e:
	*(*uint8)(unsafe.Add(a, uint32(d+c))) = uint8(b)
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = n
	goto b
}
func Fn3335(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, x, y, n, o, p, k, q, r, s, l, f, h, i, j, e int32
	var z, b, A, t, u, B, C, D, E, F, G, c, g, v, H, w int32
	var I int32
	d = l0
	if !(uint32(d) < 1114112) {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, y, 17019090)
		a = m.M
		return x
	}
	if 255 < uint32(d) {
		goto c
	}
	if uint32(d) < 128 {
		goto d
	}
	n = d<<5 + 19723380
e:
	return n
c:
	o = 1
	if 128 <= uint32(d) {
		goto f
	}
	p = 1
	f = 20
	h = p
	i = 0
	j = 64
	e = p
b:
	if uint32(o) < uint32(int32(uint32(f^2147483647)>>(uint(base.I32_ctz(e))%32))) {
		goto g
	}
	z = Fn4493(m)
	a = m.M
	c = z
a:
	if c != 0 {
		goto h
	}
	return 0
d:
	n = d*24 + 19724404
	goto e
h:
	g = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if g&28 != 8 {
		goto i
	}
	if g&32 == 0 {
		goto j
	}
	if g&64 != 0 {
		goto k
	}
	v = 28
l:
	*(*uint16)(unsafe.Add(a, uint32(c+v))) = uint16(d)
	return c
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, G, 16782867)
	a = m.M
	c = F
	goto a
f:
	k = 28
	if !(256 <= uint32(d)) {
		q = 1
		r = 0
		f = k
		h = q
		i = r
		j = r
		e = q
		goto b
	}
	if !(65536 <= uint32(d)) {
		s = 0
		f = k
		h = s
		i = 1
		j = s
		e = 2
		goto b
	}
	if 1114112 <= uint32(d) {
		goto m
	}
	l = 0
	f = k
	h = l
	i = l
	j = l
	e = 4
	goto b
g:
	b = Fn2589(m, f+e*2)
	a = m.M
	if b == 0 {
		A = Fn4493(m)
		a = m.M
		c = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19646544
	t = *(*int32)(unsafe.Add(a, _consts[107]))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = t + 1
n:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = o
	u = b + 16
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B&-256 | e<<2 | j | 32
	if !(127 < uint32(d)) {
		C = 0
		*(*uint8)(unsafe.Add(a, uint32(b+21))) = uint8(C)
		c = b
		goto a
	}
	if h != 0 {
		D = 0
		*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(D)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if i != 0 {
		E = 0
		*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(E)
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	c = b
	goto a
i:
	if g&32 == 0 {
		goto o
	}
	if g&64 != 0 {
		goto p
	}
	w = 28
q:
	*(*int32)(unsafe.Add(a, uint32(c+w))) = d
	return c
j:
	H = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(d)
	return c
k:
	v = 20
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	return c
p:
	w = 20
	goto q
}
func Fn3366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var D, b, h, k, E, F, G, l, H, I, J, K, d, p, q, L int32
	var N, O, r, n, P, Q, e, s, t, R, S, T, u, o, U, f int32
	var v, w, V, W, X, x, y, i, g, z, A, c, j, B, C int32
	_, _, _, _ = E, O, T, X
	D = m.G0
	b = D - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto g
	}
	k = 16
	*(*int32)(unsafe.Add(a, uint32(b+k))) = l5
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[108]))
	G = m.G0
	l = G - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = Fn910(m, H, F, 16811062, b)
	a = m.M
	m.G0 = l + k
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
a:
	m.G0 = b + 32
	return
g:
	J = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(h+4)))
	q = *(*int32)(unsafe.Add(a, _consts[31]))
	if p == q {
		goto c
	}
	L = Fn2866(m, p, q)
	a = m.M
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16839426
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = Fn4454(m, N, 16954339, d)
	a = m.M
	r = -1
h:
	m.G0 = d + 16
	if r != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = 0
	Q = m.G0
	e = Q - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(n+4)))
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	if s == t {
		goto e
	}
	R = Fn2866(m, s, t)
	a = m.M
	if R != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16839426
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = Fn4454(m, S, 16954339, e)
	a = m.M
	u = -1
i:
	m.G0 = e + 16
	if u != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = m.G0
	f = U - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(o+4)))
	w = *(*int32)(unsafe.Add(a, _consts[31]))
	if v == w {
		goto f
	}
	V = Fn2866(m, v, w)
	a = m.M
	if V != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 16839426
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	X = Fn4454(m, W, 16954339, f)
	a = m.M
	c = -1
b:
	m.G0 = f + 16
	if c == 0 {
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto a
	}
	Fn2323(m, j)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(h+44))) = l3
	r = J
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(n+48))) = l4
	u = P
	goto i
f:
	x = Fn3310(m, l5)
	a = m.M
	if x == 0 {
		c = -1
		goto b
	}
	y = o + 52
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	g = 0
	if i == g {
		c = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		c = g
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		c = g
		goto b
	}
	Fn2323(m, i)
	a = m.M
	c = g
	goto b
}
func Fn3369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, j, d, u, v, w, x, y, e, k, l, g, f, h, n, o int32
	var p, z, b, q, A, B, i, C, D, r, s, c int32
	_ = D
	t = m.G0
	j = 16
	d = t - j
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&j != 0 {
		if l1 != 0 {
			g = l1
		} else {
			g = 16980459
		}
		f = Fn4105(m, g)
		a = m.M
		if f != 0 {
			h = *(*int32)(unsafe.Add(a, uint32(f+16)))
			n = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < n {
			} else {
				o = n + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = o
				if o != 0 {
				} else {
					Fn2323(m, f)
					a = m.M
				}
			}
			p = *(*int32)(unsafe.Add(a, uint32(h)))
			if 1073741823 < p {
			} else {
				*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
			}
			z = Fn4117(m, l0, h, g, l2)
			a = m.M
			b = z
		} else {
			b = 0
		}
		if b != 0 {
			q = *(*int32)(unsafe.Add(a, uint32(b+4)))
			A = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
			if A&16 == 0 {
				B = *(*int32)(unsafe.Add(a, uint32(q+12)))
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
				i = 0
				C = *(*int32)(unsafe.Add(a, _consts[0]))
				D = Fn4454(m, C, 16818737, d)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < r {
					c = i
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = s
					if s != 0 {
						c = i
					} else {
						Fn2323(m, b)
						a = m.M
						c = i
					}
				}
			} else {
				c = b
			}
		} else {
			c = 0
		}
	} else {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[0]))
		y = *(*int32)(unsafe.Add(a, _consts[4]))
		e = Fn3310(m, 16861263)
		a = m.M
		if e == w {
		} else {
			Fn4458(m, y, x, e)
			a = m.M
			k = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < k {
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = l
				if l != 0 {
				} else {
					Fn2323(m, e)
					a = m.M
				}
			}
		}
		c = 0
	}
	m.G0 = d + 16
	return c
}
func Fn3392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, x, T, U, V, W, b, X, l, Y, Z, g, h, f, y, z int32
	var A, B, n, d, C, o, i, D, E, F, G, p, q, aa, H, I int32
	var J, j, r, s, ab, K, L, t, c, u, ac, N, ad, O, ae, P int32
	var af, Q, e, k, ag, R, S, ah, v int32
	if l2 != 0 {
		goto g
	}
	w = 0
	if l5 == w {
		v = w
		goto b
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = x
	return x
b:
	return v
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(T) < 127 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l2 <= U-V {
		goto i
	}
h:
	W = Fn3247(m, l0, l2, 127)
	a = m.M
	if !(0 <= W) {
		return -1
	}
i:
	b = l1 + l2
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if X != 1 {
		S = l1
		goto d
	}
	l = l0 + 20
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	g = Y + Z
	if (g|l1)&3 != 0 {
		goto j
	}
	if uint32(l1+4) <= uint32(b) {
		goto k
	}
	n = g
	d = l1
e:
	if uint32(b) <= uint32(d) {
		p = d
		goto f
	}
	C = b - d
	o = n
	i = d
	D = C
l:
	E = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if E < 0 {
		p = i
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(E)
	F = 1
	G = D + -1
	if G != 0 {
		o = o + F
		i = i + F
		D = G
		goto l
	}
	p = d + C
f:
	k = p - l1
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k + ag
	if k != l2 {
		goto n
	}
	R = 0
	if l5 == R {
		v = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l2
	return 0
d:
	ah = Fn3375(m, l0, l1, S, b, l3, l4, l5)
	a = m.M
	v = ah
	goto b
j:
	q = b - l1
	if q < 4 {
		c = l1
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = aa & -2139062144
	if H == 0 {
		goto o
	}
	e = int32(uint32(base.I32_ctz(H)+-7) >> 3)
a:
	if e == 0 {
		goto p
	}
	base.MemoryCopy(m, g, l1, e)
p:
	k = e
	goto m
k:
	h = g
	f = l1
q:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y&-2139062144 == 0 {
		goto r
	}
	n = h
	d = f
	goto e
s:
	n = A
	d = B
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	z = 4
	A = h + z
	B = f + z
	if uint32(f+8) <= uint32(b) {
		h = A
		f = B
		goto q
	}
	goto s
c:
	u = 0
	switch b - c {
	case 0:
		e = q
		goto a
	case 1:
		P = u
		goto t
	case 2:
		O = u
		goto u
	case 3:
		N = u
		goto v
	default:
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	N = ac << 24
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	O = ad<<16 | N
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	P = ae<<8 | O
t:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Q = (P | af) & -2139062144
	if Q == 0 {
		e = q
		goto a
	}
	e = c - l1 + int32(uint32(base.I32_ctz(Q)+-7)>>3)
	goto a
o:
	I = -4
	J = b + I
	j = (l1 + 4) & I
	if uint32(J) < uint32(j) {
		c = j
		goto c
	}
	r = j
	s = j - l1
w:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	K = ab & -2139062144
	if K == 0 {
		goto x
	}
	e = int32(uint32(base.I32_ctz(K)+-7)>>3) + s
	goto a
y:
	c = t
	goto c
x:
	L = 4
	t = r + L
	if uint32(t) <= uint32(J) {
		r = t
		s = s + L
		goto w
	}
	goto y
n:
	S = l1 + k
	goto d
}
func Fn3462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var p, q, c, d, e, f, g, h, i, j, k, l, n, o, b int32
	switch l0 + -1 {
	default:
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if p&64 == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4+16))))
	if q&64 == 0 {
		goto b
	}
	if l6 == 0 {
		b = l7
		goto a
	}
	c = 0
	d = Fn3432(m, l2, l3, l5, l6, 1)
	a = m.M
	if d < c {
		goto f
	}
	e = l7
g:
	return e + d
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
e:
	if l6 == 0 {
		b = l7
		goto a
	}
	l = 0
	n = Fn3428(m, l2, l3, l5, l6, -1, 1)
	a = m.M
	if n < l {
		goto h
	}
	o = l7
i:
	b = o + n
	goto a
c:
	if l6 == 0 {
		b = l7
		goto a
	}
	i = 0
	j = Fn3427(m, l2, l3, l5, l6, -1, 1)
	a = m.M
	if j < i {
		goto j
	}
	k = l7
k:
	return k + j
b:
	if l6 == 0 {
		b = l7
		goto a
	}
	f = 0
	g = Fn3429(m, l2, l3, l5, l6, -1, 1)
	a = m.M
	if g < f {
		goto l
	}
	h = l7
m:
	return h + g
f:
	e = c
	goto g
l:
	h = f
	goto m
j:
	k = i
	goto k
h:
	o = l
	goto i
}
func Fn3499(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, d, c, e, o, b, f, g, h, p, i, q int32
	var j int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	Fn2578(m, k)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[109]))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[110])))
	Fn2578(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[111]))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[110]))) = j
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	if n < 1 {
	} else {
		d = 0
		c = d
		e = d
		for {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[113])))
			b = *(*int32)(unsafe.Add(a, uint32(o+c)))
			if b == 0 {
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
			h = e + 1
			p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
			if h < p {
				c = c + 4
				e = h
				continue
			}
			break
			break
		}
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112]))) = i
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[113])))
	Fn2582(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[113]))) = i
	return
}
func Fn3585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, y, z, T, U, r, A, V, W, B, C, D, E, s, F, X int32
	var b, Y, k, l, Z, aa, g, ab, G, n, H, I, d, ac, J, K int32
	var t, u, L, h, v, c, ad, o, p, ae, af, i, ag, N, q, O int32
	var P, e, ah, Q, R, w, x, S, j int32
	_, _, _, _ = ab, ac, ag, ah
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	y = 96
	if f&y == y {
		goto d
	}
	z = 32
	if f&z != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if T == 0 {
		r = z
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = (U+1)*(int32(uint32(f)>>2)&7) + 32
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if A == 0 {
		b = r
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	E = V
	s = r
	F = A
g:
	if F == E {
		b = s
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = s + X + 1
c:
	if 1029 < uint32(b+5) {
		goto h
	}
	h = b<<4 + 19674560
a:
	return h
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = v + 21
	if 1029 < uint32(v+26) {
		goto i
	}
	j = c<<4 + 19674560
b:
	return j
e:
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = (W+1)*(int32(uint32(f)>>2)&7) + 28
	C = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if C == 0 {
		b = B
		goto c
	}
	if f&64 != 0 {
		goto j
	}
	D = 28
k:
	E = l0 + D
	s = B
	F = C
	goto g
j:
	D = 20
	goto k
h:
	if 2147483646 < uint32(b+1073741823) {
		goto l
	}
	Y = 0
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	if l == Y {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))) = aa + -1
	Fn2386(m, l)
	a = m.M
	n = l
n:
	H = b >> 31
	*(*int32)(unsafe.Add(a, uint32(n+12))) = b ^ H - H
	I = 8
	*(*int32)(unsafe.Add(a, uint32(n+I))) = int32(uint32(b)>>30)&2 | I
	h = n
	goto a
l:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto o
	}
	ac = Fn4493(m)
	a = m.M
	h = 0
	goto a
m:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		ab = Fn4493(m)
		a = m.M
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	G = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < G {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = G + 1
p:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	n = g
	goto n
o:
	J = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	K = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < K {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = K + 1
q:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(b)>>30)&2 | 16
	t = d + 12
	u = b ^ J - J
r:
	*(*int32)(unsafe.Add(a, uint32(t))) = u & 1073741823
	L = int32(uint32(u) >> 30)
	if L != 0 {
		t = t + 4
		u = L
		goto r
	}
	h = d
	goto a
i:
	if 2147483646 < uint32(v+1073741844) {
		goto s
	}
	ad = 0
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	if p == ad {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40]))) = af + -1
	Fn2386(m, p)
	a = m.M
	q = p
u:
	O = c >> 31
	*(*int32)(unsafe.Add(a, uint32(q+12))) = c ^ O - O
	P = 8
	*(*int32)(unsafe.Add(a, uint32(q+P))) = int32(uint32(c)>>30)&2 | P
	j = q
	goto b
s:
	e = Fn2589(m, 20)
	a = m.M
	if e != 0 {
		goto v
	}
	ah = Fn4493(m)
	a = m.M
	j = 0
	goto b
t:
	i = Fn2589(m, 16)
	a = m.M
	if i == 0 {
		ag = Fn4493(m)
		a = m.M
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	N = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = N + 1
w:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	q = i
	goto u
v:
	Q = c >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	R = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = R + 1
x:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(c)>>30)&2 | 16
	w = e + 12
	x = c ^ Q - Q
y:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & 1073741823
	S = int32(uint32(x) >> 30)
	if S != 0 {
		w = w + 4
		x = S
		goto y
	}
	j = e
	goto b
}
func Fn3595(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, ap, b, H, aq, ar, c, d, as, r, s, at, au, o, av, I int32
	var t, J, K, h, aw, L, N, B, C, O, p, f, g, u, v, ax int32
	var D, ay, az, P, q, w, aA, Q, R, S, T, U, i, V, W, aB int32
	var X, Y, Z, aC, aa, aD, x, j, E, ab, ac, k, aE, y, z, aF int32
	var aG, ad, ae, af, F, ag, ah, e, aH, aI, aJ, aK, ai, aj, ak, al int32
	var G, am, aL, an, aM, A, ao, l int32
	_, _ = av, aw
	n = 0
	ap = m.G0
	b = ap - 32
	m.G0 = b
	H = 12
	aq = Fn3591(m, l0+H, b+28, b+24, b+H)
	a = m.M
	if uint32(aq) < 2 {
		l = n
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ar != 0 {
		goto i
	}
	c = 19571624
j:
	if c == 0 {
		l = n
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == -1 {
		goto k
	}
	if 1029 < uint32(d+5) {
		goto l
	}
	p = d<<4 + 19674560
c:
	E = p
m:
	if E != 0 {
		k = E
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		l = n
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		l = n
		goto a
	}
	Fn2323(m, c)
	a = m.M
	l = n
a:
	m.G0 = b + 32
	return l
i:
	c = 19571608
	goto j
f:
	aE = 0
	y = *(*int32)(unsafe.Add(a, _consts[20]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
	if z == aE {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[43]))) = aG + -1
	Fn2386(m, z)
	a = m.M
	e = z
o:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = k
	*(*int32)(unsafe.Add(a, uint32(e+16))) = c
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	aH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+85))))
	if aI&64 != 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+85))))
	if aK&64 == 0 {
		A = e
		goto d
	}
p:
	ai = *(*int32)(unsafe.Add(a, _consts[20]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3836)))
	ak = aj + 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	G = e + -8
	*(*int32)(unsafe.Add(a, uint32(al))) = G
	am = e + -4
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al | aL&3
	an = ai + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = G
	ao = e
q:
	l = ao
	goto a
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto r
	}
	k = 19619644
	goto f
l:
	if 2147483646 < uint32(d+1073741823) {
		goto s
	}
	as = 0
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	if s == as {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39]))) = at
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40]))) = au + -1
	Fn2386(m, s)
	a = m.M
	t = s
u:
	J = d >> 31
	*(*int32)(unsafe.Add(a, uint32(t+12))) = d ^ J - J
	K = 8
	*(*int32)(unsafe.Add(a, uint32(t+K))) = int32(uint32(d)>>30)&2 | K
	p = t
	goto c
s:
	h = Fn2589(m, 20)
	a = m.M
	if h != 0 {
		goto v
	}
	aw = Fn4493(m)
	a = m.M
	p = 0
	goto c
t:
	o = Fn2589(m, 16)
	a = m.M
	if o == 0 {
		av = Fn4493(m)
		a = m.M
		p = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19610276
	I = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = I + 1
w:
	Fn2386(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	t = o
	goto u
v:
	L = d >> 31
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	N = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = N + 1
x:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = int32(uint32(d)>>30)&2 | 16
	B = h + 12
	C = d ^ L - L
y:
	*(*int32)(unsafe.Add(a, uint32(B))) = C & 1073741823
	O = int32(uint32(C) >> 30)
	if O != 0 {
		B = B + 4
		C = O
		goto y
	}
	p = h
	goto c
r:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if g != 0 {
		goto g
	}
	if u < v {
		goto g
	}
	ax = Fn3457(m, f)
	a = m.M
	j = ax
b:
	E = j
	goto m
g:
	if g < 0 {
		goto z
	}
	if u < v {
		goto A
	}
	D = v
B:
	if -1 < D {
		goto C
	}
z:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4467(m, az, 16906276)
	a = m.M
	j = ay
	goto b
C:
	P = 19697544
	if u < g {
		x = P
		goto e
	}
	if v <= g {
		x = P
		goto e
	}
	q = D - g
	w = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if w&64 == 0 {
		goto D
	}
	if w&32 == 0 {
		goto E
	}
	Q = f + 20
F:
	R = Q + g
	if q != 1 {
		goto G
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	T = S & 255
	if S < 0 {
		goto H
	}
	U = T*24 + 19724404
I:
	j = U
	goto b
A:
	D = u
	goto B
e:
	j = x
	goto b
D:
	Y = f + 28
	Z = int32(uint32(w)>>2) & 7
	if w&32 != 0 {
		aa = Y
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = aC
J:
	aD = Fn3316(m, Z, aa+Z*g, q)
	a = m.M
	x = aD
	goto e
E:
	aA = *(*int32)(unsafe.Add(a, uint32(f+28)))
	Q = aA
	goto F
G:
	i = Fn3297(m, q, 127)
	a = m.M
	if i != 0 {
		goto K
	}
	j = 0
	goto b
H:
	U = T<<5 + 19723380
	goto I
K:
	V = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if V&32 == 0 {
		goto L
	}
	if V&64 != 0 {
		goto M
	}
	W = 28
N:
	X = i + W
O:
	if q == 0 {
		x = i
		goto e
	}
	base.MemoryCopy(m, X, R, q)
	j = i
	goto b
L:
	aB = *(*int32)(unsafe.Add(a, uint32(i+28)))
	X = aB
	goto O
M:
	W = 20
	goto N
d:
	ao = A
	goto q
n:
	ad = Fn4590(m, 19637168, 2)
	a = m.M
	if ad != 0 {
		e = ad
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	F = 0
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		A = F
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		A = F
		goto d
	}
	Fn2323(m, k)
	a = m.M
	A = F
	goto d
}
func Fn3607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, A, an, B, j, C, D, E, F, o, G, k, l, ao, ap, H int32
	var d, I, J, K, L, p, N, aq, O, ar, n, q, P, as, f, Q int32
	var at, au, R, av, S, r, aw, ax, s, T, t, ay, g, u, az, aA int32
	var aB, aC, U, V, h, aD, W, aE, X, v, Y, Z, aF, e, aa, ab int32
	var b, ac, aG, aH, ad, aI, aJ, aK, aL, aM, ae, af, ag, ah, w, ai int32
	var aN, aj, aO, aP, x, i, aQ, aR, ak, aS, al, y, aT, aU, z, c int32
	_ = aE
	am = Fn2347(m, l1)
	a = m.M
	if am != -1 {
		goto o
	}
	A = 0
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	B = an + 88
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if j == A {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto d
	}
	Fn2323(m, j)
	a = m.M
d:
	E = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		goto p
	}
	o = 0
	G = 0
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	if l == G {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115]))) = ap + -1
	Fn2386(m, l)
	a = m.M
	d = l
r:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	I = *(*int32)(unsafe.Add(a, _consts[20]))
	J = *(*int32)(unsafe.Add(a, uint32(I+3836)))
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = d + -8
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	N = d + -4
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | aq&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = o
	*(*int32)(unsafe.Add(a, uint32(d+8))) = o
	O = I + 3824
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	n = d
s:
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	if n != 0 {
		f = n
		goto f
	}
	c = o
a:
	return c
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+84)))
	if aR&33554432 == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ak {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak + 1
t:
	aS = *(*int32)(unsafe.Add(a, uint32(i+16)))
	al = i + 8
	y = *(*int32)(unsafe.Add(a, uint32(al)))
	if aS <= y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = y + 1
	aT = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(aT+y<<2))) = l1
	z = 0
i:
	c = base.B2i32(z == 0)
	goto a
o:
	T = 4
	t = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	ay = m.G0
	g = ay - 16
	m.G0 = g
	u = *(*int32)(unsafe.Add(a, uint32(t+T)))
	if u == 19634640 {
		goto c
	}
	if u == 19635216 {
		goto c
	}
	az = Fn2866(m, u, 19634640)
	a = m.M
	if az != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aB = Fn2866(m, aA, 19635216)
	a = m.M
	if aB != 0 {
		goto c
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	e = -1
b:
	m.G0 = g + 16
	if e < 0 {
		c = 0
		goto a
	}
	aa = 1
	if e == aa {
		c = aa
		goto a
	}
	ab = 4
	b = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(b+ab)))
	if ac == 19634640 {
		goto v
	}
	aG = Fn2866(m, ac, 19634640)
	a = m.M
	if aG == 0 {
		goto w
	}
v:
	aH = Fn2691(m, b, l1)
	a = m.M
	x = aH
j:
	if x < 0 {
		c = 0
		goto a
	}
	goto g
f:
	Q = 0
	if l1 == Q {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at+84)))
	if au&33554432 == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + 1
x:
	av = *(*int32)(unsafe.Add(a, uint32(f+16)))
	S = f + 8
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if av <= r {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = r + 1
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(aw+r<<2))) = l1
	s = 0
l:
	if 0 <= s {
		goto g
	}
	c = Q
	goto a
p:
	q = Fn597(m, F, l1)
	a = m.M
	P = base.B2i32(-1 < q)
	if q < 0 {
		c = P
		goto a
	}
	if q == 1 {
		c = P
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = as
	goto f
z:
	n = G
	goto s
q:
	H = Fn4588(m, 19608672)
	a = m.M
	if H == 0 {
		goto z
	}
	d = H
	goto r
k:
	Fn4503(m, 16937432, 569)
	a = m.M
	s = -1
	goto l
y:
	ax = Fn1700(m, f, l1)
	a = m.M
	s = ax
	goto l
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aC != 19646544 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if U != -1 {
		Z = U
		goto m
	}
A:
	V = Fn2347(m, l1)
	a = m.M
	if V != -1 {
		Z = V
		goto m
	}
	h = Fn4477(m)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if aD == W {
		goto B
	}
	Fn4456(m, h)
	a = m.M
	e = -1
	goto b
m:
	aF = Fn2663(m, t, l1, Z, g+12)
	a = m.M
	e = aF
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	aE = Fn4454(m, W, 17017394, g)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		e = -1
		goto b
	}
	v = -1
	Y = X + v
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		e = v
		goto b
	}
	Fn2323(m, h)
	a = m.M
	e = v
	goto b
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ad == 19635216 {
		goto C
	}
	aI = Fn2866(m, ad, 19635216)
	a = m.M
	if aI == 0 {
		goto n
	}
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aJ != 1 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aK != 19635216 {
		goto e
	}
	aL = Fn4594(m, b)
	a = m.M
	if aL != 0 {
		goto e
	}
	aM = Fn4594(m, l1)
	a = m.M
	if aM == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[20]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	w = b + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = w
	ai = b + -4
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | aN&3
	aj = ae + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = w
e:
	aP = Fn2691(m, b, l1)
	a = m.M
	x = aP
	goto j
n:
	Fn4503(m, 16937459, 3121)
	a = m.M
	x = -1
	goto j
h:
	Fn4503(m, 16937432, 569)
	a = m.M
	z = -1
	goto i
u:
	aU = Fn1700(m, i, l1)
	a = m.M
	z = aU
	goto i
}
func Fn3647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, l, b, w, x, y, e, n, f, g, o, p, q, h, r int32
	var z, s, i, j, t, A, B, c, k, d int32
	_ = y
	if l0 == 0 {
		u = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = u
		v = m.G0
		l = 16
		b = v - l
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937649
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 983
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		x = *(*int32)(unsafe.Add(a, _consts[12]))
		y = Fn4459(m, w, x, 16855515, b)
		a = m.M
		m.G0 = b + l
		return -1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19649256 {
		goto a
	}
	n = 19649256
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto e
	}
	g = e
f:
	if g != n {
		goto g
	}
	j = 1
c:
	if j != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 19649712 {
		goto a
	}
	if t != 19649924 {
		A = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = A
		B = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, B, 16882270)
		a = m.M
		return -1
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 19619644 {
		d = 0
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < 1 {
		d = 0
		goto d
	}
	if 1073741823 < uint32(k) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
h:
	d = c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return base.B2i32(d != 0)
b:
	j = i
	goto c
e:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if q < 1 {
		i = p
		goto b
	}
	h = f + 16
	r = q
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z == n {
		goto j
	}
	s = r + -1
	if s == 0 {
		i = p
		goto b
	}
	h = h + 4
	r = s
	goto i
k:
	i = 0
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if o != 0 {
		g = o
		goto f
	}
	goto k
j:
	j = 1
	goto c
}
func Fn3715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, d, u, v, g, h, e, w, x, i, y, j, z, k, A, l int32
	var f, n, o, p, B, q, b, C, r, s, D, c int32
	_ = C
	t = m.G0
	d = t - 16
	m.G0 = d
	if l2 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[116]))
	if u != 0 {
		g = 1
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+3724)))
	g = base.B2i32(v != 0)
f:
	if g != 0 {
		goto c
	}
	h = Fn4799(m, 19723932)
	a = m.M
	if h != 0 {
		b = h
		goto d
	}
	e = 0
	w = *(*int32)(unsafe.Add(a, _consts[117]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if i == e {
		j = e
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = y
g:
	z = Fn4470(m, j, w)
	a = m.M
	if z == 0 {
		c = e
		goto a
	}
	k = 0
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	l = A + 88
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if f == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	c = e
a:
	m.G0 = d + 16
	return c
d:
	C = Fn2340(m, b, l1, d+12)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = D
	goto a
c:
	p = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0+3848)))
	if B == 0 {
		c = p
		goto a
	}
	q = Fn4741(m, 19723932)
	a = m.M
	if q == 0 {
		c = p
		goto a
	}
	b = q
	goto d
}
func Fn3931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, o, G, i, an, ao, H, ap, aq, c, p, ar, as, q, I, j int32
	var at, r, s, au, av, aw, t, u, J, K, ax, ay, az, L, v, aA int32
	var aB, aC, d, N, w, x, O, P, aD, Q, aE, R, S, k, aF, y int32
	var z, aG, aH, aI, A, B, T, U, aJ, aK, aL, V, C, aM, aN, aO int32
	var e, W, X, Y, aP, Z, aQ, aa, ab, l, aR, aS, ac, aT, aU, f int32
	var D, aV, aW, E, ad, b, ae, af, ag, ah, ai, g, F, aj, ak, n int32
	var al, h int32
	var aX float64
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if am != 19637168 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G = -1
	i = 40
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(an) < uint32(i) {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < ao-H {
		c = H
		goto h
	}
r:
	ap = Fn3247(m, l0, 1, i)
	a = m.M
	if 0 <= ap {
		goto s
	}
	I = -1
t:
	if I == -1 {
		h = G
		goto a
	}
	if o < 1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	at = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if at != 19637168 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(j+8)))
	s = -1
	au = Fn3253(m, l0, 40)
	a = m.M
	if au == s {
		d = s
		goto b
	}
	if r < 1 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(j+16)))
	aw = Fn3931(m, l0, av)
	a = m.M
	if aw < 0 {
		d = s
		goto b
	}
	if r == 1 {
		goto v
	}
	t = -1
	u = j + 20
	J = r + t
w:
	K = -1
	ax = Fn3261(m, l0, 17032464, K)
	a = m.M
	if ax == K {
		d = t
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	az = Fn3931(m, l0, ay)
	a = m.M
	if az < 0 {
		d = t
		goto b
	}
	L = J + -1
	if L == 0 {
		goto e
	}
	u = u + 4
	J = L
	goto w
a:
	return h
q:
	b = Fn2334(m, l1)
	a = m.M
	if b != 0 {
		goto x
	}
	al = -1
y:
	h = al
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch ar + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(p+c<<2))) = i
	q = c
i:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = q + 1
	I = 0
	goto t
s:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = aq
	goto h
A:
	*(*uint16)(unsafe.Add(a, uint32(p+c<<1))) = uint16(i)
	q = c
	goto i
z:
	*(*uint8)(unsafe.Add(a, uint32(p+c))) = uint8(i)
	as = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = as
	goto i
d:
	l = 41
	aR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(aR) < uint32(l) {
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < aS-ac {
		f = ac
		goto j
	}
B:
	aT = Fn3247(m, l0, 1, l)
	a = m.M
	if 0 <= aT {
		goto C
	}
	ad = -1
D:
	return ad
k:
	if N < 0 {
		h = G
		goto a
	}
	if o == 1 {
		goto E
	}
	w = -1
	x = l1 + 20
	O = o + w
F:
	P = 17032464
	aD = Fn9540(m, P)
	a = m.M
	Q = l0 + 20
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 0
	S = Fn3392(m, l0, P, aD, 1, R, R)
	a = m.M
	if -1 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE
G:
	if S == -1 {
		h = w
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	aF = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aF != 19637168 {
		goto H
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+8)))
	z = -1
	aG = Fn3253(m, l0, 40)
	a = m.M
	if aG == z {
		e = z
		goto c
	}
	if y < 1 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aI = Fn3931(m, l0, aH)
	a = m.M
	if aI < 0 {
		e = z
		goto c
	}
	if y == 1 {
		goto I
	}
	A = -1
	B = k + 20
	T = y + A
J:
	U = -1
	aJ = Fn3261(m, l0, 17032464, U)
	a = m.M
	if aJ == U {
		e = A
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	aL = Fn3931(m, l0, aK)
	a = m.M
	if aL < 0 {
		e = A
		goto c
	}
	V = T + -1
	if V == 0 {
		goto f
	}
	B = B + 4
	T = V
	goto J
b:
	N = d
	goto k
u:
	aC = Fn3933(m, l0, j)
	a = m.M
	d = aC
	goto b
e:
	aB = Fn3253(m, l0, 41)
	a = m.M
	N = aB
	goto k
v:
	v = -1
	aA = Fn3261(m, l0, 17003087, v)
	a = m.M
	if aA == v {
		d = v
		goto b
	}
	goto e
E:
	Y = 17003087
	aP = Fn9540(m, Y)
	a = m.M
	Z = l0 + 20
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = 0
	ab = Fn3392(m, l0, Y, aP, 1, aa, aa)
	a = m.M
	if -1 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aQ
K:
	if ab == -1 {
		h = -1
		goto a
	}
	goto d
l:
	if W < 0 {
		h = w
		goto a
	}
	X = O + -1
	if X == 0 {
		goto d
	}
	x = x + 4
	O = X
	goto F
c:
	W = e
	goto l
H:
	aO = Fn3933(m, l0, k)
	a = m.M
	e = aO
	goto c
f:
	aN = Fn3253(m, l0, 41)
	a = m.M
	W = aN
	goto l
I:
	C = -1
	aM = Fn3261(m, l0, 17003087, C)
	a = m.M
	if aM == C {
		e = C
		goto c
	}
	goto f
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch aV + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+f<<2))) = l
	E = f
m:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = E + 1
	ad = 0
	goto D
C:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = aU
	goto j
M:
	*(*uint16)(unsafe.Add(a, uint32(D+f<<1))) = uint16(l)
	E = f
	goto m
L:
	*(*uint8)(unsafe.Add(a, uint32(D+f))) = uint8(l)
	aW = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	E = aW
	goto m
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ae != 19603868 {
		goto N
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	if base.F64_eq(base.F64_abs(aX), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto n
	}
	g = b
o:
	F = Fn3255(m, l0, g)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		n = F
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		n = F
		goto g
	}
	Fn2323(m, g)
	a = m.M
	n = F
g:
	al = n
	goto y
n:
	af = -1
	ag = Fn3459(m, b, 19713824, 19697804, af)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		goto p
	}
	Fn2323(m, b)
	a = m.M
p:
	if ag == 0 {
		n = af
		goto g
	}
	g = ag
	goto o
N:
	if ae == 19579228 {
		goto n
	}
	g = b
	goto o
}
func Fn4005(m *base.Module, l0 int32) {
	a := m.M
	var e, s, h, i, j, t, k, f, l, u, n, v, o, w, b, g int32
	var x, p, q, d, c, y, r int32
	_, _, _ = t, x, y
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = l0
	s = *(*int32)(unsafe.Add(a, uint32(e+3720)))
	h = s + 920
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i != 0 {
		goto c
	}
	j = 1
d:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(j)
	if i == 0 {
		goto e
	}
	t = Fn5057(m, h, -1, 0)
	a = m.M
e:
	k = *(*int32)(unsafe.Add(a, uint32(e+3696)))
	if k == 0 {
		goto f
	}
	f = k
g:
	l = f + 40
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	n = f + 36
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l0 - u + v
	o = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if o != 0 {
		f = o
		goto g
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(e+3720)))
	b = w + 920
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = base.B2i32(g == 1)
	if g == 1 {
		goto h
	}
	p = g
i:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	if g == 1 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if q&1 == 0 {
		goto b
	}
	d = q
j:
	if d&2 == 0 {
		goto k
	}
	Fn5157(m, b, 1905, b)
	a = m.M
a:
	return
c:
	j = i
	goto d
h:
	p = 0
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
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	y = base.B2i32(c == d&255)
	if c == d&255 {
		goto m
	}
	r = c
n:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(r)
	if c == d&255 {
		goto a
	}
	if c&1 != 0 {
		d = c
		goto j
	}
	goto l
m:
	r = 0
	goto n
}
func Fn4007(m *base.Module, l0 int32) {
	a := m.M
	var p, b, q, r, s, g, t, d, u, v, h, w, i, x, j, k int32
	var l, y, n, z, o, e, f int32
	var c int64
	_, _ = r, s
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[34]))
	if q == 19951440 {
		goto b
	}
	r = Fn9334(m, 19951440)
	a = m.M
b:
	s = 19951440
	g = 0
	t = m.G0
	d = t - 48
	c = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	u = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.B2i32(2 < u)
	v = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	h = *(*int32)(unsafe.Add(a, _consts[120]))
	if h != 0 {
		goto c
	}
	i = 52
d:
	if i != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = x
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 0 {
		goto e
	}
	l = 28
f:
	if 0|l|0 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = z + n
	f = y + n
g:
	*(*int32)(unsafe.Add(a, uint32(l0+792))) = e + 8192
	*(*int32)(unsafe.Add(a, uint32(l0+784))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+800))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+796))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+788))) = e + 16384
	m.G0 = b + 48
	return
a:
	o = (b + 4127) & -4096
	e = o + -4000000
	f = o
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	w = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	i = 0
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = k
	*(*int32)(unsafe.Add(a, uint32(b+36))) = j - k
	l = 0
	goto f
}
func Fn4010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, u, d, v, w, x, h, y, i, j, z, f, k, e, l int32
	var n, c, o, p, q, A, r, B, C, D, s, g, E, F, G int32
	_ = E
	t = m.G0
	b = t - 112
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(b) < uint32(u) {
		B = *(*int32)(unsafe.Add(a, uint32(l0+784)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		C = base.I32_div_s(B-b, int32(1024))
		*(*int32)(unsafe.Add(a, uint32(b))) = C
		D = m.G0
		s = 16
		g = D - s
		m.G0 = g
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
		E = Fn9516(m, b+32, 80, 16832638, b)
		a = m.M
		m.G0 = g + s
		F = *(*int32)(unsafe.Add(a, _consts[122]))
		G = Fn9480(m, F)
		a = m.M
		Fn5228(m, G, 1, 16868904, b+32, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = l0 + 44
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		if v != 0 {
			r = 0
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = 1
			w = *(*int32)(unsafe.Add(a, uint32(l0+784)))
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
			x = base.I32_div_s(w-b, int32(1024))
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
			h = 0
			y = *(*int32)(unsafe.Add(a, _consts[25]))
			i = 16
			j = b + i
			z = m.G0
			f = z - i
			m.G0 = f
			k = l0 + 88
			e = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = h
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
			if e == h {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < l {
				} else {
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = n
					if n != 0 {
					} else {
						Fn2323(m, e)
						a = m.M
					}
				}
			}
			c = Fn3324(m, 16832682, j)
			a = m.M
			if c == 0 {
			} else {
				Fn4458(m, l0, y, c)
				a = m.M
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
			m.G0 = f + 16
			q = -1
			A = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = A + q
			r = q
		}
		m.G0 = b + 112
		return r
	}
}
func Fn4055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, y, O, q, P, g, r, A, b, B, C, h, Q, R, S, s int32
	var T, i, t, D, c, E, F, j, z, U, u, V, k, v, G, d int32
	var H, I, l, W, X, Y, w, Z, n, x, J, e, K, L, o, N int32
	var aa, ab, f, ac, ad int32
	_, _, _, _ = P, T, V, Z
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	switch l1 {
	case 0, 1:
		goto o
	case 2, 3:
		goto p
	default:
	}
	ac = *(*int32)(unsafe.Add(a, _consts[122]))
	ad = Fn9480(m, ac)
	a = m.M
	Fn5228(m, ad, 1, 16785590, 16919958, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return f
g:
	aa = *(*int32)(unsafe.Add(a, uint32(N+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+136)))
	f = base.B2i32(ab != 0)
	goto a
p:
	z = 0
	U = m.G0
	u = U - 16
	m.G0 = u
	V = Fn2868(m, p, 19700188, u+12)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if k == 1 {
		goto h
	}
	if k&1 == 0 {
		goto q
	}
	v = k & -2
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		d = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
	d = v
i:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		l = d
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		l = d
		goto b
	}
	Fn2323(m, d)
	a = m.M
	l = d
b:
	m.G0 = u + 16
	if l == 0 {
		f = z
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+136)))
	if X == 0 {
		f = z
		goto a
	}
	Y = m.G0
	w = Y - 16
	m.G0 = w
	Z = Fn2868(m, p, 19700248, w+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if n == 1 {
		goto c
	}
	if n&1 == 0 {
		goto r
	}
	x = n & -2
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		e = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
	e = x
j:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		o = e
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		o = e
		goto d
	}
	Fn2323(m, e)
	a = m.M
	o = e
d:
	m.G0 = w + 16
	if o == 0 {
		f = z
		goto a
	}
	N = o
	goto g
o:
	y = 0
	O = m.G0
	q = O - 16
	m.G0 = q
	P = Fn2868(m, p, 19698856, q+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if g == 1 {
		goto k
	}
	if g&1 == 0 {
		goto s
	}
	r = g & -2
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		b = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
	b = r
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		h = b
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		h = b
		goto e
	}
	Fn2323(m, b)
	a = m.M
	h = b
e:
	m.G0 = q + 16
	if h == 0 {
		f = y
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+136)))
	if R == 0 {
		f = y
		goto a
	}
	S = m.G0
	s = S - 16
	m.G0 = s
	T = Fn2868(m, p, 19698888, s+12)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if i == 1 {
		goto m
	}
	if i&1 == 0 {
		goto t
	}
	t = i & -2
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		c = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	c = t
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		j = c
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		j = c
		goto f
	}
	Fn2323(m, c)
	a = m.M
	j = c
f:
	m.G0 = s + 16
	if j != 0 {
		N = j
		goto g
	}
	f = y
	goto a
k:
	h = 0
	goto e
s:
	if g != 0 {
		b = g
		goto l
	}
	goto k
m:
	j = 0
	goto f
t:
	if i != 0 {
		c = i
		goto n
	}
	goto m
h:
	l = 0
	goto b
q:
	if k != 0 {
		d = k
		goto i
	}
	goto h
c:
	o = 0
	goto d
r:
	if n != 0 {
		e = n
		goto j
	}
	goto c
	goto c
}
func Fn4057(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, e, f, r, g, s, t, u, v, h, b, w, i, c, x, y int32
	var z, j, d, k, l, n, o, p, A, B, C, D int32
	_ = B
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = q & -2
	f = *(*int32)(unsafe.Add(a, uint32(e+112)))
	if f == 0 {
		goto c
	}
	g = f + 16
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g+15))))
	if s == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e+27))))
	if t&2 != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	h = v + 88
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	w = m.G0
	i = 16
	c = w - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	x = Fn4941(m, l2, l0, 15, l1, l2, 3, c)
	a = m.M
	m.G0 = c + i
	if x != 0 {
		goto e
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	j = z + 88
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	if d == y {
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
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = r + 114036
	goto d
a:
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[123]))
	if p == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[124]))
	B = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, A)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+24)))
	m.T0[D].(func(*base.Module, int32))(m, b)
	a = m.M
	goto a
}
func Fn4062(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, e, f, r, g, s, t, u, v, h, b, w, i, c, x, y int32
	var z, j, d, k, l, n, o, p, A, B, C, D int32
	_ = B
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = q & -2
	f = *(*int32)(unsafe.Add(a, uint32(e+112)))
	if f == 0 {
		goto c
	}
	g = f + 16
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g+11))))
	if s == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e+27))))
	if t&2 != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	h = v + 88
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	w = m.G0
	i = 16
	c = w - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	x = Fn4941(m, l2, l0, 11, l1, l2, 3, c)
	a = m.M
	m.G0 = c + i
	if x != 0 {
		goto e
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	j = z + 88
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	if d == y {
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
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = r + 114036
	goto d
a:
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[123]))
	if p == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[124]))
	B = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, A)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+24)))
	m.T0[D].(func(*base.Module, int32))(m, b)
	a = m.M
	goto a
}
func Fn4074(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, l, f, d, n, g, b, h, i, j, k, o, p, q, r int32
	_ = p
	c = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	l = m.G0
	f = 16
	d = l - f
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	n = Fn5582(m, e, 16841133, c, c)
	a = m.M
	m.G0 = d + f
	if 0 <= n {
		g = e + 128
		b = *(*int32)(unsafe.Add(a, uint32(g)))
		if l0 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(g))) = l0
		if b == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = j
				if j != 0 {
				} else {
					k = *(*int32)(unsafe.Add(a, _consts[123]))
					if k == 0 {
					} else {
						o = *(*int32)(unsafe.Add(a, _consts[124]))
						p = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, o)
						a = m.M
					}
					q = *(*int32)(unsafe.Add(a, uint32(b+4)))
					r = *(*int32)(unsafe.Add(a, uint32(q+24)))
					m.T0[r].(func(*base.Module, int32))(m, b)
					a = m.M
				}
			}
		}
		return 0
	}
	return -1
}
func Fn4076(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, l, f, d, n, g, b, h, i, j, k, o, p, q, r int32
	_ = p
	c = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	l = m.G0
	f = 16
	d = l - f
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	n = Fn5582(m, e, 16840415, c, c)
	a = m.M
	m.G0 = d + f
	if 0 <= n {
		g = e + 132
		b = *(*int32)(unsafe.Add(a, uint32(g)))
		if l0 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(g))) = l0
		if b == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = j
				if j != 0 {
				} else {
					k = *(*int32)(unsafe.Add(a, _consts[123]))
					if k == 0 {
					} else {
						o = *(*int32)(unsafe.Add(a, _consts[124]))
						p = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, o)
						a = m.M
					}
					q = *(*int32)(unsafe.Add(a, uint32(b+4)))
					r = *(*int32)(unsafe.Add(a, uint32(q+24)))
					m.T0[r].(func(*base.Module, int32))(m, b)
					a = m.M
				}
			}
		}
		return 0
	}
	return -1
}
func Fn4082(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, c, f, g, b, h, r, s, i, t, j, u, k, e, l int32
	var n, v, o, w, x, d, y, z, A, B int32
	_ = y
	p = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if g == p {
		goto c
	}
	b = g
d:
	h = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < h {
		goto e
	}
	if h == 1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+28)))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	i = s & -2
	t = *(*int32)(unsafe.Add(a, uint32(i+120)))
	if uint32(i+t<<1+128) <= uint32(r) {
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if j != 0 {
		b = j
		goto d
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(f+8)))
	k = u + 3844
f:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	l = c + 12
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if n == 19611248 {
		goto g
	}
	if n != 19614240 {
		goto h
	}
g:
	v = Fn1954(m, e, l0, l)
	a = m.M
	d = v
a:
	if d == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[35]))
		A = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4458(m, A, z, l0)
		a = m.M
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	return B
b:
	k = b + 16
	goto f
h:
	o = Fn506(m, e, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	if o != 0 {
		d = 1
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[125]))
	x = Fn4474(m, w)
	a = m.M
	if x == 0 {
		d = -1
		goto a
	}
	Fn4479(m)
	a = m.M
	d = 0
	goto a
}
func Fn4086(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, F, G, H, d, n, I, f, J, o, p, q, K, L, r, b int32
	var N, O, P, s, g, Q, t, j, u, h, k, v, w, x, y, z int32
	var R, S, i, A, B, C, D, E, T, U, l, V, W, c int32
	_, _, _, _ = J, O, Q, U
	e = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = *(*int32)(unsafe.Add(a, uint32(F+3704)))
	if base.B2i32(G != e) == 0 {
		c = e
		goto a
	}
	H = m.G0
	d = H - 16
	m.G0 = d
	n = 19619644
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = Fn4733(m, I)
	a = m.M
	if f == n {
		b = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	J = Fn510(m, f, 19701904, d+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != 0 {
		b = q
		goto c
	}
	K = Fn4469(m)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K != 0 {
		goto i
	}
	r = 19619644
j:
	b = r
c:
	m.G0 = d + 16
	if b == 0 {
		goto k
	}
	if b != 19619644 {
		goto l
	}
k:
	N = Fn4469(m)
	a = m.M
	if N != 0 {
		h = -1
		goto b
	}
	O = Fn4502(m, 19701904)
	a = m.M
	k = -1
e:
	if -1 < k {
		goto m
	}
	if b == 0 {
		c = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		c = e
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		c = e
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[123]))
	if y != 0 {
		D = x
		E = y
		goto f
	}
	l = x
g:
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+24)))
	m.T0[W].(func(*base.Module, int32))(m, b)
	a = m.M
	c = l
a:
	return c
f:
	T = *(*int32)(unsafe.Add(a, _consts[124]))
	U = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, T)
	a = m.M
	l = D
	goto g
m:
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if z == 19619052 {
		goto h
	}
	R = Fn2866(m, z, 19619052)
	a = m.M
	if R != 0 {
		goto h
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	i = 0
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		c = i
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[123]))
	if C == 0 {
		l = i
		goto g
	}
	D = i
	E = C
	goto f
i:
	r = L
	goto j
b:
	k = h
	goto e
l:
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if P == 19619052 {
		k = 0
		goto e
	}
	s = -1
	g = Fn3310(m, 16899910)
	a = m.M
	if g == 0 {
		h = s
		goto b
	}
	Q = Fn4501(m, g, 19701904, 0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		h = s
		goto b
	}
	j = -1
	u = t + j
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		h = j
		goto b
	}
	Fn2323(m, g)
	a = m.M
	h = j
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(b+8)))
	i = S
	goto n
}
func Fn4104(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, f, t, b, j, u, g, c, v, k, l, w, x, y, d, n int32
	var o, p, z, e, q, r, A, s, h int32
	i = 0
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	if t != 1 {
		h = i
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if j < 1 {
		h = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = u
	c = 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v != l0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
g:
	l = c + 1
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&2 != 0 {
		goto h
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	e = -1
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if r != 0 {
		goto c
	}
	Fn2323(m, l0)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	Fn1976(m, A)
	a = m.M
	return e
b:
	return h
i:
	h = 0
	goto b
f:
	s = c + 1
	if j != s {
		g = g + 4
		c = s
		goto e
	}
	goto i
h:
	if b != 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = Fn1703(m, b, 0, y)
	a = m.M
	if d != 0 {
		goto k
	}
	e = -1
	goto a
d:
	e = n
	goto a
j:
	z = Fn1708(m, b, c, l, 0)
	a = m.M
	e = z
	goto a
k:
	n = Fn1708(m, b, c, l, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
	e = n
	goto a
}
func Fn4143(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, d, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128]))) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))) = 0
	return
}
func Fn4148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, j, k, r, l, s, t, b, n, h, o, u, c, v, w int32
	var p, d, q, e, f, x, y int32
	_, _, _ = t, w, y
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l1 < i {
		goto c
	}
	j = l1
d:
	k = j + i
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = Fn2580(m, k, r)
	a = m.M
	if l != 0 {
		e = l
		f = k
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = Fn1228(m, s)
	a = m.M
	return -1
e:
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = Fn1228(m, x)
	a = m.M
	return -1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = f
	return 0
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l1 < b {
		e = g
		f = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = n * b
	o = b << 1
	if l1 < o {
		c = o
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = u + l1
f:
	if -1 < h {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = Fn1228(m, v)
	a = m.M
	return -1
c:
	j = 0
	goto d
g:
	p = c * n
	d = Fn2581(m, g, p)
	a = m.M
	if d == 0 {
		goto e
	}
	q = p - h
	if q == 0 {
		e = d
		f = c
		goto a
	}
	base.MemoryFill(m, d+h, int32(0), q)
	e = d
	f = c
	goto a
}
func Fn4160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, x, b, T, U, V, y, W, l, f, z, X, A, c, B, n int32
	var Y, Z, C, aa, D, E, g, o, ab, p, h, q, F, ac, d, G int32
	var r, ad, ae, H, af, I, J, i, s, ag, t, j, K, ah, L, e int32
	var N, u, ai, aj, O, ak, P, Q, k, v, R, w int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	S = m.G0
	x = 48
	b = S - x
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+52))))
	y = 3
	if V&y != y {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	l = *(*int32)(unsafe.Add(a, uint32(W+28)))
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	f = -1
	z = b + 32
	X = m.G0
	A = 16
	c = X - A
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	B = l + 8
	an = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	n = l + A
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = Fn4148(m, c, Y+1)
	a = m.M
	if Z == f {
		o = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aa
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	E = D + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E == 0 {
		o = f
		goto a
	}
	g = C + D*44
	*(*int32)(unsafe.Add(a, uint32(g))) = 51
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 4
	ao = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(g+8))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(g+16))) = ap
	o = 0
a:
	m.G0 = c + 16
	if o == -1 {
		w = f
		goto b
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	p = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	h = -1
	q = 16
	F = b + q
	ac = m.G0
	d = ac - q
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	G = p + 8
	as = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(d))) = as
	r = p + q
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = Fn4148(m, d, ad+1)
	a = m.M
	if ae == h {
		s = h
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = af
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = I + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	if J == 0 {
		s = h
		goto c
	}
	i = H + I*44
	*(*int32)(unsafe.Add(a, uint32(i))) = 119
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 0
	at = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = at
	au = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = au
	s = 0
c:
	m.G0 = d + 16
	if s == -1 {
		w = h
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	t = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	j = -1
	K = 1
	ah = m.G0
	L = 16
	e = ah - L
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	N = t + 8
	ax = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ax
	u = t + L
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	aj = Fn4148(m, e, ai+K)
	a = m.M
	if aj == j {
		v = j
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = ak
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	if Q == 0 {
		v = j
		goto d
	}
	k = O + P*44
	*(*int32)(unsafe.Add(a, uint32(k))) = 128
	*(*int32)(unsafe.Add(a, uint32(k+4))) = K
	ay = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(k+8))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k+16))) = az
	v = 0
d:
	m.G0 = e + 16
	if v == -1 {
		goto f
	}
	R = 0
g:
	w = R
b:
	m.G0 = b + 48
	return w
f:
	R = j
	goto g
}
func Fn4191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, n, g, h, o, d, x, y, z, p, A, B, i, e, C int32
	var q, c, r, j, D, E, s, F, t, u, f, k, v, l int32
	var G, H, I, J, K int64
	w = m.G0
	b = w - 32
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	n = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g+-1 < n {
		l = n
		goto a
	}
	h = g<<2 + l1 + 4
	o = g
d:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(d+24)))
	y = *(*int32)(unsafe.Add(a, uint32(d+32)))
	z = *(*int32)(unsafe.Add(a, uint32(d+20)))
	p = 28
	A = *(*int32)(unsafe.Add(a, uint32(d+p)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	i = *(*int32)(unsafe.Add(a, uint32(B+p)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	e = -1
	C = m.G0
	q = 16
	c = C - q
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	r = i + 8
	I = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	j = i + q
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = Fn4148(m, c, D+1)
	a = m.M
	if E == e {
		k = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = F
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = t + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u == 0 {
		k = e
		goto b
	}
	f = s + t*44
	*(*int32)(unsafe.Add(a, uint32(f))) = 50
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 0
	J = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f+8))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = K
	k = 0
b:
	m.G0 = c + 16
	if k == -1 {
		l = e
		goto a
	}
	v = o + -1
	if 1 <= v {
		h = h + -4
		o = v
		goto d
	}
c:
	l = 0
a:
	m.G0 = b + 32
	return l
}
func Fn4230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, H, j, I, k, g, t, l, u, J, c, v, n, K, L int32
	var w, N, x, y, h, o, p, z, q, A, O, P, Q, R, S, T int32
	var U, i, V, W, r, X, d, e, B, C, D, Y, Z, E, s, F int32
	var f int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int64
	G = m.G0
	b = G - 32
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(H+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	k = *(*int32)(unsafe.Add(a, uint32(I+28)))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	g = -1
	t = 1
	l = 16
	u = b + l
	J = m.G0
	c = J - l
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	v = k + 8
	ac = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	n = k + l
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = Fn4148(m, c, K+t)
	a = m.M
	if L == g {
		o = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = N
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = x + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	if y == 0 {
		o = g
		goto b
	}
	h = w + x*44
	*(*int32)(unsafe.Add(a, uint32(h))) = 116
	*(*int32)(unsafe.Add(a, uint32(h+4))) = j + t
	ad = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(h+8))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = ae
	o = 0
b:
	m.G0 = c + 16
	if o == -1 {
		f = g
		goto a
	}
	if 0 <= j+-1 {
		goto f
	}
	f = 0
a:
	m.G0 = b + 32
	return f
f:
	p = j
g:
	z = -1
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = p + z
	O = *(*int32)(unsafe.Add(a, uint32(q+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&2 != 0 {
		goto h
	}
	Fn4503(m, 16937432, 415)
	a = m.M
	i = 0
c:
	if i == 0 {
		f = z
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	W = *(*int32)(unsafe.Add(a, uint32(V+736)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	r = -1
	X = m.G0
	d = X - 16
	m.G0 = d
	e = Fn4260(m, l0, i)
	a = m.M
	if e == 0 {
		s = r
		goto d
	}
	B = Fn4234(m, W, e)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	if B < 0 {
		s = r
		goto d
	}
	Y = Fn4261(m, l0)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ai
	Z = Fn5004(m, Y, 266, B<<0|0, d)
	a = m.M
	if Z == -1 {
		goto i
	}
	E = 0
j:
	s = E
d:
	m.G0 = d + 16
	if s == -1 {
		f = r
		goto a
	}
	F = p + -1
	if 1 <= F {
		p = F
		goto g
	}
	f = 0
	goto a
h:
	Q = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if !(uint32(A) < uint32(Q)) {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[36]))
		Fn4462(m, S, 19697728)
		a = m.M
		i = R
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q+12)))
	U = *(*int32)(unsafe.Add(a, uint32(T+A<<2)))
	i = U
	goto c
i:
	E = -1
	goto j
}
func Fn4242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, b, i, j, e, f, s, g, d, t, u, v, k, w, x, l int32
	var n, o, c, p, q, y, h int32
	var z, A, B, C int64
	r = m.G0
	b = r - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	j = i + 36
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e < 21 {
		*(*int32)(unsafe.Add(a, uint32(j))) = e + 1
		o = 5
		c = i + e<<(uint(o)%32)
		*(*int32)(unsafe.Add(a, uint32(c+52))) = l3
		*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
		B = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(c+56))) = B
		C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(c+64))) = C
		*(*int32)(unsafe.Add(a, uint32(c+76))) = l5
		*(*int32)(unsafe.Add(a, uint32(c+72))) = l4
		p = 0
		if l2 != o {
			h = p
		} else {
			q = l0 + 60
			y = *(*int32)(unsafe.Add(a, uint32(q)))
			*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
			h = p
		}
	} else {
		z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
		A = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = A
		f = 0
		s = m.G0
		g = s - 16
		m.G0 = g
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
		d = Fn3324(m, 16813400, f)
		a = m.M
		if d == f {
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(l0)))
			u = *(*int32)(unsafe.Add(a, uint32(b)))
			v = *(*int32)(unsafe.Add(a, uint32(b)+8))
			k = 1
			w = *(*int32)(unsafe.Add(a, uint32(b)+4))
			x = *(*int32)(unsafe.Add(a, uint32(b)+12))
			Fn4522(m, d, t, u, v+k, w, x+k)
			a = m.M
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
		m.G0 = g + 16
		h = -1
	}
	m.G0 = b + 16
	return h
}
func Fn4275(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, d, l, f, g, B, C, n, c, o, p, q, D, r, s int32
	var t, u, v, j, w, E, x, F, e, G, H, I, h, J, K, L int32
	var k, N, y, i, z, O, P int32
	A = m.G0
	b = A - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < d {
		goto e
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	e = 0
a:
	if e == 0 {
		goto b
	}
	G = Fn1938(m, l0, b+4, b+12, b+8, 0)
	a = m.M
	if G == 0 {
		goto b
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = m.G0
	h = I - 16
	m.G0 = h
	J = Fn1789(m, H, h+12)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if K == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, L, 16876685)
	a = m.M
g:
	m.G0 = h + 16
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if N != 19637168 {
		i = k
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	i = y
h:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
i:
	O = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(O+J<<2))) = i
	P = Fn1938(m, l0, b+4, b+12, b+8, 0)
	a = m.M
	if P != 0 {
		goto f
	}
b:
	m.G0 = b + 16
	return e
e:
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	if g == l {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = C + -1
	Fn2386(m, g)
	a = m.M
	c = g
k:
	if d != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
m:
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	j = c + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	w = c + -4
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | E&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d
	x = s + 3824
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	e = c
	goto a
c:
	e = r
	goto a
j:
	n = Fn4588(m, 19608672)
	a = m.M
	if n == 0 {
		r = l
		goto c
	}
	c = n
	goto k
l:
	o = Fn2580(m, d, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = o
	if o != 0 {
		goto m
	}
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
	D = Fn4493(m)
	a = m.M
	r = D
	goto c
}
func Fn4310(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, d, J, g, K, L, N, h, t, O, P, w, Q, c, x, R int32
	var i, y, z, j, S, T, U, b, V, k, W, X, Y, e, Z, A int32
	var B, l, aa, ab, n, ac, ad, ae, f, af, C, D, o, ag, u, E int32
	var ah, F, ai, p, aj, ak, q, G, H, r, al, am, v int32
	var s int64
	I = m.G0
	d = I - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if J != 0 {
		goto l
	}
	g = 43
m:
	if -1 < g {
		goto n
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, L, 16884362)
	a = m.M
	b = K
b:
	if b != 0 {
		goto o
	}
	v = 0
g:
	m.G0 = d + 16
	return v
o:
	V = Fn3257(m, b, 16980091, 17)
	a = m.M
	if V < 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k != 0 {
		goto p
	}
	W = Fn3257(m, b, 16979853, 6)
	a = m.M
	l = W
c:
	if l < 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa == 0 {
		goto q
	}
	ab = Fn3257(m, b, 16980075, 9)
	a = m.M
	if ab < 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != 0 {
		goto r
	}
	ac = Fn3257(m, b, 16979853, 6)
	a = m.M
	o = ac
d:
	if o < 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	ag = m.G0
	u = ag - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	E = b + 20
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	F = Fn3325(m, b, 16978946, d)
	a = m.M
	if -1 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
s:
	m.G0 = u + 16
	if F < 0 {
		goto a
	}
	ai = Fn3264(m, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131])))
	if aj != 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131]))) = 1
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130]))) = b
u:
	v = ai
	goto g
l:
	g = 53
	goto m
n:
	N = 0
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	if t == N {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131]))) = P + -1
	c = t
w:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	if g == x {
		goto h
	}
	R = Fn3247(m, c, g, 127)
	a = m.M
	if -1 < R {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto e
	}
	Fn2323(m, i)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	if S != 0 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131]))) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130]))) = c
	b = 0
	goto b
v:
	w = Fn2579(m, 36)
	a = m.M
	if w != 0 {
		c = w
		goto w
	}
	Q = Fn4493(m)
	a = m.M
	b = Q
	goto b
h:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(U)
	b = c
	goto b
x:
	Fn2582(m, c)
	a = m.M
	b = 0
	goto b
a:
	if b == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	if H != 0 {
		goto f
	}
	Fn2323(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[131])))
	if al != 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[131]))) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130]))) = b
z:
	v = 0
	goto g
p:
	X = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if X == 19610276 {
		Y = Fn1829(m, b, k, 10, 0)
		a = m.M
		l = Y
		goto c
	}
	e = Fn2334(m, k)
	a = m.M
	if e == 0 {
		l = -1
		goto c
	}
	Z = Fn3254(m, b, e)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto j
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto j
	}
	Fn2323(m, e)
	a = m.M
j:
	l = Z
	goto c
r:
	ad = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ad == 19610276 {
		ae = Fn1829(m, b, n, 10, 0)
		a = m.M
		o = ae
		goto d
	}
	f = Fn2334(m, n)
	a = m.M
	if f == 0 {
		o = -1
		goto d
	}
	af = Fn3254(m, b, f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto k
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto k
	}
	Fn2323(m, f)
	a = m.M
k:
	o = af
	goto d
t:
	Fn2582(m, b)
	a = m.M
	goto u
i:
	goto z
y:
	Fn2582(m, b)
	a = m.M
	goto i
}
func Fn4315(m *base.Module, l0 int32) {
	a := m.M
	var g, e, h, f, v, i, j, w, x, y, k, z, A, l, b, n int32
	var o, p, c, q, r, s, d, t, u, B, C int32
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		i = v & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		w = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = w&3 | i
		x = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = x
		y = *(*int32)(unsafe.Add(a, _consts[20]))
		k = y + 3824
		z = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = z + -1
		A = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = A & 1
	}
	l = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	p = l0 + 12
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
	s = l0 + 16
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
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+160)))
	m.T0[C].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn4322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, d, c, e, f, p, g, q, r, h, s, b, i, j int32
	var k int64
	l = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if l&2 == 0 {
		r = *(*int32)(unsafe.Add(a, _consts[133]))
		h = r
	} else {
		n = *(*int32)(unsafe.Add(a, _consts[20]))
		o = *(*int32)(unsafe.Add(a, _consts[134]))
		d = o + -1
		c = n + d*28
		e = c + 91548
		if 10 < uint32(d) {
			f = e
		} else {
			f = c + 97240
		}
		p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
		if p == 19655884 {
			g = e
		} else {
			g = f
		}
		q = *(*int32)(unsafe.Add(a, uint32(g+16)))
		h = q
	}
	s = Fn2031(m, h, 16967902, 19731628)
	a = m.M
	b = *(*int32)(unsafe.Add(a, _consts[135]))
	if s == 0 {
		if 1073741823 < b {
		} else {
			j = b + -1
			*(*int32)(unsafe.Add(a, _consts[135])) = j
			if j != 0 {
			} else {
				Fn2323(m, 19731628)
				a = m.M
			}
		}
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		return
	}
	if 1073741823 < b {
	} else {
		i = b + -1
		*(*int32)(unsafe.Add(a, _consts[135])) = i
		if i != 0 {
		} else {
			Fn2323(m, 19731628)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16818941
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16792437
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn4365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, q, d, e, r, s int32
	var c int32
	_, _ = k, o
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if h&8 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn4454(m, j, 16959418, b)
	a = m.M
	c = i
a:
	m.G0 = b + 32
	return c
c:
	if !(7 < uint32(l2)) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[1]))
		o = Fn4454(m, n, 16783399, b+16)
		a = m.M
		c = l
		goto a
	}
	if l3 != 0 {
		d = l3
		goto b
	}
	if l2 != 8 {
		d = 1756
		goto b
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, q, 16936034)
	a = m.M
	c = p
	goto a
b:
	e = 0
	r = Fn4364(m, l0, l1, l2, d, l4)
	a = m.M
	if r < e {
		c = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	c = s
	goto a
}
func Fn4380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, d, n, F, G, o, H, b, h, p, e, I, J, i, q, r int32
	var s, t, u, v, K, L, w, N, c, j, x, f, O, P, k, y int32
	var z, A, B, Q, l, g, C, D int32
	E = m.G0
	d = E - 16
	m.G0 = d
	if l2 == 0 {
		goto e
	}
	n = Fn9540(m, l2)
	a = m.M
	if -1 < n {
		goto f
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, G, 16876201)
	a = m.M
	b = F
g:
	if b == 0 {
		goto a
	}
	h = Fn4461(m, l0)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p != -5524 {
		goto h
	}
	Fn4479(m)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	i = J
b:
	Fn4458(m, l0, i, b)
	a = m.M
	Fn4486(m, l0, h)
	a = m.M
	if l3 == 0 {
		goto j
	}
	q = Fn4461(m, l0)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + 1
k:
	Fn1185(m, q, l3)
	a = m.M
	Fn4451(m, l0, q)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	m.G0 = d + 16
	return
e:
	if l1 != 0 {
		goto l
	}
	u = 16939127
	v = Fn9540(m, u)
	a = m.M
	if -1 < v {
		goto m
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, L, 16876201)
	a = m.M
	c = K
n:
	if c == 0 {
		goto a
	}
	j = Fn4461(m, l0)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x != -5524 {
		goto o
	}
	Fn4479(m)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	k = P
c:
	Fn4458(m, l0, k, c)
	a = m.M
	Fn4486(m, l0, j)
	a = m.M
	if l3 == 0 {
		goto q
	}
	y = Fn4461(m, l0)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < z {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = z + 1
r:
	Fn1185(m, y, l3)
	a = m.M
	Fn4451(m, l0, y)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
f:
	o = 0
	H = Fn3308(m, l2, n, 1, o, o)
	a = m.M
	b = H
	goto g
h:
	e = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	if e == 0 {
		goto i
	}
	if h == 0 {
		i = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if I != e {
		i = e
		goto b
	}
	Fn4451(m, l0, h)
	a = m.M
	i = e
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	Q = m.G0
	l = Q - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	g = Fn3324(m, 16939174, d)
	a = m.M
	if g == 0 {
		goto d
	}
	Fn4368(m, l0, l3, 0, g)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	m.G0 = l + 16
	goto a
m:
	w = 0
	N = Fn3308(m, u, v, 1, w, w)
	a = m.M
	c = N
	goto n
o:
	f = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	if f == 0 {
		goto p
	}
	if j == 0 {
		k = f
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if O != f {
		k = f
		goto c
	}
	Fn4451(m, l0, j)
	a = m.M
	k = f
	goto c
}
func Fn4483(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, s, b, g, j, k, d, l, e, f, n, o, h, c, p, q int32
	var i int32
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(r+92)))
	b = s
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if j != 0 {
		b = j
		goto e
	}
	e = 19619644
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	o = 19619644
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		i = o
		goto c
	}
	if h == 19619644 {
		i = o
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
d:
	if c != 0 {
		goto g
	}
	q = 19619644
h:
	i = q
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	return
f:
	k = 19619644
	if g == k {
		e = k
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g+4)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	e = d
	goto a
g:
	q = c
	goto h
}
func Fn4485(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, D, f, g, E, F, n, c, o, p, q, r, i, s, G, t int32
	var H, d, j, u, e, v, w, x, h, k, y, z, A, B, l, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = 0
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	if g == D {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138]))) = F + -1
	Fn2386(m, g)
	a = m.M
	c = g
d:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	base.MemoryFill(m, c+16, int32(0), int32(12))
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	i = c + -8
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	s = c + -4
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r | G&3
	t = o + 3824
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	d = c
e:
	if d == 0 {
		goto f
	}
	if b == 0 {
		goto a
	}
	if b == 19619644 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
g:
	e = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
b:
	w = d + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	if e != 0 {
		goto h
	}
	x = 19619644
i:
	y = x
	z = w
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
k:
	B = y
	l = z
	C = b
l:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = B
	*(*int32)(unsafe.Add(a, uint32(l+4))) = C
f:
	return d
m:
	d = 0
	goto e
c:
	n = Fn4590(m, 19637168, 3)
	a = m.M
	if n != 0 {
		c = n
		goto d
	}
	goto m
a:
	h = 19619644
	k = d + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	if b == 0 {
		B = h
		l = k
		C = h
		goto l
	}
	y = h
	z = k
	goto j
h:
	x = e
	goto i
}
func Fn4589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, O, P, Q, R, b, c, p, S, T, U, q, r, s, t, g int32
	var u, V, v, W, w, x, h, i, X, Y, Z, aa, d, e, y, ab int32
	var ac, ad, z, A, B, C, j, D, ae, E, af, F, G, k, H, l int32
	var f, I, ag, J, K, ah, ai, L, aj, n, ak, al int32
	var N int64
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(l0) <= uint32(l1^2147483647) {
		goto d
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if Q == O {
		goto e
	}
	R = 0
	b = *(*int32)(unsafe.Add(a, _consts[20]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	if c == R {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 19731580
	p = c + 8
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = S
	T = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = U + -1
	Fn2386(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	g = c + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	u = c + -4
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | V&3
	v = q + 3824
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	h = c
b:
	Fn4451(m, o, h)
	a = m.M
	return 0
d:
	i = Fn2589(m, l1+l0)
	a = m.M
	if i != 0 {
		goto g
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if Z == X {
		goto h
	}
	aa = 0
	d = *(*int32)(unsafe.Add(a, _consts[20]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	if e == aa {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 19731580
	y = e + 8
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139]))) = ab
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))) = ad + -1
	Fn2386(m, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[20]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = e + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	D = e + -4
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | ae&3
	E = z + 3824
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	k = e
c:
	Fn4451(m, o, k)
	a = m.M
	return 0
e:
	Fn5245(m, 16779107, 16793574)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = b + 114812
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	if 1073741823 < x {
		h = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = x + 1
	h = w
	goto b
g:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = N
	H = i + l1
	*(*int64)(unsafe.Add(a, uint32(H+-8))) = N
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	f = *(*int32)(unsafe.Add(a, uint32(l+8)))
	I = f + 3752
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ag + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	K = *(*int32)(unsafe.Add(a, uint32(f+3748)))
	if J <= K {
		goto a
	}
	if K == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f+3732)))
	if ah == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+3808)))
	if ai != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if L == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if aj != 0 {
		goto a
	}
j:
	n = l + 12
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ak&16 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = al | 16
a:
	return H
h:
	Fn5245(m, 16779107, 16793574)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = d + 114812
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	if 1073741823 < G {
		k = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))) = G + 1
	k = F
	goto c
}
func Fn4597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, p, h, q, b, c, d, e, i, j, r, f, k, s, l, n int32
	var t, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g+85))))
	if p&64 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+164)))
	if h == 0 {
		goto b
	}
	q = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if q == 0 {
		goto a
	}
b:
	b = l0 + -4
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c&2 == 0 {
		goto a
	}
	d = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e&1 == 0 {
		goto c
	}
	i = 4
	j = e&-2 + i
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	f = 3
	k = c & -4
	*(*int32)(unsafe.Add(a, uint32(j))) = r&f | k
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	l = l1 + i
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s&f | n
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	o = t & f
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = o | 4
a:
	return 0
c:
	if 3 < uint32(c) {
		goto a
	}
	o = c
	goto d
}
func Fn4646(m *base.Module, l0 int32) {
	a := m.M
	var b, B, C, k, D, E, g, c, l, i, d, n, o, p, q, r int32
	var s, F, t, G, H, h, e, u, j, f, v, w, x, y, z, A int32
	var I, J, K, L, N int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if B == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if C < 0 {
		goto c
	}
	k = b + 16
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if E == 0 {
		goto a
	}
	g = b + 28
e:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == c {
		goto f
	}
	l = c
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if c != c {
		goto e
	}
	i = b + 24
h:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == d {
		goto i
	}
	n = d
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	if d != d {
		goto h
	}
	o = 0
	Fn9345(m, i, -1, o)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p&2147483647 == o {
		goto a
	}
	q = p
k:
	r = 0
	Fn9344(m, g, r, q, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s&2147483647 != 0 {
		q = s
		goto k
	}
a:
	F = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if 128 < F {
		goto l
	}
	t = b + 88
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if H == 0 {
		goto b
	}
	h = b + 100
m:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == e {
		goto n
	}
	u = e
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if e != e {
		goto m
	}
	j = b + 96
p:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == f {
		goto q
	}
	v = f
r:
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if f != f {
		goto p
	}
	w = 0
	Fn9345(m, j, -1, w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x&2147483647 == w {
		goto b
	}
	y = x
s:
	z = 0
	Fn9344(m, h, z, y, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A&2147483647 != 0 {
		y = A
		goto s
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if 128 < I {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
c:
	return
t:
	L = *(*int32)(unsafe.Add(a, _consts[122]))
	N = Fn9480(m, L)
	a = m.M
	Fn5228(m, N, 1, 16869037, 16929796, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	J = *(*int32)(unsafe.Add(a, _consts[122]))
	K = Fn9480(m, J)
	a = m.M
	Fn5228(m, K, 1, 16869037, 16929933, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = c | -2147483648
	goto g
i:
	n = d + 1
	goto j
n:
	u = e | -2147483648
	goto o
q:
	v = f + 1
	goto r
}
func Fn4662(m *base.Module, l0 int32) {
	a := m.M
	var I, J, aB, aC, K, aD, aE, aF, f, y, b, z, L, g, N, O int32
	var P, aG, Q, aH, A, o, aI, R, p, aJ, S, T, q, aK, aL, aM int32
	var aN, U, aO, aP, aQ, aR, V, aS, aT, W, aU, X, j, Y, r, aV int32
	var aW, Z, k, aX, aY, aZ, B, aa, d, a0, C, ab, s, ac, ad, ae int32
	var af, a1, a2, ag, a3, h, D, c, E, ah, i, ai, aj, ak, a4, al int32
	var a5, F, t, a6, am, u, a7, an, ao, v, a8, a9, ba, bb, ap, bc int32
	var bd, be, bf, aq, bg, bh, ar, bi, as, l, at, w, bj, bk, au, n int32
	var bl, bm, bn, G, av, e, bo, H, aw, x, ax, ay, az, aA, bp int32
	_, _, _, _, _, _, _, _ = aI, aJ, aV, aZ, a6, a7, bj, bn
	I = l0 + 8
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	aB = Fn5698(m)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, _consts[142]))
	if aB == aC {
		goto j
	}
	ag = J + 24
g:
	a3 = m.G0
	h = a3 - 16
	m.G0 = h
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = D + 20
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E != 0 {
		goto k
	}
	ah = 1
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	i = D + 16
	if E == 0 {
		goto m
	}
	Fn5082(m, c)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai == 0 {
		goto n
	}
	aj = 12
	ak = ai + aj
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 | 4
	al = l0 + aj
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a5 & -5
	F = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a6 = base.B2i32(t == 1)
	if t == 1 {
		goto o
	}
	am = t
p:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(am)
	if t == 1 {
		l = F
		goto c
	}
	Fn5083(m, c)
	a = m.M
	l = F
c:
	m.G0 = h + 16
	if -1 < l {
		goto q
	}
	at = l0 + 88
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	bj = 0
	bk = m.G0
	au = 16
	n = bk - au
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n))) = 16938111
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1017
	bl = *(*int32)(unsafe.Add(a, _consts[4]))
	bm = *(*int32)(unsafe.Add(a, _consts[12]))
	bn = Fn4459(m, bl, bm, 16855515, n)
	a = m.M
	m.G0 = n + au
	if w == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	av = G + 88
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	if e != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = w
h:
	Fn5378(m, l0, 1)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 0 < bp {
		goto g
	}
s:
	return
j:
	K = J + 24
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	aE = *(*int32)(unsafe.Add(a, _consts[143]))
	if aD != aE {
		ag = K
		goto g
	}
t:
	aF = m.G0
	f = aF - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = y + 20
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if z != 0 {
		goto u
	}
	L = 1
v:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
	g = y + 16
	if z == 0 {
		goto w
	}
	Fn5082(m, b)
	a = m.M
w:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if N == 0 {
		goto x
	}
	O = 12
	P = N + O
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aG | 4
	Q = l0 + O
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aH & -5
	A = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aI = base.B2i32(o == 1)
	if o == 1 {
		goto y
	}
	R = o
z:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	if o == 1 {
		j = A
		goto d
	}
	Fn5083(m, b)
	a = m.M
	j = A
d:
	m.G0 = f + 16
	if -1 < j {
		goto A
	}
	Y = l0 + 88
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	aV = 0
	aW = m.G0
	Z = 16
	k = aW - Z
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k))) = 16938111
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 1017
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	aY = *(*int32)(unsafe.Add(a, _consts[12]))
	aZ = Fn4459(m, aX, aY, 16855515, k)
	a = m.M
	m.G0 = k + Z
	if r == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = B + 88
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	if d != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = r
i:
	Fn5378(m, l0, 1)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, _consts[144]))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 0 < a1+a2 {
		goto t
	}
	goto s
u:
	L = z
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aJ = base.B2i32(p == 1)
	if p == 1 {
		goto C
	}
	S = p
D:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	if p == 1 {
		goto E
	}
	Fn5083(m, b)
	a = m.M
E:
	T = 12
	q = l0 + T
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aK & -5
	aL = Fn4664(m, g, f+T)
	a = m.M
	if aL == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aM | 4
	j = -1
	goto d
y:
	R = A
	goto z
C:
	S = 0
	goto D
F:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aN < 1 {
		goto G
	}
	U = l0 + 12
	aO = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aO | 4
G:
	aP = Fn5362(m)
	a = m.M
	if aP == 0 {
		goto e
	}
	aQ = Fn5336(m)
	a = m.M
	if y != aQ {
		goto e
	}
	aR = Fn4664(m, 19667108, f+12)
	a = m.M
	if aR == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	V = l0 + 12
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aS | 4
	j = -1
	goto d
e:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	j = X
	goto d
H:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aT < 1 {
		goto e
	}
	W = l0 + 12
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aU | 4
	goto e
b:
	goto i
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a0 == 0 {
		goto I
	}
	C = B + 88
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	Fn1187(m, d, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	if s == ab {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto b
	}
	Fn2323(m, s)
	a = m.M
	goto i
I:
	*(*int32)(unsafe.Add(a, uint32(B+88))) = r
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
	goto b
k:
	ah = E
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(i))) = l0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a7 = base.B2i32(u == 1)
	if u == 1 {
		goto J
	}
	an = u
K:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(an)
	if u == 1 {
		goto L
	}
	Fn5083(m, c)
	a = m.M
L:
	ao = 12
	v = l0 + ao
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = a8 & -5
	a9 = Fn4664(m, i, h+ao)
	a = m.M
	if a9 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ba | 4
	l = -1
	goto c
o:
	am = F
	goto p
J:
	an = 0
	goto K
M:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bb < 1 {
		goto N
	}
	ap = l0 + 12
	bc = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bc | 4
N:
	bd = Fn5362(m)
	a = m.M
	if bd == 0 {
		goto f
	}
	be = Fn5336(m)
	a = m.M
	if D != be {
		goto f
	}
	bf = Fn4664(m, 19667108, h+12)
	a = m.M
	if bf == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	aq = l0 + 12
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bg | 4
	l = -1
	goto c
f:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	l = as
	goto c
O:
	bh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bh < 1 {
		goto f
	}
	ar = l0 + 12
	bi = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bi | 4
	goto f
a:
	goto h
r:
	bo = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bo == 0 {
		goto P
	}
	H = G + 88
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	Fn1187(m, e, w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	if x == aw {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto a
	}
	Fn2323(m, x)
	a = m.M
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(G+88))) = w
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
	goto a
}
func Fn4761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, ad, ae, k, v, af, ag, ah, ai, b, aj, l, w, ak, al, am int32
	var an, c, ao, n, ap, o, aq, D, p, ar, x, e, E, F, G, H int32
	var y, I, J, K, z, L, N, as, g, h, at, q, au, r, av, O int32
	var s, aw, A, f, P, Q, R, S, B, T, U, V, C, W, X, ax int32
	var i, t, Y, d, ay, az, Z, aA, aa, ab, aB, ac, u int32
	_ = az
	j = 0
	ad = *(*int32)(unsafe.Add(a, _consts[145]))
	if ad == j {
		u = j
		goto e
	}
	ae = m.G0
	k = ae - 16
	m.G0 = k
	v = Fn3380(m, l0, k+12)
	a = m.M
	if v != 0 {
		goto h
	}
	b = 0
f:
	m.G0 = k + 16
	aj = m.G0
	l = aj - 16
	m.G0 = l
	w = Fn3380(m, l1, l+12)
	a = m.M
	if w != 0 {
		goto i
	}
	c = 0
g:
	m.G0 = l + 16
	if b == 0 {
		u = j
		goto e
	}
	if c == 0 {
		u = j
		goto e
	}
	if b&3 == 0 {
		e = b
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ao != 0 {
		goto j
	}
	h = b - b
k:
	if c&3 == 0 {
		f = c
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at != 0 {
		goto l
	}
	t = c - c
m:
	Y = h + t
	d = Fn2575(m, Y+2)
	a = m.M
	if d != 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	az = Fn1228(m, ay)
	a = m.M
	return 0
e:
	return u
h:
	af = Fn9540(m, v)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if af == ag {
		b = v
		goto f
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ai, 16842662)
	a = m.M
	b = ah
	goto f
i:
	ak = Fn9540(m, w)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ak == al {
		c = w
		goto g
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, an, 16842662)
	a = m.M
	c = am
	goto g
n:
	if h == 0 {
		goto o
	}
	base.MemoryCopy(m, d, b, h)
o:
	Z = d + h
	aA = 58
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aA)
	if t == 0 {
		goto p
	}
	base.MemoryCopy(m, Z+1, c, t)
p:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d+(Y+1)))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, _consts[145]))
	aB = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	ac = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, ab, d)
	a = m.M
	if l2 == aa {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	return ac
c:
	h = g - b
	goto k
a:
	E = e + -5
	F = e + -4
r:
	G = 4
	H = E + G
	y = F + G
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = y
		goto r
	}
	K = H
	z = y
s:
	L = 1
	N = K + L
	as = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if as != 0 {
		K = N
		z = z + L
		goto s
	}
	g = N
	goto c
j:
	n = b + 1
	if n&3 == 0 {
		e = n
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ap == 0 {
		g = n
		goto c
	}
	o = b + 2
	if o&3 == 0 {
		e = o
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aq == 0 {
		g = o
		goto c
	}
	D = 3
	p = b + D
	if p&D == 0 {
		e = p
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ar == 0 {
		g = p
		goto c
	}
	x = b + 4
	if x&3 != 0 {
		g = x
		goto c
	}
	e = x
	goto a
d:
	t = i - c
	goto m
b:
	P = f + -5
	Q = f + -4
t:
	R = 4
	S = P + R
	B = Q + R
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	U = -2139062144
	if (16843008-T|T)&U == U {
		P = S
		Q = B
		goto t
	}
	V = S
	C = B
u:
	W = 1
	X = V + W
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ax != 0 {
		V = X
		C = C + W
		goto u
	}
	i = X
	goto d
l:
	q = c + 1
	if q&3 == 0 {
		f = q
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if au == 0 {
		i = q
		goto d
	}
	r = c + 2
	if r&3 == 0 {
		f = r
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if av == 0 {
		i = r
		goto d
	}
	O = 3
	s = c + O
	if s&O == 0 {
		f = s
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aw == 0 {
		i = s
		goto d
	}
	A = c + 4
	if A&3 != 0 {
		i = A
		goto d
	}
	f = A
	goto b
q:
	Fn2578(m, d)
	a = m.M
	u = ac
	goto e
}
func Fn4783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, R, d, S, k, T, U, V, l, u, W, f, v, w, n, X int32
	var h, x, y, b, z, Y, Z, c, A, o, aa, ab, ac, p, ad, B int32
	var C, e, D, ae, af, E, ag, F, ah, ai, aj, i, q, ak, al, am int32
	var G, H, an, r, I, J, ao, j, ap, aq, ar, as, at, au, K, L int32
	var s, N, O, P, Q, g int32
	_ = aq
	t = 0
	R = m.G0
	d = R - 16
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = *(*int32)(unsafe.Add(a, uint32(S+3848)))
	if k != 0 {
		goto k
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn4466(m, l0, U, 16820272)
	a = m.M
	b = T
a:
	m.G0 = d + 16
	if b == 0 {
		g = t
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if z == 19619052 {
		goto f
	}
	Y = Fn2866(m, z, 19619052)
	a = m.M
	if Y != 0 {
		goto f
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	c = 0
l:
	A = 19699392
	o = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if o == 19614240 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if aa&536870912 != 0 {
		goto e
	}
	ab = Fn2866(m, o, 19614240)
	a = m.M
	if ab != 0 {
		goto e
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	p = -1
m:
	if p != 0 {
		I = p
		goto n
	}
	ad = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if C == ad {
		goto o
	}
	e = C
p:
	D = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < D {
		goto q
	}
	if D == 1 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+28)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	E = af & -2
	ag = *(*int32)(unsafe.Add(a, uint32(E+120)))
	if uint32(E+ag<<1+128) <= uint32(ae) {
		goto g
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if F != 0 {
		e = F
		goto p
	}
o:
	ah = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+3844)))
	i = ai
r:
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if ak&32 != 0 {
		goto s
	}
	if q == 19614240 {
		goto t
	}
	al = Fn2866(m, q, 19614240)
	a = m.M
	if al == 0 {
		goto u
	}
t:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, am, 16789825)
	a = m.M
	r = -1
h:
	I = r
n:
	if -1 < I {
		goto v
	}
	J = Fn4461(m, l0)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = *(*int32)(unsafe.Add(a, uint32(ao+3848)))
	if j == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ap != 19611248 {
		goto x
	}
	aq = Fn1979(m, j, l1, 0)
	a = m.M
	Fn4487(m, J)
	a = m.M
y:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		g = t
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	s = 0
	if L == s {
		Q = s
		goto i
	}
	g = s
b:
	return g
k:
	V = Fn510(m, k, l1, d+12)
	a = m.M
	if V < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if u == 19619052 {
		b = l
		goto a
	}
	W = Fn2866(m, u, 19619052)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W != 0 {
		b = f
		goto a
	}
	if f == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	n = Fn2262(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	if n == 0 {
		goto c
	}
	X = Fn512(m, k, l1, n)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X == 0 {
		b = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	b = 0
	goto a
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = Z
	goto l
e:
	ac = Fn1989(m, c, A)
	a = m.M
	p = ac
	goto m
g:
	aj = *(*int32)(unsafe.Add(a, uint32(e+16)))
	i = aj
	goto r
s:
	G = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = G + 1
z:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
A:
	an = Fn1946(m, c, A, i)
	a = m.M
	r = an
	goto h
u:
	Fn4503(m, 16937485, 2799)
	a = m.M
	r = -1
	goto h
i:
	Fn2323(m, b)
	a = m.M
	g = Q
	goto b
v:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
B:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O <= 1073741823 {
		goto C
	}
	return c
w:
	Fn5245(m, 16795274, 16779219)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ar = Fn514(m, j, l1)
	a = m.M
	if -1 < ar {
		goto j
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[125]))
	au = Fn4473(m, l0, at)
	a = m.M
	if au == as {
		goto j
	}
	Fn4460(m, l0)
	a = m.M
j:
	Fn4487(m, J)
	a = m.M
	goto y
C:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		g = c
		goto b
	}
	Q = c
	goto i
}
func Fn4812(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, d, h, e, u, i, v, j, k, l, w, x, n, y, b, o int32
	var p, q, f, g, r, s, c int32
	t = m.G0
	d = t - 16
	m.G0 = d
	h = Fn4741(m, 19713636)
	a = m.M
	if h != 0 {
		f = h
		goto c
	}
	e = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if i == e {
		j = e
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = v
d:
	if j != 0 {
		c = e
		goto a
	}
	k = 16938582
	l = Fn9540(m, k)
	a = m.M
	if -1 < l {
		goto e
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, x, 16876201)
	a = m.M
	b = w
f:
	if b == 0 {
		c = e
		goto a
	}
	o = Fn4799(m, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	if o == 0 {
		c = e
		goto a
	}
	f = o
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	g = Fn920(m, 19719952, d+8, -2147483646, 0)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		c = g
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		c = g
		goto a
	}
	Fn2323(m, f)
	a = m.M
	c = g
a:
	m.G0 = d + 16
	return c
e:
	n = 0
	y = Fn3308(m, k, l, 1, n, n)
	a = m.M
	b = y
	goto f
}
func Fn4868(m *base.Module, l0 int32) {
	a := m.M
	var p, b, q, r, s, t, c, u, v, w, x, h, d, i, j, k int32
	var e, l, f, g, y, z, A, n, o, B, C int32
	_, _, _, _, _ = t, x, z, B, C
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 1 {
		goto c
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	t = Fn4454(m, s, 16838194, r)
	a = m.M
a:
	m.G0 = b + 32
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u != 0 {
		goto e
	}
d:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	x = Fn4454(m, w, 16906996, v)
	a = m.M
	goto a
e:
	h = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d == 0 {
		f = h
		g = d
		goto b
	}
	if d != h&255 {
		f = h
		g = d
		goto b
	}
	i = c + 1
	j = 16929572
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if e == 0 {
		f = k
		g = e
		goto b
	}
	l = 1
	if e == k&255 {
		i = i + l
		j = j + l
		goto f
	}
	f = k
	g = e
b:
	if g-f&255 == 0 {
		y = *(*int32)(unsafe.Add(a, _consts[4]))
		z = Fn1228(m, y)
		a = m.M
		goto a
	}
	A = 0
	n = *(*int32)(unsafe.Add(a, _consts[90]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != A {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
		B = Fn4454(m, n, 16834845, b+16)
		a = m.M
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	C = Fn4454(m, n, 16835002, b)
	a = m.M
	goto a
}
func Fn4906(m *base.Module, l0 int32) {
	a := m.M
	var c, k, b, l, e, n, f, d, g, o, p, h, q, r, i, j int32
	var s, t, u int32
	if l0 == 0 {
		goto c
	}
	c = 17256016
d:
	k = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b = l0 + 40 + k
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	switch l + -10 {
	case 0, 1:
		goto e
	case 2:
		goto f
	default:
	}
a:
	j = c + 36
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s != 0 {
		c = j
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	Fn2578(m, t)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l0+368)))
	Fn9581(m, u)
	a = m.M
	Fn9581(m, l0)
	a = m.M
c:
	return
b:
	Fn9581(m, i)
	a = m.M
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n < 1 {
		goto g
	}
	f = 0
	d = f
	g = f
h:
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	p = *(*int32)(unsafe.Add(a, uint32(o+d)))
	Fn9581(m, p)
	a = m.M
	h = g + 1
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if h < q {
		d = d + 4
		g = h
		goto h
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	i = r
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		i = e
		goto b
	}
	goto a
	goto a
}
func Fn4909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, Y, c, Z, d, aR, aa, ab, ac, e, aS, f, g, aT, ad, h int32
	var ae, af, ag, i, aU, j, k, ah, l, ai, aj, ak, n, aV, o, p int32
	var al, q, am, an, ao, r, aW, s, t, ap, u, aq, ar, as, v, aX int32
	var w, x, at, y, au, av, aw, z, aY, A, B, ax, C, ay, az, aA int32
	var D, aZ, E, F, aB, G, aC, aD, aE, H, a0, I, J, aF, K, aG int32
	var aH, aI, L, a1, N, O, aJ, P, aK, aL, aM, Q, a2, R, S, aN int32
	var T, aO, aP, aQ, U, a3, V, W, b int32
	X = 16783275
	Y = 17256052
m:
	c = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d == 0 {
		f = Z
		g = d
		goto b
	}
	if d != Z&255 {
		f = Z
		g = d
		goto b
	}
	aR = 1
	aa = l1 + aR
	ab = X + aR
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if e == 0 {
		f = ac
		g = e
		goto b
	}
	aS = 1
	if e == ac&255 {
		aa = aa + aS
		ab = ab + aS
		goto n
	}
	f = ac
	g = e
b:
	if g-f&255 == 0 {
		b = c
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aT != 0 {
		X = aT
		Y = Y + 36
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h == 0 {
		j = ad
		k = h
		goto c
	}
	if h != ad&255 {
		j = ad
		k = h
		goto c
	}
	ae = l1 + 1
	af = 16837875
o:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if i == 0 {
		j = ag
		k = i
		goto c
	}
	aU = 1
	if i == ag&255 {
		ae = ae + aU
		af = af + aU
		goto o
	}
	j = ag
	k = i
c:
	if k-j&255 == 0 {
		b = c
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l == 0 {
		o = ah
		p = l
		goto d
	}
	if l != ah&255 {
		o = ah
		p = l
		goto d
	}
	ai = l1 + 1
	aj = 16905194
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if n == 0 {
		o = ak
		p = n
		goto d
	}
	aV = 1
	if n == ak&255 {
		ai = ai + aV
		aj = aj + aV
		goto p
	}
	o = ak
	p = n
d:
	if p-o&255 == 0 {
		b = c
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q == 0 {
		s = al
		t = q
		goto e
	}
	if q != al&255 {
		s = al
		t = q
		goto e
	}
	am = l1 + 1
	an = 16853106
q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if r == 0 {
		s = ao
		t = r
		goto e
	}
	aW = 1
	if r == ao&255 {
		am = am + aW
		an = an + aW
		goto q
	}
	s = ao
	t = r
e:
	if t-s&255 == 0 {
		b = c
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u == 0 {
		w = ap
		x = u
		goto f
	}
	if u != ap&255 {
		w = ap
		x = u
		goto f
	}
	aq = l1 + 1
	ar = 16905177
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if v == 0 {
		w = as
		x = v
		goto f
	}
	aX = 1
	if v == as&255 {
		aq = aq + aX
		ar = ar + aX
		goto r
	}
	w = as
	x = v
f:
	if x-w&255 == 0 {
		b = c
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y == 0 {
		A = at
		B = y
		goto g
	}
	if y != at&255 {
		A = at
		B = y
		goto g
	}
	au = l1 + 1
	av = 16910526
s:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if z == 0 {
		A = aw
		B = z
		goto g
	}
	aY = 1
	if z == aw&255 {
		au = au + aY
		av = av + aY
		goto s
	}
	A = aw
	B = z
g:
	if B-A&255 == 0 {
		b = c
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if C == 0 {
		E = ax
		F = C
		goto h
	}
	if C != ax&255 {
		E = ax
		F = C
		goto h
	}
	ay = l1 + 1
	az = 16792408
t:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if D == 0 {
		E = aA
		F = D
		goto h
	}
	aZ = 1
	if D == aA&255 {
		ay = ay + aZ
		az = az + aZ
		goto t
	}
	E = aA
	F = D
h:
	if F-E&255 == 0 {
		b = c
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if G == 0 {
		I = aB
		J = G
		goto i
	}
	if G != aB&255 {
		I = aB
		J = G
		goto i
	}
	aC = l1 + 1
	aD = 16910461
u:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if H == 0 {
		I = aE
		J = H
		goto i
	}
	a0 = 1
	if H == aE&255 {
		aC = aC + a0
		aD = aD + a0
		goto u
	}
	I = aE
	J = H
i:
	if J-I&255 == 0 {
		b = c
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K == 0 {
		N = aF
		O = K
		goto j
	}
	if K != aF&255 {
		N = aF
		O = K
		goto j
	}
	aG = l1 + 1
	aH = 16927067
v:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if L == 0 {
		N = aI
		O = L
		goto j
	}
	a1 = 1
	if L == aI&255 {
		aG = aG + a1
		aH = aH + a1
		goto v
	}
	N = aI
	O = L
j:
	if O-N&255 == 0 {
		b = c
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if P == 0 {
		R = aJ
		S = P
		goto k
	}
	if P != aJ&255 {
		R = aJ
		S = P
		goto k
	}
	aK = l1 + 1
	aL = 16783198
w:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if Q == 0 {
		R = aM
		S = Q
		goto k
	}
	a2 = 1
	if Q == aM&255 {
		aK = aK + a2
		aL = aL + a2
		goto w
	}
	R = aM
	S = Q
k:
	if S-R&255 == 0 {
		b = c
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if T == 0 {
		V = aN
		W = T
		goto l
	}
	if T != aN&255 {
		V = aN
		W = T
		goto l
	}
	aO = l1 + 1
	aP = 16789748
x:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if U == 0 {
		V = aQ
		W = U
		goto l
	}
	a3 = 1
	if U == aQ&255 {
		aO = aO + a3
		aP = aP + a3
		goto x
	}
	V = aQ
	W = U
l:
	b = base.B2i32(W-V&255 == 0)
a:
	return b
}
func Fn4938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, k, g, l, n, o, h, p, q, d, r, s, t, e, i int32
	var f, u, j, v int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0+l1<<1+128))))
	c = b & 255
	if uint32(c) < 233 {
		f = c
		goto a
	}
	switch b&255 + -253 {
	case 0:
		goto b
	case 1:
		goto c
	default:
		d = c
	}
d:
	if d != 237 {
		e = d
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	s = *(*int32)(unsafe.Add(a, uint32(r+76)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+l1))))
	e = t
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[159]))))
	if i != 0 {
		j = i
		goto f
	}
	f = e
a:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[158]))))
	j = u
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j&255)+uint32(_consts[160]))))
	return v + 1
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	h = *(*int32)(unsafe.Add(a, uint32(o+68)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h+l1*p+1))))
	d = q
	goto d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	g = 8
	l = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(b)>>(uint(g)%32))<<2+g)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	f = n
	goto a
}
func Fn4984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, f, n, o, p, d, q, r, s, t, e, g, h, u int32
	var i, v, j, w, x, y, c int32
	_, _ = s, y
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G0
	f = l - 16
	m.G0 = f
	n = Fn1789(m, l1, f+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		d = n
	} else {
		p = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, p, 16788227)
		a = m.M
		d = -1
	}
	m.G0 = f + 16
	if d == -1 {
		h = 0
		u = *(*int32)(unsafe.Add(a, _consts[4]))
		i = *(*int32)(unsafe.Add(a, uint32(u+88)))
		if i == h {
			j = h
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(i+4)))
			j = v
		}
		if j == 0 {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			w = 0
			x = *(*int32)(unsafe.Add(a, _consts[1]))
			y = Fn4454(m, x, 17018688, b)
			a = m.M
			c = w
		} else {
			c = 0
		}
	} else {
		if uint32(d) < 6 {
			t = *(*int32)(unsafe.Add(a, _consts[20]))
			e = *(*int32)(unsafe.Add(a, uint32(t+d<<2)+uint32(_consts[161])))
			if e != 0 {
				g = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < g {
					c = e
				} else {
					*(*int32)(unsafe.Add(a, uint32(e))) = g + 1
					c = e
				}
			} else {
				c = 19619644
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
			q = 0
			r = *(*int32)(unsafe.Add(a, _consts[1]))
			s = Fn4454(m, r, 17018688, b+16)
			a = m.M
			c = q
		}
	}
	m.G0 = b + 32
	return c
}
func Fn5018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, e, f, o, p, q, c, r, G, H, I, s, t, u, v, g int32
	var h, J, K, w, b, x, y, z, A, k, B, L, C, N, i, d int32
	var O, P, D, Q, E, l, R, S, n, j int32
	_ = I
	F = m.G0
	e = F - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		q = l1
		goto e
	}
b:
	f = 0
	o = 1
	p = Fn4625(m, l1, l2, f, l3, 19660292, o, o, f, f, e+12)
	a = m.M
	if p == f {
		j = f
		goto a
	}
	q = p
e:
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if r == 19659888 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = Fn4454(m, H, 16953957, e)
	a = m.M
	j = G
a:
	m.G0 = e + 16
	return j
f:
	s = l0 + 32
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		d = t
		goto g
	}
	u = 0
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	if h == v {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115]))) = K + -1
	Fn2386(m, h)
	a = m.M
	b = h
i:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	B = b + -4
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | L&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	*(*int32)(unsafe.Add(a, uint32(b+8))) = u
	C = x + 3824
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	i = b
j:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	if i == 0 {
		goto k
	}
	d = i
g:
	if c == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if P&33554432 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d+16)))
	E = d + 8
	l = *(*int32)(unsafe.Add(a, uint32(E)))
	if Q <= l {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = l + 1
	R = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(R+l<<2))) = c
	n = 0
d:
	if -1 < n {
		j = 19619644
		goto a
	}
k:
	j = 0
	goto a
n:
	i = v
	goto j
h:
	w = Fn4588(m, 19608672)
	a = m.M
	if w == 0 {
		goto n
	}
	b = w
	goto i
c:
	Fn4503(m, 16937432, 569)
	a = m.M
	n = -1
	goto d
m:
	S = Fn1700(m, d, c)
	a = m.M
	n = S
	goto d
}
func Fn5038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h, i, j int32
	b = Fn2328(m, 19660336)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
		c = Fn4956(m, l0, l3, b)
		a = m.M
		if c == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < e {
			} else {
				f = e + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = f
				if f != 0 {
				} else {
					Fn2323(m, c)
					a = m.M
				}
			}
		}
		if l4 < 0 {
		} else {
			d = Fn4956(m, l0, l4, b)
			a = m.M
			if d == 0 {
			} else {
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
			}
		}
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
		return 0
	}
	return -1
}
func Fn5070(m *base.Module, l0 int32) {
	a := m.M
	var l, d, n, o, p, f, q, r, s, g, h, e, t, i, j, c int32
	var b, u, k, v, w, x, y int32
	var z, A int64
	_, _, _ = q, t, u
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[162]))
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[162])) = 1
	o = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if o != 0 {
		goto d
	}
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(p)
d:
	f = 19666336
	q = Fn9331(m, f)
	a = m.M
	r = Fn9332(m, f, 19551284)
	a = m.M
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = f
a:
	s = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	z = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	m.G0 = d + 16
	A = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	if z != A {
		goto e
	}
	g = l0 + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + -1
b:
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[122]))
	y = Fn9480(m, x)
	a = m.M
	Fn5228(m, y, 1, 16871562, 16932421, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	t = base.B2i32(e == 1)
	if e == 1 {
		goto g
	}
	i = e
h:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	if e == 1 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j&1 == 0 {
		goto c
	}
	c = j
i:
	if c&2 == 0 {
		goto j
	}
	Fn5157(m, l0, 1905, l0)
	a = m.M
	return
g:
	i = 0
	goto h
c:
	v = *(*int32)(unsafe.Add(a, _consts[122]))
	w = Fn9480(m, v)
	a = m.M
	Fn5228(m, w, 1, 16871547, 16930547, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto c
j:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	u = base.B2i32(b == c&255)
	if b == c&255 {
		goto l
	}
	k = b
m:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	if b == c&255 {
		goto b
	}
	if b&1 != 0 {
		c = b
		goto i
	}
	goto k
l:
	k = 0
	goto m
}
func Fn5071(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, d, q, r, s, g, t, u, v, h, i, j, e, w, k, l int32
	var c, n, b, x, o, y, z, f int32
	var A, B int64
	_, _, _ = t, w, x
	p = m.G0
	d = p - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[162]))
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[162])) = 1
	r = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if r != 0 {
		goto d
	}
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(s)
d:
	g = 19666336
	t = Fn9331(m, g)
	a = m.M
	u = Fn9332(m, g, 19551284)
	a = m.M
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = g
b:
	v = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	A = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	m.G0 = d + 16
	B = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	if A != B {
		f = -1
		goto a
	}
	h = l0 + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i + -1
f:
	f = 0
a:
	return f
e:
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
	j = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	w = base.B2i32(e == 1)
	if e == 1 {
		goto g
	}
	k = e
h:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	if e == 1 {
		f = j
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l&1 == 0 {
		goto c
	}
	c = l
i:
	if c&2 == 0 {
		goto j
	}
	Fn5157(m, l0, 1905, l0)
	a = m.M
	goto f
g:
	k = j
	goto h
c:
	y = *(*int32)(unsafe.Add(a, _consts[122]))
	z = Fn9480(m, y)
	a = m.M
	Fn5228(m, z, 1, 16871547, 16930547, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto c
j:
	n = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	x = base.B2i32(b == c&255)
	if b == c&255 {
		goto l
	}
	o = b
m:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	if b == c&255 {
		f = n
		goto a
	}
	if b&1 != 0 {
		c = b
		goto i
	}
	goto k
l:
	o = n
	goto m
}
func Fn5124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, f, i, j, w, x, k, y, g, b, l, z, h, n, o, A int32
	var B, C, D, p, E, F, G, d, q, r, c, s, H, t, I, u int32
	var J, K, L, N, O, P, e int32
	_, _ = G, N
	v = m.G0
	f = v - 16
	m.G0 = f
	if l0 == 19619644 {
		e = 1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if j == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(j+132)))
	if w == 0 {
		goto d
	}
	x = 0
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	y = m.G0
	g = y - 16
	m.G0 = g
	b = Fn509(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	c = -1
c:
	m.G0 = g + 16
	if c != -1 {
		goto g
	}
	s = 0
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if t == s {
		u = s
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = I
h:
	if u != 0 {
		e = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
i:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, P, 16884880)
	a = m.M
	e = O
a:
	m.G0 = f + 16
	return e
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if -1 < c {
		e = 1
		goto a
	}
	goto i
d:
	J = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = Fn4454(m, L, 17024217, f)
	a = m.M
	e = K
	goto a
f:
	l = Fn1792(m, b)
	a = m.M
	if l != -1 {
		d = l
		goto e
	}
	z = 0
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if n == z {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == 0 {
		goto b
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = Fn4470(m, o, B)
	a = m.M
	if C == A {
		goto b
	}
	Fn4460(m, h)
	a = m.M
	if k != 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if D&3 == 2 {
		goto k
	}
	p = 2147483647
l:
	d = p
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		c = d
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		c = d
		goto c
	}
	Fn2323(m, b)
	a = m.M
	c = d
	goto c
b:
	d = -1
	goto e
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	G = Fn4459(m, h, k, 16846570, g)
	a = m.M
	goto b
k:
	p = -2147483648
	goto l
}
func Fn5134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, d, e, l, f, g, n, o, p, h, q, B, r, i, j, C int32
	var s, t, D, u, E, v, F, w, G, H, k, I, b, x, y, J int32
	var z, K, L, c int32
	_ = K
	A = m.G0
	d = A - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19619052 {
		goto c
	}
	l = 19619052
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto g
	}
	g = e
h:
	if g != l {
		goto i
	}
	j = 1
d:
	if j != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, C, 16899825)
	a = m.M
	c = -1
a:
	m.G0 = d + 16
	return c
c:
	if l2 != 0 {
		goto j
	}
	s = -1
	t = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if u == t {
		v = t
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = E
k:
	if v != 0 {
		c = s
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, F, 16965334)
	a = m.M
	c = s
	goto a
b:
	j = i
	goto d
g:
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if p < 1 {
		i = o
		goto b
	}
	h = f + 16
	q = p
l:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B == l {
		goto m
	}
	r = q + -1
	if r == 0 {
		i = o
		goto b
	}
	h = h + 4
	q = r
	goto l
n:
	i = 0
	goto b
i:
	n = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if n != 0 {
		g = n
		goto h
	}
	goto n
m:
	j = 1
	goto d
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if w == 19619052 {
		goto e
	}
	G = Fn2866(m, w, 19619052)
	a = m.M
	if G != 0 {
		goto e
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	k = 0
o:
	if k != 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	b = Fn2268(m, l0)
	a = m.M
	if b != 0 {
		goto q
	}
	z = 0
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	K = Fn4454(m, I, 16940840, d)
	a = m.M
	c = -1
	goto a
p:
	L = Fn2031(m, k, l1, l2)
	a = m.M
	c = L
	goto a
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = H
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	J = Fn3381(m, b)
	a = m.M
	z = J
	goto r
}
func Fn5142(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, o, F, e, p, G, H, q, I, c, J, b, K, r, L, s int32
	var t, f, u, v, g, N, O, P, h, w, x, i, Q, R, y, S int32
	var z, j, A, B, k, T, U, d, l, V, W, X, Y, Z, C, D int32
	var n int64
	_ = X
	E = m.G0
	o = E - 16
	m.G0 = o
	F = 0
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	if p == F {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131]))) = H + -1
	c = p
j:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(J)
	b = c
k:
	if b == 0 {
		goto a
	}
	if l0 == 0 {
		goto e
	}
	K = Fn9540(m, l0)
	a = m.M
	r = b + 20
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 0
	t = Fn3392(m, b, l0, K, 1, s, s)
	a = m.M
	if -1 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L
l:
	if -1 < t {
		goto m
	}
	if b == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	if N != 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131]))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130]))) = b
a:
	m.G0 = o + 16
	return
i:
	q = Fn2579(m, 36)
	a = m.M
	if q != 0 {
		c = q
		goto j
	}
	I = Fn4493(m)
	a = m.M
	b = I
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l2
	y = b + 20
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Fn3325(m, b, l1, l2)
	a = m.M
	if -1 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S
o:
	if -1 < z {
		goto p
	}
	if b == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		goto c
	}
	Fn2323(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	if T != 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131]))) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130]))) = b
r:
	goto a
m:
	P = Fn3257(m, b, 17032206, 2)
	a = m.M
	if -1 < P {
		goto e
	}
	if b == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	if Q != 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131]))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130]))) = b
t:
	goto a
f:
	goto a
n:
	Fn2582(m, b)
	a = m.M
	goto f
h:
	goto t
s:
	Fn2582(m, b)
	a = m.M
	goto h
p:
	d = Fn3264(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	if V != 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131]))) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130]))) = b
v:
	if d == 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[117]))
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4458(m, Z, Y, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
	goto a
g:
	goto r
q:
	Fn2582(m, b)
	a = m.M
	goto g
u:
	Fn2582(m, b)
	a = m.M
	goto v
}
func Fn5197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, i, j, d, k, u, v, l, e, b, n, f, g, o, p int32
	var q, r, s, w, x, y, t int32
	h = 4
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	i = *(*int32)(unsafe.Add(a, uint32(c+h)))
	j = l1 + 7
	d = j & -8
	k = i + d
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(u) < uint32(k) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = c
	p = i
	q = k
	r = v
b:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = q
	s = r + p
	if s != 0 {
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = Fn1228(m, w)
	a = m.M
	return x
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = t
e:
	return s
a:
	l = 8192
	if uint32(j) < uint32(l) {
		goto f
	}
	e = d
g:
	b = Fn2579(m, e+16)
	a = m.M
	if b == 0 {
		goto d
	}
	n = 8
	*(*int32)(unsafe.Add(a, uint32(b+n))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = f
	*(*int32)(unsafe.Add(a, uint32(c+n))) = b
	g = (b+23)&-8 - f
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	o = b
	p = g
	q = g + d
	r = f
	goto b
f:
	e = l
	goto g
}
func Fn5251(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, f, k, u, g, v, h, w, l, n, d, i, x, e, y, o int32
	var p, q, r, c, b, z, s, j int32
	_, _, _, _, _, _ = t, u, v, x, y, z
	t = 1780
	f = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	if f != 0 {
		goto d
	}
	k = 1
e:
	*(*uint8)(unsafe.Add(a, _consts[165])) = uint8(k)
	if f != 0 {
		u = Fn5057(m, 19666948, -1, 1)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, _consts[166]))
	if g < 32 {
		goto f
	}
	v = 1780
	h = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	w = base.B2i32(h == 1)
	if h == 1 {
		goto g
	}
	l = h
h:
	*(*uint8)(unsafe.Add(a, _consts[165])) = uint8(l)
	n = -1
	if w == 0 {
		p = n
		goto a
	}
	j = n
b:
	return j
d:
	k = f
	goto e
a:
	q = 19666948
	r = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	if r&1 == 0 {
		goto c
	}
	c = r
i:
	if c&2 == 0 {
		goto j
	}
	Fn5157(m, q, 1905, q)
	a = m.M
k:
	j = p
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[167]))) = l0
	d = 1
	*(*int32)(unsafe.Add(a, _consts[166])) = g + d
	i = 0
	x = 1780
	e = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	y = base.B2i32(e == d)
	if e == d {
		goto l
	}
	o = e
m:
	*(*uint8)(unsafe.Add(a, _consts[165])) = uint8(o)
	if e == d {
		j = i
		goto b
	}
	p = i
	goto a
g:
	l = 0
	goto h
l:
	o = i
	goto m
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto c
j:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	z = base.B2i32(b == c&255)
	if b == c&255 {
		goto o
	}
	s = b
p:
	*(*uint8)(unsafe.Add(a, _consts[165])) = uint8(s)
	if b == c&255 {
		goto k
	}
	if b&1 != 0 {
		c = b
		goto i
	}
	goto n
o:
	s = 0
	goto p
}
func Fn5379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, h, r, s, d, t, i, j, c, u, k, f, v, e, l int32
	var n, w, o, p, g int32
	q = m.G0
	b = q - 16
	m.G0 = b
	h = -1
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3856)))
	d = Fn2348(m, s, 16870169)
	a = m.M
	if d != 0 {
		t = Fn2348(m, d, l2)
		a = m.M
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
		c = t
	} else {
		c = 0
	}
	if c == 0 {
		g = h
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(b))) = 16942191
		u = m.G0
		k = 16
		f = u - k
		m.G0 = f
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
		v = *(*int32)(unsafe.Add(a, _consts[4]))
		e = Fn910(m, v, c, 16963159, b)
		a = m.M
		m.G0 = f + k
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
		if e == 0 {
			g = h
		} else {
			w = Fn2031(m, l0, 16942000, e)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < o {
			} else {
				p = o + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = p
				if p != 0 {
				} else {
					Fn2323(m, e)
					a = m.M
				}
			}
			g = w >> 31
		}
	}
	m.G0 = b + 16
	return g
}
func Fn5434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, b, d, h, i int64
	var e, k, j int32
	f = 9223372036854775807
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = c + 9223372036
	if uint64(g) < 18446744073 {
		goto c
	}
	b = c>>63 ^ f
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	d = base.I64_extend_i32_s(e)
	if e < 1 {
		goto e
	}
	if d^9223372036854775807 < b {
		i = f
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = b + d
	if uint64(g) < 18446744073 {
		j = 0
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, k, 16800950)
	a = m.M
	j = -1
f:
	return j
c:
	b = c * 1000000000
	goto d
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto g
e:
	if e == 0 {
		goto b
	}
	h = int64(-9223372036854775807 - 1)
	if h-d <= b {
		goto b
	}
	i = h
	goto a
}
func Fn5460(m *base.Module, l0 int64) int64 {
	a := m.M
	var s, i, b, t, c, u, j, k, l, f int32
	var n, o, p, v, q, g, d, h, r, e int64
	s = m.G0
	i = 16
	b = s - i
	m.G0 = b
	t = m.G0
	c = t - i
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, _consts[70]))
	j = Fn9195(m, u, 1, c+8)
	a = m.M
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = j
	l = -1
d:
	m.G0 = c + 16
	if l != 0 {
		e = 0
		goto b
	}
	q = 9223372036854775807
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(g+9223372036) < 18446744073 {
		goto e
	}
	d = g>>63 ^ q
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = base.I64_extend_i32_s(f)
	if f < 1 {
		goto g
	}
	if d <= h^9223372036854775807 {
		goto a
	}
	e = q
b:
	m.G0 = b + 16
	return l0 - e
c:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	n = *(*int64)(unsafe.Add(a, uint32(c)+8))
	o = 1000000000
	p = base.I64_div_u_s(n, o)
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	v = n - p*o
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(v)
	l = k
	goto d
e:
	d = g * 1000000000
	goto f
a:
	e = d + h
	goto b
g:
	if f == 0 {
		goto a
	}
	r = int64(-9223372036854775807 - 1)
	if d < r-h {
		e = r
		goto b
	}
	goto a
	goto a
}
func Fn5477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, c, h, r, d, i, j, s, t, k, u, e, v, l, n int32
	var w, o, p, q, b int32
	f = 7
	g = 24
	c = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	h = *(*int32)(unsafe.Add(a, uint32(c+g)))
	if h&12 != 0 {
		d = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if r != 0 {
		d = f
		goto b
	}
	d = (h ^ -1) << 3 & 8
b:
	i = -1
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	if s != 0 {
		goto c
	}
	k = 1
d:
	if k == 0 {
		b = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if u != 627 {
		b = i
		goto a
	}
	e = -1
	switch d {
	case 0:
		goto e
	default:
		l = e
	case 8:
		b = e
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if uint32(n) < 2 {
		b = e
		goto a
	}
	w = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = n
	if l3 != 0 {
		goto g
	}
	o = -92
h:
	if l3 != 0 {
		goto i
	}
	p = -91
j:
	if l == l2+l3 {
		goto k
	}
	q = p
l:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(q)
	b = 0
a:
	return b
c:
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	k = base.B2i32(t != 0)
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(c+28)))
	l = v
	goto f
g:
	o = -111
	goto h
i:
	p = -110
	goto j
k:
	q = o
	goto l
}
func Fn5489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, g, h, i, b, j, k, l, d, n, o, p, q, r, s int32
	var e, t, u int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if f != 0 {
		goto b
	}
	if c != 128 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[171]))))
	if h != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = i & -2
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if j != 19578504 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if k&672 != 0 {
		goto a
	}
	l = 201
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[172]))))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[173]))))
	p = n<<3 | o
	*(*uint16)(unsafe.Add(a, uint32(l0+2))) = uint16(p)
	return
b:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[158]))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	e = l0 + 2
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t&7<<1)+uint32(_consts[170]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	return
a:
	q = 200
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	r = 416
	*(*uint16)(unsafe.Add(a, uint32(l0+2))) = uint16(r)
	return
}
func Fn5563(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, x, o, p, h, q, y, b, i, j, z, c, r, s, t int32
	var A, B, C, u, D, E, F, G, k, v, w, H, I, J, K, L int32
	var d, N, O, P, Q, R, e, S, T, U, V, W, f, X, Y, Z int32
	var aa, ab, g, ac, ad, ae, af int32
	_ = G
	l = l0 + 32
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	x = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if x < 1 {
		goto c
	}
	o = 0
	p = n
	h = o
	q = o
d:
	y = *(*int32)(unsafe.Add(a, uint32(p+12)))
	b = *(*int32)(unsafe.Add(a, uint32(y+h)))
	i = 16
	j = *(*int32)(unsafe.Add(a, uint32(b+i)))
	z = m.G0
	c = z - i
	m.G0 = c
	r = 4
	s = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	t = *(*int32)(unsafe.Add(a, uint32(j+r)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if A&i == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if B&16 == 0 {
		goto a
	}
	if j != l1 {
		goto e
	}
	k = 0
b:
	m.G0 = c + 16
	if k == 0 {
		goto f
	}
	v = q + 1
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if !(H <= v) {
		p = w
		h = h + 4
		q = v
		goto d
	}
c:
	af = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn4467(m, af, 16865599)
	a = m.M
	return
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(b+20)))
	L = m.G0
	d = L - 16
	m.G0 = d
	N = Fn1789(m, K, d+12)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, P, 16876685)
	a = m.M
g:
	m.G0 = d + 16
	Q = *(*int32)(unsafe.Add(a, uint32(b+24)))
	R = m.G0
	e = R - 16
	m.G0 = e
	S = Fn1789(m, Q, e+12)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if T == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, U, 16876685)
	a = m.M
h:
	m.G0 = e + 16
	V = *(*int32)(unsafe.Add(a, uint32(b+28)))
	W = m.G0
	f = W - 16
	m.G0 = f
	X = Fn1789(m, V, f+12)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Y == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, Z, 16876685)
	a = m.M
i:
	m.G0 = f + 16
	aa = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ab = m.G0
	g = ab - 16
	m.G0 = g
	ac = Fn1789(m, aa, g+12)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ad == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ae, 16876685)
	a = m.M
j:
	m.G0 = g + 16
	Fn4518(m, J, N, S+1, X, ac+1)
	a = m.M
	return
a:
	u = 12
	D = *(*int32)(unsafe.Add(a, uint32(s+u)))
	E = *(*int32)(unsafe.Add(a, uint32(t+u)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = Fn4454(m, F, 16831626, c)
	a = m.M
	k = -1
	goto b
e:
	C = Fn3443(m, j, l1)
	a = m.M
	k = C
	goto b
}
func Fn5570(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, B, C, D, E, F, G, H, I, f, J, i, K, c, j int32
	var L, N, O, n, o, d, P, p, q, Q, r, R, s, t, S, u int32
	var v, w, T, e, x, y, z, g, h, k, U, V, W, l int32
	_, _, _ = F, S, V
	A = m.G0
	b = A - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Fn4454(m, E, 17030080, b)
	a = m.M
	l = D
d:
	m.G0 = b + 32
	return l
g:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	f = *(*int32)(unsafe.Add(a, uint32(I+3840)))
	if f == 0 {
		J = *(*int32)(unsafe.Add(a, _consts[90]))
		Fn4467(m, J, 16899179)
		a = m.M
		l = G
		goto d
	}
	i = b + 28
	K = m.G0
	c = K - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if j == 19614240 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if L&536870912 != 0 {
		goto a
	}
	N = Fn2866(m, j, 19614240)
	a = m.M
	if N != 0 {
		goto a
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	k = -1
e:
	m.G0 = c + 16
	if k != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	U = *(*int32)(unsafe.Add(a, _consts[90]))
	V = Fn4454(m, U, 16946412, b+16)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = W
	goto d
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if O != 19646544 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != -1 {
		w = n
		goto f
	}
i:
	o = Fn2347(m, l0)
	a = m.M
	if o != -1 {
		w = o
		goto f
	}
	d = Fn4477(m)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if P == p {
		goto j
	}
	Fn4456(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	k = -1
	goto e
f:
	T = Fn1934(m, f, l0, w, c+12)
	a = m.M
	if T != -3 {
		goto k
	}
	g = 0
	h = -1
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	k = h
	goto e
j:
	q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if q != 19614240 {
		goto l
	}
	s = 17017318
	t = p
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	S = Fn4454(m, t, s, c)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
	goto b
l:
	Q = Fn2866(m, q, 19614240)
	a = m.M
	if Q != 0 {
		goto n
	}
	r = 17017359
o:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	s = r
	t = R
	goto m
n:
	r = 17017318
	goto o
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		x = 0
		g = x
		h = x
		goto c
	}
	y = 1
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		g = e
		h = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	g = e
	h = y
	goto c
}
func Fn5577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, I, J, i, q, K, L, N, r, c, k, O, l, P, Q, R int32
	var s, t, S, n, u, T, U, v, V, b, f, W, X, g, o, Y int32
	var Z, aa, ab, ac, w, x, d, ad, y, z, ae, A, af, B, C, ag int32
	var D, E, F, ah, h, e, j, G, H int32
	_ = ag
	if l2 == 0 {
		goto g
	}
	p = Fn9540(m, l1)
	a = m.M
	if -1 < p {
		goto h
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, J, 16876201)
	a = m.M
	c = I
i:
	if c != 0 {
		goto j
	}
	return -1
a:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	return j
g:
	u = Fn9540(m, l1)
	a = m.M
	if -1 < u {
		goto k
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, U, 16876201)
	a = m.M
	b = T
l:
	if b != 0 {
		goto m
	}
	return -1
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0+3840)))
	if k != 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn4467(m, O, 16899179)
	a = m.M
	e = c
	j = -1
	goto a
h:
	i = 0
	q = Fn3308(m, l1, p, 1, i, i)
	a = m.M
	if q == i {
		r = i
		goto o
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[20]))
	N = Fn3312(m, L, q, K)
	a = m.M
	r = N
o:
	c = r
	goto i
n:
	l = *(*int32)(unsafe.Add(a, uint32(k+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if P&32 != 0 {
		goto p
	}
	if l == 19614240 {
		goto q
	}
	Q = Fn2866(m, l, 19614240)
	a = m.M
	if Q == 0 {
		goto r
	}
q:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, R, 16789825)
	a = m.M
	n = -1
e:
	e = c
	j = n
	goto a
p:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
s:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = t + 1
t:
	S = Fn1946(m, k, c, l2)
	a = m.M
	n = S
	goto e
r:
	Fn4503(m, 16937485, 2799)
	a = m.M
	n = -1
	goto e
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0+3840)))
	if f != 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn4467(m, W, 16899179)
	a = m.M
	e = b
	j = -1
	goto a
k:
	v = 0
	V = Fn3308(m, l1, u, 1, v, v)
	a = m.M
	b = V
	goto l
u:
	X = m.G0
	g = X - 16
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if Y&32 != 0 {
		goto v
	}
	if o == 19614240 {
		goto w
	}
	Z = Fn2866(m, o, 19614240)
	a = m.M
	if Z == 0 {
		goto x
	}
w:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aa, 16855102)
	a = m.M
	h = -1
b:
	m.G0 = g + 16
	e = b
	j = h >> 31
	goto a
v:
	ab = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ab != 0 {
		goto y
	}
	h = 0
	goto b
x:
	Fn4503(m, 16937485, 3288)
	a = m.M
	h = -1
	goto b
y:
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ac != 19646544 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if w != -1 {
		F = w
		goto f
	}
z:
	x = Fn2347(m, b)
	a = m.M
	if x != -1 {
		F = x
		goto f
	}
	d = Fn4477(m)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if ad == y {
		goto A
	}
	Fn4456(m, d)
	a = m.M
c:
	h = -1
	goto b
f:
	ah = Fn1978(m, f, b, F, 0)
	a = m.M
	h = ah
	goto b
A:
	z = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if z != 19614240 {
		goto B
	}
	B = 17017318
	C = y
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	ag = Fn4454(m, C, B, g)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
	goto c
B:
	ae = Fn2866(m, z, 19614240)
	a = m.M
	if ae != 0 {
		goto D
	}
	A = 17017359
E:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	B = A
	C = af
	goto C
D:
	A = 17017318
	goto E
}
func Fn5596(m *base.Module, l0 int32) {
	a := m.M
	var G, d, H, I, J, K, e, p, q, j, k, h, L, r, l, s int32
	var f, N, O, b, i, P, Q, R, S, T, t, U, c, V, W, u int32
	var v, w, n, X, x, Y, Z, o, y, z, A, g, aa, B, C, D int32
	var E int32
	var F int64
	_ = S
	G = m.G0
	d = G - 16
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	if H != 0 {
		goto h
	}
	I = 0
	J = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if J == I {
		goto i
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(d))) = F
j:
	e = Fn9582(m, 1, 8)
	a = m.M
	if e == 0 {
		goto a
	}
	p = 0
	q = Fn9555(m, l0)
	a = m.M
	if 536870910 < uint32(q) {
		h = p
		goto d
	}
	j = q<<2 + 4
	k = Fn9577(m, j)
	a = m.M
	if k == 0 {
		h = p
		goto d
	}
	if j == 0 {
		goto k
	}
	base.MemoryCopy(m, k, l0, j)
k:
	h = k
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto l
	}
	Fn9580(m, e)
	a = m.M
a:
	m.G0 = d + 16
	return
m:
	*(*int32)(unsafe.Add(a, _consts[176])) = e
	goto a
h:
	f = Fn3305(m, l0, -1)
	a = m.M
	if f == 0 {
		goto a
	}
	N = 0
	O = m.G0
	b = O - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if i == N {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, _consts[174]))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&16 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 19723964
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	S = Fn4454(m, R, 17030080, b)
	a = m.M
b:
	Fn4460(m, i)
	a = m.M
p:
	m.G0 = b + 16
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
	goto a
i:
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[175])) = uint8(K)
	Fn5269(m, d, 19665168)
	a = m.M
	goto j
l:
	L = 0
	r = *(*int32)(unsafe.Add(a, _consts[176]))
	if r == L {
		goto m
	}
	l = r
q:
	s = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if s != 0 {
		l = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = e
	goto a
n:
	Fn5245(m, 16911029, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	T = *(*int32)(unsafe.Add(a, uint32(i+8)))
	t = *(*int32)(unsafe.Add(a, uint32(T+3840)))
	if t != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
c:
	w = 0
	n = Fn1692(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if n == w {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(i+8)))
	x = *(*int32)(unsafe.Add(a, uint32(X+3840)))
	if x != 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn4467(m, Y, 16899179)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	if z != 0 {
		goto b
	}
	Fn2323(m, o)
	a = m.M
	goto b
f:
	aa = Fn1701(m, g, f)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	if aa == 0 {
		goto p
	}
	goto b
r:
	U = Fn1954(m, t, 19723964, b+12)
	a = m.M
	if U < 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&2 != 0 {
		g = c
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
	goto c
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A == 0 {
		goto b
	}
	g = A
	goto f
s:
	Z = Fn1964(m, x, 19723964, n)
	a = m.M
	if Z == 0 {
		goto t
	}
	goto e
	goto e
}
func Fn5609(m *base.Module) int32 {
	a := m.M
	var l, D, e, c, n, o, p, q, g, r, E, s, F, b, f, t int32
	var u, G, H, v, I, h, w, x, i, y, J, z, j, K, k, A int32
	var B, C, d int32
	l = 0
	D = m.G0
	e = D - 16
	m.G0 = e
	c = Fn4590(m, 19637168, 296)
	a = m.M
	if c != 0 {
		goto c
	}
	b = 0
d:
	if b == 0 {
		d = l
		goto a
	}
	f = 16
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	u = Fn9540(m, t)
	a = m.M
	if -1 < u {
		goto f
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, H, 16876201)
	a = m.M
	h = G
g:
	if h != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		d = l
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	i = 0
	if x == i {
		C = i
		goto b
	}
	d = i
a:
	m.G0 = e + 16
	return d
i:
	base.MemoryFill(m, c+16, int32(0), int32(1184))
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
	p = o + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = c + -8
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	r = c + -4
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q | E&3
	s = n + 3824
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	b = c
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	goto i
b:
	Fn2323(m, b)
	a = m.M
	d = C
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	J = m.G0
	z = 16
	j = J - z
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	k = Fn910(m, K, 19635216, 17018037, e)
	a = m.M
	m.G0 = j + z
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		d = k
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		d = k
		goto a
	}
	C = k
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+f))) = h
	y = f + 4
	if y != 1200 {
		f = y
		goto e
	}
	goto j
f:
	v = 0
	I = Fn3308(m, t, u, 1, v, v)
	a = m.M
	h = I
	goto g
}
func Fn5643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, I, s, b, p, J, i, t, K, L, N, O, P, Q, u, R int32
	var c, v, S, T, U, w, x, V, W, X, y, z, A, j, B, C int32
	var k, D, Y, l, n, Z, aa, f, ab, E, o, F, d, ac, G, q int32
	var r, H, g, e int32
	_, _ = ab, ac
	h = 0
	I = m.G0
	s = 16
	b = I - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	J = m.G0
	i = J - s
	m.G0 = i
	if l1 == h {
		goto c
	}
	t = 4
	K = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&t == 0 {
		goto c
	}
	if l2 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if O&536870912 == 0 {
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	P = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Q = Fn4610(m, l1+16, P, l2, 0, 16881981, 19850080, i+12)
	a = m.M
	u = Q
g:
	m.G0 = i + 16
	if u == 0 {
		e = h
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn5587(m, R)
	a = m.M
	if c != -1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if v == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if S == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T == 0 {
		e = h
		goto a
	}
	U = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if x != 0 {
		goto h
	}
	V = Fn4470(m, 0, w)
	a = m.M
	y = V
i:
	if y == 0 {
		e = U
		goto a
	}
	z = 0
	A = p + 88
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	if j == z {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto e
	}
	Fn2323(m, j)
	a = m.M
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	e = k
a:
	m.G0 = b + 16
	return e
c:
	Fn4503(m, 16938006, 1435)
	a = m.M
	u = 0
	goto g
d:
	if 1024 < uint32(c) {
		goto j
	}
	g = c<<4 + 19674560
b:
	e = g
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(x+4)))
	X = Fn4470(m, W, w)
	a = m.M
	y = X
	goto i
j:
	if 1073741823 < uint32(c) {
		goto k
	}
	Y = 0
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	if n == Y {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40]))) = aa + -1
	Fn2386(m, n)
	a = m.M
	o = n
m:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = c
	F = 8
	*(*int32)(unsafe.Add(a, uint32(o+F))) = F
	g = o
	goto b
k:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto n
	}
	ac = Fn4493(m)
	a = m.M
	g = 0
	goto b
l:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		ab = Fn4493(m)
		a = m.M
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	E = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < E {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = E + 1
o:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	o = f
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	G = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < G {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = G + 1
p:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 16
	q = c
	r = d + 12
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = q & 1073741823
	H = int32(uint32(q) >> 30)
	if H != 0 {
		q = H
		r = r + 4
		goto q
	}
	g = d
	goto b
}
func Fn5647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, f, b, d, k, l, c, n, o, p, g, q, r, h, i, s int32
	var t, u, v, w, x, y, e int32
	_, _ = q, y
	j = m.G0
	f = 16
	b = j - f
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if k&f != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
		if d != 19646544 {
			v = *(*int32)(unsafe.Add(a, uint32(d+12)))
			*(*int32)(unsafe.Add(a, uint32(b))) = v
			w = 0
			x = *(*int32)(unsafe.Add(a, _consts[0]))
			y = Fn4454(m, x, 16823806, b)
			a = m.M
			e = w
		} else {
			r = *(*int32)(unsafe.Add(a, _consts[20]))
			h = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
			}
			i = b + 12
			s = *(*int32)(unsafe.Add(a, uint32(i)))
			t = Fn3312(m, r, s, 0)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(i))) = t
			u = *(*int32)(unsafe.Add(a, uint32(b)+12))
			e = u
		}
	} else {
		l = m.G0
		c = l - 16
		m.G0 = c
		n = *(*int32)(unsafe.Add(a, _consts[0]))
		if l1 != 19619644 {
			o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			p = *(*int32)(unsafe.Add(a, uint32(o+12)))
			g = p
		} else {
			g = 16896318
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16835469
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16789738
		*(*int32)(unsafe.Add(a, uint32(c))) = 16853098
		q = Fn4454(m, n, 16823403, c)
		a = m.M
		m.G0 = c + 16
		e = 0
	}
	m.G0 = b + 16
	return e
}
func Fn5763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, r, e, f, s, t, u, v, g, h, i, j, w, d, x int32
	var k, l, n, c, b, y, o int32
	_, _, _, _, _ = r, s, w, x, y
	if l1 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[178]))
	q = Fn9335(m, p)
	a = m.M
	if q != 0 {
		goto a
	}
	r = 5744
	e = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	if e != 0 {
		goto d
	}
	f = 1
e:
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(f)
	if e == 0 {
		goto f
	}
	s = Fn5057(m, 19670912, -1, 0)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, _consts[180]))
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[181]))
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(v+84)))
	h = 0
	i = Fn4724(m, u, l0+(g<<17>>31-base.B2i32(g&24 != h))<<3)
	a = m.M
	if i == h {
		goto b
	}
	j = Fn5767(m)
	a = m.M
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = j
b:
	w = 5744
	d = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	x = base.B2i32(d == 1)
	if d == 1 {
		goto g
	}
	k = d
h:
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(k)
	if d == 1 {
		goto a
	}
	l = 19670912
	n = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	if n&1 == 0 {
		goto c
	}
	c = n
i:
	if c&2 == 0 {
		goto j
	}
	Fn5157(m, l, 1905, l)
	a = m.M
a:
	return 0
d:
	f = e
	goto e
g:
	k = 0
	goto h
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto c
j:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	y = base.B2i32(b == c&255)
	if b == c&255 {
		goto l
	}
	o = b
m:
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(o)
	if b == c&255 {
		goto a
	}
	if b&1 != 0 {
		c = b
		goto i
	}
	goto k
l:
	o = 0
	goto m
}
func Fn5786(m *base.Module) int32 {
	a := m.M
	var u, c, v, i, k, w, x, f, y, l, z, A, n, o, p, e int32
	var d, B, q, r, s, t, j, C, b, g, D, E, F, h int32
	_, _, _, _, _ = v, w, x, y, B
	u = m.G0
	c = u - 16
	m.G0 = c
	v = 5744
	i = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	if i != 0 {
		goto d
	}
	k = 1
e:
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(k)
	if i == 0 {
		goto f
	}
	w = Fn5057(m, 19670912, -1, 0)
	a = m.M
f:
	x = 5744
	f = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	y = base.B2i32(f == 1)
	if f == 1 {
		goto g
	}
	l = f
h:
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(l)
	z = *(*int32)(unsafe.Add(a, _consts[182]))
	A = *(*int32)(unsafe.Add(a, _consts[183]))
	n = *(*int32)(unsafe.Add(a, _consts[180]))
	if f == 1 {
		goto b
	}
	o = 19670912
	p = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	if p&1 == 0 {
		goto c
	}
	e = p
i:
	if e&2 == 0 {
		goto j
	}
	Fn5157(m, o, 1905, o)
	a = m.M
b:
	if n != 0 {
		goto k
	}
	r = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	if n != 0 {
		goto m
	}
	s = 0
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = 16863898
	j = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	g = Fn5126(m, t, j)
	a = m.M
	if g < j {
		h = j
		goto a
	}
	if g != 0 {
		goto o
	}
	h = 19619644
a:
	m.G0 = b + 16
	m.G0 = c + 16
	return h
d:
	k = i
	goto e
g:
	l = 0
	goto h
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto c
j:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	B = base.B2i32(d == e&255)
	if d == e&255 {
		goto q
	}
	q = d
r:
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(q)
	if d == e&255 {
		goto b
	}
	if d&1 != 0 {
		e = d
		goto i
	}
	goto p
q:
	q = 0
	goto r
k:
	r = z
	goto l
m:
	s = A
	goto n
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if g == 1 {
		E = Fn5127(m, b+8, b+4)
		a = m.M
		h = E
		goto a
	}
	F = Fn5128(m, b+8, b+4, 0, g)
	a = m.M
	h = F
	goto a
}
func Fn5809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, q, j, d, k, r, b, e, f, s, l, n, t, o, u int32
	var g, p, h int32
	i = l1 & 3
	if i == 0 {
		d = l0
		goto c
	}
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[184])))
	j = Fn5801(m, l0, q, c)
	a = m.M
	if j == c {
		h = c
		goto a
	}
	d = j
c:
	k = l1 >> 2
	if k != 0 {
		goto d
	}
	return d
a:
	return h
d:
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	b = d
	e = k
	f = r + 6160
e:
	if e&1 != 0 {
		goto f
	}
	g = b
g:
	p = e >> 1
	if p != 0 {
		b = g
		e = p
		f = f + 4
		goto e
	}
	h = g
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	l = Fn5803(m, b, s)
	a = m.M
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if n < 8 {
		goto h
	}
	Fn2582(m, b)
	a = m.M
b:
	if l != 0 {
		g = l
		goto g
	}
	h = 0
	goto a
h:
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	o = t + n<<2
	u = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185]))) = b
	goto b
}
func Fn5851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, r, e, s, f, b, g, t, c, h, u, i, l, n, o, v int32
	var k, p, j, q int32
	d = 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	if r != 0 {
		d = d + 4
		goto d
	}
	e = 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1+e)))
	if s != 0 {
		e = e + 4
		goto e
	}
	f = (d+0)>>2 + (e+0)>>2 + 1
	b = Fn2575(m, f<<2+4)
	a = m.M
	if b == 0 {
		goto b
	}
	g = 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if t != 0 {
		g = g + 4
		goto f
	}
	c = (g + 0) >> 2
	h = 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	if u != 0 {
		h = h + 4
		goto g
	}
	if 4096 < uint32(f) {
		goto a
	}
	if uint32(f) <= uint32(c) {
		goto a
	}
	if uint32(f-c) <= uint32((h+0)>>2) {
		goto a
	}
	if c == 0 {
		p = b
		goto h
	}
	if l0 == b {
		goto i
	}
	i = 0
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	*(*int32)(unsafe.Add(a, uint32(b+i))) = l
	if l != 0 {
		i = i + 4
		goto j
	}
i:
	n = 1
	if c == n {
		k = n
		goto c
	}
	o = c << 2
	v = *(*int32)(unsafe.Add(a, uint32(l0+o+-4)))
	if v != 47 {
		goto k
	}
	k = c
c:
	p = b + k<<2
h:
	j = 0
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	*(*int32)(unsafe.Add(a, uint32(p+j))) = q
	if q != 0 {
		j = j + 4
		goto l
	}
	return b
b:
	return 0
a:
	Fn2578(m, b)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+o))) = 47
	k = c + 1
	goto c
}
func Fn5916(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, b, d, f, g, h, i, j, k, l, o, c int32
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if b == e {
		c = e
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b+76))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+72))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(b+64))) = f
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		c = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return c
b:
	i = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = i
	if i != 0 {
		goto c
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = j
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		c = j
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
c:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b+80))) = uint8(o)
	c = b
	goto a
}
func Fn5922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, b, t, u, l, W, n, v, X, Y, Z, aa, e, ab, h, w int32
	var x, c, d, ac, ad, y, ae, af, ag, ah, ai, aj, z, A, o, B int32
	var C, D, p, q, ak, al, E, F, f, r, am, an, G, ao, ap, aq int32
	var H, ar, as, at, au, I, g, s, av, J, K, i, L, N, j, O int32
	var P, Q, R, S, aw, ax, T, ay, U, k int32
	_ = at
	V = m.G0
	b = V - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	t = 1
	u = 16
	l = b + u
	W = m.G0
	n = W - u
	m.G0 = n
	v = 4
	X = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&v != 0 {
		goto e
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aa, 16900653)
	a = m.M
	f = Z
a:
	m.G0 = n + 16
	if f != 0 {
		goto f
	}
	k = 0
b:
	m.G0 = b + 32
	return k
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	am = *(*int32)(unsafe.Add(a, uint32(r+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&16 == 0 {
		H = r
		goto g
	}
	G = 16942048
	ao = Fn9540(m, G)
	a = m.M
	ap = Fn3446(m, r, G, ao)
	a = m.M
	if ap != 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = aq
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[35]))
	at = Fn4454(m, as, 16961351, b)
	a = m.M
	k = ar
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ab = Fn4626(m, 16941663, e, t, t)
	a = m.M
	if ab == 0 {
		f = 0
		goto a
	}
	h = 1
	if e < h {
		f = h
		goto a
	}
	w = e & 3
	if uint32(e) < 4 {
		B = 0
		C = l
		goto i
	}
	x = 0
	c = l1 + 28
	d = l
j:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	y = 4
	ae = *(*int32)(unsafe.Add(a, uint32(d+y)))
	af = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	z = 16
	A = d + z
	o = x + y
	if e&2147483644 != o {
		x = o
		c = c + z
		d = A
		goto j
	}
	if w == 0 {
		f = h
		goto a
	}
	B = o
	C = A
i:
	D = w
	p = B<<2 + l1 + 16
	q = C
k:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	E = 4
	F = D + -1
	if F != 0 {
		D = F
		p = p + E
		q = q + E
		goto k
	}
	f = h
	goto a
h:
	au = 0
	I = *(*int32)(unsafe.Add(a, _consts[187]))
	g = Fn3310(m, 16983805)
	a = m.M
	if g != 0 {
		goto l
	}
	Q = -1
m:
	if Q < 0 {
		k = au
		goto b
	}
	R = 16983987
	S = Fn9540(m, R)
	a = m.M
	if -1 < S {
		goto n
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ax, 16876201)
	a = m.M
	U = aw
o:
	k = U
	goto b
l:
	s = 0
	av = *(*int32)(unsafe.Add(a, _consts[15]))
	if I != 0 {
		goto p
	}
	J = av
q:
	K = 0
	i = Fn3700(m, g, J, 1, K, K)
	a = m.M
	if i != 0 {
		goto r
	}
	j = -1
c:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	Q = j
	goto m
r:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		j = s
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		j = s
		goto c
	}
	Fn2323(m, i)
	a = m.M
	j = s
	goto c
p:
	J = I
	goto q
n:
	T = 0
	ay = Fn3308(m, R, S, 1, T, T)
	a = m.M
	U = ay
	goto o
}
func Fn5960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, p, H, I, q, h, t, r, u, v, J, w, e, s, j, K int32
	var b, L, x, i, N, O, y, z, P, A, B, Q, R, S, c, C int32
	var D, T, f, U, k, V, W, X, Y, d, Z, E, aa, l, ab, ac int32
	var g, ad, F, ae, n, af, o int32
	_, _, _, _ = P, Q, R, S
	G = m.G0
	p = G - 16
	m.G0 = p
	if l3 == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	q = H + l2
d:
	h = 0
	t = 1
	r = Fn4625(m, l1, l2, h, l3, 19855712, t, t, h, h, p+8)
	a = m.M
	if r == h {
		o = h
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if q == 1 {
		e = u
		s = 0
		goto e
	}
	v = 0
	J = *(*int32)(unsafe.Add(a, uint32(r+4)))
	w = Fn2345(m, J)
	a = m.M
	if w < v {
		o = v
		goto b
	}
	e = u
	s = w
e:
	j = 16882304
	K = m.G0
	b = K - 64
	m.G0 = b
	if e != 0 {
		goto h
	}
	L = Fn5303(m)
	a = m.M
	i = L
i:
	N = Fn5287(m, i)
	a = m.M
	if N == 0 {
		goto j
	}
	if s == 0 {
		c = i
		goto a
	}
	O = Fn5288(m, i)
	a = m.M
	if O == 5 {
		c = i
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[188]))
	if e != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	P = Fn4454(m, z, 16841643, b)
	a = m.M
	c = y
a:
	m.G0 = b + 64
	if c != 0 {
		goto l
	}
	o = 0
b:
	m.G0 = p + 16
	return o
g:
	if l1 == 0 {
		q = l2
		goto d
	}
	if l2 != 1 {
		q = l2
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = I
	s = 0
	goto e
l:
	C = c + 3656
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D + -1
	if D != 1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+3660)))
	if T == 0 {
		goto c
	}
	f = Fn5298(m, c, 2)
	a = m.M
	if f == 0 {
		goto f
	}
	U = Fn5698(m)
	a = m.M
	k = f + 16
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V | 2
	*(*int32)(unsafe.Add(a, uint32(f+108))) = U
	W = *(*int32)(unsafe.Add(a, _consts[189]))
	if W != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = f
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = X | 8
f:
	Y = 0
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d == Y {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if Z == 0 {
		goto n
	}
	Fn4341(m, d)
	a = m.M
n:
	E = d + 16
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aa & -17
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = l
	*(*int32)(unsafe.Add(a, _consts[20])) = l
	*(*int32)(unsafe.Add(a, _consts[4])) = l
	ab = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn4654(m, ab, d, l)
	a = m.M
m:
	if f == 0 {
		goto o
	}
	Fn5299(m, f)
	a = m.M
o:
	Fn5243(m, f)
	a = m.M
	ac = 0
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g == ac {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g+120)))
	if ad == 0 {
		goto q
	}
	Fn4341(m, g)
	a = m.M
q:
	F = g + 16
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae & -17
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g+32))) = n
	*(*int32)(unsafe.Add(a, _consts[20])) = n
	*(*int32)(unsafe.Add(a, _consts[4])) = n
	af = *(*int32)(unsafe.Add(a, uint32(g+8)))
	Fn4654(m, af, g, n)
	a = m.M
p:
	if d == 0 {
		goto c
	}
	Fn5299(m, d)
	a = m.M
c:
	o = 19619644
	goto b
h:
	x = Fn5305(m, e)
	a = m.M
	if x != 0 {
		i = x
		goto i
	}
	c = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	S = Fn4454(m, z, 16960397, b+16)
	a = m.M
	c = y
	goto a
j:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[188]))
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
		Q = Fn4454(m, B, 17003731, b+32)
		a = m.M
		c = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	R = Fn4454(m, B, 17003773, b+48)
	a = m.M
	c = A
	goto a
}
func Fn5989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, c, f, s, t, u, g, C, D, b, v, h, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, i, w, S, T, x, j, y int32
	var U, e, V, W, X, o, Y, Z, aa, p, ab, z, q, ac, d, k int32
	var ad, ae, af, l, n int32
	var ag, ah, r, A, ai, aj, ak int64
	_, _, _, _, _ = J, L, R, T, Y
	B = m.G0
	c = B - 32
	m.G0 = c
	if l1 == 0 {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		u = l1
		goto h
	}
d:
	f = 0
	s = 1
	t = Fn4625(m, l1, l2, f, l3, 19856816, s, s, f, f, c+12)
	a = m.M
	if t == f {
		n = f
		goto a
	}
	u = t
h:
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	C = 0
	ag = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	D = m.G0
	b = D - 64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if v != 0 {
		goto i
	}
	h = 16972970
j:
	E = Fn575(m, g)
	a = m.M
	if E == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	r = Fn1816(m, g, b+60)
	a = m.M
	if r != -1 {
		goto l
	}
	F = Fn4469(m)
	a = m.M
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9223372036854775807
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	J = Fn4454(m, I, 16959614, b+16)
	a = m.M
	i = H
b:
	m.G0 = b + 64
	if i == 0 {
		n = C
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	w = 0
	S = *(*int32)(unsafe.Add(a, _consts[192]))
	T = Fn5715(m, S, 1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[193]))
	if x == w {
		goto m
	}
	j = x
n:
	ai = *(*int64)(unsafe.Add(a, uint32(j+8)))
	if ai == A {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if y != 0 {
		j = y
		goto n
	}
m:
	U = *(*int32)(unsafe.Add(a, _consts[192]))
	Fn5714(m, U)
	a = m.M
	p = -14
g:
	ab = Fn5977(m, p, l0, A)
	a = m.M
	if ab != 0 {
		n = w
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_rotl(ak, int64(32))
	z = 16873681
	q = 0
	ac = m.G0
	d = ac - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	k = Fn5126(m, z, q)
	a = m.M
	if k < q {
		l = q
		goto c
	}
	if k != 0 {
		goto p
	}
	l = 19619644
c:
	m.G0 = d + 16
	n = l
a:
	m.G0 = c + 32
	return n
i:
	h = v
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(g+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Fn4454(m, Q, 16831319, b)
	a = m.M
	i = P
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = r
	i = 1
	goto b
e:
	i = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = Fn4454(m, K, 16959330, b+48)
	a = m.M
	goto e
l:
	if -1 < r {
		goto q
	}
	goto f
o:
	e = *(*int32)(unsafe.Add(a, uint32(j+20)))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[192]))
	Fn5714(m, X)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(e+28)))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = aj
	o = *(*int32)(unsafe.Add(a, _consts[192]))
	if o != W {
		Y = Fn5715(m, o, 1)
		a = m.M
		Z = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = Z + -1
		Fn5714(m, o)
		a = m.M
		p = 0
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + -1
	p = 0
	goto g
p:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	if k == 1 {
		ae = Fn5127(m, d+8, d+4)
		a = m.M
		l = ae
		goto c
	}
	af = Fn5128(m, d+8, d+4, 0, k)
	a = m.M
	l = af
	goto c
}
func Fn6009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, f, b, d, k, e, l, n, o, p, g, q, r, h, s int32
	var c int32
	i = 0
	j = m.G0
	f = 16
	b = j - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 14
	d = -1
	k = m.G0
	e = k - f
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	l = Fn4600(m, l2, i, i, 16846483, e+12, 1)
	a = m.M
	m.G0 = e + f
	if l == 0 {
		c = d
		goto a
	}
	if l1 < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < o {
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4467(m, p, 16906078)
	a = m.M
	c = d
a:
	m.G0 = b + 16
	return c
b:
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+14)))
	if !(-129 < g) {
		q = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, q, 16866654)
		a = m.M
		c = d
		goto a
	}
	if !(g < 128) {
		r = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, r, 16866414)
		a = m.M
		c = d
		goto a
	}
	h = 0
	if l1 < h {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*uint8)(unsafe.Add(a, uint32(s+l1))) = uint8(g)
	c = h
	goto a
}
func Fn6059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, u, v, w, x, d, g, h, i, j, k, b, y, z, A, B int32
	var C, D, E, l, F, n, o, p, G, q, e, r, H, s, I, c int32
	var t, J, K, L int32
	_ = I
	if l1 < 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < f {
		goto f
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4467(m, u, 16906078)
	a = m.M
	return -1
f:
	if l2 != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if v < 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn4467(m, w, 16809213)
	a = m.M
	return -1
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	return L
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = *(*int32)(unsafe.Add(a, uint32(x+4)))
	g = l1 + 1
	h = d * (f - g)
	if h == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	base.MemoryCopy(m, i+d*l1, i+d*g, h)
i:
	j = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = k + j
	y = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if y < 1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn4467(m, A, 16809213)
	a = m.M
	c = -1
a:
	if c == -1 {
		goto j
	}
	t = 0
k:
	return t
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if B < b {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k+15 <= C {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
		c = 0
		goto a
	}
c:
	if b == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2582(m, E)
		a = m.M
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = l
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		c = l
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(F+n)))
	p = 7
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p < G {
		goto l
	}
	q = 3
m:
	e = b>>(uint(n)%32) + b + q
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(o)*base.I64_extend_i32_u(e))>>32)) != 0 {
		goto d
	}
	r = e * o
	if r < 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = Fn2581(m, H, r)
	a = m.M
	if s != 0 {
		goto n
	}
d:
	I = Fn4493(m)
	a = m.M
	c = -1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = s
	c = 0
	goto a
l:
	q = p
	goto m
j:
	t = j
	goto k
}
func Fn6070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, x, c, d, y, V, e, W, j, X, z, A, k, B, C, Y int32
	var l, Z, D, aa, ab, ac, ad, n, o, E, b, p, q, F, G, H int32
	var r, I, ae, J, s, t, af, u, K, ag, ah, L, N, ai, aj, O int32
	var v, f, P, ak, al, am, Q, an, w, ao, ap, R, S, aq, ar, as int32
	var at, g, h, T, au, av, aw, ax, ay, i int32
	_, _, _ = ad, am, ay
	U = m.G0
	x = 16
	c = U - x
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = 19857096
	V = m.G0
	e = V - x
	m.G0 = e
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if W&2 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+448)))
	if j == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if X == y {
		n = j
		goto f
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(d+172)))
	A = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if A < 2 {
		goto e
	}
	k = z + 20
	B = A + -1
k:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(C+85))))
	if Y&2 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(C+448)))
	if l == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if Z == y {
		n = l
		goto f
	}
g:
	D = B + -1
	if D != 0 {
		k = k + 4
		B = D
		goto k
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = Fn4454(m, ac, 16899538, e)
	a = m.M
	n = ab
f:
	m.G0 = e + 16
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = *(*int32)(unsafe.Add(a, uint32(n+12)))
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	if o == b {
		u = b
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto m
	}
	q = o
n:
	if q != b {
		goto o
	}
	t = 1
h:
	if t == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	u = af
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if K == u {
		goto i
	}
	ag = Fn2866(m, K, u)
	a = m.M
	if ag != 0 {
		goto i
	}
	ah = Fn6056(m, l0, l1)
	a = m.M
	h = ah
a:
	if h != -1 {
		goto q
	}
	i = 0
b:
	m.G0 = c + 16
	return i
p:
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = Fn4454(m, ax, 17021713, c)
	a = m.M
	i = aw
	goto b
c:
	t = s
	goto h
m:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if H < 1 {
		s = G
		goto c
	}
	r = p + 16
	I = H
r:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if ae == b {
		goto s
	}
	J = I + -1
	if J == 0 {
		s = G
		goto c
	}
	r = r + 4
	I = J
	goto r
t:
	s = base.B2i32(b == 19638760)
	goto c
o:
	F = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if F != 0 {
		q = F
		goto n
	}
	goto t
s:
	t = 1
	goto h
q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < T {
		i = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T + 1
	i = l0
	goto b
i:
	L = 20
	N = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	if N != ai {
		aj = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, aj, 16921486)
		a = m.M
		h = -1
		goto a
	}
	O = 8
	v = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	if f^2147483647 < v {
		goto u
	}
	P = f + v
	ak = *(*int32)(unsafe.Add(a, uint32(N+4)))
	al = base.I32_div_s(int32(2147483647), ak)
	if P <= al {
		goto v
	}
u:
	am = Fn4493(m)
	a = m.M
	h = -1
	goto a
v:
	Q = -1
	an = Fn6058(m, l0, P)
	a = m.M
	if an == Q {
		g = Q
		goto d
	}
	w = 0
	if f < 1 {
		g = w
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	R = ap * f
	if R == 0 {
		g = w
		goto d
	}
	S = 12
	aq = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	at = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	base.MemoryCopy(m, aq+as*v, at, R)
	g = w
d:
	h = g
	goto a
}
func Fn6202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, s, H, as, e, o, t, u, v, I, w, J, K, at, L, N int32
	var O, P, p, Q, R, x, y, S, i, T, U, V, W, X, q, Y int32
	var Z, z, A, aa, B, ab, ac, au, ad, ae, af, ag, r, ah, ai, av int32
	var C, j, k, aw, ax, aj, ay, az, f, D, aA, aB, E, ak, aC, l int32
	var aD, aE, al, aF, aG, g, F, aH, aI, G, am, b, an, aJ, aK, n int32
	var aL, ao, ap, h, aq, ar, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	s = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if s&32 == 0 {
		goto n
	}
	if s&64 != 0 {
		goto o
	}
	H = 28
p:
	e = l1 + H
q:
	o = -1
	t = int32(uint32(s)>>2) & 7
	if 1 <= c {
		goto r
	}
	j = 2
d:
	if j < 0 {
		d = o
		goto a
	}
	if j != c+2 {
		goto s
	}
	k = 34
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(aw) < uint32(k) {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < ax-aj {
		f = aj
		goto e
	}
t:
	ay = Fn3247(m, l0, 1, k)
	a = m.M
	if 0 <= ay {
		goto u
	}
	ak = -1
v:
	if ak < 0 {
		d = o
		goto a
	}
	aC = Fn3257(m, l0, e, c)
	a = m.M
	if aC < 0 {
		d = o
		goto a
	}
	l = 34
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(aD) < uint32(l) {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < aE-al {
		g = al
		goto f
	}
w:
	aF = Fn3247(m, l0, 1, l)
	a = m.M
	if 0 <= aF {
		goto x
	}
	am = -1
y:
	return am
n:
	as = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	e = as
	goto q
o:
	H = 20
	goto p
a:
	return d
r:
	switch t + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	x = e
	y = 2
	S = c
B:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if 94 < uint32(i+-32) {
		goto C
	}
	T = 2
	if i == 34 {
		goto D
	}
	U = 1
E:
	if i == 92 {
		goto F
	}
	V = U
G:
	q = V
g:
	if q^2147483647 < y {
		goto b
	}
	Y = q + y
	Z = S + -1
	if Z != 0 {
		x = x + 4
		y = Y
		S = Z
		goto B
	}
	C = Y
h:
	j = C
	goto d
b:
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, av, 16895087)
	a = m.M
	j = -1
	goto d
A:
	z = e
	A = t
	aa = c
H:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if uint32((B+-32)&65535) < 95 {
		goto I
	}
	ab = 6
	ac = (B + -8) & 65535
	if uint32(ab) <= uint32(ac) {
		r = ab
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[194]))))
	r = au
i:
	if r^2147483647 < A {
		goto b
	}
	ah = r + A
	ai = aa + -1
	if ai != 0 {
		z = z + 2
		A = ah
		aa = ai
		goto H
	}
	C = ah
	goto h
z:
	u = e
	v = 2
	I = c
J:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((w+-32)&255) < 95 {
		goto K
	}
	J = 6
	K = (w + -8) & 255
	if uint32(J) <= uint32(K) {
		p = J
		goto j
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[194]))))
	p = at
j:
	if p^2147483647 < v {
		goto b
	}
	Q = p + v
	R = I + -1
	if R != 0 {
		u = u + 1
		v = Q
		I = R
		goto J
	}
	C = Q
	goto h
K:
	L = 2
	N = w & 255
	if N == 34 {
		goto L
	}
	O = 1
M:
	if N == 92 {
		goto N
	}
	P = O
O:
	p = P
	goto j
L:
	O = L
	goto M
N:
	P = L
	goto O
C:
	W = i + -8
	if 5 < uint32(W) {
		goto P
	}
	if int32(base.Ui32(int32(55))>>(uint(W&255)%32))&1 != 0 {
		q = 2
		goto g
	}
P:
	if 65535 < uint32(i) {
		goto Q
	}
	X = 6
R:
	q = X
	goto g
D:
	U = T
	goto E
F:
	V = T
	goto G
Q:
	X = 12
	goto R
I:
	ad = 2
	ae = B & 65535
	if ae == 34 {
		goto S
	}
	af = 1
T:
	if ae == 92 {
		goto U
	}
	ag = af
V:
	r = ag
	goto i
S:
	af = ad
	goto T
U:
	ag = ad
	goto V
s:
	b = Fn6177(m, e, t, c, j)
	a = m.M
	if b == 0 {
		d = o
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if an != 19646544 {
		goto W
	}
	aJ = Fn3254(m, l0, b)
	a = m.M
	h = aJ
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		d = h
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		d = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = h
	goto a
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch aA + -1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+f<<2))) = k
	E = f
k:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = E + 1
	ak = 0
	goto v
u:
	az = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = az
	goto e
Y:
	*(*uint16)(unsafe.Add(a, uint32(D+f<<1))) = uint16(k)
	E = f
	goto k
X:
	*(*uint8)(unsafe.Add(a, uint32(D+f))) = uint8(k)
	aB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	E = aB
	goto k
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch aH + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(F+g<<2))) = l
	G = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = G + 1
	am = 0
	goto y
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = aG
	goto f
aa:
	*(*uint16)(unsafe.Add(a, uint32(F+g<<1))) = uint16(l)
	G = g
	goto l
Z:
	*(*uint8)(unsafe.Add(a, uint32(F+g))) = uint8(l)
	aI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	G = aI
	goto l
W:
	if an == 19610276 {
		aK = Fn1829(m, l0, b, 10, 0)
		a = m.M
		h = aK
		goto c
	}
	n = Fn2333(m, b)
	a = m.M
	if n == 0 {
		h = -1
		goto c
	}
	aL = Fn3254(m, l0, n)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto m
	}
	Fn2323(m, n)
	a = m.M
m:
	h = aL
	goto c
}
func Fn6209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, r, f, g, s, t, u, h, v, K, w, i, j, x, L, N int32
	var O, b, y, P, z, c, A, B, k, C, l, n, D, E, F, o int32
	var G, Q, H, p, q, I, J, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19618264 {
		goto g
	}
	r = 19618264
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto h
	}
	g = e
i:
	if g != r {
		goto j
	}
	j = 1
e:
	if j == 0 {
		goto k
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < x {
		d = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	return l0
b:
	return d
k:
	if l1 == l2 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if L != 19579712 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, _consts[195]))
	b = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, N)
	a = m.M
	if b != 0 {
		goto l
	}
	y = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	z = P + 88
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if c == y {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	d = 0
	goto b
c:
	j = i
	goto e
h:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if u < 1 {
		i = t
		goto c
	}
	h = f + 16
	v = u
m:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == r {
		goto n
	}
	w = v + -1
	if w == 0 {
		i = t
		goto c
	}
	h = h + 4
	v = w
	goto m
o:
	i = 0
	goto c
j:
	s = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if s != 0 {
		g = s
		goto i
	}
	goto o
n:
	j = 1
	goto e
l:
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if k == 19618264 {
		d = b
		goto b
	}
	C = 19618264
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto p
	}
	n = k
q:
	if n != C {
		goto r
	}
	q = 1
f:
	if q != 0 {
		d = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
d:
	q = p
	goto f
p:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if F < 1 {
		p = E
		goto d
	}
	o = l + 16
	G = F
s:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if Q == C {
		goto t
	}
	H = G + -1
	if H == 0 {
		p = E
		goto d
	}
	o = o + 4
	G = H
	goto s
u:
	p = 0
	goto d
r:
	D = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if D != 0 {
		n = D
		goto q
	}
	goto u
t:
	q = 1
	goto f
}
func Fn6231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, j, c, d, t, k, u, v, w, l, x, h, y, b, e, z int32
	var A, n, B, o, i, C, D, f, p, q, g int32
	var E, F, G int64
	var r float64
	s = m.G0
	j = 32
	c = s - j
	m.G0 = c
	d = 16
	t = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	k = 8
	u = *(*int32)(unsafe.Add(a, uint32(t+k)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v+12)))
	E = *(*int64)(unsafe.Add(a, uint32(l0+j)))
	F = *(*int64)(unsafe.Add(a, uint32(l0+d)))
	l = 24
	r = *(*float64)(unsafe.Add(a, uint32(l1+k)))
	G = *(*int64)(unsafe.Add(a, uint32(l0+l)))
	*(*float64)(unsafe.Add(a, uint32(c+l))) = base.F64_mul(r, base.F64_convert_i64_s(G))
	*(*float64)(unsafe.Add(a, uint32(c+d))) = base.F64_mul(r, base.F64_convert_i64_s(F))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = m.G0
	h = x - d
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	b = Fn910(m, y, u, 17019352, c)
	a = m.M
	m.G0 = h + d
	if b != 0 {
		goto d
	}
	g = -1
a:
	m.G0 = c + 32
	return g
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	A = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if A&33554432 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
e:
	B = *(*int32)(unsafe.Add(a, uint32(e+16)))
	o = e + 8
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	if B <= i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = i + 1
	C = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(C+i<<2))) = b
	f = 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		g = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		g = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	g = f
	goto a
b:
	Fn4503(m, 16937432, 569)
	a = m.M
	f = -1
	goto c
f:
	D = Fn1700(m, e, b)
	a = m.M
	f = D
	goto c
}
func Fn6317(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, i, d, t, j, k, u, v, w, l, x, y, e, n int32
	var f, z, g, o, p, q, A, B, r, s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		i = -4
		d = l0 + i
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		j = t & i
		*(*int32)(unsafe.Add(a, uint32(j))) = c
		k = c + 4
		u = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = u&3 | j
		v = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = v
		w = *(*int32)(unsafe.Add(a, _consts[20]))
		l = w + 3824
		x = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = x + -1
		y = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = y & 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e+-1 < 0 {
	} else {
		n = e
		f = e<<2 + -4
		for {
			z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
			g = *(*int32)(unsafe.Add(a, uint32(z+f)))
			o = *(*int32)(unsafe.Add(a, uint32(g)))
			if 1073741823 < o {
			} else {
				p = o + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = p
				if p != 0 {
				} else {
					Fn2323(m, g)
					a = m.M
				}
			}
			q = n + -1
			if 0 < q {
				n = q
				f = f + -4
				continue
			}
			break
			break
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn2582(m, A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn6351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aH, S, aI, aJ, B, aK, aL, C, b, aM, p, aN, q, aO, T, r int32
	var aP, D, f, U, V, W, X, E, Y, Z, aa, F, ab, ac, aQ, j int32
	var ad, G, c, aR, s, aS, t, aT, ae, u, aU, H, g, af, ag, ah int32
	var ai, I, aj, ak, al, J, am, an, aV, k, ao, K, d, aW, v, aX int32
	var w, aY, ap, x, aZ, L, h, aq, ar, as, at, N, au, av, aw, O int32
	var ax, ay, a0, l, az, e, P, a1, aA, a2, aB, a3, y, z, a4, a5 int32
	var n, a6, aC, A, aD, i, a7, aE, Q, R, aF, o, aG int32
	_, _ = a6, a7
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aI == 0 {
		B = S
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	B = aJ<<2 + S
h:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	if aK == 0 {
		C = B
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	C = aL<<2 + B
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if b == 0 {
		G = C
		goto j
	}
	if b&3 == 0 {
		f = b
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aM != 0 {
		goto k
	}
	ad = b - b
l:
	G = C + ad + 1
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	if c == 0 {
		K = G
		goto m
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aR != 0 {
		goto n
	}
	ao = c - c
o:
	K = G + ao + 1
m:
	d = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	if d == 0 {
		e = K
		goto p
	}
	if d&3 == 0 {
		h = d
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aW != 0 {
		goto q
	}
	az = d - d
r:
	e = K + az + 1
p:
	if e != -1 {
		goto s
	}
	P = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	aA = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if aA == P {
		aB = P
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = a2
t:
	if aB != 0 {
		aG = P
		goto u
	}
s:
	if 1024 < uint32(e) {
		goto v
	}
	o = e<<4 + 19674560
g:
	aG = o
u:
	return aG
d:
	ad = j - b
	goto l
a:
	U = f + -5
	V = f + -4
w:
	W = 4
	X = U + W
	E = V + W
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	Z = -2139062144
	if (16843008-Y|Y)&Z == Z {
		U = X
		V = E
		goto w
	}
	aa = X
	F = E
x:
	ab = 1
	ac = aa + ab
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aQ != 0 {
		aa = ac
		F = F + ab
		goto x
	}
	j = ac
	goto d
k:
	p = b + 1
	if p&3 == 0 {
		f = p
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aN == 0 {
		j = p
		goto d
	}
	q = b + 2
	if q&3 == 0 {
		f = q
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aO == 0 {
		j = q
		goto d
	}
	T = 3
	r = b + T
	if r&T == 0 {
		f = r
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP == 0 {
		j = r
		goto d
	}
	D = b + 4
	if D&3 != 0 {
		j = D
		goto d
	}
	f = D
	goto a
e:
	ao = k - c
	goto o
b:
	af = g + -5
	ag = g + -4
y:
	ah = 4
	ai = af + ah
	I = ag + ah
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = I
		goto y
	}
	al = ai
	J = I
z:
	am = 1
	an = al + am
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aV != 0 {
		al = an
		J = J + am
		goto z
	}
	k = an
	goto e
n:
	s = c + 1
	if s&3 == 0 {
		g = s
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aS == 0 {
		k = s
		goto e
	}
	t = c + 2
	if t&3 == 0 {
		g = t
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aT == 0 {
		k = t
		goto e
	}
	ae = 3
	u = c + ae
	if u&ae == 0 {
		g = u
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aU == 0 {
		k = u
		goto e
	}
	H = c + 4
	if H&3 != 0 {
		k = H
		goto e
	}
	g = H
	goto b
f:
	az = l - d
	goto r
c:
	aq = h + -5
	ar = h + -4
A:
	as = 4
	at = aq + as
	N = ar + as
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	av = -2139062144
	if (16843008-au|au)&av == av {
		aq = at
		ar = N
		goto A
	}
	aw = at
	O = N
B:
	ax = 1
	ay = aw + ax
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if a0 != 0 {
		aw = ay
		O = O + ax
		goto B
	}
	l = ay
	goto f
q:
	v = d + 1
	if v&3 == 0 {
		h = v
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aX == 0 {
		l = v
		goto f
	}
	w = d + 2
	if w&3 == 0 {
		h = w
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aY == 0 {
		l = w
		goto f
	}
	ap = 3
	x = d + ap
	if x&ap == 0 {
		h = x
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aZ == 0 {
		l = x
		goto f
	}
	L = d + 4
	if L&3 != 0 {
		l = L
		goto f
	}
	h = L
	goto c
v:
	if 1073741823 < uint32(e) {
		goto C
	}
	a3 = 0
	y = *(*int32)(unsafe.Add(a, _consts[20]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	if z == a3 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[40]))) = a5 + -1
	Fn2386(m, z)
	a = m.M
	A = z
E:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = e
	aD = 8
	*(*int32)(unsafe.Add(a, uint32(A+aD))) = aD
	o = A
	goto g
C:
	i = Fn2589(m, 20)
	a = m.M
	if i != 0 {
		goto F
	}
	a7 = Fn4493(m)
	a = m.M
	o = 0
	goto g
D:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		a6 = Fn4493(m)
		a = m.M
		o = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19610276
	aC = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < aC {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = aC + 1
G:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	A = n
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	aE = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < aE {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = aE + 1
H:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 16
	Q = e
	R = i + 12
I:
	*(*int32)(unsafe.Add(a, uint32(R))) = Q & 1073741823
	aF = int32(uint32(Q) >> 30)
	if aF != 0 {
		Q = aF
		R = R + 4
		goto I
	}
	o = i
	goto g
}
func Fn6364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var q, c, r, d, a, k, e, f, l, n, o, g, p, s, h, i int32
	var t, j int32
	q = m.G0
	c = q - 16
	m.G0 = c
	if l4 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l4+8)))
	d = r + l3
a:
	a = 0
	k = Fn4625(m, l2, l3, a, l4, 19864160, a, 2, a, a, c+8)
	b = m.M
	if k == a {
		j = a
		goto b
	}
	e = k
	f = d
e:
	l = 19619644
	if f != 0 {
		goto f
	}
	h = l
	i = 1
c:
	t = Fn6365(m, l0, l1, i, h)
	b = m.M
	j = t
b:
	m.G0 = c + 16
	return j
d:
	if l2 == 0 {
		d = l3
		goto a
	}
	if 3 <= uint32(l3) {
		d = l3
		goto a
	}
	e = l2
	f = l3
	goto e
f:
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	if n != 0 {
		goto g
	}
	p = 1
h:
	s = *(*int32)(unsafe.Add(b, uint32(e+4)))
	h = s
	i = p
	goto c
g:
	o = 0
	g = Fn2345(m, n)
	b = m.M
	if g < o {
		j = o
		goto b
	}
	if f == 1 {
		h = l
		i = g
		goto c
	}
	p = g
	goto h
}
func Fn6377(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, b, f, x, y, z, A, k, l, c, n, o, p, B, C int32
	var D, g, q, i, d, r, s, t, E, u, v, F, w, e int32
	h = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = Fn2882(m, h, 19864468, h, l0, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	f = -1
	if b == 0 {
		e = f
		goto a
	}
	x = Fn2836(m, b)
	a = m.M
	if x != 0 {
		goto c
	}
	y = Fn2928(m, b)
	a = m.M
	if 0 <= y {
		goto c
	}
	k = -1
f:
	if k < 0 {
		e = f
		goto a
	}
	l = 0
	c = Fn1784(m, l)
	a = m.M
	if c == l {
		e = f
		goto a
	}
	if c != 0 {
		goto g
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if p == n {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if B != 0 {
		i = n
		goto b
	}
h:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4466(m, o, D, 16896653)
	a = m.M
	d = C
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	if d == 0 {
		e = f
		goto a
	}
	t = j + 4
	E = Fn2348(m, d, 16941577)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if F != 0 {
		goto j
	}
	w = -1
k:
	e = w
a:
	return e
c:
	z = Fn2857(m, b)
	a = m.M
	A = Fn5134(m, l0, z, b)
	a = m.M
	k = A
	goto f
b:
	d = i
	goto i
g:
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	i = g
	goto b
j:
	w = 0
	goto k
}
func Fn6506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, c, d, e, i, j, f, k, l, n, g, o, p, q, r, s int32
	var t, u, v, w, h int32
	_, _, _, _ = n, q, t, w
	b = l0
	c = l1
	d = l2
	e = l3
	i = l4
	j = l5
	f = -13
	if uint32(f) < uint32(b+f) {
		g = -6
		if uint32(g) < uint32(c+g) {
			if uint32(d) < 7 {
				if 4294966960 < uint32(e+-168) {
					*(*uint8)(unsafe.Add(a, uint32(l6)+11)) = uint8(j)
					*(*uint8)(unsafe.Add(a, uint32(l6)+10)) = uint8(i)
					*(*uint16)(unsafe.Add(a, uint32(l6)+8)) = uint16(e)
					h = 0
					*(*uint8)(unsafe.Add(a, uint32(l6)+7)) = uint8(h)
					*(*uint8)(unsafe.Add(a, uint32(l6)+6)) = uint8(d)
					*(*uint8)(unsafe.Add(a, uint32(l6)+5)) = uint8(c)
					*(*uint8)(unsafe.Add(a, uint32(l6)+4)) = uint8(b)
					*(*int32)(unsafe.Add(a, uint32(l6))) = 2577
					return h
				}
				u = 0
				v = *(*int32)(unsafe.Add(a, _consts[1]))
				w = Fn4454(m, v, 16943910, u)
				a = m.M
				return -1
			}
			r = 0
			s = *(*int32)(unsafe.Add(a, _consts[1]))
			t = Fn4454(m, s, 16943963, r)
			a = m.M
			return -1
		}
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4454(m, p, 16944126, o)
		a = m.M
		return -1
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn4454(m, l, 16944170, k)
	a = m.M
	return -1
}
func Fn6552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, f, k, z, p, A, q, B, r, C, g, l, D, E, h, F int32
	var s, d, t, i, n, G, H, I, j int32
	var b, c, u, v, w, J, o, e float64
	var x int64
	_ = I
	y = m.G0
	f = y - 16
	m.G0 = f
	b = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto d
	}
	k = 0
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if p == k {
		q = k
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = A
e:
	if q != 0 {
		j = k
		goto a
	}
d:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = B
	c = base.F64_abs(b)
	x = base.I64_reinterpret_f64(b)
	r = base.I32_wrap_i64(int64(uint64(x)>>52)) & 2047
	if 1021 < uint32(r) {
		goto f
	}
	if uint32(r) < 991 {
		o = c
		goto g
	}
	u = base.F64_add(c, c)
	w = base.F64_add(u, base.F64_div(base.F64_mul(c, u), base.F64_sub(float64(1), c)))
h:
	J = Fn9442(m, w)
	a = m.M
	o = base.F64_mul(J, float64(0.5))
g:
	if x < 0 {
		goto i
	}
	e = o
j:
	if base.F64_ne(b, b) != 0 {
		goto k
	}
	if base.F64_ne(e, e) != 0 {
		goto b
	}
k:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto l
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
l:
	C = 0
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	if l == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = E + -1
	d = l
c:
	Fn2386(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = e
	t = d
n:
	j = t
a:
	m.G0 = f + 16
	return j
f:
	v = base.F64_div(c, base.F64_sub(float64(1), c))
	w = base.F64_add(v, v)
	goto h
i:
	e = base.F64_neg(o)
	goto j
b:
	i = 0
	n = Fn5795(m, b, 114, i, 2, i)
	a = m.M
	if n == i {
		j = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn4454(m, H, 16833984, f)
	a = m.M
	Fn2582(m, n)
	a = m.M
	j = G
	goto a
m:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		F = Fn4493(m)
		a = m.M
		t = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19603868
	s = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < s {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = s + 1
	d = h
	goto c
}
func Fn6600(m *base.Module, l0 float64, l1 float64) float64 {
	var c, b, V, W, a, s, d, X, Y, e, t, Z, u float64
	var h, v, f, aa, ab, ac, ad, w, ae, af, ag, x, y, z, ah, ai int64
	var A, B, j, C, aj, D, ak, i, E, g, al, am, an, ao, F, ap int64
	var aq, ar, G, H, I, as, at, J, K, k, L, au, M, av int64
	var aw, N, ax, ay, az, aA, O, l, aB, aC, aD, P, n, aE, aF, Q int32
	var aG, aH, o, aI, R, aJ, aK, aL, aM, S, p, aN, aO, aP, T, q int32
	var aQ, aR, U, aS, aT, r int32
	c = base.F64_abs(l0)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l0)<<1) {
		goto d
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l1)<<1) {
		goto d
	}
	if base.F64_eq(l1, float64(0)) != 0 {
		u = math.Float64frombits(uint64(0x7ff8000000000000))
		goto c
	}
	b = base.F64_abs(l1)
	h = base.I64_reinterpret_f64(b)
	v = h << 1
	if v == 0 {
		goto e
	}
	if base.F64_ne(b, b) != 0 {
		goto e
	}
	f = base.I64_reinterpret_f64(c)
	aw = 2047
	N = base.I32_wrap_i64(int64(uint64(f)>>52)) & aw
	if N != aw {
		goto n
	}
e:
	V = base.F64_mul(c, b)
	a = base.F64_div(V, V)
a:
	s = base.F64_sub(b, a)
	if base.F64_lt(a, s) != 0 {
		t = a
		goto f
	}
	if base.F64_gt(a, s) == 0 {
		goto o
	}
	t = base.F64_neg(s)
f:
	return base.F64_mul(base.F64_copysign(float64(1), l0), t)
c:
	return u
d:
	if base.F64_eq(l0, l0) != 0 {
		goto p
	}
	return l0
n:
	aa = f << 1
	if uint64(v) < uint64(aa) {
		goto q
	}
	if aa == v {
		goto r
	}
	W = c
s:
	a = W
	goto a
q:
	ax = base.I32_wrap_i64(int64(uint64(h)>>52)) & 2047
	if N != 0 {
		goto t
	}
	ay = 0
	ab = f << 12
	if ab < 0 {
		O = ay
		goto u
	}
	ac = ab
	az = ay
v:
	aA = az + -1
	ad = ac << 1
	if -1 < ad {
		ac = ad
		az = aA
		goto v
	}
	O = aA
u:
	w = f << (uint(base.I64_extend_i32_u(1-O)) % 64)
	l = O
w:
	if ax != 0 {
		goto x
	}
	aB = 0
	ae = h << 12
	if ae < 0 {
		P = aB
		goto y
	}
	af = ae
	aC = aB
z:
	aD = aC + -1
	ag = af << 1
	if -1 < ag {
		af = ag
		aC = aD
		goto z
	}
	P = aD
y:
	x = h << (uint(base.I64_extend_i32_u(1-P)) % 64)
	n = P
A:
	if l <= n {
		A = w
		Q = l
		goto g
	}
	y = w
	aE = l
B:
	z = y - x
	if z < 0 {
		ah = y
		goto h
	}
	if z != 0 {
		ah = z
		goto h
	}
	a = base.F64_mul(c, float64(0))
	goto a
r:
	W = base.F64_mul(c, float64(0))
	goto s
t:
	w = f&4503599627370495 | 4503599627370496
	l = N
	goto w
x:
	x = h&4503599627370495 | 4503599627370496
	n = ax
	goto A
g:
	B = A - x
	if B < 0 {
		j = A
		goto i
	}
	if B != 0 {
		j = B
		goto i
	}
	a = base.F64_mul(c, float64(0))
	goto a
C:
	A = ai
	Q = n
	goto g
h:
	ai = ah << 1
	aF = aE + -1
	if n < aF {
		y = ai
		aE = aF
		goto B
	}
	goto C
i:
	if 4503599627370495 < uint64(j) {
		D = j
		o = Q
		goto D
	}
	C = j
	aG = Q
E:
	aH = aG + -1
	aj = C << 1
	if uint64(C) < 2251799813685248 {
		C = aj
		aG = aH
		goto E
	}
	D = aj
	o = aH
D:
	if o < 1 {
		goto F
	}
	ak = D + -4503599627370496 | base.I64_extend_i32_u(o)<<52
G:
	a = base.F64_reinterpret_i64(ak | f&int64(-9223372036854775807-1))
	goto a
F:
	ak = int64(uint64(D) >> (uint(base.I64_extend_i32_u(1-o)) % 64))
	goto G
o:
	d = base.F64_mul(base.F64_sub(c, a), float64(0.5))
	i = base.I64_reinterpret_f64(b)
	E = i << 1
	if E == 0 {
		goto j
	}
	if base.F64_ne(b, b) != 0 {
		goto j
	}
	g = base.I64_reinterpret_f64(d)
	aI = 2047
	R = base.I32_wrap_i64(int64(uint64(g)>>52)) & aI
	if R != aI {
		goto H
	}
j:
	X = base.F64_mul(d, b)
	e = base.F64_div(X, X)
b:
	t = base.F64_sub(a, base.F64_add(e, e))
	goto f
H:
	al = g << 1
	if uint64(E) < uint64(al) {
		goto I
	}
	if al == E {
		goto J
	}
	Y = d
K:
	e = Y
	goto b
I:
	aJ = base.I32_wrap_i64(int64(uint64(i)>>52)) & 2047
	if R != 0 {
		goto L
	}
	aK = 0
	am = g << 12
	if am < 0 {
		S = aK
		goto M
	}
	an = am
	aL = aK
N:
	aM = aL + -1
	ao = an << 1
	if -1 < ao {
		an = ao
		aL = aM
		goto N
	}
	S = aM
M:
	F = g << (uint(base.I64_extend_i32_u(1-S)) % 64)
	p = S
O:
	if aJ != 0 {
		goto P
	}
	aN = 0
	ap = i << 12
	if ap < 0 {
		T = aN
		goto Q
	}
	aq = ap
	aO = aN
R:
	aP = aO + -1
	ar = aq << 1
	if -1 < ar {
		aq = ar
		aO = aP
		goto R
	}
	T = aP
Q:
	G = i << (uint(base.I64_extend_i32_u(1-T)) % 64)
	q = T
S:
	if p <= q {
		J = F
		U = p
		goto k
	}
	H = F
	aQ = p
T:
	I = H - G
	if I < 0 {
		as = H
		goto l
	}
	if I != 0 {
		as = I
		goto l
	}
	e = base.F64_mul(d, float64(0))
	goto b
J:
	Y = base.F64_mul(d, float64(0))
	goto K
L:
	F = g&4503599627370495 | 4503599627370496
	p = R
	goto O
P:
	G = i&4503599627370495 | 4503599627370496
	q = aJ
	goto S
k:
	K = J - G
	if K < 0 {
		k = J
		goto m
	}
	if K != 0 {
		k = K
		goto m
	}
	e = base.F64_mul(d, float64(0))
	goto b
U:
	J = at
	U = q
	goto k
l:
	at = as << 1
	aR = aQ + -1
	if q < aR {
		H = at
		aQ = aR
		goto T
	}
	goto U
m:
	if 4503599627370495 < uint64(k) {
		M = k
		r = U
		goto V
	}
	L = k
	aS = U
W:
	aT = aS + -1
	au = L << 1
	if uint64(L) < 2251799813685248 {
		L = au
		aS = aT
		goto W
	}
	M = au
	r = aT
V:
	if r < 1 {
		goto X
	}
	av = M + -4503599627370496 | base.I64_extend_i32_u(r)<<52
Y:
	e = base.F64_reinterpret_i64(av | g&int64(-9223372036854775807-1))
	goto b
X:
	av = int64(uint64(M) >> (uint(base.I64_extend_i32_u(1-r)) % 64))
	goto Y
p:
	if base.F64_ne(l1, l1) != 0 {
		u = l1
		goto c
	}
	if base.F64_eq(c, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto Z
	}
	Z = l0
aa:
	u = Z
	goto c
Z:
	Z = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aa
}
func Fn6612(m *base.Module, l0 float64) float64 {
	a := m.M
	var N, O, b, t, u, v, P, w, Q, R, S, h, V, x, y, W float64
	var X, Y, Z, c, k, aa, z, A, ab, ac, ad, ae, d, i, af, B float64
	var C, ag, ah, ai, aj, e, l, ak, D, E, al, am, an, ao, f, j float64
	var ap, F, G, aq, ar, as, at, g, n float64
	var T int64
	var U, au, o, H, av, aw, p, I, ax, ay, q, J, az, aA, r, K int32
	var aB, aC, s, L, aD int32
	N = base.F64_abs(l0)
	O = base.F64_trunc(base.F64_mul(N, float64(0.5)))
	b = base.F64_sub(N, base.F64_add(O, O))
	t = base.F64_add(b, b)
	T = base.I64_reinterpret_f64(t)
	U = base.I32_wrap_i64(int64(uint64(T)>>52)) & 2047
	if 1074 < uint32(U) {
		R = t
		goto g
	}
	if 1021 < uint32(U) {
		goto i
	}
	S = base.F64_mul(t, float64(0))
j:
	switch base.I32_trunc_sat_f64_s(S) {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	}
	h = base.F64_mul(b, float64(3.141592653589793))
	au = m.G0
	o = au - 16
	m.G0 = o
	H = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < uint32(H) {
		goto o
	}
	if uint32(H) < 1045430272 {
		c = h
		goto a
	}
	V = Fn9418(m, h, float64(0), 0)
	a = m.M
	c = V
a:
	m.G0 = o + 16
	n = c
f:
	return base.F64_mul(base.F64_copysign(float64(1), l0), n)
n:
	j = base.F64_mul(base.F64_add(b, float64(-2)), float64(3.141592653589793))
	aC = m.G0
	s = aC - 16
	m.G0 = s
	L = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(j))>>32)) & 2147483647
	if 1072243195 < uint32(L) {
		goto p
	}
	if uint32(L) < 1045430272 {
		g = j
		goto b
	}
	ap = Fn9418(m, j, float64(0), 0)
	a = m.M
	g = ap
b:
	m.G0 = s + 16
	n = g
	goto f
m:
	l = base.F64_mul(base.F64_add(b, float64(-1.5)), float64(3.141592653589793))
	aA = m.G0
	r = aA - 16
	m.G0 = r
	K = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < uint32(K) {
		goto q
	}
	if uint32(K) < 1044816030 {
		f = float64(1)
		goto c
	}
	ak = Fn9415(m, l, float64(0))
	a = m.M
	f = ak
c:
	m.G0 = r + 16
	n = base.F64_neg(f)
	goto f
l:
	i = base.F64_mul(base.F64_sub(float64(1), b), float64(3.141592653589793))
	ay = m.G0
	q = ay - 16
	m.G0 = q
	J = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if 1072243195 < uint32(J) {
		goto r
	}
	if uint32(J) < 1045430272 {
		e = i
		goto d
	}
	af = Fn9418(m, i, float64(0), 0)
	a = m.M
	e = af
d:
	m.G0 = q + 16
	n = e
	goto f
k:
	k = base.F64_mul(base.F64_add(b, float64(-0.5)), float64(3.141592653589793))
	aw = m.G0
	p = aw - 16
	m.G0 = p
	I = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < uint32(I) {
		goto s
	}
	if uint32(I) < 1044816030 {
		d = float64(1)
		goto e
	}
	aa = Fn9415(m, k, float64(0))
	a = m.M
	d = aa
e:
	m.G0 = p + 16
	n = d
	goto f
g:
	S = R
	goto j
i:
	u = base.F64_abs(t)
	v = base.F64_sub(base.F64_add(base.F64_add(u, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), u)
	if base.F64_gt(v, float64(0.5)) == 0 {
		goto t
	}
	w = base.F64_add(base.F64_add(u, v), float64(-1))
h:
	if T < 0 {
		goto u
	}
	Q = w
v:
	R = Q
	goto g
t:
	P = base.F64_add(u, v)
	if base.F64_le(v, float64(-0.5)) == 0 {
		w = P
		goto h
	}
	w = base.F64_add(P, float64(1))
	goto h
u:
	Q = base.F64_neg(w)
	goto v
o:
	if !(uint32(H) < 2146435072) {
		c = base.F64_sub(h, h)
		goto a
	}
	av = Fn9417(m, h, o)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(o)+8))
	y = *(*float64)(unsafe.Add(a, uint32(o)))
	switch av & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	W = Fn9418(m, y, x, 1)
	a = m.M
	c = W
	goto a
y:
	Z = Fn9415(m, y, x)
	a = m.M
	c = base.F64_neg(Z)
	goto a
x:
	Y = Fn9418(m, y, x, 1)
	a = m.M
	c = base.F64_neg(Y)
	goto a
w:
	X = Fn9415(m, y, x)
	a = m.M
	c = X
	goto a
s:
	if !(uint32(I) < 2146435072) {
		d = base.F64_sub(k, k)
		goto e
	}
	ax = Fn9417(m, k, p)
	a = m.M
	z = *(*float64)(unsafe.Add(a, uint32(p)+8))
	A = *(*float64)(unsafe.Add(a, uint32(p)))
	switch ax & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	ab = Fn9415(m, A, z)
	a = m.M
	d = ab
	goto e
B:
	ae = Fn9418(m, A, z, 1)
	a = m.M
	d = ae
	goto e
A:
	ad = Fn9415(m, A, z)
	a = m.M
	d = base.F64_neg(ad)
	goto e
z:
	ac = Fn9418(m, A, z, 1)
	a = m.M
	d = base.F64_neg(ac)
	goto e
r:
	if !(uint32(J) < 2146435072) {
		e = base.F64_sub(i, i)
		goto d
	}
	az = Fn9417(m, i, q)
	a = m.M
	B = *(*float64)(unsafe.Add(a, uint32(q)+8))
	C = *(*float64)(unsafe.Add(a, uint32(q)))
	switch az & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	ag = Fn9418(m, C, B, 1)
	a = m.M
	e = ag
	goto d
E:
	aj = Fn9415(m, C, B)
	a = m.M
	e = base.F64_neg(aj)
	goto d
D:
	ai = Fn9418(m, C, B, 1)
	a = m.M
	e = base.F64_neg(ai)
	goto d
C:
	ah = Fn9415(m, C, B)
	a = m.M
	e = ah
	goto d
q:
	if !(uint32(K) < 2146435072) {
		f = base.F64_sub(l, l)
		goto c
	}
	aB = Fn9417(m, l, r)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(r)+8))
	E = *(*float64)(unsafe.Add(a, uint32(r)))
	switch aB & 3 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	}
	al = Fn9415(m, E, D)
	a = m.M
	f = al
	goto c
H:
	ao = Fn9418(m, E, D, 1)
	a = m.M
	f = ao
	goto c
G:
	an = Fn9415(m, E, D)
	a = m.M
	f = base.F64_neg(an)
	goto c
F:
	am = Fn9418(m, E, D, 1)
	a = m.M
	f = base.F64_neg(am)
	goto c
p:
	if !(uint32(L) < 2146435072) {
		g = base.F64_sub(j, j)
		goto b
	}
	aD = Fn9417(m, j, s)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(s)+8))
	G = *(*float64)(unsafe.Add(a, uint32(s)))
	switch aD & 3 {
	default:
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	}
	aq = Fn9418(m, G, F, 1)
	a = m.M
	g = aq
	goto b
K:
	at = Fn9415(m, G, F)
	a = m.M
	g = base.F64_neg(at)
	goto b
J:
	as = Fn9418(m, G, F, 1)
	a = m.M
	g = base.F64_neg(as)
	goto b
I:
	ar = Fn9415(m, G, F)
	a = m.M
	g = ar
	goto b
}
func Fn6622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R float64
	u = m.G0
	b = u - 32
	m.G0 = b
	c = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 19579228 {
		goto e
	}
	v = Fn2866(m, k, 19579228)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = q
	Fn6621(m, b+16, R, Q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, A, 16838176)
	a = m.M
	h = z
b:
	m.G0 = b + 32
	return h
f:
	d = Fn1056(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(d+16)))
	O = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4469(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))) = E + -1
	e = j
d:
	Fn2386(m, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = L
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, B, 16838435)
	a = m.M
	h = q
	goto b
k:
	g = Fn2589(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4493(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19579228
	s = *(*int32)(unsafe.Add(a, _consts[198]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = s + 1
	e = g
	goto d
}
func Fn6625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L, N, O int64
	var P, Q, R float64
	u = m.G0
	b = u - 64
	m.G0 = b
	c = b + 48
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 19579228 {
		goto e
	}
	v = Fn2866(m, k, 19579228)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	q = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = q
	Fn6624(m, b+32, b+16)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, A, 16838176)
	a = m.M
	h = z
b:
	m.G0 = b + 64
	return h
f:
	d = Fn1056(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	P = *(*float64)(unsafe.Add(a, uint32(d+16)))
	Q = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(c))) = Q
	goto a
j:
	w = Fn4469(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	R = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = R
	goto a
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))) = E + -1
	e = j
d:
	Fn2386(m, e)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = O
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, B, 16838435)
	a = m.M
	h = q
	goto b
k:
	g = Fn2589(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4493(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19579228
	s = *(*int32)(unsafe.Add(a, _consts[198]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = s + 1
	e = g
	goto d
}
func Fn6626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R float64
	u = m.G0
	b = u - 32
	m.G0 = b
	c = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 19579228 {
		goto e
	}
	v = Fn2866(m, k, 19579228)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = q
	Fn6627(m, b+16, base.F64_neg(Q), R)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, A, 16838176)
	a = m.M
	h = z
b:
	m.G0 = b + 32
	return h
f:
	d = Fn1056(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(d+16)))
	O = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4469(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))) = E + -1
	e = j
d:
	Fn2386(m, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = L
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, B, 16838435)
	a = m.M
	h = q
	goto b
k:
	g = Fn2589(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4493(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19579228
	s = *(*int32)(unsafe.Add(a, _consts[198]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = s + 1
	e = g
	goto d
}
func Fn6628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R float64
	u = m.G0
	b = u - 32
	m.G0 = b
	c = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 19579228 {
		goto e
	}
	v = Fn2866(m, k, 19579228)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = q
	Fn6627(m, b+16, R, Q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, A, 16838176)
	a = m.M
	h = z
b:
	m.G0 = b + 32
	return h
f:
	d = Fn1056(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(d+16)))
	O = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4469(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))) = E + -1
	e = j
d:
	Fn2386(m, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = L
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, B, 16838435)
	a = m.M
	h = q
	goto b
k:
	g = Fn2589(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4493(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19579228
	s = *(*int32)(unsafe.Add(a, _consts[198]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = s + 1
	e = g
	goto d
}
func Fn6642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R float64
	u = m.G0
	b = u - 32
	m.G0 = b
	c = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 19579228 {
		goto e
	}
	v = Fn2866(m, k, 19579228)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = q
	Fn6641(m, b+16, R, Q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, A, 16838176)
	a = m.M
	h = z
b:
	m.G0 = b + 32
	return h
f:
	d = Fn1056(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(d+16)))
	O = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4469(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))) = E + -1
	e = j
d:
	Fn2386(m, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = L
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, B, 16838435)
	a = m.M
	h = q
	goto b
k:
	g = Fn2589(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4493(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19579228
	s = *(*int32)(unsafe.Add(a, _consts[198]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = s + 1
	e = g
	goto d
}
func Fn6643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R float64
	u = m.G0
	b = u - 32
	m.G0 = b
	c = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 19579228 {
		goto e
	}
	v = Fn2866(m, k, 19579228)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = q
	Fn6618(m, b+16, R, Q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, A, 16838176)
	a = m.M
	h = z
b:
	m.G0 = b + 32
	return h
f:
	d = Fn1056(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(d+16)))
	O = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4469(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))) = E + -1
	e = j
d:
	Fn2386(m, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = L
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, B, 16838435)
	a = m.M
	h = q
	goto b
k:
	g = Fn2589(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4493(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19579228
	s = *(*int32)(unsafe.Add(a, _consts[198]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = s + 1
	e = g
	goto d
}
func Fn6646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R float64
	u = m.G0
	b = u - 32
	m.G0 = b
	c = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 19579228 {
		goto e
	}
	v = Fn2866(m, k, 19579228)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = q
	Fn6645(m, b+16, R, Q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, A, 16838176)
	a = m.M
	h = z
b:
	m.G0 = b + 32
	return h
f:
	d = Fn1056(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(d+16)))
	O = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4469(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))) = E + -1
	e = j
d:
	Fn2386(m, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = L
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, B, 16838435)
	a = m.M
	h = q
	goto b
k:
	g = Fn2589(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4493(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19579228
	s = *(*int32)(unsafe.Add(a, _consts[198]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = s + 1
	e = g
	goto d
}
func Fn6743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, E, c, F, e, f, G, H, g, I, h, J, i, j, K, L int32
	var k, N, l, O, n, o, P, Q, p, R, q, S, r, s, T, U int32
	var t, V, u, W, v, w, X, Y, x, Z, y, aa, z, A, ab, ac int32
	var B, ad, C, ae, af, D, d, ag, ah, ai int32
	_, _ = ae, ai
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(b+448)))
	c = *(*int32)(unsafe.Add(a, uint32(E+12)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != F {
		J = *(*int32)(unsafe.Add(a, uint32(c+4)))
		if b != J {
			O = *(*int32)(unsafe.Add(a, uint32(c+8)))
			if b != O {
				S = *(*int32)(unsafe.Add(a, uint32(c+12)))
				if b != S {
					W = *(*int32)(unsafe.Add(a, uint32(c+16)))
					if b != W {
						aa = *(*int32)(unsafe.Add(a, uint32(c+20)))
						if b != aa {
							ae = 0
							af = m.G0
							D = 16
							d = af - D
							m.G0 = d
							*(*int32)(unsafe.Add(a, uint32(d))) = 16938218
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = 374
							ag = *(*int32)(unsafe.Add(a, _consts[4]))
							ah = *(*int32)(unsafe.Add(a, _consts[12]))
							ai = Fn4459(m, ag, ah, 16855515, d)
							a = m.M
							m.G0 = d + D
							return 0
						}
						z = 16980879
						A = Fn9540(m, z)
						a = m.M
						if -1 < A {
							B = 0
							ad = Fn3308(m, z, A, 1, B, B)
							a = m.M
							C = ad
						} else {
							ab = 0
							ac = *(*int32)(unsafe.Add(a, _consts[10]))
							Fn4467(m, ac, 16876201)
							a = m.M
							C = ab
						}
						return C
					}
					v = 16980388
					w = Fn9540(m, v)
					a = m.M
					if -1 < w {
						x = 0
						Z = Fn3308(m, v, w, 1, x, x)
						a = m.M
						y = Z
					} else {
						X = 0
						Y = *(*int32)(unsafe.Add(a, _consts[10]))
						Fn4467(m, Y, 16876201)
						a = m.M
						y = X
					}
					return y
				}
				r = 16982740
				s = Fn9540(m, r)
				a = m.M
				if -1 < s {
					t = 0
					V = Fn3308(m, r, s, 1, t, t)
					a = m.M
					u = V
				} else {
					T = 0
					U = *(*int32)(unsafe.Add(a, _consts[10]))
					Fn4467(m, U, 16876201)
					a = m.M
					u = T
				}
				return u
			}
			n = 16981683
			o = Fn9540(m, n)
			a = m.M
			if -1 < o {
				p = 0
				R = Fn3308(m, n, o, 1, p, p)
				a = m.M
				q = R
			} else {
				P = 0
				Q = *(*int32)(unsafe.Add(a, _consts[10]))
				Fn4467(m, Q, 16876201)
				a = m.M
				q = P
			}
			return q
		}
		i = 16980912
		j = Fn9540(m, i)
		a = m.M
		if -1 < j {
			k = 0
			N = Fn3308(m, i, j, 1, k, k)
			a = m.M
			l = N
		} else {
			K = 0
			L = *(*int32)(unsafe.Add(a, _consts[10]))
			Fn4467(m, L, 16876201)
			a = m.M
			l = K
		}
		return l
	}
	e = 16981886
	f = Fn9540(m, e)
	a = m.M
	if -1 < f {
		g = 0
		I = Fn3308(m, e, f, 1, g, g)
		a = m.M
		h = I
	} else {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, H, 16876201)
		a = m.M
		h = G
	}
	return h
}
func Fn6894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, l, c, p, q, r, s, N, t, u, O, j, P, v, w, Q int32
	var R, S, T, U, n, x, o, V, e, y, W, d, X, f, Y, b int32
	var z, A, g, Z, B, C, h, aa, D, E, i, ab, F, G, ac, H int32
	var I, k int32
	var J, K int64
	_ = T
	L = m.G0
	l = L - 16
	m.G0 = l
	if l2 == 0 {
		goto d
	}
	if 1 < uint32(l3) {
		goto d
	}
	if l4 == 0 {
		q = l2
		goto j
	}
d:
	c = 0
	p = Fn4625(m, l2, l3, c, l4, 19878876, c, 1, c, c, l+12)
	a = m.M
	if p == c {
		k = c
		goto c
	}
	q = p
j:
	r = 1
	if l3 < r {
		u = r
		goto k
	}
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	t = Fn2345(m, N)
	a = m.M
	if t < s {
		k = s
		goto c
	}
	u = t
k:
	O = m.G0
	j = O - 16
	m.G0 = j
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if P&2 != 0 {
		goto l
	}
	w = 16893528
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = Fn4454(m, S, w, j)
	a = m.M
	n = R
n:
	m.G0 = j + 16
	x = l0 + 8
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	if o != 0 {
		goto o
	}
	e = 41
e:
	if e != 0 {
		goto p
	}
	k = 19619644
c:
	m.G0 = l + 16
	return k
q:
	U = *(*int32)(unsafe.Add(a, uint32(v+12)))
	n = U
	goto n
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if v != 0 {
		goto q
	}
	w = 16899772
	goto m
p:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	J = Fn8936(m, y)
	a = m.M
	K = Fn8938(m, y)
	a = m.M
	W = m.G0
	d = W - 32
	m.G0 = d
	X = Fn8942(m, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d+16))) = K
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	f = Fn3330(m, 16783537, d)
	a = m.M
	if f == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n+4)))
	b = Fn903(m, Y, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	if b == 0 {
		goto b
	}
	g = Fn1784(m, e)
	a = m.M
	if g == 0 {
		goto a
	}
	Z = Fn2355(m, b, 19709052, g)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	if Z == -1 {
		goto a
	}
	h = Fn1786(m, J)
	a = m.M
	if h == 0 {
		goto a
	}
	aa = Fn2354(m, b, 16851509, h)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto h
	}
	Fn2323(m, h)
	a = m.M
h:
	if aa == -1 {
		goto a
	}
	i = Fn1786(m, K)
	a = m.M
	if i == 0 {
		goto a
	}
	ab = Fn2354(m, b, 16793765, i)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto i
	}
	Fn2323(m, i)
	a = m.M
i:
	if ab == -1 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Fn4462(m, ac, b)
	a = m.M
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	m.G0 = d + 32
	k = 0
	goto c
o:
	V = *(*int32)(unsafe.Add(a, uint32(o+520)))
	if (V+-1)&-3 == 0 {
		e = 26
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(o+529))) = uint8(base.B2i32(u != 0))
	e = 0
	goto e
}
func Fn6911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, d, e, b, o, f, p, q, g, h, i, j, r, s, k, l int32
	var c int32
	_ = q
	if l1 == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[90]))
		Fn4467(m, n, 16889115)
		a = m.M
		return -1
	}
	d = -1
	e = Fn2345(m, l1)
	a = m.M
	if e < 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if e == 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	return 0
a:
	return c
b:
	if b != 0 {
		goto d
	}
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	f = Fn2579(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = f
	if f == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[4]))
		q = Fn1228(m, p)
		a = m.M
		return -1
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = g
	return g
d:
	h = l0 + 40
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		k = b
		goto e
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	r = Fn6824(m, l0, b, i)
	a = m.M
	if r < j {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	k = s
e:
	Fn2582(m, k)
	a = m.M
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = l
	c = l
	goto a
}
func Fn6931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, d, p, f, g, h, i, j, k, l, n, o, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
		goto b
	}
	e = c
	d = c<<3 + -8
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(p+d)))
	if f == 0 {
		goto d
	}
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
d:
	h = e + -1
	if h != 0 {
		e = h
		d = d + -8
		goto c
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	b = 0
a:
	return b
}
func Fn6933(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, s, i, f, b, t, u, v, j, w, x, k, l, e, n int32
	var o, p, q, c, r, h int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if g&1 == 0 {
		c = g
		goto a
	}
	d = g & -2
	s = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if s == 19608672 {
		goto e
	}
	c = d
a:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
f:
	h = c
b:
	return h
e:
	i = 0
	f = *(*int32)(unsafe.Add(a, _consts[199]))
	if f == 0 {
		h = i
		goto b
	}
	b = Fn594(m, d, 16903895)
	a = m.M
	if b != 0 {
		goto g
	}
	e = 0
h:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	if e == 0 {
		h = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = e
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		c = e
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		c = e
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = e
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&2 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+12)))
	j = v
j:
	w = *(*int32)(unsafe.Add(a, uint32(b+8)))
	x = Fn3437(m, f, j, w)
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
	e = x
	goto h
i:
	j = b + 16
	goto j
}
func Fn6934(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, s, i, f, b, t, u, v, j, w, x, k, l, e, n int32
	var o, p, q, c, r, h int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g&1 == 0 {
		c = g
		goto a
	}
	d = g & -2
	s = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if s == 19608672 {
		goto e
	}
	c = d
a:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
f:
	h = c
b:
	return h
e:
	i = 0
	f = *(*int32)(unsafe.Add(a, _consts[199]))
	if f == 0 {
		h = i
		goto b
	}
	b = Fn594(m, d, 16903895)
	a = m.M
	if b != 0 {
		goto g
	}
	e = 0
h:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	if e == 0 {
		h = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = e
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		c = e
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		c = e
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = e
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&2 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+12)))
	j = v
j:
	w = *(*int32)(unsafe.Add(a, uint32(b+8)))
	x = Fn3437(m, f, j, w)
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
	e = x
	goto h
i:
	j = b + 16
	goto j
}
func Fn6957(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, o, h, c, i, p, d, j, k, l, q, n int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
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
		g = l0 + 4
		o = *(*int32)(unsafe.Add(a, uint32(g)))
		if o < 1 {
		} else {
			h = 0
			c = h
			i = h
			for {
				p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
				d = *(*int32)(unsafe.Add(a, uint32(p+c)))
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
				l = i + 1
				q = *(*int32)(unsafe.Add(a, uint32(g)))
				if l < q {
					c = c + 4
					i = l
					continue
				}
				break
				break
			}
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if n == l0+16 {
		} else {
			Fn2582(m, n)
			a = m.M
		}
		Fn2582(m, l0)
		a = m.M
	}
	return
}
func Fn6978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, x, y, h, i, b, j, z, k, l, n, o, p int32
	var A, B, c, C, q, r, s, t, u, D, v, E, w int32
	_ = B
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e&4 == d {
		i = f
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	x = *(*int32)(unsafe.Add(a, uint32(g+16)))
	y = *(*int32)(unsafe.Add(a, uint32(g+12)))
	h = x + y
	i = f + h<<2 + (h+3)&-4 + 4
d:
	b = Fn4589(m, i, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != d))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
e:
	Fn2386(m, b)
	a = m.M
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if z&4 == 0 {
		goto a
	}
	Fn2054(m, b, l0)
	a = m.M
a:
	if b == 0 {
		w = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	n = Fn2579(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	if n != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = Fn1228(m, A)
	a = m.M
	return 0
b:
	return w
h:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 34359738368
	c = b + -8
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == 0 {
		goto i
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = b
	goto b
i:
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	u = b + -4
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | D&3
	v = q + 3824
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	goto j
}
func Fn7142(m *base.Module, l0 int32) {
	a := m.M
	var c, g, e, h, f, t, i, j, u, v, w, k, x, y, b, l int32
	var n, o, d, p, q, z, r, s int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto d
	}
	h = -4
	f = l0 + h
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	i = t & h
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	j = e + 4
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u&3 | i
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	w = *(*int32)(unsafe.Add(a, _consts[20]))
	k = w + 3824
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x + -1
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y & 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b == 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	if uint32(b) < 4 {
		goto a
	}
e:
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
	o = l0 + 24
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(c+160)))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn7161(m *base.Module, l0 int32) {
	a := m.M
	var c, g, e, h, f, s, i, j, t, u, v, k, w, x, b, l int32
	var n, d, o, p, y, q, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto d
	}
	h = -4
	f = l0 + h
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	i = s & h
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	j = e + 4
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t&3 | i
	u = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	v = *(*int32)(unsafe.Add(a, _consts[20]))
	k = v + 3824
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b == 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	if uint32(b) < 4 {
		goto a
	}
e:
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(c+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	return
}
func Fn7168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, A, b, B, C, D, E, F, G, H, d, I, l, n, o, p int32
	var J, i, j, q, K, e, r, s, L, t, f, u, N, v, O, w int32
	var x, c, k, y, z, g int32
	if uint32(l2) < 2 {
		goto g
	}
	h = 0
	A = Fn4626(m, 16819588, l2, h, 1)
	a = m.M
	if A == h {
		g = h
		goto a
	}
g:
	if l2 < 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 19619644 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&1 != 0 {
		goto h
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, E, 16845967)
	a = m.M
	return D
a:
	return g
d:
	c = Fn7166(m, l0, 16932780, x)
	a = m.M
	if c != 0 {
		goto i
	}
	return 0
b:
	u = 0
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if v == u {
		w = u
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = O
j:
	if w == 0 {
		goto k
	}
	return 0
h:
	if b != 0 {
		goto l
	}
	Fn4503(m, 16937622, 714)
	a = m.M
e:
	t = -1
m:
	f = t
f:
	if f != -1 {
		x = f
		goto d
	}
	goto b
l:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&1 == 0 {
		H = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, H, 16928100)
		a = m.M
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(d)) {
		I = *(*int32)(unsafe.Add(a, uint32(b+12)))
		f = I * (1 - d&3)
		goto f
	}
	l = 3
	n = int32(uint32(d) >> (uint(l) % 32))
	o = d & l
	p = n<<2 + b
	J = *(*int32)(unsafe.Add(a, uint32(p+8)))
	i = J
	j = p + 4
	q = n + -1
n:
	if 3 < uint32(i) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	e = K | i<<30
	r = q + -1
	if 0 < r {
		i = e
		j = j + -4
		q = r
		goto n
	}
	if e < 0 {
		goto o
	}
	f = e * (1 - o)
	goto f
c:
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, L, 16800745)
	a = m.M
	goto e
o:
	if uint32(o) < 2 {
		goto c
	}
	s = -2147483648
	if e == s {
		t = s
		goto m
	}
	goto c
k:
	x = -1
	goto d
i:
	k = Fn3439(m, c, 1)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		g = k
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		g = k
		goto a
	}
	Fn2323(m, c)
	a = m.M
	g = k
	goto a
}
func Fn7170(m *base.Module, l0 int32) {
	a := m.M
	var c, g, e, h, f, s, i, j, t, u, v, k, w, x, b, l int32
	var n, d, o, p, y, q, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto d
	}
	h = -4
	f = l0 + h
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	i = s & h
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	j = e + 4
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t&3 | i
	u = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	v = *(*int32)(unsafe.Add(a, _consts[20]))
	k = v + 3824
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b == 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	if uint32(b) < 4 {
		goto a
	}
e:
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(c+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	return
}
func Fn7245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, r, e, K, L, N, c, O, P, Q, s, R, b, S, i, T int32
	var j, U, t, k, V, n, f, u, v, w, x, o, y, z, A, p int32
	var B, C, W, g, D, X, Y, Z, aa, q, E, d, F, ab, G, l int32
	var H, I, ac, ad, h int32
	_ = R
	J = m.G0
	r = 16
	e = J - r
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&r != 0 {
		goto e
	}
	N = m.G0
	c = N - 16
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 != 19619644 {
		goto f
	}
	s = 16896318
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(c))) = 16853331
	R = Fn4454(m, O, 16823403, c)
	a = m.M
	m.G0 = c + 16
	h = 0
c:
	m.G0 = e + 16
	return h
e:
	b = Fn3380(m, l1, e+8)
	a = m.M
	if b != 0 {
		goto h
	}
	h = 0
	goto c
f:
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+12)))
	s = Q
	goto g
h:
	if b&3 == 0 {
		f = b
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if S != 0 {
		goto i
	}
	D = b - b
j:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D != X {
		Y = 0
		Z = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, Z, 16842662)
		a = m.M
		h = Y
		goto c
	}
	aa = Fn9320(m, b, e+12)
	a = m.M
	if aa == 0 {
		goto k
	}
	q = e + 12
	E = 4
	if q != 0 {
	}
	d = Fn2589(m, 21)
	a = m.M
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < F {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = F + 1
m:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = E
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(d+20))) = uint8(ab)
	l = d
n:
	if q == 0 {
		H = l
		goto d
	}
	base.MemoryCopy(m, l+16, q, E)
	I = l
o:
	h = I
	goto c
b:
	D = g - b
	goto j
a:
	u = f + -5
	v = f + -4
p:
	w = 4
	x = u + w
	o = v + w
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = o
		goto p
	}
	A = x
	p = o
q:
	B = 1
	C = A + B
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if W != 0 {
		A = C
		p = p + B
		goto q
	}
	g = C
	goto b
i:
	i = b + 1
	if i&3 == 0 {
		f = i
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if T == 0 {
		g = i
		goto b
	}
	j = b + 2
	if j&3 == 0 {
		f = j
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if U == 0 {
		g = j
		goto b
	}
	t = 3
	k = b + t
	if k&t == 0 {
		f = k
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if V == 0 {
		g = k
		goto b
	}
	n = b + 4
	if n&3 != 0 {
		g = n
		goto b
	}
	f = n
	goto a
k:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[200]))
	Fn4467(m, ad, 16853295)
	a = m.M
	h = ac
	goto c
d:
	I = H
	goto o
l:
	G = Fn4493(m)
	a = m.M
	if G != 0 {
		l = G
		goto n
	}
	H = 0
	goto d
}
func Fn7306(m *base.Module, l0 int32) {
	a := m.M
	var d, g, e, h, f, u, i, j, v, w, x, k, y, z, l, b int32
	var n, o, p, c, q, r, A, B, s, t int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		i = u & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		v = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = v&3 | i
		w = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = w
		x = *(*int32)(unsafe.Add(a, _consts[20]))
		k = x + 3824
		y = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = y + -1
		z = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = z & 1
	}
	l = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	p = l0 + 12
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
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+160)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn7333(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, p, K, f, L, j, N, q, r, k, s, t, O, l, P, u int32
	var Q, R, S, T, n, U, V, W, v, g, h, X, Y, Z, b, w int32
	var o, x, y, aa, ab, z, A, c, B, ac, d, C, i, ad, D, E int32
	var F, G, H, ae, I, af, J int32
	_ = T
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = 19886096
	K = m.G0
	f = K - 16
	m.G0 = f
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if L&2 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if j == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if N == p {
		n = j
		goto b
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(e+172)))
	r = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if r < 2 {
		goto a
	}
	k = q + 20
	s = r + -1
g:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t+85))))
	if O&2 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(t+448)))
	if l == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if P == p {
		n = l
		goto b
	}
c:
	u = s + -1
	if u != 0 {
		k = k + 4
		s = u
		goto g
	}
a:
	Q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = Fn4454(m, S, 16899538, f)
	a = m.M
	n = R
b:
	m.G0 = f + 16
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if U == 0 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[90]))
		Fn4467(m, W, 16997917)
		a = m.M
		return V
	}
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	if h == v {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202]))) = Y + -1
	Fn2386(m, h)
	a = m.M
	d = h
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < C {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l0
	i = d + -8
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad == 0 {
		goto k
	}
	Fn2318(m, d, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return J
h:
	Z = *(*int32)(unsafe.Add(a, uint32(n+12)))
	b = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = 0
	o = *(*int32)(unsafe.Add(a, uint32(b+84)))
	x = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if o&4 == w {
		A = x
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+444)))
	aa = *(*int32)(unsafe.Add(a, uint32(y+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(y+12)))
	z = aa + ab
	A = x + z<<2 + (z+3)&-4 + 4
l:
	c = Fn4589(m, A, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != w))<<3)
	a = m.M
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
m:
	Fn2386(m, c)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if ac&4 == 0 {
		goto e
	}
	Fn2054(m, c, b)
	a = m.M
e:
	if c == 0 {
		J = v
		goto d
	}
	d = c
	goto i
n:
	J = d
	goto d
k:
	D = *(*int32)(unsafe.Add(a, _consts[20]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	H = d + -4
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | ae&3
	I = D + 3824
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	goto n
}
func Fn7376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, f, p, q, b, i, r, s, g, j, h, k, l, d, n int32
	var e int32
	o = m.G0
	c = o - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if f != 0 {
		goto c
	}
	e = 19619644
b:
	m.G0 = c + 16
	return e
c:
	p = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if p != 19610276 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	i = b + 12
	Fn3245(m, i)
	a = m.M
	r = Fn3325(m, i, 16956923, c)
	a = m.M
	if -1 < r {
		goto d
	}
	Fn3249(m, b+12)
	a = m.M
	g = 0
e:
	m.G0 = b + 48
	if g != 0 {
		goto f
	}
	e = 0
	goto b
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	e = d
	goto b
f:
	j = l0 + 72
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if l != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
	goto a
d:
	s = Fn3264(m, b+12)
	a = m.M
	g = s
	goto e
}
func Fn7414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, k, d, v, e, w, x, y, b, z, A, f, B, C, D, E int32
	var F, G, H, l, c, I, n, J, K, o, g, p, q, r, L, N int32
	var O, h, j, P, s, Q, t, R, S, T, U, V, W, X, Y, Z int32
	var aa, i int32
	_, _, _ = K, O, aa
	u = m.G0
	k = 16
	d = u - k
	m.G0 = d
	v = m.G0
	e = v - k
	m.G0 = e
	w = Fn1789(m, l1, e+12)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == 0 {
		b = w
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, y, 16788227)
	a = m.M
	b = -1
f:
	m.G0 = e + 16
	if b == -1 {
		goto g
	}
	z = 0
	A = m.G0
	f = A - 16
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, _consts[203]))
	if B == b {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[204]))
	if C == b {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[205]))
	if D == b {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[206]))
	if E == b {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[207]))
	if F == b {
		goto a
	}
	if 4294967232 <= uint32(b+-65) {
		goto h
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, H, 16906531)
	a = m.M
	h = G
c:
	m.G0 = f + 16
	i = h
d:
	m.G0 = d + 16
	return i
g:
	j = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(P+88)))
	if s == j {
		t = j
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = Q
i:
	if t != 0 {
		i = j
		goto d
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[203]))
	if S == -1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[204]))
	if T == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[205]))
	if U == -1 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[206]))
	if V == -1 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[207]))
	if W == -1 {
		goto b
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, Y, 16906531)
	a = m.M
	i = X
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	N = *(*int32)(unsafe.Add(a, _consts[90]))
	O = Fn4454(m, N, 16931981, f)
	a = m.M
	h = z
	goto c
h:
	l = *(*int32)(unsafe.Add(a, _consts[208]))
	if l == 0 {
		h = 19571624
		goto c
	}
	c = l + b<<5
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 0 {
		goto j
	}
	r = 0
k:
	L = Fn629(m, r)
	a = m.M
	h = L
	goto c
j:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	J = *(*int32)(unsafe.Add(a, uint32(c+20)))
	K = Fn8689(m, b, J)
	a = m.M
	o = c + 4
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if g == n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = -1
	r = 1
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	Z = *(*int32)(unsafe.Add(a, _consts[90]))
	aa = Fn4454(m, Z, 16931981, d)
	a = m.M
	i = R
	goto d
}
func Fn7440(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, k, q, b, r, y, R, S, T, U, z, l, V, A, B, W int32
	var X, Y, n, Z, o, aa, C, p, ab, s, e, D, E, F, G, t int32
	var H, I, J, u, K, L, ac, i, c, ad, ae, af, ag, ah, d, N int32
	var ai, O, j, v, f, aj, w, g, ak, al, am, an, P, ao, ap, aq int32
	var ar, as, at, x, Q, au, av int32
	_ = X
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, h)
	a = m.M
	k = 1024
	q = 0
j:
	b = Fn2577(m, q, k)
	a = m.M
	if b == 0 {
		Q = q
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[209]))
	if b != 0 {
		goto k
	}
	y = Fn9538(m, r)
	a = m.M
	if y != 0 {
		z = y
		goto f
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = 48
	l = R
g:
	if l != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, _consts[26]))
	if V != 68 {
		goto h
	}
	A = k + 1024
	if A == -2147483648 {
		Q = b
		goto e
	}
	k = A
	q = b
	goto j
e:
	Fn2578(m, Q)
	a = m.M
	if h != 0 {
		goto l
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if h != 0 {
		goto n
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto m
f:
	l = z
	goto g
k:
	S = Fn9540(m, r)
	a = m.M
	if !(uint32(S+1) <= uint32(k)) {
		T = 0
		*(*int32)(unsafe.Add(a, _consts[26])) = 68
		l = T
		goto g
	}
	U = Fn9536(m, b, r)
	a = m.M
	z = U
	goto f
o:
	if l != 0 {
		goto p
	}
	B = 0
	W = *(*int32)(unsafe.Add(a, _consts[200]))
	X = Fn4495(m, W, B, B)
	a = m.M
	Fn2578(m, b)
	a = m.M
	return 0
n:
	Fn5299(m, h)
	a = m.M
	goto o
p:
	if l0 == 0 {
		goto q
	}
	if b&3 == 0 {
		e = b
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y != 0 {
		goto r
	}
	c = b - b
s:
	if -1 < c {
		goto t
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ae, 16883995)
	a = m.M
	f = ad
b:
	Fn2578(m, b)
	a = m.M
	return f
q:
	aj = 0
	w = Fn9540(m, b)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	if ak == aj {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	an = Fn3308(m, b, w, al, am, 0)
	a = m.M
	x = an
i:
	Fn2578(m, b)
	a = m.M
	return x
c:
	c = i - b
	goto s
a:
	D = e + -5
	E = e + -4
v:
	F = 4
	G = D + F
	t = E + F
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = t
		goto v
	}
	J = G
	u = t
w:
	K = 1
	L = J + K
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ac != 0 {
		J = L
		u = u + K
		goto w
	}
	i = L
	goto c
r:
	n = b + 1
	if n&3 == 0 {
		e = n
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Z == 0 {
		i = n
		goto c
	}
	o = b + 2
	if o&3 == 0 {
		e = o
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa == 0 {
		i = o
		goto c
	}
	C = 3
	p = b + C
	if p&C == 0 {
		e = p
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ab == 0 {
		i = p
		goto c
	}
	s = b + 4
	if s&3 != 0 {
		i = s
		goto c
	}
	e = s
	goto a
t:
	if b == 0 {
		goto x
	}
	if c == 1 {
		af = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		f = af*24 + 19690980
		goto b
	}
x:
	if c == 0 {
		f = 19690960
		goto b
	}
	if !(uint32(c) < 2147483631) {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, ah, 16905618)
		a = m.M
		f = ag
		goto b
	}
	d = Fn2589(m, c+17)
	a = m.M
	if d == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = N + 1
z:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(ai)
	j = d
A:
	if b == 0 {
		v = j
		goto d
	}
	if c == 0 {
		v = j
		goto d
	}
	base.MemoryCopy(m, j+16, b, c)
	f = j
	goto b
d:
	f = v
	goto b
y:
	O = Fn4493(m)
	a = m.M
	if O != 0 {
		j = O
		goto A
	}
	v = 0
	goto d
u:
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	if P != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
		ap = Fn3339(m, b, w, P, ao)
		a = m.M
		x = ap
		goto i
	}
	aq = Fn5310(m, g)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(aq+76)))
	as = Fn3358(m, ar)
	a = m.M
	at = Fn3371(m, b, w, as, 0)
	a = m.M
	x = at
	goto i
B:
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = Fn1228(m, au)
	a = m.M
	return av
l:
	Fn5299(m, h)
	a = m.M
	goto B
}
func Fn7474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, L, b, t, N, O, P, i, Q, R, S, o, u, T, v, U int32
	var w, p, V, W, X, x, y, z, Y, Z, q, A, aa, ab, ac, B int32
	var c, C, ad, D, ae, E, af, j, k, ag, ah, e, ai, F, l, G int32
	var H, d, aj, I, J, r, s, K, f, g, ak int32
	var h int64
	_, _, _ = ac, ai, aj
	n = 0
	L = m.G0
	b = L - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	if l2 == 2 {
		goto e
	}
	t = 2
	N = Fn4626(m, 16889865, l2, t, t)
	a = m.M
	if N == 0 {
		g = n
		goto a
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = m.G0
	i = P - 16
	m.G0 = i
	Q = Fn1789(m, O, i+12)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if R == 0 {
		o = Q
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, S, 16788227)
	a = m.M
	o = -1
f:
	m.G0 = i + 16
	if o != -1 {
		goto g
	}
	u = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if v == u {
		w = u
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = U
h:
	if w != 0 {
		g = n
		goto a
	}
g:
	p = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	W = Fn524(m, V, b, p)
	a = m.M
	if W != 0 {
		g = p
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = 2147483647
	if uint32(x) < uint32(y) {
		goto i
	}
	z = y
c:
	Y = Fn4657(m)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = Z
	q = Fn9189(m, o, X, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4658(m, Y)
	a = m.M
	if -1 < q {
		goto d
	}
	if A != 27 {
		goto d
	}
	aa = Fn7545(m)
	a = m.M
	if aa == 0 {
		goto c
	}
	B = 27
j:
	*(*int32)(unsafe.Add(a, _consts[26])) = B
	c = -1
k:
	if c != -1 {
		goto l
	}
	C = 0
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if D == C {
		E = C
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = ae
m:
	if E != 0 {
		g = p
		goto a
	}
l:
	if 1029 < uint32(c+5) {
		goto n
	}
	f = c<<4 + 19674560
b:
	g = f
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak == 0 {
		goto o
	}
	Fn519(m, b)
	a = m.M
o:
	m.G0 = b + 48
	return g
i:
	z = x
	goto c
d:
	if -1 < q {
		c = q
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, _consts[200]))
	ac = Fn4497(m, ab)
	a = m.M
	B = A
	goto j
n:
	if 2147483646 < uint32(c+1073741823) {
		goto p
	}
	af = 0
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	if k == af {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40]))) = ah + -1
	Fn2386(m, k)
	a = m.M
	l = k
r:
	G = c >> 31
	*(*int32)(unsafe.Add(a, uint32(l+12))) = c ^ G - G
	H = 8
	*(*int32)(unsafe.Add(a, uint32(l+H))) = int32(uint32(c)>>30)&2 | H
	f = l
	goto b
p:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto s
	}
	aj = Fn4493(m)
	a = m.M
	f = 0
	goto b
q:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		ai = Fn4493(m)
		a = m.M
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	F = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = F + 1
t:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	l = e
	goto r
s:
	I = c >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	J = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = J + 1
u:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(c)>>30)&2 | 16
	r = d + 12
	s = c ^ I - I
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = s & 1073741823
	K = int32(uint32(s) >> 30)
	if K != 0 {
		r = r + 4
		s = K
		goto v
	}
	f = d
	goto b
}
func Fn7487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, e, b, l, n, o, p, u, q, f, g, r, h, v, w, c int32
	var i, s, x, y, z, A, B, C, j, k, D, E, d int32
	_ = E
	t = m.G0
	e = t - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		o = l1
		goto g
	}
b:
	b = 0
	l = 1
	n = Fn4625(m, l1, l2, b, l3, 19893260, l, l, b, b, e+12)
	a = m.M
	if n == b {
		d = b
		goto a
	}
	o = n
g:
	p = 0
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Fn1425(m, u)
	a = m.M
	if q < p {
		d = p
		goto a
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, f)
	a = m.M
	g = Fn9211(m, q)
	a = m.M
	if g != 0 {
		goto i
	}
	h = 0
j:
	if f != 0 {
		goto k
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 16
	return d
c:
	if h != 0 {
		goto l
	}
	d = 19619644
	goto a
m:
	d = 0
	goto a
i:
	if g == 76 {
		goto n
	}
	r = g
o:
	*(*int32)(unsafe.Add(a, _consts[26])) = r
	h = -1
	goto j
n:
	r = 28
	goto o
p:
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[26]))
	if v != 27 {
		goto c
	}
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	i = c + 12
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s&16 == w {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x & -17
	Fn4587(m, c)
	a = m.M
q:
	if s&8 == 0 {
		goto d
	}
	y = Fn4669(m, c)
	a = m.M
	if 0 <= y {
		goto d
	}
	j = -1
e:
	if j == 0 {
		goto h
	}
	goto m
k:
	Fn5299(m, f)
	a = m.M
	goto p
d:
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	A = Fn5362(m)
	a = m.M
	if A == 0 {
		goto f
	}
	B = Fn5336(m)
	a = m.M
	if z != B {
		goto f
	}
	C = Fn7546(m, c)
	a = m.M
	if !(0 <= C) {
		j = -1
		goto e
	}
f:
	j = 0
	goto e
l:
	k = 0
	D = *(*int32)(unsafe.Add(a, _consts[200]))
	E = Fn4495(m, D, k, k)
	a = m.M
	d = k
	goto a
}
func Fn7488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, e, b, l, n, o, p, u, q, f, g, r, h, v, w, c int32
	var i, s, x, y, z, A, B, C, j, k, D, E, d int32
	_ = E
	t = m.G0
	e = t - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		o = l1
		goto g
	}
b:
	b = 0
	l = 1
	n = Fn4625(m, l1, l2, b, l3, 19893332, l, l, b, b, e+12)
	a = m.M
	if n == b {
		d = b
		goto a
	}
	o = n
g:
	p = 0
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Fn1425(m, u)
	a = m.M
	if q < p {
		d = p
		goto a
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, f)
	a = m.M
	g = Fn9198(m, q)
	a = m.M
	if g != 0 {
		goto i
	}
	h = 0
j:
	if f != 0 {
		goto k
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 16
	return d
c:
	if h != 0 {
		goto l
	}
	d = 19619644
	goto a
m:
	d = 0
	goto a
i:
	if g == 76 {
		goto n
	}
	r = g
o:
	*(*int32)(unsafe.Add(a, _consts[26])) = r
	h = -1
	goto j
n:
	r = 8
	goto o
p:
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[26]))
	if v != 27 {
		goto c
	}
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	i = c + 12
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s&16 == w {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x & -17
	Fn4587(m, c)
	a = m.M
q:
	if s&8 == 0 {
		goto d
	}
	y = Fn4669(m, c)
	a = m.M
	if 0 <= y {
		goto d
	}
	j = -1
e:
	if j == 0 {
		goto h
	}
	goto m
k:
	Fn5299(m, f)
	a = m.M
	goto p
d:
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	A = Fn5362(m)
	a = m.M
	if A == 0 {
		goto f
	}
	B = Fn5336(m)
	a = m.M
	if z != B {
		goto f
	}
	C = Fn7546(m, c)
	a = m.M
	if !(0 <= C) {
		j = -1
		goto e
	}
f:
	j = 0
	goto e
l:
	k = 0
	D = *(*int32)(unsafe.Add(a, _consts[200]))
	E = Fn4495(m, D, k, k)
	a = m.M
	d = k
	goto a
}
func Fn7492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, g, k, A, h, B, C, l, c, D, E, d, n, o, p, F int32
	var G, q, b, H, I, J, r, K, i, s, t, j, L, u, N, e int32
	var O, P, Q, v, R, S, w, T, x, U, y, V, f int32
	_, _ = O, S
	z = m.G0
	g = z - 16
	m.G0 = g
	if l2 == 2 {
		goto c
	}
	k = 2
	A = Fn4626(m, 16882033, l2, k, k)
	a = m.M
	if A != 0 {
		goto c
	}
	f = 0
a:
	m.G0 = g + 16
	return f
c:
	h = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = Fn1425(m, B)
	a = m.M
	if C < h {
		f = h
		goto a
	}
	l = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	D = *(*int32)(unsafe.Add(a, uint32(c+l)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if E&16 == 0 {
		goto j
	}
	d = Fn2348(m, l0, 16820032)
	a = m.M
	if d != 0 {
		goto k
	}
	j = 0
d:
	if j == 0 {
		f = h
		goto a
	}
	L = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = L
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(u) < 21 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	e = -1
m:
	O = base.B2i32(e != -1)
	if e != -1 {
		goto e
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	if Q == P {
		goto e
	}
	v = 0
	R = *(*int32)(unsafe.Add(a, _consts[200]))
	S = Fn4495(m, R, v, v)
	a = m.M
n:
	w = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if x == w {
		y = w
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = U
o:
	if y == 0 {
		goto f
	}
	f = 0
	goto a
b:
	H = Fn575(m, b)
	a = m.M
	if H != 0 {
		goto p
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, J, 16808859)
	a = m.M
	i = I
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto h
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	j = i
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	b = c
	goto b
k:
	n = Fn506(m, d, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto i
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	if n != 0 {
		b = n
		goto b
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, G, 16898388)
	a = m.M
	j = F
	goto d
p:
	r = Fn1791(m, b)
	a = m.M
	if r != -1 {
		goto q
	}
	K = Fn4469(m)
	a = m.M
	if K != 0 {
		i = 0
		goto g
	}
q:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = r
	i = 1
	goto g
f:
	V = Fn1784(m, e)
	a = m.M
	f = V
	goto a
e:
	if e != -1 {
		goto f
	}
	goto n
l:
	N = int32(*(*int16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[212]))))
	e = N
	goto m
}
func Fn7511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, e, f, D, E, k, c, l, n, o, p, q, i, r, F, s int32
	var G, b, g, t, H, d, I, J, h, u, v, w, x, y, z, K int32
	var A, B, j int32
	C = 0
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	if f == C {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82]))) = E + -1
	Fn2386(m, f)
	a = m.M
	c = f
g:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
	p = o + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	i = c + -8
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	r = c + -4
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q | F&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	s = n + 3824
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	b = c
h:
	if b == 0 {
		return -1
	}
	g = l0
	t = l1
i:
	H = *(*int32)(unsafe.Add(a, uint32(g+4)))
	d = Fn1784(m, H)
	a = m.M
	if d == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = Fn2031(m, b, I, d)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if J != -1 {
		goto j
	}
	if 1073741823 < h {
		goto a
	}
	u = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	v = -1
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		j = v
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		j = v
		goto b
	}
	Fn2323(m, b)
	a = m.M
	return -1
f:
	k = Fn4588(m, 19611248)
	a = m.M
	if k != 0 {
		c = k
		goto g
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto h
b:
	return j
d:
	K = Fn5134(m, l3, l2, b)
	a = m.M
	if b == 0 {
		goto c
	}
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
c:
	j = K
	goto b
j:
	if 1073741823 < h {
		goto e
	}
	y = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	z = t + -1
	if z != 0 {
		g = g + 8
		t = z
		goto i
	}
	goto d
	goto d
}
func Fn7563(m *base.Module, l0 int32) {
	a := m.M
	var b, t, c, h, u, v, i, w, j, x, e, y, k, l, z, n int32
	var f, o, A, B, C, D, p, g, q, E, F, d, G, r, H, s int32
	var I, J int32
	_, _, _, _ = A, D, G, J
	b = l0
	t = m.G0
	c = t - 16
	m.G0 = c
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[213]))) = h
	*(*int32)(unsafe.Add(a, _consts[214])) = h
	u = *(*int32)(unsafe.Add(a, _consts[26]))
	v = *(*int32)(unsafe.Add(a, _consts[215]))
	i = v + 12
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w | 2
	j = *(*int32)(unsafe.Add(a, _consts[216]))
	if j == -1 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(b)
b:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = x
	e = Fn9189(m, j, c+15, 1)
	a = m.M
	if -1 < e {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[26]))
	if y == 27 {
		goto b
	}
c:
	if e < 0 {
		goto d
	}
	k = e
e:
	if -1 < k {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[26]))
	z = *(*int32)(unsafe.Add(a, _consts[217]))
	if z != 0 {
		goto f
	}
	if l == 6 {
		goto a
	}
f:
	n = 19667112
	f = int32(*(*uint8)(unsafe.Add(a, _consts[218])))
	if f != 0 {
		goto g
	}
	o = 1
h:
	*(*uint8)(unsafe.Add(a, _consts[218])) = uint8(o)
	if f == 0 {
		goto i
	}
	Fn5082(m, n)
	a = m.M
i:
	A = 19667116
	B = *(*int32)(unsafe.Add(a, _consts[144]))
	C = *(*int32)(unsafe.Add(a, _consts[219]))
	if B == C {
		goto j
	}
	D = 19670732
	p = *(*int32)(unsafe.Add(a, _consts[220]))
	g = p * 12
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221]))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222]))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223]))) = 3499
	q = 1
	E = base.I32_rem_s(p+q, int32(300))
	*(*int32)(unsafe.Add(a, _consts[220])) = E
	F = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = F + q
j:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[218])))
	G = base.B2i32(d == 1)
	if d == 1 {
		goto k
	}
	r = d
l:
	*(*uint8)(unsafe.Add(a, _consts[218])) = uint8(r)
	if d == 1 {
		goto m
	}
	Fn5083(m, n)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, _consts[215]))
	s = H + 12
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I | 4
a:
	if b != 17 {
		J = Fn8689(m, b, 3500)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = u
	m.G0 = c + 16
	return
d:
	k = -1
	goto e
g:
	o = f
	goto h
k:
	r = 0
	goto l
}
func Fn7632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, B, b, k, C, c, D, E, F, G, H, I, J, K, L, N int32
	var f, r, O, j, P, Q, R, S, s, T, l, U, n, o, V, g int32
	var W, X, t, p, Y, Z, h int32
	var u, aa int64
	var v, w, d, x, y, z, A, e, ab, q float64
	_, _ = S, ab
	i = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	k = b + 24
	C = m.G0
	c = C - 32
	m.G0 = c
	D = Fn575(m, l1)
	a = m.M
	if D == i {
		goto f
	}
	u = Fn1813(m, l1)
	a = m.M
	if u != -1 {
		goto g
	}
	E = Fn4469(m)
	a = m.M
	if E == 0 {
		goto e
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = Fn4474(m, G)
	a = m.M
	if H == F {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, I, 16800907)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(k))) = -1
	J = Fn4469(m)
	a = m.M
	if J == 0 {
		goto d
	}
	f = -1
a:
	m.G0 = c + 32
	if f == -1 {
		h = i
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = 0
	O = m.G0
	j = O - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, _consts[26])) = r
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aa
	P = Fn9377(m, j+8, b+32)
	a = m.M
	if P != 0 {
		s = r
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	if Q != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
i:
	R = *(*int32)(unsafe.Add(a, _consts[200]))
	S = Fn4497(m, R)
	a = m.M
	s = -1
h:
	m.G0 = j + 16
	if s != 0 {
		h = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	l = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = U + 1900
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l0 != 19897952 {
		goto j
	}
	V = Fn7579(m, n, l, o, 19897952)
	a = m.M
	h = V
b:
	m.G0 = b + 80
	return h
d:
	f = 0
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(k))) = u
	goto d
f:
	v = Fn1450(m, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = v
	if base.F64_ne(v, float64(-1)) != 0 {
		goto k
	}
	K = Fn4469(m)
	a = m.M
	if K != 0 {
		f = -1
		goto a
	}
k:
	w = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_eq(w, w) == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, L, 17008344)
		a = m.M
		f = -1
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = d
	switch i {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if base.F64_ge(d, float64(0)) != 0 {
		goto o
	}
	A = base.F64_floor(z)
p:
	e = A
c:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	ab = Fn9444(m, e, c+8)
	a = m.M
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(q, float64(-9.223372036854776e+18)) == 0 {
		goto q
	}
	if base.F64_lt(q, float64(9.223372036854776e+18)) != 0 {
		goto r
	}
q:
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, N, 16800907)
	a = m.M
	f = -1
	goto a
l:
	e = base.F64_floor(d)
	goto c
m:
	e = base.F64_ceil(d)
	goto c
n:
	x = Fn9449(m, d)
	a = m.M
	if base.F64_ne(base.F64_abs(base.F64_sub(d, x)), float64(0.5)) != 0 {
		e = x
		goto c
	}
	y = Fn9449(m, base.F64_mul(d, float64(0.5)))
	a = m.M
	e = base.F64_add(y, y)
	goto c
o:
	A = base.F64_ceil(z)
	goto p
r:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_trunc_sat_f64_s(q)
	goto d
j:
	if l0 == 19900044 {
		g = 0
		W = Fn7580(m, n, l, o, g, g, g, g, 19619644, g, 19900044)
		a = m.M
		h = W
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	X = m.G0
	t = 16
	p = X - t
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = Fn910(m, Y, l0, 16873617, b)
	a = m.M
	m.G0 = p + t
	h = Z
	goto b
}
func Fn7637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, n, d, t, u, g, F, G, h, H, I, J, i, v, K, w int32
	var L, x, N, O, j, P, Q, R, k, y, S, z, T, A, U, V int32
	var l, W, X, Y, o, B, Z, C, aa, D, p, ab, b, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, q, r, s, ao, e, ap, aq int32
	var c, f int32
	_, _, _ = ag, aj, an
	E = m.G0
	n = E - 16
	m.G0 = n
	if l1 == 0 {
		goto c
	}
	if l2 != 3 {
		goto c
	}
	if l3 == 0 {
		g = l1
		goto f
	}
c:
	d = 0
	t = 3
	u = Fn4625(m, l1, l2, d, l3, 19898200, t, t, d, d, n+4)
	a = m.M
	if u == d {
		f = d
		goto b
	}
	g = u
f:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = m.G0
	h = G - 16
	m.G0 = h
	H = Fn1789(m, F, h+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if I == 0 {
		i = H
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, J, 16788227)
	a = m.M
	i = -1
g:
	m.G0 = h + 16
	if i != -1 {
		goto d
	}
	v = 0
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if w == v {
		x = v
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = L
h:
	if x == 0 {
		goto d
	}
	f = 0
b:
	m.G0 = n + 16
	return f
d:
	N = *(*int32)(unsafe.Add(a, uint32(g+4)))
	O = m.G0
	j = O - 16
	m.G0 = j
	P = Fn1789(m, N, j+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Q == 0 {
		k = P
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, R, 16788227)
	a = m.M
	k = -1
i:
	m.G0 = j + 16
	if k != -1 {
		goto j
	}
	y = 0
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(S+88)))
	if z == y {
		A = y
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = T
k:
	if A != 0 {
		f = 0
		goto b
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(g+8)))
	V = m.G0
	l = V - 16
	m.G0 = l
	W = Fn1789(m, U, l+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if X == 0 {
		o = W
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, Y, 16788227)
	a = m.M
	o = -1
l:
	m.G0 = l + 16
	if o != -1 {
		p = o
		goto e
	}
	B = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if C == B {
		D = B
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = aa
m:
	if D == 0 {
		p = -1
		goto e
	}
	f = 0
	goto b
e:
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	ac = Fn7655(m, i, k, p, b+60, b+52, b+56)
	a = m.M
	switch ac + 4 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l0 != 19897952 {
		goto q
	}
	ao = Fn7579(m, s, r, q, 19897952)
	a = m.M
	c = ao
a:
	m.G0 = b + 64
	f = c
	goto b
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = Fn4454(m, am, 17016945, b+48)
	a = m.M
	c = al
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = Fn4454(m, ai, 16935484, b+32)
	a = m.M
	c = ah
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 42945377992705
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = Fn4454(m, af, 16933465, b+16)
	a = m.M
	c = ae
	goto a
q:
	if l0 == 19900044 {
		e = 0
		ap = Fn7580(m, s, r, q, e, e, e, e, 19619644, e, 19900044)
		a = m.M
		c = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	aq = Fn909(m, l0, 16873617, b)
	a = m.M
	c = aq
	goto a
}
func Fn7656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, b, c, r, d, e, s, t, u, f, v, J, w, g, h, K int32
	var i, x, j, k, y, z, A, l, B, L, C, n, o, N, D, p int32
	var E, O, F, P, Q, G, R, H, q int32
	I = m.G0
	b = I - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19900044 {
		goto h
	}
	r = 19900044
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto i
	}
	e = c
j:
	if e != r {
		goto k
	}
	h = 1
d:
	if h == 0 {
		goto e
	}
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if K == 0 {
		goto e
	}
	D = 24
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	if p == 19619644 {
		goto a
	}
	if p != 0 {
		goto m
	}
a:
	q = 19697544
f:
	m.G0 = b + 112
	return q
m:
	E = 0
	O = Fn7657(m, b, l1, p, l2)
	a = m.M
	if O < E {
		q = E
		goto f
	}
	F = Fn9540(m, b)
	a = m.M
	if -1 < F {
		goto n
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, Q, 16876201)
	a = m.M
	H = P
o:
	q = H
	goto f
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19898828 {
		goto p
	}
	x = 19898828
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto q
	}
	k = i
r:
	if k != x {
		goto s
	}
	o = 1
g:
	if o == 0 {
		goto a
	}
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if N == 0 {
		goto a
	}
	D = 20
	goto l
b:
	h = g
	goto d
i:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if u < 1 {
		g = t
		goto b
	}
	f = d + 16
	v = u
t:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J == r {
		goto u
	}
	w = v + -1
	if w == 0 {
		g = t
		goto b
	}
	f = f + 4
	v = w
	goto t
v:
	g = 0
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if s != 0 {
		e = s
		goto j
	}
	goto v
u:
	h = 1
	goto d
c:
	o = n
	goto g
q:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if A < 1 {
		n = z
		goto c
	}
	l = j + 16
	B = A
w:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L == x {
		goto x
	}
	C = B + -1
	if C == 0 {
		n = z
		goto c
	}
	l = l + 4
	B = C
	goto w
y:
	n = 0
	goto c
s:
	y = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if y != 0 {
		k = y
		goto r
	}
	goto y
x:
	o = 1
	goto g
n:
	G = 0
	R = Fn3308(m, b, F, 1, G, G)
	a = m.M
	H = R
	goto o
}
func Fn7682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, d, X, r, x, e, y, Y, z, h, A, c, Z, i, B, C int32
	var aa, g, ab, j, k, ac, ad, D, f, E, s, F, G, H, l, ae int32
	var af, t, I, J, K, L, N, O, u, P, ag, Q, ah, v, R, S int32
	var ai, n, T, U, o, V, w, aj, b, p, ak, al, am, q int32
	W = m.G0
	d = W - 32
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = l0 + 13
	x = 6
	if r != 0 {
	}
	e = Fn2589(m, 23)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < y {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = y + 1
f:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = x
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+22))) = uint8(Y)
	h = e
g:
	if r == 0 {
		A = h
		goto c
	}
	base.MemoryCopy(m, h+16, r, x)
	c = h
h:
	if c != 0 {
		goto i
	}
	o = 0
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	V = 17018061
	w = 0
	aj = m.G0
	b = aj - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	p = Fn5126(m, V, w)
	a = m.M
	if p < w {
		q = w
		goto b
	}
	if p != 0 {
		goto j
	}
	q = 19619644
b:
	m.G0 = b + 16
	m.G0 = d + 32
	return q
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if Z == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if i != 19619644 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	B = 1
	C = 16
	aa = m.G0
	g = aa - C
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d + C
	ab = 0
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	if k == ab {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99]))) = ad + -1
	Fn2386(m, k)
	a = m.M
	f = k
n:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	E = B
	s = f + 16
	F = 0
o:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G + 4
	H = 1
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	if F&H != 0 {
		t = H
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+85))))
	t = int32(uint32(af&64) >> 6)
p:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
q:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	J = E + -1
	if J != 0 {
		E = J
		s = s + 4
		F = t
		goto o
	}
	if t == 0 {
		v = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	u = f + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	P = f + -4
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ag&3
	Q = K + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	v = f
d:
	m.G0 = g + 16
	n = v
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		o = n
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		o = n
		goto a
	}
	Fn2323(m, c)
	a = m.M
	o = n
	goto a
c:
	c = A
	goto h
e:
	z = Fn4493(m)
	a = m.M
	if z != 0 {
		h = z
		goto g
	}
	A = 0
	goto c
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
s:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
t:
	ai = Fn2800(m, c, i)
	a = m.M
	n = ai
	goto r
u:
	v = 0
	goto d
m:
	D = Fn4590(m, 19637168, B)
	a = m.M
	if D != 0 {
		f = D
		goto n
	}
	goto u
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if p == 1 {
		al = Fn5127(m, b+8, b+4)
		a = m.M
		q = al
		goto b
	}
	am = Fn5128(m, b+8, b+4, 0, p)
	a = m.M
	q = am
	goto b
}
func Fn7728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, d, X, r, x, e, y, Y, z, h, A, c, Z, i, B, C int32
	var aa, g, ab, j, k, ac, ad, D, f, E, s, F, G, H, l, ae int32
	var af, t, I, J, K, L, N, O, u, P, ag, Q, ah, v, R, S int32
	var ai, n, T, U, o, V, w, aj, b, p, ak, al, am, q int32
	W = m.G0
	d = W - 32
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = l0 + 13
	x = 10
	if r != 0 {
	}
	e = Fn2589(m, 27)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < y {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = y + 1
f:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = x
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+26))) = uint8(Y)
	h = e
g:
	if r == 0 {
		A = h
		goto c
	}
	base.MemoryCopy(m, h+16, r, x)
	c = h
h:
	if c != 0 {
		goto i
	}
	o = 0
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	V = 17018061
	w = 0
	aj = m.G0
	b = aj - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	p = Fn5126(m, V, w)
	a = m.M
	if p < w {
		q = w
		goto b
	}
	if p != 0 {
		goto j
	}
	q = 19619644
b:
	m.G0 = b + 16
	m.G0 = d + 32
	return q
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if Z == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if i != 19619644 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	B = 1
	C = 16
	aa = m.G0
	g = aa - C
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d + C
	ab = 0
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	if k == ab {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99]))) = ad + -1
	Fn2386(m, k)
	a = m.M
	f = k
n:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	E = B
	s = f + 16
	F = 0
o:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G + 4
	H = 1
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	if F&H != 0 {
		t = H
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+85))))
	t = int32(uint32(af&64) >> 6)
p:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
q:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	J = E + -1
	if J != 0 {
		E = J
		s = s + 4
		F = t
		goto o
	}
	if t == 0 {
		v = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	u = f + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	P = f + -4
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ag&3
	Q = K + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	v = f
d:
	m.G0 = g + 16
	n = v
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		o = n
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		o = n
		goto a
	}
	Fn2323(m, c)
	a = m.M
	o = n
	goto a
c:
	c = A
	goto h
e:
	z = Fn4493(m)
	a = m.M
	if z != 0 {
		h = z
		goto g
	}
	A = 0
	goto c
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
s:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
t:
	ai = Fn2800(m, c, i)
	a = m.M
	n = ai
	goto r
u:
	v = 0
	goto d
m:
	D = Fn4590(m, 19637168, B)
	a = m.M
	if D != 0 {
		f = D
		goto n
	}
	goto u
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if p == 1 {
		al = Fn5127(m, b+8, b+4)
		a = m.M
		q = al
		goto b
	}
	am = Fn5128(m, b+8, b+4, 0, p)
	a = m.M
	q = am
	goto b
}
func Fn7740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, t, g, h, u, v, w, i, x, N, y, j, k, z, l int32
	var b, n, A, o, p, B, C, D, q, E, O, F, r, s, G, H int32
	var P, Q, I, R, S, J, T, U, c, K, L, d int32
	e = 19620436
	if uint32(l2+-4) < 4294967294 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 19900944 {
		goto g
	}
	t = 19900944
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto h
	}
	h = f
i:
	if h != t {
		goto j
	}
	k = 1
d:
	if k == 0 {
		d = e
		goto a
	}
g:
	z = 8
	l = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	b = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if n == 19897088 {
		goto k
	}
	A = 19897088
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto l
	}
	p = n
m:
	if p != A {
		goto n
	}
	s = 1
e:
	if s == 0 {
		d = e
		goto a
	}
k:
	G = 0
	H = 12
	P = *(*int32)(unsafe.Add(a, uint32(l+H)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+H)))
	if P != Q {
		c = G
		goto f
	}
	I = 16
	R = *(*int32)(unsafe.Add(a, uint32(l+I)))
	S = *(*int32)(unsafe.Add(a, uint32(b+I)))
	if R != S {
		c = G
		goto f
	}
	J = 20
	T = *(*int32)(unsafe.Add(a, uint32(l+J)))
	U = *(*int32)(unsafe.Add(a, uint32(b+J)))
	c = base.B2i32(T == U)
f:
	if l2 != 2 {
		goto o
	}
	if c != 0 {
		goto p
	}
	K = 19571624
q:
	return K
a:
	return d
b:
	k = j
	goto d
h:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if w < 1 {
		j = v
		goto b
	}
	i = g + 16
	x = w
r:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N == t {
		goto s
	}
	y = x + -1
	if y == 0 {
		j = v
		goto b
	}
	i = i + 4
	x = y
	goto r
t:
	j = 0
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if u != 0 {
		h = u
		goto i
	}
	goto t
s:
	k = 1
	goto d
c:
	s = r
	goto e
l:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if D < 1 {
		r = C
		goto c
	}
	q = o + 16
	E = D
u:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if O == A {
		goto v
	}
	F = E + -1
	if F == 0 {
		r = C
		goto c
	}
	q = q + 4
	E = F
	goto u
w:
	r = 0
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if B != 0 {
		p = B
		goto m
	}
	goto w
v:
	s = 1
	goto e
o:
	if c != 0 {
		goto x
	}
	L = 19571608
y:
	d = L
	goto a
p:
	K = 19571608
	goto q
x:
	L = 19571624
	goto y
}
func Fn7802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, g, p, G, h, H, I, J, c, K, L, N, q, O, b, P int32
	var i, Q, j, R, r, k, S, l, d, s, t, u, v, n, w, x int32
	var y, o, z, A, T, e, B, U, V, W, X, C, Y, Z, aa, ab int32
	var ac, D, E, f int32
	_ = O
	F = m.G0
	g = F - 16
	m.G0 = g
	if l2 == 2 {
		goto d
	}
	p = 2
	G = Fn4626(m, 16838020, l2, p, p)
	a = m.M
	if G != 0 {
		goto d
	}
	f = 0
c:
	m.G0 = g + 16
	return f
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(h+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&16 != 0 {
		goto e
	}
	J = m.G0
	c = J - 16
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 19619644 {
		goto f
	}
	q = 16896318
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(c))) = 16838020
	O = Fn4454(m, K, 16823403, c)
	a = m.M
	m.G0 = c + 16
	f = 0
	goto c
e:
	b = Fn3380(m, h, g+12)
	a = m.M
	if b != 0 {
		goto h
	}
	f = 0
	goto c
f:
	L = *(*int32)(unsafe.Add(a, uint32(h+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	q = N
	goto g
h:
	if b&3 == 0 {
		d = b
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if P != 0 {
		goto i
	}
	B = b - b
j:
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B != U {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, W, 16842662)
		a = m.M
		f = V
		goto c
	}
	X = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Y = *(*int32)(unsafe.Add(a, _consts[20]))
	Z = Fn2373(m, C)
	a = m.M
	if Z != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aa, 16904273)
	a = m.M
	D = -1
l:
	if D != 0 {
		goto m
	}
	E = 19619644
n:
	f = E
	goto c
b:
	B = e - b
	goto j
a:
	s = d + -5
	t = d + -4
o:
	u = 4
	v = s + u
	n = t + u
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = n
		goto o
	}
	y = v
	o = n
p:
	z = 1
	A = y + z
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if T != 0 {
		y = A
		o = o + z
		goto p
	}
	e = A
	goto b
i:
	i = b + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Q == 0 {
		e = i
		goto b
	}
	j = b + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if R == 0 {
		e = j
		goto b
	}
	r = 3
	k = b + r
	if k&r == 0 {
		d = k
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if S == 0 {
		e = k
		goto b
	}
	l = b + 4
	if l&3 != 0 {
		e = l
		goto b
	}
	d = l
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[129])))
	ac = Fn2031(m, ab, b, C)
	a = m.M
	D = ac
	goto l
m:
	E = X
	goto n
}
func Fn7851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, x, b, e, l, p, q, r, s, t, n, y, c, h, z, A int32
	var B, i, u, v, w, o, C, d, j, D, E, F, k, f int32
	g = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	e = Fn2953(m, l0, g)
	a = m.M
	if e == 0 {
		f = g
	} else {
		l = Fn591(m, l0)
		a = m.M
		if l != 0 {
			r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			s = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			if -1 < s {
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
				u = 16964257
				v = 16
				w = b + v
				o = 0
				C = m.G0
				d = C - v
				m.G0 = d
				*(*int32)(unsafe.Add(a, uint32(d))) = w
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
				*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
				j = Fn5126(m, u, o)
				a = m.M
				if j < o {
					k = o
				} else {
					if j != 0 {
						D = *(*int32)(unsafe.Add(a, uint32(d)+12))
						*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
						if j != 1 {
							F = Fn5128(m, d+8, d+4, 0, j)
							a = m.M
							k = F
						} else {
							E = Fn5127(m, d+8, d+4)
							a = m.M
							k = E
						}
					} else {
						k = 19619644
					}
				}
				m.G0 = d + 16
				f = k
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
				*(*int32)(unsafe.Add(a, uint32(b))) = r
				t = 16964266
				n = 0
				y = m.G0
				c = y - 16
				m.G0 = c
				*(*int32)(unsafe.Add(a, uint32(c))) = b
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
				h = Fn5126(m, t, n)
				a = m.M
				if h < n {
					i = n
				} else {
					if h != 0 {
						z = *(*int32)(unsafe.Add(a, uint32(c)+12))
						*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
						if h != 1 {
							B = Fn5128(m, c+8, c+4, 0, h)
							a = m.M
							i = B
						} else {
							A = Fn5127(m, c+8, c+4)
							a = m.M
							i = A
						}
					} else {
						i = 19619644
					}
				}
				m.G0 = c + 16
				f = i
			}
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < p {
				f = g
			} else {
				q = p + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = q
				if q != 0 {
					f = g
				} else {
					Fn2323(m, e)
					a = m.M
					f = g
				}
			}
		}
	}
	m.G0 = b + 32
	return f
}
func Fn7869(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, p, c, q, d, e, f, g, h, i, j, k, b, r, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	o = *(*int32)(unsafe.Add(a, uint32(n+28)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if o == p {
		d = l0 + 24
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		if e != 0 {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = f
			g = l0 + 12
			h = *(*int32)(unsafe.Add(a, uint32(g)))
			i = 1
			j = h + i
			*(*int32)(unsafe.Add(a, uint32(g))) = j
			k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			b = *(*int32)(unsafe.Add(a, uint32(k+h<<2+4)))
			if f < i {
			} else {
				if j != 64 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
					r = *(*int32)(unsafe.Add(a, uint32(k+260)))
					*(*int32)(unsafe.Add(a, uint32(l0+8))) = r
				}
			}
			l = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < l {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
			}
			return b
		}
		return 0
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = c
	q = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn4467(m, q, 16860992)
	a = m.M
	return c
}
func Fn7873(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, n, o, d, p, e, f, g, h, i, j, b, q, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		n = *(*int32)(unsafe.Add(a, uint32(l+28)))
		o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if n == o {
			e = -1
			f = c + e
			*(*int32)(unsafe.Add(a, uint32(l0+24))) = f
			g = l0 + 12
			h = *(*int32)(unsafe.Add(a, uint32(g)))
			i = h + e
			*(*int32)(unsafe.Add(a, uint32(g))) = i
			j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			b = *(*int32)(unsafe.Add(a, uint32(j+h<<2+4)))
			if f < 1 {
			} else {
				if -1 < i {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0+12))) = 63
					q = *(*int32)(unsafe.Add(a, uint32(j)))
					*(*int32)(unsafe.Add(a, uint32(l0+8))) = q
				}
			}
			k = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < k {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
			}
			return b
		}
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0+24))) = d
		p = *(*int32)(unsafe.Add(a, _consts[90]))
		Fn4467(m, p, 16860992)
		a = m.M
		return d
	}
	return 0
}
func Fn7892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, A, g, B, C, d, D, E, F, h, n, G, o, H, p, i int32
	var I, J, K, q, b, j, L, r, s, e, t, u, f, v, w, x int32
	var N, y, c, z, k int32
	l = 2
	if uint32(l2+-1) < uint32(l) {
		goto e
	}
	A = Fn4626(m, 16880390, l2, 1, 2)
	a = m.M
	if A == 0 {
		return 0
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		i = l
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = m.G0
	d = C - 16
	m.G0 = d
	D = Fn1789(m, B, d+12)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		h = D
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, F, 16788227)
	a = m.M
	h = -1
f:
	m.G0 = d + 16
	if h != -1 {
		i = h
		goto a
	}
	n = 0
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if o == n {
		p = n
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = H
g:
	if p == 0 {
		i = -1
		goto a
	}
	return 0
a:
	if g == 0 {
		goto h
	}
	if g != 19619644 {
		c = g
		goto i
	}
h:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[224])))
	if K == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, _consts[226]))
	b = Fn3310(m, 16930621)
	a = m.M
	if b != 0 {
		goto k
	}
	x = -1
l:
	if x != 0 {
		k = I
		goto c
	}
j:
	N = *(*int32)(unsafe.Add(a, _consts[225]))
	if N != 0 {
		goto m
	}
	y = 50584
n:
	c = 19665168 + y
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	k = c
c:
	return k
k:
	j = 0
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	if q != 0 {
		goto o
	}
	r = L
p:
	s = 0
	e = Fn3700(m, b, r, i, s, s)
	a = m.M
	if e != 0 {
		goto q
	}
	f = -1
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	x = f
	goto l
q:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		f = j
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		f = j
		goto b
	}
	Fn2323(m, e)
	a = m.M
	f = j
	goto b
o:
	r = q
	goto p
m:
	y = 32700
	goto n
}
func Fn7961(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, Z, aa, A, G, n, e, o, f, H, ab, p, I, J, q, ac int32
	var r, K, L, s, ad, t, N, O, u, ae, P, g, c, d, af, w int32
	var B, ag, Q, R, S, C, D, x, j, k, y, T, ah, U, E, V int32
	var b, ai, aj, W, ak, al, am, an, ao, i, X, ap, Y, v, F, l int32
	var z int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h == 0 {
		Z = 0
		aa = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, aa, 16996673)
		a = m.M
		return Z
	}
	A = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if G <= n {
		z = A
		goto d
	}
	e = G - n
	if e == 0 {
		z = A
		goto d
	}
	o = h + n
	f = o + 16
	H = 0
	if f&3 == H {
		goto h
	}
	if e == 0 {
		goto h
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ab != 10 {
		goto j
	}
	j = f
	k = e
b:
	y = j
	T = k
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ah != 10 {
		goto l
	}
	E = y
m:
	if E == 0 {
		b = e
		goto n
	}
	V = E - f + 1
	if V == 0 {
		z = A
		goto d
	}
	b = V
n:
	if n != 0 {
		goto e
	}
	if b < 2 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if b != ai {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aj != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W <= 1073741823 {
		goto o
	}
	return h
d:
	return z
f:
	E = 0
	goto m
a:
	if g == 0 {
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if af == 10 {
		D = c
		x = d
		goto i
	}
	if uint32(d) < 4 {
		D = c
		x = d
		goto i
	}
	w = c
	B = d
p:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = ag ^ 168430090
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		j = w
		k = B
		goto b
	}
	S = w + 4
	C = B + -4
	if 3 < uint32(C) {
		w = S
		B = C
		goto p
	}
	D = S
	x = C
i:
	if x == 0 {
		goto f
	}
	j = D
	k = x
	goto b
h:
	g = base.B2i32(e != H)
	c = f
	d = e
	goto a
j:
	p = e + -1
	I = 0
	J = base.B2i32(p != I)
	q = o + 17
	if q&3 == I {
		g = J
		c = q
		d = p
		goto a
	}
	if p == 0 {
		g = J
		c = q
		d = p
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ac == 10 {
		j = q
		k = p
		goto b
	}
	r = e + -2
	K = 0
	L = base.B2i32(r != K)
	s = o + 18
	if s&3 == K {
		g = L
		c = s
		d = r
		goto a
	}
	if r == 0 {
		g = L
		c = s
		d = r
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ad == 10 {
		j = s
		k = r
		goto b
	}
	t = e + -3
	N = 0
	O = base.B2i32(t != N)
	u = o + 19
	if u&3 == N {
		g = O
		c = u
		d = t
		goto a
	}
	if t == 0 {
		g = O
		c = u
		d = t
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ae == 10 {
		j = u
		k = t
		goto b
	}
	P = e + -4
	g = base.B2i32(P != 0)
	c = o + 20
	d = P
	goto a
l:
	U = T + -1
	if U != 0 {
		y = y + 1
		T = U
		goto k
	}
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b + n
	if -1 < b {
		goto q
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, al, 16883995)
	a = m.M
	l = ak
c:
	z = l
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	return h
q:
	if f == 0 {
		goto r
	}
	if b == 1 {
		am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		l = am*24 + 19690980
		goto c
	}
r:
	if b == 0 {
		l = 19690960
		goto c
	}
	if !(uint32(b) < 2147483631) {
		an = 0
		ao = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, ao, 16905618)
		a = m.M
		l = an
		goto c
	}
	i = Fn2589(m, b+17)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19575216
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < X {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = X + 1
t:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = b
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(i+b+16))) = uint8(ap)
	v = i
u:
	if f == 0 {
		F = v
		goto g
	}
	if b == 0 {
		F = v
		goto g
	}
	base.MemoryCopy(m, v+16, f, b)
	l = v
	goto c
g:
	l = F
	goto c
s:
	Y = Fn4493(m)
	a = m.M
	if Y != 0 {
		v = Y
		goto u
	}
	F = 0
	goto g
}
func Fn8033(m *base.Module, l0 int32) int64 {
	a := m.M
	var v, c, w, d, j, x, g, e, k, y, z, A, B, C, D, E int32
	var l, n, o, p, q, F, r, G, s, H, I int32
	var t, u, f, b, i, h int64
	_, _ = E, I
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	d = Fn920(m, 19722660, c+12, -2147483647, 0)
	a = m.M
	if d != 0 {
		goto f
	}
	h = -1
a:
	m.G0 = c + 16
	return h
f:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	x = m.G0
	g = x - 16
	m.G0 = g
	e = Fn509(m, d)
	a = m.M
	if e != 0 {
		goto g
	}
	b = -1
b:
	m.G0 = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	i = -1
	if i < b {
		goto h
	}
	q = 0
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if r == q {
		s = q
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = G
i:
	if s != 0 {
		h = i
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = b
	H = *(*int32)(unsafe.Add(a, _consts[200]))
	I = Fn4454(m, H, 16922022, c)
	a = m.M
	h = i
	goto a
g:
	t = Fn1813(m, e)
	a = m.M
	if t != -1 {
		f = t
		goto e
	}
	k = Fn4469(m)
	a = m.M
	if k == 0 {
		goto c
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = Fn4470(m, k, z)
	a = m.M
	if A == y {
		goto c
	}
	Fn4479(m)
	a = m.M
	if j != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if B&3 == 2 {
		goto k
	}
	u = 9223372036854775807
l:
	f = u
e:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		b = f
		goto b
	}
	Fn2323(m, e)
	a = m.M
	b = f
	goto b
c:
	f = -1
	goto e
j:
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	E = Fn4454(m, j, 16846618, g)
	a = m.M
	goto c
k:
	u = int64(-9223372036854775807 - 1)
	goto l
h:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = b
	h = b
	goto a
}
func Fn8034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, J, K, u, L, N, c, O, d, P, v, w, Q, R, S, T int32
	var U, V, h, i, W, X, e, Y, x, j, o, y, z, p, k, q int32
	var f, A int32
	var l, r, g, Z, B, aa, C, D, ab, n, E, F, b, G, H, s int64
	var I int64
	_, _ = S, Y
	t = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t < J {
		goto e
	}
	K = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if L == K {
		goto f
	}
	Fn4467(m, u, 16930740)
	a = m.M
	return 0
e:
	N = m.G0
	c = N - 16
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	d = Fn920(m, 19722660, c+12, -2147483647, 0)
	a = m.M
	if d != 0 {
		goto g
	}
	g = -1
b:
	m.G0 = c + 16
	if g == -1 {
		A = t
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if T == 0 {
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if Z != -1 {
		goto j
	}
i:
	B = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if U == 0 {
		n = B
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if aa == -1 {
		n = B
		goto c
	}
j:
	C = 0
	D = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if D < C {
		n = C
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	n = ab - D
c:
	E = n + g
	F = 0
	if F < E {
		goto k
	}
	b = F
l:
	if 1029 < uint64(b+5) {
		goto m
	}
	f = base.I32_wrap_i64(b)<<4 + 19674560
a:
	A = f
h:
	return A
f:
	Fn4467(m, u, 16798682)
	a = m.M
	return 0
g:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn7886(m, d, P)
	a = m.M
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
	r = -1
	if r < l {
		goto n
	}
	Q = Fn4469(m)
	a = m.M
	if Q != 0 {
		g = r
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	R = *(*int32)(unsafe.Add(a, _consts[200]))
	S = Fn4454(m, R, 16922022, c)
	a = m.M
	g = r
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = l
	g = l
	goto b
k:
	b = E
	goto l
m:
	if 2147483646 < uint64(b+1073741823) {
		goto o
	}
	V = 0
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	if i == V {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40]))) = X + -1
	Fn2386(m, i)
	a = m.M
	j = i
q:
	o = base.I32_wrap_i64(b)
	y = o >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = o ^ y - y
	z = 8
	*(*int32)(unsafe.Add(a, uint32(j+z))) = int32(uint32(o)>>30)&2 | z
	f = j
	goto a
o:
	G = b >> 63
	H = b ^ G - G
	if uint64(H) < 1152921504606846976 {
		goto r
	}
	p = 3
s:
	k = Fn1781(m, p)
	a = m.M
	if k != 0 {
		goto t
	}
	f = 0
	goto a
p:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		Y = Fn4493(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	x = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < x {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = x + 1
u:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = p<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	q = k + 12
	s = H
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = base.I32_wrap_i64(s) & 1073741823
	I = int64(uint64(s) >> 30)
	if I != 0 {
		q = q + 4
		s = I
		goto v
	}
	f = k
	goto a
r:
	p = 2
	goto s
}
func Fn8096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, b, e, g, l, h, f, i, j, d int32
	k = m.G0
	c = k - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		f = Fn920(m, l1, c+8, -2147483646, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			d = f
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				d = f
			} else {
				Fn2323(m, b)
				a = m.M
				d = f
			}
		}
	} else {
		e = 0
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e < l {
			Fn4467(m, g, 16930704)
			a = m.M
			d = e
		} else {
			Fn4467(m, g, 16798682)
			a = m.M
			d = e
		}
	}
	m.G0 = c + 16
	return d
}
func Fn8097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, d, e, h, i, f, c, r, j, s, k, l, g, n, o int32
	var p int32
	b = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	e = Fn920(m, 19712252, d+12, -2147483647, b)
	a = m.M
	if e != 0 {
		goto d
	}
	f = -1
a:
	m.G0 = d + 16
	if f < 0 {
		p = b
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c != 0 {
		goto e
	}
	r = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r < s {
		goto f
	}
	Fn4467(m, j, 16798682)
	a = m.M
	return 0
c:
	return p
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		f = b
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i != 0 {
		f = b
		goto a
	}
	Fn2323(m, e)
	a = m.M
	f = b
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		g = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l == 0 {
		goto b
	}
	g = l
g:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 1
	p = c
	goto c
f:
	Fn4467(m, j, 16930704)
	a = m.M
	return 0
}
func Fn8104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, e, g, l, h, f, i, j, c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		f = Fn920(m, l1, d+12, -2147483647, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			c = f
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				c = f
			} else {
				Fn2323(m, b)
				a = m.M
				c = f
			}
		}
	} else {
		e = 0
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e < l {
			Fn4467(m, g, 16930704)
			a = m.M
			c = e
		} else {
			Fn4467(m, g, 16798682)
			a = m.M
			c = e
		}
	}
	m.G0 = d + 16
	return c
}
func Fn8109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, e, g, l, h, f, i, j, c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		f = Fn920(m, 19711984, d+12, -2147483647, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			c = f
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				c = f
			} else {
				Fn2323(m, b)
				a = m.M
				c = f
			}
		}
	} else {
		e = 0
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e < l {
			Fn4467(m, g, 16930704)
			a = m.M
			c = e
		} else {
			Fn4467(m, g, 16798682)
			a = m.M
			c = e
		}
	}
	m.G0 = d + 16
	return c
}
func Fn8110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, e, g, l, h, f, i, j, c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		f = Fn920(m, 19720720, d+12, -2147483647, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			c = f
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				c = f
			} else {
				Fn2323(m, b)
				a = m.M
				c = f
			}
		}
	} else {
		e = 0
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e < l {
			Fn4467(m, g, 16930704)
			a = m.M
			c = e
		} else {
			Fn4467(m, g, 16798682)
			a = m.M
			c = e
		}
	}
	m.G0 = d + 16
	return c
}
func Fn8111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, e, g, l, h, f, i, j, c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		f = Fn920(m, 19719576, d+12, -2147483647, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			c = f
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				c = f
			} else {
				Fn2323(m, b)
				a = m.M
				c = f
			}
		}
	} else {
		e = 0
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e < l {
			Fn4467(m, g, 16930704)
			a = m.M
			c = e
		} else {
			Fn4467(m, g, 16798682)
			a = m.M
			c = e
		}
	}
	m.G0 = d + 16
	return c
}
func Fn8112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, e, g, l, h, f, i, j, c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		f = Fn920(m, 19724220, d+12, -2147483647, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			c = f
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				c = f
			} else {
				Fn2323(m, b)
				a = m.M
				c = f
			}
		}
	} else {
		e = 0
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e < l {
			Fn4467(m, g, 16930704)
			a = m.M
			c = e
		} else {
			Fn4467(m, g, 16798682)
			a = m.M
			c = e
		}
	}
	m.G0 = d + 16
	return c
}
func Fn8113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, e, g, l, h, f, i, j, c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		f = Fn920(m, 19714560, d+12, -2147483647, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			c = f
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				c = f
			} else {
				Fn2323(m, b)
				a = m.M
				c = f
			}
		}
	} else {
		e = 0
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e < l {
			Fn4467(m, g, 16930704)
			a = m.M
			c = e
		} else {
			Fn4467(m, g, 16798682)
			a = m.M
			c = e
		}
	}
	m.G0 = d + 16
	return c
}
func Fn8115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, g, n, c, h, e, i, j, d int32
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if l1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19674560
		g = 0
		n = Fn920(m, 19721116, b+8, -2147483646, g)
		a = m.M
		c = n
		h = g
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		l = Fn920(m, 19720188, b+4, -2147483647, 0)
		a = m.M
		c = l
		h = 1
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(h)
	if c != 0 {
		e = 0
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
	m.G0 = b + 16
	return d
}
func Fn8116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, g, h, l, e, f, i, j, n, o, d int32
	var p, q int64
	k = m.G0
	b = k - 32
	m.G0 = b
	c = Fn577(m, l1)
	a = m.M
	if c != 0 {
		g = -1
		h = 1
		l = Fn1805(m, c, b, 21, h, 0, h)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(c)))
		if g < l {
			if 1073741823 < e {
			} else {
				j = e + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = j
				if j != 0 {
				} else {
					Fn2323(m, c)
					a = m.M
				}
			}
			p = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(l0))) = p
			n = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
			q = *(*int64)(unsafe.Add(a, uint32(b)+12))
			*(*int64)(unsafe.Add(a, uint32(l0+12))) = q
			o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
			*(*uint8)(unsafe.Add(a, uint32(l0+20))) = uint8(o)
			d = 0
		} else {
			if 1073741823 < e {
				d = g
			} else {
				f = -1
				i = e + f
				*(*int32)(unsafe.Add(a, uint32(c))) = i
				if i != 0 {
					d = f
				} else {
					Fn2323(m, c)
					a = m.M
					d = f
				}
			}
		}
	} else {
		d = -1
	}
	m.G0 = b + 32
	return d
}
func Fn8143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, j, h, k, l, n, i int32
	_ = l
	b = l1 + 1
	if b < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(d)>>1)) <= uint32(b) {
		goto c
	}
	c = l1 + 2
b:
	if 1073741823 < uint32(c) {
		goto a
	}
	g = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	h = Fn2581(m, j, c<<2)
	a = m.M
	if h != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = Fn1228(m, k)
	a = m.M
e:
	i = -1
f:
	return i
a:
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, n, 16905793)
	a = m.M
	goto e
c:
	if uint32(b) < uint32(d) {
		i = 0
		goto f
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(d), float64(1.125)), base.F64_convert_i32_u(b)) != 0 {
		goto g
	}
	e = 3
	if uint32(b) < 9 {
		goto h
	}
	f = 6
i:
	c = int32(uint32(b)>>(uint(e)%32)) + b + f
	goto b
g:
	c = l1 + 2
	goto b
h:
	f = e
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c
	return 0
}
func Fn8152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, w, g, x, y, o, z, A, B, C, D, E, F, G, b, p int32
	var H, I, h, i, J, K, d, L, q, j, r, s, c, N, t, u int32
	var k, l, v, e, f int32
	_, _, _ = D, L, N
	n = 0
	w = m.G0
	g = w - 16
	m.G0 = g
	x = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if n < x {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, y, 16798682)
	a = m.M
	f = n
a:
	m.G0 = g + 16
	return f
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if z&16 == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(o+12)))
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[0]))
		D = Fn4454(m, C, 17026496, g)
		a = m.M
		f = B
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if E != 0 {
		F = 0
		G = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, G, 16902160)
		a = m.M
		f = F
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if b < 1 {
		goto d
	}
	p = 0
	H = Fn8141(m, l0, l1)
	a = m.M
	if H < p {
		f = p
		goto a
	}
d:
	if 1029 < uint32(b+5) {
		goto e
	}
	e = b<<4 + 19674560
b:
	f = e
	goto a
e:
	if 2147483646 < uint32(b+1073741823) {
		goto f
	}
	I = 0
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	if i == I {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40]))) = K + -1
	Fn2386(m, i)
	a = m.M
	j = i
h:
	r = b >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b ^ r - r
	s = 8
	*(*int32)(unsafe.Add(a, uint32(j+s))) = int32(uint32(b)>>30)&2 | s
	e = j
	goto b
f:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto i
	}
	N = Fn4493(m)
	a = m.M
	e = 0
	goto b
g:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		L = Fn4493(m)
		a = m.M
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	q = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = q + 1
j:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	j = d
	goto h
i:
	t = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	u = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < u {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = u + 1
k:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	k = c + 12
	l = b ^ t - t
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = l & 1073741823
	v = int32(uint32(l) >> 30)
	if v != 0 {
		k = k + 4
		l = v
		goto l
	}
	e = c
	goto b
}
func Fn8180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, y, c, z, g, A, o, p, h, q, r, B, i, C, s, D int32
	var E, F, G, j, H, t, u, I, J, K, d, v, L, N, O, P int32
	var Q, e, b, k, R, f, w, x, l int32
	_, _ = G, Q
	n = 19911964
	y = m.G0
	c = y - 16
	m.G0 = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if z&2 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if g == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if A == n {
		j = g
		goto e
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	p = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if p < 2 {
		goto d
	}
	h = o + 20
	q = p + -1
i:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if B&2 == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(r+448)))
	if i == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if C == n {
		j = i
		goto e
	}
f:
	s = q + -1
	if s != 0 {
		h = h + 4
		q = s
		goto i
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = Fn4454(m, F, 16899538, c)
	a = m.M
	j = E
e:
	m.G0 = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(j+12)))
	t = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if l0 == t {
		goto j
	}
	if l2 == 0 {
		goto a
	}
	u = 148
	I = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	J = *(*int32)(unsafe.Add(a, uint32(t+u)))
	if I == J {
		goto g
	}
a:
	b = Fn591(m, l1)
	a = m.M
	if b != 0 {
		goto k
	}
	return 0
g:
	K = m.G0
	d = K - 16
	m.G0 = d
	v = 1
	if l2 == 0 {
		e = v
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if L == 19611248 {
		goto l
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	e = 0
b:
	m.G0 = d + 16
	if e != 0 {
		goto a
	}
	return 0
j:
	if l2 == 0 {
		goto a
	}
	goto g
l:
	N = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if N == 0 {
		e = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16864197
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = Fn4454(m, P, 16804505, d)
	a = m.M
	e = O
	goto b
k:
	k = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	f = m.T0[R].(func(*base.Module, int32, int32) int32)(m, l0, k)
	a = m.M
	if f != 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		l = k
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		l = k
		goto c
	}
	Fn2323(m, b)
	a = m.M
	return 0
c:
	return l
m:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = b
	l = f
	goto c
}
func Fn8182(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, z, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		i = s & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t&3 | i
		u = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = u
		v = *(*int32)(unsafe.Add(a, _consts[20]))
		k = v + 3824
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
	} else {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn2582(m, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
	} else {
		r = q + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = r
		if r != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8196(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, z, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		i = s & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t&3 | i
		u = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = u
		v = *(*int32)(unsafe.Add(a, _consts[20]))
		k = v + 3824
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
	} else {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn2582(m, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
	} else {
		r = q + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = r
		if r != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn8229(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, z, A, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		i = s & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t&3 | i
		u = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = u
		v = *(*int32)(unsafe.Add(a, _consts[20]))
		k = v + 3824
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
	} else {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn2582(m, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn2582(m, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[A].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
	} else {
		r = q + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = r
		if r != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8234(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, z, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		i = s & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t&3 | i
		u = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = u
		v = *(*int32)(unsafe.Add(a, _consts[20]))
		k = v + 3824
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
	} else {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn2582(m, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
	} else {
		r = q + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = r
		if r != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, c, k, l, n, o, s, d, p, q, r int32
	var b int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 0 {
		goto b
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == 0 {
		goto c
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
c:
	i = l0 + 12
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j < 1 {
		goto d
	}
	c = l0 + 24
	k = j
	l = 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		d = k
		goto f
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	d = s
f:
	p = l + 1
	if p < d {
		c = c + 4
		k = d
		l = p
		goto e
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if q == 0 {
		goto g
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
g:
	b = 0
a:
	return b
}
func Fn8284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, f, G, c, H, l, n, I, J, K, L, o, N, O, P, d int32
	var p, Q, R, q, S, T, r, s, U, t, u, g, h, i, v, w int32
	var x, y, z, j, A, B, V, W, C, b, D, E, F, e int32
	_ = L
	k = 19620436
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = m.G0
	c = G - 16
	m.G0 = c
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if H&2 != 0 {
		goto d
	}
	n = 16893528
e:
	I = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = Fn4454(m, K, n, c)
	a = m.M
	o = J
f:
	m.G0 = c + 16
	if uint32(l2+-4) < 4294967294 {
		e = k
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, uint32(o+12)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if N != P {
		e = k
		goto b
	}
	if l0 != l1 {
		goto g
	}
	E = base.B2i32(l2 == 2)
h:
	if E != 0 {
		goto i
	}
	F = 19571624
j:
	e = F
b:
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(f+448)))
	if l != 0 {
		o = l
		goto f
	}
	n = 16899772
	goto e
g:
	d = 0
	p = 28
	Q = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	R = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	if Q != R {
		b = d
		goto a
	}
	q = 36
	S = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	T = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	if S != T {
		b = d
		goto a
	}
	r = 40
	s = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	if s != U {
		b = d
		goto a
	}
	t = 44
	u = s << 2
	g = 0
	if u == g {
		j = g
		goto c
	}
	h = l0 + t
	i = l1 + t
	v = u
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if w != x {
		goto l
	}
	y = 1
	z = v + -1
	if z != 0 {
		h = h + y
		i = i + y
		v = z
		goto k
	}
	j = g
c:
	if j != 0 {
		b = d
		goto a
	}
	A = 0
	B = 24
	V = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	W = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	C = Fn2344(m, V, W, 2)
	a = m.M
	if C < A {
		e = A
		goto b
	}
	b = C
a:
	if l2 == 3 {
		goto m
	}
	D = b
n:
	E = D
	goto h
l:
	j = w - x
	goto c
m:
	D = base.B2i32(b == 0)
	goto n
i:
	F = 19571608
	goto j
}
func Fn8371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, E, F, G, n, H, e, I, J, K, o, p, L, q, r int32
	var s, N, t, O, u, P, v, Q, h, w, R, i, j, x, S, k int32
	var b, f, T, y, z, d, c, U, A, l int32
	var V, B, g int64
	_, _, _ = S, T, U
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&1 == 0 {
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, F, 16845860)
		a = m.M
		return E
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	if l1 != 0 {
		goto e
	}
	Fn4503(m, 16937622, 1635)
	a = m.M
	g = -1
a:
	m.G0 = e + 16
	t = 0
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if u == t {
		v = t
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = P
f:
	if v != 0 {
		l = n
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(G+20)))
	h = Fn8357(m, Q)
	a = m.M
	if h == 0 {
		l = n
		goto b
	}
	w = h + 8
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	i = R + 36
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j != 0 {
		goto g
	}
	x = 1
h:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(x)
	if j != 0 {
		S = Fn5057(m, i, -1, 1)
		a = m.M
	}
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(k+32))) = 3
	*(*int64)(unsafe.Add(a, uint32(k+16))) = g
	b = k + 36
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	T = base.B2i32(f == 1)
	if f == 1 {
		goto i
	}
	y = f
j:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	if f == 1 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if z&1 == 0 {
		goto d
	}
	d = z
k:
	if d&2 == 0 {
		goto l
	}
	Fn5157(m, b, 1905, b)
	a = m.M
c:
	l = h
b:
	return l
e:
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&1 == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, K, 16928100)
		a = m.M
		g = -1
		goto a
	}
	o = 8
	p = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	if !(uint32(o) < uint32(p&-5)) {
		L = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		g = base.I64_extend_i32_u(L * (1 - p&3))
		goto a
	}
	q = 8
	r = 1
	s = 0
	N = Fn1805(m, l1, e+q, q, r, s, r)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if N < s {
		goto m
	}
	B = V
n:
	g = B
	goto a
m:
	B = -1
	goto n
g:
	x = j
	goto h
i:
	y = 0
	goto j
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto d
l:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	U = base.B2i32(c == d&255)
	if c == d&255 {
		goto p
	}
	A = c
q:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	if c == d&255 {
		goto c
	}
	if c&1 != 0 {
		d = c
		goto k
	}
	goto o
p:
	A = 0
	goto q
}
func Fn8390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, B, C, D, E, e int32
	var f, a, k, d, l, n, o, p, F, G, q, H, I, g, r, s int64
	var t, u, v, w, h, x, y, z, A, i, c, J int64
	j = -1
	f = base.I64_extend_i32_s(j) * 1000000000
	*(*int64)(unsafe.Add(b, uint32(l2))) = f
	if l0 == 0 {
		goto f
	}
	B = Fn5436(m, l2, l0, 3, 1000000000)
	b = m.M
	if B < 0 {
		e = j
		goto b
	}
f:
	a = *(*int64)(unsafe.Add(b, uint32(l2)))
	if l1 != 0 {
		goto g
	}
	if a == f {
		goto h
	}
	C = *(*int32)(unsafe.Add(b, _consts[1]))
	Fn4467(m, C, 16868781)
	b = m.M
d:
	e = -1
b:
	return e
e:
	if a == f {
		e = 0
		goto b
	}
	switch int32(3) {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	if a < 0 {
		goto l
	}
	v = 1000
	w = base.I64_div_u_s(a, v)
	c = w + base.I64_extend_i32_u(base.B2i32(a-w*v != 0))
a:
	J = *(*int64)(unsafe.Add(b, _consts[227]))
	if c <= J {
		e = 0
		goto b
	}
	E = *(*int32)(unsafe.Add(b, _consts[10]))
	Fn4467(m, E, 16905643)
	b = m.M
	goto d
h:
	*(*int64)(unsafe.Add(b, uint32(l2))) = 0
	return 0
g:
	if -1 < a {
		goto e
	}
	if a == f {
		goto e
	}
	D = *(*int32)(unsafe.Add(b, _consts[1]))
	Fn4467(m, D, 16847716)
	b = m.M
	goto d
c:
	c = i
	goto a
i:
	if a < 0 {
		goto m
	}
	I = base.I64_div_u_s(a, int64(1000))
	c = I
	goto a
j:
	if a < 0 {
		goto n
	}
	p = 1000
	F = base.I64_div_u_s(a, p)
	G = base.I64_rem_u_s(a, p)
	c = F + base.I64_extend_i32_u(base.B2i32(G != 0))
	goto a
k:
	k = 1000
	d = base.I64_div_s(a, k)
	l = a - d*k
	n = l >> 63
	o = l ^ n - n
	if 500 < uint64(o) {
		goto o
	}
	if d&1 == 0 {
		i = d
		goto c
	}
	if o != 500 {
		i = d
		goto c
	}
o:
	if !(a < 0) {
		c = d + 1
		goto a
	}
	c = d + -1
	goto a
n:
	q = 0
	H = base.I64_div_u_s(q-a, int64(1000))
	c = q - H
	goto a
m:
	g = 0
	r = g - a
	s = 1000
	t = base.I64_div_u_s(r, s)
	if r-t*s != g {
		goto p
	}
	u = g
q:
	c = u - t
	goto a
p:
	u = -1
	goto q
l:
	h = 0
	x = h - a
	y = 1000
	z = base.I64_div_u_s(x, y)
	if x-z*y != h {
		goto r
	}
	A = h
s:
	i = A - z
	goto c
r:
	A = -1
	goto s
}
func Fn8518(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, u, i, j, v, w, x, k, y, z, l, c int32
	var n, o, p, d, q, r, A, s, t int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		i = u & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		v = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = v&3 | i
		w = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = w
		x = *(*int32)(unsafe.Add(a, _consts[20]))
		k = x + 3824
		y = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = y + -1
		z = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = z & 1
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
	A = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[A].(func(*base.Module, int32))(m, l0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
	} else {
		t = s + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = t
		if t != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8531(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, c, q, S, r, f, g, T, U, s, b, t, u, v, V int32
	var w, x, y, z, A, k, B, W, C, X, d, h, l, Y, D, E int32
	var F, Z, G, H, I, i, j, aa, ab, J, e, K, L, N, O, n int32
	var P, ac, Q, ad, R int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o == 0 {
		goto e
	}
	p = o
	c = 1
f:
	q = p & 255
	if q == 0 {
		goto a
	}
	if q == 127 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	p = S
	c = c + 1
	goto f
e:
	H = 0
	I = 0
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	if j == I {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114]))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115]))) = ab + -1
	Fn2386(m, j)
	a = m.M
	e = j
h:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	n = e + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	P = e + -4
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ac&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = H
	*(*int32)(unsafe.Add(a, uint32(e+8))) = H
	Q = K + 3824
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	R = e
i:
	return R
a:
	if -1 < c {
		goto j
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	d = 0
b:
	if d == 0 {
		return 0
	}
	h = l0
	l = 0
k:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	D = Fn1784(m, Y)
	a = m.M
	if D != 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E <= 1073741823 {
		goto m
	}
	return 0
j:
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	if g == r {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = U + -1
	Fn2386(m, g)
	a = m.M
	b = g
o:
	if c != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
q:
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	B = b + -4
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | W&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	C = x + 3824
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	d = b
	goto b
c:
	d = w
	goto b
n:
	s = Fn4588(m, 19608672)
	a = m.M
	if s == 0 {
		w = r
		goto c
	}
	b = s
	goto o
p:
	t = Fn2580(m, c, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = t
	if t != 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	V = Fn4493(m)
	a = m.M
	w = V
	goto c
r:
	return d
l:
	Z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(Z+l))) = D
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if G == 127 {
		goto s
	}
	if G != 0 {
		h = h + 1
		l = l + 4
		goto k
	}
s:
	goto r
m:
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		return 0
	}
	Fn2323(m, d)
	a = m.M
	return 0
t:
	R = I
	goto i
g:
	J = Fn4588(m, 19608672)
	a = m.M
	if J == 0 {
		goto t
	}
	e = J
	goto h
}
func Fn8639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	b = 0
a:
	return b
}
func Fn8641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, f, g, n, o, c, h, p, q, r, s, d, t, i, u int32
	var j, k, v, w, x, y, z, e int32
	_ = s
	l = m.G0
	b = l - 32
	m.G0 = b
	f = l2 & 2147483647
	if f == 1 {
		goto a
	}
	g = 1
	n = Fn4626(m, 16843705, f, g, g)
	a = m.M
	if n != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = b + 32
	return e
a:
	if l3 == 0 {
		goto d
	}
	o = m.G0
	c = o - 16
	m.G0 = c
	h = 1
	if l3 == 0 {
		d = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if p == 0 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16843705
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = Fn4454(m, r, 16804549, c)
	a = m.M
	d = q
c:
	m.G0 = c + 16
	if d == 0 {
		e = 0
		goto b
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	u = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = u << 2
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, b|4, i+16, j)
e:
	k = 8
	v = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	x = *(*int32)(unsafe.Add(a, uint32(w+k)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	z = Fn920(m, v, b, x+1|-2147483648, y)
	a = m.M
	e = z
	goto b
}
func Fn8664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, f, s, j, h, c, t, g, k, u, d, v, l, n, o, b int32
	var w, i, p, q, e int32
	r = m.G0
	f = r - 16
	m.G0 = f
	if l2 == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if s == 0 {
		goto c
	}
	j = 12
	h = f + j
	c = 0
	t = m.G0
	g = t - 16
	m.G0 = g
	k = Fn5822(m, l2, g+j, h, c, c, 2)
	a = m.M
	if k == c {
		goto e
	}
	if h == 0 {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	d = c
d:
	m.G0 = g + 16
	if d != 0 {
		goto f
	}
	e = 0
a:
	m.G0 = f + 16
	return e
b:
	w = Fn2031(m, l0, l1, b)
	a = m.M
	i = base.B2i32(w == 0)
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		e = i
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		e = i
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = i
	goto a
c:
	n = 19619644
	o = *(*int32)(unsafe.Add(a, _consts[62]))
	if 1073741823 < o {
		b = n
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = o + 1
	b = n
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = Fn3305(m, d, v)
	a = m.M
	Fn2578(m, d)
	a = m.M
	if l != 0 {
		b = l
		goto b
	}
	e = 0
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = u
	goto d
}
func Fn8667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, j, b, A, k, q, R, S, r, B, s, t, T, C, U, D int32
	var d, u, E, v, e, V, l, F, W, c, X, f, G, Y, H, n int32
	var I, J, Z, w, K, L, g, N, x, aa, ab, o, O, h, i, y int32
	var ac, ad, p, z, P int32
	Q = m.G0
	j = Q - 16
	m.G0 = j
	b = l1 + 4
	Fn9261(m)
	a = m.M
	A = Fn9533(m, b, 61)
	a = m.M
	if A != b {
		goto i
	}
	u = 0
j:
	if u == 0 {
		goto f
	}
	E = 12
	v = j + E
	e = 0
	V = m.G0
	l = V - 16
	m.G0 = l
	F = Fn5822(m, u, l+E, v, e, e, 2)
	a = m.M
	if F == e {
		goto k
	}
	if v == 0 {
		c = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F
	c = e
g:
	m.G0 = l + 16
	if c == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = Fn3305(m, c, X)
	a = m.M
	if f != 0 {
		goto l
	}
	G = 0
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	H = Y + 88
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if n == G {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto b
	}
	Fn2323(m, n)
	a = m.M
b:
	Fn2578(m, c)
	a = m.M
f:
	Z = Fn2031(m, l0, l1, 19619644)
	a = m.M
	g = Z
c:
	if l2 == 0 {
		goto d
	}
	if g != 0 {
		goto d
	}
	N = Fn9533(m, b, 61)
	a = m.M
	if N == b {
		goto m
	}
	x = N - b
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b+x))))
	if aa == 0 {
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
d:
	m.G0 = j + 16
	return base.B2i32(g == 0)
l:
	Fn2578(m, c)
	a = m.M
	w = Fn2031(m, l0, l1, f)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		g = w
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		g = w
		goto c
	}
	Fn2323(m, f)
	a = m.M
	g = w
	goto c
i:
	k = 0
	q = A - b
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
	if R != 0 {
		d = k
		goto a
	}
	S = 0
	r = *(*int32)(unsafe.Add(a, _consts[228]))
	if r == S {
		d = k
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if B == 0 {
		d = k
		goto a
	}
	s = B
	t = r + 4
o:
	T = Fn9542(m, b, s, q)
	a = m.M
	if T != 0 {
		goto p
	}
	C = s + q
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if U == 61 {
		goto q
	}
p:
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if D != 0 {
		s = D
		t = t + 4
		goto o
	}
	d = k
a:
	u = d
	goto j
q:
	d = C + 1
	goto a
k:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c = W
	goto g
n:
	Fn9261(m)
	a = m.M
	ab = 0
	o = *(*int32)(unsafe.Add(a, _consts[228]))
	if o == ab {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if O == 0 {
		goto e
	}
	h = o
	i = O
	y = o
r:
	ac = Fn9542(m, b, i, x)
	a = m.M
	if ac != 0 {
		goto h
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i+x))))
	if ad != 61 {
		goto h
	}
	Fn9308(m, i, 0)
	a = m.M
	p = h
s:
	z = y + 4
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if P != 0 {
		h = p
		i = P
		y = z
		goto r
	}
	if z == p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
e:
	goto d
h:
	if y == h {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i
t:
	p = h + 4
	goto s
}
func Fn8721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, j, f, g, h, k, l, b, e, i, n, o, c int32
	d = -6
	if l2 == 0 {
		c = d
		goto a
	}
	if l3 != 56 {
		c = d
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if j&255 != 49 {
		c = d
		goto a
	}
	if l0 != 0 {
		goto b
	}
	return -2
a:
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	g = 4449
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	h = g
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 4450
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l, 1, 7120)
	a = m.M
	if b == 0 {
		return -4
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16180
	i = Fn8720(m, l0, l1)
	a = m.M
	if i == e {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[o].(func(*base.Module, int32, int32))(m, n, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = i
	goto a
}
func Fn8748(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, n, o, p, q, r, s, h, t, u int64
	var c, i, f, b, v, g, d, w, e int32
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	b = Fn9578(m, f)
	a = m.M
	if b == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if v&3 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), f)
a:
	if b == 0 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	h = base.I64_extend_i32_u(int32(4))
	g = base.I32_wrap_i64(h * h)
	d = Fn9578(m, g)
	a = m.M
	if d == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if w&3 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryFill(m, d, int32(0), g)
b:
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	e = Fn9578(m, 16)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	return e
d:
	return 0
c:
	Fn9581(m, b)
	a = m.M
	goto d
e:
	Fn9581(m, d)
	a = m.M
	goto c
	goto c
}
func Fn8758(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, l, n, o, p, q, r, s, t int64
	var d, f, g, b, u, h, c, v, w, e int32
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	b = Fn9578(m, g)
	a = m.M
	if b == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if u&3 == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), g)
a:
	if b == 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	h = base.I32_wrap_i64(base.I64_extend_i32_u(int32(5)) * base.I64_extend_i32_u(int32(4)))
	c = Fn9578(m, h)
	a = m.M
	if c == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if v&3 == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	base.MemoryFill(m, c, int32(0), h)
b:
	if c == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	s = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	e = Fn9578(m, 16)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	return e
d:
	return 0
c:
	Fn9581(m, b)
	a = m.M
	goto d
e:
	Fn9581(m, c)
	a = m.M
	goto c
	goto c
}
func Fn8762(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	d := m.M
	var e, n, f, a, o, g, h, b, i, j, c, k, l int32
	e = 0
	n = m.G0
	f = 128
	a = n - f
	m.G0 = a
	base.MemoryFill(m, a, e, f)
	if l1 == e {
	} else {
		base.MemoryCopy(m, a, l2, l1)
	}
	o = 128
	*(*uint8)(unsafe.Add(d, uint32(a+l1))) = uint8(o)
	g = l1 + -56
	if uint32(g) < 4294967231 {
		h = 120
	} else {
		h = 56
	}
	b = base.I32_wrap_i64(l0)
	i = 65280
	j = 16711680
	c = base.I32_wrap_i64(int64(uint64(l0) >> 29))
	k = 24
	l = 8
	*(*int64)(unsafe.Add(d, uint32(a+h))) = base.I64_extend_i32_u(b<<27|int32(uint32(b)>>21)&255|int32(uint32(b)>>5)&i|b<<11&j)<<32 | base.I64_extend_i32_u(c<<(uint(k)%32)|int32(uint32(c)>>(uint(k)%32))|int32(uint32(c)>>(uint(l)%32))&i|c<<(uint(l)%32)&j)
	Fn8761(m, a, l3)
	d = m.M
	if 4294967230 < uint32(g) {
	} else {
		Fn8761(m, a+64, l3)
		d = m.M
	}
	m.G0 = a + 128
	return
}
func Fn8766(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	d := m.M
	var e, n, f, a, o, g, h, b, i, j, c, k, l int32
	e = 0
	n = m.G0
	f = 128
	a = n - f
	m.G0 = a
	base.MemoryFill(m, a, e, f)
	if l1 == e {
	} else {
		base.MemoryCopy(m, a, l2, l1)
	}
	o = 128
	*(*uint8)(unsafe.Add(d, uint32(a+l1))) = uint8(o)
	g = l1 + -56
	if uint32(g) < 4294967231 {
		h = 120
	} else {
		h = 56
	}
	b = base.I32_wrap_i64(l0)
	i = 65280
	j = 16711680
	c = base.I32_wrap_i64(int64(uint64(l0) >> 29))
	k = 24
	l = 8
	*(*int64)(unsafe.Add(d, uint32(a+h))) = base.I64_extend_i32_u(b<<27|int32(uint32(b)>>21)&255|int32(uint32(b)>>5)&i|b<<11&j)<<32 | base.I64_extend_i32_u(c<<(uint(k)%32)|int32(uint32(c)>>(uint(k)%32))|int32(uint32(c)>>(uint(l)%32))&i|c<<(uint(l)%32)&j)
	Fn8761(m, a, l3)
	d = m.M
	if 4294967230 < uint32(g) {
	} else {
		Fn8761(m, a+64, l3)
		d = m.M
	}
	m.G0 = a + 128
	return
}
func Fn8787(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, h, j, k, l, n, o, p, q, r int64
	var s, c, f, d, t, g, b, u, e int32
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = base.I32_wrap_i64(base.I64_extend_i32_u(int32(128)) * base.I64_extend_i32_u(int32(1)))
	d = Fn9578(m, f)
	a = m.M
	if d == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if t&3 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	base.MemoryFill(m, d, int32(0), f)
a:
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, d, s, int32(128))
	h = base.I64_extend_i32_u(int32(8))
	g = base.I32_wrap_i64(h * h)
	b = Fn9578(m, g)
	a = m.M
	if b == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if u&3 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryFill(m, b, int32(0), g)
b:
	if b == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	e = Fn9578(m, 16)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	return e
d:
	return 0
c:
	Fn9581(m, d)
	a = m.M
	goto d
e:
	Fn9581(m, b)
	a = m.M
	goto c
	goto c
}
func Fn8838(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, l, n, f, b, o, g, c, p, h, d, q, e int32
	var r int64
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	r = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = base.I32_wrap_i64(base.I64_extend_i32_u(int32(128)) * base.I64_extend_i32_u(int32(1)))
	b = Fn9578(m, f)
	a = m.M
	if b == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if o&3 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), f)
a:
	if b == 0 {
		goto e
	}
	base.MemoryCopy(m, b, j, int32(128))
	g = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(8)))
	c = Fn9578(m, g)
	a = m.M
	if c == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if p&3 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryFill(m, c, int32(0), g)
b:
	if c == 0 {
		goto c
	}
	h = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(8)))
	d = Fn9578(m, h)
	a = m.M
	if d == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if q&3 == 0 {
		goto d
	}
	if h == 0 {
		goto d
	}
	base.MemoryFill(m, d, int32(0), h)
d:
	if d != 0 {
		goto f
	}
	Fn9581(m, c)
	a = m.M
c:
	Fn9581(m, b)
	a = m.M
e:
	return 0
f:
	base.MemoryCopy(m, d, k, int32(128))
	e = Fn9578(m, 24)
	a = m.M
	if e != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(e))) = i&1<<16 | l<<8 | n
		return e
	}
	Fn9581(m, c)
	a = m.M
	Fn9581(m, d)
	a = m.M
	goto c
	goto c
}
func Fn8875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, e, n, o, f, g, p, q, r, s, t int32
	var h, u, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l0 + 164
	d = l0 + 248
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if l != 0 {
		goto a
	}
	e = 4457
b:
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0+168, c, k)
	a = m.M
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = Fn8887(m, l0, o)
	a = m.M
	if f != 0 {
		i = f
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4458
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, l1, l2, b+12)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	h = 0
	u = Fn8953(m, l0, r, l1, l2, q, s, l3, base.B2i32(t == h), 1, h)
	a = m.M
	i = u
d:
	m.G0 = b + 16
	return i
a:
	e = 4456
	goto b
}
func Fn8925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, o, f, p, q, r, b, g, s, h, t, c, i, u, v, j int32
	var w, x, y, z, A, B, C, k, l, D, d int32
	var E, n int64
	_, _ = t, z
	if l0 == 0 {
		goto b
	}
	if l2 < 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 41
	return 0
c:
	e = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	if o != 0 {
		d = e
		goto d
	}
	f = l0 + 520
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	switch p {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	l = Fn8927(m, l0, l2)
	a = m.M
	if l == 0 {
		d = e
		goto d
	}
	if l2 == 0 {
		goto f
	}
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, l, l1, l2)
f:
	D = Fn8928(m, l0, l2, l3)
	a = m.M
	d = D
d:
	return d
b:
	if l0 != 0 {
		goto h
	}
	return 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0+516)))
	if q != 0 {
		goto e
	}
	r = m.G0
	b = r - 48
	m.G0 = b
	g = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+552))))
	if s == g {
		goto l
	}
	h = 0
	t = Fn9175(m, b+32, h)
	a = m.M
	E = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	n = E * 2147483647
	c = Fn9306(m, 16967737)
	a = m.M
	if c == h {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	u = Fn9523(m, c, b+32, 10)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[26]))
	if v != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j == c {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w == 0 {
		goto m
	}
g:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = x
a:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+552))) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(l0+544))) = n
	*(*int64)(unsafe.Add(a, uint32(l0+536))) = 0
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if B == 0 {
		k = g
		goto n
	}
	C = Fn8881(m, l0, 19543520)
	a = m.M
	k = C
n:
	m.G0 = b + 48
	if k != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 1
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 36
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 33
	return 0
m:
	if u == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+16))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 17018742
	y = *(*int32)(unsafe.Add(a, _consts[122]))
	z = Fn9489(m, y, 17037585, b)
	a = m.M
	goto a
}
func Fn8974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, d, j, k, l, n, o, p, e, q, g, h, r, s, t int32
	var f, u, v, c int32
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	d = l0 + 12
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto b
	}
	k = Fn8878(m, l0)
	a = m.M
	if k == 0 {
		goto c
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+12, l3, d, l)
	a = m.M
	if uint32(o) < 2 {
		goto d
	}
	p = Fn8878(m, l0)
	a = m.M
	if p != 0 {
		goto b
	}
c:
	c = 0
a:
	m.G0 = b + 16
	return c
d:
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if q == e {
		c = e
		goto a
	}
	g = l0 + 12
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h != r {
		f = h
		goto e
	}
	s = Fn8878(m, l0)
	a = m.M
	if s == 0 {
		c = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	f = t
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = v
	goto a
}
func Fn9013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c int32
	switch l1 + -15 {
	case 0:
		c = 39
		goto b
	default:
	case 3:
		goto c
	case 8:
		goto d
	}
	if l1 != 28 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h != 0 {
		goto a
	}
	return 59
b:
	return c
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4481
	c = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4506
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 1
	return 44
c:
	b = l4 + 24
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544910)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4504
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = 39
		return 42
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544916)
	a = m.M
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4504
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 39
	return 41
}
func Fn9035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var d, f, g, h, i, a, b, e int32
	d = 4523
	switch l1 + -15 {
	case 0:
		e = 39
		goto c
	default:
	case 3, 26:
		a = 51
		b = d
		goto a
	case 5:
		goto d
	case 8:
		goto e
	case 15:
		goto f
	case 16:
		goto g
	case 17:
		goto h
	}
	if l1 != 28 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	if i != 0 {
		goto b
	}
	return 59
c:
	return e
a:
	*(*int32)(unsafe.Add(c, uint32(l0))) = b
	e = a
	goto c
b:
	a = -1
	b = 4481
	goto a
h:
	a = 54
	b = d
	goto a
g:
	a = 52
	b = d
	goto a
f:
	a = 53
	b = d
	goto a
e:
	*(*int32)(unsafe.Add(c, uint32(l0+4))) = 2
	a = 44
	b = 4525
	goto a
d:
	f = *(*int32)(unsafe.Add(c, uint32(l4+64)))
	g = *(*int32)(unsafe.Add(c, uint32(l4+24)))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+f, l3, 19544920)
	c = m.M
	if h == 0 {
		goto b
	}
	a = 43
	b = 4524
	goto a
}
func Fn9240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, e, c, f, k, d int32
	var g, h, i, l int64
	j = m.G0
	b = j - 96
	m.G0 = b
	if 7 < uint32(l2) {
		goto c
	}
	if l3 == 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
a:
	d = -1
b:
	m.G0 = b + 96
	return d
d:
	e = Fn9215(m, l0, 1, l1, b+32)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, _consts[26])) = e
		goto a
	}
	c = 0
	if l2 == c {
		d = c
		goto b
	}
	f = Fn9199(m, l0, b+8)
	a = m.M
	if f != 0 {
		*(*int32)(unsafe.Add(a, _consts[26])) = f
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if k == 3 {
		goto e
	}
	g = 2
f:
	if uint32(l2) < 4 {
		goto g
	}
	h = g
h:
	i = h | base.I64_extend_i32_u(l2<<5&64)
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if i&l == i {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 2
	goto a
e:
	g = 16384
	goto f
g:
	h = 0
	goto h
}
func Fn9293(m *base.Module) {
	a := m.M
	var r, c, s, t, e, j, u, v, k, f, w, x, y, d, z, l int32
	var g, h, n, A, b, B, o, p, C, D, q, i int32
	_ = A
	r = m.G0
	c = r - 16
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, _consts[229])))
	if s&1 != 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[229])))
	if t&1 != 0 {
		goto b
	}
	e = 3
g:
	j = Fn9205(m, e, c+8)
	a = m.M
	if j == 0 {
		goto h
	}
	if j != 8 {
		goto c
	}
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[229])) = uint8(u)
b:
	m.G0 = c + 16
	return
d:
	Fn9225(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn9225(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = Fn9578(m, k+1)
	a = m.M
	if f == 0 {
		goto d
	}
	w = Fn9206(m, e, f, k)
	a = m.M
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(f+x))) = uint8(y)
	d = *(*int32)(unsafe.Add(a, _consts[230]))
	z = *(*int32)(unsafe.Add(a, _consts[231]))
	if d != z {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[232]))
	if d != 0 {
		goto j
	}
	g = 4
k:
	h = Fn9582(m, 8, g)
	a = m.M
	if h != 0 {
		goto l
	}
	i = -1
f:
	Fn9581(m, f)
	a = m.M
	if i != 0 {
		goto d
	}
i:
	e = e + 1
	goto g
e:
	b = f
a:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch B + -46 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	p = Fn9538(m, b)
	a = m.M
	if p != 0 {
		goto p
	}
	i = -1
	goto f
l:
	n = d << 3
	if n == 0 {
		goto q
	}
	base.MemoryCopy(m, h, l, n)
q:
	A = 0
	*(*int32)(unsafe.Add(a, _consts[231])) = g
	*(*int32)(unsafe.Add(a, _consts[232])) = h
	Fn9580(m, l)
	a = m.M
	goto e
j:
	g = d << 1
	goto k
m:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if o == 0 {
		b = b + 1
		goto a
	}
	if o != 47 {
		goto o
	}
	b = b + 2
	goto a
n:
	b = b + 1
	goto a
p:
	C = 0
	*(*int32)(unsafe.Add(a, _consts[230])) = d + 1
	D = *(*int32)(unsafe.Add(a, _consts[232]))
	q = D + d<<3
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	i = C
	goto f
}
func Fn9299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, b, j, d, e, f, g, c, h int32
	i = m.G0
	b = i - 32
	m.G0 = b
	if l1 == 2147483647 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 50
a:
	h = -1
c:
	m.G0 = b + 32
	return h
b:
	if l2 != 3 {
		goto d
	}
	j = Fn9199(m, l0, b)
	a = m.M
	if j == 0 {
		goto e
	}
	e = 8
f:
	*(*int32)(unsafe.Add(a, _consts[26])) = e
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[26])) = 50
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = 4
	if uint32(f) < uint32(g) {
		goto h
	}
	c = g
i:
	if c == 0 {
		goto j
	}
	base.MemoryCopy(m, l3, b+28, c)
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	h = 0
	goto c
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 254 <= uint32((d+-7)&255) {
		goto g
	}
	e = 57
	goto f
h:
	c = f
	goto i
}
func Fn9451(m *base.Module, l0 float64) float64 {
	k := m.M
	var w, i, j, x int32
	var d, h, a, e, l, n, b, o, p, q, f, r, s, c, t, u float64
	var v, g float64
	w = m.G0
	i = w - 16
	m.G0 = i
	j = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072243195 < uint32(j) {
		if uint32(j) < 2146435072 {
			x = Fn9417(m, l0, i)
			k = m.M
			h = *(*float64)(unsafe.Add(k, uint32(i)+8))
			a = *(*float64)(unsafe.Add(k, uint32(i)))
			switch x & 3 {
			default:
				e = base.F64_mul(a, a)
				l = base.F64_mul(a, e)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(l, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(l, float64(0.16666666666666632))))
			case 1:
				n = float64(1)
				b = base.F64_mul(a, a)
				o = base.F64_mul(b, float64(0.5))
				p = base.F64_sub(n, o)
				q = base.F64_mul(b, b)
				g = base.F64_add(p, base.F64_add(base.F64_sub(base.F64_sub(n, p), o), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(q, q), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			case 2:
				f = base.F64_mul(a, a)
				r = base.F64_mul(a, f)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(r, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(r, float64(0.16666666666666632)))))
			case 3:
				s = float64(1)
				c = base.F64_mul(a, a)
				t = base.F64_mul(c, float64(0.5))
				u = base.F64_sub(s, t)
				v = base.F64_mul(c, c)
				g = base.F64_neg(base.F64_add(u, base.F64_add(base.F64_sub(base.F64_sub(s, u), t), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(v, v), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			}
		} else {
			g = base.F64_sub(l0, l0)
		}
	} else {
		if uint32(j) < 1045430272 {
			g = l0
		} else {
			d = base.F64_mul(l0, l0)
			g = base.F64_add(base.F64_mul(base.F64_mul(l0, d), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(base.F64_mul(d, base.F64_mul(d, d)), base.F64_add(base.F64_mul(d, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), l0)
		}
	}
	m.G0 = i + 16
	return g
}
func Fn9455(m *base.Module, l0 float64) float64 {
	var i, d, U, v, w, V, a, F, W, j, X, Y, Z, r, aa, ab float64
	var G, ac, ad, ae, H, k, e, af, x, y, ag, b, I, ah, l, ai float64
	var aj, ak, s, al, am, J, an, ao, ap, K, g, f, aq, z, A, ar float64
	var c, L, as, n, at, au, av, t, aw, ax, M, ay, az, aA, N, h float64
	var u, aB float64
	var B, O, P, Q int64
	var C, aC, R, o, D, aD, S, p, E, aE, T, q int32
	i = base.F64_abs(l0)
	B = base.I64_reinterpret_f64(i)
	if uint64(B) < 4603122931675955200 {
		goto q
	}
	if uint64(B) < 4626322721511309312 {
		goto r
	}
	u = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), i), float64(1))
d:
	if base.I64_reinterpret_f64(l0) < 0 {
		goto s
	}
	aB = u
t:
	return aB
q:
	if uint64(B) < 4598272728187797504 {
		goto u
	}
	e = base.F64_add(i, i)
	P = base.I64_reinterpret_f64(e)
	D = base.I32_wrap_i64(int64(uint64(P)>>32)) & 2147483647
	if uint32(D) < 1078159482 {
		goto v
	}
	if base.F64_ne(e, e) != 0 {
		K = e
		goto e
	}
	if 0 <= P {
		goto w
	}
	g = float64(-1)
a:
	u = base.F64_div(g, base.F64_add(g, float64(2)))
	goto d
r:
	d = base.F64_add(i, i)
	O = base.I64_reinterpret_f64(d)
	C = base.I32_wrap_i64(int64(uint64(O)>>32)) & 2147483647
	if uint32(C) < 1078159482 {
		goto x
	}
	if base.F64_ne(d, d) != 0 {
		H = d
		goto f
	}
	if 0 <= O {
		goto y
	}
	k = float64(-1)
b:
	u = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(k, float64(2))))
	goto d
f:
	k = H
	goto b
k:
	W = base.F64_mul(a, float64(0.5))
	j = base.F64_mul(a, W)
	X = base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	Y = base.F64_sub(float64(3), base.F64_mul(X, W))
	Z = base.F64_mul(j, base.F64_div(base.F64_sub(X, Y), base.F64_sub(float64(6), base.F64_mul(a, Y))))
	if o != 0 {
		goto z
	}
	k = base.F64_sub(a, base.F64_sub(base.F64_mul(a, Z), j))
	goto b
A:
	if uint32(C) < 1016070144 {
		H = d
		goto f
	}
	a = d
	o = 0
	F = float64(0)
	goto k
g:
	V = base.F64_sub(v, w)
	a = V
	o = R
	F = base.F64_sub(base.F64_sub(v, V), w)
	goto k
l:
	aC = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), d)))
	U = base.F64_convert_i32_s(aC)
	R = aC
	v = base.F64_add(d, base.F64_mul(U, float64(-0.6931471803691238)))
	w = base.F64_mul(U, float64(1.9082149292705877e-10))
	goto g
x:
	if uint32(C) < 1071001155 {
		goto A
	}
	if 1072734897 < uint32(C) {
		goto l
	}
	if O < 0 {
		goto B
	}
	R = 1
	v = base.F64_add(d, float64(-0.6931471803691238))
	w = float64(1.9082149292705877e-10)
	goto g
y:
	if base.F64_gt(d, float64(709.782712893384)) == 0 {
		goto l
	}
	k = base.F64_mul(d, float64(8.98846567431158e+307))
	goto b
B:
	R = -1
	v = base.F64_add(d, float64(0.6931471803691238))
	w = float64(-1.9082149292705877e-10)
	goto g
z:
	r = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(Z, F)), F), j)
	switch o + 1 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
	ab = base.F64_reinterpret_i64(base.I64_extend_i32_u(o+1023) << 52)
	if uint32(o) < 57 {
		goto E
	}
	G = base.F64_add(base.F64_sub(a, r), float64(1))
	if o == 1024 {
		goto F
	}
	ac = base.F64_mul(G, ab)
G:
	k = base.F64_add(ac, float64(-1))
	goto b
D:
	if base.F64_lt(a, float64(-0.25)) == 0 {
		goto H
	}
	k = base.F64_mul(base.F64_sub(r, base.F64_add(a, float64(0.5))), float64(-2))
	goto b
C:
	k = base.F64_add(base.F64_mul(base.F64_sub(a, r), float64(0.5)), float64(-0.5))
	goto b
H:
	aa = base.F64_sub(a, r)
	k = base.F64_add(base.F64_add(aa, aa), float64(1))
	goto b
E:
	ad = base.F64_reinterpret_i64(base.I64_extend_i32_u(o^1023) << 52)
	if 19 < uint32(o) {
		goto I
	}
	ae = base.F64_add(base.F64_sub(float64(1), ad), base.F64_sub(a, r))
J:
	H = base.F64_mul(ae, ab)
	goto f
F:
	ac = base.F64_mul(base.F64_add(G, G), float64(8.98846567431158e+307))
	goto G
I:
	ae = base.F64_add(base.F64_sub(a, base.F64_add(r, ad)), float64(1))
	goto J
u:
	if uint64(B) < 4503599627370496 {
		u = i
		goto d
	}
	f = base.F64_mul(i, float64(-2))
	Q = base.I64_reinterpret_f64(f)
	E = base.I32_wrap_i64(int64(uint64(Q)>>32)) & 2147483647
	if uint32(E) < 1078159482 {
		goto K
	}
	if base.F64_ne(f, f) != 0 {
		N = f
		goto h
	}
	if 0 <= Q {
		goto L
	}
	h = float64(-1)
c:
	u = base.F64_div(base.F64_neg(h), base.F64_add(h, float64(2)))
	goto d
e:
	g = K
	goto a
m:
	ah = base.F64_mul(b, float64(0.5))
	l = base.F64_mul(b, ah)
	ai = base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aj = base.F64_sub(float64(3), base.F64_mul(ai, ah))
	ak = base.F64_mul(l, base.F64_div(base.F64_sub(ai, aj), base.F64_sub(float64(6), base.F64_mul(b, aj))))
	if p != 0 {
		goto M
	}
	g = base.F64_sub(b, base.F64_sub(base.F64_mul(b, ak), l))
	goto a
N:
	if uint32(D) < 1016070144 {
		K = e
		goto e
	}
	b = e
	p = 0
	I = float64(0)
	goto m
i:
	ag = base.F64_sub(x, y)
	b = ag
	p = S
	I = base.F64_sub(base.F64_sub(x, ag), y)
	goto m
n:
	aD = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(e, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), e)))
	af = base.F64_convert_i32_s(aD)
	S = aD
	x = base.F64_add(e, base.F64_mul(af, float64(-0.6931471803691238)))
	y = base.F64_mul(af, float64(1.9082149292705877e-10))
	goto i
v:
	if uint32(D) < 1071001155 {
		goto N
	}
	if 1072734897 < uint32(D) {
		goto n
	}
	if P < 0 {
		goto O
	}
	S = 1
	x = base.F64_add(e, float64(-0.6931471803691238))
	y = float64(1.9082149292705877e-10)
	goto i
w:
	if base.F64_gt(e, float64(709.782712893384)) == 0 {
		goto n
	}
	g = base.F64_mul(e, float64(8.98846567431158e+307))
	goto a
O:
	S = -1
	x = base.F64_add(e, float64(0.6931471803691238))
	y = float64(-1.9082149292705877e-10)
	goto i
M:
	s = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(ak, I)), I), l)
	switch p + 1 {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	}
	am = base.F64_reinterpret_i64(base.I64_extend_i32_u(p+1023) << 52)
	if uint32(p) < 57 {
		goto R
	}
	J = base.F64_add(base.F64_sub(b, s), float64(1))
	if p == 1024 {
		goto S
	}
	an = base.F64_mul(J, am)
T:
	g = base.F64_add(an, float64(-1))
	goto a
Q:
	if base.F64_lt(b, float64(-0.25)) == 0 {
		goto U
	}
	g = base.F64_mul(base.F64_sub(s, base.F64_add(b, float64(0.5))), float64(-2))
	goto a
P:
	g = base.F64_add(base.F64_mul(base.F64_sub(b, s), float64(0.5)), float64(-0.5))
	goto a
U:
	al = base.F64_sub(b, s)
	g = base.F64_add(base.F64_add(al, al), float64(1))
	goto a
R:
	ao = base.F64_reinterpret_i64(base.I64_extend_i32_u(p^1023) << 52)
	if 19 < uint32(p) {
		goto V
	}
	ap = base.F64_add(base.F64_sub(float64(1), ao), base.F64_sub(b, s))
W:
	K = base.F64_mul(ap, am)
	goto e
S:
	an = base.F64_mul(base.F64_add(J, J), float64(8.98846567431158e+307))
	goto T
V:
	ap = base.F64_add(base.F64_sub(b, base.F64_add(s, ao)), float64(1))
	goto W
h:
	h = N
	goto c
o:
	as = base.F64_mul(c, float64(0.5))
	n = base.F64_mul(c, as)
	at = base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	au = base.F64_sub(float64(3), base.F64_mul(at, as))
	av = base.F64_mul(n, base.F64_div(base.F64_sub(at, au), base.F64_sub(float64(6), base.F64_mul(c, au))))
	if q != 0 {
		goto X
	}
	h = base.F64_sub(c, base.F64_sub(base.F64_mul(c, av), n))
	goto c
Y:
	if uint32(E) < 1016070144 {
		N = f
		goto h
	}
	c = f
	q = 0
	L = float64(0)
	goto o
j:
	ar = base.F64_sub(z, A)
	c = ar
	q = T
	L = base.F64_sub(base.F64_sub(z, ar), A)
	goto o
p:
	aE = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(f, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), f)))
	aq = base.F64_convert_i32_s(aE)
	T = aE
	z = base.F64_add(f, base.F64_mul(aq, float64(-0.6931471803691238)))
	A = base.F64_mul(aq, float64(1.9082149292705877e-10))
	goto j
K:
	if uint32(E) < 1071001155 {
		goto Y
	}
	if 1072734897 < uint32(E) {
		goto p
	}
	if Q < 0 {
		goto Z
	}
	T = 1
	z = base.F64_add(f, float64(-0.6931471803691238))
	A = float64(1.9082149292705877e-10)
	goto j
L:
	if base.F64_gt(f, float64(709.782712893384)) == 0 {
		goto p
	}
	h = base.F64_mul(f, float64(8.98846567431158e+307))
	goto c
Z:
	T = -1
	z = base.F64_add(f, float64(0.6931471803691238))
	A = float64(-1.9082149292705877e-10)
	goto j
X:
	t = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(av, L)), L), n)
	switch q + 1 {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
	ax = base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1023) << 52)
	if uint32(q) < 57 {
		goto ac
	}
	M = base.F64_add(base.F64_sub(c, t), float64(1))
	if q == 1024 {
		goto ad
	}
	ay = base.F64_mul(M, ax)
ae:
	h = base.F64_add(ay, float64(-1))
	goto c
ab:
	if base.F64_lt(c, float64(-0.25)) == 0 {
		goto af
	}
	h = base.F64_mul(base.F64_sub(t, base.F64_add(c, float64(0.5))), float64(-2))
	goto c
aa:
	h = base.F64_add(base.F64_mul(base.F64_sub(c, t), float64(0.5)), float64(-0.5))
	goto c
af:
	aw = base.F64_sub(c, t)
	h = base.F64_add(base.F64_add(aw, aw), float64(1))
	goto c
ac:
	az = base.F64_reinterpret_i64(base.I64_extend_i32_u(q^1023) << 52)
	if 19 < uint32(q) {
		goto ag
	}
	aA = base.F64_add(base.F64_sub(float64(1), az), base.F64_sub(c, t))
ah:
	N = base.F64_mul(aA, ax)
	goto h
ad:
	ay = base.F64_mul(base.F64_add(M, M), float64(8.98846567431158e+307))
	goto ae
ag:
	aA = base.F64_add(base.F64_sub(c, base.F64_add(t, az)), float64(1))
	goto ah
s:
	aB = base.F64_neg(u)
	goto t
}
func Fn9484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, e, k, C, c, f, D, l, n, o, g, p, h, q, r, d int32
	var s, E, t, u, F, b, v, w, x, G, y, H, z, A, B, i int32
	var I, J int64
	j = 16938844
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	k = 4
	C = int32(*(*uint8)(unsafe.Add(a, _consts[233])))
	if C == e&255 {
		p = j
		h = k
		goto b
	}
	c = j
	f = k
c:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	l = D ^ e&255*16843009
	n = -2139062144
	if (16843008-l|l)&n != n {
		q = c
		r = f
		goto d
	}
	o = c + 4
	g = f + -4
	if 3 < uint32(g) {
		c = o
		f = g
		goto c
	}
	p = o
	h = g
b:
	if h == 0 {
		goto a
	}
	q = p
	r = h
d:
	d = q
	s = r
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if E != e&255 {
		goto f
	}
	u = d
g:
	if u == 0 {
		F = 0
		*(*int32)(unsafe.Add(a, _consts[26])) = 28
		return F
	}
	b = Fn9578(m, 1184)
	a = m.M
	if b != 0 {
		goto h
	}
	return 0
a:
	u = 0
	goto g
f:
	t = s + -1
	if t != 0 {
		d = d + 1
		s = t
		goto e
	}
	goto a
h:
	v = 0
	base.MemoryFill(m, b, v, int32(128))
	w = 43
	x = Fn9533(m, l1, w)
	a = m.M
	G = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if G == w {
		goto i
	}
	y = v
j:
	if y != 0 {
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if H == 114 {
		goto l
	}
	z = 4
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
k:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0
	A = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4606
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4607
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 4608
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4609
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 156
	B = Fn9504(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = b
n:
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	Fn9505(m)
	a = m.M
	return b
i:
	y = x
	goto j
l:
	z = 8
	goto m
}
func Fn9498(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, n, o, d, i, j, e, f, k, g, h, b int32
	l = *(*int32)(unsafe.Add(a, _consts[34]))
	if l == 19951440 {
		goto b
	}
	c = 19951440
	*(*int32)(unsafe.Add(a, _consts[34])) = c
	n = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = n
	*(*int32)(unsafe.Add(a, _consts[121])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[120])) = 16777216
	o = *(*int32)(unsafe.Add(a, _consts[234]))
	*(*int32)(unsafe.Add(a, _consts[235])) = o
	*(*int32)(unsafe.Add(a, _consts[236])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[237])) = c
	*(*int32)(unsafe.Add(a, _consts[238])) = c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, _consts[239]))
	if d&-1073741825 != i {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j == 2147483647 {
		b = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j + 1
	return 0
a:
	return b
c:
	e = -1
	if e < d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if f != 0 {
		goto f
	}
	k = i
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k
	if f != 0 {
		b = e
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[240]))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = h
	if h == g {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = l0
h:
	*(*int32)(unsafe.Add(a, _consts[240])) = l0
	b = g
	goto a
d:
	if d != 0 {
		b = e
		goto a
	}
	goto e
f:
	k = f
	goto g
}
func Fn9521(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, h, i, j, k int64
	var l, n, d, r, s, e, o, b, f, g, p int32
	q = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = q + base.I64_extend_i32_s(l-n)
	h = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if h == 0 {
		goto b
	}
	if h <= c {
		e = l
		o = n
		goto c
	}
b:
	d = Fn9478(m, l0)
	a = m.M
	if -1 < d {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = r
	o = s
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = c + base.I64_extend_i32_s(o-e)
	return -1
d:
	i = c + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if j == 0 {
		g = f
		goto a
	}
	k = j - i
	if base.I64_extend_i32_s(f-b) <= k {
		g = f
		goto a
	}
	g = b + base.I32_wrap_i64(k)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = i + base.I64_extend_i32_s(p-b)
	if uint32(p) < uint32(b) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b+-1))) = uint8(d)
e:
	return d
}
func Fn9537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, n, S, e, y, z, T, f, A, g, B, C, h, D, d int32
	var o, E, p, F, G, H, q, r, I, s, J, i, K, c, j, t int32
	var u, L, U, N, O, P, v, w, V, x, Q, k int32
	var l int64
	R = m.G0
	b = R - 32
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n == 0 {
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if S != 0 {
		goto g
	}
f:
	e = base.I32_extend8_s(n)
	y = e & 255
	if y == 0 {
		goto h
	}
	if l0&3 == 0 {
		d = l0
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 0 {
		goto i
	}
	j = l0
c:
	k = j
d:
	m.G0 = b + 32
	return k - l0
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	t = l1 + 1
	u = n
j:
	L = b + int32(uint32(u)>>3)&28
	U = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(int64(U) | int64(N<<(uint(u)%32)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if O != 0 {
		t = t + N
		u = O
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if P == 0 {
		k = l0
		goto d
	}
	v = l0
	w = P
k:
	V = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>3)&28)))
	if int32(uint32(V)>>(uint(w)%32))&1 != 0 {
		k = v
		goto d
	}
	x = v + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if Q != 0 {
		v = x
		w = Q
		goto k
	}
	k = x
	goto d
a:
	j = c
	goto c
b:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	E = -2139062144
	if (16843008-o|o)&E != E {
		s = d
		goto e
	}
	p = d
	F = o
l:
	G = F ^ y*16843009
	H = -2139062144
	if (16843008-G|G)&H != H {
		s = p
		goto e
	}
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	I = -2139062144
	if (16843008-r|r)&I == I {
		p = q
		F = r
		goto l
	}
	s = q
e:
	J = s + -1
m:
	i = J + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		c = i
		goto a
	}
	if K != e&255 {
		J = i
		goto m
	}
	c = i
	goto a
n:
	f = l0 + 1
	if f&3 != 0 {
		goto o
	}
	d = f
	goto b
h:
	T = Fn9540(m, l0)
	a = m.M
	j = l0 + T
	goto c
i:
	if z != e&255 {
		goto n
	}
	j = l0
	goto c
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A == 0 {
		c = f
		goto a
	}
	if A == e&255 {
		c = f
		goto a
	}
	g = l0 + 2
	if g&3 == 0 {
		d = g
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B == 0 {
		c = g
		goto a
	}
	if B == e&255 {
		c = g
		goto a
	}
	C = 3
	h = l0 + C
	if h&C == 0 {
		d = h
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 0 {
		c = h
		goto a
	}
	if D == e&255 {
		c = h
		goto a
	}
	d = l0 + 4
	goto b
}
func Fn9548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, e, s, f, g, l, t, n, o, p, h, i, u, j, q int32
	var k, c, v int32
	var d int64
	r = m.G0
	b = r - 32
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e == 0 {
		return 0
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if s == 0 {
		goto b
	}
	f = l1 + 1
	g = e
c:
	l = b + int32(uint32(g)>>3)&28
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(int64(t) | int64(n<<(uint(g)%32)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o != 0 {
		f = f + n
		g = o
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 0 {
		k = l0
		goto a
	}
	h = l0
	i = p
d:
	u = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>3)&28)))
	if int32(uint32(u)>>(uint(i)%32))&1 == 0 {
		k = h
		goto a
	}
	j = h + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != 0 {
		h = j
		i = q
		goto d
	}
	k = j
a:
	return k - l0
b:
	c = 0
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if v == e {
		c = c + 1
		goto e
	}
	return c + 0
}
func Fn9580(m *base.Module, l0 int32) {
	a := m.M
	var Q, y, B, C, d, z, c, aK, h, aL, j, D, aM, aN, r, R int32
	var S, T, U, V, k, s, E, t, W, X, Y, Z, f, aa, ab, aO int32
	var aP, aQ, aR, F, G, e, b, p, aS, aT, aU, ac, aV, ad, ae, aW int32
	var aX, A, u, l, H, aY, aZ, v, af, ag, ah, ai, aj, n, w, I int32
	var x, ak, al, g, am, an, a0, a1, a2, a3, J, K, i, L, ao, ap int32
	var aq, a4, N, ar, as, q, O, at, au, av, a5, P, o, a6, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, a7, a8, aH, aI, aJ int32
	_, _, _, _, _, _, _ = aM, aP, aT, aW, aY, a1, a7
	if l0 == 0 {
		goto b
	}
	Q = -8
	y = l0 + Q
	B = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	C = B & Q
	d = y + C
	if B&1 != 0 {
		e = C
		b = y
		goto a
	}
	if B&2 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = y - z
	aK = *(*int32)(unsafe.Add(a, _consts[241]))
	if uint32(c) < uint32(aK) {
		goto b
	}
	h = z + C
	aL = *(*int32)(unsafe.Add(a, _consts[242]))
	if c == aL {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(z) {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != D {
		goto n
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, _consts[243])) = aN & base.I32_rotl(int32(-2), int32(uint32(z)>>3))
	e = h
	b = c
a:
	if uint32(d) <= uint32(b) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&1 == 0 {
		goto b
	}
	if p&2 != 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, _consts[244]))
	if d != aS {
		goto p
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[244])) = b
	aU = *(*int32)(unsafe.Add(a, _consts[245]))
	ac = aU + e
	*(*int32)(unsafe.Add(a, _consts[245])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aV = *(*int32)(unsafe.Add(a, _consts[242]))
	if b != aV {
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[246])) = ad
	*(*int32)(unsafe.Add(a, _consts[242])) = ad
d:
	return
b:
	goto d
e:
	if r == 0 {
		e = h
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aO = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[247])))
	if c != aO {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[247]))) = f
	if f != 0 {
		goto g
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[248]))
	*(*int32)(unsafe.Add(a, _consts[248])) = aQ & base.I32_rotl(int32(-2), aa)
	e = h
	b = c
	goto a
r:
	f = 0
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	e = h
	b = c
	goto a
l:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = 3
	if Y&Z != Z {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y & -2
	*(*int32)(unsafe.Add(a, _consts[246])) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 1
	goto d
m:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != c {
		R = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
		f = j
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if S == 0 {
		goto s
	}
	U = S
	V = c + 20
t:
	s = U
	t = V
	k = s
	E = t
h:
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if W != 0 {
		s = W
		t = k + 20
		k = s
		E = t
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if X != 0 {
		s = X
		t = k + 16
		k = s
		E = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	f = k
	goto e
s:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T == 0 {
		goto r
	}
	U = T
	V = c + 16
	goto t
g:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = f
u:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G == 0 {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = f
	e = h
	b = c
	goto a
q:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aR != c {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = f
w:
	if f == 0 {
		e = h
		b = c
		goto a
	}
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = f
	goto w
i:
	if 255 < uint32(i) {
		goto x
	}
	L = i & 248
	ao = L + 19953856
	ap = *(*int32)(unsafe.Add(a, _consts[243]))
	aq = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	if ap&aq != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[243])) = int32(int64(ap) | int64(aq))
	N = ao
z:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[249]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u | 1
	if b != ae {
		i = u
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[246])) = u
	goto d
f:
	if v == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	a0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[247])))
	if d != a0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[247]))) = g
	if g != 0 {
		goto j
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[248]))
	*(*int32)(unsafe.Add(a, _consts[248])) = a2 & base.I32_rotl(int32(-2), am)
	goto c
B:
	g = 0
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	i = e
	goto i
p:
	ae = *(*int32)(unsafe.Add(a, _consts[242]))
	if d == ae {
		aW = 0
		*(*int32)(unsafe.Add(a, _consts[242])) = b
		aX = *(*int32)(unsafe.Add(a, _consts[246]))
		A = aX + e
		*(*int32)(unsafe.Add(a, _consts[246])) = A
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 1
		*(*int32)(unsafe.Add(a, uint32(b+A))) = A
		goto d
	}
	u = p&-8 + e
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(p) {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != H {
		goto D
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, _consts[243])) = aZ & base.I32_rotl(int32(-2), int32(uint32(p)>>3))
	goto c
C:
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l == d {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	g = l
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	goto c
E:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag == 0 {
		goto F
	}
	ai = ag
	aj = d + 20
G:
	w = ai
	x = aj
	n = w
	I = x
k:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ak != 0 {
		w = ak
		x = n + 20
		n = w
		I = x
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if al != 0 {
		w = al
		x = n + 16
		n = w
		I = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	g = n
	goto f
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ah == 0 {
		goto B
	}
	ai = ah
	aj = d + 16
	goto G
j:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = g
H:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = g
	goto c
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a3 != d {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
J:
	if g == 0 {
		goto c
	}
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	goto J
x:
	if 16777215 < uint32(i) {
		q = 31
		goto K
	}
	ar = base.I32_clz(int32(uint32(i) >> 8))
	as = 1
	q = int32(uint32(i)>>(uint(38-ar)%32))&as | ar<<(uint(as)%32) ^ 62
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	O = q << 2
	at = *(*int32)(unsafe.Add(a, _consts[248]))
	au = int32(1) << (uint(q) % 32)
	if at&au != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[247]))) = b
	*(*int32)(unsafe.Add(a, _consts[248])) = int32(int64(at) | int64(au))
	ay = 8
	az = 24
	aA = O + 19954120
M:
	aC = ay
	aD = az
	aE = b
	aF = b
	aG = aA
N:
	*(*int32)(unsafe.Add(a, uint32(b+aD))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(b+aC))) = aE
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[250]))
	aH = -1
	aI = a8 + aH
	if aI != 0 {
		goto O
	}
	aJ = aH
P:
	*(*int32)(unsafe.Add(a, _consts[250])) = aJ
	goto b
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[249])))
	N = a4
	goto z
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	aC = 24
	aD = 8
	aE = 0
	aF = o
	aG = aB
	goto N
L:
	if q == 31 {
		goto R
	}
	av = 25 - int32(uint32(q)>>1)
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[247])))
	P = i << (uint(av) % 32)
	o = a5
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a6&-8 == i {
		goto Q
	}
	aw = o + int32(uint32(P)>>29)&4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if ax != 0 {
		P = P << 1
		o = ax
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw+16))) = b
	ay = 8
	az = 24
	aA = o
	goto M
R:
	av = 0
	goto S
O:
	aJ = aI
	goto P
}
