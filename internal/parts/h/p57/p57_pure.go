//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p56"
	"math"
	"unsafe"
)

func Fn125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, k, l, n, o, p, q, r, d, e, s, t, u, v int32
	var w, b, f, x, y, z, A, c, g int32
	h = 20
	i = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	j = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	k = *(*int32)(unsafe.Add(a, uint32(l2+40)))
	l = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	n = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	o = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	p = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	q = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	r = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	d = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s != 2 {
		if e != 0 {
			if d != 0 {
				c = Fn5197(m, i, 48)
				a = m.M
				if c != 0 {
					*(*int32)(unsafe.Add(a, uint32(c))) = 1
					*(*int32)(unsafe.Add(a, uint32(c+44))) = j
					*(*int32)(unsafe.Add(a, uint32(c+40))) = k
					*(*int32)(unsafe.Add(a, uint32(c+36))) = l
					*(*int32)(unsafe.Add(a, uint32(c+32))) = n
					*(*int32)(unsafe.Add(a, uint32(c+28))) = o
					*(*int32)(unsafe.Add(a, uint32(c+24))) = p
					*(*int32)(unsafe.Add(a, uint32(c+20))) = q
					*(*int32)(unsafe.Add(a, uint32(c+16))) = l1
					*(*int32)(unsafe.Add(a, uint32(c+12))) = r
					*(*int32)(unsafe.Add(a, uint32(c+8))) = d
					*(*int32)(unsafe.Add(a, uint32(c+4))) = e
					g = c
				} else {
					g = 0
				}
			} else {
				z = 0
				A = *(*int32)(unsafe.Add(a, _consts[0]))
				Fn4467(m, A, 16882671)
				a = m.M
				g = z
			}
		} else {
			x = 0
			y = *(*int32)(unsafe.Add(a, _consts[0]))
			Fn4467(m, y, 16882712)
			a = m.M
			g = x
		}
		return g
	}
	if e != 0 {
		if d != 0 {
			b = Fn5197(m, i, 48)
			a = m.M
			if b != 0 {
				*(*int32)(unsafe.Add(a, uint32(b))) = 2
				*(*int32)(unsafe.Add(a, uint32(b+44))) = j
				*(*int32)(unsafe.Add(a, uint32(b+40))) = k
				*(*int32)(unsafe.Add(a, uint32(b+36))) = l
				*(*int32)(unsafe.Add(a, uint32(b+32))) = n
				*(*int32)(unsafe.Add(a, uint32(b+28))) = o
				*(*int32)(unsafe.Add(a, uint32(b+24))) = p
				*(*int32)(unsafe.Add(a, uint32(b+20))) = q
				*(*int32)(unsafe.Add(a, uint32(b+16))) = l1
				*(*int32)(unsafe.Add(a, uint32(b+12))) = r
				*(*int32)(unsafe.Add(a, uint32(b+8))) = d
				*(*int32)(unsafe.Add(a, uint32(b+4))) = e
				f = b
			} else {
				f = 0
			}
		} else {
			v = 0
			w = *(*int32)(unsafe.Add(a, _consts[0]))
			Fn4467(m, w, 16882475)
			a = m.M
			f = v
		}
	} else {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, u, 16882521)
		a = m.M
		f = t
	}
	return f
}
func Fn177(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, z, o, p, q, r, A, B, s, d, C int32
	var D, E, e, F, t, G, u, f, H, v, I, J, K, g, L, w int32
	var N, x, h, i, y, O int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 0 {
		goto e
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		goto c
	}
	s = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != C {
		e = d
		goto f
	}
	D = Fn64(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(F+e<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G != 665 {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	u = t
h:
	f = u
i:
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != I {
		g = v
		goto j
	}
	J = Fn64(m, l0)
	a = m.M
	if J < 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N != 716 {
		x = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	x = w
l:
	h = x
m:
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	i = 0
d:
	y = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, A, 16891482)
	a = m.M
	goto b
e:
	c = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(c) {
		r = 0
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		p = 1
		q = l
		goto o
	}
	Fn4007(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(c) <= uint32(o+n))
	q = o
o:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(c))
n:
	m.G0 = c
	if r == 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto m
}
func Fn179(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, z, o, p, q, r, A, B, s, d, C int32
	var D, E, e, F, t, G, u, f, H, v, I, J, K, g, L, w int32
	var N, x, h, i, y, O int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 0 {
		goto e
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		goto c
	}
	s = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != C {
		e = d
		goto f
	}
	D = Fn64(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(F+e<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G != 712 {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	u = t
h:
	f = u
i:
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != I {
		g = v
		goto j
	}
	J = Fn64(m, l0)
	a = m.M
	if J < 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N != 716 {
		x = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	x = w
l:
	h = x
m:
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	i = 0
d:
	y = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, A, 16891482)
	a = m.M
	goto b
e:
	c = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(c) {
		r = 0
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		p = 1
		q = l
		goto o
	}
	Fn4007(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(c) <= uint32(o+n))
	q = o
o:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(c))
n:
	m.G0 = c
	if r == 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto m
}
func Fn194(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, z, o, p, q, r, A, B, s, d, C int32
	var D, E, e, F, t, G, u, f, H, v, I, J, K, g, L, w int32
	var N, x, h, i, y, O int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 0 {
		goto e
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		goto c
	}
	s = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != C {
		e = d
		goto f
	}
	D = Fn64(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(F+e<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G != 695 {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	u = t
h:
	f = u
i:
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != I {
		g = v
		goto j
	}
	J = Fn64(m, l0)
	a = m.M
	if J < 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N != 691 {
		x = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	x = w
l:
	h = x
m:
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	i = 0
d:
	y = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, A, 16891482)
	a = m.M
	goto b
e:
	c = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(c) {
		r = 0
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		p = 1
		q = l
		goto o
	}
	Fn4007(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(c) <= uint32(o+n))
	q = o
o:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(c))
n:
	m.G0 = c
	if r == 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto m
}
func Fn197(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, d, e, l, n, F, o, p, q, r, G, H, s, g, I int32
	var J, K, h, L, t, N, u, v, w, O, P, Q, i, R, b, S int32
	var T, x, y, U, V, z, W, X, Y, Z, A, c, aa, B, ab, C int32
	var ac, D, f, E, ad int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if d != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		f = 0
		goto a
	}
	s = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != I {
		h = g
		goto h
	}
	J = Fn64(m, l0)
	a = m.M
	if J < 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = K
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(L+h<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if N != 698 {
		u = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	u = t
j:
	v = u
k:
	if v == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if w != O {
		i = w
		goto l
	}
	P = Fn64(m, l0)
	a = m.M
	if P < 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = Q
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(R+i<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S != 1 {
		A = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	x = Fn793(m, T)
	a = m.M
	if x != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
b:
	if c == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aa == 0 {
		f = c
		goto a
	}
	B = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if C == B {
		D = B
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = ac
o:
	if D == 0 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	f = 0
a:
	E = l0 + 88
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + -1
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, G, 16891482)
	a = m.M
	goto d
g:
	e = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(d+788)))
	n = 8192
	if uint32(l+n) < uint32(e) {
		r = 0
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if F != 0 {
		p = 1
		q = l
		goto r
	}
	Fn4007(m, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d+788)))
	p = base.B2i32(uint32(e) <= uint32(o+n))
	q = o
r:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(e))
q:
	m.G0 = e
	if r == 0 {
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	goto p
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
f:
	c = A
	goto b
n:
	y = Fn75(m, l0, x)
	a = m.M
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		c = 0
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+12)))
	V = *(*int32)(unsafe.Add(a, uint32(b+16)))
	z = 20
	W = *(*int32)(unsafe.Add(a, uint32(b+z)))
	X = *(*int32)(unsafe.Add(a, uint32(b+24)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	Z = Fn3795(m, y, 1, U, V, W, X, Y)
	a = m.M
	A = Z
	goto f
}
func Fn204(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, c, j, k, y, l, n, o, p, z, A, q, e, B int32
	var C, D, f, E, r, F, s, t, g, G, u, H, v, I, w, d int32
	var x, J int32
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 0 {
		goto e
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if A != 0 {
		d = 0
		goto a
	}
	q = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != B {
		f = e
		goto f
	}
	C = Fn64(m, l0)
	a = m.M
	if C < 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = D
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(E+f<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if F != 700 {
		s = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	s = r
h:
	t = s
i:
	if t == 0 {
		goto d
	}
	g = Fn171(m, l0)
	a = m.M
	if g == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G == 0 {
		d = g
		goto a
	}
	u = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if v == u {
		w = u
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = I
j:
	if w == 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
k:
	d = 0
a:
	x = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = J + -1
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, z, 16891482)
	a = m.M
	goto c
e:
	c = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(c) {
		p = 0
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if y != 0 {
		n = 1
		o = j
		goto m
	}
	Fn4007(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(c) <= uint32(l+k))
	o = l
m:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(c))
l:
	m.G0 = c
	if p == 0 {
		goto c
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
	goto i
}
func Fn207(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, c, j, k, y, l, n, o, p, z, A, q, e, B int32
	var C, D, f, E, r, F, s, t, g, G, u, H, v, I, w, d int32
	var x, J int32
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 0 {
		goto e
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if A != 0 {
		d = 0
		goto a
	}
	q = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != B {
		f = e
		goto f
	}
	C = Fn64(m, l0)
	a = m.M
	if C < 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = D
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(E+f<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if F != 51 {
		s = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	s = r
h:
	t = s
i:
	if t == 0 {
		goto d
	}
	g = Fn165(m, l0)
	a = m.M
	if g == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G == 0 {
		d = g
		goto a
	}
	u = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if v == u {
		w = u
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = I
j:
	if w == 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
k:
	d = 0
a:
	x = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = J + -1
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, z, 16891482)
	a = m.M
	goto c
e:
	c = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(c) {
		p = 0
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if y != 0 {
		n = 1
		o = j
		goto m
	}
	Fn4007(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(c) <= uint32(l+k))
	o = l
m:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(c))
l:
	m.G0 = c
	if p == 0 {
		goto c
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
	goto i
}
func Fn262(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, c, j, k, z, l, n, o, p, A, B, q, e, r int32
	var C, D, E, f, F, s, G, t, u, g, H, v, I, w, J, x int32
	var d, y, K int32
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 0 {
		goto e
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		d = 0
		goto a
	}
	q = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 12
	C = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	if e != C {
		f = e
		goto f
	}
	D = Fn64(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(F+f<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if G != r {
		t = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	t = s
h:
	u = t
i:
	if u == 0 {
		goto d
	}
	g = Fn261(m, l0)
	a = m.M
	if g == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H == 0 {
		d = g
		goto a
	}
	v = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if w == v {
		x = v
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = J
j:
	if x == 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
k:
	d = 0
a:
	y = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = K + -1
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, A, 16891482)
	a = m.M
	goto c
e:
	c = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(c) {
		p = 0
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		n = 1
		o = j
		goto m
	}
	Fn4007(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(c) <= uint32(l+k))
	o = l
m:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(c))
l:
	m.G0 = c
	if p == 0 {
		goto c
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
	goto i
}
func Fn270(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, e, d, f, L, c, l, n, o, g, p, h, q, N, r, s int32
	var t, i, u, j, v, O, w, x, y, P, Q, z, b, A, R, B int32
	var S, C, D, T, E, U, V, W, F, X, k, G, H, I, J, Y int32
	_ = Y
	K = m.G0
	e = K - 16
	m.G0 = e
	if l2 == 0 {
		goto a
	}
	d = l2
	f = l1
f:
	if f != 1 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	switch L + -23 {
	case 0, 1, 3:
		goto a
	default:
		b = d
	case 4:
		o = d
		goto c
	case 5:
		t = d
		goto d
	}
b:
	if b != 0 {
		goto h
	}
	A = 0
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(R+88)))
	if B == A {
		C = A
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = S
i:
	if C == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	m.G0 = e + 16
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(b+32)))
	T = *(*int32)(unsafe.Add(a, uint32(b+28)))
	E = *(*int32)(unsafe.Add(a, uint32(b+24)))
	U = *(*int32)(unsafe.Add(a, uint32(b+20)))
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = Fn142(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if l1&1 != 0 {
		goto j
	}
	F = 16834110
k:
	X = m.G0
	k = X - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	G = -5
	if E == G {
		goto l
	}
	H = E + 1
m:
	I = -5
	if D == I {
		goto n
	}
	J = D + 1
o:
	Y = Fn89(m, l0, V, U, H, T, J, F, e)
	a = m.M
	m.G0 = k + 16
	goto e
a:
	b = 0
	goto b
p:
	if f != 2 {
		b = c
		goto b
	}
	y = 8
	P = *(*int32)(unsafe.Add(a, uint32(c+y)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+y)))
	if Q != 9 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if z != 0 {
		d = z
		f = 2
		goto f
	}
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if i == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u < 1 {
		goto a
	}
	j = i + 8
	v = u
q:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	w = Fn145(m, O, f)
	a = m.M
	if w != 0 {
		b = w
		goto b
	}
	x = v + -1
	if x == 0 {
		goto a
	}
	j = j + 4
	v = x
	goto q
c:
	g = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if g == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p < 1 {
		goto a
	}
	h = g + 8
	q = p
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	r = Fn145(m, N, f)
	a = m.M
	if r != 0 {
		b = r
		goto b
	}
	s = q + -1
	if s == 0 {
		goto a
	}
	h = h + 4
	q = s
	goto r
g:
	c = d
s:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 25 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if n == 0 {
		goto a
	}
	c = n
	goto s
t:
	switch l + -16 {
	case 0:
		goto p
	default:
		b = c
		goto b
	case 7, 8, 10:
		goto a
	case 11:
		o = c
		goto c
	case 12:
		t = c
		goto d
	}
j:
	F = 16834542
	goto k
l:
	H = G
	goto m
n:
	J = I
	goto o
}
func Fn315(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, j, k, F, l, n, o, p, G, H, q, f, I int32
	var J, K, g, L, r, N, s, t, u, v, O, P, Q, w, x, y int32
	var R, z, c, A, S, T, B, U, C, V, D, e, E, W int32
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		e = 0
		goto a
	}
	q = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != I {
		g = f
		goto h
	}
	J = Fn64(m, l0)
	a = m.M
	if J < 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = K
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if N != 22 {
		s = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	s = r
j:
	t = s
k:
	if t == 0 {
		goto d
	}
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto l
	}
	O = Fn5331(m)
	a = m.M
	P = Fn4006(m, O, 1)
	a = m.M
	if P == 0 {
		goto m
	}
l:
	Fn95(m, l0)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q != 0 {
		goto e
	}
	w = l0 + 8
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = Fn297(m, l0)
	a = m.M
	if y != 0 {
		c = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		goto e
	}
	z = Fn192(m, l0)
	a = m.M
	if z != 0 {
		c = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
e:
	c = 0
f:
	A = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = S + -1
	if c == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T == 0 {
		e = c
		goto a
	}
	B = 0
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if C == B {
		D = B
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = V
n:
	if D == 0 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
o:
	e = 0
a:
	E = l0 + 88
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = W + -1
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, G, 16891482)
	a = m.M
	goto c
g:
	d = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(d) {
		p = 0
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if F != 0 {
		n = 1
		o = j
		goto q
	}
	Fn4007(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(d) <= uint32(l+k))
	o = l
q:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(d))
p:
	m.G0 = d
	if p == 0 {
		goto c
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
	goto k
}
func Fn350(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, c, j, k, z, l, n, o, p, A, B, q, e, r int32
	var C, D, E, f, F, s, G, t, u, g, H, v, I, w, J, x int32
	var d, y, K int32
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 0 {
		goto e
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		d = 0
		goto a
	}
	q = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 12
	C = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	if e != C {
		f = e
		goto f
	}
	D = Fn64(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(F+f<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if G != r {
		t = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	t = s
h:
	u = t
i:
	if u == 0 {
		goto d
	}
	g = Fn165(m, l0)
	a = m.M
	if g == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H == 0 {
		d = g
		goto a
	}
	v = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if w == v {
		x = v
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = J
j:
	if x == 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
k:
	d = 0
a:
	y = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = K + -1
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, A, 16891482)
	a = m.M
	goto c
e:
	c = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(c) {
		p = 0
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		n = 1
		o = j
		goto m
	}
	Fn4007(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(c) <= uint32(l+k))
	o = l
m:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(c))
l:
	m.G0 = c
	if p == 0 {
		goto c
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
	goto i
}
func Fn353(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, c, i, j, y, k, l, n, o, z, A, p, B, e int32
	var q, C, D, E, f, F, r, G, s, t, H, u, I, v, J, w int32
	var d, x, K int32
	g = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h == 4000 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 0 {
		goto e
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if A != 0 {
		d = 0
		goto a
	}
	p = l0 + 8
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	e = Fn191(m, l0)
	a = m.M
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if q != C {
		f = q
		goto f
	}
	D = Fn64(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(F+f<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G != 22 {
		s = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	s = r
h:
	t = s
i:
	if t == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H == 0 {
		d = e
		goto a
	}
	u = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if v == u {
		w = u
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = J
j:
	if w == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
k:
	d = 0
a:
	x = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = K + -1
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, z, 16891482)
	a = m.M
	goto c
e:
	c = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(b+788)))
	j = 8192
	if uint32(i+j) < uint32(c) {
		o = 0
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if y != 0 {
		l = 1
		n = i
		goto m
	}
	Fn4007(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b+788)))
	l = base.B2i32(uint32(c) <= uint32(k+j))
	n = k
m:
	o = l & base.B2i32(uint32(n+-16384) <= uint32(c))
l:
	m.G0 = c
	if o == 0 {
		goto c
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
	goto i
}
func Fn427(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, c, d, l, n, G, o, p, q, r, H, I, s, f, J int32
	var K, L, g, N, t, O, u, v, w, x, P, Q, R, y, S, h int32
	var T, z, A, U, i, V, W, b, B, X, Y, C, Z, D, aa, E int32
	var e, F, ab int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c != 0 {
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
		e = 0
		goto b
	}
	s = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != J {
		g = f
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
	t = *(*int32)(unsafe.Add(a, uint32(N+g<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if O != 35 {
		u = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	u = t
j:
	v = u
k:
	if v == 0 {
		goto f
	}
	w = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x == 4000 {
		goto l
	}
	P = Fn5331(m)
	a = m.M
	Q = Fn4006(m, P, 1)
	a = m.M
	if Q == 0 {
		goto m
	}
l:
	Fn95(m, l0)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		b = 0
		goto a
	}
	y = l0 + 8
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	h = 0
	T = Fn69(m, h, 15, l0, 16943626)
	a = m.M
	if T == h {
		goto c
	}
	z = Fn74(m, l0)
	a = m.M
	if z == 0 {
		goto c
	}
	A = 0
	U = Fn66(m, A, 33, l0)
	a = m.M
	if U == A {
		goto c
	}
	i = Fn110(m, l0, z, 2)
	a = m.M
	if i == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if V == 0 {
		b = i
		goto a
	}
n:
	W = Fn4469(m)
	a = m.M
	if W == 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	B = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = X + -1
	if b == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Y == 0 {
		e = b
		goto b
	}
	C = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if D == C {
		E = C
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = aa
o:
	if E == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	e = 0
b:
	F = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + -1
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, H, 16891482)
	a = m.M
	goto e
g:
	d = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(c+788)))
	n = 8192
	if uint32(l+n) < uint32(d) {
		r = 0
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if G != 0 {
		p = 1
		q = l
		goto r
	}
	Fn4007(m, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c+788)))
	p = base.B2i32(uint32(d) <= uint32(o+n))
	q = o
r:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(d))
q:
	m.G0 = d
	if r == 0 {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	goto p
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = 0
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	b = h
	goto a
}
func Fn435(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, e, i, j, x, k, l, n, o, y, p, z, q, A int32
	var b, B, r, C, D, s, E, F, G, H, I, f, J, t, K, u int32
	var L, v, d, w, N int32
	g = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h == 4000 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c != 0 {
		goto d
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if z != 0 {
		d = p
		goto a
	}
	q = l0 + 8
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	b = Fn79(m, l0)
	a = m.M
	if b == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 22 {
		goto f
	}
	r = 4
	C = *(*int32)(unsafe.Add(a, uint32(b+r)))
	D = *(*int32)(unsafe.Add(a, uint32(C+r)))
	if D == 19579228 {
		f = b
		goto g
	}
f:
	s = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(b+20)))
	G = *(*int32)(unsafe.Add(a, uint32(b+24)))
	H = *(*int32)(unsafe.Add(a, uint32(b+28)))
	I = *(*int32)(unsafe.Add(a, uint32(b+32)))
	Fn131(m, l0, E, F, G, H, I, 16869932, s)
	a = m.M
	f = s
g:
	if f == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J == 0 {
		d = f
		goto a
	}
h:
	t = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if u == t {
		v = t
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = L
i:
	if v == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
a:
	w = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = N + -1
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, y, 16891482)
	a = m.M
	goto c
d:
	e = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(c+788)))
	j = 8192
	if uint32(i+j) < uint32(e) {
		o = 0
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if x != 0 {
		l = 1
		n = i
		goto k
	}
	Fn4007(m, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c+788)))
	l = base.B2i32(uint32(e) <= uint32(k+j))
	n = k
k:
	o = l & base.B2i32(uint32(n+-16384) <= uint32(e))
j:
	m.G0 = e
	if o == 0 {
		goto c
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	d = p
	goto a
}
func Fn436(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, e, i, j, x, k, l, n, o, y, p, z, q, A int32
	var b, B, r, C, D, s, E, F, G, H, I, f, J, t, K, u int32
	var L, v, d, w, N int32
	g = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h == 4000 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c != 0 {
		goto d
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if z != 0 {
		d = p
		goto a
	}
	q = l0 + 8
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	b = Fn79(m, l0)
	a = m.M
	if b == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 22 {
		goto f
	}
	r = 4
	C = *(*int32)(unsafe.Add(a, uint32(b+r)))
	D = *(*int32)(unsafe.Add(a, uint32(C+r)))
	if D != 19579228 {
		f = b
		goto g
	}
f:
	s = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(b+20)))
	G = *(*int32)(unsafe.Add(a, uint32(b+24)))
	H = *(*int32)(unsafe.Add(a, uint32(b+28)))
	I = *(*int32)(unsafe.Add(a, uint32(b+32)))
	Fn131(m, l0, E, F, G, H, I, 16869977, s)
	a = m.M
	f = s
g:
	if f == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J == 0 {
		d = f
		goto a
	}
h:
	t = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if u == t {
		v = t
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = L
i:
	if v == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
a:
	w = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = N + -1
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, y, 16891482)
	a = m.M
	goto c
d:
	e = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(c+788)))
	j = 8192
	if uint32(i+j) < uint32(e) {
		o = 0
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if x != 0 {
		l = 1
		n = i
		goto k
	}
	Fn4007(m, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c+788)))
	l = base.B2i32(uint32(e) <= uint32(k+j))
	n = k
k:
	o = l & base.B2i32(uint32(n+-16384) <= uint32(e))
j:
	m.G0 = e
	if o == 0 {
		goto c
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	d = p
	goto a
}
func Fn448(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, o, g, h, i, p, j, k, q, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if c < 0 {
	} else {
		d = c << 6
		e = c + 1
		for {
			b = l0 + d
			f = *(*int32)(unsafe.Add(a, uint32(b+2780)))
			if f == 0 {
				g = -1
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l0)))
				g = f - o
			}
			*(*int32)(unsafe.Add(a, uint32(b+2792))) = g
			h = -1
			i = *(*int32)(unsafe.Add(a, uint32(b+2784)))
			if i == 0 {
				j = h
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l0)))
				j = i - p
			}
			*(*int32)(unsafe.Add(a, uint32(b+2796))) = j
			k = *(*int32)(unsafe.Add(a, uint32(b+2800)))
			if k == 0 {
				l = h
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(l0)))
				l = k - q
			}
			*(*int32)(unsafe.Add(a, uint32(b+2804))) = l
			n = e + -1
			if 0 < n {
				d = d + -64
				e = n
				continue
			}
			break
			break
		}
	}
	return
}
func Fn511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, e, p, k, N, b, l, O, P, Q, q, r, c, R, s, t int32
	var S, u, T, v, w, U, x, y, z, V, d, A, B, C, f, g int32
	var n, W, D, o, X, Y, E, Z, F, aa, G, ab, H, h, I, J int32
	var K, i, j int32
	_ = U
	L = m.G0
	e = L - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 19611248 {
		goto h
	}
	if p != 19614240 {
		goto i
	}
h:
	k = e + 12
	N = m.G0
	b = N - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19614240 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if O&536870912 != 0 {
		goto a
	}
	P = Fn2866(m, l, 19614240)
	a = m.M
	if P != 0 {
		goto a
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	n = -1
f:
	m.G0 = b + 16
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = W
	j = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	m.G0 = e + 16
	return i
i:
	D = Fn506(m, l0, l1)
	a = m.M
	if D == 0 {
		goto j
	}
	i = D
	j = 1
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Q != 19646544 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if q != -1 {
		z = q
		goto g
	}
k:
	r = Fn2347(m, l1)
	a = m.M
	if r != -1 {
		z = r
		goto g
	}
	c = Fn4477(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	if R == s {
		goto l
	}
	Fn4456(m, c)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	n = -1
	goto f
g:
	V = Fn1934(m, l0, l1, z, b+12)
	a = m.M
	if V != -3 {
		goto m
	}
	f = 0
	g = -1
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	n = g
	goto f
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t != 19614240 {
		goto n
	}
	v = 17017318
	w = s
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	U = Fn4454(m, w, v, b)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
	goto c
n:
	S = Fn2866(m, t, 19614240)
	a = m.M
	if S != 0 {
		goto p
	}
	u = 17017359
q:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	v = u
	w = T
	goto o
p:
	u = 17017318
	goto q
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		A = 0
		f = A
		g = A
		goto d
	}
	B = 1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		f = d
		g = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
	f = d
	g = B
	goto d
j:
	o = 0
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if E == o {
		F = o
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = Z
r:
	aa = Fn4470(m, F, X)
	a = m.M
	if aa == 0 {
		i = o
		j = -1
		goto b
	}
	G = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	H = ab + 88
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if h == G {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	K = 0
	i = K
	j = K
	goto b
}
func Fn524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, j, k, e, b, l, n, o, f, g, h, p, q, r, s int32
	var d int32
	_, _, _ = j, o, r
	i = m.G0
	c = i - 16
	m.G0 = c
	if l2 == 512 {
		goto b
	}
	if l2 != 256 {
		goto c
	}
b:
	j = 0
	k = m.G0
	e = 16
	b = k - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937926
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 443
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	o = Fn4459(m, l, n, 16855515, b)
	a = m.M
	m.G0 = b + e
	d = -1
a:
	m.G0 = c + 16
	return d
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(f+80)))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto e
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn4454(m, q, 17025456, c)
	a = m.M
	d = -1
	goto a
e:
	s = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	d = s
	goto a
}
func Fn644(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, t, g, u, h, i, d, j, k, e, v, l, n, o, f, p int32
	var q, r, s, a int32
	c = 19571624
	switch l1 {
	case 0:
		a = c
		goto a
	case 1:
		goto e
	default:
	}
	if uint32(l0+l1) <= uint32(l0) {
		r = 0
		goto b
	}
	i = 0
	d = l0
	j = l1
	k = i
	e = i
f:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	l = 2
	n = *(*int32)(unsafe.Add(b, uint32(v<<(uint(l)%32))+uint32(_consts[8])))
	if n&l == 0 {
		goto g
	}
	if e == 0 {
		goto c
	}
	a = c
a:
	return a
e:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	g = 2
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t<<(uint(g)%32))+uint32(_consts[8]))))
	if u&g != 0 {
		goto h
	}
	h = 19571624
i:
	return h
h:
	h = 19571608
	goto i
b:
	if r != 0 {
		goto j
	}
	s = 19571624
k:
	a = s
	goto a
l:
	r = f
	goto b
d:
	q = j + -1
	if q != 0 {
		d = d + 1
		j = q
		k = f
		e = p
		goto f
	}
	goto l
c:
	o = 1
	f = o
	p = o
	goto d
g:
	if n&1 == 0 {
		f = k
		p = 0
		goto d
	}
	if e == 0 {
		a = c
		goto a
	}
	goto c
j:
	s = 19571608
	goto k
}
func Fn744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, B, C, D, d, E, n, o, p, q, F, h, i, r, G, e int32
	var s, t, H, u, f, v, w, j, I, x, J, y, g, k, z, K int32
	var l, A, L, c int32
	b = Fn509(m, l1)
	a = m.M
	if b == 0 {
		goto f
	}
	if b != 0 {
		goto g
	}
	Fn4503(m, 16937622, 714)
	a = m.M
c:
	u = -1
h:
	f = u
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	if f != -1 {
		g = f
		goto i
	}
f:
	j = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if x == j {
		y = j
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = J
j:
	if y != 0 {
		c = j
		goto a
	}
	g = -1
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = 0
	K = Fn674(m, l0, g)
	a = m.M
	if K < z {
		c = z
		goto a
	}
	l = 19619644
	if g <= k {
		c = l
		goto a
	}
	A = g - k
	if A == 0 {
		c = l
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryFill(m, L+k, int32(0), A)
	c = l
a:
	return c
g:
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&1 == 0 {
		D = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, D, 16928100)
		a = m.M
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(d)) {
		E = *(*int32)(unsafe.Add(a, uint32(b+12)))
		f = E * (1 - d&3)
		goto d
	}
	n = 3
	o = int32(uint32(d) >> (uint(n) % 32))
	p = d & n
	q = o<<2 + b
	F = *(*int32)(unsafe.Add(a, uint32(q+8)))
	h = F
	i = q + 4
	r = o + -1
k:
	if 3 < uint32(h) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	e = G | h<<30
	s = r + -1
	if 0 < s {
		h = e
		i = i + -4
		r = s
		goto k
	}
	if e < 0 {
		goto l
	}
	f = e * (1 - p)
	goto d
b:
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, H, 16800745)
	a = m.M
	goto c
l:
	if uint32(p) < 2 {
		goto b
	}
	t = -2147483648
	if e == t {
		u = t
		goto h
	}
	goto b
	goto b
}
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, s, E, ag, k, ah, l, ai, F, n, aj, t, e, G, H, I int32
	var J, u, K, L, N, v, O, P, ak, h, f, w, al, Q, am, c int32
	var R, o, p, an, S, ao, T, U, i, V, ap, aq, x, ar, y, W int32
	var d, X, z, as, at, A, b, au, Y, av, Z, q, r, aw, aa, ax int32
	var ab, ac, j, ad, ay, az, B, aA, C, ae, g, D int32
	_ = al
	af = m.G0
	s = af - 16
	m.G0 = s
	E = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if l1&3 == 0 {
		e = l1
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ag != 0 {
		goto l
	}
	f = l1 - l1
m:
	if f == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if f < 0 {
		goto n
	}
	if w^2147483647 < f {
		goto o
	}
	c = w + f
p:
	R = 256
	o = l0 + R
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		S = R
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(p+8)))
	S = an
q:
	if c <= S {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	if ao == 0 {
		i = c
		goto r
	}
	T = base.I32_div_s(c, int32(4))
	if T^2147483647 < c {
		goto s
	}
	U = T
t:
	i = U + c
r:
	V = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if p == 0 {
		goto u
	}
	if V == 0 {
		goto v
	}
	ap = Fn673(m, p, i)
	a = m.M
	if ap == 0 {
		goto e
	}
	d = -1
a:
	if 0 <= d {
		goto w
	}
	D = -1
h:
	m.G0 = s + 16
	return D
w:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l2
	X = Fn775(m, l0, E, l1, l2)
	a = m.M
	if X != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = E
	D = -1
	goto h
c:
	f = h - l1
	goto m
b:
	G = e + -5
	H = e + -4
y:
	I = 4
	J = G + I
	u = H + I
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = u
		goto y
	}
	N = J
	v = u
z:
	O = 1
	P = N + O
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ak != 0 {
		N = P
		v = v + O
		goto z
	}
	h = P
	goto c
l:
	k = l1 + 1
	if k&3 == 0 {
		e = k
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ah == 0 {
		h = k
		goto c
	}
	l = l1 + 2
	if l&3 == 0 {
		e = l
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ai == 0 {
		h = l
		goto c
	}
	F = 3
	n = l1 + F
	if n&F == 0 {
		e = n
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aj == 0 {
		h = n
		goto c
	}
	t = l1 + 4
	if t&3 != 0 {
		h = t
		goto c
	}
	e = t
	goto b
g:
	d = 0
	goto a
n:
	Q = w + f
	if -1 < Q {
		c = Q
		goto p
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, am, 16883831)
	a = m.M
	d = -1
	goto a
o:
	al = Fn4493(m)
	a = m.M
	d = -1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = c
	goto g
s:
	U = 0
	goto t
u:
	if V == 0 {
		goto A
	}
	x = Fn670(m, 0, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	if x != 0 {
		goto B
	}
	d = -1
	goto a
v:
	aq = Fn816(m, o, i)
	a = m.M
	if aq == 0 {
		goto e
	}
	d = -1
	goto a
i:
	base.MemoryCopy(m, W, l0, int32(256))
	goto e
A:
	y = Fn770(m, 0, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	if y != 0 {
		goto C
	}
	d = -1
	goto a
B:
	ar = *(*int32)(unsafe.Add(a, uint32(x+20)))
	W = ar
	goto i
C:
	W = y + 16
	goto i
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if z == 0 {
		A = l0
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if as == 0 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(z+20)))
	A = at
j:
	b = X - A
	if -1 < b {
		goto E
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, au, 16984571)
	a = m.M
	g = -1
d:
	D = g
	goto h
D:
	A = z + 16
	goto j
E:
	Y = l0 + 260
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b <= av {
		goto f
	}
	Z = 256
	q = l0 + Z
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		aa = Z
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r+8)))
	aa = aw
F:
	if b <= aa {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	if ax == 0 {
		j = b
		goto G
	}
	ab = int32(uint32(b) >> 2)
	if uint32(ab^2147483647) < uint32(b) {
		goto H
	}
	ac = ab
I:
	j = ac + b
G:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if r == 0 {
		goto J
	}
	if ad == 0 {
		goto K
	}
	ay = Fn673(m, r, j)
	a = m.M
	if ay != 0 {
		g = -1
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(Y))) = b
	g = 0
	goto d
H:
	ac = 0
	goto I
J:
	if ad == 0 {
		goto L
	}
	B = Fn670(m, 0, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	if B != 0 {
		goto M
	}
	g = -1
	goto d
K:
	az = Fn816(m, q, j)
	a = m.M
	if az == 0 {
		goto f
	}
	g = -1
	goto d
k:
	base.MemoryCopy(m, ae, l0, int32(256))
	goto f
L:
	C = Fn770(m, 0, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	if C != 0 {
		goto N
	}
	g = -1
	goto d
M:
	aA = *(*int32)(unsafe.Add(a, uint32(B+20)))
	ae = aA
	goto k
N:
	ae = C + 16
	goto k
}
func Fn960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, A, B, n, i, o, p, C, q, D, E, r, j, d, s int32
	var F, t, u, G, k, H, e, I, f, g, v, b, J, w, K, l int32
	var x, y, L, N, h int32
	_ = I
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if z&2 == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = *(*int32)(unsafe.Add(a, uint32(c+180)))
	n = B + -1
	i = A + n*28
	o = i + 91548
	if 10 < uint32(n) {
		goto e
	}
	p = i + 97240
f:
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if C == c {
		goto g
	}
	q = p
h:
	D = *(*int32)(unsafe.Add(a, uint32(q+16)))
	r = D
i:
	if r != 0 {
		goto j
	}
	j = 0
	d = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if d&4096 != 0 {
		k = j
		goto c
	}
	if d&512 != 0 {
		t = d
		goto k
	}
	s = c + 84
	*(*int32)(unsafe.Add(a, uint32(s))) = d | 256
	Fn2388(m, c)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	t = F
k:
	if t&4096 != 0 {
		k = j
		goto c
	}
	u = 1
	G = Fn2917(m, c, u, u)
	a = m.M
	k = G
c:
	if k < 0 {
		h = j
		goto a
	}
j:
	H = m.G0
	e = H - 16
	m.G0 = e
	I = Fn2868(m, c, l1, e+12)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 1 {
		b = 0
		goto b
	}
	if f&1 != 0 {
		goto l
	}
	b = f
b:
	m.G0 = e + 16
	if b == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = *(*int32)(unsafe.Add(a, uint32(J+136)))
	if w != 0 {
		goto n
	}
	return b
a:
	return h
d:
	E = *(*int32)(unsafe.Add(a, uint32(c+132)))
	r = E
	goto i
e:
	p = o
	goto f
g:
	q = o
	goto h
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = Fn2349(m, L, l1)
	a = m.M
	h = N
	goto a
l:
	g = f & -2
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	b = g
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, K)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		h = l
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		h = l
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return l
}
func Fn962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, f, n, o, e, g, p, q, h, i, c, j, b int32
	d = 19620436
	if uint32(l2+-4) < 4294967294 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 19577000 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l != 19577000 {
		b = d
		goto a
	}
	f = 8
	n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	o = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	e = Fn2344(m, n, o, 2)
	a = m.M
	if e != 1 {
		goto b
	}
	g = 12
	p = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	i = base.B2i32(p == q)
c:
	if base.B2i32(l2 == 2)^base.B2i32(i == 0) != 0 {
		goto d
	}
	c = 19571624
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	b = c
a:
	return b
b:
	h = 0
	if e < h {
		b = h
		goto a
	}
	i = e
	goto c
d:
	c = 19571608
	goto e
}
func Fn970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, A, B, n, i, o, p, C, q, D, E, r, j, d, s int32
	var F, t, u, G, k, H, e, I, f, g, v, b, J, w, K, l int32
	var x, y, L, N, h int32
	_ = I
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if z&2 == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = *(*int32)(unsafe.Add(a, uint32(c+180)))
	n = B + -1
	i = A + n*28
	o = i + 91548
	if 10 < uint32(n) {
		goto e
	}
	p = i + 97240
f:
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if C == c {
		goto g
	}
	q = p
h:
	D = *(*int32)(unsafe.Add(a, uint32(q+16)))
	r = D
i:
	if r != 0 {
		goto j
	}
	j = 0
	d = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if d&4096 != 0 {
		k = j
		goto c
	}
	if d&512 != 0 {
		t = d
		goto k
	}
	s = c + 84
	*(*int32)(unsafe.Add(a, uint32(s))) = d | 256
	Fn2388(m, c)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	t = F
k:
	if t&4096 != 0 {
		k = j
		goto c
	}
	u = 1
	G = Fn2917(m, c, u, u)
	a = m.M
	k = G
c:
	if k < 0 {
		h = j
		goto a
	}
j:
	H = m.G0
	e = H - 16
	m.G0 = e
	I = Fn2868(m, c, l1, e+12)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 1 {
		b = 0
		goto b
	}
	if f&1 != 0 {
		goto l
	}
	b = f
b:
	m.G0 = e + 16
	if b == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = *(*int32)(unsafe.Add(a, uint32(J+136)))
	if w != 0 {
		goto n
	}
	return b
a:
	return h
d:
	E = *(*int32)(unsafe.Add(a, uint32(c+132)))
	r = E
	goto i
e:
	p = o
	goto f
g:
	q = o
	goto h
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = Fn2349(m, L, l1)
	a = m.M
	h = N
	goto a
l:
	g = f & -2
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	b = g
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, K)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		h = l
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		h = l
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return l
}
func Fn982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	h := m.M
	var i, j, l, k, a, b, c, d, n, e, f, g, o, p, q, r int32
	if 1 <= l0 {
		j = 0
		l = l0
		k = l1 + 16
		a = j
		b = j
		c = j
		for {
			d = int32(*(*uint8)(unsafe.Add(h, uint32(k))))
			if d&32 == 0 {
				if d&64 == 0 {
					e = a + int32(uint32(d)>>7)
					f = b
					g = c
				} else {
					e = a
					f = b + 1
					g = c
				}
			} else {
				n = 1
				e = a
				f = int32(uint32(d)>>6)&n + b
				g = c + n
			}
			o = l + -1
			if o != 0 {
				l = o
				k = k + 1
				a = e
				b = f
				c = g
				continue
			}
			break
			break
		}
		p = e
		q = f
		r = g
	} else {
		i = 0
		p = i
		q = i
		r = i
	}
	*(*int32)(unsafe.Add(h, uint32(l2))) = r
	if l3 == 0 {
	} else {
		*(*int32)(unsafe.Add(h, uint32(l3))) = q
	}
	if l4 == 0 {
	} else {
		*(*int32)(unsafe.Add(h, uint32(l4))) = p
	}
	return
}
func Fn989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aS, b, aT, R, r, S, f, s, T, t, U, V, W, d, X, g int32
	var h, aU, aV, Y, aW, aX, u, Z, aa, ab, ac, ad, v, ae, w, af int32
	var aY, ag, ah, i, aZ, ai, a0, aj, ak, al, a1, x, am, an, a2, y int32
	var a3, z, ao, j, c, a4, ap, aq, A, B, ar, as, at, C, au, av int32
	var aw, k, a5, ax, a6, ay, a7, az, l, D, n, a8, o, E, F, aA int32
	var aB, p, aC, e, G, aD, H, aE, aF, aG, aH, I, aI, J, aJ, aK int32
	var K, aL, aM, aN, q, a9, aO, L, aP, aQ, N, ba, O, aR, bb, P int32
	var Q int32
	aS = m.G0
	b = aS - 32
	m.G0 = b
	if -1 < l1 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	Q = aT
c:
	m.G0 = b + 32
	return Q
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if R == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(R+68)))
	if r == 0 {
		goto d
	}
	S = 2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = r + int32(uint32(l1)>>1)*f
	T = s + S
	t = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32(f) < 3 {
		i = t
		goto e
	}
	U = f + -2
	V = 3
	W = U & V
	if uint32((f+-3)&255) < uint32(V) {
		ab = T
		ac = t
		ad = S
		goto j
	}
	d = 32
	X = t
	g = 0
k:
	h = s + g
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	Y = 4
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h+Y))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	u = int32(int64(aU<<(uint(d)%32)) | int64(int32(int64(aV<<(uint(d+-8)%32))|int64(int32(int64(aW<<(uint(d+-16)%32))|int64(int32(int64(aX<<(uint(d+-24)%32))|int64(X))))))))
	Z = g + Y
	if U&-4 != Z {
		d = d + 32
		X = u
		g = Z
		goto k
	}
	if W == 0 {
		i = u
		goto e
	}
	aa = g + 6
	ab = aa + s
	ac = u
	ad = aa
j:
	v = ab + 1
	ae = ac
	w = ad<<3 + -8
	af = W
l:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ag = int32(int64(aY<<(uint(w)%32)) | int64(ae))
	ah = af + -1
	if ah != 0 {
		v = v + 1
		ae = ag
		w = w + 8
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
	Q = ai
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	aj = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	ak = aj + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	al = 8
	a1 = *(*int32)(unsafe.Add(a, uint32(aj+al)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak + a1
	x = b + al
	am = b + 12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an <= l1 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	F = a2
p:
	if F <= l1 {
		goto q
	}
	aA = b + 24
	aB = b + 20
	p = F
r:
	if 1 <= p {
		goto s
	}
	P = -1
f:
	Q = P
	goto c
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	ai = i + aZ + -2
	goto n
q:
	bb = *(*int32)(unsafe.Add(a, uint32(b+16)))
	P = bb
	goto f
g:
	P = aR
	goto f
o:
	y = b + 24
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ao = b + 20
	j = an
	c = a3
t:
	if uint32(z) <= uint32(c) {
		aR = -1
		goto g
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch int32(uint32(a4)>>3)&15 + -11 {
	case 0:
		k = 1
		goto a
	case 1:
		goto u
	case 2, 3:
		goto v
	default:
	}
	k = 0
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ax = a5 + k
	*(*int32)(unsafe.Add(a, uint32(ao))) = ax
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	if uint32(a6) < 248 {
		goto w
	}
	ay = -1
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ay
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	az = 1
	l = c + az
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	D = a7<<(uint(az)%32)&14 + j + 2
	*(*int32)(unsafe.Add(a, uint32(am))) = D
	if uint32(z) <= uint32(l) {
		E = l
		goto h
	}
	n = l
y:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if a8 <= -1 {
		E = n
		goto h
	}
	o = n + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = o
	if uint32(o) < uint32(z) {
		n = o
		goto y
	}
	E = o
h:
	if D <= l1 {
		j = D
		c = E
		goto t
	}
	F = j
	goto p
u:
	k = 2
	goto a
v:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aq = ap & 63
	if ap&64 == 0 {
		C = aq
		goto z
	}
	A = 6
	B = c + 2
	ar = aq
A:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	at = int32(int64(as&63<<(uint(A)%32)) | int64(ar))
	if as&64 != 0 {
		A = A + 6
		B = B + 1
		ar = at
		goto A
	}
	C = at
z:
	au = 1
	av = int32(uint32(C) >> (uint(au) % 32))
	if C&au != 0 {
		goto B
	}
	aw = av
C:
	k = aw
	goto a
B:
	aw = 0 - av
	goto C
w:
	ay = ax
	goto x
D:
	aR = O
	goto g
s:
	aC = *(*int32)(unsafe.Add(a, uint32(aA)))
	e = aC + 1
	G = aC + -2
E:
	aD = e + -2
	*(*int32)(unsafe.Add(a, uint32(aA))) = aD
	H = -1
	aE = e + H
	aF = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	if H < aF {
		e = aE
		G = G + H
		goto E
	}
	switch int32(uint32(aF)>>3)&15 + -11 {
	case 0:
		q = -1
		goto b
	case 1:
		goto F
	case 2, 3:
		goto G
	default:
	}
	q = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = p
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	aO = a9 + q
	*(*int32)(unsafe.Add(a, uint32(aB))) = aO
	L = G
H:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	aQ = -1
	if aQ < aP {
		L = L + aQ
		goto H
	}
	N = p - aP<<1&14 + -2
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e+-3))))
	if uint32(ba) < 248 {
		goto I
	}
	O = -1
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = O
	if l1 < N {
		p = N
		goto r
	}
	goto D
F:
	q = -2
	goto b
G:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aH = aG & 63
	if aG&64 == 0 {
		K = aH
		goto K
	}
	I = e
	aI = aH
	J = 6
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aK = int32(int64(aJ&63<<(uint(J)%32)) | int64(aI))
	if aJ&64 != 0 {
		I = I + 1
		aI = aK
		J = J + 6
		goto L
	}
	K = aK
K:
	aL = 1
	aM = int32(uint32(K) >> (uint(aL) % 32))
	if K&aL != 0 {
		goto M
	}
	aN = 0 - aM
N:
	q = aN
	goto b
M:
	aN = aM
	goto N
I:
	O = aO
	goto J
}
func Fn1027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, d, e, H, I, o, p, g, c, q, r, s, t, u, h int32
	var v, J, w, K, b, x, y, z, A, i, j, k, f, L, N, O int32
	var l, B, P, C, n, D, E int32
	if l2 != 0 {
		goto e
	}
	b = 19731580
a:
	if b == 0 {
		goto c
	}
	x = l0 + 48
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < 1 {
		goto c
	}
	z = 16
	A = 0
	i = z
	j = A
	k = y
	f = A
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+j+16))))
	if N&l1 == 0 {
		n = k
		D = f
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	l = *(*int32)(unsafe.Add(a, uint32(O+i)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		C = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	C = P
h:
	*(*int32)(unsafe.Add(a, uint32(b+z+f<<2))) = l
	n = C
	D = f + 1
g:
	E = j + 1
	if E < n {
		i = i + 4
		j = E
		k = n
		f = D
		goto f
	}
c:
	return b
e:
	if !(-1 < l2) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(l2) {
		goto i
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	d = G + l2<<3
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if e == F {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = I + -1
	Fn2386(m, e)
	a = m.M
	g = e
j:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	c = g
k:
	q = l2 << 2
	if q == 0 {
		goto l
	}
	base.MemoryFill(m, c+16, int32(0), q)
l:
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	h = c + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	v = c + -4
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | J&3
	w = r + 3824
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	b = c
	goto a
d:
	b = 0
	goto a
m:
	p = Fn4493(m)
	a = m.M
	if p != 0 {
		c = p
		goto k
	}
	goto d
b:
	o = Fn4590(m, 19637168, l2)
	a = m.M
	if o != 0 {
		g = o
		goto j
	}
	goto d
i:
	if 536870907 < uint32(l2) {
		goto m
	}
	goto b
	goto b
}
func Fn1057(m *base.Module, l0 int32) float64 {
	a := m.M
	var d, k, e, f, l, n, o, g, p, A, q, h, i, b, r, s int32
	var t, B, u, C, v, w, D, x, E, y int32
	var F, j, G, z, c float64
	_ = G
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19579228 {
		goto d
	}
	k = 19579228
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto e
	}
	f = d
f:
	if f != k {
		goto g
	}
	i = 1
c:
	if i == 0 {
		goto h
	}
d:
	F = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	return F
h:
	b = Fn1056(m, l0)
	a = m.M
	if b == 0 {
		goto i
	}
	j = *(*float64)(unsafe.Add(a, uint32(b+16)))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		c = j
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		c = j
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return j
b:
	i = h
	goto c
e:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if o < 1 {
		h = n
		goto b
	}
	g = e + 16
	p = o
j:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A == k {
		goto k
	}
	q = p + -1
	if q == 0 {
		h = n
		goto b
	}
	g = g + 4
	p = q
	goto j
l:
	h = 0
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if l != 0 {
		f = l
		goto f
	}
	goto l
k:
	i = 1
	goto c
a:
	return c
i:
	t = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if u == t {
		v = t
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = C
m:
	if v != 0 {
		c = float64(-1)
		goto a
	}
	G = Fn1450(m, l0)
	a = m.M
	w = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if x == w {
		y = w
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = E
n:
	if y != 0 {
		goto o
	}
	z = float64(0)
p:
	c = z
	goto a
o:
	z = float64(-1)
	goto p
}
func Fn1071(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, e, h, i, d, j, k, f, b int32
	var l, n float64
	g = 0
	l = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	n = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, _consts[10]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if e == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = i + -1
	b = e
a:
	Fn2386(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+16))) = base.F64_neg(l)
	*(*float64)(unsafe.Add(a, uint32(b+8))) = base.F64_neg(n)
	return b
b:
	d = Fn2589(m, 24)
	a = m.M
	if d == 0 {
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = Fn1228(m, j)
		a = m.M
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19579228
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < f {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f + 1
	b = d
	goto a
}
func Fn1077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, e, h, i, d, j, k, f, b int32
	var l, n float64
	g = 0
	l = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	n = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, _consts[10]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if e == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = i + -1
	b = e
a:
	Fn2386(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+16))) = base.F64_neg(n)
	*(*float64)(unsafe.Add(a, uint32(b+8))) = l
	return b
b:
	d = Fn2589(m, 24)
	a = m.M
	if d == 0 {
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = Fn1228(m, j)
		a = m.M
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19579228
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < f {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f + 1
	b = d
	goto a
}
func Fn1105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, v, i, j, k, l, f, n, w, o, x, p, q, y int32
	var z, d, r, A, B, C, s, g, t, u, e int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn2863(m, 19579924, c)
	a = m.M
	if b == c {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if v&64 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(i+3836)))
	k = j + 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	n = b + -4
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l | w&3
	o = i + 3824
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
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
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, z, 16876201)
	a = m.M
	g = y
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
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = Fn3312(m, B, r, A)
	a = m.M
	s = C
g:
	g = s
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	e = b
	goto a
}
func Fn1107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, v, i, j, k, l, f, n, w, o, x, p, q, y int32
	var z, d, r, A, B, C, s, g, t, u, e int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn2863(m, 19580476, c)
	a = m.M
	if b == c {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if v&64 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(i+3836)))
	k = j + 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	n = b + -4
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l | w&3
	o = i + 3824
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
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
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, z, 16876201)
	a = m.M
	g = y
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
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = Fn3312(m, B, r, A)
	a = m.M
	s = C
g:
	g = s
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	e = b
	goto a
}
func Fn1108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, b, v, i, j, k, l, f, n, w, o, x, p, q, y int32
	var z, d, r, A, B, C, s, g, t, u, e int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn2863(m, 19580768, c)
	a = m.M
	if b == c {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if v&64 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(i+3836)))
	k = j + 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	n = b + -4
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l | w&3
	o = i + 3824
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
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
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, z, 16876201)
	a = m.M
	g = y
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
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = Fn3312(m, B, r, A)
	a = m.M
	s = C
g:
	g = s
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	e = b
	goto a
}
func Fn1162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, e, f, g, j, h, k, l, d int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	d = c
a:
	m.G0 = b + 16
	return d
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
b:
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4467(m, k, 17029328)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = l
	goto a
d:
	g = 0
	j = Fn2340(m, f, 19702160, b+12)
	a = m.M
	if j < g {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		d = h
		goto a
	}
	goto b
	goto b
}
func Fn1173(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, f, x, i, j, y, z, k, A, l, B, n, C, D, o int32
	var E, p, F, q, G, r, b, s, t, u, c, d, v, w, e int32
	g = 0
	h = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f < g {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = Fn508(m, x, f)
	a = m.M
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	u = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == 0 {
		e = g
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		e = d
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		e = d
		goto b
	}
	Fn2323(m, c)
	a = m.M
	e = d
b:
	return e
d:
	j = 0
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if k == j {
		l = j
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = A
e:
	B = Fn4470(m, l, y)
	a = m.M
	if B != 0 {
		goto f
	}
	n = 0
	C = *(*int32)(unsafe.Add(a, _consts[22]))
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if o == n {
		p = n
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = E
g:
	F = Fn4470(m, p, C)
	a = m.M
	if F == 0 {
		goto a
	}
f:
	q = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	r = G + 88
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if b == q {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	goto a
	goto a
}
func Fn1177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, k, s, t, l, n, o, i, u, c, e, v, w, x, f int32
	var y, z, A, p, j, B, d, g, C, D, E, h, q int32
	r = m.G0
	b = r - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if k == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
		*(*int32)(unsafe.Add(a, uint32(b))) = y
		p = 17010668
		j = 0
		B = m.G0
		d = B - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d))) = b
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
		g = Fn5126(m, p, j)
		a = m.M
		if g < j {
			h = j
		} else {
			if g != 0 {
				C = *(*int32)(unsafe.Add(a, uint32(d)+12))
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
				if g != 1 {
					E = Fn5128(m, d+8, d+4, 0, g)
					a = m.M
					h = E
				} else {
					D = Fn5127(m, d+8, d+4)
					a = m.M
					h = D
				}
			} else {
				h = 19619644
			}
		}
		m.G0 = d + 16
		q = h
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
		l = 17018005
		n = 16
		o = b + n
		i = 0
		u = m.G0
		c = u - n
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c))) = o
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
		e = Fn5126(m, l, i)
		a = m.M
		if e < i {
			f = i
		} else {
			if e != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)+12))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
				if e != 1 {
					x = Fn5128(m, c+8, c+4, 0, e)
					a = m.M
					f = x
				} else {
					w = Fn5127(m, c+8, c+4)
					a = m.M
					f = w
				}
			} else {
				f = 19619644
			}
		}
		m.G0 = c + 16
		q = f
	}
	m.G0 = b + 32
	return q
}
func Fn1235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, N, f, s, O, P, Q, R, n, o, S, b, e, c, T, U int32
	var g, h, V, W, t, u, p, d, v, w, i, x, y, j, X, Y int32
	var q, z, A, B, C, D, E, r, F, Z, G, aa, H, k, I, J int32
	var l int32
	var K int64
	_ = R
	if l3 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	N = m.G0
	f = N - 16
	m.G0 = f
	s = 1
	if l3 == 0 {
		n = s
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if O == 0 {
		n = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = Fn4454(m, Q, 16804549, f)
	a = m.M
	n = P
b:
	m.G0 = f + 16
	if n == 0 {
		return 0
	}
h:
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, o)
	a = m.M
	if b == o {
		l = o
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = K
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	*(*int64)(unsafe.Add(a, uint32(b+24))) = K
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(e)
	c = l2 & 2147483647
	if c != 0 {
		goto i
	}
	k = 19731580
c:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = k
	if k == 0 {
		goto j
	}
	return b
a:
	return l
i:
	if -1 < c {
		goto k
	}
	Fn4503(m, 16937735, 40)
	a = m.M
d:
	H = 0
l:
	k = H
	goto c
e:
	v = 0
	w = c
	i = v
	x = v
m:
	y = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	if x&y != 0 {
		q = y
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+85))))
	q = int32(uint32(Y&64) >> 6)
n:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = j
	A = w + -1
	if A != 0 {
		w = A
		i = i + 4
		x = q
		goto m
	}
	if q == 0 {
		H = d
		goto l
	}
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	r = d + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	F = d + -4
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | Z&3
	G = B + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	k = d
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	d = p
	goto e
k:
	if 20 < uint32(c) {
		goto p
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	g = U + c<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	if h == T {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = W + -1
	Fn2386(m, h)
	a = m.M
	p = h
	goto f
q:
	u = Fn4493(m)
	a = m.M
	if u != 0 {
		d = u
		goto e
	}
	goto d
g:
	t = Fn4590(m, 19637168, c)
	a = m.M
	if t != 0 {
		p = t
		goto f
	}
	goto d
p:
	if 536870907 < uint32(c) {
		goto q
	}
	goto g
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		l = e
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		l = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	l = e
	goto a
}
func Fn1240(m *base.Module, l0 int32) {
	a := m.M
	var e, b, k, l, n, f, c, g, h, d, o, p, i, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if e == 0 {
	} else {
		b = e
		for {
			k = *(*int32)(unsafe.Add(a, uint32(b+8)))
			*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23]))) = k
			l = *(*int32)(unsafe.Add(a, uint32(b+4)))
			n = *(*int32)(unsafe.Add(a, uint32(l+160)))
			m.T0[n].(func(*base.Module, int32))(m, b)
			a = m.M
			f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
			if f != 0 {
				b = f
				continue
			}
			break
			break
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24]))) = 0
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
	d = 544
	for {
		o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
		p = Fn5336(m)
		a = m.M
		Fn2930(m, l0, o, 1, base.B2i32(l0 == p))
		a = m.M
		i = -8
		j = d + i
		if j != i {
			d = j
			continue
		}
		break
		break
	}
	return
}
func Fn1346(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, s, t, f, u, g, v, w, x, h, d, b, i, j, k, l int32
	var y, n, z, o, p, q, c, r int32
	e = 0
	s = *(*int32)(unsafe.Add(a, _consts[22]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	f = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if f == e {
		g = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f+4)))
	g = u
b:
	v = Fn4470(m, g, s)
	a = m.M
	if v == 0 {
		goto c
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	h = x + 88
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	b = *(*int32)(unsafe.Add(a, uint32(d+36)))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		c = b
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		c = b
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = b
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	r = 0
e:
	return r
c:
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if n == l {
		o = l
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = z
f:
	if o != 0 {
		r = -1
		goto e
	}
	p = 19619644
	q = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < q {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = q + 1
	c = p
	goto a
}
func Fn1361(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, x, g, h, i, j, y, z, k, A, B, l, b, n int32
	var o, C, p, q, d, r, D, s, E, t, F, G, u, H, I, v int32
	var w int32
	e = 0
	f = -4
	c = l0 + f
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	g = x & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i + 4
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	k = z + 3824
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A + -1
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B & 1
	l = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == e {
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
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(C+84)))
	q = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
	} else {
		r = -4
		D = *(*int32)(unsafe.Add(a, uint32(l0+r)))
		s = D & r
		*(*int32)(unsafe.Add(a, uint32(s))) = d
		E = 0
		*(*int32)(unsafe.Add(a, uint32(q))) = E
		t = d + 4
		F = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = F&3 | s
		G = *(*int32)(unsafe.Add(a, _consts[10]))
		u = G + 3824
		H = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = H + -1
	}
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	v = I + 3752
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = w + -1
	}
	Fn2592(m, l0+(p<<17>>31-base.B2i32(p&24 != 0))<<3)
	a = m.M
	return
}
func Fn1406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, i, b, e, v, j, k, c, l, n, d, o, p, q int32
	var w, f, x, y, z, g, h, A, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(l2+-1) < 3 {
		goto d
	}
	t = Fn4626(m, 16782473, l2, 1, 3)
	a = m.M
	if t == 0 {
		return 0
	}
d:
	if l2 < 2 {
		goto e
	}
	u = 0
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	b = Fn3310(m, 16999617)
	a = m.M
	if b != 0 {
		goto f
	}
	q = -1
g:
	if q < 0 {
		r = u
		goto h
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 0
	switch l2 + -2 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		g = f
		h = f
	}
b:
	A = Fn1387(m, s, 1, w, g, h)
	a = m.M
	r = A
h:
	return r
f:
	e = 0
	v = *(*int32)(unsafe.Add(a, _consts[28]))
	if i != 0 {
		goto k
	}
	j = v
l:
	k = 0
	c = Fn3700(m, b, j, 1, k, k)
	a = m.M
	if c != 0 {
		goto m
	}
	d = -1
a:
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
	q = d
	goto g
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		d = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		d = e
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = e
	goto a
k:
	j = i
	goto l
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = z
	h = f
	goto b
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = y
	h = x
	goto b
}
func Fn1418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, H, I, J, i, j, K, L, N, k, l, O, d, P, Q int32
	var R, e, f, S, n, T, o, p, U, q, b, r, V, W, s, X int32
	var t, Y, u, Z, aa, v, ab, w, ac, g, ad, ae, x, af, y, ag int32
	var z, ah, A, c, B, C, D, E, ai, aj, h int32
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if F == 2 {
		h = 19619644
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	switch G {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = H
i:
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	d = 0
	switch int32(-1) {
	case 0:
		goto j
	case 1:
		goto k
	default:
		e = d
		f = d
	}
c:
	S = Fn1387(m, l, 1, O, e, f)
	a = m.M
	n = l0 + 8
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	o = Fn1371(m, T, S)
	a = m.M
	if o != 0 {
		q = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 2
	p = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*uint8)(unsafe.Add(a, uint32(U+34))) = uint8(p)
	q = p
l:
	b = q
d:
	if b != 0 {
		goto m
	}
	r = 0
	V = *(*int32)(unsafe.Add(a, _consts[22]))
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if s == r {
		t = r
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = X
n:
	Y = Fn4470(m, t, V)
	a = m.M
	if Y != 0 {
		goto e
	}
	u = 0
	Z = *(*int32)(unsafe.Add(a, _consts[33]))
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if v == u {
		w = u
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = ab
o:
	ac = Fn4470(m, w, Z)
	a = m.M
	if ac != 0 {
		goto e
	}
	g = 0
	ad = *(*int32)(unsafe.Add(a, _consts[29]))
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if x == g {
		y = g
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = af
p:
	ag = Fn4470(m, y, ad)
	a = m.M
	if ag == 0 {
		h = g
		goto a
	}
e:
	z = 0
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	A = ah + 88
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	if c == z {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	return 19619644
a:
	return h
m:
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
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, aj, 16792288)
	a = m.M
	h = ai
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = i + 34
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 2
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, N, 16879709)
	a = m.M
	b = L
	goto d
h:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, J, 17021110)
	a = m.M
	b = I
	goto d
q:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = k
	l = i
	goto i
j:
	R = *(*int32)(unsafe.Add(a, _consts[30]))
	e = R
	f = d
	goto c
k:
	P = *(*int32)(unsafe.Add(a, _consts[31]))
	Q = *(*int32)(unsafe.Add(a, _consts[30]))
	e = Q
	f = P
	goto c
}
func Fn1420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, f, v, w, g, x, h, y, i, z, A, j, B, k, C int32
	var d, D, E, l, F, n, G, o, H, p, c, q, r, s, t, I int32
	var J, e int32
	u = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if u == 2 {
		e = 19619644
		goto a
	}
	b = Fn1419(m, l0, 19583220, 1)
	a = m.M
	if b != 0 {
		goto e
	}
	f = 0
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if g == f {
		h = f
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = x
f:
	y = Fn4470(m, h, v)
	a = m.M
	if y != 0 {
		goto c
	}
	i = 0
	z = *(*int32)(unsafe.Add(a, _consts[33]))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if j == i {
		k = i
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = B
g:
	C = Fn4470(m, k, z)
	a = m.M
	if C != 0 {
		goto c
	}
	d = 0
	D = *(*int32)(unsafe.Add(a, _consts[29]))
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(E+88)))
	if l == d {
		n = d
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = F
h:
	G = Fn4470(m, n, D)
	a = m.M
	if G == 0 {
		e = d
		goto a
	}
c:
	o = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	p = H + 88
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if c == o {
		goto b
	}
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
b:
	return 19619644
a:
	return e
e:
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
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, J, 16792288)
	a = m.M
	e = I
	goto a
}
func Fn1456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, b, f, o, p, q, r, s, c, d, e, t, u int32
	var g, v, h, w, i int32
	_ = s
	if l0 == 19603868 {
		goto d
	}
	if l2 == 0 {
		goto a
	}
	j = 148
	k = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	l = *(*int32)(unsafe.Add(a, _consts[34]))
	if k == l {
		goto c
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if uint32(d) < 2 {
		g = d
		goto e
	}
	e = 0
	t = Fn4626(m, 16800183, d, e, 1)
	a = m.M
	if t == e {
		i = e
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g = u
e:
	if 1 <= g {
		goto g
	}
	h = 0
h:
	w = Fn1457(m, l0, h)
	a = m.M
	i = w
f:
	return i
c:
	n = m.G0
	b = n - 16
	m.G0 = b
	f = 1
	if l2 == 0 {
		c = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if o == 19611248 {
		goto i
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	c = 0
b:
	m.G0 = b + 16
	if c != 0 {
		goto a
	}
	return 0
d:
	if l2 == 0 {
		goto a
	}
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if p == 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16800183
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = Fn4454(m, r, 16804505, b)
	a = m.M
	c = q
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	h = v
	goto h
}
func Fn1463(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, e float32
	var l, g, h, i, c, d, j, n, k, o, p int32
	b = base.F32_demote_f64(l0)
	if base.F64_eq(base.F64_abs(l0), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	if base.F32_ne(base.F32_abs(b), math.Float32frombits(uint32(0x7f800000))) == 0 {
		l = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, l, 16800417)
		a = m.M
		return -1
	}
b:
	if base.F64_eq(l0, l0) != 0 {
		e = b
		goto a
	}
	if base.I64_reinterpret_f64(l0)&2251799813685248 != 0 {
		e = b
		goto a
	}
	g = base.I32_reinterpret_f32(b)
	if g&4194303 != 0 {
		goto c
	}
	f = b
d:
	e = f
a:
	if l2 != 0 {
		goto e
	}
	h = 3
f:
	i = l1 + h
	c = base.I32_reinterpret_f32(e)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(c)
	if l2 != 0 {
		goto g
	}
	d = -1
h:
	j = i + d
	n = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(n)
	k = j + d
	o = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(o)
	p = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(p)
	return 0
c:
	f = base.F32_reinterpret_i32(g & -4194305)
	goto d
e:
	h = 0
	goto f
g:
	d = 1
	goto h
}
func Fn1465(m *base.Module, l0 int32, l1 int32) float64 {
	e := m.M
	var f, b, g, q, c, d, h, a, i int32
	var j, k, l, n, o float64
	var p int64
	f = l0 + base.B2i32(l1 != 0)
	b = int32(*(*uint8)(unsafe.Add(e, uint32(f))))
	if l1 != 0 {
		g = -1
	} else {
		g = 1
	}
	q = int32(*(*uint8)(unsafe.Add(e, uint32(f+g))))
	c = b<<8&768 | q
	d = base.I32_extend8_s(b)
	h = 31
	a = int32(uint32(b)>>2) & h
	if a != h {
		k = base.F64_mul(base.F64_convert_i32_u(c), float64(0.0009765625))
		if a != 0 {
			l = base.F64_add(k, float64(1))
		} else {
			l = k
		}
		if a != 0 {
			i = a + -15
		} else {
			i = -14
		}
		n = Fn9450(m, l, i)
		e = m.M
		if d < 0 {
			o = base.F64_neg(n)
		} else {
			o = n
		}
		return o
	}
	if c != 0 {
		if -1 < d {
			p = 9218868437227405312
		} else {
			p = -4503599627370496
		}
		return base.F64_reinterpret_i64(base.I64_extend_i32_u(c)<<42 | p)
	}
	if -1 < d {
		j = math.Float64frombits(uint64(0x7ff0000000000000))
	} else {
		j = math.Float64frombits(uint64(0xfff0000000000000))
	}
	return j
}
func Fn1497(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, z, n, Y, A, o, Z, g, p, aa, q, B, ab, C, ac, d int32
	var r, D, E, ad, ae, F, af, G, ag, h, i, ah, ai, H, c, I int32
	var J, K, L, N, s, O, aj, P, ak, b, t, al, am, an, ao, u int32
	var Q, R, ap, S, T, aq, U, e, ar, as, v, at, w, j, au, V int32
	var av, aw, W, f, ax, ay, x, az, y, k, aA, X, aB int32
	_, _ = av, aB
	l = Fn5319(m)
	a = m.M
	if l != 0 {
		goto h
	}
	r = 0
i:
	if r == 0 {
		goto j
	}
	if 1 <= r {
		goto k
	}
	return 0
j:
	ag = 0
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	if i == ag {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35]))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36]))) = ai + -1
	Fn2386(m, i)
	a = m.M
	c = i
m:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	s = c + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	O = c + -4
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | aj&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = I
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = I
	P = J + 3824
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	b = c
n:
	if b == 0 {
		goto d
	}
	if b == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l0 == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if al&536870912 != 0 {
		goto p
	}
o:
	if t == 19614240 {
		goto q
	}
	am = Fn2866(m, t, 19614240)
	a = m.M
	if am == 0 {
		goto e
	}
q:
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, an, 16789825)
	a = m.M
	u = -1
f:
	if -1 < u {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	aw = Fn4477(m)
	a = m.M
	W = Fn5319(m)
	a = m.M
	if W == 0 {
		goto a
	}
	f = Fn1956(m, W, 19698520)
	a = m.M
	if f == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+87))))
	if ay&2 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if x+-1 < 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+12)))
	y = x<<2 + az + -4
	k = x
s:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if aA == l0 {
		goto t
	}
	X = k + -1
	if X < 1 {
		goto a
	}
	y = y + -4
	k = X
	goto s
h:
	z = Fn1956(m, l, 19698520)
	a = m.M
	if z != 0 {
		g = z
		goto u
	}
	n = -1
	Y = Fn4469(m)
	a = m.M
	if Y != 0 {
		d = n
		goto c
	}
	A = 0
	o = Fn1692(m, A)
	a = m.M
	if o == A {
		d = n
		goto c
	}
	Z = Fn1960(m, l, 19698520, o)
	a = m.M
	if Z < 0 {
		d = n
		goto c
	}
	g = o
u:
	p = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if p+-1 < 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g+12)))
	q = p<<2 + aa + -4
	B = p
w:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if ab == l0 {
		d = 1
		goto c
	}
	C = B + -1
	if 1 <= C {
		q = q + -4
		B = C
		goto w
	}
v:
	ac = Fn1701(m, g, l0)
	a = m.M
	d = ac >> 31
c:
	r = d
	goto i
k:
	D = 16777674
	E = Fn9540(m, D)
	a = m.M
	if -1 < E {
		goto x
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, ae, 16876201)
	a = m.M
	G = ad
y:
	return G
x:
	F = 0
	af = Fn3308(m, D, E, 1, F, F)
	a = m.M
	G = af
	goto y
l:
	H = Fn4588(m, 19611248)
	a = m.M
	if H != 0 {
		c = H
		goto m
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto n
r:
	ap = Fn2334(m, b)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	aq = Fn4477(m)
	a = m.M
	U = Fn5319(m)
	a = m.M
	if U == 0 {
		goto b
	}
	e = Fn1956(m, U, 19698520)
	a = m.M
	if e == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&2 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if v+-1 < 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+12)))
	w = v<<2 + at + -4
	j = v
z:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if au == l0 {
		goto A
	}
	V = j + -1
	if V < 1 {
		goto b
	}
	w = w + -4
	j = V
	goto z
p:
	ao = Fn1983(m, b, l0, 1, 0)
	a = m.M
	u = ao
	goto f
e:
	Fn4503(m, 16937485, 4369)
	a = m.M
	u = -1
	goto f
B:
	return ap
b:
	Fn4456(m, aq)
	a = m.M
	goto B
A:
	av = Fn1707(m, e, j+-1, j, 0)
	a = m.M
	goto b
C:
	return 0
a:
	Fn4456(m, aw)
	a = m.M
	goto C
t:
	aB = Fn1707(m, f, k+-1, k, 0)
	a = m.M
	goto a
}
func Fn1520(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, r, i, b, j, s, t, k, u, l, n, c, v, d, o int32
	var p, e, q, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h != 0 {
		e = h
		goto b
	}
	f = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if i == f {
		g = f
		goto c
	}
	b = i
e:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < j {
		goto f
	}
	if j == 1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+28)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	k = t & -2
	u = *(*int32)(unsafe.Add(a, uint32(k+120)))
	if uint32(k+u<<1+128) <= uint32(s) {
		goto d
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l != 0 {
		b = l
		goto e
	}
	g = f
c:
	return g
b:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
g:
	g = e
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if n != 0 {
		e = n
		goto b
	}
	c = Fn4477(m)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn1510(m, v&-2)
	a = m.M
	if d != 0 {
		goto h
	}
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
i:
	if d == 0 {
		g = f
		goto c
	}
	e = d
	goto b
a:
	goto i
h:
	Fn4456(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	*(*int32)(unsafe.Add(a, uint32(d+12))) = b
	goto a
}
func Fn1530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, A, d, f, g, B, C, o, c, p, q, r, s, t, h, u int32
	var D, v, E, b, i, F, G, H, I, j, w, x, k, J, K, L int32
	var N, l, y, z, e int32
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 19604592 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(n+84)))
	if A&536870912 == 0 {
		e = 19620436
		goto a
	}
g:
	d = 0
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	if g == d {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))) = C + -1
	Fn2386(m, g)
	a = m.M
	c = g
i:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	h = c + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	u = c + -4
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | D&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = p
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = p
	v = q + 3824
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	b = c
j:
	if b == 0 {
		e = d
		goto a
	}
	if b == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l0 == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if F&536870912 != 0 {
		goto l
	}
k:
	if i == 19614240 {
		goto m
	}
	G = Fn2866(m, i, 19614240)
	a = m.M
	if G == 0 {
		goto b
	}
m:
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, H, 16789825)
	a = m.M
	j = -1
c:
	if -1 < j {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		e = d
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x == 0 {
		goto d
	}
	e = d
a:
	return e
h:
	o = Fn4588(m, 19611248)
	a = m.M
	if o != 0 {
		c = o
		goto i
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto j
d:
	Fn2323(m, b)
	a = m.M
	e = d
	goto a
n:
	if b == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l1 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if J&536870912 != 0 {
		goto p
	}
o:
	if k == 19614240 {
		goto q
	}
	K = Fn2866(m, k, 19614240)
	a = m.M
	if K == 0 {
		goto e
	}
q:
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, L, 16789825)
	a = m.M
	l = -1
f:
	if l <= -1 {
		goto r
	}
	return b
l:
	I = Fn1983(m, b, l0, 1, 0)
	a = m.M
	j = I
	goto c
b:
	Fn4503(m, 16937485, 4369)
	a = m.M
	j = -1
	goto c
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		e = d
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		e = d
		goto a
	}
	goto d
p:
	N = Fn1983(m, b, l1, 1, 0)
	a = m.M
	l = N
	goto f
e:
	Fn4503(m, 16937485, 4369)
	a = m.M
	l = -1
	goto f
}
func Fn1539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, E, b, o, p, F, g, j, G, c, k, H, I, J, q, r int32
	var d, K, s, t, L, u, N, v, w, O, x, y, z, P, e, A int32
	var B, C, h, i, l, D, Q, R, S, f int32
	_, _ = O, S
	n = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	p = Fn1534(m, o, l1, 1, b+12)
	a = m.M
	if p == -2 {
		f = n
		goto a
	}
	if p < 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = F
a:
	m.G0 = b + 16
	return f
g:
	g = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if g == 0 {
		goto h
	}
	j = b + 12
	G = m.G0
	c = G - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if k == 19614240 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if H&536870912 != 0 {
		goto b
	}
	I = Fn2866(m, k, 19614240)
	a = m.M
	if I != 0 {
		goto b
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = -1
e:
	m.G0 = c + 16
	if l < 0 {
		f = 0
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D != 0 {
		f = D
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = Fn4454(m, R, 16928826, b)
	a = m.M
	f = Q
	goto a
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if J != 19646544 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if q != -1 {
		z = q
		goto f
	}
i:
	r = Fn2347(m, l1)
	a = m.M
	if r != -1 {
		z = r
		goto f
	}
	d = Fn4477(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	if K == s {
		goto j
	}
	Fn4456(m, d)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = -1
	goto e
f:
	P = Fn1934(m, g, l1, z, c+12)
	a = m.M
	if P != -3 {
		goto k
	}
	h = 0
	i = -1
d:
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	l = i
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if t != 19614240 {
		goto l
	}
	v = 17017318
	w = s
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	O = Fn4454(m, w, v, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
	goto c
l:
	L = Fn2866(m, t, 19614240)
	a = m.M
	if L != 0 {
		goto n
	}
	u = 17017359
o:
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	v = u
	w = N
	goto m
n:
	u = 17017318
	goto o
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		A = 0
		h = A
		i = A
		goto d
	}
	B = 1
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		h = e
		i = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	h = e
	i = B
	goto d
}
func Fn1563(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, i, c, e, j, k, l, f, n, o, d int32
	_, _ = i, l
	g = m.G0
	b = g - 32
	m.G0 = b
	if uint32(l0) < 8 {
		c = *(*int32)(unsafe.Add(a, _consts[10]))
		e = c + l0<<2
		j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
		if j != 0 {
			f = 0
			*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = f
			n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
			o = n & base.I32_rotl(int32(-2), l0)
			*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint8(o)
			d = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
			k = *(*int32)(unsafe.Add(a, _consts[0]))
			l = Fn4454(m, k, 16935185, b+16)
			a = m.M
			d = -1
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		h = *(*int32)(unsafe.Add(a, _consts[0]))
		i = Fn4454(m, h, 16935326, b)
		a = m.M
		d = -1
	}
	m.G0 = b + 32
	return d
}
func Fn1626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if g&16 != 0 {
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, h, 16797094)
	a = m.M
	return -1
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l1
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
	Fn2323(m, b)
	a = m.M
a:
	return 0
}
func Fn1707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, f, b, n, o, p, q, c, d, g, h, r, s int32
	var e int32
	_, _ = k, p
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&2 == 0 {
		k = 0
		l = m.G0
		f = 16
		b = l - f
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937432
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1095
		n = *(*int32)(unsafe.Add(a, _consts[2]))
		o = *(*int32)(unsafe.Add(a, _consts[7]))
		p = Fn4459(m, n, o, 16855515, b)
		a = m.M
		m.G0 = b + f
		return -1
	}
	if l0 != l3 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn1703(m, l0, 0, q)
	a = m.M
	if c != 0 {
		goto c
	}
	return -1
a:
	return e
b:
	if l3 != 0 {
		goto d
	}
	r = Fn1708(m, l0, l1, l2, 0)
	a = m.M
	return r
c:
	d = Fn1708(m, l0, l1, l2, c)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		e = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		e = d
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return d
d:
	s = Fn1708(m, l0, l1, l2, l3)
	a = m.M
	e = s
	goto a
}
func Fn1865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, d, e, g, h, i, j, k, l, n, o, b int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = l2 & 2147483647
	if l3 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if e != 0 {
		goto c
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return b
b:
	switch d {
	case 0:
		b = 19674560
		goto a
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = Fn4454(m, n, 16914400, c)
	a = m.M
	b = o
	goto a
c:
	g = Fn889(m, e, l0, l1, d, l3)
	a = m.M
	b = g
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	l = Fn1864(m, l0, j, k)
	a = m.M
	b = l
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn577(m, h)
	a = m.M
	b = i
	goto a
}
func Fn1885(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, p, q, h, r, i, c, j, d, s, k, l, t, u int32
	var v, n, w, x, y, b, o, z int32
	_ = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[39]))
	if g == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	q = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, p)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h&4 == 0 {
		goto d
	}
	r = Fn4585(m, l0)
	a = m.M
	if r == 0 {
		goto b
	}
	i = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		goto b
	}
	j = -4
	d = l0 + j
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	k = s & j
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	l = c + 4
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t&3 | k
	u = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	n = v + 3824
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w + -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x & 1
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
e:
	return
a:
	return
d:
	if 15 < uint32(h) {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if !(99 < uint32(o)) {
		z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		*(*int32)(unsafe.Add(a, uint32(l0))) = z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = l0
		return
	}
f:
	Fn2592(m, l0)
	a = m.M
	goto a
}
func Fn1964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, K, o, g, h, p, q, r, i, s, L, t, j, k, N, O int32
	var P, u, c, Q, R, S, v, w, T, d, U, x, y, b, V, z int32
	var A, W, B, X, C, D, Y, E, F, G, H, I, l, J, n, Z int32
	var aa, ab, e int32
	_, _, _ = O, S, Y
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if K&32 != 0 {
		goto g
	}
	if f == 19614240 {
		goto h
	}
	o = 19614240
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto i
	}
	h = f
j:
	if h != o {
		goto k
	}
	k = 1
d:
	if k == 0 {
		goto l
	}
h:
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, N, 16789825)
	a = m.M
	return -1
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
m:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + 1
n:
	T = m.G0
	d = T - 16
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if U != 19646544 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if x != -1 {
		n = x
		goto e
	}
o:
	y = Fn2347(m, l1)
	a = m.M
	if y != -1 {
		n = y
		goto e
	}
	b = Fn4477(m)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	if V == z {
		goto p
	}
	Fn4456(m, b)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if H != 0 {
		goto f
	}
	Fn2323(m, l1)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		e = -1
		goto a
	}
	l = -1
	J = I + l
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	if J != 0 {
		e = l
		goto a
	}
	Fn2323(m, l2)
	a = m.M
	e = l
a:
	m.G0 = d + 16
	return e
l:
	O = 0
	P = m.G0
	u = 16
	c = P - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2799
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	S = Fn4459(m, Q, R, 16855515, c)
	a = m.M
	m.G0 = c + u
	return -1
c:
	k = j
	goto d
i:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if r < 1 {
		j = q
		goto c
	}
	i = g + 16
	s = r
q:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if L == o {
		goto r
	}
	t = s + -1
	if t == 0 {
		j = q
		goto c
	}
	i = i + 4
	s = t
	goto q
s:
	j = 0
	goto c
k:
	p = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if p != 0 {
		h = p
		goto j
	}
	goto s
r:
	k = 1
	goto d
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if Z != 19614452 {
		goto t
	}
	aa = Fn1961(m, l0, l1, n, l2)
	a = m.M
	e = aa
	goto a
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A != 19614240 {
		goto u
	}
	C = 17017318
	D = z
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	Y = Fn4454(m, D, C, d)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
	goto b
u:
	W = Fn2866(m, A, 19614240)
	a = m.M
	if W != 0 {
		goto w
	}
	B = 17017359
x:
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	C = B
	D = X
	goto v
w:
	B = 17017318
	goto x
t:
	ab = Fn1962(m, l0, l1, n, l2)
	a = m.M
	e = ab
	goto a
}
func Fn1973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var l, c, d, e, f, h, g, i, j, k, a int32
	l = m.G0
	c = l - 16
	m.G0 = c
	d = -1
	e = Fn2347(m, l1)
	b = m.M
	if e == d {
		a = d
	} else {
		f = Fn1934(m, l0, l1, e, c+12)
		b = m.M
		if f == -3 {
			a = d
		} else {
			h = 0
			if f == -1 {
				a = h
			} else {
				g = *(*int32)(unsafe.Add(b, uint32(c)+12))
				if g == 0 {
					a = h
				} else {
					i = -1
					j = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, g, l3)
					b = m.M
					if j == i {
						a = i
					} else {
						if j < 1 {
							a = 0
						} else {
							k = int32(*(*uint8)(unsafe.Add(b, uint32(l0+16))))
							if k == 0 {
							} else {
								Fn1942(m, k, 2, l0, l1, 0)
								b = m.M
							}
							Fn1972(m, l0, e, f, g)
							b = m.M
							a = 1
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return a
}
func Fn1992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, d, aa, s, t, b, ab, u, v, ac, w, ad, x, y, ae, z int32
	var j, A, B, af, e, i, ag, C, k, l, D, E, F, n, G, ah int32
	var H, o, p, ai, aj, ak, I, f, al, am, an, J, K, ao, g, ap int32
	var L, N, c, aq, O, P, ar, Q, as, R, S, at, T, U, V, W int32
	var X, q, Y, r, au, av, aw, h int32
	_, _, _, _ = ae, aj, an, at
	if l2 != 0 {
		goto i
	}
	Z = m.G0
	d = Z - 16
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aa != 19646544 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if s != -1 {
		B = s
		goto e
	}
j:
	t = Fn2347(m, l1)
	a = m.M
	if t != -1 {
		B = t
		goto e
	}
	b = Fn4477(m)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	if ab == u {
		goto k
	}
	Fn4456(m, b)
	a = m.M
	e = -1
a:
	m.G0 = d + 16
	return e
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if ag&32 != 0 {
		goto l
	}
	if i == 19614240 {
		goto m
	}
	C = 19614240
	k = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if k != 0 {
		goto n
	}
	l = i
o:
	if l != C {
		goto p
	}
	p = 1
f:
	if p == 0 {
		goto q
	}
m:
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ai, 16789825)
	a = m.M
	return -1
e:
	af = Fn1970(m, l0, l1, B)
	a = m.M
	e = af
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v != 19614240 {
		goto r
	}
	x = 17017318
	y = u
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	ae = Fn4454(m, y, x, d)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		e = -1
		goto a
	}
	j = -1
	A = z + j
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		e = j
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = j
	goto a
r:
	ac = Fn2866(m, v, 19614240)
	a = m.M
	if ac != 0 {
		goto t
	}
	w = 17017359
u:
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	x = w
	y = ad
	goto s
t:
	w = 17017318
	goto u
l:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = J + 1
v:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < K {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = K + 1
w:
	ao = m.G0
	g = ao - 16
	m.G0 = g
	ap = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ap != 19646544 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if L != -1 {
		r = L
		goto g
	}
x:
	N = Fn2347(m, l1)
	a = m.M
	if N != -1 {
		r = N
		goto g
	}
	c = Fn4477(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	if aq == O {
		goto y
	}
	Fn4456(m, c)
	a = m.M
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	if W != 0 {
		goto h
	}
	Fn2323(m, l1)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < X {
		h = -1
		goto b
	}
	q = -1
	Y = X + q
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y
	if Y != 0 {
		h = q
		goto b
	}
	Fn2323(m, l2)
	a = m.M
	h = q
b:
	m.G0 = g + 16
	return h
q:
	aj = 0
	ak = m.G0
	I = 16
	f = ak - I
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2799
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	an = Fn4459(m, al, am, 16855515, f)
	a = m.M
	m.G0 = f + I
	return -1
d:
	p = o
	goto f
n:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if F < 1 {
		o = E
		goto d
	}
	n = k + 16
	G = F
z:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah == C {
		goto A
	}
	H = G + -1
	if H == 0 {
		o = E
		goto d
	}
	n = n + 4
	G = H
	goto z
B:
	o = 0
	goto d
p:
	D = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if D != 0 {
		l = D
		goto o
	}
	goto B
A:
	p = 1
	goto f
g:
	au = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if au != 19614452 {
		goto C
	}
	av = Fn1961(m, l0, l1, r, l2)
	a = m.M
	h = av
	goto b
y:
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if P != 19614240 {
		goto D
	}
	R = 17017318
	S = O
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	at = Fn4454(m, S, R, g)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
	goto c
D:
	ar = Fn2866(m, P, 19614240)
	a = m.M
	if ar != 0 {
		goto F
	}
	Q = 17017359
G:
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	R = Q
	S = as
	goto E
F:
	Q = 17017318
	goto G
C:
	aw = Fn1962(m, l0, l1, r, l2)
	a = m.M
	h = aw
	goto b
}
func Fn2002(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, q, r, f, b, s, t, u, d, c, g, h, i, j, e int32
	var k, v, l, w, n int32
	_, _ = q, u
	if l0 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&32 != 0 {
		goto b
	}
a:
	q = 0
	r = m.G0
	f = 16
	b = r - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4552
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = Fn4459(m, s, t, 16855515, b)
	a = m.M
	m.G0 = b + f
	return 0
b:
	d = 0
	c = Fn2003(m, l0, d)
	a = m.M
	if c == d {
		n = d
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(g+3836)))
	i = h + 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = c + -8
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	k = c + -4
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j | v&3
	l = g + 3824
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	n = c
c:
	return n
}
func Fn2015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, g, n, b, h, c, i, j, o, p, d, k, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 19611248 {
		goto d
	}
	if f != 19614240 {
		goto e
	}
d:
	l = Fn1983(m, l0, l1, 1, 0)
	a = m.M
	d = l
b:
	if d != 0 {
		e = 0
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
f:
	e = l0
c:
	return e
e:
	g = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	h = Fn2340(m, l1, 19715004, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == g {
		goto a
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
	m.G0 = b + 16
	if h < 0 {
		e = g
		goto c
	}
	if h != 0 {
		o = Fn1983(m, l0, l1, 1, 0)
		a = m.M
		d = o
		goto b
	}
	p = Fn1997(m, l0, l1, 1)
	a = m.M
	d = p
	goto b
}
func Fn2043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, I, h, i, r, J, K, L, N, s, e, o, O, b, p, P int32
	var Q, R, t, u, d, S, v, w, T, x, U, y, z, V, A, B int32
	var C, W, f, D, E, F, j, k, l, n, q, G, H, c int32
	_ = V
	g = 0
	I = m.G0
	h = I - 16
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == g {
		c = g
		goto a
	}
	r = 4
	J = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&r == 0 {
		c = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if L != 2 {
		c = g
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	s = 16
	e = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	o = h + 12
	O = m.G0
	b = O - s
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if p == 19614240 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if P&536870912 != 0 {
		goto b
	}
	Q = Fn2866(m, p, 19614240)
	a = m.M
	if Q != 0 {
		goto b
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	l = -1
e:
	m.G0 = b + 16
	if l != 1 {
		c = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = Fn2344(m, n, N, 2)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		c = q
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		c = q
		goto a
	}
	Fn2323(m, n)
	a = m.M
	c = q
a:
	m.G0 = h + 16
	return c
b:
	R = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if R != 19646544 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if t != -1 {
		C = t
		goto f
	}
g:
	u = Fn2347(m, e)
	a = m.M
	if u != -1 {
		C = u
		goto f
	}
	d = Fn4477(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	if S == v {
		goto h
	}
	Fn4456(m, d)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	l = -1
	goto e
f:
	W = Fn1934(m, i, e, C, b+12)
	a = m.M
	if W != -3 {
		goto i
	}
	j = 0
	k = -1
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	l = k
	goto e
h:
	w = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if w != 19614240 {
		goto j
	}
	y = 17017318
	z = v
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	V = Fn4454(m, z, y, b)
	a = m.M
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
	goto c
j:
	T = Fn2866(m, w, 19614240)
	a = m.M
	if T != 0 {
		goto l
	}
	x = 17017359
m:
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	y = x
	z = U
	goto k
l:
	x = 17017318
	goto m
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		D = 0
		j = D
		k = D
		goto d
	}
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		j = f
		k = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	j = f
	k = E
	goto d
}
func Fn2049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, d, f, g, h, i, j, r, k, s, l, n, o, p int32
	var q int32
	b = Fn591(m, l0)
	a = m.M
	if b == 0 {
		return -1
	}
	e = Fn592(m, b)
	a = m.M
	if e != 0 {
		goto c
	}
	i = 1
d:
	j = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if k == j {
		l = j
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = s
e:
	if l != 0 {
		goto f
	}
	n = i
g:
	o = n
h:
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
	return o
c:
	c = e
i:
	d = Fn597(m, l1, c)
	a = m.M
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
	if d <= 0 {
		o = d
		goto h
	}
	h = Fn592(m, b)
	a = m.M
	if h != 0 {
		c = h
		goto i
	}
	i = d
	goto d
f:
	n = -1
	goto g
}
func Fn2078(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, h, t, u, c, i, v, w, j, e, x, k, y int32
	var l, z, d, n, A, B, g, o, p, f int32
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r != 0 {
		e = Fn2021(m, l0)
		a = m.M
		if e != 0 {
			x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			k = 12
			y = *(*int32)(unsafe.Add(a, uint32(x+k)))
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
			l = b + 16
			z = m.G0
			d = z - 48
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
			n = d + k
			Fn3245(m, n)
			a = m.M
			A = Fn3325(m, n, 17017149, l)
			a = m.M
			if -1 < A {
				B = Fn3264(m, d+12)
				a = m.M
				g = B
			} else {
				Fn3249(m, d+12)
				a = m.M
				g = 0
			}
			m.G0 = d + 48
			o = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < o {
				f = g
			} else {
				p = o + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = p
				if p != 0 {
					f = g
				} else {
					Fn2323(m, e)
					a = m.M
					f = g
				}
			}
		} else {
			f = 0
		}
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		h = 12
		t = *(*int32)(unsafe.Add(a, uint32(s+h)))
		*(*int32)(unsafe.Add(a, uint32(b))) = t
		u = m.G0
		c = u - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		i = c + h
		Fn3245(m, i)
		a = m.M
		v = Fn3325(m, i, 17019819, b)
		a = m.M
		if -1 < v {
			w = Fn3264(m, c+12)
			a = m.M
			j = w
		} else {
			Fn3249(m, c+12)
			a = m.M
			j = 0
		}
		m.G0 = c + 48
		f = j
	}
	m.G0 = b + 32
	return f
}
func Fn2097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, q, r, f, b, s, t, u, d, c, g, h, i, j, e int32
	var k, v, l, w, n int32
	_, _ = q, u
	if l0 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&32 != 0 {
		goto b
	}
a:
	q = 0
	r = m.G0
	f = 16
	b = r - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4552
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = Fn4459(m, s, t, 16855515, b)
	a = m.M
	m.G0 = b + f
	return 0
b:
	d = 0
	c = Fn2003(m, l0, d)
	a = m.M
	if c == d {
		n = d
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(g+3836)))
	i = h + 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = c + -8
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	k = c + -4
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j | v&3
	l = g + 3824
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	n = c
c:
	return n
}
func Fn2109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, f, B, k, C, l, g, D, E, h, F, G, n, H, o, c int32
	var b, p, I, q, J, K, i, r, s, t, u, v, w, j, x, L int32
	var y, N, d, e, z int32
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A != 19614240 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B != 0 {
		goto e
	}
	if f != 19614240 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		z = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	return l1
f:
	return z
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 19614240 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if D&536870912 != 0 {
		goto c
	}
	E = Fn2866(m, g, 19614240)
	a = m.M
	if E != 0 {
		goto c
	}
	e = 19620436
d:
	z = e
	goto f
e:
	if f == 19611248 {
		goto i
	}
	if f != 19614240 {
		goto b
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if C != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(l <= 1073741823) {
		return l0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
	return l0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h == 19614240 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if F&536870912 != 0 {
		goto g
	}
	G = Fn2866(m, h, 19614240)
	a = m.M
	if G == 0 {
		e = 19620436
		goto d
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n != 19614240 {
		goto j
	}
	o = 1
k:
	c = 0
	b = Fn2003(m, l0, o)
	a = m.M
	if b == c {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 19611248 {
		goto l
	}
	if p != 19614240 {
		goto m
	}
l:
	I = Fn1983(m, b, l1, 1, 0)
	a = m.M
	i = I
h:
	if i == 0 {
		goto n
	}
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		d = c
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = 0
	goto d
j:
	H = Fn2866(m, n, 19614240)
	a = m.M
	o = base.B2i32(H != 0)
	goto k
a:
	e = d
	goto d
n:
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	x = b + -4
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | L&3
	y = t + 3824
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	d = b
	goto a
m:
	q = Fn2360(m, l1, 19715004)
	a = m.M
	if q < 0 {
		goto o
	}
	if q != 0 {
		J = Fn1983(m, b, l1, 1, 0)
		a = m.M
		i = J
		goto h
	}
	K = Fn1997(m, b, l1, 1)
	a = m.M
	i = K
	goto h
}
func Fn2140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, c, k, d, a, f, e, g, l, n, h, o, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	if l3 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l3+8)))
	d = k + l2
a:
	a = 0
	f = Fn4625(m, l1, l2, a, l3, 19616180, 1, 2, a, a, c+8)
	b = m.M
	if f == a {
		i = a
		goto c
	}
	e = f
	g = d
d:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	if g == 1 {
		h = 19619644
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(e+4)))
	h = n
e:
	o = Fn1982(m, l0, l, h)
	b = m.M
	i = o
c:
	m.G0 = c + 16
	return i
b:
	if l1 == 0 {
		d = l2
		goto a
	}
	if 2 <= uint32(l2+-1) {
		d = l2
		goto a
	}
	e = l1
	g = l2
	goto d
}
func Fn2158(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, d, w, g, h, i, j, x, k, y, z, l, A, B int32
	var C, n, D, E, o, p, e, q, F, r, G, s, H, I, t, J int32
	var K, u, v int32
	b = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c&1 != 0 {
		n = c
	} else {
		f = -4
		d = l0 + f
		w = *(*int32)(unsafe.Add(a, uint32(d)))
		g = w & f
		h = l0 + -8
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(g))) = i
		j = i + 4
		x = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = x&3 | g
		k = 1
		*(*int32)(unsafe.Add(a, uint32(b))) = c | k
		y = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = y
		z = *(*int32)(unsafe.Add(a, _consts[10]))
		l = z + 3824
		A = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = A + -1
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = B & k
		Fn519(m, l0+16)
		a = m.M
		C = *(*int32)(unsafe.Add(a, uint32(b)))
		n = C
	}
	if n&2 == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(l0+40)))
		Fn2582(m, D)
		a = m.M
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(E+84)))
	p = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		q = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		r = F & q
		*(*int32)(unsafe.Add(a, uint32(r))) = e
		G = 0
		*(*int32)(unsafe.Add(a, uint32(p))) = G
		s = e + 4
		H = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = H&3 | r
		I = *(*int32)(unsafe.Add(a, _consts[10]))
		t = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	u = K + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2592(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	return
}
func Fn2180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, f, k, c, l, g, d int32
	e = -1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b = l1 + base.B2i32(h == 64)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch i + -63 {
	case 0, 3, 35, 36:
		c = 1
		goto a
	default:
		d = e
	case 9, 38, 41:
		goto e
	case 10, 13, 15, 17, 39, 42, 45, 47:
		goto f
	case 18, 37, 50:
		goto g
	case 27:
		goto h
	}
b:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	d = g
	goto b
a:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if l != 0 {
		d = e
		goto b
	}
	g = c
	goto c
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	switch j + -100 {
	case 0:
		goto i
	default:
		d = e
		goto b
	case 2:
		f = 8
		goto d
	}
g:
	c = 8
	goto a
f:
	c = 4
	goto a
e:
	c = 2
	goto a
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if k == 0 {
		g = f
		goto c
	}
	c = f
	goto a
i:
	f = 16
	goto d
}
func Fn2197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, t, b, u, v, f, w, G, k, H, l, x, y, I, z, J int32
	var K, A, n, B, L, d, g, o, c, p, C, D, h, q, r, e int32
	var i, N, O, j, s, P, Q, R, S, T, U, E int32
	F = m.G0
	t = 16
	b = F - t
	m.G0 = b
	u = b + 12
	v = b + 8
	f = b + 4
	w = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	if w != 19619644 {
		goto g
	}
	l = 1
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	x = l
i:
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if y != 19619644 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = x >> 31 & 2147483647
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if z != 19619644 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J>>31 ^ 2147483647
m:
	n = 0
b:
	if 0 <= n {
		goto n
	}
	E = -1
o:
	m.G0 = b + 16
	return E
n:
	B = l0 + 28
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	g = b + 12
	o = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if -1 < p {
		goto p
	}
	C = p + d
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if -1 < C {
		goto c
	}
	D = c >> 31
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = D
c:
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	if -1 < h {
		goto r
	}
	q = h + d
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	if -1 < q {
		e = q
		goto d
	}
	r = c >> 31
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	e = r
d:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if -1 < c {
		goto t
	}
	if e < i {
		goto u
	}
	j = 0
a:
	s = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S + Q*P
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = T * U
	E = 0
	goto o
e:
	n = A
	goto b
g:
	G = Fn4095(m, w, f)
	a = m.M
	if G == 0 {
		A = -1
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == -2147483648 {
		l = -2147483647
		goto h
	}
	if k != 0 {
		x = k
		goto i
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, H, 16851345)
	a = m.M
	n = -1
	goto b
f:
	A = -1
	goto e
j:
	I = Fn4095(m, y, u)
	a = m.M
	if I == 0 {
		goto f
	}
	goto k
l:
	K = Fn4095(m, z, v)
	a = m.M
	if K != 0 {
		goto m
	}
	goto f
p:
	if p < d {
		goto c
	}
	D = c>>31 + d
	goto q
r:
	if h < d {
		e = h
		goto d
	}
	r = c>>31 + d
	goto s
t:
	if i < e {
		goto v
	}
	j = 0
	goto a
u:
	N = base.I32_div_s(i+(e^-1), 0-c)
	j = N + 1
	goto a
v:
	O = base.I32_div_s(e+(i^-1), c)
	j = O + 1
	goto a
}
func Fn2238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, g, h, q, b, r, d, s, t, u, v, w, i, x, j int32
	var y, z, k, A, l, n, o, B, C, p, D, f int32
	_, _ = w, A
	e = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if uint32(g) <= uint32(e) {
		goto a
	}
	if uint32(e) < uint32(g+-16384) {
		goto a
	}
	h = 16796784
	q = m.G0
	b = q - 112
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if uint32(b) < uint32(r) {
		goto c
	}
	d = c + 44
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s != 0 {
		j = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	t = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	u = base.I32_div_s(t-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int32)(unsafe.Add(a, _consts[41]))
	w = Fn4459(m, c, v, 16832682, b+16)
	a = m.M
	i = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + i
	j = i
d:
	m.G0 = b + 112
	if j != 0 {
		f = 0
		goto b
	}
a:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == l {
		f = l
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if B&32 != 0 {
		p = 0
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = C
e:
	D = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, l1, l2&2147483647, l3)
	a = m.M
	f = D
b:
	m.G0 = e
	return f
c:
	y = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	z = base.I32_div_s(y-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	k = b + 32
	A = Fn9512(m, k, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, c, p, h, q, i, j, r, s, t, k, u, K, v, l, n int32
	var L, w, x, N, O, y, P, z, A, Q, R, e, B, C, d, D int32
	var S, T, E, U, F, V, G, W, X, Y, Z, aa, ab, ac, H, o int32
	var ad, b, f, ae, af, ag, g, I int32
	J = m.G0
	c = J - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if h == 19619052 {
		goto c
	}
	q = 19619052
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto f
	}
	j = h
g:
	if j != q {
		goto h
	}
	n = 1
d:
	if n == 0 {
		goto i
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = *(*int32)(unsafe.Add(a, uint32(L)))
	x = Fn9540(m, w)
	a = m.M
	if -1 < x {
		goto j
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, O, 16876201)
	a = m.M
	z = N
k:
	I = z
l:
	m.G0 = c + 16
	return I
i:
	A = 19712964
	Q = 0
	R = m.G0
	e = R - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if C == Q {
		goto m
	}
	d = C
n:
	D = int32(*(*int8)(unsafe.Add(a, uint32(d+38))))
	if 2 < D {
		goto o
	}
	if D == 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+28)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	E = T & -2
	U = *(*int32)(unsafe.Add(a, uint32(E+120)))
	if uint32(E+U<<1+128) <= uint32(S) {
		goto e
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if F != 0 {
		d = F
		goto n
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(B+8)))
	G = V + 3844
p:
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	X = Fn510(m, W, A, e+12)
	a = m.M
	if X != 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4462(m, Y, A)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	H = 17007393
	o = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	f = Fn5126(m, H, o)
	a = m.M
	if f < o {
		g = o
		goto a
	}
	if f != 0 {
		goto r
	}
	g = 19619644
a:
	m.G0 = b + 16
	I = g
	goto l
b:
	n = l
	goto d
f:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if t < 1 {
		l = s
		goto b
	}
	k = i + 16
	u = t
s:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K == q {
		goto t
	}
	v = u + -1
	if v == 0 {
		l = s
		goto b
	}
	k = k + 4
	u = v
	goto s
u:
	l = 0
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if r != 0 {
		j = r
		goto g
	}
	goto u
t:
	n = 1
	goto d
j:
	y = 0
	P = Fn3308(m, w, x, 1, y, y)
	a = m.M
	z = P
	goto k
e:
	G = d + 16
	goto p
r:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if f == 1 {
		af = Fn5127(m, b+8, b+4)
		a = m.M
		g = af
		goto a
	}
	ag = Fn5128(m, b+8, b+4, 0, f)
	a = m.M
	g = ag
	goto a
}
func Fn2302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, s, t, u, v, V, W, w, x, X, Y, y, o, p, Z int32
	var c, aa, z, g, ab, ac, b, A, ad, h, i, ae, af, B, d, C int32
	var D, E, F, G, q, H, ag, I, ah, r, J, K, L, N, ai, j int32
	var aj, ak, al, am, an, ao, ap, O, k, aq, P, Q, R, S, T, ar int32
	var U, as, l int32
	var f, at int64
	_ = ap
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	s = 1
	t = int32(uint32(n)>>14)&s + base.B2i32(n&24 != e)
	u = 3
	v = t << (uint(u) % 32)
	V = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = (V + W*s + u) & -4
	if n&4 == e {
		o = w
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	X = *(*int32)(unsafe.Add(a, uint32(x+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(x+12)))
	y = X + Y
	o = w + y<<2 + (y+3)&-4 + 4
c:
	p = Fn2589(m, o+v)
	a = m.M
	if p != 0 {
		goto d
	}
	Z = Fn4493(m)
	a = m.M
	b = Z
e:
	if b == 0 {
		l = e
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b+17))) = f
	*(*int64)(unsafe.Add(a, uint32(b+12))) = f
	*(*int64)(unsafe.Add(a, uint32(b+28))) = f
	*(*int64)(unsafe.Add(a, uint32(b+36))) = f
	*(*int64)(unsafe.Add(a, uint32(b+44))) = f
	A = b + 8
	ad = 0
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	if i == ad {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36]))) = af + -1
	Fn2386(m, i)
	a = m.M
	d = i
g:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	q = d + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = q
	H = d + -4
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | ag&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = C
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = C
	I = D + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = q
	r = d
h:
	*(*int32)(unsafe.Add(a, uint32(A))) = r
	if r != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		l = e
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		l = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return l
d:
	if t == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
j:
	c = p + v
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aa&64 == 0 {
		goto k
	}
	Fn4586(m, c)
	a = m.M
k:
	z = o + -8
	if z == 0 {
		goto l
	}
	base.MemoryFill(m, c+8, int32(0), z)
l:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ab != 0 {
		goto m
	}
	if 1073741823 < g {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
n:
	Fn2386(m, c)
	a = m.M
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if ac&4 == 0 {
		goto p
	}
	Fn2054(m, c, l0)
	a = m.M
p:
	b = c
	goto e
m:
	if 1073741823 < g {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
q:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	goto o
f:
	B = Fn4588(m, 19611248)
	a = m.M
	if B != 0 {
		d = B
		goto g
	}
	Fn1928(m, 19614452)
	a = m.M
	r = 0
	goto h
i:
	L = 2
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = m.G0
	j = ai - 16
	m.G0 = j
	aj = *(*int32)(unsafe.Add(a, uint32(N+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&32 != 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, al, 16779191)
	a = m.M
b:
	m.G0 = j + 16
	k = b + -8
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if aq == 0 {
		goto s
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[42])))
	if an == 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = L
		ao = *(*int32)(unsafe.Add(a, _consts[0]))
		ap = Fn4454(m, ao, 16935095, j)
		a = m.M
		goto b
	}
	O = N + 16
	at = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(O))) = at | int64(1)<<(uint(base.I64_extend_i32_u(L))%64)
	goto b
t:
	l = b
	goto a
s:
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	T = b + -4
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | ar&3
	U = P + 3824
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = k
	goto t
}
func Fn2336(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, n, o, p, q, g, r, h, s, t, u, c, i, j, v int32
	var f, k, l, d int32
	_ = q
	e = 0
	b = Fn2334(m, l0)
	a = m.M
	if b == e {
		d = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if n&64 == 0 {
		goto d
	}
	return b
a:
	return d
d:
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&16 != 0 {
		goto e
	}
	q = Fn4492(m)
	a = m.M
	c = 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	if c == 0 {
		d = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f = Fn3342(m, c+16, v, 0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		d = f
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = f
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if g&64 == 0 {
		goto f
	}
	if g&32 == 0 {
		goto g
	}
	h = b + 20
h:
	s = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = Fn770(m, h, s)
	a = m.M
	c = t
	goto b
f:
	u = Fn3363(m, b, 16913536, 128)
	a = m.M
	c = u
	goto b
g:
	r = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h = r
	goto h
}
func Fn2347(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, c, b, h, u, v, w, x, i, e, j, k, y, l, z, A int32
	var n, o, d, p, B, q, r, C, f, s, D, E, F, G, H, g int32
	_ = H
	t = m.G0
	c = t - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if h == 0 {
		goto e
	}
	u = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	g = u
a:
	m.G0 = c + 16
	return g
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if v&2 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = *(*int32)(unsafe.Add(a, uint32(b+180)))
	i = x + -1
	e = w + i*28
	j = e + 91548
	if 10 < uint32(i) {
		goto g
	}
	k = e + 97240
h:
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if y == b {
		goto i
	}
	l = k
j:
	z = *(*int32)(unsafe.Add(a, uint32(l+16)))
	n = z
k:
	if n != 0 {
		goto b
	}
	o = 0
	d = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if d&4096 != 0 {
		f = o
		goto c
	}
	if d&512 != 0 {
		q = d
		goto l
	}
	p = b + 84
	*(*int32)(unsafe.Add(a, uint32(p))) = d | 256
	Fn2388(m, b)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	q = B
l:
	if q&4096 != 0 {
		f = o
		goto c
	}
	r = 1
	C = Fn2917(m, b, r, r)
	a = m.M
	f = C
c:
	if f < 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if s == 0 {
		goto b
	}
	D = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	g = D
	goto a
d:
	g = -1
	goto a
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = Fn4454(m, G, 17025215, c)
	a = m.M
	goto d
f:
	A = *(*int32)(unsafe.Add(a, uint32(b+132)))
	n = A
	goto k
g:
	k = j
	goto h
i:
	l = j
	goto j
}
func Fn2350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, N, O, s, P, t, Q, u, R, v, b, o, d, S, w, p int32
	var q, T, h, U, x, V, e, y, z, f, i, A, B, C, r, D int32
	var W, X, E, F, Y, g, Z, aa, ab, ac, ad, c, j, ae, af, ag int32
	var ah, G, H, I, ai, aj, J, k, K, L, l int32
	n = 0
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if s == n {
		t = n
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = P
h:
	Q = Fn4470(m, t, N)
	a = m.M
	if Q == 0 {
		l = n
		goto b
	}
	u = 0
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	v = R + 88
	b = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[20]))
	if b == o {
		c = o
		goto a
	}
	if d == 0 {
		c = o
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	w = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if w&67108864 == 0 {
		goto i
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	T = Fn4006(m, q, 2)
	a = m.M
	if T == p {
		goto j
	}
	h = q + 88
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	V = *(*int32)(unsafe.Add(a, _consts[41]))
	e = Fn3310(m, 16900528)
	a = m.M
	if e == x {
		goto e
	}
	Fn4458(m, q, V, e)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	f = 0
	Fn4471(m, 16900479, f)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if i == f {
		c = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		c = f
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		c = f
		goto a
	}
	Fn2323(m, i)
	a = m.M
	j = 0
f:
	if j == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if ae != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if af != 0 {
		goto c
	}
	ag = Fn2355(m, b, 19717060, l1)
	a = m.M
	if ag != 0 {
		goto k
	}
	ah = Fn2355(m, b, 19717656, l0)
	a = m.M
	if ah == 0 {
		goto c
	}
k:
	G = 1
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		l = G
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		l = G
		goto b
	}
	Fn2323(m, b)
	a = m.M
	return 1
b:
	return l
c:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	J = aj + 88
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = b
	if k == ai {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto g
	}
	Fn2323(m, k)
	a = m.M
g:
	l = u
	goto b
a:
	j = c
	goto f
i:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if Y&64 != 0 {
		goto l
	}
	g = b
m:
	Z = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	if -1 < aa {
		goto d
	}
	if -1 < w {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if ab&1073741824 == 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if ac&64 == 0 {
		goto d
	}
	ad = Fn2866(m, g, d)
	a = m.M
	j = ad
	goto f
j:
	C = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if C < 1 {
		c = p
		goto a
	}
	r = d + 16
	D = C
n:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	X = Fn4470(m, b, W)
	a = m.M
	if X != 0 {
		goto o
	}
	E = D + -1
	if E == 0 {
		c = p
		goto a
	}
	r = r + 4
	D = E
	goto n
o:
	j = 1
	goto f
d:
	c = base.B2i32(g == d)
	goto a
l:
	g = F
	goto m
}
func Fn2352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, g, h, u, v, i, w, b, d, j, k, l, e, x, y, n int32
	var z, o, A, p, B, q, c, r, s, f int32
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(t+32)))
	if g != 0 {
		goto c
	}
	h = Fn9540(m, l1)
	a = m.M
	if -1 < h {
		goto d
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, v, 16876201)
	a = m.M
	b = u
e:
	if b != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
a:
	return f
c:
	l = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	if l == 0 {
		goto g
	}
	return 1
f:
	d = Fn2340(m, l0, b, l2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		f = d
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		f = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return d
d:
	i = 0
	w = Fn3308(m, l1, h, 1, i, i)
	a = m.M
	b = w
	goto e
g:
	e = 0
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if n == e {
		o = e
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = z
h:
	A = Fn4470(m, o, x)
	a = m.M
	if A == 0 {
		return -1
	}
	p = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	q = B + 88
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if c == p {
		goto b
	}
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
	f = e
	goto a
}
func Fn2372(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, i, j, k, l, n, d, e, o, p, b int32
	if l0 == 19571608 {
		return 0
	}
	f = 1
	if l0 == 19571624 {
		b = f
		goto a
	}
	if l0 == 19619644 {
		b = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+36)))
	if h != 0 {
		d = h
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if i == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		d = j
		goto b
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if k != 0 {
		goto e
	}
	return 0
a:
	return b
b:
	e = m.T0[d].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = 0
	if e < o {
		goto f
	}
	p = base.B2i32(e == o)
g:
	b = p
	goto a
e:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == l {
		b = l
		goto a
	}
	d = n
	goto b
f:
	p = e
	goto g
}
func Fn2395(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, n, o, p, f, c, g, d, q, h, i, r, s, t, j int32
	var u, v, k, w, b int32
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 1 {
		b = e
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
		if o&16 != 0 {
			b = e
		} else {
			p = Fn4585(m, l0)
			a = m.M
			if p == 0 {
			} else {
				f = l0 + -8
				c = *(*int32)(unsafe.Add(a, uint32(f)))
				if c == 0 {
				} else {
					g = -4
					d = l0 + g
					q = *(*int32)(unsafe.Add(a, uint32(d)))
					h = q & g
					*(*int32)(unsafe.Add(a, uint32(h))) = c
					i = c + 4
					r = *(*int32)(unsafe.Add(a, uint32(i)))
					*(*int32)(unsafe.Add(a, uint32(i))) = r&3 | h
					s = 0
					*(*int32)(unsafe.Add(a, uint32(f))) = s
					t = *(*int32)(unsafe.Add(a, _consts[10]))
					j = t + 3824
					u = *(*int32)(unsafe.Add(a, uint32(j)))
					*(*int32)(unsafe.Add(a, uint32(j))) = u + -1
					v = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d))) = v & 1
				}
			}
			k = 1
			w = *(*int32)(unsafe.Add(a, uint32(l0)))
			if 1073741823 < w {
				b = k
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
				b = k
			}
		}
	}
	return b
}
func Fn2399(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, i, y, z, o, ab, b, p, ac, d, q, ad, ae, af, A, B int32
	var j, g, ag, C, D, ah, E, ai, F, G, aj, H, I, J, ak, al int32
	var e, r, K, am, L, an, N, O, P, k, l, ao, ap, Q, f, R int32
	var S, T, U, s, V, aq, W, ar, n, as, c, t, at, u, X, au int32
	var Y, av, aw, Z, ax, aa, v, ay, az, w, h int32
	_, _ = aj, ak
	x = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if i == x {
		b = x
		goto c
	}
	y = i + 96
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		b = z
		goto c
	}
	o = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = o
	if o != 0 {
		b = o
		goto c
	}
	Fn4460(m, i)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(i+96)))
	b = ab
c:
	if b == 0 {
		return 0
	}
	p = 19698520
	ac = m.G0
	d = ac - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if q == 19614240 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if ad&536870912 != 0 {
		goto d
	}
	ae = Fn2866(m, q, 19614240)
	a = m.M
	if ae != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	e = 0
a:
	m.G0 = d + 16
	if e != 0 {
		c = e
		goto h
	}
	r = -1
	K = 0
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, uint32(am+88)))
	if L == K {
		N = K
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = an
i:
	if N != 0 {
		h = r
		goto b
	}
	O = 0
	P = 0
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	if l == P {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44]))) = ap + -1
	Fn2386(m, l)
	a = m.M
	f = l
k:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = *(*int32)(unsafe.Add(a, uint32(R+3836)))
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = f + -8
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	V = f + -4
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aq&3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = O
	*(*int32)(unsafe.Add(a, uint32(f+8))) = O
	W = R + 3824
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	n = f
l:
	if n == 0 {
		h = r
		goto b
	}
	as = Fn1946(m, b, 19698520, n)
	a = m.M
	if as < 0 {
		h = r
		goto b
	}
	c = n
h:
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if t+-1 < 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	u = t<<2 + at + -4
	X = t
n:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if au == l0 {
		h = 1
		goto b
	}
	Y = X + -1
	if 1 <= Y {
		u = u + -4
		X = Y
		goto n
	}
m:
	if l0 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+84)))
	if aw&33554432 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z + 1
o:
	ax = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = c + 8
	v = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ax <= v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = v + 1
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(ay+v<<2))) = l0
	w = 0
f:
	h = w >> 31
b:
	return h
d:
	af = *(*int32)(unsafe.Add(a, _consts[45]))
	if af != 19646544 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, _consts[46]))
	if A != -1 {
		J = A
		goto g
	}
q:
	B = Fn2347(m, p)
	a = m.M
	if B != -1 {
		J = B
		goto g
	}
	j = 0
	g = Fn4477(m)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(g+4)))
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	if ag == C {
		goto r
	}
	Fn4456(m, g)
	a = m.M
	e = j
	goto a
g:
	ak = Fn1934(m, b, p, J, d+12)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = al
	goto a
r:
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if D != 19614240 {
		goto s
	}
	F = 17017318
	G = C
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	aj = Fn4454(m, G, F, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		e = j
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		e = j
		goto a
	}
	Fn2323(m, g)
	a = m.M
	e = j
	goto a
s:
	ah = Fn2866(m, D, 19614240)
	a = m.M
	if ah != 0 {
		goto u
	}
	E = 17017359
v:
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	F = E
	G = ai
	goto t
u:
	E = 17017318
	goto v
w:
	n = P
	goto l
j:
	Q = Fn4588(m, 19608672)
	a = m.M
	if Q == 0 {
		goto w
	}
	f = Q
	goto k
e:
	Fn4503(m, 16937432, 569)
	a = m.M
	w = -1
	goto f
p:
	az = Fn1700(m, c, l0)
	a = m.M
	w = az
	goto f
}
func Fn2401(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, e, n, b, f, o, g, c, p, h, q, i, r, j, s, d int32
	var k, t int32
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l+164)))
	if e == 0 {
		goto a
	}
	n = m.T0[e].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	if n != 0 {
		goto a
	}
	d = 0
b:
	k = l0 + 116
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1+-8))) = d | t
	return
a:
	b = *(*int32)(unsafe.Add(a, uint32(l1+-8)))
	if b == 0 {
		d = 0
		goto b
	}
	f = b + 4
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	g = -4
	c = l1 + g
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = p & g
	*(*int32)(unsafe.Add(a, uint32(f))) = o&3 | h
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	i = q + 3824
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r + -1
	j = 1
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s & j
	d = j
	goto b
}
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, j, n, s, o, b, t, c, z, A, B, C, D, d, u, k int32
	var v, e, E, F, w, G, H, I, f, p, x, q, g, y, h, J int32
	var K, L, N, O, i, l int32
	r = 0
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	if j == r {
		l = r
		goto a
	}
	if l3 != 0 {
		goto g
	}
	n = 0
h:
	s = 1
	o = n + s
	b = 0
	if o < s {
		goto i
	}
	t = n + b
j:
	c = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[48])))
	if c == 0 {
		d = b
		goto b
	}
	if l2 != 0 {
		goto k
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+65))))
	if z != 0 {
		d = b
		goto b
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == b {
		goto l
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+64))))
	if 1&(B^1) == 0 {
		d = b
		goto b
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if C < 1 {
		goto m
	}
	d = b
b:
	if d != 0 {
		l = d
		goto a
	}
	if j != o {
		n = o
		goto h
	}
	p = 0
n:
	x = 1
	q = p + x
	g = 0
	if q < x {
		goto o
	}
	y = p + g
p:
	h = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[48])))
	if h == 0 {
		i = g
		goto c
	}
	if l2 != 0 {
		goto q
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h+65))))
	if J != 0 {
		i = g
		goto c
	}
q:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == g {
		goto r
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+64))))
	if 1&(L^1) == 0 {
		i = g
		goto c
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(h+60)))
	if N < 1 {
		i = g
		goto c
	}
	O = Fn2463(m, h, int32(uint32(l0+4194303)>>22), l1, l4)
	a = m.M
	i = O
c:
	if i != 0 {
		l = i
		goto a
	}
	if j != q {
		p = q
		goto n
	}
e:
	return 0
a:
	return l
g:
	if l3 < 1 {
		goto s
	}
	u = l3 + -1
t:
	if uint32(j) <= uint32(u) {
		goto e
	}
	k = 0
	if l3 < 1 {
		goto u
	}
	v = l3 + -1
v:
	e = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[48])))
	if e == 0 {
		f = k
		goto d
	}
	if l2 != 0 {
		goto w
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e+65))))
	if E != 0 {
		f = k
		goto d
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F == l3 {
		goto x
	}
	w = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e+64))))
	if base.B2i32(l3 == w)&(G^1) == w {
		f = k
		goto d
	}
x:
	if l3 != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if H < 1 {
		goto f
	}
	f = k
d:
	if f != 0 {
		l = f
		goto a
	}
	goto e
i:
	t = 132
	goto j
m:
	D = Fn2463(m, c, int32(uint32(l0+4194303)>>22), l1, l4)
	a = m.M
	d = D
	goto b
s:
	u = 132
	goto t
u:
	v = 132
	goto v
f:
	I = Fn2463(m, e, int32(uint32(l0+4194303)>>22), l1, l4)
	a = m.M
	f = I
	goto d
o:
	y = 132
	goto p
}
func Fn2541(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, t, Z, b, c, aa, ab, u, ac, v, ad, w, x, y, z, ae int32
	var A, af, ag, e, k, B, C, D, E, F, f, l, n, ah, ai, aj int32
	var G, ak, al, H, am, o, j, I, an, J, ao, K, ap, aq, p, ar int32
	var g, L, as, at, h, au, av, N, O, P, Q, aw, q, r, R, ax int32
	var S, ay, T, az, aA, i, aB, U, V, W, X, aC, s, Y int32
	_ = ar
	if l1 == 0 {
		goto a
	}
	d = (l1 + -1) & -4194304
	if d == 0 {
		goto a
	}
	t = d + int32(uint32(l1-d)>>15)*60
	Z = *(*int32)(unsafe.Add(a, uint32(t+128)))
	b = t - Z
	c = b + 124
	aa = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if aa != 19624704 {
		goto i
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if ab != 0 {
		goto j
	}
	u = b + 144
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(u))) = l1
	v = b + 148
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	w = ad + -1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(w)
	if w&65535 != 0 {
		goto a
	}
	x = b + 138
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = y & 253
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(z)
	ae = *(*int32)(unsafe.Add(a, uint32(b+168)))
	if y&1 != 0 {
		f = 74
		goto b
	}
	A = 73
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b+132))))
	if af&4 != 0 {
		f = A
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+156)))
	e = ag + 3
	k = int32(uint32(e) >> 2)
	if 19 < uint32(e) {
		goto k
	}
	B = 1
	if 7 < uint32(e) {
		goto l
	}
	C = B
m:
	f = C
b:
	l = ae + f*12
	n = l + 712
	ah = *(*int32)(unsafe.Add(a, uint32(l+720)))
	if 32768 < uint32(ah) {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+716)))
	if ai != c {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if aj != c {
		goto c
	}
	G = b + 139
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	al = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if uint32(al) < 4097 {
		goto n
	}
	H = 8
o:
	am = ak&1 | H
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(am)
	Y = 168
	o = *(*int32)(unsafe.Add(a, uint32(b+Y)))
	j = base.I32_div_s(n-o+-712, int32(12))
	I = o + Y
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(an) <= uint32(j) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = j
p:
	J = o + 172
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(j) <= uint32(ao) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = j
d:
	return
a:
	return
i:
	aA = m.G0
	i = aA - 16
	m.G0 = i
	aB = *(*int32)(unsafe.Add(a, uint32(b+160)))
	U = l1 - aB
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if V == 0 {
		goto q
	}
	W = -1
	s = U & int32(int64(W<<(uint(V)%32))^int64(W))
f:
	Fn2434(m, c, d, l1-s, l1)
	a = m.M
	m.G0 = i + 16
	goto a
j:
	at = m.G0
	h = at - 16
	m.G0 = h
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if au&2 == 0 {
		r = l1
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+160)))
	N = l1 - av
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if O == 0 {
		goto s
	}
	P = -1
	q = N & int32(int64(P<<(uint(O)%32))^int64(P))
g:
	r = l1 - q
r:
	R = b + 144
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	S = b + 148
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	T = ay + -1
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(T)
	if T&65535 != 0 {
		goto t
	}
	Fn2432(m, c)
	a = m.M
h:
	m.G0 = h + 16
	return
k:
	if 32771 < uint32(e) {
		f = A
		goto b
	}
	if uint32(e) < 68 {
		goto u
	}
	D = k
v:
	E = D + -1
	F = base.I32_clz(E)
	f = int32(uint32(E)>>(uint(29-F)%32))&3 - F<<2 + 121
	goto b
l:
	C = (k + B) & 14
	goto m
u:
	D = (k + 3) & 60
	goto v
e:
	goto d
c:
	*(*uint8)(unsafe.Add(a, uint32(b+138))) = uint8(z)
	K = b + 168
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn2485(m, n, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	p = aq + 20
	ar = Fn2486(m, c, p)
	a = m.M
	g = (b + 123) & -4194304
	L = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if L != 0 {
		goto w
	}
	Fn2487(m, g, p)
	a = m.M
	goto d
n:
	H = 32
	goto o
w:
	as = *(*int32)(unsafe.Add(a, uint32(g+80)))
	if L == as {
		Fn2488(m, g, p)
		a = m.M
		goto d
	}
	Fn2489(m, g, 0)
	a = m.M
	goto e
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if Q != 0 {
		aw = base.I32_rem_u_s(N, Q)
		q = aw
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	Fn2427(m, 21, 17037643, h)
	a = m.M
	q = 0
	goto g
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if az&1 == 0 {
		goto h
	}
	Fn2433(m, c)
	a = m.M
	goto h
q:
	X = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if X != 0 {
		aC = base.I32_rem_u_s(U, X)
		s = aC
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	Fn2427(m, 21, 17037643, i)
	a = m.M
	s = 0
	goto f
}
func Fn2545(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, t, Z, b, c, aa, ab, u, ac, v, ad, w, x, y, z, ae int32
	var A, af, ag, e, k, B, C, D, E, F, f, l, n, ah, ai, aj int32
	var G, ak, al, H, am, o, j, I, an, J, ao, K, ap, aq, p, ar int32
	var g, L, as, at, h, au, av, N, O, P, Q, aw, q, r, R, ax int32
	var S, ay, T, az, aA, i, aB, U, V, W, X, aC, s, Y int32
	_ = ar
	if l1 == 0 {
		goto a
	}
	d = (l1 + -1) & -4194304
	if d == 0 {
		goto a
	}
	t = d + int32(uint32(l1-d)>>15)*60
	Z = *(*int32)(unsafe.Add(a, uint32(t+128)))
	b = t - Z
	c = b + 124
	aa = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if aa != 19624704 {
		goto i
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if ab != 0 {
		goto j
	}
	u = b + 144
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(u))) = l1
	v = b + 148
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	w = ad + -1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(w)
	if w&65535 != 0 {
		goto a
	}
	x = b + 138
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = y & 253
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(z)
	ae = *(*int32)(unsafe.Add(a, uint32(b+168)))
	if y&1 != 0 {
		f = 74
		goto b
	}
	A = 73
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b+132))))
	if af&4 != 0 {
		f = A
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+156)))
	e = ag + 3
	k = int32(uint32(e) >> 2)
	if 19 < uint32(e) {
		goto k
	}
	B = 1
	if 7 < uint32(e) {
		goto l
	}
	C = B
m:
	f = C
b:
	l = ae + f*12
	n = l + 712
	ah = *(*int32)(unsafe.Add(a, uint32(l+720)))
	if 32768 < uint32(ah) {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+716)))
	if ai != c {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if aj != c {
		goto c
	}
	G = b + 139
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	al = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if uint32(al) < 4097 {
		goto n
	}
	H = 8
o:
	am = ak&1 | H
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(am)
	Y = 168
	o = *(*int32)(unsafe.Add(a, uint32(b+Y)))
	j = base.I32_div_s(n-o+-712, int32(12))
	I = o + Y
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(an) <= uint32(j) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = j
p:
	J = o + 172
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(j) <= uint32(ao) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = j
d:
	return
a:
	return
i:
	aA = m.G0
	i = aA - 16
	m.G0 = i
	aB = *(*int32)(unsafe.Add(a, uint32(b+160)))
	U = l1 - aB
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if V == 0 {
		goto q
	}
	W = -1
	s = U & int32(int64(W<<(uint(V)%32))^int64(W))
f:
	Fn2434(m, c, d, l1-s, l1)
	a = m.M
	m.G0 = i + 16
	goto a
j:
	at = m.G0
	h = at - 16
	m.G0 = h
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if au&2 == 0 {
		r = l1
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+160)))
	N = l1 - av
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if O == 0 {
		goto s
	}
	P = -1
	q = N & int32(int64(P<<(uint(O)%32))^int64(P))
g:
	r = l1 - q
r:
	R = b + 144
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	S = b + 148
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	T = ay + -1
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(T)
	if T&65535 != 0 {
		goto t
	}
	Fn2432(m, c)
	a = m.M
h:
	m.G0 = h + 16
	return
k:
	if 32771 < uint32(e) {
		f = A
		goto b
	}
	if uint32(e) < 68 {
		goto u
	}
	D = k
v:
	E = D + -1
	F = base.I32_clz(E)
	f = int32(uint32(E)>>(uint(29-F)%32))&3 - F<<2 + 121
	goto b
l:
	C = (k + B) & 14
	goto m
u:
	D = (k + 3) & 60
	goto v
e:
	goto d
c:
	*(*uint8)(unsafe.Add(a, uint32(b+138))) = uint8(z)
	K = b + 168
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn2485(m, n, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	p = aq + 20
	ar = Fn2486(m, c, p)
	a = m.M
	g = (b + 123) & -4194304
	L = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if L != 0 {
		goto w
	}
	Fn2487(m, g, p)
	a = m.M
	goto d
n:
	H = 32
	goto o
w:
	as = *(*int32)(unsafe.Add(a, uint32(g+80)))
	if L == as {
		Fn2488(m, g, p)
		a = m.M
		goto d
	}
	Fn2489(m, g, 0)
	a = m.M
	goto e
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if Q != 0 {
		aw = base.I32_rem_u_s(N, Q)
		q = aw
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	Fn2427(m, 21, 17037643, h)
	a = m.M
	q = 0
	goto g
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if az&1 == 0 {
		goto h
	}
	Fn2433(m, c)
	a = m.M
	goto h
q:
	X = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if X != 0 {
		aC = base.I32_rem_u_s(U, X)
		s = aC
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	Fn2427(m, 21, 17037643, i)
	a = m.M
	s = 0
	goto f
}
func Fn2549(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, t, Z, b, c, aa, ab, u, ac, v, ad, w, x, y, z, ae int32
	var A, af, ag, e, k, B, C, D, E, F, f, l, n, ah, ai, aj int32
	var G, ak, al, H, am, o, j, I, an, J, ao, K, ap, aq, p, ar int32
	var g, L, as, at, h, au, av, N, O, P, Q, aw, q, r, R, ax int32
	var S, ay, T, az, aA, i, aB, U, V, W, X, aC, s, Y int32
	_ = ar
	if l1 == 0 {
		goto a
	}
	d = (l1 + -1) & -4194304
	if d == 0 {
		goto a
	}
	t = d + int32(uint32(l1-d)>>15)*60
	Z = *(*int32)(unsafe.Add(a, uint32(t+128)))
	b = t - Z
	c = b + 124
	aa = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if aa != 19624704 {
		goto i
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if ab != 0 {
		goto j
	}
	u = b + 144
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(u))) = l1
	v = b + 148
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	w = ad + -1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(w)
	if w&65535 != 0 {
		goto a
	}
	x = b + 138
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = y & 253
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(z)
	ae = *(*int32)(unsafe.Add(a, uint32(b+168)))
	if y&1 != 0 {
		f = 74
		goto b
	}
	A = 73
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b+132))))
	if af&4 != 0 {
		f = A
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+156)))
	e = ag + 3
	k = int32(uint32(e) >> 2)
	if 19 < uint32(e) {
		goto k
	}
	B = 1
	if 7 < uint32(e) {
		goto l
	}
	C = B
m:
	f = C
b:
	l = ae + f*12
	n = l + 712
	ah = *(*int32)(unsafe.Add(a, uint32(l+720)))
	if 32768 < uint32(ah) {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+716)))
	if ai != c {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if aj != c {
		goto c
	}
	G = b + 139
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	al = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if uint32(al) < 4097 {
		goto n
	}
	H = 8
o:
	am = ak&1 | H
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(am)
	Y = 168
	o = *(*int32)(unsafe.Add(a, uint32(b+Y)))
	j = base.I32_div_s(n-o+-712, int32(12))
	I = o + Y
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(an) <= uint32(j) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = j
p:
	J = o + 172
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(j) <= uint32(ao) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = j
d:
	return
a:
	return
i:
	aA = m.G0
	i = aA - 16
	m.G0 = i
	aB = *(*int32)(unsafe.Add(a, uint32(b+160)))
	U = l1 - aB
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if V == 0 {
		goto q
	}
	W = -1
	s = U & int32(int64(W<<(uint(V)%32))^int64(W))
f:
	Fn2434(m, c, d, l1-s, l1)
	a = m.M
	m.G0 = i + 16
	goto a
j:
	at = m.G0
	h = at - 16
	m.G0 = h
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if au&2 == 0 {
		r = l1
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+160)))
	N = l1 - av
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if O == 0 {
		goto s
	}
	P = -1
	q = N & int32(int64(P<<(uint(O)%32))^int64(P))
g:
	r = l1 - q
r:
	R = b + 144
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	S = b + 148
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	T = ay + -1
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(T)
	if T&65535 != 0 {
		goto t
	}
	Fn2432(m, c)
	a = m.M
h:
	m.G0 = h + 16
	return
k:
	if 32771 < uint32(e) {
		f = A
		goto b
	}
	if uint32(e) < 68 {
		goto u
	}
	D = k
v:
	E = D + -1
	F = base.I32_clz(E)
	f = int32(uint32(E)>>(uint(29-F)%32))&3 - F<<2 + 121
	goto b
l:
	C = (k + B) & 14
	goto m
u:
	D = (k + 3) & 60
	goto v
e:
	goto d
c:
	*(*uint8)(unsafe.Add(a, uint32(b+138))) = uint8(z)
	K = b + 168
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn2485(m, n, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	p = aq + 20
	ar = Fn2486(m, c, p)
	a = m.M
	g = (b + 123) & -4194304
	L = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if L != 0 {
		goto w
	}
	Fn2487(m, g, p)
	a = m.M
	goto d
n:
	H = 32
	goto o
w:
	as = *(*int32)(unsafe.Add(a, uint32(g+80)))
	if L == as {
		Fn2488(m, g, p)
		a = m.M
		goto d
	}
	Fn2489(m, g, 0)
	a = m.M
	goto e
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if Q != 0 {
		aw = base.I32_rem_u_s(N, Q)
		q = aw
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	Fn2427(m, 21, 17037643, h)
	a = m.M
	q = 0
	goto g
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if az&1 == 0 {
		goto h
	}
	Fn2433(m, c)
	a = m.M
	goto h
q:
	X = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if X != 0 {
		aC = base.I32_rem_u_s(U, X)
		s = aC
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	Fn2427(m, 21, 17037643, i)
	a = m.M
	s = 0
	goto f
}
func Fn2557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, ai, C, c, D, E, F, d, ab, e, f, G, g, H, I, J int32
	var h, ac, i, j, K, k, L, N, O, l, ad, n, o, P, p, Q int32
	var R, S, q, ae, r, s, T, t, U, V, W, u, af, v, w, X int32
	var x, Y, Z, aa, y, ag, z, A, b, ah int32
	B = 1
	if l0 == 0 {
		b = B
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ai == 0 {
		b = B
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c == 0 {
		e = C
		f = c
		goto b
	}
	if c != C&255 {
		e = C
		f = c
		goto b
	}
	D = l0 + 1
	E = 16792124
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if d == 0 {
		e = F
		f = d
		goto b
	}
	ab = 1
	if d == F&255 {
		D = D + ab
		E = E + ab
		goto h
	}
	e = F
	f = d
b:
	if f-e&255 == 0 {
		b = B
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g == 0 {
		i = G
		j = g
		goto c
	}
	if g != G&255 {
		i = G
		j = g
		goto c
	}
	H = l0 + 1
	I = 16875762
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if h == 0 {
		i = J
		j = h
		goto c
	}
	ac = 1
	if h == J&255 {
		H = H + ac
		I = I + ac
		goto i
	}
	i = J
	j = h
c:
	if j-i&255 != 0 {
		goto j
	}
	b = 2
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	ah = 0
k:
	return ah
j:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 0 {
		n = K
		o = k
		goto d
	}
	if k != K&255 {
		n = K
		o = k
		goto d
	}
	L = l0 + 1
	N = 16935595
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if l == 0 {
		n = O
		o = l
		goto d
	}
	ad = 1
	if l == O&255 {
		L = L + ad
		N = N + ad
		goto l
	}
	n = O
	o = l
d:
	if o-n&255 == 0 {
		b = 7
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 0 {
		r = P
		s = p
		goto e
	}
	if p != P&255 {
		r = P
		s = p
		goto e
	}
	Q = l0 + 1
	R = 16875753
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if q == 0 {
		r = S
		s = q
		goto e
	}
	ae = 1
	if q == S&255 {
		Q = Q + ae
		R = R + ae
		goto m
	}
	r = S
	s = q
e:
	if s-r&255 == 0 {
		b = 8
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t == 0 {
		v = T
		w = t
		goto f
	}
	if t != T&255 {
		v = T
		w = t
		goto f
	}
	U = l0 + 1
	V = 16935663
n:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if u == 0 {
		v = W
		w = u
		goto f
	}
	af = 1
	if u == W&255 {
		U = U + af
		V = V + af
		goto n
	}
	v = W
	w = u
f:
	if w-v&255 == 0 {
		b = 3
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if x == 0 {
		z = X
		A = x
		goto g
	}
	if x != X&255 {
		z = X
		A = x
		goto g
	}
	Y = l0 + 1
	Z = 16875755
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if y == 0 {
		z = aa
		A = y
		goto g
	}
	ag = 1
	if y == aa&255 {
		Y = Y + ag
		Z = Z + ag
		goto o
	}
	z = aa
	A = y
g:
	if A-z&255 != 0 {
		ah = -1
		goto k
	}
	b = 4
	goto a
}
func Fn2565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, b, j, g, k, c, e, l, n, o, h, f, p, q int32
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if i == d {
		p = *(*int32)(unsafe.Add(a, _consts[55]))
		q = Fn9480(m, p)
		a = m.M
		Fn5228(m, q, 1, 16935879, 16965743, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = l2 * l1
		if 2147483635 < uint32(b) {
			f = d
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			g = 12
			k = *(*int32)(unsafe.Add(a, uint32(l0+g)))
			c = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 1, b+g)
			a = m.M
			if c == 0 {
				f = d
			} else {
				e = 8
				*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((b^base.I32_rotr(b, int32(16)))&-16711936)>>(uint(e)%32)) ^ base.I32_rotr(b, e)
				l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
				n = -515
				*(*uint16)(unsafe.Add(a, uint32(c+5))) = uint16(n)
				*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(l)
				o = -3
				*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(o)
				h = c + e
				*(*int32)(unsafe.Add(a, uint32(h+b))) = -33686019
				f = h
			}
		}
		return f
	}
}
func Fn2615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, as, at, au, k, av, h, aw, E, l, ax, F, ay, n, o, p int32
	var G, H, az, I, J, aA, e, K, L, N, O, P, f, Q, R, aB int32
	var i, S, aC, aD, aE, q, r, T, U, s, V, W, aF, X, Y, Z int32
	var aG, aH, t, u, v, aa, ab, aI, ac, ad, j, aJ, w, g, ae, af int32
	var ag, x, y, z, ah, ai, aK, aj, ak, A, B, al, C, D, am, aL int32
	var an, ao, b, d, aM, aN, c, ap, aq int32
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ar == 0 {
		as = 0
		at = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, at, 16796524)
		a = m.M
		return as
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if au != 0 {
		goto d
	}
	k = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if av != 0 {
		b = k
		goto a
	}
	switch int32(0) {
	case 0:
		goto e
	default:
		b = k
	case 2:
		goto f
	case 5:
		goto g
	}
a:
	d = b
b:
	if d != 0 {
		goto h
	}
d:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, aN, 16846737)
	a = m.M
	return aM
h:
	c = Fn2167(m, l0, 284)
	a = m.M
	if c != 0 {
		goto i
	}
	return 0
e:
	j = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aJ == 0 {
		b = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if w == 0 {
		b = j
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if g+-1 < 0 {
		b = j
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	af = g<<2 + -4
	ag = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = ag
	y = ae + af
	z = w + af
	ah = g
j:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if ai < 2 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if aK != x {
		goto l
	}
k:
	aj = -4
	ak = ah + -1
	if 0 < ak {
		x = ai * x
		y = y + aj
		z = z + aj
		ah = ak
		goto j
	}
	b = j
	goto a
g:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aA != 0 {
		goto m
	}
	d = 1
	goto b
f:
	h = 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aw == 0 {
		b = h
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if E == 0 {
		b = h
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if l+-1 < 0 {
		b = h
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	F = l<<2 + -4
	ay = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = ay
	o = ax + F
	p = E + F
	G = l
n:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if H < 2 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az != n {
		d = 0
		goto b
	}
o:
	I = -4
	J = G + -1
	if 0 < J {
		n = H * n
		o = o + I
		p = p + I
		G = J
		goto n
	}
	b = h
	goto a
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if K != 0 {
		goto p
	}
	if e < 2 {
		b = 1
		goto a
	}
	L = e & 3
	N = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	O = 0
	if uint32(e) < 4 {
		T = O
		U = O
		goto q
	}
	P = 0
	f = N
	Q = P
	R = P
r:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	i = 1
	S = 4
	aC = *(*int32)(unsafe.Add(a, uint32(f+S)))
	aD = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(f+12)))
	q = Q + base.B2i32(i < aB) + base.B2i32(i < aC) + base.B2i32(i < aD) + base.B2i32(i < aE)
	r = R + S
	if e&2147483644 != r {
		f = f + 16
		Q = q
		R = r
		goto r
	}
	if L == 0 {
		Z = q
		goto s
	}
	T = q
	U = r
q:
	s = N + U<<2
	V = L
	W = T
t:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	X = W + base.B2i32(1 < aF)
	Y = V + -1
	if Y != 0 {
		s = s + 4
		V = Y
		W = X
		goto t
	}
	Z = X
s:
	d = base.B2i32(Z < 2)
	goto b
p:
	if !(1 <= e) {
		d = 1
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = aH
	u = aG
	v = K
	aa = e
u:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if ab < 2 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if aI != t {
		b = k
		goto a
	}
v:
	ac = 4
	ad = aa + -1
	if ad != 0 {
		t = ab * t
		u = u + ac
		v = v + ac
		aa = ad
		goto u
	}
	d = 1
	goto b
l:
	A = 1
	if g < A {
		b = A
		goto a
	}
	B = w
	al = g
	C = ae
	D = ag
w:
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if am < 2 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if aL == D {
		goto c
	}
	d = 0
	goto b
x:
	b = A
	goto a
c:
	an = 4
	ao = al + -1
	if ao != 0 {
		B = B + an
		al = ao
		C = C + an
		D = am * D
		goto w
	}
	goto x
i:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(c+52))) = 16974846
	aq = c + 40
	*(*int32)(unsafe.Add(a, uint32(c+60))) = aq
	*(*int32)(unsafe.Add(a, uint32(c+56))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 6
	return c
}
func Fn2627(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, d, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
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
	Fn2592(m, l0)
	a = m.M
	return
}
func Fn2675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, j, k, l, n, y, z, o, p, A, B, q, g, h, C int32
	var c, D, r, d, E, F, b, G, s, t, u, v, i, w, H, x int32
	var I int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	j = 1
	k = int32(uint32(f)>>14)&j + base.B2i32(f&24 != e)
	l = 3
	n = k << (uint(l) % 32)
	y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = (y + z*j + l) & -4
	if f&4 == e {
		g = o
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0+444)))
		A = *(*int32)(unsafe.Add(a, uint32(p+16)))
		B = *(*int32)(unsafe.Add(a, uint32(p+12)))
		q = A + B
		g = o + q<<2 + (q+3)&-4 + 4
	}
	h = Fn2589(m, g+n)
	a = m.M
	if h != 0 {
		if k == 0 {
		} else {
			*(*int64)(unsafe.Add(a, uint32(h))) = 0
		}
		c = h + n
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
		if D&64 == 0 {
		} else {
			Fn4586(m, c)
			a = m.M
		}
		r = g + -8
		if r == 0 {
		} else {
			base.MemoryFill(m, c+8, int32(0), r)
		}
		*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		E = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if E != 0 {
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
			}
			Fn2386(m, c)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(c+8))) = e
		} else {
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
			}
			Fn2386(m, c)
			a = m.M
		}
		F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
		if F&4 == 0 {
		} else {
			Fn2054(m, c, l0)
			a = m.M
		}
		b = c
	} else {
		C = Fn4493(m)
		a = m.M
		b = C
	}
	if b == 0 {
	} else {
		G = 0
		s = *(*int32)(unsafe.Add(a, _consts[10]))
		t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
		u = t + 4
		v = *(*int32)(unsafe.Add(a, uint32(u)))
		i = b + -8
		*(*int32)(unsafe.Add(a, uint32(v))) = i
		w = b + -4
		H = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = v | H&3
		*(*int32)(unsafe.Add(a, uint32(b+96))) = G
		*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
		*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
		*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
		x = s + 3824
		I = *(*int32)(unsafe.Add(a, uint32(x)))
		*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
		*(*int32)(unsafe.Add(a, uint32(i))) = t
		*(*int32)(unsafe.Add(a, uint32(u))) = i
	}
	return b
}
func Fn2678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, b, E, F, G, H, g, p, I, J, K, L, N, h, q, O int32
	var r, P, j, s, Q, R, S, T, e, U, i, t, u, c, d, V int32
	var W, v, X, Y, Z, aa, ab, ac, w, x, k, y, z, A, l, n int32
	var ad, ae, B, C, f, af, ag, o int32
	_ = N
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l0 == 19635216 {
		goto f
	}
	if l2 == 0 {
		goto b
	}
	E = 148
	F = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	G = *(*int32)(unsafe.Add(a, _consts[57]))
	if F == G {
		goto d
	}
b:
	q = 12
	O = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + q
	r = 0
	P = m.G0
	j = P - 16
	m.G0 = j
	s = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&s != 0 {
		goto g
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, T, 16900653)
	a = m.M
	f = S
a:
	m.G0 = j + 16
	if f == 0 {
		o = r
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = Fn2679(m, l0, af)
	a = m.M
	o = ag
e:
	m.G0 = b + 16
	return o
d:
	H = m.G0
	g = H - 16
	m.G0 = g
	p = 1
	if l2 == 0 {
		h = p
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if I == 19611248 {
		goto h
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	h = 0
c:
	m.G0 = g + 16
	if h != 0 {
		goto b
	}
	o = 0
	goto e
f:
	if l2 == 0 {
		goto b
	}
	goto d
h:
	J = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if J == 0 {
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 16793657
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = Fn4454(m, L, 16804505, g)
	a = m.M
	h = K
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	U = Fn4626(m, O, e, r, 1)
	a = m.M
	if U == 0 {
		f = 0
		goto a
	}
	i = 1
	if e < i {
		f = i
		goto a
	}
	t = e & 3
	if uint32(e) < 4 {
		y = 0
		z = b
		goto i
	}
	u = 0
	c = l1 + 28
	d = b
j:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	v = 4
	X = *(*int32)(unsafe.Add(a, uint32(d+v)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	w = 16
	x = d + w
	k = u + v
	if e&2147483644 != k {
		u = k
		c = c + w
		d = x
		goto j
	}
	if t == 0 {
		f = i
		goto a
	}
	y = k
	z = x
i:
	A = t
	l = y<<2 + l1 + 16
	n = z
k:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	B = 4
	C = A + -1
	if C != 0 {
		A = C
		l = l + B
		n = n + B
		goto k
	}
	f = i
	goto a
}
func Fn2714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, d, e, p, q, r, f, s, E, t, g, h, u, v, i int32
	var j, w, x, y, k, z, F, A, l, n, c, B, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b == 19634640 {
		goto a
	}
	if b == 19635216 {
		goto a
	}
	o = 19634640
	d = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if d != 0 {
		goto g
	}
	e = b
h:
	if e != o {
		goto i
	}
	h = 1
d:
	if h != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = 19635216
	i = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if i != 0 {
		goto j
	}
	j = u
k:
	if j != v {
		goto l
	}
	n = 1
e:
	if n == 0 {
		return 19620436
	}
a:
	c = Fn2715(m, l0, l1)
	a = m.M
	if c != 0 {
		goto m
	}
	return 0
b:
	h = g
	goto d
g:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if r < 1 {
		g = q
		goto b
	}
	f = d + 16
	s = r
n:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E == o {
		goto o
	}
	t = s + -1
	if t == 0 {
		g = q
		goto b
	}
	f = f + 4
	s = t
	goto n
p:
	g = 0
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if p != 0 {
		e = p
		goto h
	}
	goto p
o:
	h = 1
	goto d
c:
	n = l
	goto e
j:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if y < 1 {
		l = x
		goto c
	}
	k = i + 16
	z = y
q:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F == v {
		goto r
	}
	A = z + -1
	if A == 0 {
		l = x
		goto c
	}
	k = k + 4
	z = A
	goto q
s:
	l = 0
	goto c
l:
	w = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if w != 0 {
		j = w
		goto k
	}
	goto s
r:
	n = 1
	goto e
m:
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
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = D + 1
t:
	return l0
}
func Fn2805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, ae, b, z, q, r, s, A, B, C, af, D, ag, g, E, ah int32
	var ai, aj, h, F, G, H, ak, I, al, i, J, am, an, ao, K, j int32
	var L, ap, f, t, d, N, O, c, aq, ar, k, l, as, at, P, Q int32
	var u, e, R, S, n, T, U, o, au, av, v, V, W, X, Y, Z int32
	var aa, w, ab, aw, ac, ax, ad, x, p int32
	_ = ap
	y = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	z = 8
	q = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	r = b + 12
	s = b + z
	if q < y {
		K = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 2147483647
	if l1 == 19619644 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B != 19610276 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 15 < uint32(C) {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	h = af * (1 - C&3)
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = h
p:
	if l2 == 19619644 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if G != 19610276 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if 15 < uint32(H) {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	j = ak * (1 - H&3)
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
q:
	L = 1
	ap = Fn2750(m, q, r, s, L)
	a = m.M
	f = L
a:
	if f != 0 {
		goto r
	}
	p = 0
d:
	m.G0 = b + 16
	return p
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto i
	}
	if t != q {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < N {
		p = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + 1
	p = l0
	goto d
f:
	f = K
	goto a
g:
	D = *(*int32)(unsafe.Add(a, uint32(B+48)))
	if D == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D+132)))
	if ag == 0 {
		goto j
	}
	g = Fn507(m, l1, 0)
	a = m.M
	if g != -1 {
		h = g
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if E == 0 {
		h = g
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if ah == 0 {
		h = g
		goto b
	}
	f = 0
	goto a
j:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, A, aj, 16920040)
	a = m.M
	f = ai
	goto a
h:
	I = *(*int32)(unsafe.Add(a, uint32(G+48)))
	if I == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(I+132)))
	if al == 0 {
		goto k
	}
	i = Fn507(m, l2, 0)
	a = m.M
	if i != -1 {
		j = i
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if J == 0 {
		j = i
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if am == 0 {
		j = i
		goto c
	}
	f = 0
	goto a
k:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, F, ao, 16920040)
	a = m.M
	K = an
	goto f
i:
	if d <= t {
		O = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	O = d
s:
	c = O - d
	if c != 0 {
		goto t
	}
	x = 19731580
l:
	p = x
	goto d
t:
	if -1 < c {
		goto u
	}
	Fn4503(m, 16937735, 40)
	a = m.M
m:
	ad = 0
v:
	x = ad
	goto l
n:
	R = 0
	S = c
	n = R
	T = R
w:
	U = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0+d<<2+16+n)))
	if T&U != 0 {
		v = U
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(o+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+85))))
	v = int32(uint32(av&64) >> 6)
x:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = V + 1
y:
	*(*int32)(unsafe.Add(a, uint32(e+n+16))) = o
	W = S + -1
	if W != 0 {
		S = W
		n = n + 4
		T = v
		goto w
	}
	if v == 0 {
		ad = e
		goto v
	}
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = e + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = w
	ab = e + -4
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | aw&3
	ac = X + 3824
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = w
	x = e
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	e = u
	goto n
u:
	if 20 < uint32(c) {
		goto z
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	k = ar + c<<3
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	if l == aq {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13]))) = at + -1
	Fn2386(m, l)
	a = m.M
	u = l
	goto o
A:
	Q = Fn4493(m)
	a = m.M
	if Q != 0 {
		e = Q
		goto n
	}
	goto m
e:
	P = Fn4590(m, 19637168, c)
	a = m.M
	if P != 0 {
		u = P
		goto o
	}
	goto m
z:
	if 536870907 < uint32(c) {
		goto A
	}
	goto e
	goto e
}
func Fn2806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, N, O, P, u, d, Q, R, S, k, l, f, T, e, n int32
	var v, b, U, V, g, h, W, X, w, x, o, c, y, z, i, A int32
	var B, j, Y, Z, p, C, D, E, F, G, H, q, I, aa, J, ab int32
	var K, r, L int32
	_, _, _ = O, S, T
	if l0 == 0 {
		goto h
	}
	s = 4
	t = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if N&s != 0 {
		goto i
	}
h:
	O = 0
	P = m.G0
	u = 16
	d = P - u
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16937735
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 557
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	S = Fn4459(m, Q, R, 16855515, d)
	a = m.M
	m.G0 = d + u
	return 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l2 < k {
		goto j
	}
	l = k
k:
	f = 0
	T = base.B2i32(f < l1)
	if f < l1 {
		goto l
	}
	e = f
m:
	if e < l {
		goto n
	}
	n = e
o:
	if t != 19637168 {
		goto a
	}
	if f < l1 {
		goto a
	}
	if n != k {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < v {
		L = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	return l0
j:
	l = l2
	goto k
l:
	e = l1
	goto m
n:
	n = l
	goto o
c:
	return L
a:
	b = n - e
	if b != 0 {
		goto p
	}
	r = 19731580
d:
	L = r
	goto c
p:
	if -1 < b {
		goto q
	}
	Fn4503(m, 16937735, 40)
	a = m.M
e:
	K = 0
r:
	r = K
	goto d
f:
	y = 0
	z = b
	i = y
	A = y
s:
	B = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+e<<2+16+i)))
	if A&B != 0 {
		p = B
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+85))))
	p = int32(uint32(Z&64) >> 6)
t:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c+i+16))) = j
	D = z + -1
	if D != 0 {
		z = D
		i = i + 4
		A = p
		goto s
	}
	if p == 0 {
		K = c
		goto r
	}
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	q = c + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	I = c + -4
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | aa&3
	J = E + 3824
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = q
	r = c
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	c = o
	goto f
q:
	if 20 < uint32(b) {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	g = V + b<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	if h == U {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = X + -1
	Fn2386(m, h)
	a = m.M
	o = h
	goto g
w:
	x = Fn4493(m)
	a = m.M
	if x != 0 {
		c = x
		goto f
	}
	goto e
b:
	w = Fn4590(m, 19637168, b)
	a = m.M
	if w != 0 {
		o = w
		goto g
	}
	goto e
v:
	if 536870907 < uint32(b) {
		goto w
	}
	goto b
	goto b
}
func Fn2814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, b, f, o, p, q, r, s, c, d, e, t, u int32
	var g, v, h, w, i int32
	_ = s
	if l0 == 19637168 {
		goto d
	}
	if l2 == 0 {
		goto a
	}
	j = 148
	k = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	l = *(*int32)(unsafe.Add(a, _consts[58]))
	if k == l {
		goto c
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if uint32(d) < 2 {
		g = d
		goto e
	}
	e = 0
	t = Fn4626(m, 16901327, d, e, 1)
	a = m.M
	if t == e {
		i = e
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g = u
e:
	if 1 <= g {
		goto g
	}
	h = 0
h:
	w = Fn2815(m, l0, h)
	a = m.M
	i = w
f:
	return i
c:
	n = m.G0
	b = n - 16
	m.G0 = b
	f = 1
	if l2 == 0 {
		c = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if o == 19611248 {
		goto i
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	c = 0
b:
	m.G0 = b + 16
	if c != 0 {
		goto a
	}
	return 0
d:
	if l2 == 0 {
		goto a
	}
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if p == 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16901327
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = Fn4454(m, r, 16804505, b)
	a = m.M
	c = q
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	h = v
	goto h
}
func Fn2822(m *base.Module, l0 int32) {
	a := m.M
	var E, c, l, g, o, F, h, G, H, I, p, J, K, q, r, s int32
	var L, N, t, O, b, u, v, P, n, Q, R, w, x, S, y, T int32
	var U, e, f, z, A, V, B, i, j, W, d, k, C, X, D int32
	_, _, _, _, _, _, _ = H, P, Q, R, S, T, X
	E = m.G0
	c = E - 144
	m.G0 = c
	l = 5820
	g = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	o = 16
	F = m.G0
	h = F - o
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = Fn9516(m, c+o, 128, 16799337, G)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c+143))) = uint8(I)
	m.G0 = h + 16
	p = 16
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(K+l)))
	r = *(*int32)(unsafe.Add(a, _consts[59]))
	s = 3
	L = *(*int32)(unsafe.Add(a, _consts[60]))
	N = *(*int32)(unsafe.Add(a, _consts[61]))
	t = (int32(uint32(r)>>14)&1+base.B2i32(r&24 != J))<<(uint(s)%32) + (L+N*g+s)&-4
	O = m.G0
	b = O - 400
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	u = b + 160
	v = 128
	P = Fn5146(m, u, v, 16875633, b+p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	n = b + 32
	Q = Fn5146(m, n, v, 17031480, b)
	a = m.M
	R = Fn9493(m, n, l0)
	a = m.M
	w = Fn9540(m, n)
	a = m.M
	if 34 < w {
		goto d
	}
	x = w + -35
e:
	S = Fn9492(m, 32, l0)
	a = m.M
	y = x + 1
	if y != 0 {
		x = y
		goto e
	}
d:
	T = Fn9492(m, 61, l0)
	a = m.M
	U = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+309)) = uint16(U)
	e = 20
	f = t * q
	z = 3
f:
	A = base.I32_div_u_s(f, int32(10))
	V = A*246 + f + 48
	*(*uint8)(unsafe.Add(a, uint32(b+288+e))) = uint8(V)
	B = -1
	i = z + B
	j = e + B
	if e != 0 {
		goto g
	}
	d = j
	k = i
a:
	if uint32(f) < 10 {
		goto h
	}
	if -1 < d {
		e = d
		f = A
		z = k
		goto f
	}
h:
	if d < 0 {
		goto b
	}
	C = d + 1
	if C == 0 {
		goto b
	}
	base.MemoryFill(m, b+288, int32(32), C)
b:
	X = Fn9493(m, b+288, l0)
	a = m.M
	m.G0 = b + 400
	D = l + 8
	if D != 5980 {
		l = D
		g = g + 1
		goto c
	}
	m.G0 = c + 144
	return
g:
	if i != 0 {
		d = j
		k = i
		goto a
	}
	if !(10 <= uint32(f)) {
		d = j
		k = i
		goto a
	}
	W = 44
	*(*uint8)(unsafe.Add(a, uint32(b+288+j))) = uint8(W)
	d = e + -2
	k = 3
	goto a
}
func Fn2843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, z, b, aj, j, ak, k, al, A, l, am, s, c, B, C, D int32
	var E, t, F, G, H, u, I, J, an, g, n, K, v, d, w, h int32
	var L, N, O, P, o, p, Q, R, ao, S, T, U, ap, e, V, W int32
	var X, Y, x, f, y, i, Z, aa, ab, ac, q, r, ad, ae, aq, af int32
	var ar, ag, as, ah int32
	if l1 == 0 {
		goto a
	}
	ai = Fn9540(m, l0)
	a = m.M
	z = Fn9531(m, l0, 46, ai+1)
	a = m.M
	if z != 0 {
		goto g
	}
	b = l0
h:
	if b&3 == 0 {
		c = b
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aj != 0 {
		goto i
	}
	n = b - b
j:
	if n != 0 {
		goto k
	}
	S = 0
l:
	if S != 0 {
		goto a
	}
	T = 40
	U = l1 + n
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if ap != T {
		goto a
	}
	e = U
	V = T
m:
	W = V & 255
	switch W {
	case 0:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto d
	case 10:
		goto n
	default:
	}
	if W != 41 {
		goto d
	}
	X = 17038668
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Y != 0 {
		goto o
	}
	ad = X
	ae = 0
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae-aq != 0 {
		goto d
	}
	af = e + 6
	if af != 0 {
		ah = af
		goto q
	}
a:
	ah = l1
q:
	return ah
g:
	b = z + 1
	goto h
c:
	n = g - b
	goto j
b:
	B = c + -5
	C = c + -4
r:
	D = 4
	E = B + D
	t = C + D
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = t
		goto r
	}
	H = E
	u = t
s:
	I = 1
	J = H + I
	an = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if an != 0 {
		H = J
		u = u + I
		goto s
	}
	g = J
	goto c
i:
	j = b + 1
	if j&3 == 0 {
		c = j
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ak == 0 {
		g = j
		goto c
	}
	k = b + 2
	if k&3 == 0 {
		c = k
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if al == 0 {
		g = k
		goto c
	}
	A = 3
	l = b + A
	if l&A == 0 {
		c = l
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if am == 0 {
		g = l
		goto c
	}
	s = b + 4
	if s&3 != 0 {
		g = s
		goto c
	}
	c = s
	goto b
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K != 0 {
		goto t
	}
	Q = b
	R = 0
u:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = R - ao
	goto l
t:
	v = l1 + 1
	d = b
	w = n + -1
	h = K
v:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h&255 != L {
		o = d
		p = h
		goto e
	}
	if L == 0 {
		o = d
		p = h
		goto e
	}
	if w == 0 {
		o = d
		p = h
		goto e
	}
	N = 1
	O = d + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if P != 0 {
		v = v + N
		d = O
		w = w + -1
		h = P
		goto v
	}
	o = O
	p = 0
e:
	Q = o
	R = p & 255
	goto u
d:
	ag = e + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	e = ag
	V = as
	goto m
n:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if ar == 10 {
		goto a
	}
	goto d
o:
	x = e + 1
	f = X
	y = 5
	i = Y
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i&255 != Z {
		q = f
		r = i
		goto f
	}
	if Z == 0 {
		q = f
		r = i
		goto f
	}
	if y == 0 {
		q = f
		r = i
		goto f
	}
	aa = 1
	ab = f + aa
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ac != 0 {
		x = x + aa
		f = ab
		y = y + -1
		i = ac
		goto w
	}
	q = ab
	r = 0
f:
	ad = q
	ae = r & 255
	goto p
}
func Fn2846(m *base.Module) int32 {
	a := m.M
	var j, e, d, b, k, c, f, g, h, i, l int32
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	d = j
	for {
		b = e + d
		k = 0
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = k
		c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
		f = *(*int32)(unsafe.Add(a, _consts[26]))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, _consts[26])) = f + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 19619644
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
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 0
		i = d + 12
		if i != 49152 {
			d = i
			continue
		}
		break
		break
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	return l + -1
}
func Fn2883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, f, g, d, h, e, k, i, l, n, c int32
	_ = n
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 < f {
		goto b
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	g = -1
	d = l2<<2 + l1 + 16
	h = f - l2
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		c = g
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if k&1 == 0 {
		goto d
	}
	i = h + -1
	if i != 0 {
		d = d + 4
		h = i
		goto c
	}
	c = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = Fn4454(m, l, 16964634, b)
	a = m.M
	c = g
	goto a
}
func Fn2924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, O, c, d, P, Q, R, s, i, t, u, S, v, w, j int32
	var k, T, U, e, l, V, x, y, W, n, z, A, b, B, X, C int32
	var o, D, Y, p, q, f, E, Z, F, r, G, aa, ab, H, ac, I int32
	var J, K, ad, L, N int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if g&256 != 0 {
		goto a
	}
	if g&l1 == l2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = g&(l1^-1) | l2
	h = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	d = Fn1692(m, h)
	a = m.M
	if d == h {
		b = h
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if P&2 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	s = R + -1
	i = Q + s*28
	t = i + 91548
	if 10 < uint32(s) {
		goto g
	}
	u = i + 97240
h:
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if S == l0 {
		goto i
	}
	v = u
j:
	w = v + 20
k:
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j != 0 {
		goto l
	}
	b = d
b:
	m.G0 = c + 16
	if b == 0 {
		goto a
	}
	B = b + 8
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if X < 1 {
		goto m
	}
	C = 0
	o = C
	D = C
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	p = *(*int32)(unsafe.Add(a, uint32(Y+o)))
	q = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if q&256 != 0 {
		goto c
	}
	if q&l1 == l2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p+84))) = q&(l1^-1) | l2
	f = Fn2841(m, p)
	a = m.M
	if f == 0 {
		goto c
	}
	E = f + 8
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if Z < 1 {
		goto o
	}
	F = 0
	r = F
	G = F
p:
	aa = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+r)))
	Fn2924(m, ab, l1, l2)
	a = m.M
	H = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if H < ac {
		r = r + 4
		G = H
		goto p
	}
o:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	K = D + 1
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if K < ad {
		o = o + 4
		D = K
		goto n
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return
f:
	w = l0 + 180
	goto k
g:
	u = t
	goto h
i:
	v = t
	goto j
l:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	T = Fn1939(m, j, c+12, k, c+8)
	a = m.M
	if T == k {
		goto q
	}
r:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if e == 19619644 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l < 1 {
		goto d
	}
	if 1073741823 < uint32(l) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
s:
	V = Fn1701(m, d, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	if V < 0 {
		goto t
	}
d:
	W = Fn1939(m, j, c+12, 0, c+8)
	a = m.M
	if W != 0 {
		goto r
	}
q:
	b = d
	goto b
t:
	n = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		b = n
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		b = n
		goto b
	}
	Fn2323(m, d)
	a = m.M
	b = n
	goto b
}
func Fn2963(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, y, n, f, o, z, A, B, p, C, b, D, i, E, F, q int32
	var g, r, G, H, s, t, j, k, u, l, I, v, J, K, h, w int32
	var L, N, O, x, P, d int32
	var c int64
	_, _, _ = B, D, N
	e = 0
	y = m.G0
	n = 16
	f = y - n
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if o&n == e {
		d = e
		goto b
	}
	if o&512 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = Fn4454(m, A, 16881413, f)
	a = m.M
	d = -1
b:
	m.G0 = f + 16
	return d
d:
	p = l0 + 444
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C != 0 {
		goto e
	}
	b = Fn2579(m, 420)
	a = m.M
	if b != 0 {
		goto f
	}
	D = Fn4493(m)
	a = m.M
	Fn4479(m)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	if q == 0 {
		goto a
	}
	g = Fn1948(m, q, 19703716, 17019958)
	a = m.M
	if g == 0 {
		goto a
	}
	r = 4
	G = *(*int32)(unsafe.Add(a, uint32(g+r)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&r == 0 {
		goto a
	}
	s = g + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t < 1 {
		goto a
	}
	j = g + 16
	k = t
	u = 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if I != 19646544 {
		h = k
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if v == -1 {
		h = k
		goto c
	}
	J = Fn1966(m, b, l, v)
	a = m.M
	if J == -1 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	h = K
c:
	w = u + 1
	if w < h {
		j = j + 4
		k = h
		u = w
		goto h
	}
a:
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	if b == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[2]))
		N = Fn1228(m, L)
		a = m.M
		d = -1
		goto b
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if O != 0 {
		d = e
		goto b
	}
	x = l0 + 84
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P | 4
	d = e
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	E = 1542
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(E)
	c = -1
	*(*int64)(unsafe.Add(a, uint32(b+20))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = i
	*(*int64)(unsafe.Add(a, uint32(b+28))) = c
	*(*int64)(unsafe.Add(a, uint32(b+36))) = c
	*(*int64)(unsafe.Add(a, uint32(b+44))) = c
	*(*int64)(unsafe.Add(a, uint32(b+52))) = c
	*(*int64)(unsafe.Add(a, uint32(b+60))) = c
	*(*int64)(unsafe.Add(a, uint32(b+68))) = c
	*(*int64)(unsafe.Add(a, uint32(b+76))) = c
	base.MemoryFill(m, b+84, i, int32(336))
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 30
	goto g
}
func Fn2984(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, e, f, r, g, h, s, i, t, c, j, u, v, k, w int32
	var l, x, d, n, y, z, o, p int32
	q = m.G0
	b = q - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f == 0 {
		if e != 0 {
			w = *(*int32)(unsafe.Add(a, uint32(e+12)))
			l = w
		} else {
			l = 16965554
		}
		*(*int32)(unsafe.Add(a, uint32(b))) = l
		x = m.G0
		d = x - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
		n = d + 12
		Fn3245(m, n)
		a = m.M
		y = Fn3325(m, n, 16979860, b)
		a = m.M
		if -1 < y {
			z = Fn3264(m, d+12)
			a = m.M
			o = z
		} else {
			Fn3249(m, d+12)
			a = m.M
			o = 0
		}
		m.G0 = d + 48
		p = o
	} else {
		if e != 0 {
			r = *(*int32)(unsafe.Add(a, uint32(e+12)))
			g = r
		} else {
			g = 16965554
		}
		h = 12
		s = *(*int32)(unsafe.Add(a, uint32(f+h)))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
		i = b + 16
		t = m.G0
		c = t - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
		j = c + h
		Fn3245(m, j)
		a = m.M
		u = Fn3325(m, j, 16979915, i)
		a = m.M
		if -1 < u {
			v = Fn3264(m, c+12)
			a = m.M
			k = v
		} else {
			Fn3249(m, c+12)
			a = m.M
			k = 0
		}
		m.G0 = c + 48
		p = k
	}
	m.G0 = b + 32
	return p
}
func Fn2993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, t, b, j, k, l, u, n, v, d, o, f, p, w, c, q int32
	var r, g, x, h, e, y, s int32
	_ = w
	i = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = Fn2874(m, l0, 19699460, b+12, k)
	a = m.M
	if l < i {
		h = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = u & -2
	if l == 0 {
		goto e
	}
	v = m.G0
	d = v - 32
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	f = o + 1
	if f < 6 {
		c = d
		goto b
	}
	p = Fn2579(m, f<<2)
	a = m.M
	if p != 0 {
		c = p
		goto b
	}
	w = Fn4493(m)
	a = m.M
	g = 0
c:
	m.G0 = d + 32
	h = g
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e&1 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	s = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	m.G0 = b + 16
	return h
e:
	x = Fn900(m, j, n, l1, l2)
	a = m.M
	h = x
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	q = o << 2
	if q == 0 {
		goto f
	}
	base.MemoryCopy(m, c+4, l1+16, q)
f:
	r = Fn890(m, j, n, c, f, l2)
	a = m.M
	if c == d {
		g = r
		goto c
	}
	Fn2582(m, c)
	a = m.M
	g = r
	goto c
}
func Fn3049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 19637168 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17038680
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[5]))
			k = Fn4454(m, j, 16914567, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, h, 16900653)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, c, e, f, g, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
		j = Fn2970(m, 19703484, b+4, 3)
		a = m.M
		c = j
	} else {
		i = Fn2970(m, 19699936, b+4, 2)
		a = m.M
		c = i
	}
	if c != 0 {
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
			d = e
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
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
func Fn3054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 19637168 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, 0)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17038680
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[5]))
			k = Fn4454(m, j, 16914567, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, h, 16900653)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 19637168 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, 1)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17038680
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[5]))
			k = Fn4454(m, j, 16914567, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, h, 16900653)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 19637168 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, 2)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17038680
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[5]))
			k = Fn4454(m, j, 16914567, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, h, 16900653)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 19637168 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, 3)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17038680
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[5]))
			k = Fn4454(m, j, 16914567, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, h, 16900653)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 19637168 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, 4)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17038680
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[5]))
			k = Fn4454(m, j, 16914567, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, h, 16900653)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 19637168 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, 5)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17038680
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[5]))
			k = Fn4454(m, j, 16914567, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, h, 16900653)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, c, e, f, g, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
		j = Fn2970(m, 19703420, b+4, 3)
		a = m.M
		c = j
	} else {
		i = Fn2970(m, 19699968, b+4, 2)
		a = m.M
		c = i
	}
	if c != 0 {
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
			d = e
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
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
func Fn3070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, i, d, e, j, k, c int32
	_ = k
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 19637168 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 0 {
			m.T0[l2].(func(*base.Module, int32))(m, l0)
			a = m.M
			c = 19619644
		} else {
			e = 0
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16835006
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			j = *(*int32)(unsafe.Add(a, _consts[5]))
			k = Fn4454(m, j, 16914567, b)
			a = m.M
			c = e
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, i, 16900653)
		a = m.M
		c = h
	}
	m.G0 = b + 16
	return c
}
func Fn3080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 19637168 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17038680
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[5]))
			k = Fn4454(m, j, 16914567, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, h, 16900653)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 19637168 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l, l0)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17038680
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[5]))
			k = Fn4454(m, j, 16914567, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, h, 16900653)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, c, e, f, g, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
		j = Fn2970(m, 19703516, b+4, 3)
		a = m.M
		c = j
	} else {
		i = Fn2970(m, 19700000, b+4, 2)
		a = m.M
		c = i
	}
	if c != 0 {
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
			d = e
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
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
func Fn3145(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, t, i, j, b, e, k, l, f, g, n, o, p, q, r int32
	var s, c int32
	h = 0
	d = Fn3310(m, 16879333)
	a = m.M
	if d != 0 {
		goto e
	}
	b = 0
f:
	if b == 0 {
		c = h
		goto a
	}
	e = Fn2348(m, b, 16872680)
	a = m.M
	if e != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = h
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	f = 0
	if l == f {
		r = f
		s = b
		goto b
	}
	c = f
a:
	return c
e:
	t = Fn4799(m, d)
	a = m.M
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
	b = t
	goto f
b:
	Fn2323(m, s)
	a = m.M
	c = r
	goto a
g:
	g = Fn506(m, e, l0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = g
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = g
		goto a
	}
	r = g
	s = e
	goto b
}
func Fn3148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, O, g, s, P, Q, R, j, S, T, n, t, U, V, u, e int32
	var W, X, v, k, f, Y, w, x, y, z, A, o, B, C, l, b int32
	var Z, p, d, h, D, E, q, r, F, G, H, I, J, c, K, L int32
	var i int32
	N = 0
	O = m.G0
	g = O - 16
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	P = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	if P != 0 {
		goto i
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, R, 16893960)
	a = m.M
	i = Q
b:
	m.G0 = g + 16
	return i
i:
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if j < 1 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[67])))
	n = l1 + 16
	t = j
j:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if V == T {
		goto k
	}
	u = t + -1
	if u == 0 {
		goto f
	}
	n = n + 4
	t = u
	goto j
c:
	if b == 0 {
		i = N
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	p = 0
	d = Fn4798(m, 16879333)
	a = m.M
	if d == p {
		c = p
		goto a
	}
	h = Fn2348(m, d, 16823137)
	a = m.M
	if h != 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		c = p
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	q = 0
	if E == q {
		J = q
		goto g
	}
	c = q
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		i = c
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		i = c
		goto b
	}
	Fn2323(m, b)
	a = m.M
	i = c
	goto b
d:
	b = l
	goto c
f:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < C {
		l = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + 1
	l = l1
	goto d
k:
	e = Fn2792(m, j)
	a = m.M
	if e == 0 {
		b = 0
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[67])))
	v = j
	k = 16
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	Y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if Y != X {
		goto n
	}
	w = Fn3145(m, f)
	a = m.M
	if w != 0 {
		o = w
		goto e
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		l = x
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		l = x
		goto d
	}
	Fn2323(m, e)
	a = m.M
	b = 0
	goto c
o:
	b = e
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(e+k))) = o
	B = v + -1
	if B != 0 {
		v = B
		k = k + 4
		goto m
	}
	goto o
n:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		o = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	o = f
	goto e
g:
	Fn2323(m, d)
	a = m.M
	c = J
	goto a
l:
	r = Fn899(m, h, g+8, 2, 0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto h
	}
	Fn2323(m, h)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		c = r
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		c = r
		goto a
	}
	J = r
	goto g
}
func Fn3150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, s, i, j, b, e, k, l, f, g, n, o, p, q, r int32
	var c int32
	h = 0
	d = Fn3310(m, 16879333)
	a = m.M
	if d != 0 {
		goto e
	}
	b = 0
f:
	if b == 0 {
		c = h
		goto a
	}
	e = Fn2348(m, b, l0)
	a = m.M
	if e != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = h
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	f = 0
	if l == f {
		r = f
		goto b
	}
	c = f
a:
	return c
e:
	s = Fn4799(m, d)
	a = m.M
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
	b = s
	goto f
b:
	Fn2323(m, b)
	a = m.M
	c = r
	goto a
g:
	g = Fn899(m, e, l1, l2, 0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = g
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		c = g
		goto a
	}
	r = g
	goto b
}
func Fn3166(m *base.Module, l0 int32) {
	a := m.M
	var n, d, c, o, e, f, g, h, i, p, q, j, r, s, b, t int32
	var k, l int32
	n = 0
	d = -4
	c = l0 + d
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = o & d
	f = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	h = 4
	i = g + h
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p&3 | e
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	j = q + 3824
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r + -1
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	t = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn3227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, c, e, h, l, n, o, p, q, r, f, s, i, j int32
	var t, u, g int32
	_ = u
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c <= b {
		goto a
	}
	if l1 != 0 {
		goto d
	}
	if c < 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b + 1
	if c < 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 4
	l = *(*int32)(unsafe.Add(a, uint32(e+h)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if n&h != 0 {
		goto f
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	f = 0
b:
	g = f
c:
	m.G0 = d + 16
	return g
a:
	i = 0
	if c < i {
		goto g
	}
	j = c
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = Fn4454(m, t, 17013815, d)
	a = m.M
	g = i
	goto c
e:
	if l1 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = s
	goto c
f:
	if b < 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if b < o {
		goto j
	}
i:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4467(m, q, 16906327)
	a = m.M
	f = p
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(e+b<<2+16)))
	f = r
	goto b
g:
	j = 1
	goto h
}
func Fn3229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, f, i, j, b, d, k, l, e int32
	c = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(g) < uint32(c) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < h-f {
		b = f
		goto a
	}
c:
	i = Fn3247(m, l0, 1, c)
	a = m.M
	if 0 <= i {
		goto d
	}
	return -1
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch k + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = c
	e = b
b:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = e + 1
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = j
	goto a
f:
	*(*uint16)(unsafe.Add(a, uint32(d+b<<1))) = uint16(c)
	e = b
	goto b
e:
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(c)
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = l
	goto b
}
func Fn3252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, f, i, j, b, d, k, l, e int32
	c = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(g) < uint32(c) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < h-f {
		b = f
		goto a
	}
c:
	i = Fn3247(m, l0, 1, c)
	a = m.M
	if 0 <= i {
		goto d
	}
	return -1
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch k + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = c
	e = b
b:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = e + 1
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = j
	goto a
f:
	*(*uint16)(unsafe.Add(a, uint32(d+b<<1))) = uint16(c)
	e = b
	goto b
e:
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(c)
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = l
	goto b
}
func Fn3328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, o, p, Q, u, j, R, e, v, S, b, c, T, w, x, y int32
	var z, A, B, f, q, r, C, U, V, D, E, W, g, k, X, h int32
	var F, Y, G, Z, s, aa, ab, ac, H, I, i, ad, ae, J, af, K int32
	var L, ag, ah, N, ai, d, l, O, P, n int32
	_, _ = X, ae
	if l3 == -1 {
		goto g
	}
	t = 0
	if l3 < 1 {
		e = t
		goto b
	}
	o = t
	p = l1
h:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if Q == 0 {
		e = o
		goto b
	}
	u = o + 1
	if l3 != u {
		o = u
		p = p + 4
		goto h
	}
	e = l3
b:
	v = -1
	if v < l2 {
		goto i
	}
	S = Fn3306(m, l0, l1, e)
	a = m.M
	return S
g:
	j = 0
j:
	R = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	if R != 0 {
		j = j + 4
		goto j
	}
	e = (j + 0) >> 2
	goto b
i:
	b = Fn3305(m, l1, e)
	a = m.M
	if b == 0 {
		n = v
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 0&base.B2i32(-1 < c) != 0 {
		goto e
	}
	if c < l2 {
		goto e
	}
	T = Fn3254(m, l0, b)
	a = m.M
	l = T
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		n = l
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		n = l
		goto c
	}
	Fn2323(m, b)
	a = m.M
	n = l
c:
	return n
e:
	w = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if w&64 != 0 {
		B = 127
		goto l
	}
	x = 2
	y = int32(uint32(w)>>(uint(x)%32)) & 7
	if y == x {
		goto m
	}
	z = 1114111
n:
	if y == 1 {
		goto o
	}
	A = z
p:
	B = A
l:
	if l2 < c {
		goto q
	}
	f = l2
r:
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(q) < uint32(B) {
		goto s
	}
	C = q
t:
	if f == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if U-V < f {
		D = C
		goto f
	}
d:
	g = l2 - c
	k = 0
	X = base.B2i32(k < g)
	if k < g {
		goto u
	}
	h = k
v:
	F = l4 & 1
	if F != 0 {
		goto w
	}
	if k < g {
		goto x
	}
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = Y
y:
	i = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = Fn3298(m, ad, I, b, i, c, i)
	a = m.M
	J = l0 + 20
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	K = af + c
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if F == i {
		d = i
		goto a
	}
	if g < 1 {
		d = i
		goto a
	}
	L = -1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = Fn3329(m, ag, K, h, 32)
	a = m.M
	if ah == L {
		d = L
		goto a
	}
	N = l0 + 20
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + h
	d = 0
a:
	l = d
	goto k
m:
	z = 65535
	goto n
o:
	A = 255
	goto p
q:
	f = c
	goto r
f:
	E = -1
	W = Fn3247(m, l0, f, D)
	a = m.M
	if W == E {
		d = E
		goto a
	}
	goto d
z:
	if f == 0 {
		goto d
	}
	D = r
	goto f
s:
	r = Fn3319(m, b, 0, c)
	a = m.M
	if uint32(q) < uint32(r) {
		goto z
	}
	C = r
	goto t
u:
	h = g
	goto v
x:
	G = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = l0 + 20
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	ab = Fn3329(m, Z, aa, h, 32)
	a = m.M
	if ab == G {
		d = G
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	H = ac + h
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	I = H
	goto y
}
func Fn3385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, b, e, f, n, o, d, g, p, c, q, r int32
	var s int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&16 != 0 {
		goto b
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	b = Fn3310(m, 16861263)
	a = m.M
	if b == j {
		goto a
	}
	Fn4458(m, l, k, b)
	a = m.M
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
	return -1
b:
	if l1 < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < n {
		goto d
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4467(m, o, 16906276)
	a = m.M
	return -1
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d&32 == 0 {
		goto e
	}
	if d&64 != 0 {
		goto f
	}
	g = 28
g:
	c = l0 + g
h:
	switch int32(uint32(d)>>2)&7 + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l1<<2)))
	return s
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c = p
	goto h
f:
	g = 20
	goto g
j:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c+l1<<1))))
	return r
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+l1))))
	return q
}
func Fn3389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, f, i, j, b, d, k, l, e int32
	c = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(g) < uint32(c) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < h-f {
		b = f
		goto a
	}
c:
	i = Fn3247(m, l0, 1, c)
	a = m.M
	if 0 <= i {
		goto d
	}
	return -1
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch k + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = c
	e = b
b:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = e + 1
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = j
	goto a
f:
	*(*uint16)(unsafe.Add(a, uint32(d+b<<1))) = uint16(c)
	e = b
	goto b
e:
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(c)
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = l
	goto b
}
func Fn3424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, c int32
	_, _ = h, l
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&16 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
		if j&16 != 0 {
			n = Fn3425(m, l0, l1, l2, l3)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
			k = *(*int32)(unsafe.Add(a, _consts[5]))
			l = Fn4454(m, k, 16951421, b+16)
			a = m.M
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = *(*int32)(unsafe.Add(a, _consts[5]))
		h = Fn4454(m, g, 16951421, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 32
	return c
}
func Fn3430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, c int32
	_, _ = h, l
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&16 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
		if j&16 != 0 {
			n = Fn3431(m, l0, l1, l2, l3, l4)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
			k = *(*int32)(unsafe.Add(a, _consts[5]))
			l = Fn4454(m, k, 16951421, b+16)
			a = m.M
			c = -2
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = *(*int32)(unsafe.Add(a, _consts[5]))
		h = Fn4454(m, g, 16951421, b)
		a = m.M
		c = -2
	}
	m.G0 = b + 32
	return c
}
func Fn3433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var a, f, g, h, d, i, j, k, b, l, e, n, o, t, p, q int32
	var r, s int32
	a = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	if a < l3 {
		d = a
	} else {
		if l3 <= -1 {
			f = a + l3
			g = 0
			if g < f {
				h = f
			} else {
				h = g
			}
			d = h
		} else {
			d = l3
		}
	}
	i = a + l2
	j = 0
	if j < i {
		k = i
	} else {
		k = j
	}
	if l2 < 0 {
		b = k
	} else {
		b = l2
	}
	l = d - b
	if 1 <= l {
		e = *(*int32)(unsafe.Add(c, uint32(l0+16)))
		n = int32(uint32(e)>>2) & 7
		if e&32 == 0 {
			t = *(*int32)(unsafe.Add(c, uint32(l0+28)))
			p = t
		} else {
			if e&64 != 0 {
				o = 20
			} else {
				o = 28
			}
			p = l0 + o
		}
		q = -1
		r = Fn3378(m, p+n*b, n, l, l1, l4)
		c = m.M
		if r == q {
			s = q
		} else {
			s = r + b
		}
		return s
	}
	return -1
}
func Fn3434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, c int32
	_, _ = h, l
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&16 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
		if j&16 != 0 {
			n = Fn3435(m, l0, l1, l2, l3, l4)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
			k = *(*int32)(unsafe.Add(a, _consts[5]))
			l = Fn4454(m, k, 16951421, b+16)
			a = m.M
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = *(*int32)(unsafe.Add(a, _consts[5]))
		h = Fn4454(m, g, 16951421, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 32
	return c
}
func Fn3440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, A, k, l, b, n, o, c, p, q, B, r, s, C, t int32
	var u, d, e, f, v, w, x, y, z, g, h int32
	if l0 == l1 {
		return 1
	}
	i = 0
	j = 8
	A = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	if A != k {
		h = i
		goto a
	}
	l = 16
	b = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = 2
	o = 7
	c = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	p = int32(uint32(c)>>(uint(n)%32)) & o
	if int32(uint32(b)>>(uint(n)%32))&o != p {
		h = i
		goto a
	}
	if c&32 == 0 {
		goto c
	}
	if c&64 != 0 {
		goto d
	}
	q = 28
e:
	r = l0 + q
f:
	if b&32 == 0 {
		goto g
	}
	if b&64 != 0 {
		goto h
	}
	s = 28
i:
	t = l1 + s
j:
	u = p * k
	d = 0
	if u == d {
		g = d
		goto b
	}
	e = r
	f = t
	v = u
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w != x {
		goto l
	}
	y = 1
	z = v + -1
	if z != 0 {
		e = e + y
		f = f + y
		v = z
		goto k
	}
	g = d
b:
	h = base.B2i32(g == 0)
a:
	return h
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	r = B
	goto f
d:
	q = 20
	goto e
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	t = C
	goto j
h:
	s = 20
	goto i
l:
	g = w - x
	goto b
}
func Fn3442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, d, b, e, f, g, j, k, l, h, n, o, p, q, c int32
	_ = q
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	e = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if j&d == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if k&16 == 0 {
		goto a
	}
	if l0 != l1 {
		goto c
	}
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	h = 12
	n = *(*int32)(unsafe.Add(a, uint32(f+h)))
	o = *(*int32)(unsafe.Add(a, uint32(g+h)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = Fn4454(m, p, 16831626, b)
	a = m.M
	c = -1
	goto b
c:
	l = Fn3443(m, l0, l1)
	a = m.M
	c = l
	goto b
}
func Fn3483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, A, k, l, b, n, o, c, p, q, B, r, s, C, t int32
	var u, d, e, f, v, w, x, y, z, g, h int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	i = 0
	j = 8
	A = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	if A != k {
		h = i
		goto a
	}
	l = 16
	b = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = 2
	o = 7
	c = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	p = int32(uint32(c)>>(uint(n)%32)) & o
	if int32(uint32(b)>>(uint(n)%32))&o != p {
		h = i
		goto a
	}
	if c&32 == 0 {
		goto d
	}
	if c&64 != 0 {
		goto e
	}
	q = 28
f:
	r = l0 + q
g:
	if b&32 == 0 {
		goto h
	}
	if b&64 != 0 {
		goto i
	}
	s = 28
j:
	t = l1 + s
k:
	u = p * k
	d = 0
	if u == d {
		g = d
		goto c
	}
	e = r
	f = t
	v = u
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w != x {
		goto m
	}
	y = 1
	z = v + -1
	if z != 0 {
		e = e + y
		f = f + y
		v = z
		goto l
	}
	g = d
c:
	return base.B2i32(g == 0)
a:
	return h
b:
	h = base.B2i32(l0 == l1)
	goto a
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	r = B
	goto g
e:
	q = 20
	goto f
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	t = C
	goto k
i:
	s = 20
	goto j
m:
	g = w - x
	goto c
}
func Fn3612(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, f, b, g, c, d, h, k, l, n, i, o, p, q, r, e int32
	_ = p
	j = m.G0
	f = 16
	b = j - f
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	if g == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if c < 1 {
		goto c
	}
	d = 16
	h = c
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = *(*int32)(unsafe.Add(a, uint32(k+d)))
	n = Fn2347(m, l)
	a = m.M
	if n == -1 {
		e = -1
		goto a
	}
	i = h + -1
	if i != 0 {
		d = d + 4
		h = i
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = Fn4454(m, o, 16805006, b)
	a = m.M
	e = -1
a:
	m.G0 = b + 16
	return e
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = Fn2347(m, q)
	a = m.M
	e = r
	goto a
}
func Fn3627(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, i, f, g, j, h, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d != -1 {
		h = d
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 19619644 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c < 1 {
		goto a
	}
	if 1073741823 < uint32(c) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
d:
	e = l0 + 16
	i = Fn2347(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = i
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
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	h = j
c:
	return h
a:
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, k, 16780860)
	a = m.M
	return -1
}
func Fn3648(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, f, g, o, p, q, h, r, w, s, i, j, t, x, y int32
	var u, b, z, A, B, k, c, d, v, l int32
	_, _ = x, B
	if l0 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19649256 {
		goto a
	}
	n = 19649256
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto f
	}
	g = e
g:
	if g != n {
		goto h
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
	if t == 19649924 {
		goto a
	}
e:
	x = 0
	y = m.G0
	u = 16
	b = y - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937649
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1001
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = Fn4459(m, z, A, 16855515, b)
	a = m.M
	m.G0 = b + u
	return 0
a:
	k = 19619644
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == k {
		l = k
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d < 1 {
		l = k
		goto d
	}
	if 1073741823 < uint32(d) {
		goto i
	}
	if d == 1073741823 {
		goto j
	}
	v = d
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = v
i:
	l = c
d:
	return l
b:
	j = i
	goto c
f:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if q < 1 {
		i = p
		goto b
	}
	h = f + 16
	r = q
l:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w == n {
		goto m
	}
	s = r + -1
	if s == 0 {
		i = p
		goto b
	}
	h = h + 4
	r = s
	goto l
n:
	i = 0
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if o != 0 {
		g = o
		goto g
	}
	goto n
m:
	j = 1
	goto c
j:
	v = 1073741824
	goto k
}
func Fn3699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, g, r, d, i, s, t, b, h, u, j, k, e, l, n, c int32
	var o, p, f int32
	q = m.G0
	g = q - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	r = m.G0
	d = r - 48
	m.G0 = d
	i = d + 12
	Fn3245(m, i)
	a = m.M
	s = Fn3325(m, i, l2, l3)
	a = m.M
	if -1 < s {
		t = Fn3264(m, d+12)
		a = m.M
		b = t
	} else {
		Fn3249(m, d+12)
		a = m.M
		b = 0
	}
	m.G0 = d + 48
	if b != 0 {
		h = 0
		u = *(*int32)(unsafe.Add(a, _consts[28]))
		if l0 != 0 {
			j = l0
		} else {
			j = u
		}
		k = 0
		e = Fn3700(m, b, j, l1, k, k)
		a = m.M
		if e != 0 {
			l = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < l {
				c = h
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = n
				if n != 0 {
					c = h
				} else {
					Fn2323(m, e)
					a = m.M
					c = h
				}
			}
		} else {
			c = -1
		}
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
			f = c
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
				f = c
			} else {
				Fn2323(m, b)
				a = m.M
				f = c
			}
		}
	} else {
		f = -1
	}
	m.G0 = g + 16
	return f
}
func Fn3713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, g, q, d, i, r, s, b, h, t, j, e, k, l, c, n int32
	var o, f int32
	p = m.G0
	g = p - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	q = m.G0
	d = q - 48
	m.G0 = d
	i = d + 12
	Fn3245(m, i)
	a = m.M
	r = Fn3325(m, i, l3, l4)
	a = m.M
	if -1 < r {
		s = Fn3264(m, d+12)
		a = m.M
		b = s
	} else {
		Fn3249(m, d+12)
		a = m.M
		b = 0
	}
	m.G0 = d + 48
	if b != 0 {
		h = 0
		t = *(*int32)(unsafe.Add(a, _consts[28]))
		if l1 != 0 {
			j = l1
		} else {
			j = t
		}
		e = Fn3700(m, b, j, 1, l0, 0)
		a = m.M
		if e != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < k {
				c = h
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = l
				if l != 0 {
					c = h
				} else {
					Fn2323(m, e)
					a = m.M
					c = h
				}
			}
		} else {
			c = -1
		}
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
			f = c
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
				f = c
			} else {
				Fn2323(m, b)
				a = m.M
				f = c
			}
		}
	} else {
		f = -1
	}
	m.G0 = g + 16
	return f
}
func Fn3749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var t, u, v, w, x, y, g, h, d, i, j, z, A, c, k, e int32
	var f, l, n, o, p, q, B, C, r, b, s int32
	if l0 == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, u, 16864541)
		a = m.M
		return t
	}
	if l1 == 0 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, w, 16864582)
		a = m.M
		return v
	}
	if l2 == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, y, 16864619)
		a = m.M
		return x
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(z) < uint32(j) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = A
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	B = Fn4493(m)
	a = m.M
	b = B
e:
	if b == 0 {
		return 0
	}
	s = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+s))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	C = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(C+8)))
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
	o = f + g
	p = e
	goto b
}
func Fn3751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var s, t, u, v, g, h, d, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, t, 16840095)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, v, 16840130)
		a = m.M
		return u
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l9+h)))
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
	b = y
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 10
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l8
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l7
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l9+4)))
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l9+4))) = r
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
func Fn3752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var s, t, u, v, g, h, d, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, t, 16839927)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, v, 16839967)
		a = m.M
		return u
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l9+h)))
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
	b = y
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 11
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l8
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l7
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l9+4)))
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l9+4))) = r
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
func Fn3772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, g, d, h, i, j, y, z, c, k, e int32
	var f, l, n, o, p, q, A, B, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, t, 16850579)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, v, 16850614)
		a = m.M
		return u
	}
	if l2 == 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, x, 16850543)
		a = m.M
		return w
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(y) < uint32(j) {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = z
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	A = Fn4493(m)
	a = m.M
	b = A
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	B = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(B+8)))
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
func Fn3775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, g, d, h, i, j, y, z, c, k, e int32
	var f, l, n, o, p, q, A, B, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, t, 16848752)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, v, 16848717)
		a = m.M
		return u
	}
	if l2 == 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, x, 16848787)
		a = m.M
		return w
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(y) < uint32(j) {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = z
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	A = Fn4493(m)
	a = m.M
	b = A
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	B = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(B+8)))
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
func Fn3792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, g, d, h, i, j, y, z, c, k, e int32
	var f, l, n, o, p, q, A, B, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, t, 16889630)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, v, 16889591)
		a = m.M
		return u
	}
	if l2 == 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, x, 16889553)
		a = m.M
		return w
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(y) < uint32(j) {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = z
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	A = Fn4493(m)
	a = m.M
	b = A
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	B = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(B+8)))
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
func Fn3793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var t, u, v, w, x, y, g, d, h, i, j, z, A, c, k, e int32
	var f, l, n, o, p, q, B, C, r, b, s int32
	if l0 == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, u, 16786829)
		a = m.M
		return t
	}
	if l1 == 0 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, w, 16786869)
		a = m.M
		return v
	}
	if l2 == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, y, 16786791)
		a = m.M
		return x
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(z) < uint32(j) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = A
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	B = Fn4493(m)
	a = m.M
	b = B
e:
	if b == 0 {
		return 0
	}
	s = 24
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+s))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	C = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(C+8)))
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
func Fn3824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, f, g, R, S, p, b, q, r, s, T, t, u, v, w int32
	var x, k, y, U, z, V, c, A, B, h, i, W, X, C, e, D int32
	var E, F, G, l, H, Y, I, Z, J, K, j, aa, ab, L, N, O int32
	var P, ac, Q, n int32
	if l1 == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if -1 < d {
		goto g
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	c = 0
c:
	if c == 0 {
		return 0
	}
	if d < 1 {
		goto a
	}
	K = d
	j = 0
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+j)))
	L = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, ab)
	a = m.M
	if L != 0 {
		goto i
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		n = N
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		n = N
		goto b
	}
	Fn2323(m, c)
	a = m.M
	return 0
f:
	A = 0
	B = 0
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	if i == B {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44]))) = X + -1
	Fn2386(m, i)
	a = m.M
	e = i
k:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = e + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = l
	H = e + -4
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | Y&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = A
	*(*int32)(unsafe.Add(a, uint32(e+8))) = A
	I = D + 3824
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	J = e
l:
	return J
g:
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	if g == o {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))) = S + -1
	Fn2386(m, g)
	a = m.M
	b = g
n:
	if d != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
p:
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	y = b + -4
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | U&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	z = u + 3824
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	c = b
	goto c
d:
	c = t
	goto c
m:
	p = Fn4588(m, 19608672)
	a = m.M
	if p == 0 {
		t = o
		goto d
	}
	b = p
	goto n
o:
	q = Fn2580(m, d, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = q
	if q != 0 {
		goto p
	}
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
	T = Fn4493(m)
	a = m.M
	t = T
	goto d
q:
	J = B
	goto l
j:
	C = Fn4588(m, 19608672)
	a = m.M
	if C == 0 {
		goto q
	}
	e = C
	goto k
b:
	return n
a:
	n = c
	goto b
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(ac+j))) = L
	Q = K + -1
	if Q != 0 {
		K = Q
		j = j + 4
		goto h
	}
	goto a
	goto a
}
func Fn3922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, n, o, g, p, h, i, q, r, d, j, k, e, s, t int32
	var l, u, b int32
	c = 1
	if l2 != 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n != 22 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o != 6 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != 28 {
		b = c
		goto a
	}
	h = 4
	i = *(*int32)(unsafe.Add(a, uint32(f+h)))
	q = *(*int32)(unsafe.Add(a, uint32(i+h)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&16 == 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j < 1 {
		goto b
	}
	k = j
	e = d + 8
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 25 {
		goto d
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	k = l
	e = e + 4
	goto c
a:
	return b
b:
	u = Fn3925(m, l0, i, d, l1)
	a = m.M
	b = u
	goto a
d:
	return 1
}
func Fn3966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, t, j, e, k, u, c, v, w, l, x, y, z, A, B, b int32
	var C, n, g, D, E, o, p, h, i, q, r, s, d int32
	_ = A
	f = 0
	t = m.G0
	j = 16
	e = t - j
	m.G0 = e
	k = 16871210
	u = m.G0
	c = u - j
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(v+8)))
	l = *(*int32)(unsafe.Add(a, uint32(w+3840)))
	if l != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, x, 16899179)
	a = m.M
	b = f
d:
	m.G0 = c + 16
	if b == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	C = m.G0
	n = 16
	g = C - n
	m.G0 = g
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	E = Fn5582(m, D, 16787788, 16963679, e)
	a = m.M
	m.G0 = g + n
	if -1 < E {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		d = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	h = 0
	if p == h {
		s = h
		goto b
	}
	d = h
a:
	m.G0 = e + 16
	return d
c:
	y = Fn2030(m, l, k, c+12)
	a = m.M
	if y != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	z = *(*int32)(unsafe.Add(a, _consts[32]))
	A = Fn4454(m, z, 16832533, c)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = B
	goto d
b:
	Fn2323(m, b)
	a = m.M
	d = s
	goto a
e:
	i = Fn899(m, b, l1, l2, l3)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		d = i
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		d = i
		goto a
	}
	s = i
	goto b
}
func Fn3976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, i, e, f, j, k, d, g, l, b int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if l2&-2 == 2 {
		goto b
	}
	i = Fn4626(m, 16835047, l2, 2, 3)
	a = m.M
	if i != 0 {
		goto b
	}
	b = 0
a:
	m.G0 = c + 16
	return b
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 3 {
		goto c
	}
	j = Fn2340(m, f, e, c+12)
	a = m.M
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = k
	goto a
c:
	l = Fn2349(m, f, e)
	a = m.M
	b = l
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	b = d
	goto a
}
func Fn3978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, f, k, g, l, n, o, d, e, h, i, b int32
	j = m.G0
	c = j - 16
	m.G0 = c
	if l2 == 2 {
		goto b
	}
	f = 2
	k = Fn4626(m, 16835055, l2, f, f)
	a = m.M
	if k != 0 {
		goto b
	}
	b = 0
a:
	m.G0 = c + 16
	return b
b:
	g = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	o = Fn2340(m, l, n, c+12)
	a = m.M
	if o < g {
		b = g
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		b = 19571624
		goto a
	}
	e = 19571608
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		b = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		b = e
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = e
	goto a
}
func Fn4037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, j, e, k, f, l, g, n, h, o, i, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = b & 32
	switch int32(uint32(b)>>2)&7 + -1 {
	case 0:
		if c == 0 {
			j = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			e = j
		} else {
			if b&64 != 0 {
				d = 20
			} else {
				d = 28
			}
			e = l0 + d
		}
		k = int32(*(*uint8)(unsafe.Add(a, uint32(e+l1))))
		return k
	case 1:
		if c == 0 {
			l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			g = l
		} else {
			if b&64 != 0 {
				f = 20
			} else {
				f = 28
			}
			g = l0 + f
		}
		n = int32(*(*uint16)(unsafe.Add(a, uint32(g+l1<<1))))
		return n
	default:
		if c == 0 {
			o = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			i = o
		} else {
			if b&64 != 0 {
				h = 20
			} else {
				h = 28
			}
			i = l0 + h
		}
		p = *(*int32)(unsafe.Add(a, uint32(i+l1<<2)))
		return p
	}
}
func Fn4061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, e, f, g, d, h, i, o, p, q, j, r, s, t, b, k int32
	var l, c int32
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = *(*int32)(unsafe.Add(a, uint32(n+84)))
	if e&67108864 == 0 {
		goto d
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g < 1 {
		c = f
		goto b
	}
	d = l1 + 16
	h = g
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(i+4)))
	p = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if -1 < p {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if q&64 == 0 {
		goto a
	}
	j = h + -1
	if j == 0 {
		c = f
		goto b
	}
	d = d + 4
	h = j
	goto e
b:
	return c
a:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	b = Fn3310(m, 16924186)
	a = m.M
	if b == s {
		goto c
	}
	Fn4458(m, l0, t, b)
	a = m.M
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
	c = -1
	goto b
d:
	if -1 < e {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+87))))
	if r&64 != 0 {
		c = 0
		goto b
	}
	goto a
	goto a
}
func Fn4091(m *base.Module) int32 {
	a := m.M
	var k, d, e, b, f, l, n, g, o, h, p, i, c, j int32
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if e == k {
		goto c
	}
	b = e
d:
	f = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < f {
		goto e
	}
	if f == 1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+28)))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	g = n & -2
	o = *(*int32)(unsafe.Add(a, uint32(g+120)))
	if uint32(g+o<<1+128) <= uint32(l) {
		goto a
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h != 0 {
		b = h
		goto d
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(d+8)))
	i = p + 3844
f:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
b:
	return c
a:
	i = b + 16
	goto f
}
func Fn4096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, x, i, j, y, z, k, b, l, A, n, o, p, B int32
	var C, D, E, q, c, r, s, d, t, F, u, G, H, e, v, w int32
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g != 19610276 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(h)) {
		x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		i = 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = x * (i - h&3)
		return i
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if j == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+132)))
	if y == 0 {
		goto d
	}
	z = m.G0
	k = z - 16
	m.G0 = k
	b = Fn509(m, l0)
	a = m.M
	if b != 0 {
		goto h
	}
	d = -1
a:
	m.G0 = k + 16
	if d != -1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if t == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if F != 0 {
		u = 0
		goto i
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = 1
i:
	return u
d:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	e = Fn3310(m, 16920040)
	a = m.M
	if e == G {
		goto b
	}
	Fn4458(m, f, H, e)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	return 0
h:
	l = Fn1792(m, b)
	a = m.M
	if l != -1 {
		c = l
		goto f
	}
	A = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if o == A {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if p == 0 {
		goto c
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = Fn4470(m, p, C)
	a = m.M
	if D == B {
		goto c
	}
	Fn4460(m, n)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if E&3 == 2 {
		goto j
	}
	q = 2147483647
k:
	c = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		d = c
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = c
	goto a
c:
	c = -1
	goto f
j:
	q = -2147483648
	goto k
}
func Fn4098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, o, e, g, p, q, r, f int32
	h = m.G0
	b = h - 32
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	d = 19619644
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = *(*int32)(unsafe.Add(a, uint32(i+3872)))
	if base.B2i32(l1 == j) == 0 {
		goto e
	}
	k = m.G0
	c = k - 16
	m.G0 = c
	l = Fn1789(m, l6, c+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		e = l
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, o, 16788227)
	a = m.M
	e = -1
f:
	m.G0 = c + 16
	if e != -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if g == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		f = 0
		goto b
	}
a:
	q = Fn4802(m, l4, l2, d, l5, e)
	a = m.M
	f = q
b:
	m.G0 = b + 32
	return f
c:
	d = l3
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	r = Fn899(m, l1, b, 5, 0)
	a = m.M
	f = r
	goto b
}
func Fn4195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, c, y, d, z, A, B, n, o, i, C, j, e, D, p, b int32
	var q, k, E, F, r, G, s, t, f, l, u, g, v, w, h int32
	var H, I, J, K, L int64
	x = m.G0
	c = x - 16
	m.G0 = c
	if l2 != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0+44)))
		d = Fn4236(m, y, l2, 1)
		a = m.M
		if d != 0 {
			z = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			A = *(*int32)(unsafe.Add(a, uint32(z+728)))
			B = Fn4234(m, A, d)
			a = m.M
			n = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < n {
			} else {
				o = n + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = o
				if o != 0 {
				} else {
					Fn2323(m, d)
					a = m.M
				}
			}
			i = B
		} else {
			i = -1
		}
		if 0 <= i {
			C = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			j = *(*int32)(unsafe.Add(a, uint32(C+28)))
			H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
			I = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(c))) = I
			e = -1
			D = m.G0
			p = 16
			b = D - p
			m.G0 = b
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = 429496729644
			q = j + 8
			J = *(*int64)(unsafe.Add(a, uint32(q)))
			*(*int64)(unsafe.Add(a, uint32(b))) = J
			k = j + p
			E = *(*int32)(unsafe.Add(a, uint32(k)))
			F = Fn4148(m, b, E+1)
			a = m.M
			if F == e {
				l = e
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(q))) = r
				G = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(j+12))) = G
				s = *(*int32)(unsafe.Add(a, uint32(k)))
				t = s + 1
				*(*int32)(unsafe.Add(a, uint32(k))) = t
				if t == 0 {
					l = e
				} else {
					f = r + s*44
					*(*int32)(unsafe.Add(a, uint32(f))) = 81
					*(*int32)(unsafe.Add(a, uint32(f+4))) = i
					K = *(*int64)(unsafe.Add(a, uint32(c)))
					*(*int64)(unsafe.Add(a, uint32(f+8))) = K
					L = *(*int64)(unsafe.Add(a, uint32(c)+8))
					*(*int64)(unsafe.Add(a, uint32(f+16))) = L
					l = 0
				}
			}
			m.G0 = b + 16
			if l == -1 {
				u = e
			} else {
				u = 0
			}
			g = u
		} else {
			g = -1
		}
		v = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < v {
			h = g
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(l2))) = w
			if w != 0 {
				h = g
			} else {
				Fn2323(m, l2)
				a = m.M
				h = g
			}
		}
	} else {
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn4205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var N, e, s, t, O, P, f, Q, c, u, R, v, w, j, x, S int32
	var k, y, l, z, T, g, n, A, B, C, D, b, E, F, U, o int32
	var h, V, G, d, H, p, W, X, I, Y, J, K, i, q, L, r int32
	var Z, aa, ab, ac, ad int64
	N = m.G0
	e = N - 16
	m.G0 = e
	s = -1
	t = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	O = *(*int32)(unsafe.Add(a, uint32(t+8)))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	f = Fn5560(m, O, P, l4)
	a = m.M
	if f == 0 {
		r = s
		goto b
	}
	Q = m.G0
	c = Q - 16
	m.G0 = c
	u = -1
	R = Fn1954(m, l3, f, c+12)
	a = m.M
	if R < 0 {
		b = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	j = Fn1812(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j == 0 {
		b = u
		goto a
	}
	x = -1
	S = Fn1964(m, l3, f, j)
	a = m.M
	if x < S {
		g = w
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		b = x
		goto a
	}
	l = -1
	z = y + l
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z == 0 {
		C = k
		D = l
		goto d
	}
	b = l
a:
	m.G0 = c + 16
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	if b < 0 {
		r = s
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	o = *(*int32)(unsafe.Add(a, uint32(U+28)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	h = -1
	V = m.G0
	G = 16
	d = V - G
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	H = o + 8
	ab = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ab
	p = o + G
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	X = Fn4148(m, d, W+1)
	a = m.M
	if X == h {
		q = h
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = Y
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = J + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	if K == 0 {
		q = h
		goto f
	}
	i = I + J*44
	*(*int32)(unsafe.Add(a, uint32(i))) = l2
	*(*int32)(unsafe.Add(a, uint32(i+4))) = int32(int64(b<<(uint(l5)%32)) | int64(l6))
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = ad
	q = 0
f:
	m.G0 = d + 16
	if q == -1 {
		goto h
	}
	L = 0
i:
	r = L
b:
	m.G0 = e + 16
	return r
d:
	Fn2323(m, C)
	a = m.M
	b = D
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A <= 1073741823 {
		goto j
	}
	b = g
	goto a
g:
	T = Fn1790(m, v)
	a = m.M
	g = T
	goto c
j:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		b = g
		goto a
	}
	C = n
	D = g
	goto d
h:
	L = h
	goto i
}
func Fn4291(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, i, c, e, j, k, l, f, n, o, d int32
	_, _ = i, l
	g = m.G0
	b = g - 32
	m.G0 = b
	if uint32(l0) < 8 {
		c = *(*int32)(unsafe.Add(a, _consts[10]))
		e = c + l0<<2
		j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
		if j != 0 {
			f = 0
			*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))) = f
			n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
			o = n & base.I32_rotl(int32(-2), l0)
			*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = uint8(o)
			d = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
			k = *(*int32)(unsafe.Add(a, _consts[0]))
			l = Fn4454(m, k, 16935062, b+16)
			a = m.M
			d = -1
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		h = *(*int32)(unsafe.Add(a, _consts[0]))
		i = Fn4454(m, h, 16935215, b)
		a = m.M
		d = -1
	}
	m.G0 = b + 32
	return d
}
func Fn4323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, f, n, e, g, h, d int32
	_ = l
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19655544 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		n = Fn4681(m, c, l1, b+12)
		a = m.M
		e = n + -1
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
			d = e
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			if h != 0 {
				d = e
			} else {
				Fn2323(m, c)
				a = m.M
				d = e
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		k = *(*int32)(unsafe.Add(a, _consts[5]))
		l = Fn4454(m, k, 16959637, b)
		a = m.M
		d = -1
	}
	m.G0 = b + 16
	return d
}
func Fn4353(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, h, C, d, j, D, E, c, k, e, l, n, F, o, f, p int32
	var q, r, G, s, t, b, H, i, u, g, v, w, x, y, z, A int32
	B = m.G0
	h = B - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	C = m.G0
	d = C - 48
	m.G0 = d
	j = d + 12
	Fn3245(m, j)
	a = m.M
	D = Fn3325(m, j, l1, l2)
	a = m.M
	if -1 < D {
		goto e
	}
	Fn3249(m, d+12)
	a = m.M
	c = 0
f:
	m.G0 = d + 48
	if c == 0 {
		goto c
	}
	k = l0 + 88
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l != -5524 {
		goto g
	}
	n = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	o = F + 88
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if f == n {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	s = G
h:
	Fn4458(m, l0, s, c)
	a = m.M
	if e == 0 {
		goto a
	}
	t = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	if b != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	m.G0 = h + 16
	return
e:
	E = Fn3264(m, d+12)
	a = m.M
	c = E
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	if r != 0 {
		s = r
		goto h
	}
	goto b
a:
	goto d
i:
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if H == 0 {
		goto j
	}
	i = l0 + 88
	u = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	Fn1187(m, b, e)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	if g == u {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto a
	}
	Fn2323(m, g)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = e
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
}
func Fn4354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, J, r, g, s, t, K, j, u, v, L, N, O, w, x int32
	var b, y, P, d, e, k, l, z, Q, R, S, A, T, U, f, B int32
	var C, n, c, D, E, F, h, G, i, H, I, o int32
	_ = T
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p != -5524 {
		goto j
	}
	q = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	r = J + 88
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if g == q {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto a
	}
	Fn2323(m, g)
	a = m.M
a:
	j = 0
k:
	u = -1
	v = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if v != 0 {
		goto l
	}
	L = Fn4470(m, 0, j)
	a = m.M
	w = L
m:
	if w == 0 {
		o = u
		goto e
	}
	x = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	if l1 == 0 {
		goto n
	}
	y = -9
	P = m.G0
	d = P - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if b == 0 {
		goto f
	}
	e = Fn2333(m, b)
	a = m.M
	if e != 0 {
		goto o
	}
	n = -1
g:
	m.G0 = d + 16
	if n < 0 {
		o = u
		goto e
	}
n:
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if c == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
h:
	if c != 0 {
		goto p
	}
	h = b
b:
	G = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	if i == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	o = 0
e:
	return o
j:
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	j = K
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(v+4)))
	O = Fn4470(m, N, j)
	a = m.M
	w = O
	goto m
f:
	n = 0
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	k = 0
	l = Fn3380(m, e, d+12)
	a = m.M
	if l == k {
		f = k
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = Fn9540(m, l)
	a = m.M
	if z == Q {
		goto q
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, S, 16842831)
	a = m.M
	f = R
d:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	if f != 0 {
		goto r
	}
	n = -1
	goto g
q:
	A = Fn2575(m, z+1)
	a = m.M
	if A == 0 {
		T = Fn4493(m)
		a = m.M
		f = k
		goto d
	}
	U = Fn9536(m, A, l)
	a = m.M
	f = U
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto f
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		h = c
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		h = c
		goto b
	}
	Fn2323(m, b)
	a = m.M
	h = c
	goto b
}
func Fn4368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, K, q, f, r, s, d, L, t, g, u, v, N int32
	var e, w, c, O, k, x, h, y, z, A, B, C, l, D, P, E int32
	var i, F, G, H, j, I, J int32
	n = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o != -5524 {
		goto h
	}
	p = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	q = K + 88
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if f == p {
		goto b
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
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	e = N
c:
	Fn4458(m, l0, e, l3)
	a = m.M
	if b == 0 {
		goto a
	}
	w = l0 + 88
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	if c != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b
g:
	if l1 == 0 {
		goto d
	}
	C = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < D {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = D + 1
j:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l+32))) = uint8(P)
	E = l + 28
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = l1
	if i == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto e
	}
	Fn2323(m, i)
	a = m.M
e:
	H = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	if j == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto d
	}
	Fn2323(m, j)
	a = m.M
d:
	return
h:
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	if d == 0 {
		goto b
	}
	if l2 != 0 {
		e = d
		goto c
	}
	if b == 0 {
		e = d
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if L != d {
		e = d
		goto c
	}
	t = l0 + 88
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	if g == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto f
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	e = d
	goto c
a:
	goto g
i:
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if O == 0 {
		goto k
	}
	k = l0 + 88
	x = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	Fn1187(m, c, b)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	if h == x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = b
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
}
func Fn4420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, d, n, b, o, D, f, E, g, F, p, h, G, i, c, q int32
	var r, s, t, j, u, v, w, k, x, y, H, e, z, I, l, J int32
	var K, L, A, B int32
	_, _ = K, L
	C = m.G0
	d = C - 16
	m.G0 = d
	n = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	b = Fn3380(m, l1, d+12)
	a = m.M
	if b == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b&3 == 0 {
		c = b
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if D != 0 {
		goto d
	}
	z = b - b
e:
	if o == z {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, I, 16842831)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	B = n
g:
	m.G0 = d + 16
	return B
h:
	L = Fn9535(m, l, b)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	B = A
	goto g
f:
	l = Fn2575(m, o+1)
	a = m.M
	if l != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = Fn1228(m, J)
	a = m.M
	goto c
b:
	z = e - b
	goto e
a:
	q = c + -5
	r = c + -4
i:
	s = 4
	t = q + s
	j = r + s
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = j
		goto i
	}
	w = t
	k = j
j:
	x = 1
	y = w + x
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H != 0 {
		w = y
		k = k + x
		goto j
	}
	e = y
	goto b
d:
	f = b + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if E == 0 {
		e = f
		goto b
	}
	g = b + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if F == 0 {
		e = g
		goto b
	}
	p = 3
	h = b + p
	if h&p == 0 {
		c = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if G == 0 {
		e = h
		goto b
	}
	i = b + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	c = i
	goto a
}
func Fn4422(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, v, h, w, x, i, j, k, c, l, n, o, y, p int32
	var d, q, r, z, A, s, e, t, u int32
	f = l0 + 4
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		h = v + 88
		w = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = g
		x = Fn4383(m, b, 1)
		a = m.M
		if -1 < x {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b)))
			if i == 0 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(b+20)))
				if j == 0 {
				} else {
					m.T0[j].(func(*base.Module, int32))(m, i)
					a = m.M
				}
				*(*int32)(unsafe.Add(a, uint32(b))) = 0
			}
			k = b + 4
			c = *(*int32)(unsafe.Add(a, uint32(k)))
			if c == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(k))) = 0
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
			o = 0
			y = *(*int32)(unsafe.Add(a, _consts[2]))
			p = y + 88
			d = *(*int32)(unsafe.Add(a, uint32(p)))
			*(*int32)(unsafe.Add(a, uint32(p))) = o
			if d == o {
			} else {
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
		}
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[2]))
		s = A + 88
		e = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = w
		if e == z {
		} else {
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
	}
	return
}
func Fn4432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, E, F, b, G, h, i, j, k, H, e, f, l, I, c, n int32
	var o, J, p, d, q, K, r, L, s, t, N, O, u, P, v, Q int32
	var R, w, g, x, S, y int32
	var z, A, T, B, C int64
	if l1 != 0 {
		goto f
	}
	Fn4503(m, 16937622, 714)
	a = m.M
b:
	p = -1
g:
	d = p
c:
	if d != -1 {
		goto d
	}
	q = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if r == q {
		s = q
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = L
h:
	if s == 0 {
		goto d
	}
	t = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if u == t {
		v = t
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = P
i:
	Q = Fn4470(m, v, N)
	a = m.M
	if Q == 0 {
		y = -1
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, R, 16816499)
	a = m.M
	return -1
e:
	return y
d:
	w = 8
	g = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = z
	A = -1
	x = l2 + w
	*(*int64)(unsafe.Add(a, uint32(x))) = A
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	if g == 0 {
		C = A
		goto j
	}
	if g != 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, S, 16931478)
	a = m.M
	B = -1
l:
	C = B
j:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1771
	*(*int64)(unsafe.Add(a, uint32(x))) = C
	y = 0
	goto e
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if E&1 == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, F, 16928100)
		a = m.M
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(b)) {
		G = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		d = G * (1 - b&3)
		goto c
	}
	h = 3
	i = int32(uint32(b) >> (uint(h) % 32))
	j = b & h
	k = i<<2 + l1
	H = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = H
	f = k + 4
	l = i + -1
m:
	if 3 < uint32(e) {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	c = I | e<<30
	n = l + -1
	if 0 < n {
		e = c
		f = f + -4
		l = n
		goto m
	}
	if c < 0 {
		goto n
	}
	d = c * (1 - j)
	goto c
a:
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, J, 16800745)
	a = m.M
	goto b
n:
	if uint32(j) < 2 {
		goto a
	}
	o = -2147483648
	if c == o {
		p = o
		goto g
	}
	goto a
k:
	T = *(*int64)(unsafe.Add(a, uint32(g+3648)))
	B = T
	goto l
}
func Fn4450(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, D, E, f, g, F, G, l, n, i, d, o, p, q, r int32
	var s, j, t, H, u, I, b, J, v, h, w, K, x, L, y, z int32
	var A, B, C, N, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c != 0 {
		goto f
	}
	b = 19731580
a:
	if b == 0 {
		return 0
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J < 1 {
		goto b
	}
	v = 0
	h = v
	w = v
g:
	K = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = *(*int32)(unsafe.Add(a, uint32(K+h)))
	L = *(*int32)(unsafe.Add(a, uint32(x+16)))
	y = m.T0[L].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if y != 0 {
		goto h
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		k = z
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		k = z
		goto c
	}
	Fn2323(m, b)
	a = m.M
	return 0
f:
	if !(-1 < c) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(c) {
		goto i
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	f = E + c<<3
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	if g == D {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = G + -1
	Fn2386(m, g)
	a = m.M
	i = g
j:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	d = i
k:
	o = c << 2
	if o == 0 {
		goto l
	}
	base.MemoryFill(m, d+16, int32(0), o)
l:
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	j = d + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	t = d + -4
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | H&3
	u = p + 3824
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	b = d
	goto a
e:
	b = 0
	goto a
m:
	n = Fn4493(m)
	a = m.M
	if n != 0 {
		d = n
		goto k
	}
	goto e
d:
	l = Fn4590(m, 19637168, c)
	a = m.M
	if l != 0 {
		i = l
		goto j
	}
	goto e
i:
	if 536870907 < uint32(c) {
		goto m
	}
	goto d
c:
	return k
b:
	k = b
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b+h+16))) = y
	C = w + 1
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if C < N {
		h = h + 4
		w = C
		goto g
	}
	goto b
	goto b
}
func Fn4454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, o, e, g, h, d, i, j, p, c, k, q, r, b, l, n int32
	f = 0
	o = m.G0
	e = o - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	h = g + 88
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	if d == f {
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
	p = m.G0
	c = p - 48
	m.G0 = c
	k = c + 12
	Fn3245(m, k)
	a = m.M
	q = Fn3325(m, k, l1, l2)
	a = m.M
	if -1 < q {
		r = Fn3264(m, c+12)
		a = m.M
		b = r
	} else {
		Fn3249(m, c+12)
		a = m.M
		b = 0
	}
	m.G0 = c + 48
	if b == 0 {
	} else {
		Fn4458(m, g, l0, b)
		a = m.M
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
	m.G0 = e + 16
	return 0
}
func Fn4459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, n, e, g, d, h, i, o, c, j, p, q, b, k, l int32
	f = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	g = l0 + 88
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	if d == f {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = i
			if i != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	o = m.G0
	c = o - 48
	m.G0 = c
	j = c + 12
	Fn3245(m, j)
	a = m.M
	p = Fn3325(m, j, l2, l3)
	a = m.M
	if -1 < p {
		q = Fn3264(m, c+12)
		a = m.M
		b = q
	} else {
		Fn3249(m, c+12)
		a = m.M
		b = 0
	}
	m.G0 = c + 48
	if b == 0 {
	} else {
		Fn4458(m, l0, l1, b)
		a = m.M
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
	m.G0 = e + 16
	return 0
}
func Fn4486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, p, e, g, h, c, i, j, d, k, l, n, o int32
	if l1 == 0 {
		goto a
	}
	f = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	return
a:
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if p == 0 {
		goto d
	}
	e = l0 + 88
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	h = b + 24
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	if c == g {
		goto b
	}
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
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
}
func Fn4487(m *base.Module, l0 int32) {
	a := m.M
	var e, g, b, q, f, h, i, c, j, k, d, l, n, o, p int32
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	g = e + 88
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	return
a:
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if q == 0 {
		goto d
	}
	f = e + 88
	h = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	i = b + 24
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = l0
	if c == h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	if d == 0 {
		goto a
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
	return
d:
	*(*int32)(unsafe.Add(a, uint32(e+88))) = l0
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
}
func Fn4517(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, e, c, p, q, r, s, f, t, u, v, w, x, y, b int32
	var g, d, h, i, j, k, l int32
	if l0 == 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	e = Fn9540(m, l0)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[10]))
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	if p == n {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	s = Fn3308(m, l0, e, q, r, 0)
	a = m.M
	b = s
b:
	if b != 0 {
		goto e
	}
	g = o + 88
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if d == h {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	Fn4518(m, 0, l1, l2, l1, -1)
	a = m.M
	return
e:
	Fn4518(m, b, l1, l2, l1, -1)
	a = m.M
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
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	if f != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
		u = Fn3339(m, l0, e, f, t)
		a = m.M
		b = u
		goto b
	}
	v = Fn5310(m, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(v+76)))
	x = Fn3358(m, w)
	a = m.M
	y = Fn3371(m, l0, e, x, 0)
	a = m.M
	b = y
	goto b
}
func Fn4551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c == 0 {
		goto d
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
		goto e
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
e:
	g = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 1 {
		goto b
	}
	i = 3
	if h&i == i {
		goto b
	}
	j = Fn4562(m, g, l1, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 1 {
		goto c
	}
	l = 3
	if k&l == l {
		goto c
	}
	n = Fn4562(m, l0, l1, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
c:
	o = Fn4564(m, l0, l1, l2)
	a = m.M
	b = o
a:
	return b
}
func Fn4578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, e, p, b, f, c, g, h, i, q, j, k, r, l, n int32
	var s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if o&64 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+164)))
	if e == 0 {
		goto b
	}
	p = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if p == 0 {
		goto a
	}
b:
	b = l0 + -4
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f&2 == 0 {
		goto a
	}
	c = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 4
	i = g + h
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	j = 3
	k = f & -4
	*(*int32)(unsafe.Add(a, uint32(i))) = q&j | k
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	l = l1 + h
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r&j | n
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s & -3
a:
	return 0
}
func Fn4593(m *base.Module, l0 int32) {
	a := m.M
	var k, c, d, b, e, l, f, n, g, o, p, h, q, r, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(k+84)))
	d = l0 + -8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		e = -4
		l = *(*int32)(unsafe.Add(a, uint32(l0+e)))
		f = l & e
		*(*int32)(unsafe.Add(a, uint32(f))) = b
		n = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = n
		g = b + 4
		o = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = o&3 | f
		p = *(*int32)(unsafe.Add(a, _consts[10]))
		h = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = q + -1
	}
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	i = r + 3752
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = j + -1
	}
	Fn2592(m, l0+(c<<17>>31-base.B2i32(c&24 != 0))<<3)
	a = m.M
	return
}
func Fn4615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, c, d, h, i, j, k, l, n, e, b, o, p, q, r, s int32
	var f int32
	_, _ = l, q
	g = m.G0
	c = g - 16
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	d = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&d == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if l3 == 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if k&536870912 == 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn4610(m, l0+16, r, l1, 0, l2, l3, c+12)
	a = m.M
	f = s
d:
	m.G0 = c + 16
	return f
a:
	l = 0
	n = m.G0
	e = 16
	b = n - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938006
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1435
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = Fn4459(m, o, p, 16855515, b)
	a = m.M
	m.G0 = b + e
	f = 0
	goto d
b:
	if l2 == 0 {
		goto a
	}
	if l3 != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn4616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, c, d, h, i, j, k, l, n, e, b, o, p, q, r, s int32
	var f int32
	_, _ = l, q
	g = m.G0
	c = g - 16
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	d = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&d == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if l3 == 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if k&536870912 == 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn4610(m, l0+16, r, l1, 0, l2, l3, c+12)
	a = m.M
	f = s
d:
	m.G0 = c + 16
	return f
a:
	l = 0
	n = m.G0
	e = 16
	b = n - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938006
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1459
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = Fn4459(m, o, p, 16855515, b)
	a = m.M
	m.G0 = b + e
	f = 0
	goto d
b:
	if l2 == 0 {
		goto a
	}
	if l3 != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn4617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, l, n, o, e, c, p, q, r, s, f int32
	var t, u, g int32
	_, _ = n, r
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	if l0 == 0 {
		goto a
	}
	d = 4
	i = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&d == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if l3 == 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	l = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if l&536870912 == 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	f = 8
	t = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	u = Fn4610(m, l0+16, t, l1, 0, l2, l3, b+f)
	a = m.M
	g = u
d:
	m.G0 = b + 16
	return g
a:
	n = 0
	o = m.G0
	e = 16
	c = o - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16938006
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1485
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = Fn4459(m, p, q, 16855515, c)
	a = m.M
	m.G0 = c + e
	g = 0
	goto d
b:
	if l2 == 0 {
		goto a
	}
	if l3 != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn4618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, l, n, o, e, c, p, q, r, s, f int32
	var t, u, g int32
	_, _ = n, r
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	if l0 == 0 {
		goto a
	}
	d = 4
	i = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&d == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if l3 == 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	l = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if l&536870912 == 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	f = 8
	t = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	u = Fn4610(m, l0+16, t, l1, 0, l2, l3, b+f)
	a = m.M
	g = u
d:
	m.G0 = b + 16
	return g
a:
	n = 0
	o = m.G0
	e = 16
	c = o - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16938006
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1510
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = Fn4459(m, p, q, 16855515, c)
	a = m.M
	m.G0 = c + e
	g = 0
	goto d
b:
	if l2 == 0 {
		goto a
	}
	if l3 != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn4619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, e, i, j, k, f, l, n, o, p, q, r, s, g, c int32
	var t, u, v, d int32
	_, _ = r, v
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l0 == 0 {
		goto a
	}
	e = 4
	i = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&e == 0 {
		goto a
	}
	if l1 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = 0
	l = Fn4620(m, l0+16, k, f, f, l2, b+12)
	a = m.M
	d = l
b:
	m.G0 = b + 16
	return d
a:
	r = 0
	s = m.G0
	g = 16
	c = s - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16938006
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2505
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = Fn4459(m, t, u, 16855515, c)
	a = m.M
	m.G0 = c + g
	d = 0
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if o&32 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = Fn4620(m, l0+16, p, l1, 0, l2, b+12)
	a = m.M
	d = q
	goto b
}
func Fn4678(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, d, s, t, f, g, c, h, i, b, j, u, k, l, n, o int32
	var e, p, v, q, w int32
	if l0 != 0 {
		r = 19658056
		if -1 < l0 {
			d = 0
			s = *(*int32)(unsafe.Add(a, _consts[75]))
			t = *(*int32)(unsafe.Add(a, _consts[76]))
			f = 3
			g = *(*int32)(unsafe.Add(a, _consts[77]))
			c = Fn4589(m, (s+t*l0+f)&-4, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != d))<<(uint(f)%32))
			a = m.M
			if c == d {
				i = d
			} else {
				*(*int32)(unsafe.Add(a, uint32(c+4))) = r
				h = *(*int32)(unsafe.Add(a, _consts[78]))
				if 1073741823 < h {
				} else {
					*(*int32)(unsafe.Add(a, _consts[78])) = h + 1
				}
				Fn2386(m, c)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(c+8))) = l0
				i = c
			}
			b = i
		} else {
			Fn4503(m, 16938269, 2056)
			a = m.M
			b = 0
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
			if l0 < 1 {
			} else {
				j = l0 << 2
				if j == 0 {
				} else {
					base.MemoryFill(m, b+16, int32(0), j)
				}
			}
			u = 0
			k = *(*int32)(unsafe.Add(a, _consts[10]))
			l = *(*int32)(unsafe.Add(a, uint32(k+3836)))
			n = l + 4
			o = *(*int32)(unsafe.Add(a, uint32(n)))
			e = b + -8
			*(*int32)(unsafe.Add(a, uint32(o))) = e
			p = b + -4
			v = *(*int32)(unsafe.Add(a, uint32(p)))
			*(*int32)(unsafe.Add(a, uint32(p))) = o | v&3
			*(*int32)(unsafe.Add(a, uint32(b+12))) = u
			q = k + 3824
			w = *(*int32)(unsafe.Add(a, uint32(q)))
			*(*int32)(unsafe.Add(a, uint32(q))) = w + 1
			*(*int32)(unsafe.Add(a, uint32(e))) = l
			*(*int32)(unsafe.Add(a, uint32(n))) = e
			return b
		}
		return 0
	}
	return 19731608
}
func Fn4689(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, e, h, i, v, w, j, k, b, l, x, n, o, y, d int32
	var z, p, q, r, s, t, A, u, B int32
	var c int64
	f = 0
	g = 19656828
	e = *(*int32)(unsafe.Add(a, _consts[79]))
	h = *(*int32)(unsafe.Add(a, _consts[80]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[81]))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = v + w
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4589(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[82]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = l + 1
d:
	Fn2386(m, b)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if x&4 == 0 {
		goto a
	}
	Fn2054(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 1786
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+69))) = c
	d = b + -8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	t = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | A&3
	u = p + 3824
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto b
}
func Fn4691(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, e, h, i, v, w, j, k, b, l, x, n, o, y, d int32
	var z, p, q, r, s, t, A, u, B int32
	var c int64
	f = 0
	g = 19657040
	e = *(*int32)(unsafe.Add(a, _consts[83]))
	h = *(*int32)(unsafe.Add(a, _consts[84]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[85]))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = v + w
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4589(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = l + 1
d:
	Fn2386(m, b)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if x&4 == 0 {
		goto a
	}
	Fn2054(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 1787
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+69))) = c
	d = b + -8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	t = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | A&3
	u = p + 3824
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto b
}
func Fn4693(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, e, h, i, v, w, j, k, b, l, x, n, o, y, d int32
	var z, p, q, r, s, t, A, u, B int32
	var c int64
	f = 0
	g = 19657252
	e = *(*int32)(unsafe.Add(a, _consts[87]))
	h = *(*int32)(unsafe.Add(a, _consts[88]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[89]))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = v + w
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4589(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[90]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = l + 1
d:
	Fn2386(m, b)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if x&4 == 0 {
		goto a
	}
	Fn2054(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 1788
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+69))) = c
	d = b + -8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	t = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | A&3
	u = p + 3824
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto b
}
func Fn4699(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, e, h, i, v, w, j, k, b, l, x, n, o, y, d int32
	var z, p, q, r, s, t, A, u, B int32
	var c int64
	f = 0
	g = 19657040
	e = *(*int32)(unsafe.Add(a, _consts[83]))
	h = *(*int32)(unsafe.Add(a, _consts[84]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[85]))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = v + w
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4589(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = l + 1
d:
	Fn2386(m, b)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if x&4 == 0 {
		goto a
	}
	Fn2054(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 1787
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+69))) = c
	d = b + -8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	t = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | A&3
	u = p + 3824
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto b
}
func Fn4714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, e, h, i, v, w, j, k, b, l, x, n, o, y, d int32
	var z, p, q, r, s, t, A, u, B int32
	var c int64
	f = 0
	g = 19656828
	e = *(*int32)(unsafe.Add(a, _consts[79]))
	h = *(*int32)(unsafe.Add(a, _consts[80]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[81]))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = v + w
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4589(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[82]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = l + 1
d:
	Fn2386(m, b)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if x&4 == 0 {
		goto a
	}
	Fn2054(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 1786
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+69))) = c
	d = b + -8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	t = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | A&3
	u = p + 3824
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto b
}
func Fn4715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, e, h, i, v, w, j, k, b, l, x, n, o, y, d int32
	var z, p, q, r, s, t, A, u, B int32
	var c int64
	f = 0
	g = 19657040
	e = *(*int32)(unsafe.Add(a, _consts[83]))
	h = *(*int32)(unsafe.Add(a, _consts[84]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[85]))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = v + w
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4589(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = l + 1
d:
	Fn2386(m, b)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if x&4 == 0 {
		goto a
	}
	Fn2054(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 1787
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+69))) = c
	d = b + -8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	t = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | A&3
	u = p + 3824
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto b
}
func Fn4716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, e, h, i, v, w, j, k, b, l, x, n, o, y, d int32
	var z, p, q, r, s, t, A, u, B int32
	var c int64
	f = 0
	g = 19657252
	e = *(*int32)(unsafe.Add(a, _consts[87]))
	h = *(*int32)(unsafe.Add(a, _consts[88]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[89]))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = v + w
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4589(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[90]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = l + 1
d:
	Fn2386(m, b)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if x&4 == 0 {
		goto a
	}
	Fn2054(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 1788
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+69))) = c
	d = b + -8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	t = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | A&3
	u = p + 3824
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto b
}
func Fn4744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, d, q, b, e, r, c, f, g, h, i, j, s, k, t, u int32
	var l, n, v, o int32
	_ = s
	p = m.G0
	d = p - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = *(*int32)(unsafe.Add(a, uint32(q+3848)))
	if b != 0 {
		goto d
	}
	e = 0
	r = *(*int32)(unsafe.Add(a, _consts[32]))
	c = Fn3310(m, 16820272)
	a = m.M
	if c == e {
		goto a
	}
	Fn4458(m, l0, r, c)
	a = m.M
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
	o = e
e:
	m.G0 = d + 16
	return o
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
f:
	i = d + 12
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if j == 19611248 {
		goto g
	}
	if j != 19614240 {
		goto h
	}
g:
	s = Fn1954(m, b, l1, i)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = v
	goto e
h:
	k = Fn506(m, b, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	if k != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4474(m, t)
	a = m.M
	if u == 0 {
		goto b
	}
	Fn4479(m)
	a = m.M
	goto b
}
func Fn4824(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, f, o, p, q, g, r, c, h, i, d, e, b, j, k int32
	var s int32
	if l0 == 19619644 {
		goto c
	}
	if l0 != 0 {
		goto d
	}
c:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	f = n + 3884
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	d = l
	e = f
	b = o
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if b == 0 {
		goto a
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
	return 0
e:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, s, 16904054)
	a = m.M
	return -1
d:
	if l0 != 0 {
		goto f
	}
	g = 0
g:
	if g == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	c = r + 3884
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		d = l0
		e = c
		b = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	d = l0
	e = c
	b = h
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(p+64)))
	g = base.B2i32(q != 0)
	goto g
}
func Fn4843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, p, c, e, q, r, s, f, t, u, d, v, g int32
	var w, h, i, x, y, z, j, A, B, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn1789(m, l1, b+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		c = n
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, p, 16788227)
	a = m.M
	c = -1
b:
	m.G0 = b + 16
	if c == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, _consts[91]))
	if e != q {
		goto d
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, s, 16841714)
	a = m.M
	return r
c:
	d = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if g == d {
		h = d
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = w
e:
	if h != 0 {
		k = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	x = *(*int32)(unsafe.Add(a, _consts[91]))
	if i != x {
		goto f
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, z, 16841714)
	a = m.M
	return y
d:
	f = e + 3864
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	u = Fn1784(m, t)
	a = m.M
	return u
a:
	return k
f:
	j = i + 3864
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	B = Fn1784(m, A)
	a = m.M
	k = B
	goto a
}
func Fn4850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, o, g, c, p, q, r, b, s, t, u, h, v, i, w, d int32
	var j, x, y, k, e, z, A, l, n int32
	_ = v
	if l2 == 2 {
		goto b
	}
	f = 2
	o = Fn4626(m, 16817303, l2, f, f)
	a = m.M
	if o == 0 {
		return 0
	}
b:
	g = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	p = *(*int32)(unsafe.Add(a, uint32(c+g)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if q&16 != 0 {
		goto c
	}
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	if c != 19619644 {
		goto d
	}
	h = 16896318
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(b))) = 16817303
	v = Fn4454(m, s, 16823403, b)
	a = m.M
	m.G0 = b + 16
	return 0
c:
	i = 0
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	d = *(*int32)(unsafe.Add(a, uint32(w+3888)))
	if d == i {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if j == 19634640 {
		goto a
	}
	x = Fn2866(m, j, 19634640)
	a = m.M
	if x != 0 {
		goto a
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	k = -1
g:
	if k < 0 {
		n = i
		goto h
	}
f:
	e = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = Fn4804(m, z, c, e)
	a = m.M
	if A < e {
		goto i
	}
	l = 19619644
j:
	n = l
h:
	return n
d:
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+12)))
	h = u
	goto e
a:
	y = Fn2689(m, d, c)
	a = m.M
	k = y
	goto g
i:
	l = e
	goto j
}
func Fn4875(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, e, f, D, E, k, b, l, n, o, F, p, q, r, s int32
	var t, h, u, G, v, H, c, I, w, g, x, J, K, y, z, A int32
	var B, L, C, N, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if -1 < d {
		goto f
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	c = 0
c:
	if c == 0 {
		return 0
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I < 1 {
		goto a
	}
	w = 0
	g = w
	x = w
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+g)))
	y = Fn3305(m, K, -1)
	a = m.M
	if y != 0 {
		goto h
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		i = z
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		i = z
		goto b
	}
	Fn2323(m, c)
	a = m.M
	return 0
f:
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if f == j {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))) = E + -1
	Fn2386(m, f)
	a = m.M
	b = f
j:
	if d != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
l:
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	u = b + -4
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | G&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	v = q + 3824
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	c = b
	goto c
d:
	c = p
	goto c
i:
	k = Fn4588(m, 19608672)
	a = m.M
	if k == 0 {
		p = j
		goto d
	}
	b = k
	goto j
k:
	l = Fn2580(m, d, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l
	if l != 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	F = Fn4493(m)
	a = m.M
	p = F
	goto d
b:
	return i
a:
	i = c
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(L+g))) = y
	C = x + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C < N {
		g = g + 4
		x = C
		goto g
	}
	goto a
	goto a
}
func Fn4882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, j, c, k, b, l, n, o, p, q, r, s, t, u, e, f int32
	var v int32
	var g, w, x, h, y, z, i int64
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	k = m.G0
	b = k - 80
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if l == d {
		goto d
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
e:
	q = *(*int32)(unsafe.Add(a, _consts[93]))
	if q == 0 {
		goto f
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
a:
	m.G0 = b + 80
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == 0 {
		goto g
	}
	y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
b:
	m.G0 = c + 16
	return
d:
	n = 0
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(o)
	Fn5269(m, b+64, 19665168)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == n {
		goto e
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	goto a
f:
	Fn5188(m, b+24, l1)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if r == 0 {
		Fn5217(m, c, b+24, 0)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	Fn5217(m, c, b+24, b+8)
	a = m.M
	goto a
g:
	if l3 == 0 {
		f = d
		goto c
	}
	e = Fn2583(m, l3)
	a = m.M
	if e != 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16878784
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn2578(m, v)
	a = m.M
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	goto b
}
func Fn4910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, g, h, d, i, p, j, k, q, r, s, t, u, v, w int32
	var x, y, z, A, b, B, l, e, C, D, E, f int32
	var F, G, n int64
	o = m.G0
	c = o - 16
	m.G0 = c
	g = -1
	h = c + 12
	d = 17256016
	i = 16783275
e:
	p = Fn9534(m, l1, i)
	a = m.M
	if p == 0 {
		goto f
	}
	j = d + 36
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		d = j
		i = k
		goto e
	}
	q = Fn9534(m, l1, 16837874)
	a = m.M
	if q != 0 {
		goto g
	}
	b = 17258656
a:
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + B
	e = b
b:
	if e == 0 {
		f = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+8)))
	switch C {
	case 0, 1, 3:
		goto h
	case 2:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16787890
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	f = g
c:
	m.G0 = c + 16
	return f
j:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = l
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16898316
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	e = l
	goto b
g:
	s = Fn9534(m, l1, 16905193)
	a = m.M
	if s != 0 {
		goto k
	}
	b = 17258692
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + r + 40
	e = d
	goto b
k:
	t = Fn9534(m, l1, 16853105)
	a = m.M
	if t == 0 {
		b = 17258728
		goto a
	}
	u = Fn9534(m, l1, 16905176)
	a = m.M
	if u == 0 {
		b = 17258764
		goto a
	}
	v = Fn9534(m, l1, 16910525)
	a = m.M
	if v == 0 {
		b = 17258800
		goto a
	}
	w = Fn9534(m, l1, 16792407)
	a = m.M
	if w == 0 {
		b = 17258836
		goto a
	}
	x = Fn9534(m, l1, 16910460)
	a = m.M
	if x == 0 {
		b = 17258872
		goto a
	}
	y = Fn9534(m, l1, 16927066)
	a = m.M
	if y == 0 {
		b = 17258908
		goto a
	}
	z = Fn9534(m, l1, 16783197)
	a = m.M
	if z == 0 {
		b = 17258944
		goto a
	}
	A = Fn9534(m, l1, 16789747)
	a = m.M
	if A != 0 {
		goto j
	}
	b = 17258980
	goto a
d:
	*(*int64)(unsafe.Add(a, uint32(l2))) = n
	f = 0
	goto c
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = int64(*(*int32)(unsafe.Add(a, uint32(E))))
	n = G
	goto d
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	n = F
	goto d
}
func Fn4912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, d, n, o, e, p, B, q, r, C, D, E, F, G, H, I int32
	var J, K, L, N, b, O, s, f, P, Q, t, u, j, R, g, v int32
	var w, x, h, S, k, l, y, c, z, i int32
	A = m.G0
	d = A - 16
	m.G0 = d
	n = -1
	o = d + 12
	e = 17256016
	p = 16783275
e:
	B = Fn9534(m, l1, p)
	a = m.M
	if B == 0 {
		goto f
	}
	q = e + 36
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		e = q
		p = r
		goto e
	}
	C = Fn9534(m, l1, 16837874)
	a = m.M
	if C != 0 {
		goto g
	}
	b = 17258656
a:
	O = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(o))) = l0 + O
	f = b
d:
	if f == 0 {
		i = n
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if P&-2 == 10 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16877421
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	i = n
b:
	m.G0 = d + 16
	return i
i:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = s
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16898316
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	f = s
	goto d
g:
	E = Fn9534(m, l1, 16905193)
	a = m.M
	if E != 0 {
		goto j
	}
	b = 17258692
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(o))) = l0 + D + 40
	f = e
	goto d
j:
	F = Fn9534(m, l1, 16853105)
	a = m.M
	if F == 0 {
		b = 17258728
		goto a
	}
	G = Fn9534(m, l1, 16905176)
	a = m.M
	if G == 0 {
		b = 17258764
		goto a
	}
	H = Fn9534(m, l1, 16910525)
	a = m.M
	if H == 0 {
		b = 17258800
		goto a
	}
	I = Fn9534(m, l1, 16792407)
	a = m.M
	if I == 0 {
		b = 17258836
		goto a
	}
	J = Fn9534(m, l1, 16910460)
	a = m.M
	if J == 0 {
		b = 17258872
		goto a
	}
	K = Fn9534(m, l1, 16927066)
	a = m.M
	if K == 0 {
		b = 17258908
		goto a
	}
	L = Fn9534(m, l1, 16783197)
	a = m.M
	if L == 0 {
		b = 17258944
		goto a
	}
	N = Fn9534(m, l1, 16789747)
	a = m.M
	if N != 0 {
		goto i
	}
	b = 17258980
	goto a
h:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(Q)))
	if t == 0 {
		u = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = u
		i = u
		goto b
	}
	j = 0
	R = m.G0
	g = R - 16
	m.G0 = g
	v = 1
	w = Fn3396(m, t, g+12, j, j, v, v)
	a = m.M
	if w != -2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16838304
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	c = j
c:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	if c != 0 {
		goto l
	}
	z = -1
m:
	i = z
	goto b
k:
	if !(-1 < w) {
		x = 0
		*(*int32)(unsafe.Add(a, uint32(l0+364))) = x
		*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16929571
		*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16980295
		*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
		c = x
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = Fn9540(m, h)
	a = m.M
	k = S + 1
	l = Fn9577(m, k)
	a = m.M
	if l == 0 {
		Fn2578(m, h)
		a = m.M
		y = 0
		*(*int32)(unsafe.Add(a, uint32(l0+364))) = y
		*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16929571
		*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16980295
		*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
		c = y
		goto c
	}
	if k == 0 {
		goto n
	}
	base.MemoryCopy(m, l, h, k)
n:
	Fn2578(m, h)
	a = m.M
	c = l
	goto c
l:
	z = 0
	goto m
}
func Fn4945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, b, k, c, e, l, n, f, g, h, i, d int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = Fn1784(m, l5-k&-2+-128)
	a = m.M
	if c != 0 {
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(l3+28)))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
		n = Fn4941(m, l0, l1, l2, l3, l4, 3, b)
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
		if n != 0 {
			d = e
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l3+28)))
			if h == l {
				i = l5
			} else {
				i = h
			}
			d = i
		}
	} else {
		d = 0
	}
	m.G0 = b + 16
	return d
}
func Fn4973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, g, c, q, r, d, s, t, h, f, i, j, k int32
	var l, e int32
	_ = r
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	g = p + 88
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
		d = Fn4962(m, l0, l1, l2, b+16, 3, 14)
		a = m.M
		if d != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < k {
				e = d
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = l
				if l != 0 {
					e = d
				} else {
					Fn2323(m, c)
					a = m.M
					e = d
				}
			}
		} else {
			s = 0
			t = *(*int32)(unsafe.Add(a, _consts[2]))
			h = t + 88
			f = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = c
			if f == s {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < i {
				} else {
					j = i + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = j
					if j != 0 {
					} else {
						Fn2323(m, f)
						a = m.M
					}
				}
			}
			e = d
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 14
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		r = Fn4454(m, q, 16794318, b)
		a = m.M
		e = -1
	}
	m.G0 = b + 32
	return e
}
func Fn4974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, g, c, q, r, d, s, t, h, f, i, j, k int32
	var l, e int32
	_ = r
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	g = p + 88
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
		d = Fn4962(m, l0, l1, l2, b+16, 3, 11)
		a = m.M
		if d != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < k {
				e = d
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = l
				if l != 0 {
					e = d
				} else {
					Fn2323(m, c)
					a = m.M
					e = d
				}
			}
		} else {
			s = 0
			t = *(*int32)(unsafe.Add(a, _consts[2]))
			h = t + 88
			f = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = c
			if f == s {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < i {
				} else {
					j = i + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = j
					if j != 0 {
					} else {
						Fn2323(m, f)
						a = m.M
					}
				}
			}
			e = d
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 11
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		r = Fn4454(m, q, 16794318, b)
		a = m.M
		e = -1
	}
	m.G0 = b + 32
	return e
}
func Fn4975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, g, c, q, r, d, s, t, h, f, i, j, k int32
	var l, e int32
	_ = r
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	g = p + 88
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
		d = Fn4962(m, l0, l1, l2, b+16, 3, 17)
		a = m.M
		if d != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < k {
				e = d
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = l
				if l != 0 {
					e = d
				} else {
					Fn2323(m, c)
					a = m.M
					e = d
				}
			}
		} else {
			s = 0
			t = *(*int32)(unsafe.Add(a, _consts[2]))
			h = t + 88
			f = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = c
			if f == s {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < i {
				} else {
					j = i + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = j
					if j != 0 {
					} else {
						Fn2323(m, f)
						a = m.M
					}
				}
			}
			e = d
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 17
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		r = Fn4454(m, q, 16794318, b)
		a = m.M
		e = -1
	}
	m.G0 = b + 32
	return e
}
func Fn4976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, g, c, q, r, d, s, t, h, f, i, j, k int32
	var l, e int32
	_ = r
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	g = p + 88
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
		d = Fn4962(m, l0, l1, l2, b+16, 3, 15)
		a = m.M
		if d != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < k {
				e = d
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = l
				if l != 0 {
					e = d
				} else {
					Fn2323(m, c)
					a = m.M
					e = d
				}
			}
		} else {
			s = 0
			t = *(*int32)(unsafe.Add(a, _consts[2]))
			h = t + 88
			f = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = c
			if f == s {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < i {
				} else {
					j = i + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = j
					if j != 0 {
					} else {
						Fn2323(m, f)
						a = m.M
					}
				}
			}
			e = d
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 15
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		r = Fn4454(m, q, 16794318, b)
		a = m.M
		e = -1
	}
	m.G0 = b + 32
	return e
}
func Fn4977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, g, c, q, r, d, s, t, h, f, i, j, k int32
	var l, e int32
	_ = r
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	g = p + 88
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
		d = Fn4962(m, l0, l1, l2, b+16, 3, 12)
		a = m.M
		if d != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < k {
				e = d
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = l
				if l != 0 {
					e = d
				} else {
					Fn2323(m, c)
					a = m.M
					e = d
				}
			}
		} else {
			s = 0
			t = *(*int32)(unsafe.Add(a, _consts[2]))
			h = t + 88
			f = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = c
			if f == s {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < i {
				} else {
					j = i + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = j
					if j != 0 {
					} else {
						Fn2323(m, f)
						a = m.M
					}
				}
			}
			e = d
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 12
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		r = Fn4454(m, q, 16794318, b)
		a = m.M
		e = -1
	}
	m.G0 = b + 32
	return e
}
func Fn4978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, g, c, q, r, d, s, t, h, f, i, j, k int32
	var l, e int32
	_ = r
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	g = p + 88
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
		d = Fn4962(m, l0, l1, l2, b+16, 3, 13)
		a = m.M
		if d != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < k {
				e = d
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = l
				if l != 0 {
					e = d
				} else {
					Fn2323(m, c)
					a = m.M
					e = d
				}
			}
		} else {
			s = 0
			t = *(*int32)(unsafe.Add(a, _consts[2]))
			h = t + 88
			f = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = c
			if f == s {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < i {
				} else {
					j = i + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = j
					if j != 0 {
					} else {
						Fn2323(m, f)
						a = m.M
					}
				}
			}
			e = d
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 13
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		r = Fn4454(m, q, 16794318, b)
		a = m.M
		e = -1
	}
	m.G0 = b + 32
	return e
}
func Fn5003(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, k, e, b, f, l, g, n, o, h, i, p, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d < 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = d
	b = k
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(f+-263) < 3 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[94])))
	if l&8 == 0 {
		goto e
	}
d:
	g = b + 4
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(c+n<<2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
e:
	h = b + 24
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i < 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
f:
	j = e + -1
	if j != 0 {
		e = j
		b = b + 44
		goto c
	}
b:
	Fn2582(m, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 0
a:
	return 0
}
func Fn5009(m *base.Module, l0 int32) {
	a := m.M
	var c, i, j, k, y, g, l, z, n, b, d, o, p, q, A, h int32
	var r, B, s, t, e, u, v, f, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+32)))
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
	k = l0 + 24
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn2582(m, y)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	l = l0 + 8
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn2582(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	n = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if b == g {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b+32)))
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
		q = b + 24
		A = *(*int32)(unsafe.Add(a, uint32(q)))
		Fn2582(m, A)
		a = m.M
		h = 0
		*(*int32)(unsafe.Add(a, uint32(q))) = h
		r = b + 8
		B = *(*int32)(unsafe.Add(a, uint32(r)))
		Fn2582(m, B)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(r))) = h
		s = b + 36
		t = *(*int32)(unsafe.Add(a, uint32(s)))
		if t == h {
		} else {
			Fn5009(m, t)
			a = m.M
			e = *(*int32)(unsafe.Add(a, uint32(s)))
			if e == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b+36))) = 0
				u = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < u {
				} else {
					v = u + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = v
					if v != 0 {
					} else {
						Fn2323(m, e)
						a = m.M
					}
				}
			}
		}
		f = *(*int32)(unsafe.Add(a, uint32(n)))
		if f == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0+36))) = 0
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
	}
	return
}
func Fn5060(m *base.Module, l0 int32) {
	a := m.M
	var q, b, d, r, s, t, c, e, u, h, f, i, v, j, w, k int32
	var x, l, y, n, g, o, z, A, B, p int32
	_, _, _, _, _ = u, w, z, A, B
	q = m.G0
	b = q - 80
	m.G0 = b
	d = b + 4
	r = Fn9341(m, d, 0)
	a = m.M
	if r != 0 {
		goto b
	}
	s = Fn9348(m, b+28, 0)
	a = m.M
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+76))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = t
a:
	if c&1 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = base.B2i32(e == c)
	if e == c {
		goto e
	}
	h = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if e == c {
		goto g
	}
	p = e
h:
	c = p
	goto a
c:
	Fn5245(m, 16792551, 16929399)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn5245(m, 16792551, 16929360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = Fn9340(m, d)
	a = m.M
	B = Fn9347(m, b+28)
	a = m.M
	m.G0 = b + 80
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == c {
		goto i
	}
	i = f
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = c & -2
	if f != c {
		p = f
		goto h
	}
k:
	v = m.G0
	j = v - 32
	m.G0 = j
	w = Fn9358(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if k != 0 {
		n = -3
		g = k
		goto l
	}
	x = Fn9357(m, b+28, d)
	a = m.M
	if x != 0 {
		goto m
	}
	l = -3
n:
	y = *(*int32)(unsafe.Add(a, uint32(b+76)))
	n = l
	g = y
l:
	if g < 1 {
		o = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+76))) = g + -1
	o = 0
o:
	z = Fn9362(m, d)
	a = m.M
	m.G0 = j + 32
	if o != 0 {
		goto k
	}
	goto a
e:
	h = c | 1
	goto f
i:
	i = b | 1
	goto j
m:
	l = -2
	goto n
}
func Fn5074(m *base.Module, l0 int32) {
	b := m.M
	var i, c, j, a, d, k, f, g, e, h, l, n int32
	_, _ = k, l
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = j
a:
	if a&-3 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = base.B2i32(d == a)
	if d == a {
		goto c
	}
	f = d
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if d == a {
		goto e
	}
	a = d
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = a
	if a&2 != 0 {
		goto f
	}
	g = a | 2
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == a {
		goto g
	}
	h = e
h:
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	if e != a {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
f:
	l = Fn5156(m, l0, c+12, 4, -1, 0, 1)
	b = m.M
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = n
	goto a
c:
	f = a | 1
	goto d
e:
	m.G0 = c + 16
	return
i:
	a = e
	goto a
g:
	h = g
	goto h
}
func Fn5098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, E, b, p, g, h, F, G, q, c, r, s, t, u, j, v int32
	var H, w, I, k, x, J, f, K, L, N, O, l, y, z, P, Q int32
	var R, i, S, A, T, U, V, d, n, B, C, D, o int32
	_ = O
	e = 0
	E = m.G0
	b = E - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + l1
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	if h == p {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))) = G + -1
	Fn2386(m, h)
	a = m.M
	c = h
g:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	j = c + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	v = c + -4
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | H&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	w = r + 3824
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	k = c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k == 0 {
		o = e
		goto c
	}
	x = b + 12
	J = m.G0
	f = J - 16
	m.G0 = f
	K = Fn4469(m)
	a = m.M
	if K == 0 {
		goto i
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[55]))
	O = Fn9501(m, 17033078, 41, 1, N)
	a = m.M
	d = L
a:
	m.G0 = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	if C != 0 {
		goto d
	}
	Fn2323(m, n)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if D == 0 {
		o = d
		goto c
	}
	Fn2582(m, D)
	a = m.M
	o = d
c:
	m.G0 = b + 48
	return o
j:
	k = p
	goto h
f:
	q = Fn4588(m, 19608672)
	a = m.M
	if q == 0 {
		goto j
	}
	c = q
	goto g
i:
	l = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if l == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y - l
	z = 0
	P = Fn5583(m, 16821989, 17031088, f)
	a = m.M
	if !(z <= P) {
		d = z
		goto a
	}
b:
	A = Fn5100(m, x)
	a = m.M
	if A != 0 {
		d = A
		goto a
	}
	T = Fn4469(m)
	a = m.M
	if T != 0 {
		d = 0
		goto a
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, V, 16796485)
	a = m.M
	d = U
	goto a
e:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if R == 0 {
		goto b
	}
k:
	i = 0
	S = Fn5583(m, 16931719, i, i)
	a = m.M
	if S < i {
		d = i
		goto a
	}
	goto b
	goto b
}
func Fn5099(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, F, b, p, g, h, G, H, q, c, r, s, t, u, j, v int32
	var I, w, J, k, x, K, e, L, N, O, P, l, y, z, Q, R int32
	var S, i, T, A, U, V, W, d, n, B, C, D, o int32
	var E int64
	_ = P
	f = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	if h == p {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))) = H + -1
	Fn2386(m, h)
	a = m.M
	c = h
g:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	j = c + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	v = c + -4
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | I&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	w = r + 3824
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	k = c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k == 0 {
		o = f
		goto c
	}
	x = b + 12
	K = m.G0
	e = K - 16
	m.G0 = e
	L = Fn4469(m)
	a = m.M
	if L == 0 {
		goto i
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[55]))
	P = Fn9501(m, 17033078, 41, 1, O)
	a = m.M
	d = N
a:
	m.G0 = e + 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	if C != 0 {
		goto d
	}
	Fn2323(m, n)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if D == 0 {
		o = d
		goto c
	}
	Fn2582(m, D)
	a = m.M
	o = d
c:
	m.G0 = b + 48
	return o
j:
	k = p
	goto h
f:
	q = Fn4588(m, 19608672)
	a = m.M
	if q == 0 {
		goto j
	}
	c = q
	goto g
i:
	l = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if l == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y - l
	z = 0
	Q = Fn5583(m, 16821989, 17031088, e)
	a = m.M
	if !(z <= Q) {
		d = z
		goto a
	}
b:
	A = Fn5100(m, x)
	a = m.M
	if A != 0 {
		d = A
		goto a
	}
	U = Fn4469(m)
	a = m.M
	if U != 0 {
		d = 0
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, W, 16796485)
	a = m.M
	d = V
	goto a
e:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if R != 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if S == 0 {
		goto b
	}
k:
	i = 0
	T = Fn5583(m, 16931719, i, i)
	a = m.M
	if T < i {
		d = i
		goto a
	}
	goto b
	goto b
}
func Fn5123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, e, i, j, w, x, k, y, f, b, l, z, h, n, o, A int32
	var B, C, D, p, E, F, G, c, q, r, d, s, H, t, I, u int32
	var J, K, L, N, g int32
	_, _ = G, N
	v = m.G0
	e = v - 16
	m.G0 = e
	if l0 == 19619644 {
		g = 1
		goto b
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
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	y = m.G0
	f = y - 16
	m.G0 = f
	b = Fn509(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	d = -1
c:
	m.G0 = f + 16
	if d != -1 {
		goto g
	}
	s = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if t == s {
		u = s
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = I
h:
	if u != 0 {
		g = x
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	g = 1
b:
	m.G0 = e + 16
	return g
d:
	J = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = Fn4454(m, L, 17024217, e)
	a = m.M
	g = K
	goto b
f:
	l = Fn1792(m, b)
	a = m.M
	if l != -1 {
		c = l
		goto e
	}
	z = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if n == z {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = Fn4470(m, o, B)
	a = m.M
	if C == A {
		goto a
	}
	Fn4460(m, h)
	a = m.M
	if k != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if D&3 == 2 {
		goto j
	}
	p = 2147483647
k:
	c = p
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		d = c
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		d = c
		goto c
	}
	Fn2323(m, b)
	a = m.M
	d = c
	goto c
a:
	c = -1
	goto e
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	G = Fn4459(m, h, k, 16846570, f)
	a = m.M
	goto a
j:
	p = -2147483648
	goto k
}
func Fn5177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, h, i, e, j, k, l, f, c, g int32
	b = Fn2584(m, l0)
	a = m.M
	if b == 0 {
		g = -1
		goto a
	}
	d = Fn2584(m, l1)
	a = m.M
	if d != 0 {
		goto d
	}
	Fn2578(m, b)
	a = m.M
	return -1
a:
	return g
d:
	h = *(*int32)(unsafe.Add(a, _consts[95]))
	if h != 0 {
		goto b
	}
	i = 0
	e = *(*int32)(unsafe.Add(a, _consts[96]))
	if e == i {
		goto b
	}
	Fn2578(m, e)
	a = m.M
	j = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = j
b:
	k = *(*int32)(unsafe.Add(a, _consts[97]))
	if k != 0 {
		goto c
	}
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[98]))
	if f == l {
		goto c
	}
	Fn2578(m, f)
	a = m.M
c:
	c = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = b
	*(*int32)(unsafe.Add(a, _consts[98])) = d
	*(*int32)(unsafe.Add(a, _consts[95])) = c
	*(*int32)(unsafe.Add(a, _consts[97])) = c
	g = c
	goto a
}
func Fn5187(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, o, p, q, l, r int32
	var s, t, u, n int64
	b = 16
	c = l1 + b
	*(*int64)(unsafe.Add(a, uint32(c))) = -4294967295
	d = 24
	e = l1 + d
	*(*int64)(unsafe.Add(a, uint32(e))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	f = 32
	g = l1 + f
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967295
	h = 4
	i = l1 + h
	*(*int64)(unsafe.Add(a, uint32(i))) = 1
	j = 12
	k = l1 + j
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	s = *(*int64)(unsafe.Add(a, uint32(l2+b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2+d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l2+j)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	u = *(*int64)(unsafe.Add(a, uint32(l2+h)))
	*(*int64)(unsafe.Add(a, uint32(i))) = u
	q = *(*int32)(unsafe.Add(a, uint32(l2+f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	l = 36
	r = *(*int32)(unsafe.Add(a, uint32(l2+l)))
	*(*int32)(unsafe.Add(a, uint32(l1+l))) = r
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	return
}
func Fn5290(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, c, e, f, g, h, b, i, j, k, l, w, n, x, y, o int32
	var p, q, r, z, s, A, t, B, u, d int32
	_ = w
	v = m.G0
	c = v - 16
	m.G0 = c
	e = 19619644
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = f + 3904
	Fn5068(m, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(f+3848)))
	if h != 0 {
		goto d
	}
	b = e
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
f:
	Fn5070(m, g)
	a = m.M
	if b == 19619644 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = 19701904
	k = c + 12
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l == 19611248 {
		goto g
	}
	if l != 19614240 {
		goto h
	}
g:
	w = Fn1954(m, b, j, k)
	a = m.M
a:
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
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		d = q
		goto b
	}
	r = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if s == r {
		t = r
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = A
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != 0 {
		goto j
	}
	u = 19619644
k:
	d = u
b:
	m.G0 = c + 16
	return d
d:
	b = h
	goto e
h:
	n = Fn506(m, b, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	if n != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = Fn4474(m, x)
	a = m.M
	if y == 0 {
		goto a
	}
	Fn4479(m)
	a = m.M
	goto a
j:
	u = B
	goto k
}
func Fn5291(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, E, l, F, n, o, G, g, p, d, q, r, e, s, t, u int32
	var v, H, h, w, x, I, J, y, K, b, i, z, L, c, N, A int32
	var B, C, j, D, f int32
	if l0 == 0 {
		goto e
	}
	if l0 != 19619644 {
		goto f
	}
e:
	k = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(E+88)))
	if l == k {
		n = k
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = F
g:
	if n != 0 {
		f = -1
		goto a
	}
	o = 19701904
	G = m.G0
	g = G - 16
	m.G0 = g
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = Fn3330(m, 16920511, g)
	a = m.M
	if d == 0 {
		goto b
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[99]))
	e = Fn4499(m, p, r, d, o, q, q)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	if e == 0 {
		goto b
	}
	Fn4458(m, p, r, e)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	m.G0 = g + 16
	return -1
a:
	return f
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H == 19619052 {
		return 0
	}
	h = -1
	w = 16899910
	x = Fn9540(m, w)
	a = m.M
	if h < x {
		goto h
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, J, 16876201)
	a = m.M
	b = I
i:
	if b == 0 {
		f = h
		goto a
	}
	i = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, _consts[100]))
	c = Fn4499(m, z, L, b, 19701904, i, i)
	a = m.M
	if c == i {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Fn4458(m, z, N, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		f = h
		goto a
	}
	j = -1
	D = C + j
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		f = j
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = j
	goto a
h:
	y = 0
	K = Fn3308(m, w, x, 1, y, y)
	a = m.M
	b = K
	goto i
}
func Fn5312(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, f, g, l, n, h, o, i, p, q, r, c, d, s int32
	var t, u, v, w, x, y, e int32
	_, _, _, _, _, _, _ = q, s, u, v, w, x, y
	j = m.G0
	b = j - 16
	m.G0 = b
	if l0 == 0 {
		l = *(*int32)(unsafe.Add(a, _consts[55]))
		n = Fn9480(m, l)
		a = m.M
		Fn5228(m, n, 1, 16890179, 17018182, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		if l0 == k {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			h = 16890179
			o = m.G0
			i = o - 16
			m.G0 = i
			p = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
			if p != 0 {
				Fn9233(m)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				q = 0
				r = 1
				*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(r)
				c = *(*int32)(unsafe.Add(a, _consts[55]))
				d = Fn9480(m, c)
				a = m.M
				s = Fn5844(m, d, 17032012, 20)
				a = m.M
				t = Fn9540(m, h)
				a = m.M
				u = Fn5844(m, d, h, t)
				a = m.M
				v = Fn5844(m, d, 17032206, 2)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
				w = Fn9572(m, c, 16788511, b)
				a = m.M
				x = Fn9492(m, 10, c)
				a = m.M
				y = Fn9475(m, c)
				a = m.M
				e = 0
				Fn5228(m, d, e, e, e, -1)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			f = 0
			Fn5280(m, l0, f, f)
			a = m.M
			g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			if l0 != g+114856 {
				Fn2578(m, l0)
				a = m.M
			} else {
				base.MemoryCopy(m, l0, int32(17459824), int32(840))
				*(*int32)(unsafe.Add(a, uint32(g+3700))) = l0
			}
			m.G0 = b + 16
			return
		}
	}
}
func Fn5321(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, v, w, k, x, l, n, c, y, d, o, p, e int32
	var q, r, z, s, f, t, u, g int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if i == h {
		g = h
		goto b
	}
	b = i
e:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < j {
		goto f
	}
	if j == 1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+28)))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	k = w & -2
	x = *(*int32)(unsafe.Add(a, uint32(k+120)))
	if uint32(k+x<<1+128) <= uint32(v) {
		goto d
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l != 0 {
		b = l
		goto e
	}
	g = h
b:
	return g
d:
	n = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if n != 0 {
		e = n
		goto g
	}
	c = Fn4477(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn1510(m, y&-2)
	a = m.M
	if d != 0 {
		goto h
	}
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	e = d
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	return e
j:
	r = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	s = z + 88
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if f == r {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	g = 0
	goto b
a:
	goto i
h:
	Fn4456(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	*(*int32)(unsafe.Add(a, uint32(d+12))) = b
	goto a
}
func Fn5331(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 0 {
		return b
	}
	c = *(*int32)(unsafe.Add(a, _consts[55]))
	d = Fn9480(m, c)
	a = m.M
	Fn5228(m, d, 1, 16794901, 17018182, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5372(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, r, aM, E, O, aN, P, j, Q, aO, s, aP, R, p, F, S int32
	var aQ, t, aR, T, U, f, aS, G, q, aT, V, aU, aV, u, aW, W int32
	var aX, aY, k, aZ, v, a0, a1, a2, a3, g, a4, X, a5, w, a6, a7 int32
	var o, H, Y, Z, a8, b, a9, d, aa, I, ab, ac, ad, ae, h, x int32
	var ba, af, J, ag, ah, ai, bb, bc, y, bd, aj, ak, l, z, al, am int32
	var an, ao, ap, be, aq, bf, bg, bh, bi, bj, ar, bk, K, as, at, bl int32
	var c, bm, e, au, L, av, aw, ax, ay, i, A, bn, az, N, aA, aB int32
	var aC, bo, bp, B, bq, aD, aE, n, C, aF, aG, aH, aI, aJ, br, aK int32
	var bs, bt, bu, aL int32
	var bv, bw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aM, aN, aO, aP, aQ, aR, bd, be, bg, bh, bq, br, bt, bu
	D = 0
	bv = *(*int64)(unsafe.Add(a, uint32(l0)))
	r = Fn2575(m, 4)
	a = m.M
	if r == D {
		U = D
		goto b
	}
	aM = 920
	E = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if E != 0 {
		goto g
	}
	O = 1
h:
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(O)
	if E == 0 {
		goto i
	}
	aN = Fn5057(m, 19666088, -1, 0)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, _consts[103]))
	if P == 0 {
		goto j
	}
	j = P
k:
	bw = *(*int64)(unsafe.Add(a, uint32(j+3648)))
	if bv == bw {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j+3644)))
	if Q != 0 {
		j = Q
		goto k
	}
j:
	aO = 920
	s = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	aP = base.B2i32(s == 1)
	if s == 1 {
		goto l
	}
	R = s
m:
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(R)
	if s == 1 {
		goto d
	}
	Fn5083(m, 19666088)
	a = m.M
d:
	Fn2578(m, r)
	a = m.M
	f = 0
n:
	if f == 0 {
		aL = D
		goto e
	}
	aS = 0
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if q == aS {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if aT != G {
		goto f
	}
	V = q + 724
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aU + 1
	o = q
a:
	if o != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = H + 114852
	Z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[104]))) = Z + -1
	if Z != 1 {
		goto p
	}
	a8 = m.G0
	b = a8 - 16
	m.G0 = b
	a9 = base.I32_rem_u_s(Y, int32(257))
	d = a9 << 4
	aa = d + 19661040
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	if I != 0 {
		goto q
	}
	ab = 1
r:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))) = ab
	ac = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	if I == 0 {
		goto s
	}
	Fn5060(m, aa)
	a = m.M
s:
	ad = d + 19661044
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	if ae == ad {
		goto t
	}
	h = ae
u:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = *(*int32)(unsafe.Add(a, uint32(h+-80)))
	if ba != Y {
		goto v
	}
	af = 4
	J = h + af
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(x+af))) = ag
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = x
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	ai = 8
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(h+ai))) = uint8(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b + ai
	*(*int32)(unsafe.Add(a, uint32(ah))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
v:
	if x != ad {
		h = x
		goto u
	}
t:
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	bd = base.B2i32(y == 1)
	if y == 1 {
		goto w
	}
	aj = y
x:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))) = aj
	if y == 1 {
		goto y
	}
	Fn5061(m, aa)
	a = m.M
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ak == b+8 {
		goto z
	}
	l = ak
A:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	al = 4
	am = l + al
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(z+al))) = an
	*(*int32)(unsafe.Add(a, uint32(an))) = z
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = ao
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	ap = l + -76
	be = Fn9358(m, ap)
	a = m.M
	aq = l + -4
	bf = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bf + 1
	bg = Fn9349(m, l+-52)
	a = m.M
	bh = Fn9362(m, ap)
	a = m.M
	if z != b+8 {
		l = z
		goto A
	}
z:
	m.G0 = b + 16
p:
	Fn2578(m, f)
	a = m.M
	return 0
e:
	return aL
b:
	f = U
	goto n
g:
	O = E
	goto h
c:
	p = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	if p == -1 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	if F == p {
		goto C
	}
	S = F
D:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104]))) = S
	if F != p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = j
B:
	aQ = 920
	t = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	aR = base.B2i32(t == 1)
	if t == 1 {
		goto E
	}
	T = t
F:
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(T)
	if t == 1 {
		goto G
	}
	Fn5083(m, 19666088)
	a = m.M
G:
	if p == -1 {
		goto d
	}
	U = r
	goto b
l:
	R = 0
	goto m
C:
	S = p + 1
	goto D
E:
	T = 0
	goto F
o:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = bj + 732
	bk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bk == bi {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	as = K + 114852
	at = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[104]))) = at + -1
	if at != 1 {
		goto I
	}
	bl = m.G0
	c = bl - 16
	m.G0 = c
	bm = base.I32_rem_u_s(as, int32(257))
	e = bm << 4
	au = e + 19661040
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	if L != 0 {
		goto J
	}
	av = 1
K:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))) = av
	aw = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	if L == 0 {
		goto L
	}
	Fn5060(m, au)
	a = m.M
L:
	ax = e + 19661044
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	if ay == ax {
		goto M
	}
	i = ay
N:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	bn = *(*int32)(unsafe.Add(a, uint32(i+-80)))
	if bn != as {
		goto O
	}
	az = 4
	N = i + az
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(A+az))) = aA
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = A
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(N))) = aB
	aC = 8
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(i+aC))) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c + aC
	*(*int32)(unsafe.Add(a, uint32(aB))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
O:
	if A != ax {
		i = A
		goto N
	}
M:
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	bq = base.B2i32(B == 1)
	if B == 1 {
		goto P
	}
	aD = B
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))) = aD
	if B == 1 {
		goto R
	}
	Fn5061(m, au)
	a = m.M
R:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE == c+8 {
		goto S
	}
	n = aE
T:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = 4
	aG = n + aF
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(C+aF))) = aH
	*(*int32)(unsafe.Add(a, uint32(aH))) = C
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	aJ = n + -76
	br = Fn9358(m, aJ)
	a = m.M
	aK = n + -4
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bs + 1
	bt = Fn9349(m, n+-52)
	a = m.M
	bu = Fn9362(m, aJ)
	a = m.M
	if C != c+8 {
		n = C
		goto T
	}
S:
	m.G0 = c + 16
I:
	Fn2578(m, f)
	a = m.M
U:
	aL = o
	goto e
f:
	aV = 0
	u = *(*int32)(unsafe.Add(a, _consts[108]))
	if u == aV {
		goto V
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if aW == G {
		W = u + 724
		aX = *(*int32)(unsafe.Add(a, uint32(W)))
		*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
		Fn5299(m, u)
		a = m.M
		aY = *(*int32)(unsafe.Add(a, _consts[109]))
		o = aY
		goto a
	}
V:
	k = Fn5298(m, G, 4)
	a = m.M
	if k == 0 {
		o = 0
		goto a
	}
	aZ = Fn5698(m)
	a = m.M
	v = k + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = a0 | 2
	*(*int32)(unsafe.Add(a, uint32(k+108))) = aZ
	a1 = *(*int32)(unsafe.Add(a, _consts[108]))
	if a1 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = k
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = a2 | 8
W:
	*(*int64)(unsafe.Add(a, uint32(k+724))) = 4294967297
	if q == 0 {
		goto X
	}
	a3 = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == a3 {
		goto Y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g+120)))
	if a4 == 0 {
		goto Z
	}
	Fn4341(m, g)
	a = m.M
Z:
	X = g + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a5 & -17
	w = 0
	*(*int32)(unsafe.Add(a, uint32(g+32))) = w
	*(*int32)(unsafe.Add(a, _consts[10])) = w
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	a6 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	Fn4654(m, a6, g, w)
	a = m.M
Y:
	Fn5299(m, k)
	a = m.M
	o = g
	goto a
X:
	Fn5299(m, k)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, _consts[109]))
	o = a7
	goto a
q:
	ab = I
	goto r
w:
	aj = 0
	goto x
H:
	*(*int32)(unsafe.Add(a, uint32(ar))) = f
	goto U
J:
	av = L
	goto K
P:
	aD = 0
	goto Q
}
func Fn5380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, w, l, d, e, n, o, p, f, q, x, r, g, h, y, z int32
	var b, i, A, B, C, s, t, u, j, v, D, E, F, G, k int32
	if l2 == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if c == 19614240 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if w&536870912 != 0 {
		goto a
	}
	l = 19614240
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto h
	}
	e = c
i:
	if e != l {
		goto j
	}
	h = 1
d:
	if h != 0 {
		goto a
	}
g:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, z, 16795158)
	a = m.M
	return y
a:
	b = Fn3310(m, 16941341)
	a = m.M
	if b != 0 {
		goto k
	}
	j = -1
l:
	if j < 0 {
		k = 0
		goto e
	}
	if j != 0 {
		goto m
	}
	v = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = *(*int32)(unsafe.Add(a, uint32(D+3844)))
	F = Fn2031(m, l2, 16941341, E)
	a = m.M
	if F < v {
		k = v
		goto e
	}
m:
	G = Fn4013(m, l1, l2, l3)
	a = m.M
	k = G
e:
	return k
b:
	h = g
	goto d
h:
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if p < 1 {
		g = o
		goto b
	}
	f = d + 16
	q = p
n:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x == l {
		goto o
	}
	r = q + -1
	if r == 0 {
		g = o
		goto b
	}
	f = f + 4
	q = r
	goto n
p:
	g = 0
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if n != 0 {
		e = n
		goto i
	}
	goto p
o:
	h = 1
	goto d
k:
	i = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if i == 19614240 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if A&536870912 != 0 {
		goto c
	}
	B = Fn2866(m, i, 19614240)
	a = m.M
	if B != 0 {
		goto c
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	s = -1
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	j = s
	goto l
c:
	C = Fn1989(m, l2, b)
	a = m.M
	s = C
	goto q
}
func Fn5383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, y, k, z, A, h, l, n, o, B, i, f, C, D, E, F int32
	var p, G, H, I, J, K, L, b, N, q, d, O, r, P, Q, j int32
	var s, t, g, u, v, e, R, w, x int32
	_, _ = z, P
	if l1 != 0 {
		goto i
	}
	c = Fn3310(m, 16976304)
	a = m.M
	if c != 0 {
		goto j
	}
	o = 0
k:
	e = o
a:
	if e != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5378(m, R, 1)
	a = m.M
	return -1
i:
	B = 0
	i = Fn9540(m, l1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	if C == B {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	F = Fn3308(m, l1, i, D, E, 0)
	a = m.M
	b = F
c:
	if b != 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5378(m, N, 1)
	a = m.M
	return -1
j:
	y = Fn5254(m, l0, c)
	a = m.M
	if y == 0 {
		goto o
	}
	k = Fn5375(m, l0, c, l3)
	a = m.M
	if l2 == 0 {
		h = k
		goto d
	}
	z = Fn9472(m, l0)
	a = m.M
	h = k
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto e
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	o = h
	goto k
o:
	A = Fn5376(m, l0, c, l2, l3)
	a = m.M
	h = A
	goto d
n:
	if b != 0 {
		d = b
		goto f
	}
	q = Fn3310(m, 16976304)
	a = m.M
	if q != 0 {
		d = q
		goto f
	}
	g = 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		e = g
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		e = g
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = g
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	if p != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
		H = Fn3339(m, l1, i, p, G)
		a = m.M
		b = H
		goto c
	}
	I = Fn5310(m, f)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(I+76)))
	K = Fn3358(m, J)
	a = m.M
	L = Fn3371(m, l1, i, K, 0)
	a = m.M
	b = L
	goto c
f:
	O = Fn5254(m, l0, d)
	a = m.M
	if O == 0 {
		goto q
	}
	r = Fn5375(m, l0, d, l3)
	a = m.M
	if l2 == 0 {
		j = r
		goto g
	}
	P = Fn9472(m, l0)
	a = m.M
	j = r
g:
	if b != 0 {
		goto b
	}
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
b:
	g = j
	goto p
q:
	Q = Fn5376(m, l0, d, l2, l3)
	a = m.M
	j = Q
	goto g
l:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto h
	}
	Fn2323(m, e)
	a = m.M
h:
	return 0
}
func Fn5404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var J, K, h, c, b, o, p, q, r, s, t, k, u, L, d, v int32
	var N, g, O, P, e, w, Q, i, R, S, T, U, V, x, y, W int32
	var z, A, X, f, Y, B, Z, aa, C, ab, D, j, E, l, F, n int32
	var G, H, I int32
	if uint32(l2+-256) < 3 {
		goto e
	}
	if l2 != 345 {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, K, 16788629)
		a = m.M
		return J
	}
e:
	h = 0
	c = Fn2579(m, 12)
	a = m.M
	if c == h {
		goto f
	}
	b = Fn2579(m, 8208)
	a = m.M
	if b != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
b:
	Fn2582(m, c)
	a = m.M
f:
	L = Fn4493(m)
	a = m.M
	d = L
h:
	if d == 0 {
		I = h
		goto i
	}
	v = 0
	N = m.G0
	g = N - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	O = Fn5583(m, 16901738, 16963141, g)
	a = m.M
	if O < v {
		e = v
		goto j
	}
	P = Fn85(m, l0, l2, l1, l3, d, l5)
	a = m.M
	e = P
j:
	m.G0 = g + 16
	if e == 0 {
		j = h
		goto a
	}
	if l3 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w&1024 == 0 {
		goto c
	}
	Q = m.G0
	i = Q - 32
	m.G0 = i
	R = Fn4559(m, e, l1, i+12)
	a = m.M
	if R != 0 {
		goto k
	}
	A = -1
l:
	m.G0 = i + 32
	if A <= -1 {
		j = h
		goto a
	}
	X = Fn3820(m, e)
	a = m.M
	j = X
a:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E == 0 {
		goto m
	}
	l = E
n:
	F = *(*int32)(unsafe.Add(a, uint32(l+8)))
	Fn2582(m, l)
	a = m.M
	if F != 0 {
		l = F
		goto n
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto d
	}
	Fn2323(m, n)
	a = m.M
d:
	Fn2582(m, d)
	a = m.M
	I = j
i:
	return I
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	o = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	p = 8
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b+p))) = q
	r = 4
	*(*int32)(unsafe.Add(a, uint32(c+r))) = b
	*(*int32)(unsafe.Add(a, uint32(b+r))) = (b+23)&-8 - o
	s = Fn1692(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+p))) = s
	if s != 0 {
		d = c
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == 0 {
		goto b
	}
	k = t
o:
	u = *(*int32)(unsafe.Add(a, uint32(k+8)))
	Fn2582(m, k)
	a = m.M
	if u != 0 {
		k = u
		goto o
	}
	goto b
c:
	f = Fn4277(m, e, l1, l3, l4, d, l5)
	a = m.M
	if f != 0 {
		goto p
	}
	D = 0
q:
	j = D
	goto a
k:
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l4 != -1 {
		x = l4
		goto r
	}
	U = Fn5356(m)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(U+140)))
	x = V
r:
	y = 0
	W = Fn3912(m, e, d, l1, x, S|T, base.B2i32(w&33792 == 1024), y, l5)
	a = m.M
	if W != 0 {
		goto s
	}
	z = -1
t:
	A = z
	goto l
s:
	z = y
	goto t
p:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	B = 0
	Z = Fn4278(m, f, e)
	a = m.M
	if Z < B {
		C = B
		goto u
	}
	aa = Fn4274(m, f, base.B2i32(Y != 3))
	a = m.M
	C = aa
u:
	ab = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if ab == 0 {
		goto v
	}
	Fn4241(m, f)
	a = m.M
v:
	Fn4279(m, f)
	a = m.M
	D = C
	goto q
}
func Fn5525(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, d, i, j int32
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
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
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
	Fn2582(m, l0)
	a = m.M
	return
}
func Fn5543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, b, e, i, j, c, k, l, n, o, p, q, f, r, s int32
	var g int32
	_ = n
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e+61))))
	if i&d == 0 {
		goto b
	}
	c = 16813355
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = Fn4454(m, l, c, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	f = 1
	r = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	s = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4518(m, o, p, q+f, r, s+f)
	a = m.M
	g = k
c:
	m.G0 = b + 16
	return g
b:
	j = *(*int32)(unsafe.Add(a, uint32(e+40)))
	switch j {
	case 0:
		c = 16810514
		goto a
	case 1:
	default:
		g = 1
		goto c
	}
	c = 16817787
	goto a
}
func Fn5556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, p, d, q, i, j, N, b, k, O, P, Q, r, s, c, R int32
	var t, u, S, v, T, w, x, U, y, z, A, V, e, B, C, D int32
	var f, g, l, E, W, h, F, X, Y, n, G, H, I, Z, J, aa int32
	var K, ab, o int32
	_ = U
	L = m.G0
	p = 16
	d = L - p
	m.G0 = d
	q = 12
	i = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	j = d + q
	N = m.G0
	b = N - p
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if k == 19614240 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if O&536870912 != 0 {
		goto a
	}
	P = Fn2866(m, k, 19614240)
	a = m.M
	if P != 0 {
		goto a
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = -1
d:
	m.G0 = b + 16
	if l < 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		o = 0
		goto f
	}
	W = m.G0
	h = W - 16
	m.G0 = h
	F = Fn1789(m, E, h+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if X == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, Y, 16876685)
	a = m.M
i:
	m.G0 = h + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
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
	if -1 < F {
		o = F
		goto f
	}
	I = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if J == I {
		K = I
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = aa
j:
	if K != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ab, 16868393)
	a = m.M
e:
	o = -1
f:
	m.G0 = d + 16
	return o
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Q != 19646544 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if r != -1 {
		A = r
		goto h
	}
k:
	s = Fn2347(m, l1)
	a = m.M
	if s != -1 {
		A = s
		goto h
	}
	c = Fn4477(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	if R == t {
		goto l
	}
	Fn4456(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = -1
	goto d
h:
	V = Fn1934(m, i, l1, A, b+12)
	a = m.M
	if V != -3 {
		goto m
	}
	f = 0
	g = -1
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	l = g
	goto d
l:
	u = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if u != 19614240 {
		goto n
	}
	w = 17017318
	x = t
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	U = Fn4454(m, x, w, b)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
n:
	S = Fn2866(m, u, 19614240)
	a = m.M
	if S != 0 {
		goto p
	}
	v = 17017359
q:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	w = v
	x = T
	goto o
p:
	v = 17017318
	goto q
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		B = 0
		f = B
		g = B
		goto c
	}
	C = 1
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		f = e
		g = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	f = e
	g = C
	goto c
}
func Fn5557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, o, d, p, i, j, O, b, k, P, Q, R, q, r, c, S int32
	var s, t, T, u, U, v, w, V, x, y, z, W, e, A, B, C int32
	var f, g, l, D, X, h, E, Y, Z, n, F, G, H, aa, I, ab int32
	var J, ac, K, L int32
	_ = V
	N = m.G0
	o = 16
	d = N - o
	m.G0 = d
	p = 12
	i = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	j = d + p
	O = m.G0
	b = O - o
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if k == 19614240 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if P&536870912 != 0 {
		goto a
	}
	Q = Fn2866(m, k, 19614240)
	a = m.M
	if Q != 0 {
		goto a
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = -1
d:
	m.G0 = b + 16
	if l < 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == 0 {
		K = 0
		goto f
	}
	X = m.G0
	h = X - 16
	m.G0 = h
	E = Fn1789(m, D, h+12)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Y == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, Z, 16876685)
	a = m.M
i:
	m.G0 = h + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto g
	}
	Fn2323(m, n)
	a = m.M
g:
	if -1 < E {
		K = E
		goto f
	}
	H = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if I == H {
		J = H
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ab
j:
	if J != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ac, 16868393)
	a = m.M
e:
	L = -1
k:
	m.G0 = d + 16
	return L
f:
	L = int32(uint32(K)>>12) & 15
	goto k
a:
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if R != 19646544 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if q != -1 {
		z = q
		goto h
	}
l:
	r = Fn2347(m, l1)
	a = m.M
	if r != -1 {
		z = r
		goto h
	}
	c = Fn4477(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	if S == s {
		goto m
	}
	Fn4456(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = -1
	goto d
h:
	W = Fn1934(m, i, l1, z, b+12)
	a = m.M
	if W != -3 {
		goto n
	}
	f = 0
	g = -1
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	l = g
	goto d
m:
	t = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if t != 19614240 {
		goto o
	}
	v = 17017318
	w = s
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	V = Fn4454(m, w, v, b)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
o:
	T = Fn2866(m, t, 19614240)
	a = m.M
	if T != 0 {
		goto q
	}
	u = 17017359
r:
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	v = u
	w = U
	goto p
q:
	u = 17017318
	goto r
n:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		A = 0
		f = A
		g = A
		goto c
	}
	B = 1
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		f = e
		g = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	f = e
	g = B
	goto c
}
func Fn5565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, o, c, g, p, q, h, r, s, d, i, t, u, j, v int32
	var w, e, k, l, x, y, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 19634640 {
		goto b
	}
	n = Fn2866(m, f, 19634640)
	a = m.M
	if n != 0 {
		goto b
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	c = -1
e:
	if c < 0 {
		b = 0
		goto a
	}
	if c == 0 {
		goto f
	}
	g = l0 + 60
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	q = p | 8
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(q)
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h == 19634640 {
		goto c
	}
	r = Fn2866(m, h, 19634640)
	a = m.M
	if r != 0 {
		goto c
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	d = -1
g:
	if d < 0 {
		b = 0
		goto a
	}
	if d == 0 {
		goto h
	}
	i = l0 + 60
	t = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	u = t | 16
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(u)
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19634640 {
		goto d
	}
	v = Fn2866(m, j, 19634640)
	a = m.M
	if v != 0 {
		goto d
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	e = -1
i:
	if e < 0 {
		b = 0
		goto a
	}
	k = 1
	if e == 0 {
		b = k
		goto a
	}
	l = l0 + 60
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	y = x | 1024
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(y)
	b = k
a:
	return b
b:
	o = Fn2689(m, l1, 19699560)
	a = m.M
	c = o
	goto e
c:
	s = Fn2689(m, l1, 19699668)
	a = m.M
	d = s
	goto g
d:
	w = Fn2689(m, l1, 19699776)
	a = m.M
	e = w
	goto i
}
func Fn5569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, i, q, c, r, s, t, u, d, j, e, k, v, l int32
	var w, n, x, f, y, z, A, o, p int32
	if l1 == 0 {
		return 1
	}
	b = 8
	g = -1
b:
	h = 1
	i = g + h
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= i {
		p = h
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2+b)))
	r = *(*int32)(unsafe.Add(a, uint32(c+32)))
	s = *(*int32)(unsafe.Add(a, uint32(c+24)))
	t = *(*int32)(unsafe.Add(a, uint32(c+28)))
	u = *(*int32)(unsafe.Add(a, uint32(c+20)))
	d = *(*int32)(unsafe.Add(a, uint32(l1+b)))
	j = 16942755
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if k&64 == e {
		f = e
		goto a
	}
	v = Fn9540(m, j)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if v != l {
		f = e
		goto a
	}
	if k&32 == 0 {
		goto d
	}
	n = d + 20
e:
	x = Fn9530(m, n, j, l)
	a = m.M
	f = base.B2i32(x == 0)
a:
	if f == 0 {
		b = b + 4
		g = i
		goto b
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, z, 16942714)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 1
	Fn4518(m, A, u, s+o, t, r+o)
	a = m.M
	p = y
c:
	return p
d:
	w = *(*int32)(unsafe.Add(a, uint32(d+28)))
	n = w
	goto e
}
func Fn5639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, n, h, i, e, j, k, l, f, o, c, d, p, q int32
	var r, s, v, w, x, g int32
	t = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	i = *(*int32)(unsafe.Add(a, _consts[111]))
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		c = i
		d = e
		goto a
	}
	if e != i {
		c = i
		d = e
		goto a
	}
	j = h + 4
	k = 17476876
c:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == 0 {
		c = l
		d = f
		goto a
	}
	o = 4
	if f == l {
		j = j + o
		k = k + o
		goto c
	}
	c = l
	d = f
a:
	if base.B2i32(c < d)-base.B2i32(d < c) != 0 {
		goto d
	}
	p = 19697868
	q = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < q {
		g = p
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = q + 1
	g = p
b:
	m.G0 = b + 16
	return g
d:
	r = Fn3305(m, h, -1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if r == 0 {
		g = t
		goto b
	}
	s = b + 12
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	w = Fn3312(m, n, v, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = x
	goto b
}
func Fn5813(m *base.Module, l0 int32, l1 int32) int32 {
	q := m.M
	var j, k, r, d, s, e, a, t, f, b, u, g, c, v, h, i int32
	var l, n, o, p int32
	_, _, _, _ = s, t, u, v
	j = 16
	k = l0 + j
	r = *(*int32)(unsafe.Add(q, uint32(k)))
	d = *(*int32)(unsafe.Add(q, uint32(k+r<<2)))
	s = base.B2i32(uint32(d) < 65536)
	if uint32(d) < 65536 {
		e = j
	} else {
		e = 0
	}
	if uint32(d) < 65536 {
		a = d << 16
	} else {
		a = d
	}
	t = base.B2i32(uint32(a) < 16777216)
	if uint32(a) < 16777216 {
		f = e | 8
	} else {
		f = e
	}
	if uint32(a) < 16777216 {
		b = a << 8
	} else {
		b = a
	}
	u = base.B2i32(uint32(b) < 268435456)
	if uint32(b) < 268435456 {
		g = f | 4
	} else {
		g = f
	}
	if uint32(b) < 268435456 {
		c = b << 4
	} else {
		c = b
	}
	v = base.B2i32(uint32(c) < 1073741824)
	if uint32(c) < 1073741824 {
		h = g | 2
	} else {
		h = g
	}
	if uint32(c) < 1073741824 {
		i = c << 2
	} else {
		i = c
	}
	if uint32(i) < 1073741824 {
		l = 1073741824
	} else {
		l = h + 1
	}
	if i < 0 {
		n = h
	} else {
		n = l
	}
	o = 0
	if o < l1 {
		p = l1
	} else {
		p = o
	}
	return (n - p + 28) & 31
}
func Fn5832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, i, c, z, A, B, C, j, D, E, F, G, H, I int32
	var b, k, J, f, l, K, L, N, O, n, P, Q, R, o, p, q int32
	var r, S, T, h, s, t, U, V, W, g, u, v, w, d int32
	_ = O
	x = 0
	y = m.G0
	e = y - 16
	m.G0 = e
	i = -2
	c = *(*int32)(unsafe.Add(a, _consts[10]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	if z == x {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	C = Fn3356(m, l0, A, B)
	a = m.M
	b = C
b:
	if b == 0 {
		d = i
		goto a
	}
	k = e + 12
	J = m.G0
	f = J - 16
	m.G0 = f
	if k != 0 {
		goto f
	}
	Fn4503(m, 16937540, 1352)
	a = m.M
c:
	o = -1
g:
	m.G0 = f + 16
	if o != -1 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		d = i
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = -2
	if q == 0 {
		w = r
		goto d
	}
	d = r
a:
	m.G0 = e + 16
	return d
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	if j != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
		E = Fn3357(m, l0, j, D)
		a = m.M
		b = E
		goto b
	}
	F = Fn5310(m, c)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(F+76)))
	H = Fn3358(m, G)
	a = m.M
	I = Fn3354(m, l0, H, 0)
	a = m.M
	b = I
	goto b
d:
	Fn2323(m, b)
	a = m.M
	d = w
	goto a
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = m.G0
	h = T - 16
	m.G0 = h
	s = Fn9258(m, S, h+12, 19949976, 19949980, 1)
	a = m.M
	t = -1
	if s != t {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = 44
	g = t
j:
	m.G0 = h + 16
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		d = g
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		d = g
		goto a
	}
	w = g
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if K&8 == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l+12)))
		*(*int32)(unsafe.Add(a, uint32(f))) = L
		N = *(*int32)(unsafe.Add(a, _consts[5]))
		O = Fn4454(m, N, 16920993, f)
		a = m.M
		goto c
	}
	n = b + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	P = Fn9540(m, n)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if P == Q {
		o = 0
		goto g
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, R, 16888779)
	a = m.M
	goto c
i:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[114]))
	W = Fn9241(m, s, V, l1, U)
	a = m.M
	g = W
	goto j
}
func Fn5865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, b, V, n, o, W, X, Y, e, p, aE, aF, q, r, Z, aa int32
	var f, z, ab, aG, ac, aH, D, E, g, h, s, t, ad, u, v, aI int32
	var aJ, ae, F, G, H, I, c, d, i, af, J, ag, ah, ai, j, k int32
	var aj, ak, K, al, L, am, an, N, ao, O, ap, A, w, aq, ar, B int32
	var as, P, Q, R, at, x, au, av, aw, S, ax, T, ay, az, l, U int32
	var aA, aB, aC, y, C int32
	_ = aF
	aD = m.G0
	b = aD - 16
	m.G0 = b
	V = -1
	n = Fn3380(m, l0, b+12)
	a = m.M
	if n == 0 {
		C = V
		goto b
	}
	o = Fn3380(m, l1, b+8)
	a = m.M
	if o == 0 {
		C = V
		goto b
	}
	if l2 != -1 {
		e = l2
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X < W {
		goto j
	}
	Y = X
k:
	e = Y << 1
i:
	p = Fn2579(m, 160)
	a = m.M
	if p != 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = Fn1228(m, aE)
	a = m.M
	C = -1
b:
	m.G0 = b + 16
	return C
j:
	Y = W
	goto k
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != o {
		goto m
	}
	y = 0
a:
	Fn2582(m, p)
	a = m.M
	C = y
	goto b
m:
	if q == 0 {
		goto d
	}
	if r == 0 {
		goto d
	}
	Z = -1
	aa = 0
	f = aa
	z = aa
n:
	ab = n + f
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ac = o + f
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aG != aH {
		goto o
	}
	D = z + -1
	E = f + 1
	if q+Z == f {
		goto p
	}
	if r+Z != f {
		f = E
		z = D
		goto n
	}
p:
	g = q + D
	h = r + D
	s = n + E
	t = o + E
e:
	if g == 0 {
		H = g
		I = h
		goto c
	}
	if h == 0 {
		H = g
		I = h
		goto c
	}
	ad = -1
	u = g
	v = h
q:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s+ad+u))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t+ad+v))))
	if aI != aJ {
		H = u
		I = v
		goto c
	}
	ae = -1
	F = v + ae
	G = u + ae
	if u == 1 {
		c = F
		d = G
		goto f
	}
	if v != 1 {
		u = G
		v = F
		goto q
	}
	c = F
	d = G
f:
	if d == 0 {
		goto r
	}
	if c != 0 {
		goto s
	}
r:
	y = (d + c) << 1
	goto a
d:
	g = q
	h = r
	s = n
	t = o
	goto e
o:
	g = q + z
	h = r + z
	s = ab
	t = ac
	goto e
c:
	c = I
	d = H
	goto f
s:
	if 40 < uint32(d) {
		goto t
	}
	if uint32(c) < 41 {
		goto u
	}
t:
	y = e + 1
	goto a
u:
	if uint32(c) < uint32(d) {
		goto v
	}
	i = d
	af = s
	J = c
	ag = t
w:
	if uint32(e) < uint32((J-i)<<1) {
		goto x
	}
	ah = 3
	ai = i & ah
	if uint32(i+-1) < uint32(ah) {
		am = 2
		an = 0
		goto y
	}
	j = p
	k = 2
	aj = 0
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(j+12))) = k + 6
	ak = 8
	K = 4
	*(*int32)(unsafe.Add(a, uint32(j+ak))) = k + K
	*(*int32)(unsafe.Add(a, uint32(j+K))) = k + 2
	al = k + ak
	L = aj + K
	if i&60 != L {
		j = j + 16
		k = al
		aj = L
		goto z
	}
	if ai == 0 {
		goto A
	}
	am = al
	an = L
y:
	N = p + an<<2
	ao = ai
	O = am
B:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	ap = ao + -1
	if ap != 0 {
		N = N + 4
		ao = ap
		O = O + 2
		goto B
	}
A:
	A = 0
C:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ag+A))))
	if uint32((w+-65)&255) < 26 {
		goto D
	}
	aq = w
E:
	ar = A << 1
	B = p
	as = i
	P = -1
	Q = ar
	R = af
	at = ar
F:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if (x^w)&31 == 0 {
		goto G
	}
	S = 2
g:
	ax = S + at
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(Q) < uint32(T) {
		goto H
	}
	ay = T
I:
	az = ay + 2
	if uint32(az) < uint32(ax) {
		goto J
	}
	l = ax
K:
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	if uint32(l) < uint32(P) {
		goto L
	}
	U = P
M:
	aA = as + -1
	if aA != 0 {
		B = B + 4
		as = aA
		P = U
		Q = l
		R = R + 1
		at = T
		goto F
	}
	if uint32(U) <= uint32(e) {
		goto N
	}
	y = e + 1
	goto a
v:
	i = c
	af = t
	J = d
	ag = s
	goto w
h:
	y = aC
	goto a
x:
	aC = e + 1
	goto h
D:
	aq = w | 32
	goto E
G:
	au = 255
	if w&au == x&au {
		S = 0
		goto g
	}
	if uint32((x+-65)&255) < 26 {
		goto O
	}
	av = x
P:
	if aq&255 == av&255 {
		goto Q
	}
	aw = 2
R:
	S = aw
	goto g
O:
	av = x | 32
	goto P
Q:
	aw = 1
	goto R
H:
	ay = Q
	goto I
J:
	l = az
	goto K
L:
	U = l
	goto M
N:
	aB = A + 1
	if aB != J {
		A = aB
		goto C
	}
	aC = l
	goto h
}
func Fn5876(m *base.Module, l0 int32) {
	a := m.M
	var b, i, c, d, e, j, k, l, n, f, g, h, o, p, q, r int32
	_, _, _, _ = j, l, o, q
	b = Fn1784(m, l0)
	a = m.M
	if b == 0 {
		goto b
	}
	i = Fn4925(m, 16795742, b)
	a = m.M
	if i < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		Fn2323(m, b)
		a = m.M
		return
	}
a:
	return
b:
	h = 1
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[55]))
	q = Fn9501(m, 17034648, 31, h, p)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5378(m, r, h)
	a = m.M
	goto a
c:
	e = 1
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	l = Fn9501(m, 17034648, 31, e, k)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5378(m, n, e)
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
	return
}
func Fn5904(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, o, G, k, p, H, I, q, J, K, r, L, N, O, P int32
	var d, s, Q, l, t, R, S, u, T, U, v, V, W, X, Y, e int32
	var f, Z, w, x, g, aa, y, z, h, ab, A, B, i, ac, C, D int32
	var j, ad, E, F, b int32
	_, _ = O, X
	c = -1
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(n+3816)))
	G = m.G0
	k = G - 16
	m.G0 = k
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 19619052 {
		goto i
	}
	H = Fn2866(m, p, 19619052)
	a = m.M
	if H != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, I, 16899825)
	a = m.M
	d = -1
b:
	m.G0 = k + 16
	if d < 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n+3820)))
	Q = m.G0
	l = Q - 16
	m.G0 = l
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 19619052 {
		goto j
	}
	R = Fn2866(m, t, 19619052)
	a = m.M
	if R != 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, S, 16899825)
	a = m.M
	e = -1
c:
	m.G0 = l + 16
	if e < 0 {
		b = c
		goto a
	}
	f = Fn1784(m, 1)
	a = m.M
	Z = Fn5134(m, l0, 16955452, f)
	a = m.M
	if f == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	if Z < 0 {
		b = c
		goto a
	}
	g = Fn1784(m, 2)
	a = m.M
	aa = Fn5134(m, l0, 16971386, g)
	a = m.M
	if g == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	if aa < 0 {
		b = c
		goto a
	}
	h = Fn1784(m, 4)
	a = m.M
	ab = Fn5134(m, l0, 16971404, h)
	a = m.M
	if h == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto f
	}
	Fn2323(m, h)
	a = m.M
f:
	if ab < 0 {
		b = c
		goto a
	}
	i = Fn1784(m, 32)
	a = m.M
	ac = Fn5134(m, l0, 16965652, i)
	a = m.M
	if i == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	if ac < 0 {
		b = c
		goto a
	}
	j = Fn1784(m, 38)
	a = m.M
	ad = Fn5134(m, l0, 16966945, j)
	a = m.M
	if j == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	b = ad >> 31
a:
	return b
i:
	if o != 0 {
		goto k
	}
	q = -1
	J = Fn4469(m)
	a = m.M
	if J != 0 {
		d = q
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, K, 16965334)
	a = m.M
	d = q
	goto b
k:
	r = Fn2277(m, l0)
	a = m.M
	if r == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[7]))
		N = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(k))) = N
		O = Fn4454(m, L, 16940840, k)
		a = m.M
		d = -1
		goto b
	}
	P = Fn2031(m, r, 16907336, o)
	a = m.M
	d = P
	goto b
j:
	if s != 0 {
		goto l
	}
	u = -1
	T = Fn4469(m)
	a = m.M
	if T != 0 {
		e = u
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, U, 16965334)
	a = m.M
	e = u
	goto c
l:
	v = Fn2277(m, l0)
	a = m.M
	if v == 0 {
		V = *(*int32)(unsafe.Add(a, _consts[7]))
		W = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = W
		X = Fn4454(m, V, 16940840, l)
		a = m.M
		e = -1
		goto c
	}
	Y = Fn2031(m, v, 16813559, s)
	a = m.M
	e = Y
	goto c
}
func Fn5979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, c, f, s, t, u, g, F, G, b, v, i, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, j, w, V, W, e, X, n int32
	var d, Y, x, y, z, k, o, A, h, Z, l, aa, B, ab, ac, ad int32
	var ae, af, ag, ah, C, ai, D, p int32
	var aj, ak, q, r, al, am, an int64
	_, _, _, _, _, _ = N, P, U, W, ab, af
	E = m.G0
	c = E - 32
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		u = l1
		goto j
	}
c:
	f = 0
	s = 1
	t = Fn4625(m, l1, l2, f, l3, 19856372, s, s, f, f, c+12)
	a = m.M
	if t == f {
		p = f
		goto a
	}
	u = t
j:
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	F = 0
	aj = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	G = m.G0
	b = G - 64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if v != 0 {
		goto k
	}
	i = 16972970
l:
	H = Fn575(m, g)
	a = m.M
	if H == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	q = Fn1816(m, g, b+60)
	a = m.M
	if q != -1 {
		goto n
	}
	I = Fn4469(m)
	a = m.M
	if I != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9223372036854775807
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = Fn4454(m, L, 16959614, b+16)
	a = m.M
	j = K
b:
	m.G0 = b + 64
	if j == 0 {
		p = F
		goto a
	}
	w = 0
	r = *(*int64)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, _consts[117]))
	W = Fn5715(m, V, 1)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[118]))
	if e == w {
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(e+8)))
	if al == r {
		goto o
	}
	n = e
p:
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(d+8)))
	if am == r {
		goto q
	}
	n = d
	goto p
a:
	m.G0 = c + 32
	return p
k:
	i = v
	goto l
m:
	Q = *(*int32)(unsafe.Add(a, uint32(g+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	U = Fn4454(m, T, 16831319, b)
	a = m.M
	j = S
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = q
	j = 1
	goto b
d:
	j = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = Fn4454(m, O, 16959330, b+48)
	a = m.M
	goto d
n:
	if -1 < q {
		goto r
	}
	goto e
g:
	ai = Fn5977(m, C, l0, r)
	a = m.M
	if ai != 0 {
		goto s
	}
	D = 19619644
t:
	p = D
	goto a
h:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	an = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, _consts[119])) = an + -1
	A = k + 20
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	Fn2578(m, k)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn5714(m, Z)
	a = m.M
	l = h + 4
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	B = 1
	ab = Fn5715(m, aa, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = o
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn5714(m, ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad < B {
		goto u
	}
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	af = Fn5715(m, ae, 1)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn5714(m, ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < ah {
		goto v
	}
u:
	Fn5994(m, h)
	a = m.M
	C = 0
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	k = d
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[118])) = z
	k = y
	goto h
q:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if d != e {
		goto w
	}
	y = d
	z = x
	goto i
f:
	Y = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn5714(m, Y)
	a = m.M
	C = -14
	goto g
o:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	y = e
	z = X
	goto i
s:
	D = w
	goto t
}
func Fn5986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, c, e, u, v, w, f, J, K, b, x, i, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, j, o, Z, aa, y, g, p int32
	var k, z, d, A, B, C, D, q, E, h, ab, l, ac, F, ad, ae int32
	var af, ag, ah, ai, aj, n, ak, G, al, H, r int32
	var am, an, s, t, ao, ap, aq int64
	_, _, _, _, _, _ = R, T, Y, aa, ad, ah
	I = m.G0
	c = I - 32
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		w = l1
		goto g
	}
c:
	e = 0
	u = 1
	v = Fn4625(m, l1, l2, e, l3, 19856672, u, u, e, e, c+12)
	a = m.M
	if v == e {
		r = e
		goto d
	}
	w = v
g:
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	J = 0
	am = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	an = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	K = m.G0
	b = K - 64
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if x != 0 {
		goto h
	}
	i = 16972970
i:
	L = Fn575(m, f)
	a = m.M
	if L == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	s = Fn1816(m, f, b+60)
	a = m.M
	if s != -1 {
		goto k
	}
	N = Fn4469(m)
	a = m.M
	if N != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9223372036854775807
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = Fn4454(m, Q, 16959614, b+16)
	a = m.M
	j = P
a:
	m.G0 = b + 64
	if j == 0 {
		r = J
		goto d
	}
	o = 0
	t = *(*int64)(unsafe.Add(a, uint32(c)+24))
	Z = *(*int32)(unsafe.Add(a, _consts[117]))
	aa = Fn5715(m, Z, 1)
	a = m.M
	y = -14
	g = *(*int32)(unsafe.Add(a, _consts[118]))
	if g == o {
		n = y
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(g+8)))
	if ao == t {
		z = o
		d = g
		goto l
	}
	p = g
m:
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	if k == 0 {
		n = y
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(k+8)))
	if ap != t {
		p = k
		goto m
	}
	z = p
	d = k
l:
	A = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		goto n
	}
	n = -23
b:
	ak = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn5714(m, ak)
	a = m.M
	G = n
o:
	al = Fn5977(m, G, l0, t)
	a = m.M
	if al != 0 {
		goto p
	}
	H = 19619644
q:
	r = H
d:
	m.G0 = c + 32
	return r
h:
	i = x
	goto i
j:
	U = *(*int32)(unsafe.Add(a, uint32(f+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = Fn4454(m, X, 16831319, b)
	a = m.M
	j = W
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = s
	j = 1
	goto a
e:
	j = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = Fn4454(m, S, 16959330, b+48)
	a = m.M
	goto e
k:
	if -1 < s {
		goto r
	}
	goto f
n:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	if C != 0 {
		n = 0
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if d != g {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = D
t:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	aq = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, _consts[119])) = aq + -1
	E = d + 20
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	Fn2578(m, d)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn5714(m, ab)
	a = m.M
	l = h + 4
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	F = 1
	ad = Fn5715(m, ac, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = q
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn5714(m, ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if af < F {
		goto u
	}
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = Fn5715(m, ag, 1)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn5714(m, ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < aj {
		goto v
	}
u:
	Fn5994(m, h)
	a = m.M
	G = 0
	goto o
s:
	*(*int32)(unsafe.Add(a, uint32(z))) = D
	goto t
p:
	H = o
	goto q
}
func Fn5994(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, i, j, k, u, v, l, w, x, n, y, o, c int32
	var p, q, z, A, r, d, s, t, B int32
	var e int64
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f == 0 {
	} else {
		b = f
		for {
			g = b + 16
			h = *(*int32)(unsafe.Add(a, uint32(g)))
			i = 0
			*(*int32)(unsafe.Add(a, uint32(g))) = i
			j = b + 8
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			if k == i {
			} else {
				u = 0
				v = *(*int32)(unsafe.Add(a, _consts[2]))
				l = v + 88
				w = *(*int32)(unsafe.Add(a, uint32(l)))
				*(*int32)(unsafe.Add(a, uint32(l))) = u
				x = Fn4383(m, k, 1)
				a = m.M
				if -1 < x {
				} else {
					n = 0
					y = *(*int32)(unsafe.Add(a, _consts[2]))
					o = y + 88
					c = *(*int32)(unsafe.Add(a, uint32(o)))
					*(*int32)(unsafe.Add(a, uint32(o))) = n
					if c == n {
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
				}
				z = 0
				A = *(*int32)(unsafe.Add(a, _consts[2]))
				r = A + 88
				d = *(*int32)(unsafe.Add(a, uint32(r)))
				*(*int32)(unsafe.Add(a, uint32(r))) = w
				if d == z {
				} else {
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
				*(*int32)(unsafe.Add(a, uint32(j))) = 0
			}
			Fn2578(m, b)
			a = m.M
			if h != 0 {
				b = h
				continue
			}
			break
			break
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn2578(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	Fn2578(m, l0)
	a = m.M
	return
}
func Fn6005(m *base.Module, l0 int32) int32 {
	e := m.M
	var f, a, b, c, d int32
	f = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	switch f + -66 {
	case 0:
		goto b
	default:
	case 6:
		goto c
	case 7, 10:
		goto d
	case 15:
		goto e
	case 24:
		goto f
	case 32:
		d = 1
		goto a
	case 34:
		goto g
	case 35:
		goto h
	case 36:
		goto i
	case 38:
		goto j
	case 39, 42:
		goto k
	case 47:
		goto l
	case 51, 53:
		goto m
	}
	return -1
a:
	return d
l:
	d = 12
	goto a
k:
	return 8
j:
	return 4
e:
	return 10
d:
	return 6
c:
	return 2
f:
	a = int32(*(*uint8)(unsafe.Add(e, uint32(l0+1))))
	if a == 100 {
		goto n
	}
	b = -1
o:
	if a == 102 {
		goto p
	}
	c = b
q:
	return c
g:
	return 16
i:
	return 14
h:
	return 26
m:
	return 20
b:
	return 0
n:
	b = 24
	goto o
p:
	c = 22
	goto q
}
func Fn6051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, b, d, g, k, c, l, h, n, o, i, e int32
	var p, q float64
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	d = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + d
	g = -1
	k = m.G0
	c = k - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn4600(m, l2, f, f, 16781689, c+12, 1)
	a = m.M
	m.G0 = c + d
	if l == 0 {
		e = g
		goto a
	}
	if l1 < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < n {
		goto d
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4467(m, o, 16906078)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
b:
	e = 0
	goto a
d:
	p = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = h + l1<<3
	q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	*(*float32)(unsafe.Add(a, uint32(i)+4)) = base.F32_demote_f64(q)
	*(*float32)(unsafe.Add(a, uint32(i))) = base.F32_demote_f64(p)
	goto b
}
func Fn6064(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, e, v, Z, f, aa, i, ab, w, x, j, y, z, ac, k, ad int32
	var A, ae, af, ag, ah, l, n, B, g, o, p, C, D, E, q, F int32
	var ai, G, r, s, aj, ak, H, d, al, am, an, I, c, J, t, K int32
	var L, ao, ap, N, O, b, P, aq, Q, R, S, ar, as, h, at, T int32
	var U, V, W, X, au, Y, av int32
	_, _, _ = ah, aj, an
	u = l0 + 4
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 19857096
	Z = m.G0
	f = Z - 16
	m.G0 = f
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if aa&2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if i == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if ab == v {
		l = i
		goto c
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(e+172)))
	x = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if x < 2 {
		goto b
	}
	j = w + 20
	y = x + -1
h:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z+85))))
	if ac&2 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(z+448)))
	if k == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if ad == v {
		l = k
		goto c
	}
d:
	A = y + -1
	if A != 0 {
		j = j + 4
		y = A
		goto h
	}
b:
	ae = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = Fn4454(m, ag, 16899538, f)
	a = m.M
	l = af
c:
	m.G0 = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(u)))
	B = *(*int32)(unsafe.Add(a, uint32(l+12)))
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	if n == g {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto j
	}
	p = n
k:
	if p != g {
		goto l
	}
	s = 1
e:
	if s == 0 {
		aj = 0
		ak = m.G0
		H = 16
		d = ak - H
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d))) = 16938161
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 3317
		al = *(*int32)(unsafe.Add(a, _consts[2]))
		am = *(*int32)(unsafe.Add(a, _consts[7]))
		an = Fn4459(m, al, am, 16855515, d)
		a = m.M
		m.G0 = d + H
		return 0
	}
i:
	I = 4
	c = *(*int32)(unsafe.Add(a, uint32(B+I)))
	J = 0
	t = *(*int32)(unsafe.Add(a, uint32(c+84)))
	K = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if t&I == J {
		O = K
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+444)))
	ao = *(*int32)(unsafe.Add(a, uint32(L+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(L+12)))
	N = ao + ap
	O = K + N<<2 + (N+3)&-4 + 4
m:
	b = Fn4589(m, O, (int32(uint32(t)>>14)&1+base.B2i32(t&24 != J))<<3)
	a = m.M
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
n:
	Fn2386(m, b)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if aq&4 == 0 {
		goto f
	}
	Fn2054(m, b, c)
	a = m.M
f:
	if b != 0 {
		goto o
	}
	return 0
a:
	s = r
	goto e
j:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if E < 1 {
		r = D
		goto a
	}
	q = o + 16
	F = E
p:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if ai == g {
		goto q
	}
	G = F + -1
	if G == 0 {
		r = D
		goto a
	}
	q = q + 4
	F = G
	goto p
r:
	r = base.B2i32(g == 19638760)
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if C != 0 {
		p = C
		goto k
	}
	goto r
q:
	s = 1
	goto e
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
s:
	R = 8
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b+R))) = S
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+R)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = as
	h = b + -8
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if at == S {
		goto t
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	return b
t:
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = *(*int32)(unsafe.Add(a, uint32(T+3836)))
	V = U + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = h
	X = b + -4
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W | au&3
	Y = T + 3824
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	*(*int32)(unsafe.Add(a, uint32(V))) = h
	goto u
}
func Fn6077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, k, d, A, B, C, b, f, D, E, F, l, c, G, H int32
	var I, J, K, L, N, n, O, o, p, q, P, r, g, s, Q, t int32
	var R, e, h, u, i, v, w, S, T, U, x, j int32
	_, _, _ = y, C, R
	if l1 == 0 {
		y = 0
		z = m.G0
		k = 16
		d = z - k
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d))) = 16938161
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 867
		A = *(*int32)(unsafe.Add(a, _consts[2]))
		B = *(*int32)(unsafe.Add(a, _consts[7]))
		C = Fn4459(m, A, B, 16855515, d)
		a = m.M
		m.G0 = d + k
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l0, -1, l1)
	a = m.M
	if F < f {
		j = f
		goto b
	}
	l = 1
	c = b + l
	G = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if G < l {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == H {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, I, 16809213)
	a = m.M
	e = -1
a:
	if e == -1 {
		j = f
		goto b
	}
	h = 0
	u = b << 1
	if h < u {
		goto f
	}
	i = h
g:
	if i < b {
		goto h
	}
	v = b
i:
	if b < 0 {
		goto j
	}
	w = b
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l0, w, l1)
	a = m.M
	if U != 0 {
		goto l
	}
	x = 19619644
m:
	j = x
b:
	return j
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if J < c {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b+17 <= K {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
		e = 0
		goto a
	}
d:
	if c == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2582(m, N)
		a = m.M
		n = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = n
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		e = n
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = 4
	p = *(*int32)(unsafe.Add(a, uint32(O+o)))
	q = 7
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q < P {
		goto n
	}
	r = 3
o:
	g = c>>(uint(o)%32) + c + r
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(p)*base.I64_extend_i32_u(g))>>32)) != 0 {
		goto e
	}
	s = g * p
	if s < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = Fn2581(m, Q, s)
	a = m.M
	if t != 0 {
		goto p
	}
e:
	R = Fn4493(m)
	a = m.M
	e = -1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = t
	e = 0
	goto a
n:
	r = q
	goto o
f:
	i = u
	goto g
h:
	v = i
	goto i
j:
	w = v
	goto k
l:
	x = h
	goto m
}
func Fn6093(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var k, b, g, f, l, a, h, c, d, n, i, j int32
	_ = n
	k = m.G0
	b = k - 256
	m.G0 = b
	g = *(*int32)(unsafe.Add(e, uint32(l0+8)))
	if g < 2 {
	} else {
		f = *(*int32)(unsafe.Add(e, uint32(l0+12)))
		l = *(*int32)(unsafe.Add(e, uint32(l0+20)))
		a = *(*int32)(unsafe.Add(e, uint32(l+4)))
		h = f + (g+-1)*a
		if uint32(h) <= uint32(f) {
		} else {
			c = h
			d = f
			for {
				n = base.B2i32(a == 0)
				if a == 0 {
				} else {
					base.MemoryCopy(m, b, d, a)
				}
				if a == 0 {
				} else {
					base.MemoryCopy(m, d, c, a)
				}
				if a == 0 {
				} else {
					base.MemoryCopy(m, c, b, a)
				}
				i = d + a
				j = c + (0 - a)
				if uint32(i) < uint32(j) {
					c = j
					d = i
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = b + 256
	return 19619644
}
func Fn6095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, k, e, f, C, D, l, b, n, o, p, E, q, r, s int32
	var t, u, g, v, F, w, G, c, H, x, h, i, I, J, y, K int32
	var z, L, A, B int32
	j = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if -1 < d {
		goto e
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	c = 0
a:
	if c == 0 {
		return 0
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1 <= H {
		goto f
	}
	return c
e:
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if f == k {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))) = D + -1
	Fn2386(m, f)
	a = m.M
	b = f
h:
	if d != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
j:
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	v = b + -4
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | F&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	w = r + 3824
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	c = b
	goto a
b:
	c = q
	goto a
g:
	l = Fn4588(m, 19608672)
	a = m.M
	if l == 0 {
		q = k
		goto b
	}
	b = l
	goto h
i:
	n = Fn2580(m, d, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = n
	if n != 0 {
		goto j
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
	E = Fn4493(m)
	a = m.M
	q = E
	goto b
f:
	x = 0
	h = x
	i = x
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	J = *(*int32)(unsafe.Add(a, uint32(I+8)))
	y = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	if y == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(K+i))) = y
	z = h + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z < L {
		h = z
		i = i + 4
		goto k
	}
	return c
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	return 0
}
func Fn6097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, i, j, k, l, n, d, f, o, p, q, r, s int32
	var e int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch h + -117 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
a:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, s, 17021376)
	a = m.M
	e = r
b:
	m.G0 = b + 16
	return e
e:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = 12
	o = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = Fn3341(m, o, p<<2, d, b+f, d)
	a = m.M
	e = q
	goto b
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = Fn3305(m, k, l)
	a = m.M
	e = n
	goto b
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if i == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn6152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, i, d, l, n, o, e, p, D, E, F, j, q, g, G, f int32
	var k, H, I, J, K, L, r, s, b, N, t, u, O, v, P, w int32
	var x, Q, y, z, A, R, c, B, S, T, h int32
	_, _, _ = E, Q, T
	C = m.G0
	i = C - 16
	m.G0 = i
	if l1 == 0 {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		o = l1
		goto g
	}
d:
	d = 0
	l = 1
	n = Fn4625(m, l1, l2, d, l3, 19859860, l, l, d, d, i+12)
	a = m.M
	if n == d {
		h = d
		goto b
	}
	o = n
g:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 19619052 {
		goto e
	}
	D = Fn2866(m, p, 19619052)
	a = m.M
	if D != 0 {
		goto e
	}
	E = Fn4492(m)
	a = m.M
	j = 0
h:
	q = 4
	g = *(*int32)(unsafe.Add(a, uint32(j+q)))
	G = m.G0
	f = G - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(g+q)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if H&32 != 0 {
		goto i
	}
	if k == 19614240 {
		goto j
	}
	I = Fn2866(m, k, 19614240)
	a = m.M
	if I == 0 {
		goto k
	}
j:
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, J, 16855102)
	a = m.M
	c = -1
a:
	m.G0 = f + 16
	if c < 0 {
		h = 0
		goto b
	}
	if c != 0 {
		h = 19619644
		goto b
	}
	B = 0
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = Fn4454(m, S, 16795804, B)
	a = m.M
	h = B
b:
	m.G0 = i + 16
	return h
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = F
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if K != 0 {
		goto l
	}
	c = 0
	goto a
k:
	Fn4503(m, 16937485, 3288)
	a = m.M
	c = -1
	goto a
l:
	L = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if L != 19646544 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if r != -1 {
		A = r
		goto f
	}
m:
	s = Fn2347(m, e)
	a = m.M
	if s != -1 {
		A = s
		goto f
	}
	b = Fn4477(m)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	if N == t {
		goto n
	}
	Fn4456(m, b)
	a = m.M
c:
	c = -1
	goto a
f:
	R = Fn1978(m, g, e, A, 0)
	a = m.M
	c = R
	goto a
n:
	u = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if u != 19614240 {
		goto o
	}
	w = 17017318
	x = t
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	Q = Fn4454(m, x, w, f)
	a = m.M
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
	goto c
o:
	O = Fn2866(m, u, 19614240)
	a = m.M
	if O != 0 {
		goto q
	}
	v = 17017359
r:
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	w = v
	x = P
	goto p
q:
	v = 17017318
	goto r
}
func Fn6224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, g, n, b, o, c, h, d, p, i, e, f, q int32
	_ = o
	j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if j == 0 {
		g = l0 + 8
		n = *(*int32)(unsafe.Add(a, uint32(g)))
		b = 0
		o = Fn6236(m, n, 2369, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(g))) = b
		c = l0 + 12
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if h == b {
		} else {
			d = h
			for {
				p = *(*int32)(unsafe.Add(a, uint32(d+16)))
				*(*int32)(unsafe.Add(a, uint32(c))) = p
				Fn2582(m, d)
				a = m.M
				i = *(*int32)(unsafe.Add(a, uint32(c)))
				if i != 0 {
					d = i
					continue
				}
				break
				break
			}
		}
		e = l0 + 16
		for {
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if f == 0 {
				break
			}
			q = *(*int32)(unsafe.Add(a, uint32(f+16)))
			*(*int32)(unsafe.Add(a, uint32(e))) = q
			Fn2582(m, f)
			a = m.M
			continue
			break
		}
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		return 19619644
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, l, 16843563)
	a = m.M
	return k
}
func Fn6338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, n, d, g, h, i, o, j, k, l, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b+8)))
		if c+-1 < 0 {
			j = c
		} else {
			e = c<<3 + -8
			f = c
			for {
				n = *(*int32)(unsafe.Add(a, uint32(b+12)))
				d = *(*int32)(unsafe.Add(a, uint32(n+e)))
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
				i = f + -1
				if 0 < i {
					e = e + -8
					f = i
					continue
				}
				break
				break
			}
			o = *(*int32)(unsafe.Add(a, uint32(b+8)))
			j = o
		}
		k = 0
		*(*int32)(unsafe.Add(a, uint32(b+4))) = k
		l = j << 3
		if l == k {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(b+12)))
			base.MemoryFill(m, p, int32(0), l)
		}
	}
	return 19619644
}
func Fn6361(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, d, e, f, g, h, b, c, i, j, k, q, l int32
	var n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = n
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	d = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	f = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if g < 1 {
	} else {
		h = g + 1
		b = o
		for {
			c = *(*int32)(unsafe.Add(a, uint32(e+b<<2)))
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
			k = 1
			q = base.I32_rem_s(b+k, p)
			l = h + -1
			if k < l {
				h = l
				b = q
				continue
			}
			break
			break
		}
	}
	Fn2582(m, e)
	a = m.M
	return 0
}
func Fn6391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, C, d, r, D, E, e, b, o, F, s, G, t, H, j, k int32
	var I, J, f, K, u, l, v, w, c, L, x, y, p, q, z, g int32
	var h, A, B, n int32
	_, _ = K, L
	i = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	r = 12
	D = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	E = Fn6392(m, D, l1, d+r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == i {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if b != -1 {
		goto e
	}
	o = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if s == o {
		t = o
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = G
f:
	if t != 0 {
		h = o
		goto c
	}
e:
	if 1029 < uint32(b+5) {
		goto g
	}
	g = b<<4 + 19674560
a:
	h = g
c:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		n = h
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		n = h
		goto b
	}
	Fn2323(m, e)
	a = m.M
	n = h
b:
	m.G0 = d + 16
	return n
d:
	if e == 0 {
		n = i
		goto b
	}
	h = i
	goto c
g:
	if 2147483646 < uint32(b+1073741823) {
		goto h
	}
	H = 0
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	if k == H {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = J + -1
	Fn2386(m, k)
	a = m.M
	l = k
j:
	v = b >> 31
	*(*int32)(unsafe.Add(a, uint32(l+12))) = b ^ v - v
	w = 8
	*(*int32)(unsafe.Add(a, uint32(l+w))) = int32(uint32(b)>>30)&2 | w
	g = l
	goto a
h:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto k
	}
	L = Fn4493(m)
	a = m.M
	g = 0
	goto a
i:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		K = Fn4493(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	if 1073741823 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = u + 1
l:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	l = f
	goto j
k:
	x = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	y = *(*int32)(unsafe.Add(a, _consts[120]))
	if 1073741823 < y {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = y + 1
m:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	p = c + 12
	q = b ^ x - x
n:
	*(*int32)(unsafe.Add(a, uint32(p))) = q & 1073741823
	z = int32(uint32(q) >> 30)
	if z != 0 {
		p = p + 4
		q = z
		goto n
	}
	g = c
	goto a
}
func Fn6393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, C, e, p, D, q, E, F, G, d, r, H, I, s, i, J int32
	var K, L, N, O, k, P, t, Q, R, l, S, b, j, T, u, v int32
	var U, w, V, W, X, n, x, y, z, c, Y, f, g, A, B, h int32
	_, _ = R, X
	o = 0
	C = m.G0
	e = C - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	if l2 == 2 {
		goto c
	}
	p = 2
	D = Fn4626(m, 16872601, l2, p, p)
	a = m.M
	if D == 0 {
		h = o
		goto b
	}
c:
	q = 12
	E = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = Fn6392(m, E, F, e+q)
	a = m.M
	if G == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = 4
	H = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	I = m.G0
	s = 16
	i = I - s
	m.G0 = i
	J = *(*int32)(unsafe.Add(a, uint32(d+r)))
	K = Fn2907(m, J, 19864640)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d+s)))
	if L != 0 {
		goto e
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, O, 16923935)
	a = m.M
	c = N
a:
	m.G0 = i + 16
	f = d
	g = c
f:
	if f == 0 {
		h = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		h = g
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		h = g
		goto b
	}
	Fn2323(m, f)
	a = m.M
	h = g
b:
	m.G0 = e + 16
	return h
d:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Y
	g = 0
	goto f
e:
	k = *(*int32)(unsafe.Add(a, uint32(K+12)))
	P = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if P == 0 {
		t = 0
		Q = *(*int32)(unsafe.Add(a, uint32(k+12)))
		R = Fn4454(m, Q, 16984288, t)
		a = m.M
		c = t
		goto a
	}
	l = 0
	S = *(*int32)(unsafe.Add(a, uint32(k+8)))
	b = Fn2864(m, S, l)
	a = m.M
	if b == l {
		c = l
		goto a
	}
	j = 0
	T = Fn524(m, H, b+12, j)
	a = m.M
	if -1 < T {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		c = j
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		c = j
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = j
	goto a
g:
	U = *(*int32)(unsafe.Add(a, uint32(b+20)))
	w = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = base.I32_rem_s(U, w)
	if V == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	X = Fn4454(m, W, 16817167, i)
	a = m.M
	n = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		c = n
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = n
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	c = b
	goto a
}
func Fn6406(m *base.Module, l0 int32) {
	a := m.M
	var b, f, d, g, e, q, h, i, r, s, t, j, u, v, w, k int32
	var c, l, n, x, o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		h = q & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = r&3 | h
		s = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = s
		t = *(*int32)(unsafe.Add(a, _consts[10]))
		j = t + 3824
		u = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = u + -1
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = v & 1
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if w == 0 {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k == 0 {
	} else {
		Fn2582(m, k)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	x = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		if p != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn6472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, e, t, u, v, w, f, g, c, h, i, j, k, x, l int32
	var n, o, y, z, p, A, q, B, C, D, E, r, F, G, d int32
	_ = F
	s = m.G0
	b = s - 16
	m.G0 = b
	e = -1
	t = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&1 != 0 {
		goto d
	}
	v = Fn575(m, l2)
	a = m.M
	if v != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, w, 16845731)
	a = m.M
f:
	l = -1
g:
	n = l
h:
	if -1 < n {
		goto i
	}
	o = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if p == o {
		q = o
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = A
j:
	B = Fn4470(m, q, y)
	a = m.M
	if B == 0 {
		d = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	D = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	r = 32 - D<<3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(base.Ui32(int32(2147483647)) >> (uint(r) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(-2147483648) >> (uint(r) % 32)
	F = Fn4454(m, C, 16919480, b)
	a = m.M
	d = e
b:
	m.G0 = b + 16
	return d
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	d = 0
	goto b
a:
	h = Fn1790(m, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	k = -1
	if h != k {
		goto k
	}
	x = Fn4469(m)
	a = m.M
	if x != 0 {
		l = k
		goto g
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	n = 0
	goto h
e:
	g = Fn509(m, l2)
	a = m.M
	if g != 0 {
		c = g
		goto a
	}
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		c = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	c = l2
	goto a
}
func Fn6476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, e, t, u, v, w, f, g, c, h, i, j, k, x, l int32
	var n, o, y, z, p, A, q, B, C, D, E, r, F, G, d int32
	_ = F
	s = m.G0
	b = s - 16
	m.G0 = b
	e = -1
	t = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&1 != 0 {
		goto d
	}
	v = Fn575(m, l2)
	a = m.M
	if v != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, w, 16845731)
	a = m.M
f:
	l = -1
g:
	n = l
h:
	if -1 < n {
		goto i
	}
	o = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if p == o {
		q = o
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = A
j:
	B = Fn4470(m, q, y)
	a = m.M
	if B == 0 {
		d = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	D = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	r = 32 - D<<3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(base.Ui32(int32(2147483647)) >> (uint(r) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(-2147483648) >> (uint(r) % 32)
	F = Fn4454(m, C, 16919480, b)
	a = m.M
	d = e
b:
	m.G0 = b + 16
	return d
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	d = 0
	goto b
a:
	h = Fn1790(m, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	k = -1
	if h != k {
		goto k
	}
	x = Fn4469(m)
	a = m.M
	if x != 0 {
		l = k
		goto g
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	n = 0
	goto h
e:
	g = Fn509(m, l2)
	a = m.M
	if g != 0 {
		c = g
		goto a
	}
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		c = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	c = l2
	goto a
}
func Fn6500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, s, f, t, g, u, h, i, b, v, c, w, x, y, j int32
	var z, A, B, d, C, e, k, l, n, D, o, E, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&1 != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	f = *(*int32)(unsafe.Add(a, uint32(s+48)))
	if f != 0 {
		goto g
	}
	g = 0
h:
	if g != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, u, 16845731)
	a = m.M
	return -1
a:
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&1 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if y&3 != 2 {
		goto b
	}
	j = Fn1789(m, b, c+12)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z == 0 {
		d = j
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, A, 16876685)
	a = m.M
	d = j
c:
	if d != -1 {
		goto j
	}
	C = Fn4469(m)
	a = m.M
	if C != 0 {
		e = 0
		goto k
	}
j:
	e = d
k:
	m.G0 = c + 16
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
	if e != 0 {
		goto e
	}
	n = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if o == n {
		p = n
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = E
l:
	if p == 0 {
		goto e
	}
	return -1
i:
	i = Fn509(m, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
	return -1
f:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		b = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	b = l2
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(f+132)))
	g = base.B2i32(t != 0)
	goto h
b:
	B = Fn1793(m, b)
	a = m.M
	d = B
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	return 0
}
func Fn6503(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, o, c, p, f, g, q, r, s, t, h, b, e, i, u, j int32
	var k, l, v, w, x, y, n, z, A int32
	_ = t
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = m.G0
	c = o - 16
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if p&2 != 0 {
		goto b
	}
	g = 16893528
c:
	q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = Fn4454(m, s, g, c)
	a = m.M
	h = r
d:
	m.G0 = c + 16
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 0 {
		goto e
	}
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(d+448)))
	if f != 0 {
		h = f
		goto d
	}
	g = 16899772
	goto c
e:
	e = l0 + 56
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if i < u {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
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
	Fn519(m, l0+12)
	a = m.M
	return 0
f:
	l = 12
	v = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	w = *(*int32)(unsafe.Add(a, uint32(h+l)))
	x = Fn6400(m, b, v+i, w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	n = 8
	z = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	A = *(*int32)(unsafe.Add(a, uint32(z+n)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + A
	return x
}
func Fn6527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, e, b, f, g, h, l, n, o, i, c, j, d int32
	k = m.G0
	e = k - 16
	m.G0 = e
	if l2 == 0 {
		goto b
	}
	if l3 != 1 {
		goto b
	}
	if l4 == 0 {
		h = l2
		goto c
	}
b:
	b = 0
	f = 1
	g = Fn4625(m, l2, l3, b, l4, 19867280, f, f, b, b, e+12)
	a = m.M
	if g == b {
		d = b
		goto a
	}
	h = g
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	n = *(*int32)(unsafe.Add(a, uint32(l+12)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	i = Fn6526(m, n, l0, o)
	a = m.M
	if i != 0 {
		goto d
	}
	d = 0
a:
	m.G0 = e + 16
	return d
d:
	c = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	d = c
	goto a
}
func Fn6528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, e, b, f, g, h, l, n, o, i, c, j, d int32
	k = m.G0
	e = k - 16
	m.G0 = e
	if l2 == 0 {
		goto b
	}
	if l3 != 1 {
		goto b
	}
	if l4 == 0 {
		h = l2
		goto c
	}
b:
	b = 0
	f = 1
	g = Fn4625(m, l2, l3, b, l4, 19867324, f, f, b, b, e+12)
	a = m.M
	if g == b {
		d = b
		goto a
	}
	h = g
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	n = *(*int32)(unsafe.Add(a, uint32(l+12)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	i = Fn6526(m, n, l0, o)
	a = m.M
	if i != 0 {
		goto d
	}
	d = 0
a:
	m.G0 = e + 16
	return d
d:
	c = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	d = c
	goto a
}
func Fn6563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, B, C, D, o, p, q, E, F, d, i, G, H, I, J, K float64
	var r, L, s, b float64
	var j, N, t, O, u, P, e, v, Q, w, R, S, T, g, k, U int32
	var V, h, W, x, f, y, X, Y, z int32
	var l, n, Z, A int64
	_ = Q
	c = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(c, float64(-1)) != 0 {
		goto e
	}
	j = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if t == j {
		u = j
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = O
f:
	if u != 0 {
		z = j
		goto b
	}
e:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = P
	l = base.I64_reinterpret_f64(c)
	e = base.I32_wrap_i64(int64(uint64(l)>>52)) & 2047
	if 63 <= uint32(e+-969) {
		goto g
	}
	v = e
h:
	Q = 0
	D = *(*float64)(unsafe.Add(a, _consts[121]))
	o = *(*float64)(unsafe.Add(a, _consts[122]))
	p = base.F64_add(base.F64_mul(c, D), o)
	q = base.F64_sub(p, o)
	E = *(*float64)(unsafe.Add(a, _consts[123]))
	F = *(*float64)(unsafe.Add(a, _consts[124]))
	d = base.F64_add(base.F64_mul(q, E), base.F64_add(base.F64_mul(q, F), c))
	i = base.F64_mul(d, d)
	G = *(*float64)(unsafe.Add(a, _consts[125]))
	H = *(*float64)(unsafe.Add(a, _consts[126]))
	I = *(*float64)(unsafe.Add(a, _consts[127]))
	J = *(*float64)(unsafe.Add(a, _consts[128]))
	n = base.I64_reinterpret_f64(p)
	w = base.I32_wrap_i64(n) << 4 & 2032
	K = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	r = base.F64_add(base.F64_mul(base.F64_mul(i, i), base.F64_add(base.F64_mul(d, G), H)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(d, I), J)), base.F64_add(K, d)))
	Z = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[130])))
	A = Z + n<<45
	if v != 0 {
		goto i
	}
	L = Fn9429(m, r, A, n)
	a = m.M
	b = L
a:
	if base.F64_ne(c, c) != 0 {
		goto j
	}
	if base.F64_ne(b, b) != 0 {
		goto k
	}
j:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto c
	}
	if base.F64_ne(base.F64_abs(b), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto c
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, S, 16838435)
	a = m.M
	return R
b:
	return z
g:
	if !(969 <= uint32(e)) {
		b = float64(1)
		goto a
	}
	if uint32(e) < 1033 {
		v = 0
		goto h
	}
	if l == -4503599627370496 {
		b = float64(0)
		goto a
	}
	if e == 2047 {
		b = base.F64_add(c, float64(1))
		goto a
	}
	if !(-1 < l) {
		B = Fn9426(m, 0)
		a = m.M
		b = B
		goto a
	}
	C = Fn9427(m, 0)
	a = m.M
	b = C
	goto a
i:
	s = base.F64_reinterpret_i64(A)
	b = base.F64_add(base.F64_mul(s, r), s)
	goto a
k:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, Y, 16838176)
	a = m.M
	z = X
	goto b
c:
	T = 0
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	if k == T {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131]))) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132]))) = V + -1
	f = k
d:
	Fn2386(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = b
	y = f
m:
	return y
l:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		W = Fn4493(m)
		a = m.M
		y = W
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19603868
	x = *(*int32)(unsafe.Add(a, _consts[133]))
	if 1073741823 < x {
		f = h
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = x + 1
	f = h
	goto d
}
func Fn6565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, i, j, w, c, o, x, e, y, z, A, g, B, C, p float64
	var D, E, F, q, d float64
	var r, N, G, O, H, P, k, I, s, f, Q, R, S, l, t, T int32
	var U, n, V, J, h, K, W, X, L int32
	var u int64
	b = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto i
	}
	r = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if G == r {
		H = r
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = O
j:
	if H != 0 {
		L = r
		goto d
	}
i:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = P
	u = base.I64_reinterpret_f64(b)
	k = base.I32_wrap_i64(int64(uint64(u)>>32)) & 2147483647
	if uint32(k) < 1078159482 {
		goto k
	}
	if base.F64_ne(b, b) != 0 {
		q = b
		goto b
	}
	if 0 <= u {
		goto l
	}
	d = float64(-1)
a:
	if base.F64_ne(b, b) != 0 {
		goto m
	}
	if base.F64_ne(d, d) != 0 {
		goto n
	}
m:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto e
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, R, 16838435)
	a = m.M
	return Q
d:
	return L
b:
	d = q
	goto a
f:
	x = base.F64_mul(c, float64(0.5))
	e = base.F64_mul(c, x)
	y = base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	z = base.F64_sub(float64(3), base.F64_mul(y, x))
	A = base.F64_mul(e, base.F64_div(base.F64_sub(y, z), base.F64_sub(float64(6), base.F64_mul(c, z))))
	if f != 0 {
		goto o
	}
	d = base.F64_sub(c, base.F64_sub(base.F64_mul(c, A), e))
	goto a
p:
	if uint32(k) < 1016070144 {
		q = b
		goto b
	}
	c = b
	f = 0
	o = float64(0)
	goto f
c:
	w = base.F64_sub(i, j)
	c = w
	f = s
	o = base.F64_sub(base.F64_sub(i, w), j)
	goto f
g:
	I = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), b)))
	v = base.F64_convert_i32_s(I)
	s = I
	i = base.F64_add(b, base.F64_mul(v, float64(-0.6931471803691238)))
	j = base.F64_mul(v, float64(1.9082149292705877e-10))
	goto c
k:
	if uint32(k) < 1071001155 {
		goto p
	}
	if 1072734897 < uint32(k) {
		goto g
	}
	if u < 0 {
		goto q
	}
	s = 1
	i = base.F64_add(b, float64(-0.6931471803691238))
	j = float64(1.9082149292705877e-10)
	goto c
l:
	if base.F64_gt(b, float64(709.782712893384)) == 0 {
		goto g
	}
	d = base.F64_mul(b, float64(8.98846567431158e+307))
	goto a
q:
	s = -1
	i = base.F64_add(b, float64(0.6931471803691238))
	j = float64(-1.9082149292705877e-10)
	goto c
o:
	g = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(A, o)), o), e)
	switch f + 1 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	C = base.F64_reinterpret_i64(base.I64_extend_i32_u(f+1023) << 52)
	if uint32(f) < 57 {
		goto t
	}
	p = base.F64_add(base.F64_sub(c, g), float64(1))
	if f == 1024 {
		goto u
	}
	D = base.F64_mul(p, C)
v:
	d = base.F64_add(D, float64(-1))
	goto a
s:
	if base.F64_lt(c, float64(-0.25)) == 0 {
		goto w
	}
	d = base.F64_mul(base.F64_sub(g, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
r:
	d = base.F64_add(base.F64_mul(base.F64_sub(c, g), float64(0.5)), float64(-0.5))
	goto a
w:
	B = base.F64_sub(c, g)
	d = base.F64_add(base.F64_add(B, B), float64(1))
	goto a
t:
	E = base.F64_reinterpret_i64(base.I64_extend_i32_u(f^1023) << 52)
	if 19 < uint32(f) {
		goto x
	}
	F = base.F64_add(base.F64_sub(float64(1), E), base.F64_sub(c, g))
y:
	q = base.F64_mul(F, C)
	goto b
u:
	D = base.F64_mul(base.F64_add(p, p), float64(8.98846567431158e+307))
	goto v
x:
	F = base.F64_add(base.F64_sub(c, base.F64_add(g, E)), float64(1))
	goto y
n:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, X, 16838176)
	a = m.M
	L = W
	goto d
e:
	S = 0
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	t = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	if t == S {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132]))) = U + -1
	h = t
h:
	Fn2386(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = d
	K = h
A:
	return K
z:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		V = Fn4493(m)
		a = m.M
		K = V
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19603868
	J = *(*int32)(unsafe.Add(a, _consts[133]))
	if 1073741823 < J {
		h = n
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = J + 1
	h = n
	goto h
}
func Fn6589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, f, g, w, x, h, y, i, z, A, j, B, k, l int32
	var C, n, d, o, p, q, b, e, r, s, c int32
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&1 != 0 {
		v = Fn6614(m, l0, l1)
		a = m.M
		return v
	}
	f = Fn6545(m, l0, l1, 0, 16833647)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
	g = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if h == g {
		i = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = y
c:
	z = Fn4470(m, i, w)
	a = m.M
	if z != 0 {
		goto d
	}
	return 0
a:
	return c
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if j != 0 {
		goto e
	}
	k = 0
f:
	if k == 0 {
		return 0
	}
	l = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	n = C + 88
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if d == l {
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
	q = 0
	b = Fn509(m, l0)
	a = m.M
	if b == q {
		c = q
		goto a
	}
	e = Fn6614(m, b, l1)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		c = e
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		c = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = e
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(j+132)))
	k = base.B2i32(B != 0)
	goto f
}
func Fn6762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, h, e, t, z, X, d, Y, Z, c, A, aa, ab, ac, u, B int32
	var C, j, v, D, E, F, G, ad, ae, b, H, af, ag, i, I, J int32
	var l, w, K, L, N, O, ah, f, s, ai, P, Q, p, n, aj, R int32
	var ak, al, am, an, ao, k, S, ap, T, q, x, o int32
	var r, U, aq, ar, as, at, au, av, aw, ax, g, y, ay, az, aA, aB int64
	var aC, aD, aE, aF, V, aG, aH, aI, aJ int64
	_, _, _ = X, ai, aj
	W = m.G0
	h = W - 64
	m.G0 = h
	e = l0 + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t != 0 {
		goto e
	}
	z = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(z)
	if t != 0 {
		X = Fn5057(m, e, -1, 1)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if Y != 1 {
		goto g
	}
	Z = m.G0
	c = Z - 384
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = 128
	base.MemoryCopy(m, c, ac, u)
	base.MemoryFill(m, c+256, int32(0), u)
	U = r & 127
	B = base.I32_wrap_i64(U)
	if U == 0 {
		goto h
	}
	C = B
i:
	if r != 0 {
		goto j
	}
	j = B
k:
	if j == 0 {
		goto l
	}
	v = j & 127
	if v != 0 {
		goto m
	}
	D = 128
n:
	if j != 0 {
		goto o
	}
	E = v
p:
	base.MemoryCopy(m, c+256, ab+j-E, j)
l:
	F = 1
	G = c + 256
	Fn8830(m, c+128, c, F, aa&F, r, int64(uint64((r-base.I64_extend_i32_u(j))&(r^-1))>>63), G)
	a = m.M
	Fn8841(m, G, 128)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = ax
	if A == 0 {
		goto q
	}
	base.MemoryCopy(m, h, c+256, A)
q:
	Fn8841(m, c+256, 64)
	a = m.M
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	m.G0 = c + 384
	f = ad
r:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ai = base.B2i32(s == 1)
	if s == 1 {
		goto s
	}
	P = s
t:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(P)
	if s == 1 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q&1 == 0 {
		goto d
	}
	p = Q
u:
	if p&2 == 0 {
		goto v
	}
	Fn5157(m, e, 1905, e)
	a = m.M
c:
	if -1 < f {
		goto w
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, al, 16883995)
	a = m.M
	o = ak
a:
	m.G0 = h + 64
	return o
e:
	z = t
	goto f
g:
	g = 0
	ae = m.G0
	b = ae - 192
	m.G0 = b
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int64)(unsafe.Add(a, uint32(d)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(i)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(i)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	V = y & 63
	I = base.I32_wrap_i64(V)
	if V == g {
		goto x
	}
	J = I
y:
	if y != 0 {
		goto z
	}
	l = I
A:
	if l == 0 {
		goto B
	}
	w = l & 63
	if w != 0 {
		goto C
	}
	K = 64
D:
	if l != 0 {
		goto E
	}
	L = w
F:
	base.MemoryCopy(m, b+128, ag+l-L, l)
B:
	N = 1
	O = b + 128
	Fn8817(m, b+64, b, N, af&N, y, O)
	a = m.M
	Fn8841(m, O, 64)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	if H == 0 {
		goto G
	}
	base.MemoryCopy(m, h, b+128, H)
G:
	Fn8841(m, b+128, 32)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	m.G0 = b + 192
	f = ah
	goto r
h:
	C = u
	goto i
j:
	j = C
	goto k
m:
	D = v
	goto n
o:
	E = D
	goto p
x:
	J = 64
	goto y
z:
	l = J
	goto A
C:
	K = w
	goto D
E:
	L = K
	goto F
s:
	P = 0
	goto t
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto d
v:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aj = base.B2i32(n == p&255)
	if n == p&255 {
		goto I
	}
	R = n
J:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(R)
	if n == p&255 {
		goto c
	}
	if n&1 != 0 {
		p = n
		goto u
	}
	goto H
I:
	R = 0
	goto J
w:
	if h == 0 {
		goto K
	}
	if f == 1 {
		am = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		o = am*24 + 19690980
		goto a
	}
K:
	if f == 0 {
		o = 19690960
		goto a
	}
	if !(uint32(f) < 2147483631) {
		an = 0
		ao = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, ao, 16905618)
		a = m.M
		o = an
		goto a
	}
	k = Fn2589(m, f+17)
	a = m.M
	if k == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19575216
	S = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = S + 1
M:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = f
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(k+f+16))) = uint8(ap)
	q = k
N:
	if h == 0 {
		x = q
		goto b
	}
	if f == 0 {
		x = q
		goto b
	}
	base.MemoryCopy(m, q+16, h, f)
	o = q
	goto a
b:
	o = x
	goto a
L:
	T = Fn4493(m)
	a = m.M
	if T != 0 {
		q = T
		goto N
	}
	x = 0
	goto b
}
func Fn6763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, j, e, s, D, ak, d, al, am, c, E, an, ao, ap, t, F int32
	var G, h, u, H, I, J, K, aq, ar, b, L, as, at, g, N, O int32
	var k, v, P, Q, R, S, au, i, r, av, T, U, o, l, aw, V int32
	var ax, p, W, X, ay, w, x, n, az, aA, Y, Z, y, aB, aa, aC int32
	var ab, aD, ac, aE, ad, aF, aG, aH, ae, z, af, A, aI, aJ, ag, aK int32
	var aL, aM, B int32
	var q, ah, aN, aO, aP, aQ, aR, aS, aT, aU, f, C, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, ai, a3, a4, a5, a6 int64
	_, _, _, _, _ = ak, av, aw, az, aI
	aj = m.G0
	j = aj - 64
	m.G0 = j
	e = l0 + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s != 0 {
		goto e
	}
	D = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(D)
	if s != 0 {
		ak = Fn5057(m, e, -1, 1)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if al != 1 {
		goto g
	}
	am = m.G0
	c = am - 384
	m.G0 = c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = 128
	base.MemoryCopy(m, c, ap, t)
	base.MemoryFill(m, c+256, int32(0), t)
	ah = q & 127
	F = base.I32_wrap_i64(ah)
	if ah == 0 {
		goto h
	}
	G = F
i:
	if q != 0 {
		goto j
	}
	h = F
k:
	if h == 0 {
		goto l
	}
	u = h & 127
	if u != 0 {
		goto m
	}
	H = 128
n:
	if h != 0 {
		goto o
	}
	I = u
p:
	base.MemoryCopy(m, c+256, ao+h-I, h)
l:
	J = 1
	K = c + 256
	Fn8830(m, c+128, c, J, an&J, q, int64(uint64((q-base.I64_extend_i32_u(h))&(q^-1))>>63), K)
	a = m.M
	Fn8841(m, K, 128)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = aU
	if E == 0 {
		goto q
	}
	base.MemoryCopy(m, j, c+256, E)
q:
	Fn8841(m, c+256, 64)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	m.G0 = c + 384
	i = aq
r:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	av = base.B2i32(r == 1)
	if r == 1 {
		goto s
	}
	T = r
t:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(T)
	if r == 1 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if U&1 == 0 {
		goto b
	}
	o = U
u:
	if o&2 == 0 {
		goto v
	}
	Fn5157(m, e, 1905, e)
	a = m.M
a:
	if i < 1073741823 {
		goto w
	}
	ax = Fn4493(m)
	a = m.M
	B = ax
c:
	m.G0 = j + 64
	return B
e:
	D = s
	goto f
g:
	f = 0
	ar = m.G0
	b = ar - 192
	m.G0 = b
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int64)(unsafe.Add(a, uint32(d)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	ai = C & 63
	N = base.I32_wrap_i64(ai)
	if ai == f {
		goto x
	}
	O = N
y:
	if C != 0 {
		goto z
	}
	k = N
A:
	if k == 0 {
		goto B
	}
	v = k & 63
	if v != 0 {
		goto C
	}
	P = 64
D:
	if k != 0 {
		goto E
	}
	Q = v
F:
	base.MemoryCopy(m, b+128, at+k-Q, k)
B:
	R = 1
	S = b + 128
	Fn8817(m, b+64, b, R, as&R, C, S)
	a = m.M
	Fn8841(m, S, 64)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	if L == 0 {
		goto G
	}
	base.MemoryCopy(m, j, b+128, L)
G:
	Fn8841(m, b+128, 32)
	a = m.M
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	m.G0 = b + 192
	i = au
	goto r
h:
	G = t
	goto i
j:
	h = G
	goto k
m:
	H = u
	goto n
o:
	I = H
	goto p
x:
	O = 64
	goto y
z:
	k = O
	goto A
C:
	P = v
	goto D
E:
	Q = P
	goto F
s:
	T = 0
	goto t
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto b
v:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aw = base.B2i32(l == o&255)
	if l == o&255 {
		goto I
	}
	V = l
J:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(V)
	if l == o&255 {
		goto a
	}
	if l&1 != 0 {
		o = l
		goto u
	}
	goto H
I:
	V = 0
	goto J
w:
	p = Fn3297(m, i<<1, 127)
	a = m.M
	if p == 0 {
		B = 0
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if W&32 == 0 {
		goto K
	}
	if W&64 != 0 {
		goto L
	}
	X = 28
M:
	w = p + X
N:
	if i < 1 {
		goto d
	}
	if i != 1 {
		goto O
	}
	af = 0
	A = w
P:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[135]))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j+af))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(ag)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, _consts[135]))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ag&15))))
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(aM)
d:
	B = p
	goto c
K:
	ay = *(*int32)(unsafe.Add(a, uint32(p+28)))
	w = ay
	goto N
L:
	X = 20
	goto M
O:
	x = 0
	n = w
Q:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[135]))
	Y = j + x
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	y = 4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(Z)>>(uint(y)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aB)
	aa = 1
	aC = *(*int32)(unsafe.Add(a, _consts[135]))
	ab = 15
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+Z&ab))))
	*(*uint8)(unsafe.Add(a, uint32(n+aa))) = uint8(aD)
	ac = 2
	aE = *(*int32)(unsafe.Add(a, _consts[135]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(Y+aa))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(ad)>>(uint(y)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(n+ac))) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, _consts[135]))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+ad&ab))))
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(aH)
	ae = n + y
	z = x + ac
	if i&2147483646 != z {
		x = z
		n = ae
		goto Q
	}
	if i&1 == 0 {
		goto d
	}
	af = z
	A = ae
	goto P
}
func Fn6775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, j, f, l, n, h, o, B, i, C, p, D, E, F, g, G int32
	var q, d, H, I, r, J, s, t, K, e, b, u, v, w, L, x int32
	var y, z, N, O, c, P, Q, k int32
	_, _ = E, O
	A = m.G0
	j = A - 16
	m.G0 = j
	if l1 == 0 {
		goto c
	}
	if l2 != 3 {
		goto c
	}
	if l3 == 0 {
		h = l1
		goto h
	}
c:
	f = 0
	l = 3
	n = Fn4625(m, l1, l2, f, l3, 19875420, l, l, f, f, j+4)
	a = m.M
	if n == f {
		k = f
		goto d
	}
	h = n
h:
	o = 4
	B = *(*int32)(unsafe.Add(a, uint32(h+o)))
	i = *(*int32)(unsafe.Add(a, uint32(h+8)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	if p == 19619052 {
		goto e
	}
	D = Fn2866(m, p, 19619052)
	a = m.M
	if D != 0 {
		goto e
	}
	E = Fn4492(m)
	a = m.M
	g = 0
i:
	G = m.G0
	q = 16
	d = G - q
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(i+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&q == 0 {
		goto b
	}
	r = Fn3381(m, i)
	a = m.M
	if r == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	s = Fn4724(m, J, r)
	a = m.M
	if s != 0 {
		c = s
		goto a
	}
	t = 12
	K = *(*int32)(unsafe.Add(a, uint32(g+t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	e = 0
	b = Fn920(m, K, d+t, -2147483647, e)
	a = m.M
	if b == e {
		c = e
		goto a
	}
	u = Fn3381(m, b)
	a = m.M
	if u != 0 {
		goto j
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
	Fn2323(m, b)
	a = m.M
	c = e
a:
	m.G0 = d + 16
	if c != 0 {
		goto k
	}
	k = 0
d:
	m.G0 = j + 16
	return k
k:
	P = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l0, C, B)
	a = m.M
	k = Q
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = F
	goto i
f:
	c = 0
	goto a
b:
	N = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	O = Fn4454(m, N, 16956931, d)
	a = m.M
	goto f
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	x = Fn4724(m, L, u)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	if x != 0 {
		c = x
		goto a
	}
	goto b
	goto b
}
func Fn6776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 112
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4626(m, 16981215, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 112
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 68
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 24
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, A, 16880272)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8842(m, b, P, Q, R, S)
	a = m.M
	Fn519(m, b+24)
	a = m.M
	Fn519(m, b+68)
	a = m.M
	r = 16
	if b != 0 {
	}
	c = Fn2589(m, 33)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = s + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn517(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, C, 16928316)
		a = m.M
		goto d
	}
	o = -1
	D = Fn524(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[56]))
		Fn4467(m, F, 16863129)
		a = m.M
		Fn519(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, I, 16880272)
	a = m.M
a:
	Fn519(m, f)
	a = m.M
	goto d
m:
	J = Fn517(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, K, 16928316)
		a = m.M
		goto a
	}
	p = 0
	L = Fn524(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, O, 16863129)
	a = m.M
	Fn519(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4493(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 112
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4626(m, 16983029, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 112
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 68
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 24
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, A, 16880272)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8843(m, b, P, Q, R, S)
	a = m.M
	Fn519(m, b+24)
	a = m.M
	Fn519(m, b+68)
	a = m.M
	r = 20
	if b != 0 {
	}
	c = Fn2589(m, 37)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = s + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+36))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn517(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, C, 16928316)
		a = m.M
		goto d
	}
	o = -1
	D = Fn524(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[56]))
		Fn4467(m, F, 16863129)
		a = m.M
		Fn519(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, I, 16880272)
	a = m.M
a:
	Fn519(m, f)
	a = m.M
	goto d
m:
	J = Fn517(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, K, 16928316)
		a = m.M
		goto a
	}
	p = 0
	L = Fn524(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, O, 16863129)
	a = m.M
	Fn519(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4493(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 128
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4626(m, 16981839, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 128
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 84
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 40
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, A, 16880272)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8844(m, b, P, Q, R, S)
	a = m.M
	Fn519(m, b+40)
	a = m.M
	Fn519(m, b+84)
	a = m.M
	r = 28
	if b != 0 {
	}
	c = Fn2589(m, 45)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = s + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+44))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn517(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, C, 16928316)
		a = m.M
		goto d
	}
	o = -1
	D = Fn524(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[56]))
		Fn4467(m, F, 16863129)
		a = m.M
		Fn519(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, I, 16880272)
	a = m.M
a:
	Fn519(m, f)
	a = m.M
	goto d
m:
	J = Fn517(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, K, 16928316)
		a = m.M
		goto a
	}
	p = 0
	L = Fn524(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, O, 16863129)
	a = m.M
	Fn519(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4493(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 128
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4626(m, 16980858, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 128
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 84
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 40
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, A, 16880272)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8845(m, b, P, Q, R, S)
	a = m.M
	Fn519(m, b+40)
	a = m.M
	Fn519(m, b+84)
	a = m.M
	r = 32
	if b != 0 {
	}
	c = Fn2589(m, 49)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = s + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+48))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn517(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, C, 16928316)
		a = m.M
		goto d
	}
	o = -1
	D = Fn524(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[56]))
		Fn4467(m, F, 16863129)
		a = m.M
		Fn519(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, I, 16880272)
	a = m.M
a:
	Fn519(m, f)
	a = m.M
	goto d
m:
	J = Fn517(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, K, 16928316)
		a = m.M
		goto a
	}
	p = 0
	L = Fn524(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, O, 16863129)
	a = m.M
	Fn519(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4493(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 144
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4626(m, 16981636, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 144
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 100
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 56
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, A, 16880272)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn8846(m, b, P, Q, R, S)
	a = m.M
	Fn519(m, b+56)
	a = m.M
	Fn519(m, b+100)
	a = m.M
	r = 48
	if b != 0 {
	}
	c = Fn2589(m, 65)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = s + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+64))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn517(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, C, 16928316)
		a = m.M
		goto d
	}
	o = -1
	D = Fn524(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[56]))
		Fn4467(m, F, 16863129)
		a = m.M
		Fn519(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, I, 16880272)
	a = m.M
a:
	Fn519(m, f)
	a = m.M
	goto d
m:
	J = Fn517(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, K, 16928316)
		a = m.M
		goto a
	}
	p = 0
	L = Fn524(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, O, 16863129)
	a = m.M
	Fn519(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4493(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 160
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4626(m, 16982702, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 160
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 116
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 72
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, A, 16880272)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8847(m, b, P, Q, R, S)
	a = m.M
	Fn519(m, b+72)
	a = m.M
	Fn519(m, b+116)
	a = m.M
	r = 64
	if b != 0 {
	}
	c = Fn2589(m, 81)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = s + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+80))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn517(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, C, 16928316)
		a = m.M
		goto d
	}
	o = -1
	D = Fn524(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[56]))
		Fn4467(m, F, 16863129)
		a = m.M
		Fn519(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, I, 16880272)
	a = m.M
a:
	Fn519(m, f)
	a = m.M
	goto d
m:
	J = Fn517(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, K, 16928316)
		a = m.M
		goto a
	}
	p = 0
	L = Fn524(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, O, 16863129)
	a = m.M
	Fn519(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4493(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 128
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4626(m, 16981854, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 128
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 84
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 40
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, A, 16880272)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8848(m, b, P, Q, R, S)
	a = m.M
	Fn519(m, b+40)
	a = m.M
	Fn519(m, b+84)
	a = m.M
	r = 28
	if b != 0 {
	}
	c = Fn2589(m, 45)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = s + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+44))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn517(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, C, 16928316)
		a = m.M
		goto d
	}
	o = -1
	D = Fn524(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[56]))
		Fn4467(m, F, 16863129)
		a = m.M
		Fn519(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, I, 16880272)
	a = m.M
a:
	Fn519(m, f)
	a = m.M
	goto d
m:
	J = Fn517(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, K, 16928316)
		a = m.M
		goto a
	}
	p = 0
	L = Fn524(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, O, 16863129)
	a = m.M
	Fn519(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4493(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 128
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4626(m, 16980889, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 128
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 84
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 40
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, A, 16880272)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8849(m, b, P, Q, R, S)
	a = m.M
	Fn519(m, b+40)
	a = m.M
	Fn519(m, b+84)
	a = m.M
	r = 32
	if b != 0 {
	}
	c = Fn2589(m, 49)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = s + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+48))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn517(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, C, 16928316)
		a = m.M
		goto d
	}
	o = -1
	D = Fn524(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[56]))
		Fn4467(m, F, 16863129)
		a = m.M
		Fn519(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, I, 16880272)
	a = m.M
a:
	Fn519(m, f)
	a = m.M
	goto d
m:
	J = Fn517(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, K, 16928316)
		a = m.M
		goto a
	}
	p = 0
	L = Fn524(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, O, 16863129)
	a = m.M
	Fn519(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4493(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 144
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4626(m, 16981651, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 144
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 100
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 56
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, A, 16880272)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn8850(m, b, P, Q, R, S)
	a = m.M
	Fn519(m, b+56)
	a = m.M
	Fn519(m, b+100)
	a = m.M
	r = 48
	if b != 0 {
	}
	c = Fn2589(m, 65)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = s + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+64))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn517(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, C, 16928316)
		a = m.M
		goto d
	}
	o = -1
	D = Fn524(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[56]))
		Fn4467(m, F, 16863129)
		a = m.M
		Fn519(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, I, 16880272)
	a = m.M
a:
	Fn519(m, f)
	a = m.M
	goto d
m:
	J = Fn517(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, K, 16928316)
		a = m.M
		goto a
	}
	p = 0
	L = Fn524(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, O, 16863129)
	a = m.M
	Fn519(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4493(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 160
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4626(m, 16982717, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 160
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 116
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 72
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, A, 16880272)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8851(m, b, P, Q, R, S)
	a = m.M
	Fn519(m, b+72)
	a = m.M
	Fn519(m, b+116)
	a = m.M
	r = 64
	if b != 0 {
	}
	c = Fn2589(m, 81)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = s + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+80))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn517(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, C, 16928316)
		a = m.M
		goto d
	}
	o = -1
	D = Fn524(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[56]))
		Fn4467(m, F, 16863129)
		a = m.M
		Fn519(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, I, 16880272)
	a = m.M
a:
	Fn519(m, f)
	a = m.M
	goto d
m:
	J = Fn517(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, K, 16928316)
		a = m.M
		goto a
	}
	p = 0
	L = Fn524(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, O, 16863129)
	a = m.M
	Fn519(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4493(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 128
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4626(m, 16982572, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 128
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 84
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 40
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, A, 16880272)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8852(m, b, P, Q, R, S)
	a = m.M
	Fn519(m, b+40)
	a = m.M
	Fn519(m, b+84)
	a = m.M
	r = 32
	if b != 0 {
	}
	c = Fn2589(m, 49)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = s + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+48))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn517(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, C, 16928316)
		a = m.M
		goto d
	}
	o = -1
	D = Fn524(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[56]))
		Fn4467(m, F, 16863129)
		a = m.M
		Fn519(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, I, 16880272)
	a = m.M
a:
	Fn519(m, f)
	a = m.M
	goto d
m:
	J = Fn517(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, K, 16928316)
		a = m.M
		goto a
	}
	p = 0
	L = Fn524(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, O, 16863129)
	a = m.M
	Fn519(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4493(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 160
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4626(m, 16982591, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 160
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 116
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 72
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, A, 16880272)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8853(m, b, P, Q, R, S)
	a = m.M
	Fn519(m, b+72)
	a = m.M
	Fn519(m, b+116)
	a = m.M
	r = 64
	if b != 0 {
	}
	c = Fn2589(m, 81)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = s + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+80))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn517(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, C, 16928316)
		a = m.M
		goto d
	}
	o = -1
	D = Fn524(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[56]))
		Fn4467(m, F, 16863129)
		a = m.M
		Fn519(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, I, 16880272)
	a = m.M
a:
	Fn519(m, f)
	a = m.M
	goto d
m:
	J = Fn517(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, K, 16928316)
		a = m.M
		goto a
	}
	p = 0
	L = Fn524(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4467(m, O, 16863129)
	a = m.M
	Fn519(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4493(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6806(m *base.Module, l0 int32) {
	a := m.M
	var d, h, e, i, j, k, c, o, b, f, p, q, g, r, s, t int32
	var u, v, w, x, y, l, n int32
	_, _ = v, x
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
a:
	k = l0 + 36
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
		goto c
	}
	o = m.G0
	b = o - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 14 <= uint32(p) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn9580(m, r)
	a = m.M
	Fn9580(m, f)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 14 <= uint32(s) {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn9580(m, t)
	a = m.M
	Fn9580(m, g)
	a = m.M
	Fn9580(m, q)
	a = m.M
	Fn9580(m, c)
	a = m.M
	m.G0 = b + 32
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(d+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1152
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938287
	w = *(*int32)(unsafe.Add(a, _consts[55]))
	x = Fn9489(m, w, 17033876, b)
	a = m.M
	Fn9315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16938287
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	v = Fn9489(m, u, 17033876, b+16)
	a = m.M
	Fn9315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, h, ae, i, af, j, ag, y, k, ah, q, d, z, A, B, C int32
	var r, D, E, F, s, G, H, ai, f, I, J, b, l, t, aj, c int32
	var u, ak, al, am, K, L, e, an, N, O, ao, P, ap, Q, R, aq int32
	var S, T, U, ar, g, V, W, X, n, o, v, Y, w, as, at, au int32
	var Z, aa, av, x, ab, ac, aw, p int32
	_ = aq
	ad = m.G0
	h = ad - 16
	m.G0 = h
	if l1 != 0 {
		goto k
	}
	b = 19619644
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if l == 0 {
		p = b
		goto c
	}
	t = h + 12
	aj = m.G0
	c = aj - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if u == 19614240 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if ak&536870912 != 0 {
		goto d
	}
	al = Fn2866(m, u, 19614240)
	a = m.M
	if al != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	v = -1
g:
	m.G0 = c + 16
	if v != 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	w = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if as&32 != 0 {
		goto n
	}
	if w == 19614240 {
		goto o
	}
	at = Fn2866(m, w, 19614240)
	a = m.M
	if at == 0 {
		goto p
	}
o:
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, au, 16789825)
	a = m.M
	x = -1
h:
	if x == 0 {
		p = b
		goto c
	}
m:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = aw
c:
	m.G0 = h + 16
	return p
k:
	if l1&3 == 0 {
		d = l1
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ae != 0 {
		goto q
	}
	I = l1 - l1
r:
	J = Fn3308(m, l1, I, 0, 16795051, 0)
	a = m.M
	if J != 0 {
		b = J
		goto l
	}
	p = 0
	goto c
b:
	I = f - l1
	goto r
a:
	z = d + -5
	A = d + -4
s:
	B = 4
	C = z + B
	r = A + B
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = r
		goto s
	}
	F = C
	s = r
t:
	G = 1
	H = F + G
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ai != 0 {
		F = H
		s = s + G
		goto t
	}
	f = H
	goto b
q:
	i = l1 + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if af == 0 {
		f = i
		goto b
	}
	j = l1 + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ag == 0 {
		f = j
		goto b
	}
	y = 3
	k = l1 + y
	if k&y == 0 {
		d = k
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ah == 0 {
		f = k
		goto b
	}
	q = l1 + 4
	if q&3 != 0 {
		f = q
		goto b
	}
	d = q
	goto a
d:
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if am != 19646544 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if K != -1 {
		U = K
		goto j
	}
u:
	L = Fn2347(m, b)
	a = m.M
	if L != -1 {
		U = L
		goto j
	}
	e = Fn4477(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	if an == N {
		goto v
	}
	Fn4456(m, e)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	v = -1
	goto g
j:
	ar = Fn1934(m, l, b, U, c+12)
	a = m.M
	if ar != -3 {
		goto w
	}
	n = 0
	o = -1
f:
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	v = o
	goto g
v:
	O = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if O != 19614240 {
		goto x
	}
	Q = 17017318
	R = N
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	aq = Fn4454(m, R, Q, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
	goto e
x:
	ao = Fn2866(m, O, 19614240)
	a = m.M
	if ao != 0 {
		goto z
	}
	P = 17017359
A:
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = P
	R = ap
	goto y
z:
	P = 17017318
	goto A
w:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		V = 0
		n = V
		o = V
		goto f
	}
	W = 1
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		n = g
		o = W
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
	n = g
	o = W
	goto f
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
B:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 1
C:
	av = Fn1946(m, Y, b, b)
	a = m.M
	x = av
	goto h
p:
	Fn4503(m, 16937485, 2799)
	a = m.M
	x = -1
	goto h
}
func Fn6883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, c, d, n, f, g, o, h, i, j, k, b int32
	e = 0
	l = *(*int32)(unsafe.Add(a, _consts[136]))
	if l == e {
		goto b
	}
	c = e
	d = 19876064
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	f = *(*int32)(unsafe.Add(a, uint32(n+c)))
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
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o != 0 {
		c = c + 4
		d = d + 32
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h == 0 {
		goto e
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 0 {
		goto f
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
f:
	b = 0
a:
	return b
}
func Fn7007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, f, p, g, h, q, i, r, s, t, u, c, v, d, j int32
	var k, b, l, n int32
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	f = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if f == e {
		g = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+4)))
	g = p
c:
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = 60
	r = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	s = *(*int32)(unsafe.Add(a, uint32(r+i)))
	if q != s {
		goto d
	}
	t = Fn6945(m, h)
	a = m.M
	b = t
b:
	if b == 0 {
		goto a
	}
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
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if u == 0 {
		goto a
	}
	c = Fn7022(m, l0, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	d = Fn903(m, v, c)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		b = d
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		b = d
		goto b
	}
	Fn2323(m, c)
	a = m.M
	b = d
	goto b
}
func Fn7013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, x, b, k, l, n, o, y, e, z, f, A, p, q, g, r int32
	var s, B, h, C, t, D, E, F, G, c, u, H, i, v, I, J int32
	var K, w int32
	var d int64
	_, _ = G, J
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, j)
	a = m.M
	if b == j {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b+56))) = k
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b+48))) = d
	*(*int64)(unsafe.Add(a, uint32(b+40))) = d
	*(*int64)(unsafe.Add(a, uint32(b+32))) = d
	*(*int64)(unsafe.Add(a, uint32(b+24))) = d
	l = 16
	*(*int64)(unsafe.Add(a, uint32(b+l))) = d
	*(*int64)(unsafe.Add(a, uint32(b+8))) = d
	n = b + 64
	o = 19879096
	y = m.G0
	e = y - l
	m.G0 = e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if z&2 == k {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if f == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if A == o {
		c = f
		goto b
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	q = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if q < 2 {
		goto a
	}
	g = p + 20
	r = q + -1
g:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s+85))))
	if B&2 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(s+448)))
	if h == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if C == o {
		c = h
		goto b
	}
c:
	t = r + -1
	if t != 0 {
		g = g + 4
		r = t
		goto g
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = Fn4454(m, F, 16899538, e)
	a = m.M
	c = E
b:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	i = H
h:
	v = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if v == 19619052 {
		goto d
	}
	I = Fn2866(m, v, 19619052)
	a = m.M
	if I != 0 {
		goto d
	}
	J = Fn4492(m)
	a = m.M
	w = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = w
e:
	return b
d:
	K = *(*int32)(unsafe.Add(a, uint32(i+12)))
	w = K
	goto i
}
func Fn7106(m *base.Module, l0 int32, l1 int32) int32 {
	i := m.M
	var j, f, a, g, b, k, c, d, l, e, n, o, p, h int32
	j = 65533
	if 65535 < uint32(l1) {
		h = j
		goto b
	}
	f = l0<<16 | l1
	a = 23
	g = 0
	b = 46
d:
	k = *(*int32)(unsafe.Add(i, uint32(a<<3)+uint32(_consts[137])))
	if uint32(k) <= uint32(f) {
		goto e
	}
	if base.B2i32(b == a) == 0 {
		c = a
		d = g
		goto c
	}
	e = b
a:
	n = e << 3
	o = *(*int32)(unsafe.Add(i, uint32(n)+uint32(_consts[137])))
	if f != o {
		h = j
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(i, uint32(n)+uint32(_consts[138]))))
	h = p
b:
	return h & 65535
f:
	e = l
	goto a
c:
	l = (c + d) >> 1
	if d != c {
		a = l
		g = d
		b = c
		goto d
	}
	goto f
e:
	if uint32(f) <= uint32(k) {
		e = a
		goto a
	}
	if g == a {
		e = a
		goto a
	}
	c = b
	d = a
	goto c
}
func Fn7165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, v, b, w, x, y, z, A, B, C, c, D, k, l, n, o int32
	var E, g, h, p, F, d, q, r, G, s, e, H, i, I, t, J int32
	var u, K, j int32
	if uint32(l2) < 2 {
		goto f
	}
	f = 0
	v = Fn4626(m, 16932780, l2, f, 1)
	a = m.M
	if v == f {
		j = f
		goto b
	}
f:
	if l2 < 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 19619644 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&1 != 0 {
		goto g
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, z, 16845967)
	a = m.M
	return y
b:
	return j
c:
	i = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if t == i {
		u = i
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = J
h:
	if u != 0 {
		j = i
		goto b
	}
	K = Fn7166(m, l0, 16932780, -1)
	a = m.M
	j = K
	goto b
g:
	if b != 0 {
		goto i
	}
	Fn4503(m, 16937622, 714)
	a = m.M
d:
	s = -1
j:
	e = s
e:
	if e == -1 {
		goto c
	}
	H = Fn7166(m, l0, 16932780, e)
	a = m.M
	return H
i:
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&1 == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, C, 16928100)
		a = m.M
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(c)) {
		D = *(*int32)(unsafe.Add(a, uint32(b+12)))
		e = D * (1 - c&3)
		goto e
	}
	k = 3
	l = int32(uint32(c) >> (uint(k) % 32))
	n = c & k
	o = l<<2 + b
	E = *(*int32)(unsafe.Add(a, uint32(o+8)))
	g = E
	h = o + 4
	p = l + -1
k:
	if 3 < uint32(g) {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	d = F | g<<30
	q = p + -1
	if 0 < q {
		g = d
		h = h + -4
		p = q
		goto k
	}
	if d < 0 {
		goto l
	}
	e = d * (1 - n)
	goto e
a:
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, G, 16800745)
	a = m.M
	goto d
l:
	if uint32(n) < 2 {
		goto a
	}
	r = -2147483648
	if d == r {
		s = r
		goto j
	}
	goto a
	goto a
}
func Fn7167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, v, b, w, x, y, z, A, B, C, c, D, k, l, n, o int32
	var E, g, h, p, F, d, q, r, G, s, e, H, i, I, t, J int32
	var u, K, j int32
	if uint32(l2) < 2 {
		goto f
	}
	f = 0
	v = Fn4626(m, 16896780, l2, f, 1)
	a = m.M
	if v == f {
		j = f
		goto b
	}
f:
	if l2 < 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 19619644 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&1 != 0 {
		goto g
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, z, 16845967)
	a = m.M
	return y
b:
	return j
c:
	i = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if t == i {
		u = i
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = J
h:
	if u != 0 {
		j = i
		goto b
	}
	K = Fn7166(m, l0, 16896780, -1)
	a = m.M
	j = K
	goto b
g:
	if b != 0 {
		goto i
	}
	Fn4503(m, 16937622, 714)
	a = m.M
d:
	s = -1
j:
	e = s
e:
	if e == -1 {
		goto c
	}
	H = Fn7166(m, l0, 16896780, e)
	a = m.M
	return H
i:
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&1 == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, C, 16928100)
		a = m.M
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(c)) {
		D = *(*int32)(unsafe.Add(a, uint32(b+12)))
		e = D * (1 - c&3)
		goto e
	}
	k = 3
	l = int32(uint32(c) >> (uint(k) % 32))
	n = c & k
	o = l<<2 + b
	E = *(*int32)(unsafe.Add(a, uint32(o+8)))
	g = E
	h = o + 4
	p = l + -1
k:
	if 3 < uint32(g) {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	d = F | g<<30
	q = p + -1
	if 0 < q {
		g = d
		h = h + -4
		p = q
		goto k
	}
	if d < 0 {
		goto l
	}
	e = d * (1 - n)
	goto e
a:
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, G, 16800745)
	a = m.M
	goto d
l:
	if uint32(n) < 2 {
		goto a
	}
	r = -2147483648
	if d == r {
		s = r
		goto j
	}
	goto a
	goto a
}
func Fn7254(m *base.Module, l0 int32) {
	a := m.M
	var j, e, r, f, g, s, c, t, u, b, d, k, l, h, n, o int32
	var i, p, q int32
	j = 16967203
	e = 16797582
	if l0 == 0 {
		c = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 19576388 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 0 {
		c = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g == 0 {
		goto g
	}
	s = Fn9534(m, j, g)
	a = m.M
	if s != 0 {
		goto b
	}
	b = f
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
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
c:
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	if o != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto f
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	Fn2582(m, b)
	a = m.M
	return
a:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, u, c)
	a = m.M
	b = t
	goto d
b:
	c = 16898171
	goto a
g:
	if j == g {
		b = f
		goto d
	}
	goto b
	goto b
}
func Fn7262(m *base.Module, l0 int32) {
	a := m.M
	var E, F, b, G, l, H, I, n, o, J, h, p, d, K, q, e int32
	var i, r, s, c, t, u, f, v, L, N, w, O, x, P, Q, y int32
	var j, z, R, k, A, S, T, B, g, C, D int32
	E = 0
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	l = G + 88
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if I == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	n = 16
	o = b + n
	J = m.G0
	h = J - n
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	p = *(*int32)(unsafe.Add(a, _consts[139]))
	d = Fn3324(m, 16961553, o)
	a = m.M
	if d != 0 {
		goto e
	}
	f = -1
a:
	m.G0 = h + 16
	if f == 0 {
		goto f
	}
	v = 0
	L = *(*int32)(unsafe.Add(a, _consts[140]))
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if w == v {
		x = v
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = O
g:
	P = Fn4470(m, x, L)
	a = m.M
	if P != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		Q = m.G0
		y = 16
		j = Q - y
		m.G0 = j
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
		Fn4472(m, 16959877, b, 0)
		a = m.M
		m.G0 = j + y
	}
f:
	z = l0 + 8
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = -1
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, k)
	a = m.M
	Fn9293(m)
	a = m.M
	A = Fn9197(m, R)
	a = m.M
	if A != 0 {
		goto h
	}
i:
	if k != 0 {
		goto j
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	B = T + 88
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = H
	if g == S {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
b:
	m.G0 = b + 32
	return
e:
	K = *(*int32)(unsafe.Add(a, _consts[28]))
	if p != 0 {
		goto k
	}
	q = K
l:
	e = Fn3700(m, d, q, 1, l0, 0)
	a = m.M
	if e != 0 {
		goto m
	}
	c = -1
c:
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
	Fn2323(m, d)
	a = m.M
	f = c
	goto a
m:
	i = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		c = i
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		c = i
		goto c
	}
	Fn2323(m, e)
	a = m.M
	c = i
	goto c
k:
	q = p
	goto l
h:
	*(*int32)(unsafe.Add(a, _consts[113])) = A
	goto i
j:
	Fn5299(m, k)
	a = m.M
	goto d
}
func Fn7264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, c, u, h, v, w, d, i, j, k, l, x, y, f, z int32
	var A, B, C, D, E, n, F, o, G, e, p, q, r, H, I, g int32
	var s int32
	_ = A
	t = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, _consts[141]))
	if u == t {
	} else {
		h = 8
		v = *(*int32)(unsafe.Add(a, uint32(l0+h)))
		w = m.G0
		d = w - 16
		m.G0 = d
		i = -1
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
		j = 0
		k = Fn9228(m, v, j, d+12)
		a = m.M
		if k == j {
			if b == 0 {
			} else {
				if c == 0 {
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(c)))
					if l == 0 {
					} else {
						base.MemoryFill(m, b, int32(0), l)
					}
					*(*int32)(unsafe.Add(a, uint32(c))) = 16
					x = 0
					*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(x)
				}
			}
			y = *(*int32)(unsafe.Add(a, uint32(d)+12))
			f = y
		} else {
			*(*int32)(unsafe.Add(a, _consts[113])) = k
			f = i
		}
		m.G0 = d + 16
		*(*int32)(unsafe.Add(a, uint32(l1+h))) = f
		if f != -1 {
		} else {
			z = *(*int32)(unsafe.Add(a, _consts[141]))
			if z != -1 {
			} else {
				A = 0
				B = *(*int32)(unsafe.Add(a, _consts[113]))
				*(*int32)(unsafe.Add(a, _consts[141])) = base.B2i32(B != 52)
			}
		}
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[141]))
	if D == C {
		n = 8
		F = *(*int32)(unsafe.Add(a, uint32(l0+n)))
		o = 0
		G = m.G0
		e = G - 16
		m.G0 = e
		p = -1
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
		q = Fn9228(m, F, o, e+12)
		a = m.M
		if q == o {
			if b == 0 {
			} else {
				if c == 0 {
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(c)))
					if r == 0 {
					} else {
						base.MemoryFill(m, b, int32(0), r)
					}
					*(*int32)(unsafe.Add(a, uint32(c))) = 16
					H = 0
					*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(H)
				}
			}
			I = *(*int32)(unsafe.Add(a, uint32(e)+12))
			g = I
		} else {
			*(*int32)(unsafe.Add(a, _consts[113])) = q
			g = p
		}
		m.G0 = e + 16
		*(*int32)(unsafe.Add(a, uint32(l1+n))) = g
		s = g
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		s = E
	}
	return int32(uint32(s^-1) >> 31)
}
func Fn7277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, g, j, z, e, k, h, A, l, b, n, o, p, B, f int32
	var q, i, C, r, d, s, D, E, t int32
	var u, v, w, x int64
	_ = E
	y = m.G0
	c = y - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, g)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	z = m.G0
	e = z - 32
	m.G0 = e
	switch int32(2) {
	case 0:
		b = 3
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	case 6, 7, 8:
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = 28
c:
	b = -1
a:
	m.G0 = e + 32
	if b == -1 {
		goto e
	}
	if l1 != 0 {
		goto k
	}
	n = 4
l:
	o = b&-5 | n
	if o == b {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	B = m.G0
	f = B - 32
	m.G0 = f
	switch int32(3) {
	case 0:
		d = 4
		goto b
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	default:
	case 6, 7, 8:
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = 28
d:
	d = -1
b:
	m.G0 = f + 32
	if d == -1 {
		goto e
	}
m:
	if g != 0 {
		goto r
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 32
	return t
e:
	if g != 0 {
		goto s
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[113])) = 58
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + 20
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	l = Fn9200(m, j, A&4095)
	a = m.M
	if l != 0 {
		goto t
	}
	b = 0
	goto a
h:
	k = Fn9199(m, j, e+8)
	a = m.M
	if k == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = k
	goto c
g:
	b = 0
	goto a
u:
	u = *(*int64)(unsafe.Add(a, uint32(e)+16))
	v = u & 64
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if u&16386 == 0 {
		goto v
	}
	if v == 0 {
		goto w
	}
	b = h | 335544320
	goto a
v:
	if v == 0 {
		goto x
	}
	b = h | 268435456
	goto a
w:
	b = h | 67108864
	goto a
x:
	b = h | 134217728
	goto a
t:
	*(*int32)(unsafe.Add(a, _consts[113])) = l
	goto c
k:
	n = 0
	goto l
q:
	*(*int32)(unsafe.Add(a, _consts[113])) = 58
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c + 4
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	r = Fn9200(m, p, C&4095)
	a = m.M
	if r != 0 {
		goto y
	}
	d = 0
	goto b
o:
	q = Fn9199(m, p, f+8)
	a = m.M
	if q == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = q
	goto d
n:
	d = 0
	goto b
z:
	w = *(*int64)(unsafe.Add(a, uint32(f)+16))
	x = w & 64
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if w&16386 == 0 {
		goto A
	}
	if x == 0 {
		goto B
	}
	d = i | 335544320
	goto b
A:
	if x == 0 {
		goto C
	}
	d = i | 268435456
	goto b
B:
	d = i | 67108864
	goto b
C:
	d = i | 134217728
	goto b
y:
	*(*int32)(unsafe.Add(a, _consts[113])) = r
	goto d
D:
	t = 0
	goto f
r:
	Fn5299(m, g)
	a = m.M
	goto D
E:
	s = 0
	D = *(*int32)(unsafe.Add(a, _consts[142]))
	E = Fn4495(m, D, s, s)
	a = m.M
	t = -1
	goto f
s:
	Fn5299(m, g)
	a = m.M
	goto E
}
func Fn7279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, t, u, g, h, v, b, i, w, j, d, k, l, x int32
	var y, z, A, n, o, e int32
	var p, q, f int64
	_ = A
	r = m.G0
	c = r - 16
	m.G0 = c
	if l1 != 19619644 {
		goto c
	}
	p = base.I64_extend_i32_s(int32(-1)) * 1000000000
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	f = p
d:
	g = 32
	*(*int64)(unsafe.Add(a, uint32(l0+g))) = f
	h = 0
	v = m.G0
	b = v - g
	m.G0 = b
	i = Fn4657(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	j = -1
	d = Fn9165(m, w, 3, b+16)
	a = m.M
	if d == j {
		goto a
	}
	if base.I32_wrap_i64(int64(uint64(f)>>63)) != 0 {
		goto e
	}
	k = 4
f:
	l = d&-5 | k
	if l == d {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	y = Fn9165(m, x, 4, b)
	a = m.M
	if y == -1 {
		goto a
	}
g:
	Fn4658(m, i)
	a = m.M
	n = 0
h:
	m.G0 = b + 32
	if n == -1 {
		goto i
	}
	o = 19619644
j:
	e = o
b:
	m.G0 = c + 16
	return e
c:
	s = Fn5436(m, c+8, l1, 3, 1000000000)
	a = m.M
	if s < 0 {
		e = 0
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if -1 < q {
		f = q
		goto d
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, u, 16906685)
	a = m.M
	e = t
	goto b
a:
	Fn4658(m, i)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[142]))
	A = Fn4497(m, z)
	a = m.M
	n = j
	goto h
e:
	k = 0
	goto f
i:
	o = h
	goto j
}
func Fn7334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var o, e, f, p, c, d, g, h, a, i, j, k, q, l, r, n int32
	o = m.G0
	e = o - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(b, uint32(l1+8)))
	if l2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2+8)))
	g = l1 + 16
	h = p
a:
	a = 0
	i = Fn4625(m, g, f, l2, a, 19888332, a, a, a, a, e+12)
	b = m.M
	if i != 0 {
		j = i
		k = h
		goto b
	}
	n = -1
d:
	m.G0 = e + 16
	return n
b:
	if f == 0-k {
		l = 19619644
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(j)))
	l = q
e:
	r = Fn7335(m, l0, l)
	b = m.M
	n = r
	goto d
c:
	c = 0
	d = l1 + 16
	if d == c {
		g = d
		h = c
		goto a
	}
	if f == 0 {
		j = d
		k = c
		goto b
	}
	g = d
	h = c
	goto a
}
func Fn7350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, l, n, d, e, f, o, p, c int32
	_ = k
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if l != 0 {
			d = 0
			e = Fn2345(m, l1)
			a = m.M
			if d <= e {
				f = l0 + 58
				o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				p = o&253 | e<<1&2
				*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(p)
				c = d
			} else {
				c = -1
			}
		} else {
			n = *(*int32)(unsafe.Add(a, _consts[32]))
			Fn4467(m, n, 16997917)
			a = m.M
			c = -1
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		i = *(*int32)(unsafe.Add(a, uint32(h+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		j = *(*int32)(unsafe.Add(a, _consts[20]))
		k = Fn4454(m, j, 16926168, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn7359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, k, l, n, o, f, g, e, b, h, i, c int32
	_ = o
	j = m.G0
	d = j - 16
	m.G0 = d
	if l1 != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
		}
		g = l0 + 40
		e = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = l1
		b = 0
		if e == b {
			c = b
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < h {
				c = b
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = i
				if i != 0 {
					c = b
				} else {
					Fn2323(m, e)
					a = m.M
					c = b
				}
			}
		}
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		l = *(*int32)(unsafe.Add(a, uint32(k+12)))
		*(*int32)(unsafe.Add(a, uint32(d))) = l
		n = *(*int32)(unsafe.Add(a, _consts[20]))
		o = Fn4454(m, n, 16926314, d)
		a = m.M
		c = -1
	}
	m.G0 = d + 16
	return c
}
func Fn7361(m *base.Module, l0 int32) {
	a := m.M
	var H, j, g, k, h, I, l, n, J, K, L, o, N, O, p, i int32
	var q, r, s, b, P, t, c, u, v, w, d, x, y, z, e, A int32
	var B, C, f, D, E, Q, F, G int32
	_ = P
	H = Fn2331(m, l0)
	a = m.M
	if H < 0 {
	} else {
		j = l0 + -8
		g = *(*int32)(unsafe.Add(a, uint32(j)))
		if g == 0 {
		} else {
			k = -4
			h = l0 + k
			I = *(*int32)(unsafe.Add(a, uint32(h)))
			l = I & k
			*(*int32)(unsafe.Add(a, uint32(l))) = g
			n = g + 4
			J = *(*int32)(unsafe.Add(a, uint32(n)))
			*(*int32)(unsafe.Add(a, uint32(n))) = J&3 | l
			K = 0
			*(*int32)(unsafe.Add(a, uint32(j))) = K
			L = *(*int32)(unsafe.Add(a, _consts[10]))
			o = L + 3824
			N = *(*int32)(unsafe.Add(a, uint32(o)))
			*(*int32)(unsafe.Add(a, uint32(o))) = N + -1
			O = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = O & 1
		}
		p = l0 + 80
		i = *(*int32)(unsafe.Add(a, uint32(p)))
		if i == 0 {
		} else {
			q = l0 + 84
			r = *(*int32)(unsafe.Add(a, uint32(q)))
			*(*int32)(unsafe.Add(a, uint32(r))) = i
			*(*int32)(unsafe.Add(a, uint32(i+4))) = r
			s = 0
			*(*int32)(unsafe.Add(a, uint32(p))) = s
			*(*int32)(unsafe.Add(a, uint32(q))) = s
		}
		b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		Fn3649(m, l0)
		a = m.M
		P = Fn7330(m, l0)
		a = m.M
		t = l0 + 68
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
		w = l0 + 76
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
		z = l0 + 72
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
		C = l0 + 64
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
		Q = *(*int32)(unsafe.Add(a, uint32(b+160)))
		m.T0[Q].(func(*base.Module, int32))(m, l0)
		a = m.M
		F = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = G
			if G != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn7399(m *base.Module) {
	a := m.M
	var b, c, l, g, n, o, f, d, p, h, q, r, e, i, j, k int32
	_, _, _, _ = l, o, p, r
	b = *(*int32)(unsafe.Add(a, _consts[143]))
	if b == 0 {
	} else {
		c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		l = base.B2i32(c == 1)
		if c == 1 {
			g = 0
		} else {
			g = c
		}
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
		if c == 1 {
		} else {
			Fn5083(m, b)
			a = m.M
		}
		n = *(*int32)(unsafe.Add(a, _consts[144]))
		o = Fn5057(m, n, -1, 0)
		a = m.M
		f = *(*int32)(unsafe.Add(a, _consts[144]))
		d = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		p = base.B2i32(d == 1)
		if d == 1 {
			h = 0
		} else {
			h = d
		}
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(h)
		if d == 1 {
		} else {
			Fn5083(m, f)
			a = m.M
		}
		q = *(*int32)(unsafe.Add(a, _consts[143]))
		r = Fn5057(m, q, -1, 0)
		a = m.M
		e = *(*int32)(unsafe.Add(a, _consts[145]))
		if e == 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[145])) = 0
			i = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = j
				if j != 0 {
				} else {
					Fn2323(m, e)
					a = m.M
				}
			}
		}
		k = *(*int32)(unsafe.Add(a, _consts[146]))
		if k == 0 {
		} else {
			Fn2582(m, k)
			a = m.M
			*(*int32)(unsafe.Add(a, _consts[146])) = 0
		}
	}
	return
}
func Fn7556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, C, D, E, h, F, G, H, c, l, b, I, d, J, K, L int32
	var N, O, n, P, Q, R, o, S, T, p, U, V, i, W, X, Y int32
	var Z, aa, q, r, s, t, u, ab, ac, e, v, ad, w, ae, x, j int32
	var af, ag, ah, ai, aj, ak, f, y, z, al, am, g, A, B int32
	_ = aa
	if l2 == 2 {
		goto h
	}
	k = 2
	C = Fn4626(m, 16870359, l2, k, k)
	a = m.M
	if C == 0 {
		return 0
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = m.G0
	h = E - 16
	m.G0 = h
	F = Fn1789(m, D, h+12)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G == 0 {
		c = F
		goto i
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, H, 16788227)
	a = m.M
	c = -1
i:
	m.G0 = h + 16
	if c == -1 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, uint32(d+8)))
	K = Fn5362(m)
	a = m.M
	if K == I {
		goto k
	}
	L = Fn5336(m)
	a = m.M
	if J == L {
		goto l
	}
k:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4466(m, d, O, 16841800)
	a = m.M
	e = N
a:
	return e
j:
	v = 0
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if w == v {
		x = v
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = ae
m:
	if x == 0 {
		goto n
	}
	return 0
l:
	n = -65
	if !(uint32(n) < uint32(c+n)) {
		P = 0
		Q = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4466(m, d, Q, 16906531)
		a = m.M
		e = P
		goto a
	}
	R = Fn2373(m, b)
	a = m.M
	if R == 0 {
		goto o
	}
	i = 3500
f:
	W = Fn7546(m, d)
	a = m.M
	if W != 0 {
		u = 0
		goto g
	}
	X = Fn5256(m, c, i)
	a = m.M
	if X != 1915 {
		goto p
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[142]))
	aa = Fn4497(m, Z)
	a = m.M
	e = Y
	goto a
b:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, d, ac, 16797908)
	a = m.M
	e = ab
	goto a
o:
	if b == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if o == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if S != 19610276 {
		goto c
	}
	T = Fn2344(m, b, o, 2)
	a = m.M
	if T == 1 {
		i = 1914
		goto f
	}
c:
	if b == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if p == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if U != 19610276 {
		goto b
	}
	V = Fn2344(m, b, p, 2)
	a = m.M
	if V != 1 {
		goto b
	}
	i = 0
	goto f
g:
	e = u
	goto a
p:
	q = c << 3
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[148])))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 1
q:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[148]))) = b
	if r != 0 {
		goto r
	}
	t = 19619644
s:
	u = t
	goto g
r:
	t = r
	goto s
n:
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	af = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ag = Fn5698(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[147]))
	if base.B2i32(ag == ah) == 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, _consts[91]))
	if af == ai {
		goto u
	}
t:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn3310(m, 16841800)
	a = m.M
	if f == aj {
		goto d
	}
	Fn4458(m, j, ak, f)
	a = m.M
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
	return 0
u:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn3310(m, 16906531)
	a = m.M
	if g == al {
		goto e
	}
	Fn4458(m, j, am, g)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	return 0
}
func Fn7559(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, r, g, s, t, u, b, h, l, v, w, x, y, z, i, n int32
	var c, o, A, p, j, q, d, B, k, C, D, E, F, e int32
	_, _ = t, z
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn5281(m, f)
	a = m.M
	r = Fn8688(m, l0)
	a = m.M
	if f != 0 {
		goto d
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if r == 0 {
		goto f
	}
	g = 0
	s = *(*int32)(unsafe.Add(a, _consts[142]))
	t = Fn4495(m, s, g, g)
	a = m.M
	return g
d:
	Fn5299(m, f)
	a = m.M
	goto e
f:
	u = 0
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	h = b + 12
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l&16 == u {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v & -17
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3732)))
	if y == w {
		goto c
	}
	z = Fn4575(m, b, -1, 0)
	a = m.M
c:
	if l&8 == 0 {
		goto g
	}
	i = 0
	n = b + 104
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	o = b + 12
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A & -9
	if c == i {
		d = i
		goto a
	}
	Fn4464(m, b, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		d = -1
		goto a
	}
	j = -1
	q = p + j
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		d = j
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = j
a:
	if d < 0 {
		goto h
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = 19619644
	C = Fn5698(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[147]))
	if base.B2i32(C == D) == 0 {
		e = k
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[91]))
	if B != E {
		e = k
		goto b
	}
	F = Fn7546(m, b)
	a = m.M
	if -1 < F {
		e = k
		goto b
	}
h:
	e = 0
b:
	return e
}
func Fn7618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, i, j, h, w, d, k, x, l, n, o, y, p, z int32
	var A, B, C, D, f, q, r, s, t, u, v, e int32
	_ = D
	g = 0
	b = Fn7609(m, l0)
	a = m.M
	if b == g {
		e = g
		goto a
	}
	c = Fn7609(m, l1)
	a = m.M
	if c != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		e = g
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	h = 0
	if j == h {
		u = b
		v = h
		goto b
	}
	e = h
a:
	return e
b:
	Fn2323(m, u)
	a = m.M
	e = v
	goto a
e:
	w = m.G0
	d = w - 16
	m.G0 = d
	k = Fn540(m, b, c, 116)
	a = m.M
	if k != 19620436 {
		f = k
		goto f
	}
	x = 0
	l = *(*int32)(unsafe.Add(a, _consts[149]))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, _consts[149])) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, 19620436)
	a = m.M
c:
	o = 4
	y = *(*int32)(unsafe.Add(a, uint32(c+o)))
	p = 12
	z = *(*int32)(unsafe.Add(a, uint32(y+p)))
	A = *(*int32)(unsafe.Add(a, uint32(b+o)))
	B = *(*int32)(unsafe.Add(a, uint32(A+p)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16984757
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = Fn4454(m, C, 17025835, d)
	a = m.M
	f = x
f:
	m.G0 = d + 16
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		e = f
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		e = f
		goto a
	}
	u = c
	v = f
	goto b
}
func Fn7706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, g, t, h, f, k, i, l, u, v, c, w, b, n, x, y int32
	var z, A, B, C, D, E, o, F, d, j, p, q, e, r int32
	var G int64
	_ = C
	s = m.G0
	g = s - 16
	m.G0 = g
	if l3 == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	h = t + l2
c:
	f = 0
	k = Fn4625(m, l1, l2, f, l3, 19900360, 1, 2, f, f, g+8)
	a = m.M
	if k == f {
		r = f
		goto e
	}
	i = k
	l = h
f:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 1 {
		c = 19619644
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(i+4)))
	c = v
g:
	w = m.G0
	b = w - 16
	m.G0 = b
	if c == 19619644 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if n == 19896592 {
		goto b
	}
	x = Fn2866(m, n, 19896592)
	a = m.M
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = Fn4454(m, B, 17026917, b)
	a = m.M
	e = A
a:
	m.G0 = b + 16
	r = e
e:
	m.G0 = g + 16
	return r
d:
	if l1 == 0 {
		h = l2
		goto c
	}
	if 2 <= uint32(l2+-1) {
		h = l2
		goto c
	}
	i = l1
	l = l2
	goto f
b:
	D = Fn5431(m, u, b+8, b+4, 2)
	a = m.M
	if D == -1 {
		e = 0
		goto a
	}
	E = base.B2i32(c == 19619644)
	if c == 19619644 {
		goto h
	}
	o = 3520
i:
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Fn7704(m, l0, o, G, F, c)
	a = m.M
	if E == 0 {
		goto j
	}
	e = d
	goto a
h:
	o = 3519
	goto i
j:
	if d == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	j = Fn920(m, 19712608, b+8, -2147483646, 0)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		e = j
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		e = j
		goto a
	}
	Fn2323(m, d)
	a = m.M
	e = j
	goto a
}
func Fn7737(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, t, f, u, c, h, v, w, i, j, k, l, x, d, n int32
	var y, z, o, p, A, e, q, B, C, r, g int32
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if l0 != 19896428 {
		j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if k != 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
			p = b + 32
			A = m.G0
			e = A - 48
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
			q = e + 12
			Fn3245(m, q)
			a = m.M
			B = Fn3325(m, q, 17017859, p)
			a = m.M
			if -1 < B {
				C = Fn3264(m, e+12)
				a = m.M
				r = C
			} else {
				Fn3249(m, e+12)
				a = m.M
				r = 0
			}
			m.G0 = e + 48
			g = r
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
			l = b + 16
			x = m.G0
			d = x - 48
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
			n = d + 12
			Fn3245(m, n)
			a = m.M
			y = Fn3325(m, n, 17017689, l)
			a = m.M
			if -1 < y {
				z = Fn3264(m, d+12)
				a = m.M
				o = z
			} else {
				Fn3249(m, d+12)
				a = m.M
				o = 0
			}
			m.G0 = d + 48
			g = o
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		u = m.G0
		c = u - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		h = c + 12
		Fn3245(m, h)
		a = m.M
		v = Fn3325(m, h, 16935556, b)
		a = m.M
		if -1 < v {
			w = Fn3264(m, c+12)
			a = m.M
			i = w
		} else {
			Fn3249(m, c+12)
			a = m.M
			i = 0
		}
		m.G0 = c + 48
		g = i
	}
	m.G0 = b + 48
	return g
}
func Fn7738(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, d, j, f, k, q, l, i, r, b, g, s, t, u, c, h int32
	var n, o, e int32
	var v int64
	p = m.G0
	d = p - 16
	m.G0 = d
	j = 8
	f = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	k = *(*int32)(unsafe.Add(a, uint32(f+j)))
	if k != -1 {
		e = k
	} else {
		v = *(*int64)(unsafe.Add(a, uint32(f+12)))
		q = *(*int32)(unsafe.Add(a, uint32(f+20)))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(d))) = v
		l = 16873617
		i = 0
		r = m.G0
		b = r - 16
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		g = Fn5126(m, l, i)
		a = m.M
		if g < i {
			c = i
		} else {
			if g != 0 {
				s = *(*int32)(unsafe.Add(a, uint32(b)+12))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
				if g != 1 {
					u = Fn5128(m, b+8, b+4, 0, g)
					a = m.M
					c = u
				} else {
					t = Fn5127(m, b+8, b+4)
					a = m.M
					c = t
				}
			} else {
				c = 19619644
			}
		}
		m.G0 = b + 16
		if c == 0 {
			e = -1
		} else {
			h = Fn2347(m, c)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(f+8))) = h
			n = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < n {
				e = h
			} else {
				o = n + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = o
				if o != 0 {
					e = h
				} else {
					Fn2323(m, c)
					a = m.M
					e = h
				}
			}
		}
	}
	m.G0 = d + 16
	return e
}
func Fn7743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, d, k, e, f, l, n, o, g, p, t, q, h, i, u int32
	var v, w, x, y, c, r, j int32
	_ = y
	s = m.G0
	b = s - 16
	m.G0 = b
	if l1 == 19619644 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d == 19900044 {
		goto a
	}
	k = 19900044
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto e
	}
	f = d
f:
	if f != k {
		goto g
	}
	i = 1
c:
	if i != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16793667
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = Fn4454(m, x, 16826161, b)
	a = m.M
	j = w
d:
	m.G0 = b + 16
	return j
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		j = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	j = c
	goto d
b:
	i = h
	goto c
e:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if o < 1 {
		h = n
		goto b
	}
	g = e + 16
	p = o
h:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t == k {
		goto i
	}
	q = p + -1
	if q == 0 {
		h = n
		goto b
	}
	g = g + 4
	p = q
	goto h
j:
	h = 0
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if l != 0 {
		f = l
		goto f
	}
	goto j
i:
	i = 1
	goto c
}
func Fn7854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, f, g, w, x, y, z, d, e, h, b, c, i, j, k, A int32
	var l, B, n, C, o, p, q, r, D, s, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = 1
	g = v >> (uint(f) % 32)
	if g < f {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		z = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		d = z
		e = y
		h = g + 1
		b = w
		c = x
		for {
			i = 2
			j = 4
			k = b + e<<(uint(i)%32) + j
			A = *(*int32)(unsafe.Add(a, uint32(k)))
			l = c + d<<(uint(i)%32) + j
			B = *(*int32)(unsafe.Add(a, uint32(l)))
			*(*int32)(unsafe.Add(a, uint32(k))) = B
			*(*int32)(unsafe.Add(a, uint32(l))) = A
			n = e + 1
			if n != 64 {
				o = n
				p = b
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(b+260)))
				o = 0
				p = C
			}
			q = -1
			r = d + q
			if q < r {
				s = r
				t = c
			} else {
				D = *(*int32)(unsafe.Add(a, uint32(c)))
				s = 63
				t = D
			}
			u = h + -1
			if 1 < uint32(u) {
				d = s
				e = o
				h = u
				b = p
				c = t
				continue
			}
			break
			break
		}
	}
	return 19619644
}
func Fn7895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, d, l, e, c, f, g, n, o, h, i, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	d = Fn2340(m, l0, 19708364, b+12)
	a = m.M
	if d < 1 {
		h = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = Fn2345(m, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
	if e < 1 {
		h = e
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, o, 16996673)
	a = m.M
	j = n
c:
	m.G0 = b + 16
	return j
a:
	if h != 0 {
		goto d
	}
	i = 19619644
e:
	j = i
	goto c
d:
	i = 0
	goto e
}
func Fn7919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, d, l, e, c, f, g, n, o, h, i, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	d = Fn2340(m, l0, 19708364, b+12)
	a = m.M
	if d < 1 {
		h = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = Fn2345(m, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
	if e < 1 {
		h = e
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, o, 16996673)
	a = m.M
	j = n
c:
	m.G0 = b + 16
	return j
a:
	if h != 0 {
		goto d
	}
	i = 19571624
e:
	j = i
	goto c
d:
	i = 0
	goto e
}
func Fn8128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, d, i, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
		}
		i = Fn2349(m, b, 19717060)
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
		return i
	}
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g < h {
		Fn4467(m, c, 16930704)
		a = m.M
		return 0
	}
	Fn4467(m, c, 16798682)
	a = m.M
	return 0
}
func Fn8130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, e, n, o, f, c int32
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d < h {
		j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if j == 0 {
			e = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			if e != 0 {
				n = Fn2340(m, e, 19717372, b+12)
				a = m.M
				o = *(*int32)(unsafe.Add(a, uint32(b)+12))
				if n != 0 {
					f = o
				} else {
					f = 19619644
				}
				c = f
			} else {
				c = 19619644
			}
		} else {
			k = 0
			l = *(*int32)(unsafe.Add(a, _consts[0]))
			Fn4467(m, l, 16930704)
			a = m.M
			c = k
		}
	} else {
		i = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, i, 16798682)
		a = m.M
		c = d
	}
	m.G0 = b + 16
	return c
}
func Fn8146(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, g, b, h, y, z, i, A, j, n, B, C, p, D, c, E int32
	var d, q, r, s, F, G, f, H, t, u, k, v, w, x, e int32
	var l int64
	o = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	b = Fn3264(m, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150]))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151]))) = g
e:
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 1
	i = 0
	if b == i {
		e = i
		goto a
	}
	A = 0
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	if n == A {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150]))) = C + -1
	c = n
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(E)
	d = c
h:
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	if d != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		e = i
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		e = i
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
d:
	Fn2582(m, g)
	a = m.M
	goto e
a:
	return e
f:
	p = Fn2579(m, 36)
	a = m.M
	if p != 0 {
		c = p
		goto g
	}
	D = Fn4493(m)
	a = m.M
	d = D
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if s != 19646544 {
		goto j
	}
	F = Fn3254(m, d, b)
	a = m.M
	k = F
b:
	if k == 0 {
		goto k
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		e = v
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		e = v
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	e = b
	goto a
j:
	if s == 19610276 {
		G = Fn1829(m, d, b, 10, 0)
		a = m.M
		k = G
		goto b
	}
	f = Fn2333(m, b)
	a = m.M
	if f == 0 {
		k = -1
		goto b
	}
	H = Fn3254(m, d, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	k = H
	goto b
}
func Fn8217(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, i, d, B, j, k, C, D, E, l, F, G, e, n int32
	var o, f, p, q, H, r, s, g, t, I, u, J, v, K, L, w int32
	var N, O, x, y, z, A int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		i = -4
		d = l0 + i
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		j = B & i
		*(*int32)(unsafe.Add(a, uint32(j))) = c
		k = c + 4
		C = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = C&3 | j
		D = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = D
		E = *(*int32)(unsafe.Add(a, _consts[10]))
		l = E + 3824
		F = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = F + -1
		G = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = G & 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
	} else {
		q = p + -1
		*(*int32)(unsafe.Add(a, uint32(f))) = q
		if q != 0 {
		} else {
			Fn2323(m, f)
			a = m.M
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(H+84)))
	s = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	if g == 0 {
	} else {
		t = -4
		I = *(*int32)(unsafe.Add(a, uint32(l0+t)))
		u = I & t
		*(*int32)(unsafe.Add(a, uint32(u))) = g
		J = 0
		*(*int32)(unsafe.Add(a, uint32(s))) = J
		v = g + 4
		K = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = K&3 | u
		L = *(*int32)(unsafe.Add(a, _consts[10]))
		w = L + 3824
		N = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = N + -1
	}
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	x = O + 3752
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = y + -1
	}
	Fn2592(m, l0+(r<<17>>31-base.B2i32(r&24 != 0))<<3)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
	} else {
		A = z + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = A
		if A != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, am, j, an, k, ao, ap, aq, I, z, ar, as, at, o, au, J int32
	var av, aw, A, B, K, d, e, ax, p, q, ay, az, l, aA, L, r int32
	var N, O, g, aB, P, Q, C, D, R, b, aC, s, t, aD, aE, n int32
	var aF, S, u, T, U, h, aG, V, W, E, F, X, c, Y, Z, aH int32
	var v, w, aI, aJ, aa, ab, ac, G, ad, ae, f, aK, aL, aM, aN, af int32
	var ag, ah, ai, H, aj, aO, ak, aP, x, al, i int32
	_, _, _, _ = aA, aB, aF, aG
	if uint32(l2) < 2 {
		goto h
	}
	y = 0
	am = Fn4626(m, 16865747, l2, y, 1)
	a = m.M
	if am == y {
		i = y
		goto a
	}
h:
	j = 0
	if l2 < 1 {
		k = j
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = an
i:
	if k != 0 {
		goto j
	}
	B = 0
k:
	if B < 0 {
		i = j
		goto a
	}
	K = l0 + B<<3
	d = *(*int32)(unsafe.Add(a, uint32(K+44)))
	e = *(*int32)(unsafe.Add(a, uint32(K+40)))
	if 1029 < uint32(e+5) {
		goto l
	}
	b = e<<4 + 19674560
b:
	if b == 0 {
		i = j
		goto a
	}
	if 1029 < uint32(d+5) {
		goto m
	}
	c = d<<4 + 19674560
c:
	if c != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		i = j
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		i = j
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return i
j:
	ao = Fn575(m, k)
	a = m.M
	if ao == 0 {
		goto o
	}
	ap = Fn507(m, k, 0)
	a = m.M
	o = ap
p:
	if o < 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if o < au {
		A = o
		goto f
	}
d:
	J = -1
	av = Fn4469(m)
	a = m.M
	if av != 0 {
		A = J
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4467(m, aw, 16849013)
	a = m.M
	A = J
f:
	B = A
	goto k
o:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	if I == 0 {
		goto d
	}
	z = Fn1956(m, I, k)
	a = m.M
	if z == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&1 == 0 {
		goto d
	}
	at = Fn1792(m, z)
	a = m.M
	o = at
	goto p
l:
	if 2147483646 < uint32(e+1073741823) {
		goto q
	}
	ax = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	if q == ax {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12]))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13]))) = az + -1
	Fn2386(m, q)
	a = m.M
	r = q
s:
	N = e >> 31
	*(*int32)(unsafe.Add(a, uint32(r+12))) = e ^ N - N
	O = 8
	*(*int32)(unsafe.Add(a, uint32(r+O))) = int32(uint32(e)>>30)&2 | O
	b = r
	goto b
q:
	g = Fn2589(m, 20)
	a = m.M
	if g != 0 {
		goto t
	}
	aB = Fn4493(m)
	a = m.M
	b = 0
	goto b
r:
	l = Fn2589(m, 16)
	a = m.M
	if l == 0 {
		aA = Fn4493(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19610276
	L = *(*int32)(unsafe.Add(a, _consts[120]))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = L + 1
u:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	r = l
	goto s
t:
	P = e >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	Q = *(*int32)(unsafe.Add(a, _consts[120]))
	if 1073741823 < Q {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = Q + 1
v:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(e)>>30)&2 | 16
	C = g + 12
	D = e ^ P - P
w:
	*(*int32)(unsafe.Add(a, uint32(C))) = D & 1073741823
	R = int32(uint32(D) >> 30)
	if R != 0 {
		C = C + 4
		D = R
		goto w
	}
	b = g
	goto b
n:
	aH = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[152])))
	if w == aH {
		goto x
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[152]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153]))) = aJ + -1
	Fn2386(m, w)
	a = m.M
	f = w
y:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = c
	*(*int32)(unsafe.Add(a, uint32(f+16))) = b
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	aK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+85))))
	if aL&64 != 0 {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+85))))
	if aN&64 == 0 {
		x = f
		goto e
	}
z:
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	H = f + -8
	*(*int32)(unsafe.Add(a, uint32(ai))) = H
	aj = f + -4
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | aO&3
	ak = af + 3824
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = H
	al = f
A:
	i = al
	goto a
m:
	if 2147483646 < uint32(d+1073741823) {
		goto B
	}
	aC = 0
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12])))
	if t == aC {
		goto C
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13]))) = aE + -1
	Fn2386(m, t)
	a = m.M
	u = t
D:
	T = d >> 31
	*(*int32)(unsafe.Add(a, uint32(u+12))) = d ^ T - T
	U = 8
	*(*int32)(unsafe.Add(a, uint32(u+U))) = int32(uint32(d)>>30)&2 | U
	c = u
	goto c
B:
	h = Fn2589(m, 20)
	a = m.M
	if h != 0 {
		goto E
	}
	aG = Fn4493(m)
	a = m.M
	c = 0
	goto c
C:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		aF = Fn4493(m)
		a = m.M
		c = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19610276
	S = *(*int32)(unsafe.Add(a, _consts[120]))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = S + 1
F:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	u = n
	goto D
E:
	V = d >> 31
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	W = *(*int32)(unsafe.Add(a, _consts[120]))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = W + 1
G:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = int32(uint32(d)>>30)&2 | 16
	E = h + 12
	F = d ^ V - V
H:
	*(*int32)(unsafe.Add(a, uint32(E))) = F & 1073741823
	X = int32(uint32(F) >> 30)
	if X != 0 {
		E = E + 4
		F = X
		goto H
	}
	c = h
	goto c
e:
	al = x
	goto A
x:
	aa = Fn4590(m, 19637168, 2)
	a = m.M
	if aa != 0 {
		f = aa
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	G = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		x = G
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		x = G
		goto e
	}
	Fn2323(m, c)
	a = m.M
	x = G
	goto e
}
func Fn8346(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, d, j, k, l int32
	e = l0 + 16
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
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h < 1 {
	} else {
		c = l0 + 24
		i = h
		for {
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			if d == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = 0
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
			l = i + -1
			if l != 0 {
				c = c + 8
				i = l
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn8374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, j, f, k, l, c, n, o, b, p, q, x, g, r, y int32
	var h, s, t, u, v, z, d, A, w, B, C, D, E, F, G int32
	_, _, _, _, _ = x, y, z, A, G
	if l1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	p = b + 40
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + -1
	if 1 < q {
		goto f
	}
	x = 920
	g = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if g != 0 {
		goto g
	}
	r = 1
h:
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(r)
	if g == 0 {
		goto i
	}
	y = Fn5057(m, 19666088, -1, 0)
	a = m.M
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto j
	}
	s = 4
	t = b + s
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(h+s))) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(t))) = v
j:
	z = 920
	d = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	A = base.B2i32(d == 1)
	if d == 1 {
		goto k
	}
	w = d
l:
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(w)
	if d == 1 {
		goto m
	}
	Fn5083(m, 19666088)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if B != 3 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if C == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+24)))
	E = Fn5696(m, D)
	a = m.M
	if E == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[55]))
	G = Fn9501(m, 17035191, 39, 1, F)
	a = m.M
d:
	Fn2578(m, b)
	a = m.M
f:
	Fn2578(m, l0)
	a = m.M
	return
g:
	r = g
	goto h
k:
	w = 0
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 4
	goto d
}
func Fn8379(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, i, b, h, j, s, g, t, k, l, f, d, u, n, v int32
	var o, w, x, e, p, y, z, q int32
	var A int64
	_, _, _ = s, t, u
	r = m.G0
	c = r - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = i + 36
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h != 0 {
		goto c
	}
	j = 1
d:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	if h != 0 {
		s = Fn5057(m, b, -1, 1)
		a = m.M
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	t = base.B2i32(g == 1)
	if g == 1 {
		goto e
	}
	k = g
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	A = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if g == 1 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l&1 == 0 {
		goto b
	}
	f = l
g:
	if f&2 == 0 {
		goto h
	}
	Fn5157(m, b, 1905, b)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = 12
	w = *(*int32)(unsafe.Add(a, uint32(v+o)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = m.G0
	e = x - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	p = e + o
	Fn3245(m, p)
	a = m.M
	y = Fn3325(m, p, 16977936, c)
	a = m.M
	if -1 < y {
		goto i
	}
	Fn3249(m, e+12)
	a = m.M
	q = 0
j:
	m.G0 = e + 48
	m.G0 = c + 16
	return q
c:
	j = h
	goto d
e:
	k = 0
	goto f
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto b
h:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	u = base.B2i32(d == f&255)
	if d == f&255 {
		goto l
	}
	n = d
m:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	if d == f&255 {
		goto a
	}
	if d&1 != 0 {
		f = d
		goto g
	}
	goto k
l:
	n = 0
	goto m
i:
	z = Fn3264(m, e+12)
	a = m.M
	q = z
	goto j
}
func Fn8382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, H, b, I, g, t, J, K, L, N, O, P, u, k, Q, e int32
	var c, l, v, h, R, w, S, T, i, U, n, x, y, j, V, z int32
	var W, X, Y, Z, A, aa, ab, ac, ad, B, ae, C, af, D, o, d int32
	var E, p int32
	var q, ag, f, ah, ai, r, F, aj, G int64
	_, _ = R, V
	s = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	I = m.G0
	g = I - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&t != 0 {
		goto h
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, N, 16900702)
	a = m.M
	u = L
i:
	m.G0 = g + 16
	if u == 0 {
		p = s
		goto e
	}
	q = -1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k == 0 {
		f = q
		goto f
	}
	if k == 19619644 {
		f = q
		goto f
	}
	Q = Fn5436(m, b+16, k, 3, 1000000000)
	a = m.M
	if Q < 0 {
		p = 0
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	f = ag
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = e + 36
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l != 0 {
		goto j
	}
	v = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	if l == 0 {
		goto l
	}
	Fn5082(m, c)
	a = m.M
l:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = base.B2i32(h == 1)
	if h == 1 {
		goto m
	}
	w = h
n:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	S = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if h == 1 {
		goto o
	}
	Fn5083(m, c)
	a = m.M
o:
	if 2 < uint32(S) {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, T, 16925398)
	a = m.M
	d = -1
a:
	if d < 0 {
		goto q
	}
	E = 19619644
r:
	p = E
e:
	m.G0 = b + 32
	return p
h:
	O = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	P = Fn4600(m, l1, l1+16, O, 16863992, g+12, 0)
	a = m.M
	u = P
	goto i
j:
	v = l
	goto k
m:
	w = 0
	goto n
p:
	i = e + 37
	U = Fn5062(m, i)
	a = m.M
	if U != 0 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n != 0 {
		goto s
	}
	x = 1
t:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
	if n == 0 {
		goto u
	}
	Fn5082(m, c)
	a = m.M
u:
	y = e + 36
	j = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	V = base.B2i32(j == 1)
	if j == 1 {
		goto v
	}
	z = j
w:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	ah = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if j == 1 {
		goto x
	}
	Fn5083(m, c)
	a = m.M
x:
	ai = Fn5697(m)
	a = m.M
	if ah != ai {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, W, 16932394)
	a = m.M
	d = -1
	goto a
g:
	if f == -1 {
		goto b
	}
	r = Fn5459(m, f)
	a = m.M
	if r == 0 {
		goto z
	}
	F = f
A:
	Z = Fn5065(m, i, F, 1)
	a = m.M
	if Z != 0 {
		goto c
	}
	A = 0
	aj = Fn5460(m, r)
	a = m.M
	if aj < 1 {
		o = A
		goto d
	}
	G = Fn5460(m, r)
	a = m.M
	if G == 0 {
		o = A
		goto d
	}
	aa = Fn4666(m)
	a = m.M
	if 0 <= aa {
		F = G
		goto A
	}
	d = -1
	goto a
s:
	x = n
	goto t
v:
	z = 0
	goto w
y:
	X = Fn5210(m)
	a = m.M
	if X == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, _consts[154]))
	Fn4467(m, Y, 16852198)
	a = m.M
	d = -1
	goto a
d:
	d = o
	goto a
c:
	B = e + 38
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ae != 4 {
		goto B
	}
	d = 0
	goto a
b:
	ac = Fn5065(m, i, f, 1)
	a = m.M
	if ac != 0 {
		goto c
	}
	ad = Fn4666(m)
	a = m.M
	if 0 <= ad {
		goto b
	}
	d = -1
	goto a
z:
	if base.B2i32(f == 0) == 0 {
		goto b
	}
	ab = Fn5065(m, i, 0, 1)
	a = m.M
	if ab != 0 {
		goto c
	}
	d = 0
	goto a
B:
	C = -1
	af = Fn5066(m, B, 4156, e)
	a = m.M
	if af == C {
		goto C
	}
	D = 0
D:
	o = D
	goto d
C:
	D = C
	goto D
q:
	E = 0
	goto r
}
func Fn8383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, g, i, p, f, q, j, r, k, d, c, s, l, t, n int32
	var o, u, v, h int32
	_, _, _ = p, q, s
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = e + 36
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 0 {
		goto e
	}
	i = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	if g != 0 {
		p = Fn5057(m, b, -1, 1)
		a = m.M
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = base.B2i32(f == 1)
	if f == 1 {
		goto g
	}
	j = f
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	r = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if f == 1 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k&1 == 0 {
		goto b
	}
	d = k
i:
	if d&2 == 0 {
		goto j
	}
	Fn5157(m, b, 1905, b)
	a = m.M
a:
	if 2 < uint32(r) {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4467(m, t, 16925398)
	a = m.M
c:
	h = 0
d:
	return h
e:
	i = g
	goto f
g:
	j = 0
	goto h
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto b
j:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = base.B2i32(c == d&255)
	if c == d&255 {
		goto m
	}
	l = c
n:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	if c == d&255 {
		goto a
	}
	if c&1 != 0 {
		d = c
		goto i
	}
	goto l
m:
	l = 0
	goto n
k:
	n = 19619644
	o = e + 38
	u = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if u == 4 {
		h = n
		goto d
	}
	v = Fn5066(m, o, 4157, e)
	a = m.M
	if v != -1 {
		h = n
		goto d
	}
	goto c
	goto c
}
func Fn8384(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, o, p, q, r, s, f, t, u, b, g, h, v, e, w int32
	var i, j, d, c, x, k int32
	_, _, _, _, _ = p, r, v, w, x
	l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	o = Fn9569(m, n)
	a = m.M
	if o != 0 {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[55]))
		r = Fn9501(m, 17035191, 39, 1, q)
		a = m.M
		s = *(*int32)(unsafe.Add(a, _consts[32]))
		Fn4467(m, s, 16902465)
		a = m.M
		return -1
	}
c:
	f = l0 + 37
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(u)
	if uint32(t) < 2 {
		goto d
	}
	Fn5158(m, f)
	a = m.M
d:
	b = l0 + 36
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 0 {
		goto e
	}
	h = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	if g != 0 {
		v = Fn5057(m, b, -1, 1)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 4
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	w = base.B2i32(e == 1)
	if e == 1 {
		goto g
	}
	i = e
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	if e == 1 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j&1 == 0 {
		goto b
	}
	d = j
i:
	if d&2 == 0 {
		goto j
	}
	Fn5157(m, b, 1905, b)
	a = m.M
a:
	return 0
e:
	h = g
	goto f
g:
	i = 0
	goto h
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto b
j:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = base.B2i32(c == d&255)
	if c == d&255 {
		goto l
	}
	k = c
m:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	if c == d&255 {
		goto a
	}
	if c&1 != 0 {
		d = c
		goto i
	}
	goto k
l:
	k = 0
	goto m
}
func Fn8399(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, k, d, e, l, f, n, o, c, g, p, q, h int32
	var r int64
	i = m.G0
	b = i - 32
	m.G0 = b
	r = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if j&1 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		d = k + 1
		e = 16930603
	} else {
		d = 0
		e = 16930538
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = 12
	n = *(*int32)(unsafe.Add(a, uint32(l+f)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	o = m.G0
	c = o - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	g = c + f
	Fn3245(m, g)
	a = m.M
	p = Fn3325(m, g, 16978349, b)
	a = m.M
	if -1 < p {
		q = Fn3264(m, c+12)
		a = m.M
		h = q
	} else {
		Fn3249(m, c+12)
		a = m.M
		h = 0
	}
	m.G0 = c + 48
	m.G0 = b + 32
	return h
}
func Fn8426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, d, E, F, G, h, n, H, o, I, p, J, K, L int32
	var q, r, s, N, t, i, O, e, P, u, v, w, j, Q, R, S int32
	var T, f, k, U, V, g, W, x, c, y, l int32
	var z, A, B, X, Y int64
	_, _ = N, R
	C = m.G0
	b = C - 32
	m.G0 = b
	D = m.G0
	d = D - 16
	m.G0 = d
	E = Fn1789(m, l1, d+12)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F == 0 {
		h = E
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, G, 16788227)
	a = m.M
	h = -1
d:
	m.G0 = d + 16
	if h != -1 {
		goto a
	}
	n = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if o == n {
		p = n
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = I
e:
	if p == 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	q = *(*int32)(unsafe.Add(a, uint32(L+12)))
	r = Fn9547(m, q, 46)
	a = m.M
	if r != 0 {
		goto f
	}
	s = q
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	N = Fn4454(m, K, 16833161, b)
	a = m.M
	l = J
b:
	m.G0 = b + 32
	return l
a:
	t = 16
	i = b + t
	O = m.G0
	e = O - t
	m.G0 = e
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	u = Fn9195(m, P, 1, e+8)
	a = m.M
	if u == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = u
	w = -1
i:
	m.G0 = e + 16
	if w == 0 {
		goto j
	}
	j = 0
	Q = *(*int32)(unsafe.Add(a, _consts[142]))
	R = Fn4495(m, Q, j, j)
	a = m.M
	l = j
	goto b
f:
	s = r + 1
	goto g
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	T = 0
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	if k == T {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132]))) = V + -1
	c = k
c:
	Fn2386(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+8))) = base.F64_add(base.F64_mul(base.F64_convert_i32_s(S), float64(1e-09)), base.F64_convert_i64_s(Y))
	y = c
l:
	l = y
	goto b
h:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	A = 1000000000
	B = base.I64_div_u_s(z, A)
	*(*int64)(unsafe.Add(a, uint32(i))) = B
	X = z - B*A
	*(*uint32)(unsafe.Add(a, uint32(i)+8)) = uint32(X)
	w = v
	goto i
k:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		W = Fn4493(m)
		a = m.M
		y = W
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19603868
	x = *(*int32)(unsafe.Add(a, _consts[133]))
	if 1073741823 < x {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = x + 1
	c = g
	goto c
}
func Fn8427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, Z, f, aa, ab, ac, o, y, ad, z, ae, A, af, ag, ah int32
	var B, C, D, ai, E, p, aj, g, ak, F, G, H, q, al, am, I int32
	var r, an, J, ao, h, i, ap, aq, d, ar, K, j, s, L, N, t int32
	var k, u, e, l int32
	var O, P, Q, as, R, v, S, n, w, T, U, c, V, W, x, X int64
	_, _, _ = ai, am, ar
	Y = m.G0
	b = Y - 32
	m.G0 = b
	Z = m.G0
	f = Z - 16
	m.G0 = f
	aa = Fn1789(m, l1, f+12)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ab == 0 {
		o = aa
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, ac, 16788227)
	a = m.M
	o = -1
f:
	m.G0 = f + 16
	if o != -1 {
		goto c
	}
	y = 0
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if z == y {
		A = y
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = ae
g:
	if A == 0 {
		goto c
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	C = Fn9547(m, B, 46)
	a = m.M
	if C != 0 {
		goto h
	}
	D = B
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	ai = Fn4454(m, ag, 16833161, b)
	a = m.M
	l = af
b:
	m.G0 = b + 32
	return l
c:
	E = 16
	p = b + E
	aj = m.G0
	g = aj - E
	m.G0 = g
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	F = Fn9195(m, ak, 1, g+8)
	a = m.M
	if F == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = F
	H = -1
k:
	m.G0 = g + 16
	if H == 0 {
		goto l
	}
	q = 0
	al = *(*int32)(unsafe.Add(a, _consts[142]))
	am = Fn4495(m, al, q, q)
	a = m.M
	l = q
	goto b
h:
	D = C + 1
	goto i
l:
	I = b + 8
	R = 9223372036854775807
	v = *(*int64)(unsafe.Add(a, uint32(b+16)))
	S = v + 9223372036
	if uint64(S) < 18446744073 {
		goto m
	}
	n = v>>63 ^ R
n:
	r = *(*int32)(unsafe.Add(a, uint32(b+24)))
	w = base.I64_extend_i32_s(r)
	if r < 1 {
		goto o
	}
	if w^9223372036854775807 < n {
		U = R
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(I))) = n + w
	if uint64(S) < 18446744073 {
		J = 0
		goto p
	}
q:
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, an, 16800950)
	a = m.M
	J = -1
p:
	if J < 0 {
		l = 0
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if 1029 < uint64(c+5) {
		goto r
	}
	e = base.I32_wrap_i64(c)<<4 + 19674560
a:
	l = e
	goto b
j:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = G
	O = *(*int64)(unsafe.Add(a, uint32(g)+8))
	P = 1000000000
	Q = base.I64_div_u_s(O, P)
	*(*int64)(unsafe.Add(a, uint32(p))) = Q
	as = O - Q*P
	*(*uint32)(unsafe.Add(a, uint32(p)+8)) = uint32(as)
	H = G
	goto k
m:
	n = v * 1000000000
	goto n
d:
	*(*int64)(unsafe.Add(a, uint32(I))) = U
	goto q
o:
	if r == 0 {
		goto e
	}
	T = int64(-9223372036854775807 - 1)
	if T-w <= n {
		goto e
	}
	U = T
	goto d
r:
	if 2147483646 < uint64(c+1073741823) {
		goto s
	}
	ao = 0
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	if i == ao {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13]))) = aq + -1
	Fn2386(m, i)
	a = m.M
	j = i
u:
	s = base.I32_wrap_i64(c)
	L = s >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = s ^ L - L
	N = 8
	*(*int32)(unsafe.Add(a, uint32(j+N))) = int32(uint32(s)>>30)&2 | N
	e = j
	goto a
s:
	V = c >> 63
	W = c ^ V - V
	if uint64(W) < 1152921504606846976 {
		goto v
	}
	t = 3
w:
	k = Fn1781(m, t)
	a = m.M
	if k != 0 {
		goto x
	}
	e = 0
	goto a
t:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		ar = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	K = *(*int32)(unsafe.Add(a, _consts[120]))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = K + 1
y:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	j = d
	goto u
x:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = t<<3 | base.I32_wrap_i64(int64(uint64(c)>>62))&2
	u = k + 12
	x = W
z:
	*(*int32)(unsafe.Add(a, uint32(u))) = base.I32_wrap_i64(x) & 1073741823
	X = int64(uint64(x) >> 30)
	if X != 0 {
		u = u + 4
		x = X
		goto z
	}
	e = k
	goto a
v:
	t = 2
	goto w
}
func Fn8433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, E, b, F, i, q, G, H, I, J, K, L, r, f, N, g int32
	var O, n, s, P, c, Q, R, S, T, U, V, W, X, Y, Z, h int32
	var o, t, aa, j, ab, ac, ad, ae, u, af, ag, ah, k int32
	var v, ai, aj, w, ak, x int64
	var y, z, d, A, B, C, D, e, al, p float64
	_, _, _ = O, ae, al
	l = 0
	E = m.G0
	b = E - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 60
	F = m.G0
	i = F - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	q = 4
	G = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&q != 0 {
		goto f
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, J, 16900702)
	a = m.M
	r = I
g:
	m.G0 = i + 16
	if r == 0 {
		k = l
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if f == 0 {
		goto h
	}
	if f != 19619644 {
		goto i
	}
h:
	N = m.G0
	g = N - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	v = 1000000000
	O = Fn9195(m, 0, v, g+8)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aj = base.I64_div_u_s(ai, v)
	m.G0 = g + 16
	x = aj
j:
	o = 0
	t = 8
	aa = m.G0
	j = aa - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, _consts[113])) = o
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = x
	ab = Fn9377(m, j+t, b+t)
	a = m.M
	if ab != 0 {
		u = o
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, _consts[113]))
	if ac != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = 28
l:
	ad = *(*int32)(unsafe.Add(a, _consts[142]))
	ae = Fn4497(m, ad)
	a = m.M
	u = -1
k:
	m.G0 = j + 16
	if u != 0 {
		k = o
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = Fn8432(m, ag, b+8)
	a = m.M
	k = ah
c:
	m.G0 = b + 64
	return k
f:
	K = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	L = Fn4600(m, l1, l1+16, K, 16897102, i+12, 0)
	a = m.M
	r = L
	goto g
i:
	n = b + 8
	s = 0
	P = m.G0
	c = P - 32
	m.G0 = c
	Q = Fn575(m, f)
	a = m.M
	if Q == s {
		goto m
	}
	w = Fn1813(m, f)
	a = m.M
	if w != -1 {
		goto n
	}
	R = Fn4469(m)
	a = m.M
	if R == 0 {
		goto e
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = Fn4474(m, T)
	a = m.M
	if U == S {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, V, 16800907)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(n))) = -1
	W = Fn4469(m)
	a = m.M
	if W == 0 {
		goto d
	}
	h = -1
a:
	m.G0 = c + 32
	if h == -1 {
		k = l
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	x = ak
	goto j
d:
	h = 0
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(n))) = w
	goto d
m:
	y = Fn1450(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = y
	if base.F64_ne(y, float64(-1)) != 0 {
		goto o
	}
	X = Fn4469(m)
	a = m.M
	if X != 0 {
		h = -1
		goto a
	}
o:
	z = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_eq(z, z) == 0 {
		Y = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, Y, 17008344)
		a = m.M
		h = -1
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = d
	switch s {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if base.F64_ge(d, float64(0)) != 0 {
		goto s
	}
	D = base.F64_floor(C)
t:
	e = D
b:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	al = Fn9444(m, e, c+8)
	a = m.M
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(p, float64(-9.223372036854776e+18)) == 0 {
		goto u
	}
	if base.F64_lt(p, float64(9.223372036854776e+18)) != 0 {
		goto v
	}
u:
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, Z, 16800907)
	a = m.M
	h = -1
	goto a
p:
	e = base.F64_floor(d)
	goto b
q:
	e = base.F64_ceil(d)
	goto b
r:
	A = Fn9449(m, d)
	a = m.M
	if base.F64_ne(base.F64_abs(base.F64_sub(d, A)), float64(0.5)) != 0 {
		e = A
		goto b
	}
	B = Fn9449(m, base.F64_mul(d, float64(0.5)))
	a = m.M
	e = base.F64_add(B, B)
	goto b
s:
	D = base.F64_ceil(C)
	goto t
v:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_trunc_sat_f64_s(p)
	goto d
}
func Fn8524(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, d, g, h, k, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	k = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[k].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn8541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, f, b, i, j, k, q, r, c, s, t, u, d, v, e, w int32
	var l, x, n, g, o, h int32
	p = m.G0
	f = p - 16
	m.G0 = f
	if l1 == 0 {
		goto a
	}
	if l2 != 1 {
		goto a
	}
	if l3 == 0 {
		k = l1
		goto d
	}
a:
	b = 0
	i = 1
	j = Fn4625(m, l1, l2, b, l3, 19922988, i, i, b, b, f+12)
	a = m.M
	if j == b {
		h = b
		goto b
	}
	k = j
d:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	r = m.G0
	c = r - 16
	m.G0 = c
	s = Fn1789(m, q, c+12)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == 0 {
		d = s
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, u, 16788227)
	a = m.M
	d = -1
e:
	m.G0 = c + 16
	if d == -1 {
		goto f
	}
	if 266 < uint32(d) {
		g = 0
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[155]))))
	g = base.B2i32(v != 0)
c:
	if g != 0 {
		goto g
	}
	o = 19571624
h:
	h = o
b:
	m.G0 = f + 16
	return h
f:
	e = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if l == e {
		n = e
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = x
i:
	if n != 0 {
		h = e
		goto b
	}
	g = e
	goto c
g:
	o = 19571608
	goto h
}
func Fn8542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, g, b, i, j, k, s, t, c, u, v, w, d, l, n, x int32
	var y, e, z, o, A, p, f, q, h int32
	r = m.G0
	g = r - 16
	m.G0 = g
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
	b = 0
	i = 1
	j = Fn4625(m, l1, l2, b, l3, 19923060, i, i, b, b, g+12)
	a = m.M
	if j == b {
		h = b
		goto c
	}
	k = j
d:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = m.G0
	c = t - 16
	m.G0 = c
	u = Fn1789(m, s, c+12)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == 0 {
		d = u
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, w, 16788227)
	a = m.M
	d = -1
e:
	m.G0 = c + 16
	if d == -1 {
		goto f
	}
	l = 0
	if 266 < uint32(d) {
		f = l
		goto a
	}
	n = d << 3
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[155]))))
	if x == 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	f = y & 1
a:
	if f != 0 {
		goto g
	}
	q = 19571624
h:
	h = q
c:
	m.G0 = g + 16
	return h
f:
	e = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if o == e {
		p = e
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = A
i:
	if p != 0 {
		h = e
		goto c
	}
	f = e
	goto a
g:
	q = 19571608
	goto h
}
func Fn8554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, d, e, D, E, l, b, n, o, p, F, q, r, s, t int32
	var u, h, v, G, w, H, c, i, x, f, y, z, A, B, C, j int32
	g = 4
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[10]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if e == k {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))) = E + -1
	Fn2386(m, e)
	a = m.M
	b = e
e:
	n = Fn2580(m, g, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = n
	if n != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	F = Fn4493(m)
	a = m.M
	q = F
g:
	c = q
h:
	if c == 0 {
		return 0
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[156]))
	if x == i {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	y = *(*int32)(unsafe.Add(a, _consts[157]))
	if y == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = y
	z = *(*int32)(unsafe.Add(a, _consts[158]))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = z
	A = *(*int32)(unsafe.Add(a, _consts[159]))
	if A == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = A
	j = c
c:
	return j
f:
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	v = b + -4
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | G&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = g
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	w = r + 3824
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	c = b
	goto h
d:
	l = Fn4588(m, 19608672)
	a = m.M
	if l == 0 {
		q = k
		goto g
	}
	b = l
	goto e
a:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		j = i
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		j = i
		goto c
	}
	Fn2323(m, c)
	a = m.M
	return 0
}
func Fn8634(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, b, i, s, j, I, t, k, J, g, l, K, n, u, L, v int32
	var N, e, o, w, O, x, P, y, Q, c, z, R, S, A, T, U int32
	var B, V, W, C, X, d, D, Y, Z, E, aa, F, f, ab, ac, p int32
	var ad, q, h, ae, G, af, r int32
	_ = af
	H = m.G0
	b = H - 32
	m.G0 = b
	i = Fn5319(m)
	a = m.M
	if i != 0 {
		goto d
	}
	o = 0
e:
	if o == 0 {
		goto f
	}
	w = 0
	if o < w {
		r = w
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = 12
	P = *(*int32)(unsafe.Add(a, uint32(O+x)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	y = b + 16
	Q = m.G0
	c = Q - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	z = c + x
	Fn3245(m, z)
	a = m.M
	R = Fn3325(m, z, 17019260, y)
	a = m.M
	if -1 < R {
		goto g
	}
	Fn3249(m, c+12)
	a = m.M
	A = 0
h:
	m.G0 = c + 48
	r = A
c:
	m.G0 = b + 32
	return r
f:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = 12
	V = *(*int32)(unsafe.Add(a, uint32(U+B)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if T == 1 {
		goto i
	}
	C = 16958383
j:
	X = m.G0
	d = X - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	D = d + 12
	Fn3245(m, D)
	a = m.M
	Y = Fn3325(m, D, C, b)
	a = m.M
	if -1 < Y {
		goto k
	}
	Fn3249(m, d+12)
	a = m.M
	E = 0
l:
	m.G0 = d + 48
	aa = Fn4477(m)
	a = m.M
	F = Fn5319(m)
	a = m.M
	if F == 0 {
		goto a
	}
	f = Fn1956(m, F, 19698520)
	a = m.M
	if f == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&2 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if p+-1 < 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+12)))
	q = p<<2 + ad + -4
	h = p
m:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if ae == l0 {
		goto n
	}
	G = h + -1
	if G < 1 {
		goto a
	}
	q = q + -4
	h = G
	goto m
d:
	s = Fn1956(m, i, 19698520)
	a = m.M
	if s != 0 {
		g = s
		goto o
	}
	j = -1
	I = Fn4469(m)
	a = m.M
	if I != 0 {
		e = j
		goto b
	}
	t = 0
	k = Fn1692(m, t)
	a = m.M
	if k == t {
		e = j
		goto b
	}
	J = Fn1960(m, i, 19698520, k)
	a = m.M
	if J < 0 {
		e = j
		goto b
	}
	g = k
o:
	l = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if l+-1 < 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(g+12)))
	n = l<<2 + K + -4
	u = l
q:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if L == l0 {
		e = 1
		goto b
	}
	v = u + -1
	if 1 <= v {
		n = n + -4
		u = v
		goto q
	}
p:
	N = Fn1701(m, g, l0)
	a = m.M
	e = N >> 31
b:
	o = e
	goto e
g:
	S = Fn3264(m, c+12)
	a = m.M
	A = S
	goto h
i:
	C = 17017689
	goto j
k:
	Z = Fn3264(m, d+12)
	a = m.M
	E = Z
	goto l
r:
	r = E
	goto c
a:
	Fn4456(m, aa)
	a = m.M
	goto r
n:
	af = Fn1707(m, f, h+-1, h, 0)
	a = m.M
	goto a
}
func Fn8675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, d, k, t, u, v, w, x, y, l, g, z, h, i int32
	var A, e, B, j, C, n, D, o, p, c, q, f int32
	r = m.G0
	b = r - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 156
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	k = 4
	t = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&k != 0 {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, w, 16900702)
	a = m.M
	l = v
c:
	m.G0 = d + 16
	if l != 0 {
		goto d
	}
	f = 0
a:
	m.G0 = b + 160
	return f
d:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+156))
	h = Fn3334(m, z, g)
	a = m.M
	if h == g {
		f = g
		goto a
	}
	i = 0
	A = m.G0
	e = A - 16
	m.G0 = e
	B = Fn5825(m, h, e+12, i, i, 1, i, 2)
	a = m.M
	if B != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, _consts[113])) = 28
	n = -1
g:
	m.G0 = e + 16
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2582(m, h)
	a = m.M
	o = 19571624
	if D&61440 == 16384 {
		goto h
	}
	p = o
i:
	if n != 0 {
		goto j
	}
	c = p
k:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	f = c
	goto a
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	y = Fn4600(m, l1, l1+16, x, 16947242, d+12, 0)
	a = m.M
	l = y
	goto c
f:
	C = Fn9277(m, j, b+8)
	a = m.M
	Fn2578(m, j)
	a = m.M
	n = C
	goto g
h:
	p = 19571608
	goto i
j:
	c = o
	goto k
}
func Fn8676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, d, k, t, u, v, w, x, y, l, g, z, h, i int32
	var A, e, B, j, C, n, D, o, p, c, q, f int32
	r = m.G0
	b = r - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 156
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	k = 4
	t = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&k != 0 {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, w, 16900702)
	a = m.M
	l = v
c:
	m.G0 = d + 16
	if l != 0 {
		goto d
	}
	f = 0
a:
	m.G0 = b + 160
	return f
d:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+156))
	h = Fn3334(m, z, g)
	a = m.M
	if h == g {
		f = g
		goto a
	}
	i = 0
	A = m.G0
	e = A - 16
	m.G0 = e
	B = Fn5825(m, h, e+12, i, i, 1, i, 2)
	a = m.M
	if B != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, _consts[113])) = 28
	n = -1
g:
	m.G0 = e + 16
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2582(m, h)
	a = m.M
	o = 19571624
	if D&61440 == 32768 {
		goto h
	}
	p = o
i:
	if n != 0 {
		goto j
	}
	c = p
k:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	f = c
	goto a
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	y = Fn4600(m, l1, l1+16, x, 16947242, d+12, 0)
	a = m.M
	l = y
	goto c
f:
	C = Fn9277(m, j, b+8)
	a = m.M
	Fn2578(m, j)
	a = m.M
	n = C
	goto g
h:
	p = 19571608
	goto i
j:
	c = o
	goto k
}
func Fn8677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, s, b, t, d, k, u, v, w, x, y, z, l, A, g, n int32
	var h, B, e, C, i, D, o, p, q, c, r, f int32
	j = 0
	s = m.G0
	b = s - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 156
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	k = 4
	u = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&k != 0 {
		goto c
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, x, 16900702)
	a = m.M
	l = w
d:
	m.G0 = d + 16
	if l == 0 {
		f = j
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g = Fn3334(m, A, b+152)
	a = m.M
	if g == 0 {
		f = j
		goto a
	}
	n = 19571624
	h = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	C = Fn5825(m, g, e+12, h, h, 1, h, 2)
	a = m.M
	if C != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, _consts[113])) = 28
	o = -1
g:
	m.G0 = e + 16
	if o != 0 {
		c = n
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p&61440 != 32768 {
		c = n
		goto b
	}
	if p&73 != 0 {
		goto h
	}
	q = 19571624
i:
	c = q
b:
	Fn2582(m, g)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	f = c
a:
	m.G0 = b + 160
	return f
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	z = Fn4600(m, l1, l1+16, y, 16947242, d+12, 0)
	a = m.M
	l = z
	goto d
f:
	D = Fn9277(m, i, b+8)
	a = m.M
	Fn2578(m, i)
	a = m.M
	o = D
	goto g
h:
	q = 19571608
	goto i
}
func Fn8725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, d, i, e, j, f, k, l, n, o, b int32
	c = -2
	if l0 == 0 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != l0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 31 < uint32(e+-16180) {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 0 {
		goto d
	}
	if e == 16190 {
		goto b
	}
	b = c
a:
	return b
c:
	o = Fn8723(m, l0, l1+l2, l2)
	a = m.M
	if o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16210
	return -4
b:
	f = 0
	k = Fn8699(m, f, f, f)
	a = m.M
	l = Fn8699(m, k, l1, l2)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if l != n {
		b = -3
		goto a
	}
	goto c
d:
	if e != 16190 {
		goto c
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	b = 0
	goto a
}
func Fn8730(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, i, j, e, k, l, f, g, n, o, p, q, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[160])))
	if b != 16 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[162]))))
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(l)
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))) = uint16(f)
	h = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[160]))) = h
c:
	return
a:
	if b < 8 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(g+n))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[162]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[160])))
	h = q + -8
	goto b
}
func Fn8742(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var da, ar, cK, f, db, g, dc, j, dd, de, b, cL, bs, as, l, cI int32
	var df, bN, o, bt, bO, dg, bu, p, bP, dh, bQ, q, bR, di, bS, r int32
	var bv, bT, dj, s, bw, bU, dk, t, bV, dl, u, bW, dm, v, bX, dn int32
	var w, bY, do, x, bZ, dp, y, b0, dq, at, b1, dr, au, b2, ds, z int32
	var b3, dt, d, cM, A, b4, du, cN, av, dv, b5, B, dw, b6, C, dx int32
	var b7, D, dy, E, dz, F, dA, G, dB, H, dC, I, dD, J, dE, K int32
	var dF, L, dG, N, dH, O, dI, P, dJ, bx, dK, by, dL, cO, bz, dM int32
	var b8, bA, dN, cP, aw, dO, b9, ax, dP, ay, dQ, az, dR, aA, dS, aB int32
	var dT, aC, dU, aD, dV, aE, dW, aF, dX, aG, dY, aH, dZ, aI, d0, aJ int32
	var d1, ca, aK, d2, cb, aL, d3, cc, aM, d4, cd, aN, d5, aO, d6, aP int32
	var d7, aQ, d8, aR, d9, aS, ea, aT, eb, aU, ec, aV, ed, aW, ee, bB int32
	var ef, ce, eg, cQ, cR, cS, cT, cU, cV, cf, cW, eh, cX, bC, cY, h int32
	var ei, i, ej, k, ek, el, c, cZ, bD, aX, n, cJ, em, cg, Q, bE int32
	var ch, en, bF, R, ci, eo, cj, S, ck, ep, cl, T, bG, cm, eq, U int32
	var bH, cn, er, V, co, es, W, cp, et, X, cq, eu, Y, cr, ev, Z int32
	var cs, ew, aa, ct, ex, aY, cu, ey, aZ, cv, ez, ab, cw, eA, e, c0 int32
	var ac, cx, eB, c1, a0, eC, cy, ad, eD, cz, ae, eE, cA, af, eF, ag int32
	var eG, ah, eH, ai, eI, aj, eJ, ak, eK, al, eL, am, eM, an, eN, ao int32
	var eO, ap, eP, aq, eQ, bI, eR, bJ, eS, c2, bK, eT, cB, bL, eU, c3 int32
	var a1, eV, cC, a2, eW, a3, eX, a4, eY, a5, eZ, a6, e0, a7, e1, a8 int32
	var e2, a9, e3, ba, e4, bb, e5, bc, e6, bd, e7, be, e8, cD, bf, e9 int32
	var cE, bg, fa, cF, bh, fb, cG, bi, fc, bj, fd, bk, fe, bl, ff, bm int32
	var fg, bn, fh, bo, fi, bp, fj, bq, fk, br, fl, bM, fm, cH, fn, c4 int32
	var c5, c6, c7, c8 int32
	var c9 int64
	da = m.G0
	ar = da - 128
	m.G0 = ar
	cK = int32(uint32(l3) >> 6)
	if cK == 0 {
	} else {
		f = l0 + 12
		db = *(*int32)(unsafe.Add(a, uint32(f)))
		g = l0 + 8
		dc = *(*int32)(unsafe.Add(a, uint32(g)))
		j = l0 + 4
		dd = *(*int32)(unsafe.Add(a, uint32(j)))
		de = *(*int32)(unsafe.Add(a, uint32(l0)))
		b = l2
		cL = cK
		bs = db
		as = dc
		l = dd
		cI = de
		for {
			df = *(*int32)(unsafe.Add(a, uint32(b)))
			bN = 7
			o = base.I32_rotl(cI+df+((as^bs)&l^bs)+-680876936, bN) + l
			*(*int32)(unsafe.Add(a, uint32(l0))) = o
			bt = 4
			bO = b + bt
			dg = *(*int32)(unsafe.Add(a, uint32(bO)))
			bu = 12
			p = base.I32_rotl(bs+dg+((l^as)&o^as)+-389564586, bu) + o
			*(*int32)(unsafe.Add(a, uint32(f))) = p
			bP = b + 8
			dh = *(*int32)(unsafe.Add(a, uint32(bP)))
			bQ = 17
			q = base.I32_rotl(as+dh+((o^l)&p^l)+606105819, bQ) + p
			*(*int32)(unsafe.Add(a, uint32(g))) = q
			bR = b + bu
			di = *(*int32)(unsafe.Add(a, uint32(bR)))
			bS = 22
			r = base.I32_rotl(l+di+((p^o)&q^o)+-1044525330, bS) + q
			*(*int32)(unsafe.Add(a, uint32(j))) = r
			bv = 16
			bT = b + bv
			dj = *(*int32)(unsafe.Add(a, uint32(bT)))
			s = base.I32_rotl(o+dj+((q^p)&r^p)+-176418897, bN) + r
			*(*int32)(unsafe.Add(a, uint32(l0))) = s
			bw = 20
			bU = b + bw
			dk = *(*int32)(unsafe.Add(a, uint32(bU)))
			t = base.I32_rotl(p+dk+((r^q)&s^q)+1200080426, bu) + s
			*(*int32)(unsafe.Add(a, uint32(f))) = t
			bV = b + 24
			dl = *(*int32)(unsafe.Add(a, uint32(bV)))
			u = base.I32_rotl(dl+q+((s^r)&t^r)+-1473231341, bQ) + t
			*(*int32)(unsafe.Add(a, uint32(g))) = u
			bW = b + 28
			dm = *(*int32)(unsafe.Add(a, uint32(bW)))
			v = base.I32_rotl(dm+r+((t^s)&u^s)+-45705983, bS) + u
			*(*int32)(unsafe.Add(a, uint32(j))) = v
			bX = b + 32
			dn = *(*int32)(unsafe.Add(a, uint32(bX)))
			w = base.I32_rotl(dn+s+((u^t)&v^t)+1770035416, bN) + v
			*(*int32)(unsafe.Add(a, uint32(l0))) = w
			bY = b + 36
			do = *(*int32)(unsafe.Add(a, uint32(bY)))
			x = base.I32_rotl(do+t+((v^u)&w^u)+-1958414417, bu) + w
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			bZ = b + 40
			dp = *(*int32)(unsafe.Add(a, uint32(bZ)))
			y = base.I32_rotl(dp+u+((w^v)&x^v)+-42063, bQ) + x
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			b0 = b + 44
			dq = *(*int32)(unsafe.Add(a, uint32(b0)))
			at = base.I32_rotl(dq+v+((x^w)&y^w)+-1990404162, bS) + y
			*(*int32)(unsafe.Add(a, uint32(j))) = at
			b1 = b + 48
			dr = *(*int32)(unsafe.Add(a, uint32(b1)))
			au = base.I32_rotl(dr+w+((y^x)&at^x)+1804603682, bN) + at
			*(*int32)(unsafe.Add(a, uint32(l0))) = au
			b2 = b + 52
			ds = *(*int32)(unsafe.Add(a, uint32(b2)))
			z = base.I32_rotl(ds+x+((at^y)&au^y)+-40341101, bu) + au
			*(*int32)(unsafe.Add(a, uint32(f))) = z
			b3 = b + 56
			dt = *(*int32)(unsafe.Add(a, uint32(b3)))
			d = -1
			cM = z ^ d
			A = base.I32_rotl(dt+y+(z&au|at&cM)+-1502002290, bQ) + z
			*(*int32)(unsafe.Add(a, uint32(g))) = A
			b4 = b + 60
			du = *(*int32)(unsafe.Add(a, uint32(b4)))
			cN = A ^ d
			av = base.I32_rotl(du+at+(A&z|au&cN)+1236535329, bS) + A
			*(*int32)(unsafe.Add(a, uint32(j))) = av
			dv = *(*int32)(unsafe.Add(a, uint32(bO)))
			b5 = 5
			B = base.I32_rotl(dv+au+(av&z|A&cM)+-165796510, b5) + av
			*(*int32)(unsafe.Add(a, uint32(l0))) = B
			dw = *(*int32)(unsafe.Add(a, uint32(bV)))
			b6 = 9
			C = base.I32_rotl(dw+z+(B&A|av&cN)+-1069501632, b6) + B
			*(*int32)(unsafe.Add(a, uint32(f))) = C
			dx = *(*int32)(unsafe.Add(a, uint32(b0)))
			b7 = 14
			D = base.I32_rotl(dx+A+((C^B)&av^B)+643717713, b7) + C
			*(*int32)(unsafe.Add(a, uint32(g))) = D
			dy = *(*int32)(unsafe.Add(a, uint32(b)))
			E = base.I32_rotl(dy+av+((D^C)&B^C)+-373897302, bw) + D
			*(*int32)(unsafe.Add(a, uint32(j))) = E
			dz = *(*int32)(unsafe.Add(a, uint32(bU)))
			F = base.I32_rotl(dz+B+((E^D)&C^D)+-701558691, b5) + E
			*(*int32)(unsafe.Add(a, uint32(l0))) = F
			dA = *(*int32)(unsafe.Add(a, uint32(bZ)))
			G = base.I32_rotl(dA+C+((F^E)&D^E)+38016083, b6) + F
			*(*int32)(unsafe.Add(a, uint32(f))) = G
			dB = *(*int32)(unsafe.Add(a, uint32(b4)))
			H = base.I32_rotl(dB+D+((G^F)&E^F)+-660478335, b7) + G
			*(*int32)(unsafe.Add(a, uint32(g))) = H
			dC = *(*int32)(unsafe.Add(a, uint32(bT)))
			I = base.I32_rotl(dC+E+((H^G)&F^G)+-405537848, bw) + H
			*(*int32)(unsafe.Add(a, uint32(j))) = I
			dD = *(*int32)(unsafe.Add(a, uint32(bY)))
			J = base.I32_rotl(dD+F+((I^H)&G^H)+568446438, b5) + I
			*(*int32)(unsafe.Add(a, uint32(l0))) = J
			dE = *(*int32)(unsafe.Add(a, uint32(b3)))
			K = base.I32_rotl(dE+G+((J^I)&H^I)+-1019803690, b6) + J
			*(*int32)(unsafe.Add(a, uint32(f))) = K
			dF = *(*int32)(unsafe.Add(a, uint32(bR)))
			L = base.I32_rotl(dF+H+((K^J)&I^J)+-187363961, b7) + K
			*(*int32)(unsafe.Add(a, uint32(g))) = L
			dG = *(*int32)(unsafe.Add(a, uint32(bX)))
			N = base.I32_rotl(dG+I+((L^K)&J^K)+1163531501, bw) + L
			*(*int32)(unsafe.Add(a, uint32(j))) = N
			dH = *(*int32)(unsafe.Add(a, uint32(b2)))
			O = base.I32_rotl(dH+J+((N^L)&K^L)+-1444681467, b5) + N
			*(*int32)(unsafe.Add(a, uint32(l0))) = O
			dI = *(*int32)(unsafe.Add(a, uint32(bP)))
			P = base.I32_rotl(dI+K+((O^N)&L^N)+-51403784, b6) + O
			*(*int32)(unsafe.Add(a, uint32(f))) = P
			dJ = *(*int32)(unsafe.Add(a, uint32(bW)))
			bx = base.I32_rotl(dJ+L+((P^O)&N^O)+1735328473, b7) + P
			*(*int32)(unsafe.Add(a, uint32(g))) = bx
			dK = *(*int32)(unsafe.Add(a, uint32(b1)))
			by = base.I32_rotl(dK+N+((bx^P)&O^P)+-1926607734, bw) + bx
			*(*int32)(unsafe.Add(a, uint32(j))) = by
			dL = *(*int32)(unsafe.Add(a, uint32(bU)))
			cO = by ^ bx
			bz = base.I32_rotl(dL+O+(cO^P)+-378558, bt) + by
			*(*int32)(unsafe.Add(a, uint32(l0))) = bz
			dM = *(*int32)(unsafe.Add(a, uint32(bX)))
			b8 = 11
			bA = base.I32_rotl(dM+P+(bz^cO)+-2022574463, b8) + bz
			*(*int32)(unsafe.Add(a, uint32(f))) = bA
			dN = *(*int32)(unsafe.Add(a, uint32(b0)))
			cP = bA ^ bz
			aw = base.I32_rotl(dN+bx+(cP^by)+1839030562, bv) + bA
			*(*int32)(unsafe.Add(a, uint32(g))) = aw
			dO = *(*int32)(unsafe.Add(a, uint32(b3)))
			b9 = 23
			ax = base.I32_rotl(dO+by+(cP^aw)+-35309556, b9) + aw
			*(*int32)(unsafe.Add(a, uint32(j))) = ax
			dP = *(*int32)(unsafe.Add(a, uint32(bO)))
			ay = base.I32_rotl(dP+bz+(aw^bA^ax)+-1530992060, bt) + ax
			*(*int32)(unsafe.Add(a, uint32(l0))) = ay
			dQ = *(*int32)(unsafe.Add(a, uint32(bT)))
			az = base.I32_rotl(dQ+bA+(ax^aw^ay)+1272893353, b8) + ay
			*(*int32)(unsafe.Add(a, uint32(f))) = az
			dR = *(*int32)(unsafe.Add(a, uint32(bW)))
			aA = base.I32_rotl(dR+aw+(ay^ax^az)+-155497632, bv) + az
			*(*int32)(unsafe.Add(a, uint32(g))) = aA
			dS = *(*int32)(unsafe.Add(a, uint32(bZ)))
			aB = base.I32_rotl(dS+ax+(az^ay^aA)+-1094730640, b9) + aA
			*(*int32)(unsafe.Add(a, uint32(j))) = aB
			dT = *(*int32)(unsafe.Add(a, uint32(b2)))
			aC = base.I32_rotl(dT+ay+(aA^az^aB)+681279174, bt) + aB
			*(*int32)(unsafe.Add(a, uint32(l0))) = aC
			dU = *(*int32)(unsafe.Add(a, uint32(b)))
			aD = base.I32_rotl(dU+az+(aB^aA^aC)+-358537222, b8) + aC
			*(*int32)(unsafe.Add(a, uint32(f))) = aD
			dV = *(*int32)(unsafe.Add(a, uint32(bR)))
			aE = base.I32_rotl(dV+aA+(aC^aB^aD)+-722521979, bv) + aD
			*(*int32)(unsafe.Add(a, uint32(g))) = aE
			dW = *(*int32)(unsafe.Add(a, uint32(bV)))
			aF = base.I32_rotl(dW+aB+(aD^aC^aE)+76029189, b9) + aE
			*(*int32)(unsafe.Add(a, uint32(j))) = aF
			dX = *(*int32)(unsafe.Add(a, uint32(bY)))
			aG = base.I32_rotl(dX+aC+(aE^aD^aF)+-640364487, bt) + aF
			*(*int32)(unsafe.Add(a, uint32(l0))) = aG
			dY = *(*int32)(unsafe.Add(a, uint32(b1)))
			aH = base.I32_rotl(dY+aD+(aF^aE^aG)+-421815835, b8) + aG
			*(*int32)(unsafe.Add(a, uint32(f))) = aH
			dZ = *(*int32)(unsafe.Add(a, uint32(b4)))
			aI = base.I32_rotl(dZ+aE+(aG^aF^aH)+530742520, bv) + aH
			*(*int32)(unsafe.Add(a, uint32(g))) = aI
			d0 = *(*int32)(unsafe.Add(a, uint32(bP)))
			aJ = base.I32_rotl(d0+aF+(aH^aG^aI)+-995338651, b9) + aI
			*(*int32)(unsafe.Add(a, uint32(j))) = aJ
			d1 = *(*int32)(unsafe.Add(a, uint32(b)))
			ca = 6
			aK = base.I32_rotl(d1+aG+(aJ|(aH^d)^aI)+-198630844, ca) + aJ
			*(*int32)(unsafe.Add(a, uint32(l0))) = aK
			d2 = *(*int32)(unsafe.Add(a, uint32(bW)))
			cb = 10
			aL = base.I32_rotl(d2+aH+(aK|(aI^d)^aJ)+1126891415, cb) + aK
			*(*int32)(unsafe.Add(a, uint32(f))) = aL
			d3 = *(*int32)(unsafe.Add(a, uint32(b3)))
			cc = 15
			aM = base.I32_rotl(d3+aI+(aL|(aJ^d)^aK)+-1416354905, cc) + aL
			*(*int32)(unsafe.Add(a, uint32(g))) = aM
			d4 = *(*int32)(unsafe.Add(a, uint32(bU)))
			cd = 21
			aN = base.I32_rotl(d4+aJ+(aM|(aK^d)^aL)+-57434055, cd) + aM
			*(*int32)(unsafe.Add(a, uint32(j))) = aN
			d5 = *(*int32)(unsafe.Add(a, uint32(b1)))
			aO = base.I32_rotl(d5+aK+(aN|(aL^d)^aM)+1700485571, ca) + aN
			*(*int32)(unsafe.Add(a, uint32(l0))) = aO
			d6 = *(*int32)(unsafe.Add(a, uint32(bR)))
			aP = base.I32_rotl(d6+aL+(aO|(aM^d)^aN)+-1894986606, cb) + aO
			*(*int32)(unsafe.Add(a, uint32(f))) = aP
			d7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
			aQ = base.I32_rotl(d7+aM+(aP|(aN^d)^aO)+-1051523, cc) + aP
			*(*int32)(unsafe.Add(a, uint32(g))) = aQ
			d8 = *(*int32)(unsafe.Add(a, uint32(bO)))
			aR = base.I32_rotl(d8+aN+(aQ|(aO^d)^aP)+-2054922799, cd) + aQ
			*(*int32)(unsafe.Add(a, uint32(j))) = aR
			d9 = *(*int32)(unsafe.Add(a, uint32(bX)))
			aS = base.I32_rotl(d9+aO+(aR|(aP^d)^aQ)+1873313359, ca) + aR
			*(*int32)(unsafe.Add(a, uint32(l0))) = aS
			ea = *(*int32)(unsafe.Add(a, uint32(b4)))
			aT = base.I32_rotl(ea+aP+(aS|(aQ^d)^aR)+-30611744, cb) + aS
			*(*int32)(unsafe.Add(a, uint32(f))) = aT
			eb = *(*int32)(unsafe.Add(a, uint32(bV)))
			aU = base.I32_rotl(eb+aQ+(aT|(aR^d)^aS)+-1560198380, cc) + aT
			*(*int32)(unsafe.Add(a, uint32(g))) = aU
			ec = *(*int32)(unsafe.Add(a, uint32(b2)))
			aV = base.I32_rotl(ec+aR+(aU|(aS^d)^aT)+1309151649, cd) + aU
			*(*int32)(unsafe.Add(a, uint32(j))) = aV
			ed = *(*int32)(unsafe.Add(a, uint32(bT)))
			aW = base.I32_rotl(ed+aS+(aV|(aT^d)^aU)+-145523070, ca) + aV
			*(*int32)(unsafe.Add(a, uint32(l0))) = aW
			ee = *(*int32)(unsafe.Add(a, uint32(b0)))
			bB = base.I32_rotl(ee+aT+(aW|(aU^d)^aV)+-1120210379, cb) + aW
			*(*int32)(unsafe.Add(a, uint32(f))) = bB
			ef = *(*int32)(unsafe.Add(a, uint32(bP)))
			ce = base.I32_rotl(ef+aU+(bB|(aV^d)^aW)+718787259, cc) + bB
			*(*int32)(unsafe.Add(a, uint32(g))) = ce
			eg = *(*int32)(unsafe.Add(a, uint32(bY)))
			cQ = bB + bs
			*(*int32)(unsafe.Add(a, uint32(f))) = cQ
			cR = ce + as
			*(*int32)(unsafe.Add(a, uint32(g))) = cR
			cS = aW + cI
			*(*int32)(unsafe.Add(a, uint32(l0))) = cS
			cT = ce + l + base.I32_rotl(eg+aV+(ce|(aW^d)^bB)+-343485551, cd)
			*(*int32)(unsafe.Add(a, uint32(j))) = cT
			cU = cL + d
			if cU != 0 {
				b = b + 64
				cL = cU
				bs = cQ
				as = cR
				l = cT
				cI = cS
				continue
			}
			break
			break
		}
	}
	cV = 0
	base.MemoryFill(m, ar, cV, int32(128))
	cf = l3 & 63
	if cf == cV {
	} else {
		base.MemoryCopy(m, ar, l2+l3&-64, cf)
	}
	cW = ar + cf
	eh = 128
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(eh)
	cX = cW + 1
	c9 = l1 + base.I64_extend_i32_u(l3)
	bC = (55 - base.I32_wrap_i64(c9)) & 63
	if bC == 0 {
	} else {
		if bC == 0 {
		} else {
			base.MemoryFill(m, cX, int32(0), bC)
		}
	}
	*(*int64)(unsafe.Add(a, uint32(cX+bC))) = c9 << 3
	cY = int32(uint32(cf+bC+9) >> 6)
	if cY == 0 {
	} else {
		h = l0 + 12
		ei = *(*int32)(unsafe.Add(a, uint32(h)))
		i = l0 + 8
		ej = *(*int32)(unsafe.Add(a, uint32(i)))
		k = l0 + 4
		ek = *(*int32)(unsafe.Add(a, uint32(k)))
		el = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = ar
		cZ = cY
		bD = ei
		aX = ej
		n = ek
		cJ = el
		for {
			em = *(*int32)(unsafe.Add(a, uint32(c)))
			cg = 7
			Q = base.I32_rotl(cJ+em+((aX^bD)&n^bD)+-680876936, cg) + n
			*(*int32)(unsafe.Add(a, uint32(l0))) = Q
			bE = 4
			ch = c + bE
			en = *(*int32)(unsafe.Add(a, uint32(ch)))
			bF = 12
			R = base.I32_rotl(bD+en+((n^aX)&Q^aX)+-389564586, bF) + Q
			*(*int32)(unsafe.Add(a, uint32(h))) = R
			ci = c + 8
			eo = *(*int32)(unsafe.Add(a, uint32(ci)))
			cj = 17
			S = base.I32_rotl(aX+eo+((Q^n)&R^n)+606105819, cj) + R
			*(*int32)(unsafe.Add(a, uint32(i))) = S
			ck = c + bF
			ep = *(*int32)(unsafe.Add(a, uint32(ck)))
			cl = 22
			T = base.I32_rotl(n+ep+((R^Q)&S^Q)+-1044525330, cl) + S
			*(*int32)(unsafe.Add(a, uint32(k))) = T
			bG = 16
			cm = c + bG
			eq = *(*int32)(unsafe.Add(a, uint32(cm)))
			U = base.I32_rotl(Q+eq+((S^R)&T^R)+-176418897, cg) + T
			*(*int32)(unsafe.Add(a, uint32(l0))) = U
			bH = 20
			cn = c + bH
			er = *(*int32)(unsafe.Add(a, uint32(cn)))
			V = base.I32_rotl(R+er+((T^S)&U^S)+1200080426, bF) + U
			*(*int32)(unsafe.Add(a, uint32(h))) = V
			co = c + 24
			es = *(*int32)(unsafe.Add(a, uint32(co)))
			W = base.I32_rotl(es+S+((U^T)&V^T)+-1473231341, cj) + V
			*(*int32)(unsafe.Add(a, uint32(i))) = W
			cp = c + 28
			et = *(*int32)(unsafe.Add(a, uint32(cp)))
			X = base.I32_rotl(et+T+((V^U)&W^U)+-45705983, cl) + W
			*(*int32)(unsafe.Add(a, uint32(k))) = X
			cq = c + 32
			eu = *(*int32)(unsafe.Add(a, uint32(cq)))
			Y = base.I32_rotl(eu+U+((W^V)&X^V)+1770035416, cg) + X
			*(*int32)(unsafe.Add(a, uint32(l0))) = Y
			cr = c + 36
			ev = *(*int32)(unsafe.Add(a, uint32(cr)))
			Z = base.I32_rotl(ev+V+((X^W)&Y^W)+-1958414417, bF) + Y
			*(*int32)(unsafe.Add(a, uint32(h))) = Z
			cs = c + 40
			ew = *(*int32)(unsafe.Add(a, uint32(cs)))
			aa = base.I32_rotl(ew+W+((Y^X)&Z^X)+-42063, cj) + Z
			*(*int32)(unsafe.Add(a, uint32(i))) = aa
			ct = c + 44
			ex = *(*int32)(unsafe.Add(a, uint32(ct)))
			aY = base.I32_rotl(ex+X+((Z^Y)&aa^Y)+-1990404162, cl) + aa
			*(*int32)(unsafe.Add(a, uint32(k))) = aY
			cu = c + 48
			ey = *(*int32)(unsafe.Add(a, uint32(cu)))
			aZ = base.I32_rotl(ey+Y+((aa^Z)&aY^Z)+1804603682, cg) + aY
			*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
			cv = c + 52
			ez = *(*int32)(unsafe.Add(a, uint32(cv)))
			ab = base.I32_rotl(ez+Z+((aY^aa)&aZ^aa)+-40341101, bF) + aZ
			*(*int32)(unsafe.Add(a, uint32(h))) = ab
			cw = c + 56
			eA = *(*int32)(unsafe.Add(a, uint32(cw)))
			e = -1
			c0 = ab ^ e
			ac = base.I32_rotl(eA+aa+(ab&aZ|aY&c0)+-1502002290, cj) + ab
			*(*int32)(unsafe.Add(a, uint32(i))) = ac
			cx = c + 60
			eB = *(*int32)(unsafe.Add(a, uint32(cx)))
			c1 = ac ^ e
			a0 = base.I32_rotl(eB+aY+(ac&ab|aZ&c1)+1236535329, cl) + ac
			*(*int32)(unsafe.Add(a, uint32(k))) = a0
			eC = *(*int32)(unsafe.Add(a, uint32(ch)))
			cy = 5
			ad = base.I32_rotl(eC+aZ+(a0&ab|ac&c0)+-165796510, cy) + a0
			*(*int32)(unsafe.Add(a, uint32(l0))) = ad
			eD = *(*int32)(unsafe.Add(a, uint32(co)))
			cz = 9
			ae = base.I32_rotl(eD+ab+(ad&ac|a0&c1)+-1069501632, cz) + ad
			*(*int32)(unsafe.Add(a, uint32(h))) = ae
			eE = *(*int32)(unsafe.Add(a, uint32(ct)))
			cA = 14
			af = base.I32_rotl(eE+ac+((ae^ad)&a0^ad)+643717713, cA) + ae
			*(*int32)(unsafe.Add(a, uint32(i))) = af
			eF = *(*int32)(unsafe.Add(a, uint32(c)))
			ag = base.I32_rotl(eF+a0+((af^ae)&ad^ae)+-373897302, bH) + af
			*(*int32)(unsafe.Add(a, uint32(k))) = ag
			eG = *(*int32)(unsafe.Add(a, uint32(cn)))
			ah = base.I32_rotl(eG+ad+((ag^af)&ae^af)+-701558691, cy) + ag
			*(*int32)(unsafe.Add(a, uint32(l0))) = ah
			eH = *(*int32)(unsafe.Add(a, uint32(cs)))
			ai = base.I32_rotl(eH+ae+((ah^ag)&af^ag)+38016083, cz) + ah
			*(*int32)(unsafe.Add(a, uint32(h))) = ai
			eI = *(*int32)(unsafe.Add(a, uint32(cx)))
			aj = base.I32_rotl(eI+af+((ai^ah)&ag^ah)+-660478335, cA) + ai
			*(*int32)(unsafe.Add(a, uint32(i))) = aj
			eJ = *(*int32)(unsafe.Add(a, uint32(cm)))
			ak = base.I32_rotl(eJ+ag+((aj^ai)&ah^ai)+-405537848, bH) + aj
			*(*int32)(unsafe.Add(a, uint32(k))) = ak
			eK = *(*int32)(unsafe.Add(a, uint32(cr)))
			al = base.I32_rotl(eK+ah+((ak^aj)&ai^aj)+568446438, cy) + ak
			*(*int32)(unsafe.Add(a, uint32(l0))) = al
			eL = *(*int32)(unsafe.Add(a, uint32(cw)))
			am = base.I32_rotl(eL+ai+((al^ak)&aj^ak)+-1019803690, cz) + al
			*(*int32)(unsafe.Add(a, uint32(h))) = am
			eM = *(*int32)(unsafe.Add(a, uint32(ck)))
			an = base.I32_rotl(eM+aj+((am^al)&ak^al)+-187363961, cA) + am
			*(*int32)(unsafe.Add(a, uint32(i))) = an
			eN = *(*int32)(unsafe.Add(a, uint32(cq)))
			ao = base.I32_rotl(eN+ak+((an^am)&al^am)+1163531501, bH) + an
			*(*int32)(unsafe.Add(a, uint32(k))) = ao
			eO = *(*int32)(unsafe.Add(a, uint32(cv)))
			ap = base.I32_rotl(eO+al+((ao^an)&am^an)+-1444681467, cy) + ao
			*(*int32)(unsafe.Add(a, uint32(l0))) = ap
			eP = *(*int32)(unsafe.Add(a, uint32(ci)))
			aq = base.I32_rotl(eP+am+((ap^ao)&an^ao)+-51403784, cz) + ap
			*(*int32)(unsafe.Add(a, uint32(h))) = aq
			eQ = *(*int32)(unsafe.Add(a, uint32(cp)))
			bI = base.I32_rotl(eQ+an+((aq^ap)&ao^ap)+1735328473, cA) + aq
			*(*int32)(unsafe.Add(a, uint32(i))) = bI
			eR = *(*int32)(unsafe.Add(a, uint32(cu)))
			bJ = base.I32_rotl(eR+ao+((bI^aq)&ap^aq)+-1926607734, bH) + bI
			*(*int32)(unsafe.Add(a, uint32(k))) = bJ
			eS = *(*int32)(unsafe.Add(a, uint32(cn)))
			c2 = bJ ^ bI
			bK = base.I32_rotl(eS+ap+(c2^aq)+-378558, bE) + bJ
			*(*int32)(unsafe.Add(a, uint32(l0))) = bK
			eT = *(*int32)(unsafe.Add(a, uint32(cq)))
			cB = 11
			bL = base.I32_rotl(eT+aq+(bK^c2)+-2022574463, cB) + bK
			*(*int32)(unsafe.Add(a, uint32(h))) = bL
			eU = *(*int32)(unsafe.Add(a, uint32(ct)))
			c3 = bL ^ bK
			a1 = base.I32_rotl(eU+bI+(c3^bJ)+1839030562, bG) + bL
			*(*int32)(unsafe.Add(a, uint32(i))) = a1
			eV = *(*int32)(unsafe.Add(a, uint32(cw)))
			cC = 23
			a2 = base.I32_rotl(eV+bJ+(c3^a1)+-35309556, cC) + a1
			*(*int32)(unsafe.Add(a, uint32(k))) = a2
			eW = *(*int32)(unsafe.Add(a, uint32(ch)))
			a3 = base.I32_rotl(eW+bK+(a1^bL^a2)+-1530992060, bE) + a2
			*(*int32)(unsafe.Add(a, uint32(l0))) = a3
			eX = *(*int32)(unsafe.Add(a, uint32(cm)))
			a4 = base.I32_rotl(eX+bL+(a2^a1^a3)+1272893353, cB) + a3
			*(*int32)(unsafe.Add(a, uint32(h))) = a4
			eY = *(*int32)(unsafe.Add(a, uint32(cp)))
			a5 = base.I32_rotl(eY+a1+(a3^a2^a4)+-155497632, bG) + a4
			*(*int32)(unsafe.Add(a, uint32(i))) = a5
			eZ = *(*int32)(unsafe.Add(a, uint32(cs)))
			a6 = base.I32_rotl(eZ+a2+(a4^a3^a5)+-1094730640, cC) + a5
			*(*int32)(unsafe.Add(a, uint32(k))) = a6
			e0 = *(*int32)(unsafe.Add(a, uint32(cv)))
			a7 = base.I32_rotl(e0+a3+(a5^a4^a6)+681279174, bE) + a6
			*(*int32)(unsafe.Add(a, uint32(l0))) = a7
			e1 = *(*int32)(unsafe.Add(a, uint32(c)))
			a8 = base.I32_rotl(e1+a4+(a6^a5^a7)+-358537222, cB) + a7
			*(*int32)(unsafe.Add(a, uint32(h))) = a8
			e2 = *(*int32)(unsafe.Add(a, uint32(ck)))
			a9 = base.I32_rotl(e2+a5+(a7^a6^a8)+-722521979, bG) + a8
			*(*int32)(unsafe.Add(a, uint32(i))) = a9
			e3 = *(*int32)(unsafe.Add(a, uint32(co)))
			ba = base.I32_rotl(e3+a6+(a8^a7^a9)+76029189, cC) + a9
			*(*int32)(unsafe.Add(a, uint32(k))) = ba
			e4 = *(*int32)(unsafe.Add(a, uint32(cr)))
			bb = base.I32_rotl(e4+a7+(a9^a8^ba)+-640364487, bE) + ba
			*(*int32)(unsafe.Add(a, uint32(l0))) = bb
			e5 = *(*int32)(unsafe.Add(a, uint32(cu)))
			bc = base.I32_rotl(e5+a8+(ba^a9^bb)+-421815835, cB) + bb
			*(*int32)(unsafe.Add(a, uint32(h))) = bc
			e6 = *(*int32)(unsafe.Add(a, uint32(cx)))
			bd = base.I32_rotl(e6+a9+(bb^ba^bc)+530742520, bG) + bc
			*(*int32)(unsafe.Add(a, uint32(i))) = bd
			e7 = *(*int32)(unsafe.Add(a, uint32(ci)))
			be = base.I32_rotl(e7+ba+(bc^bb^bd)+-995338651, cC) + bd
			*(*int32)(unsafe.Add(a, uint32(k))) = be
			e8 = *(*int32)(unsafe.Add(a, uint32(c)))
			cD = 6
			bf = base.I32_rotl(e8+bb+(be|(bc^e)^bd)+-198630844, cD) + be
			*(*int32)(unsafe.Add(a, uint32(l0))) = bf
			e9 = *(*int32)(unsafe.Add(a, uint32(cp)))
			cE = 10
			bg = base.I32_rotl(e9+bc+(bf|(bd^e)^be)+1126891415, cE) + bf
			*(*int32)(unsafe.Add(a, uint32(h))) = bg
			fa = *(*int32)(unsafe.Add(a, uint32(cw)))
			cF = 15
			bh = base.I32_rotl(fa+bd+(bg|(be^e)^bf)+-1416354905, cF) + bg
			*(*int32)(unsafe.Add(a, uint32(i))) = bh
			fb = *(*int32)(unsafe.Add(a, uint32(cn)))
			cG = 21
			bi = base.I32_rotl(fb+be+(bh|(bf^e)^bg)+-57434055, cG) + bh
			*(*int32)(unsafe.Add(a, uint32(k))) = bi
			fc = *(*int32)(unsafe.Add(a, uint32(cu)))
			bj = base.I32_rotl(fc+bf+(bi|(bg^e)^bh)+1700485571, cD) + bi
			*(*int32)(unsafe.Add(a, uint32(l0))) = bj
			fd = *(*int32)(unsafe.Add(a, uint32(ck)))
			bk = base.I32_rotl(fd+bg+(bj|(bh^e)^bi)+-1894986606, cE) + bj
			*(*int32)(unsafe.Add(a, uint32(h))) = bk
			fe = *(*int32)(unsafe.Add(a, uint32(cs)))
			bl = base.I32_rotl(fe+bh+(bk|(bi^e)^bj)+-1051523, cF) + bk
			*(*int32)(unsafe.Add(a, uint32(i))) = bl
			ff = *(*int32)(unsafe.Add(a, uint32(ch)))
			bm = base.I32_rotl(ff+bi+(bl|(bj^e)^bk)+-2054922799, cG) + bl
			*(*int32)(unsafe.Add(a, uint32(k))) = bm
			fg = *(*int32)(unsafe.Add(a, uint32(cq)))
			bn = base.I32_rotl(fg+bj+(bm|(bk^e)^bl)+1873313359, cD) + bm
			*(*int32)(unsafe.Add(a, uint32(l0))) = bn
			fh = *(*int32)(unsafe.Add(a, uint32(cx)))
			bo = base.I32_rotl(fh+bk+(bn|(bl^e)^bm)+-30611744, cE) + bn
			*(*int32)(unsafe.Add(a, uint32(h))) = bo
			fi = *(*int32)(unsafe.Add(a, uint32(co)))
			bp = base.I32_rotl(fi+bl+(bo|(bm^e)^bn)+-1560198380, cF) + bo
			*(*int32)(unsafe.Add(a, uint32(i))) = bp
			fj = *(*int32)(unsafe.Add(a, uint32(cv)))
			bq = base.I32_rotl(fj+bm+(bp|(bn^e)^bo)+1309151649, cG) + bp
			*(*int32)(unsafe.Add(a, uint32(k))) = bq
			fk = *(*int32)(unsafe.Add(a, uint32(cm)))
			br = base.I32_rotl(fk+bn+(bq|(bo^e)^bp)+-145523070, cD) + bq
			*(*int32)(unsafe.Add(a, uint32(l0))) = br
			fl = *(*int32)(unsafe.Add(a, uint32(ct)))
			bM = base.I32_rotl(fl+bo+(br|(bp^e)^bq)+-1120210379, cE) + br
			*(*int32)(unsafe.Add(a, uint32(h))) = bM
			fm = *(*int32)(unsafe.Add(a, uint32(ci)))
			cH = base.I32_rotl(fm+bp+(bM|(bq^e)^br)+718787259, cF) + bM
			*(*int32)(unsafe.Add(a, uint32(i))) = cH
			fn = *(*int32)(unsafe.Add(a, uint32(cr)))
			c4 = bM + bD
			*(*int32)(unsafe.Add(a, uint32(h))) = c4
			c5 = cH + aX
			*(*int32)(unsafe.Add(a, uint32(i))) = c5
			c6 = br + cJ
			*(*int32)(unsafe.Add(a, uint32(l0))) = c6
			c7 = cH + n + base.I32_rotl(fn+bq+(cH|(br^e)^bM)+-343485551, cG)
			*(*int32)(unsafe.Add(a, uint32(k))) = c7
			c8 = cZ + e
			if c8 != 0 {
				c = c + 64
				cZ = c8
				bD = c4
				aX = c5
				n = c7
				cJ = c6
				continue
			}
			break
			break
		}
	}
	m.G0 = ar + 128
	return
}
func Fn8750(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, c, d, a, j, f, g, k, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 16
	d = -16711936
	a = 8
	*(*int32)(unsafe.Add(b, uint32(l1))) = int32(uint32((e^base.I32_rotr(e, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(e, a)
	j = 4
	f = *(*int32)(unsafe.Add(b, uint32(l0+j)))
	*(*int32)(unsafe.Add(b, uint32(l1+j))) = int32(uint32((f^base.I32_rotr(f, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(f, a)
	g = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	*(*int32)(unsafe.Add(b, uint32(l1+a))) = int32(uint32((g^base.I32_rotr(g, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(g, a)
	k = 12
	h = *(*int32)(unsafe.Add(b, uint32(l0+k)))
	*(*int32)(unsafe.Add(b, uint32(l1+k))) = int32(uint32((h^base.I32_rotr(h, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(h, a)
	i = *(*int32)(unsafe.Add(b, uint32(l0+c)))
	*(*int32)(unsafe.Add(b, uint32(l1+c))) = int32(uint32((i^base.I32_rotr(i, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(i, a)
	return
}
func Fn8841(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var l, b, d, h, c, n, e, o, p, q, f, i, g, j, r, s int32
	var k int32
	l = m.G0
	b = l - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	d = base.I32_wrap_i64(l1)
	if d == 0 {
		goto a
	}
	h = d & 3
	if uint32(d) < 4 {
		i = 0
		goto b
	}
	c = 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(n+c))) = uint8(e)
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(o+c+1))) = uint8(e)
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(p+c+2))) = uint8(e)
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(q+c+3))) = uint8(e)
	f = c + 4
	if d&-4 != f {
		c = f
		goto c
	}
	if h == 0 {
		goto a
	}
	i = f
b:
	g = i
	j = h
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(r+g))) = uint8(s)
	k = j + -1
	if k != 0 {
		g = g + 1
		j = k
		goto d
	}
a:
	return
}
func Fn8883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, g, c, h, i, d, j, k, l, n, o, e int32
	b = l0 + 248
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if g != 0 {
		goto b
	}
	c = 4457
c:
	h = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0+168, l0+164, f)
	a = m.M
	if h != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn8887(m, l0, i)
	a = m.M
	if d != 0 {
		e = d
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(j+131))) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0+296)))
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4462
	n = Fn8889(m, l0, l1, l2, l3)
	a = m.M
	return n
a:
	return e
b:
	c = 4456
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4463
	o = Fn8890(m, l0, l1, l2, l3)
	a = m.M
	e = o
	goto a
}
func Fn8894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, c, k, d, l, e, n, f, g, h, i int32
	if l0 == 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	i = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0+388))) = i
	return 1
a:
	return 0
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	j = Fn9540(m, l1)
	a = m.M
	c = j + 1
d:
	k = *(*int32)(unsafe.Add(a, uint32(b+88)))
	d = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if uint32(c) <= uint32(k-d) {
		goto e
	}
	l = Fn8878(m, b+80)
	a = m.M
	if l != 0 {
		goto d
	}
	goto a
e:
	if c == 0 {
		goto f
	}
	base.MemoryCopy(m, d, l1, c)
f:
	e = b + 92
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	f = n + c
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	g = b + 96
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if h != 0 {
		i = h
		goto c
	}
	goto a
	goto a
}
func Fn8932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	d = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	switch e {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
		b = d
	}
a:
	return b
c:
	if l1 == 0 {
		goto f
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+528))))
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 37
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 36
	return 0
e:
	if l1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 33
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 44
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0+520))) = 2
	return 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0+520))) = 2
	b = d
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+520))) = 3
	return 1
}
func Fn8987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aj, f, ak, al, D, E, j, am, F, an, ao, G, H, b, k int32
	var I, l, n, J, o, K, L, N, p, q, O, ap, d, P, aq, Q int32
	var R, S, ar, as, r, s, T, U, g, t, at, au, av, V, W, c int32
	var u, X, v, w, Y, x, Z, aa, ab, y, z, ac, aw, e, ad, ax int32
	var ae, af, ag, ay, az, A, B, ah, ai, h, i int32
	C = 0
	aj = m.G0
	f = aj - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	D = Fn8986(m, l0, ak, f+12, l2, l3, base.B2i32(al == C), C)
	a = m.M
	if D != 0 {
		i = D
		goto a
	}
	E = 0
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == E {
		i = E
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+516)))
	if am == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4477
	F = 1
	an = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	G = Fn8976(m, l0, F, an, j, l2, l3, base.B2i32(ao == 0), F)
	a = m.M
	if G != 0 {
		g = G
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	if H == 0 {
		goto d
	}
	b = H
g:
	k = b + 4
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	l = b + 36
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(b+24)))
	o = J + 1
	K = n + o
	if I == K {
		goto d
	}
	L = 1
	N = b + 8
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(-2-J) < uint32(p) {
		g = L
		goto b
	}
	q = p + o
	O = b + 40
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(q) <= uint32(ap-n) {
		r = K
		s = p
		T = I
		goto h
	}
	d = Fn8965(m, l0, n, q, 3418)
	a = m.M
	if d == 0 {
		g = L
		goto b
	}
	P = b + 12
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if aq != Q {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = d
i:
	R = b + 16
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = d + (S - Q)
j:
	*(*int32)(unsafe.Add(a, uint32(O))) = d + q
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	r = d + o
	s = ar
	T = as
h:
	if s == 0 {
		goto k
	}
	base.MemoryCopy(m, r, T, s)
k:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U != 0 {
		b = U
		goto g
	}
d:
	g = 0
b:
	i = g
a:
	m.G0 = f + 16
	return i
f:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4470
	t = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0+516)))
	au = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	V = Fn8976(m, l0, base.B2i32(at != t), au, j, l2, l3, base.B2i32(av == t), t)
	a = m.M
	if V != 0 {
		h = V
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	if W == 0 {
		goto e
	}
	c = W
l:
	u = c + 4
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	v = c + 36
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+24)))
	x = Y + 1
	Z = w + x
	if X == Z {
		goto e
	}
	aa = 1
	ab = c + 8
	y = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(-2-Y) < uint32(y) {
		h = aa
		goto c
	}
	z = y + x
	ac = c + 40
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(z) <= uint32(aw-w) {
		A = Z
		B = y
		ah = X
		goto m
	}
	e = Fn8965(m, l0, w, z, 3418)
	a = m.M
	if e == 0 {
		h = aa
		goto c
	}
	ad = c + 12
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if ax != ae {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = e
n:
	af = c + 16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = e + (ag - ae)
o:
	*(*int32)(unsafe.Add(a, uint32(ac))) = e + z
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	A = e + x
	B = ay
	ah = az
m:
	if B == 0 {
		goto p
	}
	base.MemoryCopy(m, A, ah, B)
p:
	*(*int32)(unsafe.Add(a, uint32(u))) = A
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai != 0 {
		c = ai
		goto l
	}
e:
	h = 0
c:
	i = h
	goto a
}
func Fn9038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, e, c int32
	switch l1 + -15 {
	case 0:
		c = 39
		goto a
	default:
	case 3, 26:
		goto c
	case 8:
		goto d
	case 15:
		goto e
	case 16:
		goto f
	case 17:
		goto g
	}
	if l1 != 28 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e != 0 {
		goto b
	}
	return 59
a:
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4523
	return 54
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4523
	return 52
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4523
	return 53
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4523
	return 51
d:
	b = l0 + 4
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	return 44
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4481
	c = -1
	goto a
}
func Fn9092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var c, f, g, a, h, b, o, d, i, j, k, l, n int32
	c = 1
	f = l1 + c
	g = f ^ -1 + l2
	if g < c {
		n = c
		goto c
	}
	a = f
	h = g
d:
	b = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	o = int32(*(*uint8)(unsafe.Add(e, uint32(l0+72+b))))
	d = o + -9
	if 26 < uint32(d) {
		goto b
	}
	i = int32(1) << (uint(d) % 32)
	if i&132499443 != 0 {
		goto a
	}
	j = base.I32_extend8_s(b)
	if i&139264 != 0 {
		goto e
	}
	if d != 12 {
		goto b
	}
	if j != 9 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(e, uint32(l3))) = a
	return 0
c:
	return n
g:
	n = k
	goto c
a:
	k = 1
	l = h + -1
	if 0 < l {
		a = a + k
		h = l
		goto d
	}
	goto g
b:
	if b == 64 {
		goto a
	}
	if b != 36 {
		goto f
	}
	goto a
e:
	if -1 < j {
		goto a
	}
	goto b
	goto b
}
func Fn9104(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, b, d, e, h, i, j, f, k, l, a int32
	g = 1
	b = int32(*(*int8)(unsafe.Add(c, uint32(l1+2))))
	if -1 < b {
		a = g
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	if d != 239 {
		goto d
	}
	e = 1
	h = 191
	i = int32(*(*uint8)(unsafe.Add(c, uint32(l1+e))))
	if i != h {
		goto e
	}
	if uint32(b) <= 4294967229 {
		k = h
		goto b
	}
	a = e
a:
	return a
b:
	if d == 237 {
		goto f
	}
	l = 191
g:
	a = base.B2i32(uint32(l) < uint32(k&255))
	goto a
c:
	if -1 < base.I32_extend8_s(f) {
		a = 1
		goto a
	}
	k = f
	goto b
e:
	if 4294967231 < uint32(b) {
		a = e
		goto a
	}
	f = i
	goto c
d:
	if 4294967231 < uint32(b) {
		a = g
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l1+1))))
	if d != 224 {
		f = j
		goto c
	}
	return base.B2i32(uint32((j+64)&255) < 224)
f:
	l = 159
	goto g
}
func Fn9121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, f, g, h, e, i, j, c int32
	a = l1
c:
	d = 2
	f = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	switch f + -216 {
	case 0, 1, 2, 3:
		goto d
	case 4, 5, 6, 7:
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		c = d
		goto b
	case 39:
		goto e
	default:
	}
	if f != 0 {
		c = d
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+g))))
	e = (h + -5) & 255
	if 25 <= uint32(e) {
		goto a
	}
	if int32(base.Ui32(int32(25034759))>>(uint(e)%32))&1 == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[163]))))
	a = a + i
	goto c
b:
	a = a + c
	goto c
a:
	return a - l1
e:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if uint32(j) <= 253 {
		c = d
		goto b
	}
	goto a
d:
	c = 4
	goto b
}
func Fn9149(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, f, g, h, e, i, j, c int32
	a = l1
c:
	d = 2
	f = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch f + -216 {
	case 0, 1, 2, 3:
		goto d
	case 4, 5, 6, 7:
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		c = d
		goto b
	case 39:
		goto e
	default:
	}
	if f != 0 {
		c = d
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+g))))
	e = (h + -5) & 255
	if 25 <= uint32(e) {
		goto a
	}
	if int32(base.Ui32(int32(25034759))>>(uint(e)%32))&1 == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[163]))))
	a = a + i
	goto c
b:
	a = a + c
	goto c
a:
	return a - l1
e:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	if uint32(j) <= 253 {
		c = d
		goto b
	}
	goto a
d:
	c = 4
	goto b
}
func Fn9159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, j, c, e, f, k, g, h, l, i, a int32
	*(*int32)(unsafe.Add(b, uint32(l2))) = 11
	d = 1
	if l1-l0 != 6 {
		a = d
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if j != 0 {
		a = d
		goto a
	}
	c = 1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0+c))))
	if e != 120 {
		goto b
	}
	f = 0
c:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0+2))))
	if k != 0 {
		a = c
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0+3))))
	if g == 109 {
		h = f
		goto d
	}
	if g != 77 {
		a = c
		goto a
	}
	h = 1
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0+4))))
	if l != 0 {
		a = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0+5))))
	if i == 108 {
		goto e
	}
	if i != 76 {
		a = 1
		goto a
	}
	return 0
a:
	return a
b:
	if e != 88 {
		a = c
		goto a
	}
	f = 1
	goto c
e:
	if h != 0 {
		a = 0
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 12
	a = 1
	goto a
}
func Fn9184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.M
	var g, a, c, h, i, f, d, j, e int32
	g = m.G0
	a = g - 48
	m.G0 = a
	if -1 < l3 {
		*(*int32)(unsafe.Add(b, uint32(a)+44)) = l2
		*(*int32)(unsafe.Add(b, uint32(a)+40)) = l1
		c = Fn9204(m, l0, a+40, 1, l3, a+36)
		b = m.M
		if c == 0 {
			j = *(*int32)(unsafe.Add(b, uint32(a)+36))
			e = j
		} else {
			if c != 76 {
				d = c
			} else {
				h = Fn9199(m, l0, a+8)
				b = m.M
				if h != 0 {
					d = 76
				} else {
					i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+16)))
					if i&2 != 0 {
						f = 70
					} else {
						f = 8
					}
					d = f
				}
			}
			*(*int32)(unsafe.Add(b, _consts[113])) = d
			e = -1
		}
	} else {
		*(*int32)(unsafe.Add(b, _consts[113])) = 28
		e = -1
	}
	m.G0 = a + 48
	return e
}
func Fn9185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.M
	var g, a, c, h, i, f, d, j, e int32
	g = m.G0
	a = g - 48
	m.G0 = a
	if -1 < l3 {
		*(*int32)(unsafe.Add(b, uint32(a)+44)) = l2
		*(*int32)(unsafe.Add(b, uint32(a)+40)) = l1
		c = Fn9207(m, l0, a+40, 1, l3, a+36)
		b = m.M
		if c == 0 {
			j = *(*int32)(unsafe.Add(b, uint32(a)+36))
			e = j
		} else {
			if c != 76 {
				d = c
			} else {
				h = Fn9199(m, l0, a+8)
				b = m.M
				if h != 0 {
					d = 76
				} else {
					i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+16)))
					if i&64 != 0 {
						f = 70
					} else {
						f = 8
					}
					d = f
				}
			}
			*(*int32)(unsafe.Add(b, _consts[113])) = d
			e = -1
		}
	} else {
		*(*int32)(unsafe.Add(b, _consts[113])) = 28
		e = -1
	}
	m.G0 = a + 48
	return e
}
func Fn9262(m *base.Module) {
	a := m.M
	var n, c, o, g, e, p, f, h, i, j, d, b, q, r, k int32
	var l int64
	n = m.G0
	c = n - 16
	m.G0 = c
	o = Fn9193(m, c+12, c+8)
	a = m.M
	if o != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto e
	}
	k = 19949968
f:
	*(*int32)(unsafe.Add(a, _consts[164])) = k
	m.G0 = c + 16
	return
b:
	Fn9225(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = g + 1
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = Fn9578(m, p)
	a = m.M
	if f == 0 {
		goto c
	}
	h = 4
	if e != 0 {
		goto g
	}
	d = 0
d:
	b = Fn9578(m, d)
	a = m.M
	if b == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if q&3 == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), d)
a:
	if b != 0 {
		goto h
	}
	Fn9581(m, f)
	a = m.M
c:
	Fn9225(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = Fn9192(m, b, f)
	a = m.M
	if r == 0 {
		k = b
		goto f
	}
	Fn9581(m, f)
	a = m.M
	Fn9581(m, b)
	a = m.M
	goto b
g:
	l = base.I64_extend_i32_u(e) * base.I64_extend_i32_u(h)
	i = base.I32_wrap_i64(l)
	if uint32(h|e) < 65536 {
		d = i
		goto d
	}
	if base.I32_wrap_i64(int64(uint64(l)>>32)) != 0 {
		goto i
	}
	j = i
j:
	d = j
	goto d
i:
	j = -1
	goto j
}
func Fn9308(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, n, b, c, h, i, e, j, f, o, p, k, g, q int32
	_ = q
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[165]))
	if d == l {
		f = l1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[166]))
	b = l1
	c = n
	h = d
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != l0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn9581(m, l0)
	a = m.M
	return
a:
	if f == 0 {
		goto b
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[166]))
	k = d << 2
	g = Fn9583(m, p, k+4)
	a = m.M
	if g == o {
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = g
	*(*int32)(unsafe.Add(a, _consts[165])) = d + 1
	*(*int32)(unsafe.Add(a, uint32(g+k))) = f
b:
	return
c:
	f = e
	goto a
f:
	if i != 0 {
		e = b
		goto d
	}
	if b == 0 {
		e = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	e = 0
d:
	j = h + -1
	if j != 0 {
		b = e
		c = c + 4
		h = j
		goto e
	}
	goto c
	goto c
}
func Fn9309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, g, R, h, S, T, i, U, d, v, V, w, W, X, Y, x int32
	var y, Z, z, aa, o, ab, c, p, e, aF, ac, q, A, aG, aH, B int32
	var ad, C, D, aI, ae, aJ, af, j, ag, aK, r, aL, s, aM, ah, t int32
	var aN, E, f, ai, aj, ak, al, F, am, an, ao, G, ap, aq, aO, k int32
	var H, b, ar, aP, as, at, l, au, av, I, aw, J, aQ, ax, ay, az int32
	var n, K, aA, L, aB, N, u, O, aC, aD, aE, P int32
	if l0 == 0 {
		goto g
	}
	if l0&3 == 0 {
		d = l0
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q != 0 {
		goto n
	}
	p = l0
h:
	if p == l0 {
		goto g
	}
	e = p - l0
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	if aF == 0 {
		goto o
	}
g:
	*(*int32)(unsafe.Add(a, _consts[113])) = 28
	return -1
o:
	if l2 != 0 {
		goto i
	}
	Fn9261(m)
	a = m.M
	ac = Fn9533(m, l0, 61)
	a = m.M
	if ac != l0 {
		goto p
	}
	ag = 0
q:
	if ag == 0 {
		goto i
	}
	return 0
a:
	p = c
	goto h
b:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	V = -2139062144
	if (16843008-v|v)&V != V {
		z = d
		goto j
	}
	w = d
	W = v
r:
	X = W ^ 1027423549
	Y = -2139062144
	if (16843008-X|X)&Y != Y {
		z = w
		goto j
	}
	x = w + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = -2139062144
	if (16843008-y|y)&Z == Z {
		w = x
		W = y
		goto r
	}
	z = x
j:
	aa = z + -1
s:
	o = aa + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab == 0 {
		c = o
		goto a
	}
	if ab != 61 {
		aa = o
		goto s
	}
	c = o
	goto a
t:
	g = l0 + 1
	if g&3 != 0 {
		goto u
	}
	d = g
	goto b
n:
	if Q != 61 {
		goto t
	}
	p = l0
	goto h
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if R == 0 {
		c = g
		goto a
	}
	if R == 61 {
		c = g
		goto a
	}
	h = l0 + 2
	if h&3 == 0 {
		d = h
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if S == 0 {
		c = h
		goto a
	}
	if S == 61 {
		c = h
		goto a
	}
	T = 3
	i = l0 + T
	if i&T == 0 {
		d = i
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if U == 0 {
		c = i
		goto a
	}
	if U == 61 {
		c = i
		goto a
	}
	d = l0 + 4
	goto b
i:
	if l1&3 == 0 {
		f = l1
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aK != 0 {
		goto v
	}
	H = l1 - l1
w:
	b = Fn9578(m, e+H+2)
	a = m.M
	if b != 0 {
		goto x
	}
	return -1
p:
	q = 0
	A = ac - l0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+A))))
	if aG != 0 {
		j = q
		goto e
	}
	aH = 0
	B = *(*int32)(unsafe.Add(a, _consts[164]))
	if B == aH {
		j = q
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if ad == 0 {
		j = q
		goto e
	}
	C = ad
	D = B + 4
y:
	aI = Fn9542(m, l0, C, A)
	a = m.M
	if aI != 0 {
		goto z
	}
	ae = C + A
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aJ == 61 {
		goto A
	}
z:
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if af != 0 {
		C = af
		D = D + 4
		goto y
	}
	j = q
e:
	ag = j
	goto q
A:
	j = ae + 1
	goto e
x:
	if e == 0 {
		goto B
	}
	base.MemoryCopy(m, b, l0, e)
B:
	ar = b + e
	aP = 61
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(aP)
	as = H + 1
	if as == 0 {
		goto C
	}
	base.MemoryCopy(m, ar+1, l1, as)
C:
	at = 0
	Fn9261(m)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[164]))
	if l == at {
		n = at
		goto f
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if av == au {
		n = au
		goto f
	}
	I = l
	aw = 0
	J = av
D:
	aQ = Fn9542(m, b, J, e+1)
	a = m.M
	if aQ != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b
	Fn9308(m, J, b)
	a = m.M
	P = 0
k:
	return P
d:
	H = k - l1
	goto w
c:
	ai = f + -5
	aj = f + -4
F:
	ak = 4
	al = ai + ak
	F = aj + ak
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	an = -2139062144
	if (16843008-am|am)&an == an {
		ai = al
		aj = F
		goto F
	}
	ao = al
	G = F
G:
	ap = 1
	aq = ao + ap
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aO != 0 {
		ao = aq
		G = G + ap
		goto G
	}
	k = aq
	goto d
v:
	r = l1 + 1
	if r&3 == 0 {
		f = r
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aL == 0 {
		k = r
		goto d
	}
	s = l1 + 2
	if s&3 == 0 {
		f = s
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aM == 0 {
		k = s
		goto d
	}
	ah = 3
	t = l1 + ah
	if t&ah == 0 {
		f = t
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aN == 0 {
		k = t
		goto d
	}
	E = l1 + 4
	if E&3 != 0 {
		k = E
		goto d
	}
	f = E
	goto c
f:
	K = n << 2
	aA = K + 8
	L = *(*int32)(unsafe.Add(a, _consts[167]))
	if l != L {
		goto H
	}
	aB = Fn9583(m, L, aA)
	a = m.M
	if aB != 0 {
		u = aB
		goto l
	}
I:
	Fn9580(m, b)
	a = m.M
	P = -1
	goto k
J:
	n = ax
	goto f
E:
	ax = aw + 1
	ay = I + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != 0 {
		I = ay
		aw = ax
		J = az
		goto D
	}
	goto J
l:
	O = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = u
	*(*int32)(unsafe.Add(a, _consts[164])) = u
	aC = u + n<<2
	*(*int32)(unsafe.Add(a, uint32(aC))) = b
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = O
	if b == O {
		aE = O
		goto K
	}
	aD = 0
	Fn9308(m, aD, b)
	a = m.M
	aE = aD
K:
	P = aE
	goto k
H:
	N = Fn9577(m, aA)
	a = m.M
	if N == 0 {
		goto I
	}
	if n == 0 {
		goto m
	}
	if K == 0 {
		goto m
	}
	base.MemoryCopy(m, N, l, K)
m:
	Fn9580(m, L)
	a = m.M
	u = N
	goto l
}
func Fn9314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, g, h, i, j, c, b, o, p, q, k, d, r, l, e int32
	f = -1
	n = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if n != 0 {
		e = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[169]))
	if g != 0 {
		i = g
		goto c
	}
	h = 19950032
	*(*int32)(unsafe.Add(a, _consts[169])) = h
	i = h
c:
	j = *(*int32)(unsafe.Add(a, _consts[170]))
	if j != 32 {
		k = i
		d = j
		goto d
	}
	c = base.I32_wrap_i64(base.I64_extend_i32_u(int32(260)) * base.I64_extend_i32_u(int32(1)))
	b = Fn9578(m, c)
	a = m.M
	if b == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if o&3 == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), c)
a:
	if b == 0 {
		e = f
		goto b
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, _consts[169])) = b
	k = b
	d = p
d:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = d + 1
	l = k + d<<2
	*(*int32)(unsafe.Add(a, uint32(l+132))) = l1
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l0
	e = r
b:
	return e
}
func Fn9334(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 16777216
	c = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, _consts[172])) = 8388608
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0
	return 0
}
func Fn9347(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, c, i, g, d, j, r, k, e, s, f, l, t, u int32
	var n, v, h, w, x, o int32
	_, _ = r, w
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto a
	}
	b = l0 + 12
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == c {
		goto d
	}
	i = c
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if c != c {
		goto c
	}
	g = l0 + 8
f:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == d {
		goto g
	}
	j = d
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if d != d {
		goto f
	}
	r = Fn9567(m, g, 2147483647, 0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&2147483647 == 0 {
		goto a
	}
	e = k
i:
	s = m.G0
	f = s - 16
	m.G0 = f
	l = -100
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u != e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	n = l + 2
	if n != 0 {
		l = n
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != e {
		goto b
	}
k:
	h = 0
	w = Fn9566(m, b, e, h, h, h)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == e {
		goto k
	}
b:
	m.G0 = f + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o&2147483647 != 0 {
		e = o
		goto i
	}
a:
	return 0
d:
	i = c | -2147483648
	goto e
g:
	j = d + 1
	goto h
}
func Fn9380(m *base.Module, l0 int32) int64 {
	b := m.M
	var S, f, g, j, y, h, z, k, c, l, n, A, B, C, o, D int32
	var a, T, E, d, e, p, q, F, G, H, I, r, J, K, s, t int32
	var u, U, v, L, N, V int32
	var O, i, w, P, Q, x, R, W, X, Y int64
	S = m.G0
	f = S - 16
	m.G0 = f
	O = int64(*(*int32)(unsafe.Add(b, uint32(l0)+20)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(g) < 12 {
		i = O
		k = g
		goto e
	}
	j = 12
	y = base.I32_div_s(g, j)
	h = g - y*j
	if h < 0 {
		goto f
	}
	z = h
g:
	i = base.I64_extend_i32_s(y+h>>31) + O
	k = z
e:
	c = f + 12
	if 136 < uint64(i+-2) {
		goto h
	}
	l = base.I32_wrap_i64(i)
	n = (l + -68) >> 2
	if l&3 != 0 {
		goto i
	}
	A = n + -1
	if c == 0 {
		o = A
		goto a
	}
	B = A
	C = 1
j:
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	o = B
a:
	R = base.I64_extend_i32_s(l*31536000 + o*86400 + 2087447296)
k:
	U = *(*int32)(unsafe.Add(b, uint32(f)+12))
	v = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[173])))
	if U != 0 {
		goto l
	}
	L = v
m:
	if 1 < k {
		goto n
	}
	N = v
o:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	W = int64(*(*int32)(unsafe.Add(b, uint32(l0)+8)))
	X = int64(*(*int32)(unsafe.Add(b, uint32(l0)+4)))
	Y = int64(*(*int32)(unsafe.Add(b, uint32(l0))))
	m.G0 = f + 16
	return Y + (R + base.I64_extend_i32_s(N) + base.I64_extend_i32_s(V+-1)*86400 + W*3600 + X*60)
f:
	z = h + j
	goto g
h:
	w = i + -100
	P = 400
	Q = base.I64_div_s(w, P)
	x = w - Q*P
	D = base.I32_wrap_i64(x)
	if x < 0 {
		goto p
	}
	a = D
q:
	if a != 0 {
		goto r
	}
	p = 1
	q = 0
s:
	F = 0
	if c != 0 {
		r = p
		J = q
		K = F
		goto b
	}
	s = p
	t = q
	u = F
c:
	R = w*31536000 + base.I64_extend_i32_s(u+(t*24+(base.I32_wrap_i64(x>>63)+base.I32_wrap_i64(Q))*97)-s)*86400 + 946771200
	goto k
i:
	if c == 0 {
		o = n
		goto a
	}
	B = n
	C = 0
	goto j
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	s = r
	t = J
	u = K
	goto c
t:
	G = int32(uint32(d) >> 2)
	H = 0
	I = base.B2i32(d&3 == H)
	if c == H {
		s = I
		t = e
		u = G
		goto c
	}
	r = I
	J = e
	K = G
	goto b
r:
	if a < 200 {
		goto u
	}
	if uint32(a) < 300 {
		goto v
	}
	d = a + -300
	e = 3
d:
	if d != 0 {
		goto t
	}
	p = 0
	q = e
	goto s
p:
	a = D + 400
	goto q
u:
	T = base.B2i32(99 < a)
	if 99 < a {
		goto w
	}
	E = a
x:
	d = E
	e = T
	goto d
v:
	d = a + -200
	e = 2
	goto d
w:
	E = a + -100
	goto x
l:
	L = v + 86400
	goto m
n:
	N = L
	goto o
}
func Fn9388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, e, b, s, t, g, h, i, j, u, v, k, c, d, l int32
	var n, o, p, f int32
	_ = q
	q = 0
	r = m.G0
	e = r - 400
	m.G0 = e
	b = e + 10
	s = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	g = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, uint32(b)+65)) = g
	h = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	i = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, uint32(b)+130)) = i
	j = int32(*(*uint16)(unsafe.Add(a, _consts[179])))
	*(*uint16)(unsafe.Add(a, uint32(b)+134)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+195)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+199)) = uint16(j)
	u = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, uint32(b)+263)) = u
	v = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+325)) = g
	if l1 != 0 {
		goto b
	}
	f = 0
a:
	m.G0 = e + 400
	return f
b:
	k = 65
	if uint32(l1) < uint32(k) {
		goto c
	}
	c = k
d:
	d = 0
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e+75+d))))
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(l)
	if l == 0 {
		o = d
		goto f
	}
	n = d + 1
	if c != n {
		d = n
		goto e
	}
	o = c
f:
	if o == c {
		goto g
	}
	f = 0
	goto a
c:
	c = l1
	goto d
g:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+c+-1))) = uint8(p)
	f = p
	goto a
}
func Fn9410(m *base.Module, l0 float64) float64 {
	var b, A, n, B, o, p, a, g, q, r, s, c, t, u, j, v float64
	var k, d, w, h, e, x float64
	var y, f, z int64
	var l, i int32
	b = base.F64_abs(l0)
	y = base.I64_reinterpret_f64(l0)
	l = base.I32_wrap_i64(int64(uint64(y)>>52)) & 2047
	if uint32(l) < 1049 {
		goto f
	}
	A = Fn9440(m, b)
	e = base.F64_add(A, float64(0.6931471805599453))
a:
	if y < 0 {
		goto g
	}
	x = e
h:
	return x
f:
	if !(uint32(l) < 1024) {
		n = float64(1)
		B = Fn9440(m, base.F64_add(base.F64_add(b, b), base.F64_div(n, base.F64_add(b, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), n))))))
		e = B
		goto a
	}
	if uint32(l) < 997 {
		e = b
		goto a
	}
	o = base.F64_mul(l0, l0)
	p = float64(1)
	a = base.F64_add(b, base.F64_div(o, base.F64_add(base.F64_sqrt(base.F64_add(o, p)), p)))
	f = base.I64_reinterpret_f64(a)
	if 4601133429810003967 < f {
		goto i
	}
	if uint64(f) < 13830554455654793216 {
		goto j
	}
	if base.F64_eq(a, float64(-1)) != 0 {
		w = math.Float64frombits(uint64(0xfff0000000000000))
		goto c
	}
	h = base.F64_div(base.F64_sub(a, a), float64(0))
b:
	e = h
	goto a
c:
	h = w
	goto b
d:
	j = base.F64_div(c, base.F64_add(c, float64(2)))
	v = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	k = base.F64_mul(j, j)
	d = base.F64_mul(k, k)
	w = base.F64_add(base.F64_mul(t, float64(0.6931471803691238)), base.F64_add(c, base.F64_sub(base.F64_add(base.F64_mul(j, base.F64_add(v, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(k, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), u), v)))
	goto c
e:
	g = base.F64_add(a, float64(1))
	z = base.I64_reinterpret_f64(g)
	i = base.I32_wrap_i64(int64(uint64(z)>>32)) + 614242
	if 1129316351 < uint32(i) {
		r = float64(0)
		goto k
	}
	if 1074790399 < uint32(i) {
		goto l
	}
	q = base.F64_sub(a, base.F64_add(g, float64(-1)))
m:
	r = base.F64_div(q, g)
k:
	s = base.F64_convert_i32_s(int32(uint32(i)>>20) + -1023)
	c = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(i&1048575+1072079006)<<32|z&4294967295), float64(-1))
	t = s
	u = base.F64_add(base.F64_mul(s, float64(1.9082149292705877e-10)), r)
	goto d
i:
	if uint64(f) <= 9218868437227405311 {
		goto e
	}
	h = a
	goto b
j:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(f)>>31)))) {
		h = a
		goto b
	}
	if 13822319959671308288 <= uint64(f) {
		goto e
	}
	c = a
	t = float64(0)
	u = float64(0)
	goto d
l:
	q = base.F64_add(base.F64_sub(a, g), float64(1))
	goto m
g:
	x = base.F64_neg(e)
	goto h
}
func Fn9449(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var a, b, f, c, g, h float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>52)) & 2047
	if 1074 < uint32(e) {
		h = l0
		goto a
	}
	if 1021 < uint32(e) {
		goto c
	}
	return base.F64_mul(l0, float64(0))
a:
	return h
c:
	a = base.F64_abs(l0)
	b = base.F64_sub(base.F64_add(base.F64_add(a, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), a)
	if base.F64_gt(b, float64(0.5)) == 0 {
		goto d
	}
	c = base.F64_add(base.F64_add(a, b), float64(-1))
b:
	if d < 0 {
		goto e
	}
	g = c
f:
	h = g
	goto a
d:
	f = base.F64_add(a, b)
	if base.F64_le(b, float64(-0.5)) == 0 {
		c = f
		goto b
	}
	c = base.F64_add(f, float64(1))
	goto b
e:
	g = base.F64_neg(c)
	goto f
}
func Fn9450(m *base.Module, l0 float64, l1 int32) float64 {
	var c, d, a float64
	var e, f, g, h, b int32
	if l1 < 1024 {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			d = base.F64_mul(l0, float64(2.004168360008973e-292))
			if uint32(l1) <= 4294965304 {
				g = -2960
				if uint32(g) < uint32(l1) {
					h = l1
				} else {
					h = g
				}
				a = base.F64_mul(d, float64(2.004168360008973e-292))
				b = h + 1938
			} else {
				a = d
				b = l1 + 969
			}
		}
	} else {
		c = base.F64_mul(l0, float64(8.98846567431158e+307))
		if 2047 <= uint32(l1) {
			e = 3069
			if uint32(l1) < uint32(e) {
				f = l1
			} else {
				f = e
			}
			a = base.F64_mul(c, float64(8.98846567431158e+307))
			b = f + -2046
		} else {
			a = c
			b = l1 + -1023
		}
	}
	return base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn9491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, b, g, h, i, e, p, j, q, k, f, r, l, n, s int32
	var t, u, c int32
	d = l1
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		k = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h + -1 | h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i&8 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i | 32
	j = -1
e:
	if j == 0 {
		goto f
	}
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == k {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = d & 255
	if r == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	c = l
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = q
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + p
	j = 0
	goto e
c:
	n = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+15, n)
	a = m.M
	if t != n {
		c = -1
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	c = u
	goto a
}
func Fn9509(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var c, f, g, h, d, i, j, k, l, n int32
	var b, e, o int64
	_ = j
	if !(uint32(l2) < 3) {
		*(*int32)(unsafe.Add(a, _consts[113])) = 28
		return -1
	}
	if l2 != 1 {
		b = l1
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		b = l1
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = l1 - base.I64_extend_i32_s(c-f)
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == h {
		goto b
	}
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		return -1
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = m.T0[l].(func(*base.Module, int32, int64, int32) int64)(m, l0, b, l2)
	a = m.M
	if !(e <= o) {
		return -1
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n & -17
	return 0
}
func Fn9517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, q, i, j, c, r, k, s, l, f, g, d, t, n int32
	var u, o, v, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = q - i
	if uint32(e) < uint32(j) {
		c = e
	} else {
		c = j
	}
	if c == 0 {
		f = h
		g = e
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, h, i, c)
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		k = r + c
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = s - c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		f = k
		g = l
	}
	if uint32(g) < uint32(l2) {
		d = g
	} else {
		d = l2
	}
	if d == 0 {
		o = f
	} else {
		if d == 0 {
		} else {
			base.MemoryCopy(m, f, l1, d)
		}
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		n = t + d
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - d
		o = n
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(v)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	return l2
}
func Fn9519(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, g, h, t, i, j, k, l, d, n, o, p, q, u int32
	var r, e, s int32
	a = l0
a:
	b = a + 1
	c = int32(*(*int8)(unsafe.Add(f, uint32(a))))
	g = c & 255
	if g == 32 {
		a = b
		goto a
	}
	if 4294967290 < uint32(c+-14) {
		a = b
		goto a
	}
	switch g + -43 {
	case 0:
		h = 1
		goto b
	default:
	case 2:
		goto c
	}
	i = a + 0
	j = c
	k = 1
d:
	l = j + -48
	if 9 < uint32(l) {
		e = 0
		goto e
	}
	d = i + 1
	n = l
	o = 0
f:
	p = 10
	q = o*p - n
	u = int32(*(*int8)(unsafe.Add(f, uint32(d))))
	r = u + -48
	if uint32(r) < uint32(p) {
		d = d + 1
		n = r
		o = q
		goto f
	}
	e = q
e:
	if k != 0 {
		goto g
	}
	s = e
h:
	return s
b:
	t = int32(*(*int8)(unsafe.Add(f, uint32(b))))
	i = b
	j = t
	k = h
	goto d
c:
	h = 0
	goto b
g:
	s = 0 - e
	goto h
}
func Fn9526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, o, f, c, p, d, g, h, q, l, i, r, b, e, n, s int32
	var j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if o != 0 {
		goto c
	}
	f = 19570568
d:
	c = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if p == c {
		b = c
		goto a
	}
	d = 0
	g = f
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		b = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h < 128 {
		goto f
	}
	l = 64
g:
	*(*uint8)(unsafe.Add(a, uint32(q+d))) = uint8(l)
	i = d + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(i) < uint32(r) {
		d = i
		g = g + 4
		goto e
	}
	b = i
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f + b<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + b
	if l2 == 0 {
		j = c
		goto b
	}
	if b == 0 {
		j = c
		goto b
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + n
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(s)
	j = n
b:
	return j
c:
	f = k
	goto d
f:
	l = h
	goto g
}
func Fn9565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, c, e, f, g, h, i, a, j, k int32
	if l2 == 0 {
	} else {
		d = l2 & 7
		if d == 0 {
			h = l0
			i = l2
		} else {
			c = l0
			e = d
			for {
				*(*int32)(unsafe.Add(b, uint32(c))) = l1
				f = c + 4
				g = e + -1
				if g != 0 {
					c = f
					e = g
					continue
				}
				break
				break
			}
			h = f
			i = l2 & -8
		}
		if uint32(l2) < 8 {
		} else {
			a = h
			j = i
			for {
				*(*int32)(unsafe.Add(b, uint32(a))) = l1
				*(*int32)(unsafe.Add(b, uint32(a+28))) = l1
				*(*int32)(unsafe.Add(b, uint32(a+24))) = l1
				*(*int32)(unsafe.Add(b, uint32(a+20))) = l1
				*(*int32)(unsafe.Add(b, uint32(a+16))) = l1
				*(*int32)(unsafe.Add(b, uint32(a+12))) = l1
				*(*int32)(unsafe.Add(b, uint32(a+8))) = l1
				*(*int32)(unsafe.Add(b, uint32(a+4))) = l1
				k = j + -8
				if k != 0 {
					a = a + 32
					j = k
					continue
				}
				break
				break
			}
		}
	}
	return l0
}
