//go:build !arm64 && !amd64

package p105

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104"
	"unsafe"
)

func Fn220(m *base.Module, l0 int32) {
	a := m.M
	var N, c, l, n, e, f, o, p, O, q, r, s, t, P, Q, u int32
	var g, R, S, T, h, U, d, V, W, v, w, X, Y, x, Z, aa int32
	var ab, ac, y, b, z, ad, i, ae, A, af, ag, ah, ai, j, B, aj int32
	var C, ak, D, al, am, k, E, F, G, H, an, I, ao, J, ap, K int32
	var L, aq int32
	_ = an
	N = m.G0
	c = N - 16
	m.G0 = c
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto h
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q != 0 {
		goto a
	}
	u = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != R {
		h = g
		goto i
	}
	S = Fn64(m, l0)
	a = m.M
	if S < 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = T
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(U+h<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V != 1 {
		y = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	W = *(*int32)(unsafe.Add(a, uint32(d+4)))
	v = Fn759(m, W)
	a = m.M
	if v != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
b:
	if b == 0 {
		goto c
	}
	z = 0
	ad = Fn68(m, z, 6, l0, 7)
	a = m.M
	if ad == z {
		goto c
	}
	i = Fn192(m, l0)
	a = m.M
	if i == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae == 26 {
		goto l
	}
	j = 0
g:
	if j == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(i+32)))
	aj = *(*int32)(unsafe.Add(a, uint32(i+28)))
	C = *(*int32)(unsafe.Add(a, uint32(b+24)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+20)))
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = m.G0
	k = am - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	E = -5
	if C == E {
		goto n
	}
	F = C + 1
o:
	G = -5
	if B == G {
		goto p
	}
	H = B + 1
q:
	an = Fn89(m, l0, al, ak, F, aj, H, 16995437, c)
	a = m.M
	m.G0 = k + 16
m:
	I = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(ao+88)))
	if J == I {
		K = I
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = ap
r:
	if K == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	L = l0 + 88
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + -1
	m.G0 = c + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, P, 16915269)
	a = m.M
	goto e
h:
	f = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(e+788)))
	p = 8192
	if uint32(o+p) < uint32(f) {
		t = 0
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if O != 0 {
		r = 1
		s = o
		goto t
	}
	Fn3722(m, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e+788)))
	r = base.B2i32(uint32(f) <= uint32(q+p))
	s = q
t:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(f))
s:
	m.G0 = f
	if t == 0 {
		goto e
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto b
f:
	b = y
	goto b
k:
	w = Fn75(m, l0, v)
	a = m.M
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		b = 0
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(d+16)))
	x = 20
	Z = *(*int32)(unsafe.Add(a, uint32(d+x)))
	aa = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	ac = Fn3510(m, w, 1, X, Y, Z, aa, ab)
	a = m.M
	y = ac
	goto f
l:
	A = b + 4
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	ag = Fn3169(m, af, 16790958)
	a = m.M
	if ag == 0 {
		j = 1
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = Fn3169(m, ah, 16959899)
	a = m.M
	j = base.B2i32(ai == 0)
	goto g
n:
	F = E
	goto o
p:
	H = G
	goto q
}
func Fn312(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, d, f, p, q, K, r, s, t, u, L, g, N, h, O int32
	var P, Q, R, v, S, w, T, x, U, V, W, i, X, y, Y, z int32
	var A, B, j, Z, k, C, l, D, E, e, F, aa, ab, ac, b, ad int32
	var G, ae, H, af, I, c, J, ag int32
	n = l0 + 88
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 1
	if o == 4000 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto f
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != O {
		goto d
	}
	P = Fn64(m, l0)
	a = m.M
	if -1 < P {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
a:
	J = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + -1
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, L, 16915269)
	a = m.M
	goto c
f:
	f = m.G0
	p = *(*int32)(unsafe.Add(a, uint32(d+788)))
	q = 8192
	if uint32(p+q) < uint32(f) {
		u = 0
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if K != 0 {
		s = 1
		t = p
		goto i
	}
	Fn3722(m, d)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d+788)))
	s = base.B2i32(uint32(f) <= uint32(r+q))
	t = r
i:
	u = s & base.B2i32(uint32(t+-16384) <= uint32(f))
h:
	m.G0 = f
	if u == 0 {
		goto c
	}
	goto b
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(v+16)))
	w = 12
	T = *(*int32)(unsafe.Add(a, uint32(v+w)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	if x != U {
		i = x
		goto j
	}
	V = Fn64(m, l0)
	a = m.M
	if V < 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = W
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(X+i<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if Y != 527 {
		z = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	z = y
l:
	A = z
m:
	if A == 0 {
		goto n
	}
	B = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j+-1 < B {
		e = B
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = j<<2 + Z + -4
	C = j
o:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(D+-4) < 3 {
		goto p
	}
	if D != 0 {
		e = l
		goto e
	}
p:
	E = C + -1
	if 0 < E {
		k = k + -4
		C = E
		goto o
	}
	e = l
e:
	if e == 0 {
		c = g
		goto a
	}
	F = 20
	aa = *(*int32)(unsafe.Add(a, uint32(e+F)))
	ab = *(*int32)(unsafe.Add(a, uint32(e+24)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	b = Fn4698(m, ac, 48)
	a = m.M
	if b == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 26
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+36))) = S
	*(*int32)(unsafe.Add(a, uint32(b+32))) = T
q:
	if b == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ad == 0 {
		c = b
		goto a
	}
r:
	G = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if H == G {
		I = G
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = af
s:
	if I == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q != 0 {
		c = g
		goto a
	}
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	c = g
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto m
}
func Fn313(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, d, f, p, q, K, r, s, t, u, L, g, N, h, O int32
	var P, Q, R, v, S, w, T, x, U, V, W, i, X, y, Y, z int32
	var A, B, j, Z, k, C, l, D, E, e, F, aa, ab, ac, b, ad int32
	var G, ae, H, af, I, c, J, ag int32
	n = l0 + 88
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 1
	if o == 4000 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto f
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != O {
		goto d
	}
	P = Fn64(m, l0)
	a = m.M
	if -1 < P {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
a:
	J = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + -1
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, L, 16915269)
	a = m.M
	goto c
f:
	f = m.G0
	p = *(*int32)(unsafe.Add(a, uint32(d+788)))
	q = 8192
	if uint32(p+q) < uint32(f) {
		u = 0
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if K != 0 {
		s = 1
		t = p
		goto i
	}
	Fn3722(m, d)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d+788)))
	s = base.B2i32(uint32(f) <= uint32(r+q))
	t = r
i:
	u = s & base.B2i32(uint32(t+-16384) <= uint32(f))
h:
	m.G0 = f
	if u == 0 {
		goto c
	}
	goto b
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(v+16)))
	w = 12
	T = *(*int32)(unsafe.Add(a, uint32(v+w)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	if x != U {
		i = x
		goto j
	}
	V = Fn64(m, l0)
	a = m.M
	if V < 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = W
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(X+i<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if Y != 528 {
		z = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	z = y
l:
	A = z
m:
	if A == 0 {
		goto n
	}
	B = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j+-1 < B {
		e = B
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = j<<2 + Z + -4
	C = j
o:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(D+-4) < 3 {
		goto p
	}
	if D != 0 {
		e = l
		goto e
	}
p:
	E = C + -1
	if 0 < E {
		k = k + -4
		C = E
		goto o
	}
	e = l
e:
	if e == 0 {
		c = g
		goto a
	}
	F = 20
	aa = *(*int32)(unsafe.Add(a, uint32(e+F)))
	ab = *(*int32)(unsafe.Add(a, uint32(e+24)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	b = Fn4698(m, ac, 48)
	a = m.M
	if b == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 27
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+36))) = S
	*(*int32)(unsafe.Add(a, uint32(b+32))) = T
q:
	if b == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ad == 0 {
		c = b
		goto a
	}
r:
	G = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if H == G {
		I = G
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = af
s:
	if I == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q != 0 {
		c = g
		goto a
	}
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	c = g
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto m
}
func Fn314(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, d, f, p, q, K, r, s, t, u, L, g, N, h, O int32
	var P, Q, R, v, S, w, T, x, U, V, W, i, X, y, Y, z int32
	var A, B, j, Z, k, C, l, D, E, e, F, aa, ab, ac, b, ad int32
	var G, ae, H, af, I, c, J, ag int32
	n = l0 + 88
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 1
	if o == 4000 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto f
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != O {
		goto d
	}
	P = Fn64(m, l0)
	a = m.M
	if -1 < P {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
a:
	J = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + -1
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, L, 16915269)
	a = m.M
	goto c
f:
	f = m.G0
	p = *(*int32)(unsafe.Add(a, uint32(d+788)))
	q = 8192
	if uint32(p+q) < uint32(f) {
		u = 0
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if K != 0 {
		s = 1
		t = p
		goto i
	}
	Fn3722(m, d)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d+788)))
	s = base.B2i32(uint32(f) <= uint32(r+q))
	t = r
i:
	u = s & base.B2i32(uint32(t+-16384) <= uint32(f))
h:
	m.G0 = f
	if u == 0 {
		goto c
	}
	goto b
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(v+16)))
	w = 12
	T = *(*int32)(unsafe.Add(a, uint32(v+w)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	if x != U {
		i = x
		goto j
	}
	V = Fn64(m, l0)
	a = m.M
	if V < 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = W
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(X+i<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if Y != 529 {
		z = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	z = y
l:
	A = z
m:
	if A == 0 {
		goto n
	}
	B = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j+-1 < B {
		e = B
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = j<<2 + Z + -4
	C = j
o:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(D+-4) < 3 {
		goto p
	}
	if D != 0 {
		e = l
		goto e
	}
p:
	E = C + -1
	if 0 < E {
		k = k + -4
		C = E
		goto o
	}
	e = l
e:
	if e == 0 {
		c = g
		goto a
	}
	F = 20
	aa = *(*int32)(unsafe.Add(a, uint32(e+F)))
	ab = *(*int32)(unsafe.Add(a, uint32(e+24)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	b = Fn4698(m, ac, 48)
	a = m.M
	if b == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 28
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+36))) = S
	*(*int32)(unsafe.Add(a, uint32(b+32))) = T
q:
	if b == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ad == 0 {
		c = b
		goto a
	}
r:
	G = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if H == G {
		I = G
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = af
s:
	if I == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q != 0 {
		c = g
		goto a
	}
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	c = g
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto m
}
func Fn318(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, e, g, s, t, ac, u, v, w, x, ad, ae, y, h, z int32
	var af, A, ag, ah, ai, i, aj, c, ak, al, B, C, am, an, D, ao int32
	var ap, aq, ar, E, f, j, as, F, at, G, au, H, av, I, aw, ax int32
	var ay, k, az, J, aA, K, L, N, O, aB, aC, aD, P, l, Q, aE int32
	var R, n, aF, aG, aH, aI, o, aJ, aK, aL, b, S, aM, T, U, aN int32
	var aO, aP, p, aQ, V, aR, W, X, aS, Y, aT, Z, aU, aa, d, ab int32
	var aV int32
	q = l0 + 88
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	if r == 4000 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto k
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ae != 0 {
		goto a
	}
	y = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Fn352(m, l0)
	a = m.M
	if z != 0 {
		d = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if af != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != ag {
		i = A
		goto l
	}
	ah = Fn64(m, l0)
	a = m.M
	if ah < 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = ai
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(aj+i<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak != 1 {
		E = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	B = Fn759(m, al)
	a = m.M
	if B != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
e:
	if f == 0 {
		goto o
	}
	j = Fn110(m, l0, f, 2)
	a = m.M
	if j == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if as == 0 {
		d = j
		goto b
	}
p:
	F = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if G == F {
		H = F
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = au
q:
	if H == 0 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	d = 0
b:
	ab = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV + -1
	return d
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ad, 16915269)
	a = m.M
	goto i
k:
	g = m.G0
	s = *(*int32)(unsafe.Add(a, uint32(e+788)))
	t = 8192
	if uint32(s+t) < uint32(g) {
		x = 0
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ac != 0 {
		v = 1
		w = s
		goto s
	}
	Fn3722(m, e)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e+788)))
	v = base.B2i32(uint32(g) <= uint32(u+t))
	w = u
s:
	x = v & base.B2i32(uint32(w+-16384) <= uint32(g))
r:
	m.G0 = g
	if x == 0 {
		goto i
	}
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	av = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if av != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if I != aw {
		k = I
		goto t
	}
	ax = Fn64(m, l0)
	a = m.M
	if ax < 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = ay
t:
	az = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(az+k<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if aA != 7 {
		K = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	K = J
v:
	L = K
w:
	if L == 0 {
		goto f
	}
	N = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
	if O == 4000 {
		goto x
	}
	aB = Fn4805(m)
	a = m.M
	aC = Fn3721(m, aB, 1)
	a = m.M
	if aC == 0 {
		goto y
	}
x:
	Fn95(m, l0)
	a = m.M
y:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		goto c
	}
	P = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = Fn352(m, l0)
	a = m.M
	if Q != 0 {
		b = Q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = l
	aE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aE != 0 {
		goto c
	}
	R = Fn74(m, l0)
	a = m.M
	if R == 0 {
		goto z
	}
	n = Fn110(m, l0, R, 2)
	a = m.M
	if n == 0 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF == 0 {
		b = n
		goto d
	}
A:
	aG = Fn4117(m)
	a = m.M
	if aG == 0 {
		b = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	b = 0
d:
	S = l0 + 88
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aM + -1
	if b == 0 {
		goto f
	}
	T = 8
	U = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if U != aN {
		p = U
		goto B
	}
	aO = Fn64(m, l0)
	a = m.M
	if aO < 0 {
		goto C
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = aP
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = *(*int32)(unsafe.Add(a, uint32(aQ+p<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	if aR != T {
		W = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	W = V
D:
	X = W
E:
	if X == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS == 0 {
		d = b
		goto b
	}
	Y = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(aT+88)))
	if Z == Y {
		aa = Y
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aU
F:
	if aa == 0 {
		d = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto e
j:
	f = E
	goto e
n:
	C = Fn75(m, l0, B)
	a = m.M
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		f = 0
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	an = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = 20
	ao = *(*int32)(unsafe.Add(a, uint32(c+D)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	ar = Fn3510(m, C, 1, am, an, ao, ap, aq)
	a = m.M
	E = ar
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = 0
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH != 0 {
		goto c
	}
	aI = Fn70(m, l0, 7)
	a = m.M
	if aI == 0 {
		goto g
	}
	o = Fn318(m, l0)
	a = m.M
	if o == 0 {
		goto g
	}
	aJ = Fn70(m, l0, 8)
	a = m.M
	if aJ == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK == 0 {
		b = o
		goto d
	}
	aL = Fn4117(m)
	a = m.M
	if aL == 0 {
		b = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	X = 0
	goto E
}
func Fn327(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, e, i, w, x, W, y, z, A, B, X, j, Y, l, Z int32
	var aa, ab, ac, C, ad, ae, D, E, af, ag, f, ah, k, ai, aj, ak int32
	var al, F, G, H, am, an, I, n, J, ao, ap, aq, o, ar, as, at int32
	var au, av, aw, p, K, ax, ay, az, q, aA, aB, b, L, aC, N, r int32
	var aD, s, O, t, P, Q, g, R, aE, aF, aG, aH, aI, c, h, aJ int32
	var S, aK, T, aL, U, d, V, aM int32
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto l
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Y != 0 {
		d = j
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != Z {
		goto g
	}
	aa = Fn64(m, l0)
	a = m.M
	if -1 < aa {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
b:
	V = l0 + 88
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + -1
	return d
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, X, 16915269)
	a = m.M
	goto f
l:
	i = m.G0
	w = *(*int32)(unsafe.Add(a, uint32(e+788)))
	x = 8192
	if uint32(w+x) < uint32(i) {
		B = 0
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if W != 0 {
		z = 1
		A = w
		goto o
	}
	Fn3722(m, e)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e+788)))
	z = base.B2i32(uint32(i) <= uint32(y+x))
	A = y
o:
	B = z & base.B2i32(uint32(A+-16384) <= uint32(i))
n:
	m.G0 = i
	if B == 0 {
		goto f
	}
	goto e
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(ac+l<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(C+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(C+12)))
	D = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E == 4000 {
		goto p
	}
	af = Fn4805(m)
	a = m.M
	ag = Fn3721(m, af, 1)
	a = m.M
	if ag == 0 {
		goto q
	}
p:
	Fn95(m, l0)
	a = m.M
q:
	f = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ah != 0 {
		b = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != ai {
		goto h
	}
	aj = Fn64(m, l0)
	a = m.M
	if -1 < aj {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	b = 0
a:
	L = l0 + 88
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aC + -1
	if b == 0 {
		goto s
	}
	N = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r+-1 < N {
		g = N
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = r<<2 + aD + -4
	O = r
t:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(P+-4) < 3 {
		goto u
	}
	if P != 0 {
		g = t
		goto i
	}
u:
	Q = O + -1
	if 0 < Q {
		s = s + -4
		O = Q
		goto t
	}
	g = t
i:
	if g == 0 {
		d = j
		goto b
	}
	R = 20
	aE = *(*int32)(unsafe.Add(a, uint32(g+R)))
	aF = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	if b != 0 {
		goto v
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aI, 16860278)
	a = m.M
	h = aH
j:
	if h == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ == 0 {
		d = h
		goto b
	}
w:
	S = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if T == S {
		U = S
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = aL
x:
	if U == 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto b
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ab != 0 {
		d = j
		goto b
	}
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	d = j
	goto b
h:
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(al+k<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(F+16)))
	H = *(*int32)(unsafe.Add(a, uint32(F+12)))
	am = Fn70(m, l0, 588)
	a = m.M
	if am == 0 {
		goto d
	}
	an = Fn70(m, l0, 650)
	a = m.M
	if an == 0 {
		goto d
	}
	I = Fn165(m, l0)
	a = m.M
	if I == 0 {
		goto d
	}
	n = Fn76(m, l0)
	a = m.M
	if n == 0 {
		b = f
		goto a
	}
	J = 20
	ao = *(*int32)(unsafe.Add(a, uint32(n+J)))
	ap = *(*int32)(unsafe.Add(a, uint32(n+24)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	o = Fn3499(m, I, H, G, ao, ap, aq)
	a = m.M
	if o == 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar == 0 {
		b = o
		goto a
	}
y:
	as = Fn4117(m)
	a = m.M
	if as == 0 {
		b = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak != 0 {
		b = f
		goto a
	}
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at != 0 {
		b = f
		goto a
	}
	au = Fn70(m, l0, 588)
	a = m.M
	if au == 0 {
		goto k
	}
	av = Fn192(m, l0)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		goto k
	}
	p = Fn76(m, l0)
	a = m.M
	if p == 0 {
		b = f
		goto a
	}
	K = 20
	ax = *(*int32)(unsafe.Add(a, uint32(p+K)))
	ay = *(*int32)(unsafe.Add(a, uint32(p+24)))
	az = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	q = Fn3498(m, av, H, G, ax, ay, az)
	a = m.M
	if q == 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA == 0 {
		b = q
		goto a
	}
z:
	aB = Fn4117(m)
	a = m.M
	if aB == 0 {
		b = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	goto c
v:
	c = Fn4698(m, aG, 48)
	a = m.M
	if c == 0 {
		h = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	*(*int32)(unsafe.Add(a, uint32(c+44))) = aF
	*(*int32)(unsafe.Add(a, uint32(c+40))) = aE
	*(*int32)(unsafe.Add(a, uint32(c+36))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+32))) = ae
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	h = c
	goto j
}
func Fn372(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, e, j, s, t, R, u, v, w, x, S, f, T, k, U int32
	var V, W, X, y, Y, z, Z, A, aa, ab, ac, l, ad, d, ae, af int32
	var B, C, ag, ah, D, ai, aj, ak, al, E, g, F, n, am, o, G int32
	var p, H, I, h, J, K, L, an, ao, ap, aq, ar, b, i, as, N int32
	var at, O, au, P, c, Q, av int32
	q = l0 + 88
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	if r == 4000 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto i
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		c = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != U {
		goto e
	}
	V = Fn64(m, l0)
	a = m.M
	if -1 < V {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = f
a:
	Q = l0 + 88
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + -1
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, S, 16915269)
	a = m.M
	goto d
i:
	j = m.G0
	s = *(*int32)(unsafe.Add(a, uint32(e+788)))
	t = 8192
	if uint32(s+t) < uint32(j) {
		x = 0
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if R != 0 {
		v = 1
		w = s
		goto l
	}
	Fn3722(m, e)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e+788)))
	v = base.B2i32(uint32(j) <= uint32(u+t))
	w = u
l:
	x = v & base.B2i32(uint32(w+-16384) <= uint32(j))
k:
	m.G0 = j
	if x == 0 {
		goto d
	}
	goto c
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(X+k<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(y+16)))
	z = 12
	Z = *(*int32)(unsafe.Add(a, uint32(y+z)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	if A != aa {
		l = A
		goto m
	}
	ab = Fn64(m, l0)
	a = m.M
	if ab < 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = ac
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(ad+l<<2)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae != 1 {
		E = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	B = Fn759(m, af)
	a = m.M
	if B != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
b:
	if g == 0 {
		goto p
	}
	F = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n+-1 < F {
		h = F
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = n<<2 + am + -4
	G = n
q:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(H+-4) < 3 {
		goto r
	}
	if H != 0 {
		h = p
		goto g
	}
r:
	I = G + -1
	if 0 < I {
		o = o + -4
		G = I
		goto q
	}
	h = p
g:
	if h == 0 {
		c = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g+4)))
	K = 0
	L = 20
	an = *(*int32)(unsafe.Add(a, uint32(h+L)))
	ao = *(*int32)(unsafe.Add(a, uint32(h+24)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	if J != 0 {
		goto s
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ar, 16899985)
	a = m.M
	i = aq
h:
	if i == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if as == 0 {
		c = i
		goto a
	}
t:
	N = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if O == N {
		P = N
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = au
u:
	if P == 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W != 0 {
		c = f
		goto a
	}
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	c = f
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto b
f:
	g = E
	goto b
o:
	C = Fn75(m, l0, B)
	a = m.M
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		g = 0
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(d+16)))
	D = 20
	ai = *(*int32)(unsafe.Add(a, uint32(d+D)))
	aj = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	al = Fn3510(m, C, 1, ag, ah, ai, aj, ak)
	a = m.M
	E = al
	goto f
s:
	b = Fn4698(m, ap, 28)
	a = m.M
	if b == 0 {
		i = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+20))) = an
	*(*int32)(unsafe.Add(a, uint32(b+16))) = Y
	*(*int32)(unsafe.Add(a, uint32(b+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+8))) = K
	*(*int32)(unsafe.Add(a, uint32(b+4))) = K
	i = b
	goto h
}
func Fn414(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, d, g, r, s, O, t, u, v, w, P, e, Q, h, R int32
	var S, T, U, x, V, y, W, z, X, Y, Z, A, B, aa, C, ab int32
	var ac, D, ad, ae, i, j, E, k, af, l, F, n, G, H, f, o int32
	var I, ag, ah, ai, b, aj, J, ak, K, al, L, c, N, am int32
	p = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q == 4000 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto h
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q != 0 {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != R {
		goto e
	}
	S = Fn64(m, l0)
	a = m.M
	if -1 < S {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = e
a:
	N = l0 + 88
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = am + -1
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, P, 16915269)
	a = m.M
	goto d
h:
	g = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(d+788)))
	s = 8192
	if uint32(r+s) < uint32(g) {
		w = 0
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if O != 0 {
		u = 1
		v = r
		goto k
	}
	Fn3722(m, d)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d+788)))
	u = base.B2i32(uint32(g) <= uint32(t+s))
	v = t
k:
	w = u & base.B2i32(uint32(v+-16384) <= uint32(g))
j:
	m.G0 = g
	if w == 0 {
		goto d
	}
	goto c
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(U+h<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(x+16)))
	y = 12
	W = *(*int32)(unsafe.Add(a, uint32(x+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	if z != X {
		A = z
		goto l
	}
	Y = Fn64(m, l0)
	a = m.M
	if Y < 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = Z
l:
	B = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(aa+A<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if ab != 1 {
		i = B
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = Fn759(m, ac)
	a = m.M
	if D != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
f:
	if j == 0 {
		goto o
	}
	E = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k+-1 < E {
		f = E
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = k<<2 + af + -4
	F = k
p:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(G+-4) < 3 {
		goto q
	}
	if G != 0 {
		f = n
		goto g
	}
q:
	H = F + -1
	if 0 < H {
		l = l + -4
		F = H
		goto p
	}
	f = n
g:
	if f == 0 {
		c = e
		goto a
	}
	o = 0
	I = 20
	ag = *(*int32)(unsafe.Add(a, uint32(f+I)))
	ah = *(*int32)(unsafe.Add(a, uint32(f+24)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	b = Fn4698(m, ai, 36)
	a = m.M
	if b == o {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ah
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+24))) = V
	*(*int32)(unsafe.Add(a, uint32(b+20))) = W
	*(*int32)(unsafe.Add(a, uint32(b+8))) = o
	*(*int32)(unsafe.Add(a, uint32(b+4))) = o
r:
	if b == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aj == 0 {
		c = b
		goto a
	}
s:
	J = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if K == J {
		L = J
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = al
t:
	if L == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		c = e
		goto a
	}
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	c = e
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto f
b:
	j = i
	goto f
n:
	ad = Fn12679(m, D, 16967169)
	a = m.M
	if ad != 0 {
		i = B
		goto b
	}
	ae = Fn74(m, l0)
	a = m.M
	i = ae
	goto b
}
func Fn420(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, e, h, r, s, P, t, u, v, w, Q, f, R, i, S int32
	var T, U, V, x, W, X, y, z, Y, Z, aa, A, ab, j, ac, B int32
	var C, ad, k, ae, af, d, D, ag, E, l, ah, n, F, o, G, H int32
	var g, I, ai, J, aj, ak, al, b, am, K, an, L, ao, N, c, O int32
	var ap int32
	p = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto h
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		c = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != S {
		goto f
	}
	T = Fn64(m, l0)
	a = m.M
	if -1 < T {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = f
a:
	O = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + -1
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Q, 16915269)
	a = m.M
	goto e
h:
	h = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(e+788)))
	s = 8192
	if uint32(r+s) < uint32(h) {
		w = 0
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if P != 0 {
		u = 1
		v = r
		goto k
	}
	Fn3722(m, e)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(e+788)))
	u = base.B2i32(uint32(h) <= uint32(t+s))
	v = t
k:
	w = u & base.B2i32(uint32(v+-16384) <= uint32(h))
j:
	m.G0 = h
	if w == 0 {
		goto e
	}
	goto d
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(V+i<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(x+16)))
	X = *(*int32)(unsafe.Add(a, uint32(x+12)))
	y = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	if z == 4000 {
		goto l
	}
	Y = Fn4805(m)
	a = m.M
	Z = Fn3721(m, Y, 1)
	a = m.M
	if Z == 0 {
		goto m
	}
l:
	Fn95(m, l0)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aa != 0 {
		d = 0
		goto b
	}
	A = l0 + 8
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	j = 0
	ac = Fn69(m, j, 16, l0, 16967169)
	a = m.M
	if ac == j {
		goto c
	}
	B = Fn74(m, l0)
	a = m.M
	if B == 0 {
		goto c
	}
	C = 0
	ad = Fn66(m, C, 34, l0)
	a = m.M
	if ad == C {
		goto c
	}
	k = Fn110(m, l0, B, 2)
	a = m.M
	if k == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ae == 0 {
		d = k
		goto b
	}
n:
	af = Fn4117(m)
	a = m.M
	if af == 0 {
		d = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
b:
	D = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + -1
	if d == 0 {
		goto o
	}
	E = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l+-1 < E {
		g = E
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = l<<2 + ah + -4
	F = l
p:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(G+-4) < 3 {
		goto q
	}
	if G != 0 {
		g = o
		goto g
	}
q:
	H = F + -1
	if 0 < H {
		n = n + -4
		F = H
		goto p
	}
	g = o
g:
	if g == 0 {
		c = f
		goto a
	}
	I = 0
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	J = 20
	aj = *(*int32)(unsafe.Add(a, uint32(g+J)))
	ak = *(*int32)(unsafe.Add(a, uint32(g+24)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	b = Fn4698(m, al, 36)
	a = m.M
	if b == I {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ak
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aj
	*(*int32)(unsafe.Add(a, uint32(b+24))) = W
	*(*int32)(unsafe.Add(a, uint32(b+20))) = X
	*(*int32)(unsafe.Add(a, uint32(b+8))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+4))) = I
r:
	if b == 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if am == 0 {
		c = b
		goto a
	}
s:
	K = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(an+88)))
	if L == K {
		N = K
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ao
t:
	if N == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if U != 0 {
		c = f
		goto a
	}
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	c = f
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	d = j
	goto b
}
func Fn620(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, g, d, h, i, x, j, k, e, l, n, y, o, p, q int32
	var r, s, t, f, u, v, z, w int32
	if l2 < 1 {
		goto a
	}
	if l2 == 1 {
		s = l0
		t = l1
		goto b
	}
	c = l0
	b = l1
	g = l2 & 2147483646
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[4])))
	if h&1 == 0 {
		goto d
	}
	i = 17302224
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+d))))
	j = x
f:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	k = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	l = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[4])))
	if l&k == 0 {
		goto g
	}
	n = 17302224
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n+e))))
	o = y
i:
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(o)
	p = 2
	q = c + p
	r = g + -2
	if r != 0 {
		c = q
		b = b + p
		g = r
		goto c
	}
	if l2&1 == 0 {
		goto a
	}
	s = q
	t = b + 2
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[4])))
	if u&1 == 0 {
		goto j
	}
	v = 17302224
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(v+f))))
	w = z
l:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(w)
a:
	return
d:
	if h&2 == 0 {
		j = d
		goto f
	}
	i = 17301968
	goto e
g:
	if l&2 == 0 {
		o = e
		goto i
	}
	n = 17301968
	goto h
j:
	if u&2 == 0 {
		w = f
		goto l
	}
	v = 17301968
	goto k
}
func Fn743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, z, g, j, A, B, k, C, D, b, E, F, c, l, h int32
	var n, o, p, q, r, G, d, H, I, J, K, e, s, L, t, u int32
	var v, f, i, N, O, w int32
	_ = D
	if !(-1 < l0) {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, y, 17003519)
		a = m.M
		return x
	}
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	if j == z {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = B + -1
	b = j
f:
	*(*int32)(unsafe.Add(a, uint32(b+268))) = l1 ^ 1
	*(*int32)(unsafe.Add(a, uint32(b+264))) = l1
	*(*int64)(unsafe.Add(a, uint32(b+256))) = 0
	if l0 == 0 {
		w = b
		goto g
	}
	if uint32(l0) < 257 {
		goto b
	}
	if l1 == 0 {
		goto h
	}
	if -1 < l0 {
		goto i
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, F, 16907705)
	a = m.M
	d = E
a:
	*(*int32)(unsafe.Add(a, uint32(b+256))) = d
	if d != 0 {
		goto b
	}
j:
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	if N != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6]))) = b
d:
	w = 0
g:
	return w
b:
	*(*int32)(unsafe.Add(a, uint32(b+260))) = l0
	return b
e:
	k = Fn2362(m, 272)
	a = m.M
	if k != 0 {
		b = k
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = Fn1132(m, C)
	a = m.M
	goto d
h:
	if -1 < l0 {
		goto l
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, I, 16907759)
	a = m.M
	f = H
c:
	*(*int32)(unsafe.Add(a, uint32(b+256))) = f
	if f != 0 {
		goto b
	}
	goto j
i:
	c = Fn2147(m, 20152128)
	a = m.M
	if c == 0 {
		d = 0
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l
	h = Fn740(m, l, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+28))) = h
	if h != 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= 1073741823 {
		goto n
	}
	d = 0
	goto a
m:
	p = 16
	q = h + p
	*(*int32)(unsafe.Add(a, uint32(c+20))) = q
	*(*int32)(unsafe.Add(a, uint32(c+p))) = q
	r = 8
	G = *(*int32)(unsafe.Add(a, uint32(h+r)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = G
	*(*int32)(unsafe.Add(a, uint32(c+r))) = l0
	d = c
	goto a
n:
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		d = 0
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = 0
	goto a
l:
	if l0 == 0 {
		f = 20268832
		goto c
	}
	if !(uint32(l0) < 2147483631) {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, K, 16928966)
		a = m.M
		f = J
		goto c
	}
	e = Fn2372(m, l0+17)
	a = m.M
	if e == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < s {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = s + 1
p:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l0
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l0+16))) = uint8(L)
	u = e
q:
	v = u
r:
	f = v
	goto c
o:
	t = Fn4137(m)
	a = m.M
	if t != 0 {
		u = t
		goto q
	}
	v = 0
	goto r
k:
	Fn2365(m, b)
	a = m.M
	goto d
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, f, g, C, D, h, e, d, p, q, j, k, r, s, t, u int32
	var v, w, E, b, i, F, l, x, G, H, I, y, z, n, A, J int32
	var K, c, o int32
	_, _, _, _ = G, H, J, K
	B = m.G0
	f = B - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if l4 == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if C != 0 {
		goto g
	}
f:
	D = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l3+16, g, 0)
	a = m.M
	o = D
b:
	m.G0 = f + 16
	return o
g:
	h = Fn852(m, l0, l3+16, g, l4, f+12)
	a = m.M
	if h == 0 {
		o = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, h, g|-2147483648, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if p < 1 {
		goto h
	}
	q = p
	j = h + g<<2
i:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	if s != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
c:
	t = q + -1
	if t != 0 {
		q = t
		j = j + 4
		goto i
	}
h:
	Fn2365(m, h+-4)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	w = 0
	E = m.G0
	b = E - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if d != 0 {
		goto j
	}
	if i == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if F != 0 {
		c = 0
		goto a
	}
k:
	l = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	if l2 == l {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	G = Fn4108(m, l0, x, 16878702, b+16)
	a = m.M
	c = l
a:
	m.G0 = b + 64
	o = c
	goto b
j:
	if i == 0 {
		c = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if I == 0 {
		c = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	n = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	if l2 == n {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	J = Fn4133(m, l0, A, 16797469, b+48)
	a = m.M
	c = n
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	H = Fn4108(m, l0, x, 16878656, b)
	a = m.M
	c = l
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	K = Fn4133(m, l0, A, 16797426, b+32)
	a = m.M
	c = n
	goto a
}
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, y, b, e, n, z, A, o, B, c, g, C, i, D, E, j int32
	var p, h, q, r, f, s, t, F, u, v, G, H, k, w, I, l int32
	var d int32
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if z&8 == x {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(n+28)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	if o != 0 {
		goto f
	}
e:
	B = Fn850(m, e, l0, l1, l2&2147483647, l3)
	a = m.M
	d = B
a:
	m.G0 = b + 32
	return d
f:
	c = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if c != 0 {
		goto g
	}
	if g == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if C != 0 {
		d = 0
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	i = 0
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = m.G0
	j = E - 16
	m.G0 = j
	p = e + 88
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	if h == i {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
b:
	f = Fn3064(m, 16878702, b)
	a = m.M
	if f == 0 {
		goto c
	}
	Fn4107(m, e, D, f)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	m.G0 = j + 16
	d = i
	goto a
g:
	if g == 0 {
		d = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if F == 0 {
		d = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	k = 16
	w = b + k
	I = m.G0
	l = I - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	Fn4134(m, e, H, 16797469, w)
	a = m.M
	m.G0 = l + k
	d = G
	goto a
}
func Fn897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, i, d, D, E, F, j, e, f, G, H, k, l, g, n int32
	var o, I, J, p, q, c, r, K, b, s, t, u, v, w, x, h int32
	var y, L, z, N, A int32
	_, _ = B, F
	if l1 == 0 {
		B = 0
		C = m.G0
		i = 16
		d = C - i
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d))) = 16960661
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 68
		D = *(*int32)(unsafe.Add(a, _consts[1]))
		E = *(*int32)(unsafe.Add(a, _consts[9]))
		F = Fn4108(m, D, E, 16879944, d)
		a = m.M
		m.G0 = d + i
		return 0
	}
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if f == j {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = H + -1
	Fn2197(m, f)
	a = m.M
	b = f
c:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
e:
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	y = b + -4
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | L&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 223
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	z = u + 3824
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	A = b
f:
	return A
b:
	k = 20156008
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	if g&4 == l {
		q = n
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	I = *(*int32)(unsafe.Add(a, uint32(o+16)))
	J = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = I + J
	q = n + p<<2 + (p+3)&-4 + 4
g:
	c = Fn4221(m, q, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != l))<<3)
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < r {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = r + 1
h:
	Fn2197(m, c)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if K&4 == 0 {
		goto a
	}
	Fn1893(m, c, k)
	a = m.M
a:
	if c == 0 {
		A = j
		goto f
	}
	b = c
	goto c
}
func Fn908(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, b, u, v, w, j, e, x, y, z, k, A, B, l, f, C int32
	var D, E, n, F, g, G, H, o, p, I, J, c, q, K, L, h int32
	var i, r, s, d int32
	_, _, _, _ = v, z, A, E
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if u == 20156312 {
		goto c
	}
	v = 0
	w = m.G0
	j = 16
	e = w - j
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = 16960661
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 361
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = Fn4108(m, x, y, 16879944, e)
	a = m.M
	m.G0 = e + j
d:
	A = 0
	B = m.G0
	l = 16
	f = B - l
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = 16960661
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 476
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = Fn4108(m, C, D, 16879944, f)
	a = m.M
	m.G0 = f + l
	d = 0
a:
	m.G0 = b + 16
	return d
e:
	n = 0
	F = Fn2158(m, k, 20280032, b+12)
	a = m.M
	if F < n {
		d = n
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	J = m.G0
	c = J - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	q = c + 12
	Fn2994(m, q)
	a = m.M
	K = Fn3065(m, q, 16997917, b)
	a = m.M
	if -1 < K {
		goto f
	}
	Fn2998(m, c+12)
	a = m.M
	h = 0
g:
	m.G0 = c + 48
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		d = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		d = h
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		d = h
		goto a
	}
	Fn2144(m, i)
	a = m.M
	d = h
	goto a
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k != 0 {
		goto e
	}
	goto d
f:
	L = Fn3011(m, c+12)
	a = m.M
	h = L
	goto g
}
func Fn914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, C, D, d, h, E, F, G, H, I, e, i, j, J, c int32
	var K, L, k, N, O, l, n, f, o, p, P, Q, q, r, b, s int32
	var R, t, u, v, w, x, g, y, S, z, T int32
	_ = I
	if l0 == 20156312 {
		goto f
	}
	if l2 == 0 {
		goto a
	}
	A = 148
	B = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	C = *(*int32)(unsafe.Add(a, _consts[22]))
	if B == C {
		goto c
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if i == 1 {
		goto d
	}
	j = 1
	J = Fn4245(m, 16943153, i, j, j)
	a = m.M
	if J != 0 {
		goto d
	}
	return 0
c:
	D = m.G0
	d = D - 16
	m.G0 = d
	h = 1
	if l2 == 0 {
		e = h
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if E == 20190240 {
		goto g
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	e = 0
b:
	m.G0 = d + 16
	if e != 0 {
		goto a
	}
	return 0
f:
	if l2 == 0 {
		goto a
	}
	goto c
g:
	F = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if F == 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16943153
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = Fn4103(m, H, 16806929, d)
	a = m.M
	e = G
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if c != 0 {
		goto h
	}
	k = 0
i:
	if k == 0 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[21]))
		Fn4116(m, O, 16927792)
		a = m.M
		return N
	}
	l = 20156312
	n = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	if f&4 == n {
		r = o
		goto j
	}
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	P = *(*int32)(unsafe.Add(a, uint32(p+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(p+12)))
	q = P + Q
	r = o + q<<2 + (q+3)&-4 + 4
j:
	b = Fn4221(m, r, (int32(uint32(f)>>14)&1+base.B2i32(f&24 != n))<<3)
	a = m.M
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = s + 1
k:
	Fn2197(m, b)
	a = m.M
	R = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if R&4 == 0 {
		goto e
	}
	Fn1893(m, b, l)
	a = m.M
e:
	if b != 0 {
		goto l
	}
	return 0
h:
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	L = *(*int32)(unsafe.Add(a, uint32(K+64)))
	k = base.B2i32(L != 0)
	goto i
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
m:
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	y = b + -4
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | S&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	z = u + 3824
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	return b
}
func Fn965(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, Y, h, d, Z, aa, i, j, ab, ac, t, u, o, f, v, w int32
	var x, y, z, p, A, ad, B, ae, b, C, k, c, q, D, af, ag int32
	var E, ah, ai, F, G, aj, ak, H, I, J, K, L, N, O, g, P int32
	var Q, al, R, r, S, am, T, U, l, V, W, s, X, e int32
	_ = ai
	n = 0
	Y = m.G0
	h = Y - 16
	m.G0 = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d != 0 {
		goto g
	}
	b = 20309452
b:
	if b == 0 {
		e = n
		goto a
	}
	if 1 <= d {
		goto h
	}
	e = b
a:
	m.G0 = h + 16
	return e
g:
	if !(-1 < d) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(d) {
		goto i
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	i = aa + d<<3
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	if j == Z {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24]))) = ac + -1
	Fn2197(m, j)
	a = m.M
	o = j
j:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	f = o
k:
	v = d << 2
	if v == 0 {
		goto l
	}
	base.MemoryFill(m, f+16, int32(0), v)
l:
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	p = f + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	A = f + -4
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | ad&3
	B = w + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	b = f
	goto b
d:
	b = 0
	goto b
m:
	u = Fn4137(m)
	a = m.M
	if u != 0 {
		f = u
		goto k
	}
	goto d
c:
	t = Fn4222(m, 20216096, d)
	a = m.M
	if t != 0 {
		o = t
		goto j
	}
	goto d
i:
	if 536870907 < uint32(d) {
		goto m
	}
	goto c
h:
	C = d
	k = 16
n:
	c = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q != 20225472 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		s = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	s = c
e:
	*(*int32)(unsafe.Add(a, uint32(b+k))) = s
	X = C + -1
	if X != 0 {
		C = X
		k = k + 4
		goto n
	}
	e = b
	goto a
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if af&16 != 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	E = 0
	ah = *(*int32)(unsafe.Add(a, _consts[21]))
	ai = Fn4103(m, ah, 17042995, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		e = E
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		e = E
		goto a
	}
q:
	Fn2144(m, b)
	a = m.M
	e = 0
	goto a
p:
	aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&16 != 0 {
		goto r
	}
	Fn4147(m, 16960939, 2441)
	a = m.M
	l = 0
f:
	if l != 0 {
		s = l
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		e = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		e = n
		goto a
	}
	goto q
r:
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if I&64 != 0 {
		O = 127
		goto s
	}
	J = 2
	K = int32(uint32(I)>>(uint(J)%32)) & 7
	if K == J {
		goto t
	}
	L = 1114111
u:
	if K == 1 {
		goto v
	}
	N = L
w:
	O = N
s:
	g = Fn3042(m, H, O)
	a = m.M
	if g != 0 {
		goto x
	}
	l = 0
	goto f
t:
	L = 65535
	goto u
v:
	N = 255
	goto w
x:
	P = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if P&32 == 0 {
		goto y
	}
	if P&64 != 0 {
		goto z
	}
	Q = 28
A:
	R = g + Q
B:
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if r&32 == 0 {
		goto C
	}
	if r&64 != 0 {
		goto D
	}
	S = 28
E:
	T = c + S
F:
	U = int32(uint32(r)>>2) & 7 * H
	if U == 0 {
		goto G
	}
	base.MemoryCopy(m, R, T, U)
G:
	l = g
	goto f
y:
	al = *(*int32)(unsafe.Add(a, uint32(g+28)))
	R = al
	goto B
z:
	Q = 20
	goto A
C:
	am = *(*int32)(unsafe.Add(a, uint32(c+28)))
	T = am
	goto F
D:
	S = 20
	goto E
}
func Fn1045(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, k, l, n, d, o, p, q, e, r, s int32
	var t, f, u, v int32
	g = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	j = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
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
	n = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	q = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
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
	t = l0 + 24
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1144(m *base.Module, l0 int32) {
	a := m.M
	var e, b, k, l, n, f, c, g, h, d, o, p, i, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	if e == 0 {
	} else {
		b = e
		for {
			k = *(*int32)(unsafe.Add(a, uint32(b+8)))
			*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = k
			l = *(*int32)(unsafe.Add(a, uint32(b+4)))
			n = *(*int32)(unsafe.Add(a, uint32(l+160)))
			m.T0[n].(func(*base.Module, int32))(m, b)
			a = m.M
			f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
			if f != 0 {
				b = f
				continue
			}
			break
			break
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = 0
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
	d = 544
	for {
		o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
		p = Fn4809(m)
		a = m.M
		Fn2680(m, l0, o, 1, base.B2i32(l0 == p))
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
func Fn1178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, e, N, O, o, p, q, P, r, s, j, t, u, Q, R, S int32
	var v, T, U, f, w, V, x, c, y, d, W, g, h, X, Y, z int32
	var A, B, k, C, D, b, Z, aa, ab, ac, E, F, G, H, l, I int32
	var ad, J, ae, i, K, n int32
	L = m.G0
	e = L - 16
	m.G0 = e
	if l1 != 0 {
		goto h
	}
	o = 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	q = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if o == 0 {
		goto j
	}
	if q <= -1 {
		goto d
	}
	f = 1
b:
	w = 0
	V = Fn1109(m, l0, f, l1, 1, e+8)
	a = m.M
	if V < w {
		n = w
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x != 0 {
		goto k
	}
	c = 20198636
l:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != 0 {
		goto m
	}
	d = 20198636
n:
	W = 0
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if h == W {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = Y + -1
	Fn2197(m, h)
	a = m.M
	b = h
p:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+85))))
	if aa&64 != 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+85))))
	if ac&64 == 0 {
		i = b
		goto a
	}
q:
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	l = b + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	I = b + -4
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | ad&3
	J = E + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = l
	K = b
r:
	n = K
e:
	m.G0 = e + 16
	return n
h:
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+64)))
	o = base.B2i32(O != 0)
	goto i
f:
	if p != 20216096 {
		goto c
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if s < 1 {
		f = r
		goto b
	}
	j = l1 + 16
	t = s
s:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(u+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	if -1 < R {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if S&64 == 0 {
		goto c
	}
	v = t + -1
	if v == 0 {
		f = r
		goto b
	}
	j = j + 4
	t = v
	goto s
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+87))))
	if P&64 == 0 {
		goto f
	}
	f = 0
	goto b
j:
	if -1 < q {
		goto f
	}
	goto d
c:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, U, 17024867)
	a = m.M
	n = T
	goto e
k:
	c = x
	goto l
m:
	d = y
	goto n
a:
	K = i
	goto r
o:
	z = Fn4222(m, 20216096, 2)
	a = m.M
	if z != 0 {
		b = z
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto g
	}
	Fn2144(m, c)
	a = m.M
g:
	k = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		i = k
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		i = k
		goto a
	}
	Fn2144(m, d)
	a = m.M
	i = k
	goto a
}
func Fn1228(m *base.Module, l0 int32) {
	a := m.M
	var f, g, e, t, h, i, j, k, u, v, l, w, x, y, b, n int32
	var o, c, p, q, d, r, s, z, A int32
	f = 0
	g = -4
	e = l0 + g
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	h = t & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	l = v + 3824
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w + -1
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x & 1
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if y == f {
	} else {
		Fn3367(m, l0)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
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
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(z+160)))
	m.T0[A].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1270(m *base.Module, l0 int32) {
	a := m.M
	var D, g, b, E, h, i, j, k, F, l, G, n, H, I, o, c int32
	var p, q, r, d, s, t, J, e, u, K, L, v, w, f, x, N int32
	var y, O, z, P, Q, A, R, S, B, C int32
	D = Fn2150(m, l0)
	a = m.M
	if D != 0 {
		goto a
	}
	g = -4
	b = l0 + g
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	h = E & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F&3 | h
	l = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	n = G + 3824
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H + -1
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I & 1
	o = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	r = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J & -2
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	if 79 < uint32(u) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = l0
	return
a:
	return
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(L+84)))
	w = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f == 0 {
		goto e
	}
	x = -4
	N = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	y = N & x
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	O = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	z = f + 4
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = P&3 | y
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	A = Q + 3824
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = R + -1
e:
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	B = S + 3752
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C < 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + -1
f:
	Fn2375(m, l0+(v<<17>>31-base.B2i32(v&24 != 0))<<3)
	a = m.M
	goto a
	goto a
}
func Fn1331(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, W, b, X, Y, i, w, Z, aa, ab, ac, ad, ae, x, af, y int32
	var ag, z, ah, A, j, B, C, ai, k, D, f, r, E, aj, F, G int32
	var ak, al, s, H, am, an, ao, I, t, ap, aq, J, K, ar, c, L int32
	var as, N, l, O, P, at, n, o, au, av, g, aw, Q, p, R, S int32
	var d, ax, T, U, u, v, V, h, e int32
	_, _, _ = ao, aw, ax
	q = 0
	W = m.G0
	b = W - 16
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q <= X {
		goto h
	}
	e = 20198636
a:
	m.G0 = b + 16
	return e
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	Y = m.G0
	i = Y - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	w = 4
	Z = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&w != 0 {
		goto i
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, ac, 16924329)
	a = m.M
	x = ab
j:
	m.G0 = i + 16
	if x == 0 {
		e = q
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = Fn3114(m, af, b+8)
	a = m.M
	if y == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = 0
	r = ag
	E = y
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = 2147483647
	if uint32(r) < uint32(F) {
		goto m
	}
	G = F
e:
	ak = Fn4272(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = al
	s = Fn12336(m, aj, E, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4273(m, ak)
	a = m.M
	if -1 < s {
		goto f
	}
	if H != 27 {
		goto f
	}
	am = Fn6923(m)
	a = m.M
	if am == 0 {
		goto e
	}
	I = 27
n:
	*(*int32)(unsafe.Add(a, _consts[32])) = I
	t = -1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[32]))
	if f == ap {
		c = t
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = ar
p:
	if c != -1 {
		goto q
	}
	if aq != 6 {
		e = 0
		goto a
	}
	L = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	N = as + 88
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if l == L {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	e = 20198636
	goto a
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ae = Fn4230(m, l1, l1+16, ad, 16971054, i+12, 0)
	a = m.M
	x = ae
	goto j
k:
	z = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	A = ah + 88
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	if j == z {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = Fn3092(m, ai, 0, 16936819)
	a = m.M
	if k == 0 {
		e = q
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	f = k
	r = D
	E = k + 16
	goto l
m:
	G = r
	goto e
f:
	if -1 < s {
		t = s
		goto o
	}
	an = *(*int32)(unsafe.Add(a, _consts[33]))
	ao = Fn4141(m, an)
	a = m.M
	I = H
	goto n
q:
	if 1029 < uint32(c+5) {
		goto r
	}
	h = c<<4 + 20252432
b:
	e = h
	goto a
r:
	if 2147483646 < uint32(c+1073741823) {
		goto s
	}
	at = 0
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	if o == at {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23]))) = au
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24]))) = av + -1
	Fn2197(m, o)
	a = m.M
	p = o
u:
	R = c >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = c ^ R - R
	S = 8
	*(*int32)(unsafe.Add(a, uint32(p+S))) = int32(uint32(c)>>30)&2 | S
	h = p
	goto b
s:
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto v
	}
	ax = Fn4137(m)
	a = m.M
	h = 0
	goto b
t:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		aw = Fn4137(m)
		a = m.M
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	Q = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = Q + 1
w:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	p = g
	goto u
v:
	T = c >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	U = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = U + 1
x:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(c)>>30)&2 | 16
	u = d + 12
	v = c ^ T - T
y:
	*(*int32)(unsafe.Add(a, uint32(u))) = v & 1073741823
	V = int32(uint32(v) >> 30)
	if V != 0 {
		u = u + 4
		v = V
		goto y
	}
	h = d
	goto b
}
func Fn1426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, b, r, S, T, c, U, g, s, t, i, o, V, d, p, W int32
	var X, Y, u, v, e, Z, w, x, aa, y, ab, z, A, ac, B, C int32
	var D, ad, h, E, F, G, j, k, q, H, ae, af, I, l, ag, ah int32
	var J, ai, K, aj, L, ak, N, n, O, P, Q, f int32
	_, _ = ac, af
	R = m.G0
	b = R - 16
	m.G0 = b
	r = -3
	if uint32(r) < uint32(l2+r) {
		goto i
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, T, 16807253)
	a = m.M
	f = S
a:
	m.G0 = b + 16
	return f
i:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 2 {
		g = 20198636
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = U
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	t = Fn1414(m, s, c, 1, b+12)
	a = m.M
	if t == -2 {
		goto b
	}
	if -1 < t {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if i == 0 {
		goto l
	}
	o = b + 12
	V = m.G0
	d = V - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if p == 20193232 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if W&536870912 != 0 {
		goto c
	}
	X = Fn2627(m, p, 20193232)
	a = m.M
	if X != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	q = -1
g:
	m.G0 = d + 16
	if q < 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H != 0 {
		f = H
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	ae = *(*int32)(unsafe.Add(a, _consts[35]))
	af = Fn4103(m, ae, 16952024, b)
	a = m.M
b:
	l = 0
	ag = *(*int32)(unsafe.Add(a, _consts[35]))
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if J == l {
		K = l
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = ai
m:
	aj = Fn4118(m, K, ag)
	a = m.M
	if aj == 0 {
		f = l
		goto a
	}
	L = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	N = ak + 88
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if n == L {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	Fn2144(m, n)
	a = m.M
d:
	if g == 0 {
		f = l
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
n:
	f = g
	goto a
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I != 0 {
		f = I
		goto a
	}
	goto b
c:
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if Y != 20225472 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if u != -1 {
		D = u
		goto h
	}
o:
	v = Fn2165(m, c)
	a = m.M
	if v != -1 {
		D = v
		goto h
	}
	e = Fn4125(m)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	if Z == w {
		goto p
	}
	Fn4105(m, e)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	q = -1
	goto g
h:
	ad = Fn1781(m, i, c, D, d+12)
	a = m.M
	if ad != -3 {
		goto q
	}
	j = 0
	k = -1
f:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	q = k
	goto g
p:
	x = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if x != 20193232 {
		goto r
	}
	z = 17036955
	A = w
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ac = Fn4103(m, A, z, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
	goto e
r:
	aa = Fn2627(m, x, 20193232)
	a = m.M
	if aa != 0 {
		goto t
	}
	y = 17036996
u:
	ab = *(*int32)(unsafe.Add(a, _consts[21]))
	z = y
	A = ab
	goto s
t:
	y = 17036955
	goto u
q:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		E = 0
		j = E
		k = E
		goto f
	}
	F = 1
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		j = h
		k = F
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	j = h
	k = F
	goto f
}
func Fn1465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, aB, l, K, aC, aD, aE, aF, aG, n, L, aH, w, N, aI int32
	var aJ, aK, aL, i, aM, o, O, P, f, g, aN, aO, Q, aP, aQ, aR int32
	var aS, aT, aU, R, S, x, T, U, V, y, z, aV, aW, W, X, j int32
	var h, b, aX, Y, Z, aa, ab, A, ac, aY, ad, aZ, k, p, ae, af int32
	var ag, ah, q, a0, c, ai, a1, aj, B, C, ak, al, r, D, am, a2 int32
	var an, E, F, ao, ap, s, aq, a3, ar, G, H, as, at, t, au, a4 int32
	var av, I, J, aw, ax, u, v, ay, az, e int32
	_ = aG
	aA = m.G0
	d = aA - 16
	m.G0 = d
	if l2 == 0 {
		goto j
	}
	aB = m.G0
	l = aB - 16
	m.G0 = l
	K = 1
	if l2 == 0 {
		n = K
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aC == 20190240 {
		goto l
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	n = 0
c:
	m.G0 = l + 16
	if n != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = d + 16
	return e
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	L = 1
	aH = m.G0
	w = aH - 16
	m.G0 = w
	N = 4
	aI = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+87))))
	if aJ&N != 0 {
		goto m
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, aL, 16924280)
	a = m.M
	j = aK
b:
	m.G0 = w + 16
	if j != 0 {
		goto n
	}
	e = 0
	goto a
l:
	aD = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aD == 0 {
		n = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 16943141
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[21]))
	aG = Fn4103(m, aF, 16806929, l)
	a = m.M
	n = aE
	goto c
n:
	h = 0
	b = Fn2624(m, l0, h)
	a = m.M
	if b == h {
		goto k
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aX&64 == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+3836)))
	aa = Z + 4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	A = b + -8
	*(*int32)(unsafe.Add(a, uint32(ab))) = A
	ac = b + -4
	aY = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab | aY&3
	ad = Y + 3824
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa))) = A
k:
	if b == 0 {
		e = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != p {
		goto o
	}
	e = b
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aM = Fn4245(m, 16943141, i, L, L)
	a = m.M
	if aM == 0 {
		j = 0
		goto b
	}
	o = 1
	if i < o {
		j = o
		goto b
	}
	O = i & 3
	if uint32(i) < 4 {
		T = 0
		U = d
		goto p
	}
	P = 0
	f = l1 + 28
	g = d
q:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	aO = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	Q = 4
	aP = *(*int32)(unsafe.Add(a, uint32(g+Q)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	R = 16
	S = g + R
	x = P + Q
	if i&2147483644 != x {
		P = x
		f = f + R
		g = S
		goto q
	}
	if O == 0 {
		j = o
		goto b
	}
	T = x
	U = S
p:
	V = O
	y = T<<2 + l1 + 16
	z = U
r:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	W = 4
	X = V + -1
	if X != 0 {
		V = X
		y = y + W
		z = z + W
		goto r
	}
	j = o
	goto b
o:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
s:
	af = b + 8
	*(*int32)(unsafe.Add(a, uint32(af))) = p
	if k == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	a0 = m.G0
	c = a0 - 16
	m.G0 = c
	ai = 20279936
	a1 = Fn2158(m, q, ai, c+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj == 0 {
		r = a1
		goto e
	}
	B = Fn2171(m, b, ai, aj)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		r = B
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = al
	if al != 0 {
		r = B
		goto e
	}
	Fn2144(m, C)
	a = m.M
	r = B
e:
	D = -1
	if r < 0 {
		v = D
		goto f
	}
	am = 20280032
	a2 = Fn2158(m, q, am, c+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an == 0 {
		s = a2
		goto g
	}
	E = Fn2171(m, b, am, an)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		s = E
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ap
	if ap != 0 {
		s = E
		goto g
	}
	Fn2144(m, F)
	a = m.M
	s = E
g:
	if s < 0 {
		v = D
		goto f
	}
	aq = 20280564
	a3 = Fn2158(m, q, aq, c+12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar == 0 {
		t = a3
		goto h
	}
	G = Fn2171(m, b, aq, ar)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		t = G
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = at
	if at != 0 {
		t = G
		goto h
	}
	Fn2144(m, H)
	a = m.M
	t = G
h:
	if t < 0 {
		v = D
		goto f
	}
	au = 20278032
	a4 = Fn2158(m, q, au, c+12)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av == 0 {
		u = a4
		goto i
	}
	I = Fn2171(m, b, au, av)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aw {
		u = I
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ax
	if ax != 0 {
		u = I
		goto i
	}
	Fn2144(m, J)
	a = m.M
	u = I
i:
	v = u >> 31
f:
	m.G0 = c + 16
	if !(v <= -1) {
		e = b
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		e = h
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		e = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = h
	goto a
}
func Fn1474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, aB, l, K, aC, aD, aE, aF, aG, n, L, aH, w, N, aI int32
	var aJ, aK, aL, i, aM, o, O, P, f, g, aN, aO, Q, aP, aQ, aR int32
	var aS, aT, aU, R, S, x, T, U, V, y, z, aV, aW, W, X, j int32
	var h, b, aX, Y, Z, aa, ab, A, ac, aY, ad, aZ, k, p, ae, af int32
	var ag, ah, q, a0, c, ai, a1, aj, B, C, ak, al, r, D, am, a2 int32
	var an, E, F, ao, ap, s, aq, a3, ar, G, H, as, at, t, au, a4 int32
	var av, I, J, aw, ax, u, v, ay, az, e int32
	_ = aG
	aA = m.G0
	d = aA - 16
	m.G0 = d
	if l2 == 0 {
		goto j
	}
	aB = m.G0
	l = aB - 16
	m.G0 = l
	K = 1
	if l2 == 0 {
		n = K
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aC == 20190240 {
		goto l
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	n = 0
c:
	m.G0 = l + 16
	if n != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = d + 16
	return e
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	L = 1
	aH = m.G0
	w = aH - 16
	m.G0 = w
	N = 4
	aI = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+87))))
	if aJ&N != 0 {
		goto m
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, aL, 16924280)
	a = m.M
	j = aK
b:
	m.G0 = w + 16
	if j != 0 {
		goto n
	}
	e = 0
	goto a
l:
	aD = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aD == 0 {
		n = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 16943168
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[21]))
	aG = Fn4103(m, aF, 16806929, l)
	a = m.M
	n = aE
	goto c
n:
	h = 0
	b = Fn2624(m, l0, h)
	a = m.M
	if b == h {
		goto k
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aX&64 == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+3836)))
	aa = Z + 4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	A = b + -8
	*(*int32)(unsafe.Add(a, uint32(ab))) = A
	ac = b + -4
	aY = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab | aY&3
	ad = Y + 3824
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa))) = A
k:
	if b == 0 {
		e = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != p {
		goto o
	}
	e = b
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aM = Fn4245(m, 16943168, i, L, L)
	a = m.M
	if aM == 0 {
		j = 0
		goto b
	}
	o = 1
	if i < o {
		j = o
		goto b
	}
	O = i & 3
	if uint32(i) < 4 {
		T = 0
		U = d
		goto p
	}
	P = 0
	f = l1 + 28
	g = d
q:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	aO = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	Q = 4
	aP = *(*int32)(unsafe.Add(a, uint32(g+Q)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	R = 16
	S = g + R
	x = P + Q
	if i&2147483644 != x {
		P = x
		f = f + R
		g = S
		goto q
	}
	if O == 0 {
		j = o
		goto b
	}
	T = x
	U = S
p:
	V = O
	y = T<<2 + l1 + 16
	z = U
r:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	W = 4
	X = V + -1
	if X != 0 {
		V = X
		y = y + W
		z = z + W
		goto r
	}
	j = o
	goto b
o:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
s:
	af = b + 8
	*(*int32)(unsafe.Add(a, uint32(af))) = p
	if k == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	a0 = m.G0
	c = a0 - 16
	m.G0 = c
	ai = 20279936
	a1 = Fn2158(m, q, ai, c+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj == 0 {
		r = a1
		goto e
	}
	B = Fn2171(m, b, ai, aj)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		r = B
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = al
	if al != 0 {
		r = B
		goto e
	}
	Fn2144(m, C)
	a = m.M
	r = B
e:
	D = -1
	if r < 0 {
		v = D
		goto f
	}
	am = 20280032
	a2 = Fn2158(m, q, am, c+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an == 0 {
		s = a2
		goto g
	}
	E = Fn2171(m, b, am, an)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		s = E
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ap
	if ap != 0 {
		s = E
		goto g
	}
	Fn2144(m, F)
	a = m.M
	s = E
g:
	if s < 0 {
		v = D
		goto f
	}
	aq = 20280564
	a3 = Fn2158(m, q, aq, c+12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar == 0 {
		t = a3
		goto h
	}
	G = Fn2171(m, b, aq, ar)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		t = G
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = at
	if at != 0 {
		t = G
		goto h
	}
	Fn2144(m, H)
	a = m.M
	t = G
h:
	if t < 0 {
		v = D
		goto f
	}
	au = 20278032
	a4 = Fn2158(m, q, au, c+12)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av == 0 {
		u = a4
		goto i
	}
	I = Fn2171(m, b, au, av)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aw {
		u = I
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ax
	if ax != 0 {
		u = I
		goto i
	}
	Fn2144(m, J)
	a = m.M
	u = I
i:
	v = u >> 31
f:
	m.G0 = c + 16
	if !(v <= -1) {
		e = b
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		e = h
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		e = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = h
	goto a
}
func Fn1570(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, e, A, B, i, j, f, k, l, C, D, n, o, c, p int32
	var E, b, F, q, r, s, t, g, u, G, v, H, w, x, y, I int32
	var J, z int32
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if e == h {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = B + -1
	Fn2197(m, e)
	a = m.M
	b = e
e:
	F = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	u = b + -4
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | G&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = F
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	v = q + 3824
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	if 536870911 < uint32(l0) {
		goto f
	}
	w = Fn2362(m, l0<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = w
	if w != 0 {
		goto g
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = Fn1132(m, I)
	a = m.M
	return J
b:
	return z
d:
	i = 20187664
	j = 0
	f = *(*int32)(unsafe.Add(a, _consts[37]))
	k = *(*int32)(unsafe.Add(a, _consts[38]))
	if f&4 == j {
		o = k
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[39]))
	C = *(*int32)(unsafe.Add(a, uint32(l+16)))
	D = *(*int32)(unsafe.Add(a, uint32(l+12)))
	n = C + D
	o = k + n<<2 + (n+3)&-4 + 4
h:
	c = Fn4221(m, o, (int32(uint32(f)>>14)&1+base.B2i32(f&24 != j))<<3)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = i
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < p {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = p + 1
i:
	Fn2197(m, c)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if E&4 == 0 {
		goto c
	}
	Fn1893(m, c, i)
	a = m.M
c:
	if c == 0 {
		z = h
		goto b
	}
	b = c
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l0
	z = b
	goto b
}
func Fn1653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, i, c, y, z, A, B, C, j, k, b, d, D, l, n int32
	var o, p, q, E, g, h, r, F, e, s, t, f, u, v int32
	_, _ = w, A
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if l0 == 0 {
		w = 0
		x = m.G0
		i = 16
		c = x - i
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c))) = 16960771
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 604
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		z = *(*int32)(unsafe.Add(a, _consts[9]))
		A = Fn4108(m, y, z, 16879944, c)
		a = m.M
		m.G0 = c + i
		return -1
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+84)))
	j = C & 16777216
	if j != 0 {
		b = l0
		goto d
	}
	k = Fn507(m, l0)
	a = m.M
	if k != 0 {
		b = k
		goto d
	}
	return -1
d:
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(d) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = D * (1 - d&3)
b:
	if j != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	return f
e:
	l = 3
	n = int32(uint32(d) >> (uint(l) % 32))
	o = d & l
	p = 1 - o
	q = n<<2 + b
	E = *(*int32)(unsafe.Add(a, uint32(q+8)))
	g = E
	h = q + 4
	r = n + -1
f:
	if 4 <= uint32(g) {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	e = F | g<<30
	s = r + -1
	if 0 < s {
		g = e
		h = h + -4
		r = s
		goto f
	}
	if e < 0 {
		goto g
	}
	f = e * p
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	f = -1
	goto b
g:
	if uint32(o) < 2 {
		goto a
	}
	t = -2147483648
	if e == t {
		f = t
		goto b
	}
	goto a
	goto a
}
func Fn1802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, i, j, g, p, c, k, e, q, d, l, h, f int32
	_ = q
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if o != 20225472 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if i != -1 {
		g = i
		goto b
	}
e:
	j = Fn2165(m, l2)
	a = m.M
	if j != -1 {
		g = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
c:
	f = 0
a:
	m.G0 = b + 16
	return f
b:
	p = Fn1781(m, l0, l2, g, b+8)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto f
	}
	e = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	switch p + 3 {
	case 0:
		f = 0
		goto a
	default:
	case 2:
		goto g
	}
	if e != 1 {
		f = l0
		goto a
	}
g:
	q = Fn1781(m, l1, l2, g, b+12)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(k < 1073741824) {
		e = c | 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto d
h:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l < 1073741824 {
		goto i
	}
	h = d | 1
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	if h != 1 {
		f = l1
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	h = d
	goto j
}
func Fn1831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, I, n, o, J, K, p, c, L, q, N, O, r, e, s int32
	var t, f, u, g, h, v, w, x, i, y, P, z, j, k, A, Q int32
	var B, C, R, D, l, E, F, G, S, d int32
	_ = R
	H = m.G0
	b = H - 16
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if I != 20225472 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if n != -1 {
		F = n
		goto d
	}
f:
	o = Fn2165(m, l1)
	a = m.M
	if o != -1 {
		F = o
		goto d
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	p = K + 88
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	if L == q {
		goto g
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	r = O + 88
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	if e == N {
		goto b
	}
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
	d = -1
a:
	m.G0 = b + 16
	return d
d:
	G = Fn1781(m, l0, l1, F, b+12)
	a = m.M
	if G == -3 {
		d = -1
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = base.B2i32(G != -1) & base.B2i32(S != 0)
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f != 20193232 {
		goto h
	}
	B = 17036955
	C = q
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	R = Fn4103(m, C, B, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		d = -1
		goto a
	}
	l = -1
	E = D + l
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		d = l
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = l
	goto a
h:
	u = 20193232
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto j
	}
	h = f
k:
	if h != u {
		goto l
	}
	k = 1
e:
	if k != 0 {
		goto m
	}
	A = 17036996
n:
	Q = *(*int32)(unsafe.Add(a, _consts[21]))
	B = A
	C = Q
	goto i
c:
	k = j
	goto e
j:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if x < 1 {
		j = w
		goto c
	}
	i = g + 16
	y = x
o:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P == u {
		goto p
	}
	z = y + -1
	if z == 0 {
		j = w
		goto c
	}
	i = i + 4
	y = z
	goto o
q:
	j = 0
	goto c
l:
	v = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if v != 0 {
		h = v
		goto k
	}
	goto q
p:
	k = 1
	goto e
m:
	A = 17036955
	goto n
}
func Fn1918(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, G, d, b, g, e, f, o, h, H, p, q, r, s, i int32
	var I, t, c, J, u, v, w, x, y, j, K, z, L, A, B, C int32
	var D, k, N, E, F int32
	if l2 == 0 {
	} else {
		l = -1
		n = l0 + 4
		G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		d = int32(int64(l<<(uint(G)%32)) ^ int64(l))
		b = l0 + 20
		g = l1
		e = 0
		for {
			f = *(*int32)(unsafe.Add(a, uint32(g)))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
			if 7 < uint32(o) {
				c = f & d
				if 15 < uint32(o) {
					L = *(*int32)(unsafe.Add(a, uint32(b+c<<2)))
					if L == -1 {
						E = c
					} else {
						A = f
						B = c
						for {
							C = 5
							D = int32(uint32(A) >> (uint(C) % 32))
							k = (D + B*C + 1) & d
							N = *(*int32)(unsafe.Add(a, uint32(b+k<<2)))
							if N != -1 {
								A = D
								B = k
								continue
							}
							break
							break
						}
						E = k
					}
					*(*int32)(unsafe.Add(a, uint32(b+E<<2))) = e
				} else {
					J = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<1))))
					if J == 65535 {
						z = c
					} else {
						u = f
						v = c
						for {
							w = 5
							x = int32(uint32(u) >> (uint(w) % 32))
							y = 1
							j = (x + v*w + y) & d
							K = int32(*(*uint16)(unsafe.Add(a, uint32(b+j<<(uint(y)%32)))))
							if K != 65535 {
								u = x
								v = j
								continue
							}
							break
							break
						}
						z = j
					}
					*(*uint16)(unsafe.Add(a, uint32(b+z<<1))) = uint16(e)
				}
			} else {
				h = f & d
				H = int32(*(*uint8)(unsafe.Add(a, uint32(b+h))))
				if H == 255 {
					t = h
				} else {
					p = f
					q = h
					for {
						r = 5
						s = int32(uint32(p) >> (uint(r) % 32))
						i = (s + q*r + 1) & d
						I = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
						if I != 255 {
							p = s
							q = i
							continue
						}
						break
						break
					}
					t = i
				}
				*(*uint8)(unsafe.Add(a, uint32(b+t))) = uint8(e)
			}
			F = e + 1
			if F != l2 {
				g = g + 12
				e = F
				continue
			}
			break
			break
		}
	}
	return
}
func Fn1919(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, G, d, b, g, e, H, f, o, h, I, p, q, r, s int32
	var i, J, t, c, K, u, v, w, x, y, j, L, z, N, A, B int32
	var C, D, k, O, E, F int32
	if l2 == 0 {
	} else {
		l = -1
		n = l0 + 4
		G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		d = int32(int64(l<<(uint(G)%32)) ^ int64(l))
		b = l0 + 20
		g = l1
		e = 0
		for {
			H = *(*int32)(unsafe.Add(a, uint32(g)))
			f = *(*int32)(unsafe.Add(a, uint32(H+12)))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
			if 7 < uint32(o) {
				c = f & d
				if 15 < uint32(o) {
					N = *(*int32)(unsafe.Add(a, uint32(b+c<<2)))
					if N == -1 {
						E = c
					} else {
						A = f
						B = c
						for {
							C = 5
							D = int32(uint32(A) >> (uint(C) % 32))
							k = (D + B*C + 1) & d
							O = *(*int32)(unsafe.Add(a, uint32(b+k<<2)))
							if O != -1 {
								A = D
								B = k
								continue
							}
							break
							break
						}
						E = k
					}
					*(*int32)(unsafe.Add(a, uint32(b+E<<2))) = e
				} else {
					K = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<1))))
					if K == 65535 {
						z = c
					} else {
						u = f
						v = c
						for {
							w = 5
							x = int32(uint32(u) >> (uint(w) % 32))
							y = 1
							j = (x + v*w + y) & d
							L = int32(*(*uint16)(unsafe.Add(a, uint32(b+j<<(uint(y)%32)))))
							if L != 65535 {
								u = x
								v = j
								continue
							}
							break
							break
						}
						z = j
					}
					*(*uint16)(unsafe.Add(a, uint32(b+z<<1))) = uint16(e)
				}
			} else {
				h = f & d
				I = int32(*(*uint8)(unsafe.Add(a, uint32(b+h))))
				if I == 255 {
					t = h
				} else {
					p = f
					q = h
					for {
						r = 5
						s = int32(uint32(p) >> (uint(r) % 32))
						i = (s + q*r + 1) & d
						J = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
						if J != 255 {
							p = s
							q = i
							continue
						}
						break
						break
					}
					t = i
				}
				*(*uint8)(unsafe.Add(a, uint32(b+t))) = uint8(e)
			}
			F = e + 1
			if F != l2 {
				g = g + 8
				e = F
				continue
			}
			break
			break
		}
	}
	return
}
func Fn1959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, R, S, c, T, g, r, U, s, t, j, h, e, V, u, v int32
	var w, x, f, W, X, Y, k, Z, l, y, z, aa, A, B, n, ab int32
	var d, o, ac, C, ad, D, E, F, G, b, H, ae, af, I, J, ag int32
	var K, ah, ai, L, N, aj, O, ak, p, P, Q, q int32
	_ = V
	i = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if R == i {
		q = i
		goto a
	}
	S = m.G0
	c = S - 16
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if T == g {
		goto h
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	j = r
	h = int32(1) << (uint(r) % 32)
i:
	if 28 < uint32(j) {
		goto j
	}
	e = Fn2362(m, int32(4)<<(uint(j)%32))
	a = m.M
	if e != 0 {
		goto k
	}
j:
	V = Fn4137(m)
	a = m.M
	d = -1
b:
	m.G0 = c + 16
	if -1 < d {
		goto l
	}
	o = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if C == o {
		D = o
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = ad
m:
	if D != 0 {
		goto n
	}
	E = o
o:
	return E
a:
	return q
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if l1 != 0 {
		b = l1
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(F+d<<2)))
	if G == 0 {
		q = i
		goto a
	}
	b = G
p:
	*(*int32)(unsafe.Add(a, uint32(F+d<<2))) = 0
	H = l0 + 32
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if ae != b {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(H))) = af
c:
	K = l0 + 36
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if ah != b {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ai
d:
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	O = l0 + 52
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	if Q != 0 {
		goto e
	}
	Fn2144(m, p)
	a = m.M
e:
	Fn2365(m, b)
	a = m.M
	q = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	n = Fn1781(m, l0, l2, l3, c+12)
	a = m.M
	if n != -1 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B+16)))
	d = ab
	goto b
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	t = int32(1) << (uint(s) % 32)
	if U == t {
		B = g
		goto f
	}
	j = s
	h = t
	goto i
k:
	u = 1
	if u < h {
		goto t
	}
	v = u
u:
	w = v << 2
	if w == 0 {
		goto v
	}
	base.MemoryFill(m, e, int32(0), w)
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if x == 0 {
		goto g
	}
	f = x
w:
	W = *(*int32)(unsafe.Add(a, uint32(f+4)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	k = Fn1781(m, l0, X, W, c+8)
	a = m.M
	if k != -1 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	l = Z
y:
	if -1 < l {
		goto z
	}
	Fn2365(m, e)
	a = m.M
	d = -1
	goto b
t:
	v = h
	goto u
g:
	z = l0 + 40
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn2365(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = h
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	A = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = A
	B = A
	goto f
x:
	l = k | k>>31
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(e+l<<2))) = f
	y = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if y != 0 {
		f = y
		goto w
	}
	goto g
s:
	d = n | n>>31
	goto b
n:
	E = -1
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if I == 0 {
		goto c
	}
	J = 8
	ag = *(*int32)(unsafe.Add(a, uint32(b+J)))
	*(*int32)(unsafe.Add(a, uint32(I+J))) = ag
	goto c
r:
	L = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if L == 0 {
		goto d
	}
	N = 12
	aj = *(*int32)(unsafe.Add(a, uint32(b+N)))
	*(*int32)(unsafe.Add(a, uint32(L+N))) = aj
	goto d
}
func Fn1998(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, y, f, g, c, h, i, z, A, j, k, b, l, B, d int32
	var n, o, p, q, e, r, C, s, t, D, E, F, u, v int32
	var G, H, I, J, K int64
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		f = 20195516
		g = 0
		c = *(*int32)(unsafe.Add(a, _consts[42]))
		h = *(*int32)(unsafe.Add(a, _consts[43]))
		if c&4 == g {
			k = h
		} else {
			i = *(*int32)(unsafe.Add(a, _consts[44]))
			z = *(*int32)(unsafe.Add(a, uint32(i+16)))
			A = *(*int32)(unsafe.Add(a, uint32(i+12)))
			j = z + A
			k = h + j<<2 + (j+3)&-4 + 4
		}
		b = Fn4221(m, k, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != g))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = f
			l = *(*int32)(unsafe.Add(a, _consts[45]))
			if 1073741823 < l {
			} else {
				*(*int32)(unsafe.Add(a, _consts[45])) = l + 1
			}
			Fn2197(m, b)
			a = m.M
			B = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
			if B&4 == 0 {
			} else {
				Fn1893(m, b, f)
				a = m.M
			}
		}
		if b != 0 {
			d = 0
			n = *(*int32)(unsafe.Add(a, _consts[5]))
			o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
			p = o + 4
			q = *(*int32)(unsafe.Add(a, uint32(p)))
			e = b + -8
			*(*int32)(unsafe.Add(a, uint32(q))) = e
			r = b + -4
			C = *(*int32)(unsafe.Add(a, uint32(r)))
			*(*int32)(unsafe.Add(a, uint32(r))) = q | C&3
			s = b + 20
			*(*int32)(unsafe.Add(a, uint32(s))) = d
			*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
			t = n + 3824
			D = *(*int32)(unsafe.Add(a, uint32(t)))
			*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
			*(*int32)(unsafe.Add(a, uint32(e))) = o
			*(*int32)(unsafe.Add(a, uint32(p))) = e
			G = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b+16))) = G
			H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			*(*int64)(unsafe.Add(a, uint32(b+48))) = H
			I = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(b+40))) = I
			J = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			*(*int64)(unsafe.Add(a, uint32(b+32))) = J
			K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			*(*int64)(unsafe.Add(a, uint32(b+24))) = K
			E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			*(*int32)(unsafe.Add(a, uint32(b+56))) = E
			*(*int32)(unsafe.Add(a, uint32(s))) = d
			F = Fn1996(m, b, d)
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
			return F
		}
		return 0
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, y, 16986526)
	a = m.M
	return x
}
func Fn2129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, c, b, Q, R, h, S, T, s, t, i, n, U, d, o, V int32
	var W, X, u, v, e, Y, w, x, Z, y, aa, z, A, ab, B, C int32
	var D, ac, f, E, F, G, j, k, p, H, q, ad, ae, af, I, J int32
	var ag, r, l, K, L, N, O, ah, g int32
	_, _ = T, ab
	P = m.G0
	c = P - 16
	m.G0 = c
	b = Fn2167(m, l0, 20277904)
	a = m.M
	if b != 0 {
		goto j
	}
	g = 0
b:
	m.G0 = c + 16
	return g
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&32 != 0 {
		goto k
	}
	h = 0
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	T = Fn4103(m, S, 16782876, h)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		g = h
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		g = h
		goto b
	}
	Fn2144(m, b)
	a = m.M
	g = h
	goto b
k:
	i = 20276912
	n = c + 12
	U = m.G0
	d = U - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if o == 20193232 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if V&536870912 != 0 {
		goto c
	}
	W = Fn2627(m, o, 20193232)
	a = m.M
	if W != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
f:
	m.G0 = d + 16
	if p != 0 {
		goto a
	}
	H = 20198636
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if ad&32 != 0 {
		goto l
	}
	if q == 20193232 {
		goto m
	}
	ae = Fn2627(m, q, 20193232)
	a = m.M
	if ae == 0 {
		goto n
	}
m:
	af = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, af, 16792923)
	a = m.M
	r = -1
g:
	if r != -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = ah
	goto b
c:
	X = *(*int32)(unsafe.Add(a, _consts[46]))
	if X != 20225472 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, _consts[47]))
	if u != -1 {
		D = u
		goto i
	}
o:
	v = Fn2165(m, i)
	a = m.M
	if v != -1 {
		D = v
		goto i
	}
	e = Fn4125(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	if Y == w {
		goto p
	}
	Fn4105(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
	goto f
i:
	ac = Fn1781(m, b, i, D, d+12)
	a = m.M
	if ac != -3 {
		goto q
	}
	j = 0
	k = -1
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	p = k
	goto f
p:
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if x != 20193232 {
		goto r
	}
	z = 17036955
	A = w
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ab = Fn4103(m, A, z, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
r:
	Z = Fn2627(m, x, 20193232)
	a = m.M
	if Z != 0 {
		goto t
	}
	y = 17036996
u:
	aa = *(*int32)(unsafe.Add(a, _consts[21]))
	z = y
	A = aa
	goto s
t:
	y = 17036955
	goto u
q:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		E = 0
		j = E
		k = E
		goto e
	}
	F = 1
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		j = f
		k = F
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	j = f
	k = F
	goto e
l:
	I = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = I + 1
v:
	J = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < J {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = J + 1
w:
	ag = Fn1792(m, b, i, H)
	a = m.M
	r = ag
	goto g
n:
	Fn4147(m, 16960634, 2799)
	a = m.M
	r = -1
	goto g
}
func Fn2229(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, ap, q, e, be, aq, H, r, f, ar, as, at, bf, b, h, d int32
	var I, s, J, bg, K, t, L, bh, N, u, O, bi, P, v, Q, bj int32
	var R, w, x, au, y, S, bk, av, T, U, bl, aw, V, W, bm, ax int32
	var X, Y, bn, ay, Z, aa, az, c, bo, ab, bp, i, z, aA, j, ac int32
	var aB, aC, A, ad, ae, aD, g, B, af, bq, aE, br, bs, bt, aF, aG int32
	var bu, aH, bv, bw, aI, bx, aJ, by, aK, aL, aM, aN, bz, aO, bA, bB int32
	var k, ag, aP, aQ, aR, aS, aT, l, ah, ai, bC, bD, bE, aU, bF, bG int32
	var aV, bH, aj, C, aW, bI, aX, bJ, aY, bK, bL, ak, bM, n, aZ, bN int32
	var bO, al, bP, a0, am, a1, bQ, a2, bR, a3, bS, bT, a4, bU, o, an int32
	var a5, a6, a7, a8, a9, D, bV, ba, bW, bb, bX, bY, bZ, E, F, bc int32
	var p, ao, bd int32
	_, _, _, _, _, _ = be, bg, bh, bi, bj, bM
	G = l0 + 4
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if ap == 0 {
		ao = 1
		goto i
	}
	q = ap
l:
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	be = base.B2i32(e == q)
	if e == q {
		goto m
	}
	aq = e
n:
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	if e == q {
		goto o
	}
	if e != 0 {
		q = e
		goto l
	}
o:
	if e == 0 {
		ao = 1
		goto i
	}
	H = l0 + 4
	r = 1
	f = e
p:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	as = (f + -1) & -4194304
	at = as + int32(uint32(f-as)>>15)*60
	bf = *(*int32)(unsafe.Add(a, uint32(at+128)))
	b = at - bf
	h = b + 124
	d = 0
	I = b + 164
q:
	s = *(*int32)(unsafe.Add(a, uint32(I)))
	J = s & 3
	if J != 1 {
		goto r
	}
	bg = Fn12314(m)
	a = m.M
	K = b + 164
s:
	t = *(*int32)(unsafe.Add(a, uint32(K)))
	L = t & 3
	if L != 1 {
		goto t
	}
	bh = Fn12314(m)
	a = m.M
	N = b + 164
u:
	u = *(*int32)(unsafe.Add(a, uint32(N)))
	O = u & 3
	if O != 1 {
		goto v
	}
	bi = Fn12314(m)
	a = m.M
	P = b + 164
w:
	v = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = v & 3
	if Q != 1 {
		goto x
	}
	bj = Fn12314(m)
	a = m.M
	R = b + 164
y:
	w = *(*int32)(unsafe.Add(a, uint32(R)))
	x = w & 3
	au = 1
	y = base.B2i32(x != au)
	if x == au {
		c = y
		goto a
	}
	if d == x {
		c = y
		goto a
	}
	if d|base.B2i32(x != 3) == 0 {
		c = y
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	bk = base.B2i32(S == w)
	if S == w {
		goto z
	}
	av = S
A:
	*(*int32)(unsafe.Add(a, uint32(R))) = av
	if bk == 0 {
		goto y
	}
	c = y
a:
	if c == 0 {
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+164)))
	if uint32(bo) < 4 {
		goto b
	}
	ab = b + 164
	bp = *(*int32)(unsafe.Add(a, uint32(ab)))
	i = bp
C:
	z = *(*int32)(unsafe.Add(a, uint32(ab)))
	if z == i {
		goto D
	}
	aA = z
E:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA
	if z != i {
		i = z
		goto C
	}
	j = i & -4
	if j == 0 {
		goto b
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b+134))))
	aB = 1
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if aC != 0 {
		goto F
	}
	g = aB
	B = j
d:
	if uint32(g) <= uint32(ac) {
		goto G
	}
	Fn2215(m, 21, 17058476, 0)
	a = m.M
b:
	aF = *(*int32)(unsafe.Add(a, uint32(b+144)))
	if aF == 0 {
		goto j
	}
	aG = b + 140
	bu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bu == 0 {
		goto H
	}
j:
	aI = b + 144
	bx = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	*(*int32)(unsafe.Add(a, uint32(aI))) = f
	aJ = b + 148
	by = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	aK = by + -1
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(aK)
	if aK&65535 != 0 {
		goto I
	}
	aL = b + 138
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aN = aM & 253
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(aN)
	bz = *(*int32)(unsafe.Add(a, uint32(b+168)))
	if aM&1 != 0 {
		l = 74
		goto c
	}
	aO = 73
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b+132))))
	if bA&4 != 0 {
		l = aO
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+156)))
	k = bB + 3
	ag = int32(uint32(k) >> 2)
	if 19 < uint32(k) {
		goto J
	}
	aP = 1
	if 7 < uint32(k) {
		goto K
	}
	aQ = aP
L:
	l = aQ
c:
	ah = bz + l*12
	ai = ah + 712
	bC = *(*int32)(unsafe.Add(a, uint32(ah+720)))
	if 32768 < uint32(bC) {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ah+716)))
	if bD != h {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bE != h {
		goto e
	}
	aU = b + 139
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	bG = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if uint32(bG) < 4097 {
		goto M
	}
	aV = 8
N:
	bH = bF&1 | aV
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(bH)
	bd = 168
	aj = *(*int32)(unsafe.Add(a, uint32(b+bd)))
	C = base.I32_div_s(ai-aj+-712, int32(12))
	aW = aj + bd
	bI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(bI) <= uint32(C) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = C
O:
	aX = aj + 172
	bJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(C) <= uint32(bJ) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = C
f:
	p = r
g:
	if ar != 0 {
		r = p
		f = ar
		goto p
	}
	ao = p
i:
	return ao & 1
m:
	aq = 0
	goto n
B:
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	E = bZ
P:
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	F = *(*int32)(unsafe.Add(a, uint32(H)))
	if F == E {
		goto Q
	}
	bc = F
R:
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if F != E {
		E = F
		goto P
	}
	p = 0
	goto g
S:
	c = Z
	goto a
r:
	Z = 1
	if d == J {
		c = Z
		goto a
	}
	if d|base.B2i32(J != 3) == 0 {
		c = Z
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if aa == s {
		goto T
	}
	az = aa
U:
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	if aa != s {
		goto q
	}
	goto S
t:
	X = 1
	if d == L {
		c = X
		goto a
	}
	if d|base.B2i32(L != 3) == 0 {
		c = X
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	bn = base.B2i32(Y == t)
	if Y == t {
		goto V
	}
	ay = Y
W:
	*(*int32)(unsafe.Add(a, uint32(K))) = ay
	if bn == 0 {
		goto s
	}
	c = X
	goto a
v:
	V = 1
	if d == O {
		c = V
		goto a
	}
	if d|base.B2i32(O != 3) == 0 {
		c = V
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	bm = base.B2i32(W == u)
	if W == u {
		goto X
	}
	ax = W
Y:
	*(*int32)(unsafe.Add(a, uint32(N))) = ax
	if bm == 0 {
		goto u
	}
	c = V
	goto a
x:
	T = 1
	if d == Q {
		c = T
		goto a
	}
	if d|base.B2i32(Q != 3) == 0 {
		c = T
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(P)))
	bl = base.B2i32(U == v)
	if U == v {
		goto Z
	}
	aw = U
aa:
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if bl == 0 {
		goto w
	}
	c = T
	goto a
z:
	av = w&-4 | d
	goto A
Z:
	aw = v&-4 | d
	goto aa
X:
	ax = u&-4 | d
	goto Y
V:
	ay = t&-4 | d
	goto W
T:
	az = s&-4 | d
	goto U
D:
	aA = i & 3
	goto E
F:
	if ac == 0 {
		g = aB
		B = j
		goto d
	}
	A = aC
	ad = 1
ab:
	ae = ad + 1
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		g = ae
		B = A
		goto d
	}
	if uint32(ad) < uint32(ac) {
		A = aD
		ad = ae
		goto ab
	}
	g = ae
	B = A
	goto d
G:
	af = b + 148
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if !(uint32(g) <= uint32(bq)) {
		Fn2215(m, 21, 17053793, 0)
		a = m.M
		goto b
	}
	aE = b + 144
	br = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	*(*int32)(unsafe.Add(a, uint32(aE))) = j
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	bt = bs - g
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(bt)
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	aH = b + 139
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bw = bv & 254
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bw)
	goto j
I:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if bO&1 == 0 {
		p = r
		goto g
	}
	al = b + 138
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bP&1 == 0 {
		goto ac
	}
	a0 = b + 168
	am = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = am + 176
	bQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+156)))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(b+136))))
	a3 = a2 * bR
	*(*int32)(unsafe.Add(a, uint32(a1))) = bQ - a3
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bT = bS & 254
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bT)
	a4 = 73
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b+132))))
	if bU&4 != 0 {
		D = a4
		goto h
	}
	o = a2 + 3
	an = int32(uint32(o) >> 2)
	if 19 < uint32(o) {
		goto ad
	}
	a5 = 1
	if 7 < uint32(o) {
		goto ae
	}
	a6 = a5
af:
	D = a6
h:
	bV = *(*int32)(unsafe.Add(a, uint32(a0)))
	ba = bV + 176
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW + a3
	bb = b + 138
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	bY = bX | 1
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(bY)
	Fn2232(m, am+D*12+712, am+1600, h)
	a = m.M
ac:
	p = r
	goto g
J:
	if 32771 < uint32(k) {
		l = aO
		goto c
	}
	if uint32(k) < 68 {
		goto ag
	}
	aR = ag
ah:
	aS = aR + -1
	aT = base.I32_clz(aS)
	l = int32(uint32(aS)>>(uint(29-aT)%32))&3 - aT<<2 + 121
	goto c
K:
	aQ = (ag + aP) & 14
	goto L
ag:
	aR = (ag + 3) & 60
	goto ah
k:
	goto f
e:
	*(*uint8)(unsafe.Add(a, uint32(b+138))) = uint8(aN)
	aY = b + 168
	bK = *(*int32)(unsafe.Add(a, uint32(aY)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	Fn2273(m, ai, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	ak = bL + 20
	bM = Fn2274(m, h, ak)
	a = m.M
	n = (b + 123) & -4194304
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if aZ != 0 {
		goto ai
	}
	Fn2275(m, n, ak)
	a = m.M
	goto f
M:
	aV = 32
	goto N
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(n+80)))
	if aZ == bN {
		Fn2276(m, n, ak)
		a = m.M
		goto f
	}
	Fn2277(m, n, 0)
	a = m.M
	goto k
ad:
	if 32771 < uint32(o) {
		D = a4
		goto h
	}
	if uint32(o) < 68 {
		goto aj
	}
	a7 = an
ak:
	a8 = a7 + -1
	a9 = base.I32_clz(a8)
	D = int32(uint32(a8)>>(uint(29-a9)%32))&3 - a9<<2 + 121
	goto h
ae:
	a6 = (an + a5) & 14
	goto af
aj:
	a7 = (an + 3) & 60
	goto ak
Q:
	bc = f
	goto R
}
func Fn2242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, D, d, E, t, u, f, o, v, c, w, F, b, G, x, p int32
	var y, H, q, I, J, K, L, N, O, e, z, P, g int32
	var A, Q, R, h, r, S, i, j, B, T, U, s, V, k, l, C int64
	var W, X int64
	_, _, _, _, _, _ = I, J, K, L, N, O
	n = 0
	D = m.G0
	d = D - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = n
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l1))) = A
	if l0 == n {
		g = n
		goto a
	}
	if 524287 < uint32(l0) {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if E != 0 {
		goto e
	}
	t = 4096
f:
	f = t
b:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(o)
	v = -1
	if uint32(l0) < uint32(f^v) {
		goto g
	}
	c = l0
h:
	w = d + 14
	F = m.G0
	b = F - 32
	m.G0 = b
	if c != 0 {
		goto i
	}
	e = 0
c:
	m.G0 = b + 32
	if e != 0 {
		goto j
	}
	g = 0
a:
	m.G0 = d + 16
	return g
d:
	if 2097152 <= uint32(l0) {
		goto k
	}
	f = 65536
	goto b
e:
	t = 65536
	goto f
k:
	if !(8388608 <= uint32(l0)) {
		f = 262144
		goto b
	}
	if uint32(l0) < 33554432 {
		goto l
	}
	u = 4194304
m:
	f = u
	goto b
l:
	u = 1048576
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_u(z)<<48 | X<<32 | 1099511627776
	if z != 0 {
		g = e
		goto a
	}
	if l0 == 0 {
		goto n
	}
	base.MemoryFill(m, e, int32(0), l0)
n:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l1+14))) = uint8(P)
	g = e
	goto a
g:
	c = (l0 + f + v) & (o - f)
	goto h
i:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(G)
	x = 1
	p = Fn2253(m, c, c, x, c, c, d+15, w, b+28)
	a = m.M
	if p == 0 {
		goto o
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = y
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn2254(m, 17059022, b)
	a = m.M
o:
	H = 0
	Q = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, _consts[51])) = Q + 1
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q == H {
		e = q
		goto c
	}
	I = 0
	R = *(*int64)(unsafe.Add(a, _consts[52]))
	h = base.I64_extend_i32_u(c)
	r = R + h
	*(*int64)(unsafe.Add(a, _consts[52])) = r
	S = *(*int64)(unsafe.Add(a, _consts[53]))
	i = S
p:
	if r <= i {
		goto q
	}
	J = 0
	j = *(*int64)(unsafe.Add(a, _consts[53]))
	if j == i {
		goto r
	}
	B = j
s:
	*(*int64)(unsafe.Add(a, _consts[53])) = B
	if j != i {
		i = j
		goto p
	}
q:
	K = 0
	T = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, _consts[54])) = T + h
	L = 0
	U = *(*int64)(unsafe.Add(a, _consts[55]))
	s = U + h
	*(*int64)(unsafe.Add(a, _consts[55])) = s
	V = *(*int64)(unsafe.Add(a, _consts[56]))
	k = V
t:
	if s <= k {
		goto u
	}
	N = 0
	l = *(*int64)(unsafe.Add(a, _consts[56]))
	if l == k {
		goto v
	}
	C = l
w:
	*(*int64)(unsafe.Add(a, _consts[56])) = C
	if l != k {
		k = l
		goto t
	}
u:
	O = 0
	W = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, _consts[57])) = W + h
	e = q
	goto c
r:
	B = r
	goto s
v:
	C = s
	goto w
}
func Fn2286(m *base.Module, l0 int32) {
	a := m.M
	var v, w, ag, ah, x, y, l, d, z, e, A, ai, b, c, aj, ak int32
	var B, al, C, am, D, E, F, G, an, H, ao, ap, f, n, I, J int32
	var K, L, N, g, o, p, aq, ar, as, O, at, au, P, av, q, k int32
	var Q, aw, R, ax, S, ay, az, r, aA, h, T, aB, aC, i, aD, aE int32
	var U, V, W, X, aF, s, t, Y, aG, Z, aH, aa, aI, aJ, j, aK int32
	var ab, ac, ad, ae, aL, u, af int32
	_ = aA
	if l0 == 17113984 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if w == l0 {
		goto a
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[58]))
	if l0 != ah {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = w
j:
	x = v + 16
	y = x
	l = ag
k:
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if d == l0 {
		goto l
	}
	if d != 0 {
		y = d + 188
		l = d
		goto k
	}
l:
	if d != l0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+188)))
	if l == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l+188))) = z
e:
	e = (l0 + -1) & -4194304
	if e == 0 {
		goto a
	}
	A = e + int32(uint32(l0-e)>>15)*60
	ai = *(*int32)(unsafe.Add(a, uint32(A+128)))
	b = A - ai
	c = b + 124
	aj = *(*int32)(unsafe.Add(a, uint32(e+120)))
	if aj != 20203648 {
		goto n
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if ak != 0 {
		goto o
	}
	B = b + 144
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	*(*int32)(unsafe.Add(a, uint32(B))) = l0
	C = b + 148
	am = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	D = am + -1
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(D)
	if D&65535 != 0 {
		goto a
	}
	E = b + 138
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	G = F & 253
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(G)
	an = *(*int32)(unsafe.Add(a, uint32(b+168)))
	if F&1 != 0 {
		g = 74
		goto b
	}
	H = 73
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+132))))
	if ao&4 != 0 {
		g = H
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+156)))
	f = ap + 3
	n = int32(uint32(f) >> 2)
	if 19 < uint32(f) {
		goto p
	}
	I = 1
	if 7 < uint32(f) {
		goto q
	}
	J = I
r:
	g = J
b:
	o = an + g*12
	p = o + 712
	aq = *(*int32)(unsafe.Add(a, uint32(o+720)))
	if 32768 < uint32(aq) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o+716)))
	if ar != c {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if as != c {
		goto c
	}
	O = b + 139
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	au = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if uint32(au) < 4097 {
		goto s
	}
	P = 8
t:
	av = at&1 | P
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(av)
	af = 168
	q = *(*int32)(unsafe.Add(a, uint32(b+af)))
	k = base.I32_div_s(p-q+-712, int32(12))
	Q = q + af
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(aw) <= uint32(k) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = k
u:
	R = q + 172
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(k) <= uint32(ax) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = k
d:
	return
a:
	return
m:
	*(*int32)(unsafe.Add(a, uint32(x))) = z
	goto e
n:
	aJ = m.G0
	j = aJ - 16
	m.G0 = j
	aK = *(*int32)(unsafe.Add(a, uint32(b+160)))
	ab = l0 - aK
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if ac == 0 {
		goto v
	}
	ad = -1
	u = ab & int32(int64(ad<<(uint(ac)%32))^int64(ad))
g:
	Fn2222(m, c, e, l0-u, l0)
	a = m.M
	m.G0 = j + 16
	goto a
o:
	aC = m.G0
	i = aC - 16
	m.G0 = i
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if aD&2 == 0 {
		t = l0
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+160)))
	U = l0 - aE
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if V == 0 {
		goto x
	}
	W = -1
	s = U & int32(int64(W<<(uint(V)%32))^int64(W))
h:
	t = l0 - s
w:
	Y = b + 144
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = b + 148
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	aa = aH + -1
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(aa)
	if aa&65535 != 0 {
		goto y
	}
	Fn2220(m, c)
	a = m.M
i:
	m.G0 = i + 16
	return
p:
	if 32771 < uint32(f) {
		g = H
		goto b
	}
	if uint32(f) < 68 {
		goto z
	}
	K = n
A:
	L = K + -1
	N = base.I32_clz(L)
	g = int32(uint32(L)>>(uint(29-N)%32))&3 - N<<2 + 121
	goto b
q:
	J = (n + I) & 14
	goto r
z:
	K = (n + 3) & 60
	goto A
f:
	goto d
c:
	*(*uint8)(unsafe.Add(a, uint32(b+138))) = uint8(G)
	S = b + 168
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	Fn2273(m, p, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	r = az + 20
	aA = Fn2274(m, c, r)
	a = m.M
	h = (b + 123) & -4194304
	T = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if T != 0 {
		goto B
	}
	Fn2275(m, h, r)
	a = m.M
	goto d
s:
	P = 32
	goto t
B:
	aB = *(*int32)(unsafe.Add(a, uint32(h+80)))
	if T == aB {
		Fn2276(m, h, r)
		a = m.M
		goto d
	}
	Fn2277(m, h, 0)
	a = m.M
	goto f
x:
	X = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if X != 0 {
		aF = base.I32_rem_u_s(U, X)
		s = aF
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = l0
	Fn2215(m, 21, 17058397, i)
	a = m.M
	s = 0
	goto h
y:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if aI&1 == 0 {
		goto i
	}
	Fn2221(m, c)
	a = m.M
	goto i
v:
	ae = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if ae != 0 {
		aL = base.I32_rem_u_s(ab, ae)
		u = aL
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = l0
	Fn2215(m, 21, 17058397, j)
	a = m.M
	u = 0
	goto g
}
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, k, x, W, X, y, z, A, Y, d, e, B, f, C, l int32
	var D, n, E, Z, F, o, p, G, H, aa, ab, q, I, J, K, L int32
	var ac, ad, N int32
	var O, ae, r, g, s, t, P, h, Q, i, j, u, R, S, c, v int64
	var T, U, V int64
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == l0 {
		goto b
	}
	b = w
e:
	k = b + 8
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if W <= x {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1+824)))
	y = b + x<<4
	O = *(*int64)(unsafe.Add(a, uint32(y+24)))
	z = 8
	A = X + z
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	ae = *(*int64)(unsafe.Add(a, uint32(Y+z)))
	if 1 <= O-ae {
		goto g
	}
	E = 1
h:
	if E == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + F
	o = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if o&F == 0 {
		goto i
	}
	p = o + -1
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	if H != 0 {
		goto a
	}
	Fn2144(m, p)
	a = m.M
a:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != l0 {
		b = N
		goto e
	}
b:
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if l2 == 0 {
		goto c
	}
	if q != l0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	r = *(*int64)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if e == 0 {
		c = r
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if e == 1 {
		j = r
		D = 0
		goto j
	}
	f = B
	g = r
	C = 0
k:
	s = *(*int64)(unsafe.Add(a, uint32(f+64)))
	t = *(*int64)(unsafe.Add(a, uint32(f)))
	if t-g < 0 {
		goto l
	}
	P = g
m:
	if t != 0 {
		goto n
	}
	h = g
o:
	if s-h < 0 {
		goto p
	}
	Q = h
q:
	if s != 0 {
		goto r
	}
	i = h
s:
	l = C + 2
	if e&-2 != l {
		f = f + 128
		g = i
		C = l
		goto k
	}
	if e&1 == 0 {
		c = i
		goto d
	}
	j = i
	D = l
j:
	u = *(*int64)(unsafe.Add(a, uint32(B+D<<6)))
	if u-j < 0 {
		goto t
	}
	R = j
u:
	if u != 0 {
		goto v
	}
	S = j
w:
	c = S
d:
	n = d + 8
	v = *(*int64)(unsafe.Add(a, uint32(n)))
	if v-c < 0 {
		goto x
	}
	V = v
y:
	E = base.B2i32(O-V < 1)
	goto h
l:
	P = t
	goto m
n:
	h = P
	goto o
p:
	Q = s
	goto q
r:
	i = Q
	goto s
t:
	R = u
	goto u
v:
	S = R
	goto w
x:
	T = *(*int64)(unsafe.Add(a, uint32(n)))
	if T == v {
		goto z
	}
	U = T
A:
	*(*int64)(unsafe.Add(a, uint32(n))) = U
	V = c
	goto y
z:
	U = c
	goto A
i:
	aa = *(*int32)(unsafe.Add(a, _consts[59]))
	ab = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[ab].(func(*base.Module, int32, int32))(m, aa, o)
	a = m.M
	goto a
c:
	I = 4
	J = b + I
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	*(*int32)(unsafe.Add(a, uint32(q+I))) = K
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(J))) = L
	ac = *(*int32)(unsafe.Add(a, _consts[59]))
	ad = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[ad].(func(*base.Module, int32, int32))(m, ac, b)
	a = m.M
	goto a
}
func Fn2427(m *base.Module, l0 int32) {
	a := m.M
	var f, g, e, w, h, i, j, k, x, y, l, z, A, n, b, o int32
	var p, q, c, r, s, t, d, u, v, B, C int32
	f = 0
	g = -4
	e = l0 + g
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	h = w & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	l = y + 3824
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z + -1
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A & 1
	n = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if b == f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
func Fn2466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, b, f, t, h, i, u, v, w, j, x, T, y, k, l, z int32
	var A, n, o, B, C, D, p, E, U, F, q, r, V, W, G, e int32
	var X, Y, Z, aa, H, I, ab, ac, J, c, ad, K, ae, af, L, g int32
	var N, O, ag, P, s, Q, R, ah, d int32
	_, _, _ = V, Z, ag
	S = m.G0
	b = S - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20213584 {
		goto b
	}
	if f == 20214160 {
		goto b
	}
	t = 20213584
	h = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if h != 0 {
		goto i
	}
	i = f
j:
	if i != t {
		goto k
	}
	l = 1
f:
	if l != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = 20214160
	n = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if n != 0 {
		goto l
	}
	o = z
m:
	if o != A {
		goto n
	}
	r = 1
g:
	if r != 0 {
		goto b
	}
	V = 0
	W = m.G0
	G = 16
	e = W - G
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = 16960608
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 3069
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = Fn4108(m, X, Y, 16879944, e)
	a = m.M
	m.G0 = e + G
	d = -1
a:
	m.G0 = b + 16
	return d
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aa != 20225472 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if H != -1 {
		R = H
		goto h
	}
o:
	I = Fn2165(m, l1)
	a = m.M
	if I != -1 {
		R = I
		goto h
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	J = ac + 88
	c = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ab
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	if ad == K {
		goto p
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	L = af + 88
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	if g == ae {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	d = -1
	goto a
d:
	l = k
	goto f
i:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if w < 1 {
		k = v
		goto d
	}
	j = h + 16
	x = w
q:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T == t {
		goto r
	}
	y = x + -1
	if y == 0 {
		k = v
		goto d
	}
	j = j + 4
	x = y
	goto q
s:
	k = 0
	goto d
k:
	u = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if u != 0 {
		i = u
		goto j
	}
	goto s
r:
	l = 1
	goto f
e:
	r = q
	goto g
l:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if D < 1 {
		q = C
		goto e
	}
	p = n + 16
	E = D
t:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if U == A {
		goto u
	}
	F = E + -1
	if F == 0 {
		q = C
		goto e
	}
	p = p + 4
	E = F
	goto t
v:
	q = 0
	goto e
n:
	B = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if B != 0 {
		o = B
		goto m
	}
	goto v
u:
	r = 1
	goto g
h:
	ah = Fn2442(m, l0, l1, R, b+12)
	a = m.M
	d = ah
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	ag = Fn4103(m, K, 17037031, b)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		d = -1
		goto a
	}
	s = -1
	Q = P + s
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		d = s
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = s
	goto a
}
func Fn2637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, C, c, f, s, k, b, t, l, n, u, D, E, v, F, o int32
	var g, G, d, j, H, p, w, I, J, K, x, y, q, z, L, N int32
	var e, A, O, r, h, P, B int32
	_, _, _, _ = I, J, L, N
	i = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	s = Fn2635(m, l0, l1, c+12, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = k & -2
	if l3 == i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.B2i32(b == 20198636)
e:
	if b == 0 {
		r = i
		h = k
		goto b
	}
	t = 0
	if base.B2i32(l3 == t)|base.B2i32(b != 20198636) == t {
		r = i
		h = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	if s != 0 {
		goto f
	}
	l = -2147483647
g:
	if s != 0 {
		goto h
	}
	n = c + 8
i:
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(u+85))))
	if D&8 == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(u+28)))
	v = *(*int32)(unsafe.Add(a, uint32(b+E)))
	if v != 0 {
		goto k
	}
j:
	F = Fn850(m, f, b, n, l&3, 0)
	a = m.M
	A = F
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = A
	h = O
b:
	if h&1 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	B = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	m.G0 = c + 16
	return r
f:
	l = 2
	goto g
h:
	n = c + 4
	goto i
k:
	o = 0
	g = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, n, l, o)
	a = m.M
	G = m.G0
	d = G - 64
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g != 0 {
		goto m
	}
	if j == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if H != 0 {
		e = 0
		goto a
	}
n:
	p = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	if b == p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	I = Fn4108(m, f, w, 16878702, d+16)
	a = m.M
	e = p
a:
	m.G0 = d + 64
	A = e
	goto l
m:
	if j == 0 {
		e = g
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if K == 0 {
		e = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	q = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	if b == q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
	L = Fn4133(m, f, z, 16797469, d+48)
	a = m.M
	e = q
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	J = Fn4108(m, f, w, 16878656, d)
	a = m.M
	e = p
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	N = Fn4133(m, f, z, 16797426, d+32)
	a = m.M
	e = q
	goto a
}
func Fn2701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, v, h, i, j, c, k, l, n, o, p, q, r, s, t int32
	var u, e, d, b int32
	switch l2 + -2 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	t = 20199428
	u = *(*int32)(unsafe.Add(a, _consts[62]))
	if 1073741823 < u {
		b = t
		goto a
	}
	e = u
	d = t
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	b = d
a:
	return b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(v+100)))
	if h != 0 {
		goto f
	}
	i = 20199428
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	if j < 1073741824 {
		e = j
		d = i
		goto b
	}
	b = i
	goto a
d:
	if l0 == l1 {
		goto g
	}
	f = 20199428
h:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g < 1073741824 {
		e = g
		d = f
		goto b
	}
	b = f
	goto a
g:
	f = 20150616
	goto h
f:
	c = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 2)
	a = m.M
	if c == 0 {
		b = c
		goto a
	}
	if c == 20199428 {
		b = c
		goto a
	}
	k = Fn2163(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	o = 0
	if k < o {
		b = o
		goto a
	}
	if k == 0 {
		goto i
	}
	p = 20150632
	q = *(*int32)(unsafe.Add(a, _consts[63]))
	if q < 1073741824 {
		e = q
		d = p
		goto b
	}
	b = p
	goto a
i:
	r = 20150616
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	if s < 1073741824 {
		e = s
		d = r
		goto b
	}
	b = r
	goto a
}
func Fn2739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, d, v, e, o, w, x, y, z, g, f, h, A, i, B, c int32
	var p, q, j, r, C, D, E, F, G, k, l, H, n, s, t, b int32
	_, _ = z, F
	u = m.G0
	d = u - 16
	m.G0 = d
	if l3 == 0 {
		goto b
	}
	v = m.G0
	e = v - 16
	m.G0 = e
	o = 1
	if l3 == 0 {
		g = o
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if w == 0 {
		g = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16867604
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	z = Fn4103(m, y, 16806973, e)
	a = m.M
	g = x
c:
	m.G0 = e + 16
	if g != 0 {
		goto b
	}
	b = 0
a:
	m.G0 = d + 16
	return b
b:
	f = l2 & 2147483647
	if uint32(f) < 3 {
		goto e
	}
	h = 0
	A = Fn4245(m, 17039454, f, h, 2)
	a = m.M
	if A == h {
		b = h
		goto a
	}
e:
	i = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	if c == i {
		b = i
		goto a
	}
	if f != 0 {
		goto f
	}
	p = 0
	k = p
	l = p
d:
	H = Fn2738(m, c, l, k)
	a = m.M
	if !(H <= -1) {
		b = c
		goto a
	}
g:
	n = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		b = n
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		b = n
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = n
	goto a
f:
	q = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(j+4)))
	C = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if !(C < q) {
		D = *(*int32)(unsafe.Add(a, uint32(r+12)))
		*(*int32)(unsafe.Add(a, uint32(d))) = D
		E = *(*int32)(unsafe.Add(a, _consts[21]))
		F = Fn4103(m, E, 16850375, d)
		a = m.M
		goto g
	}
	if f != 2 {
		k = q
		l = j
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = G
	l = j
	goto d
}
func Fn2822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, H, r, b, s, I, k, t, J, K, L, N, f, O, h, u int32
	var v, c, d, P, Q, w, R, S, T, U, V, W, x, y, l, z int32
	var A, B, n, o, X, Y, C, D, g, i, Z, aa, ab, E, ac, ad int32
	var ae, af, ag, p, j, F, G, e int32
	q = 0
	H = m.G0
	r = 16
	b = H - r
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	s = 1
	I = m.G0
	k = I - r
	m.G0 = k
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&t != 0 {
		goto d
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, N, 16924280)
	a = m.M
	g = L
b:
	m.G0 = k + 16
	if g == 0 {
		e = q
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Z == 20196468 {
		goto e
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, ab, 16799018)
	a = m.M
	e = aa
a:
	m.G0 = b + 16
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	O = Fn4245(m, 16965448, f, s, s)
	a = m.M
	if O == 0 {
		g = 0
		goto b
	}
	h = 1
	if f < h {
		g = h
		goto b
	}
	u = f & 3
	if uint32(f) < 4 {
		z = 0
		A = b
		goto f
	}
	v = 0
	c = l1 + 28
	d = b
g:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	w = 4
	R = *(*int32)(unsafe.Add(a, uint32(d+w)))
	S = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	U = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	V = *(*int32)(unsafe.Add(a, uint32(d+12)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	x = 16
	y = d + x
	l = v + w
	if f&2147483644 != l {
		v = l
		c = c + x
		d = y
		goto g
	}
	if u == 0 {
		g = h
		goto b
	}
	z = l
	A = y
f:
	B = u
	n = z<<2 + l1 + 16
	o = A
h:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	C = 4
	D = B + -1
	if D != 0 {
		B = D
		n = n + C
		o = o + C
		goto h
	}
	g = h
	goto b
e:
	E = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if E == 0 {
		goto c
	}
	if E == l0 {
		goto i
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ad, 16799208)
	a = m.M
	e = ac
	goto a
c:
	e = 20198636
	goto a
i:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i+20))))
	if ae&1 != 0 {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, ag, 16950796)
		a = m.M
		e = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	p = 0
	j = Fn873(m, 20297796, b+12, -2147483647, p)
	a = m.M
	if j == p {
		e = p
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
	goto c
}
func Fn2827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, y, b, z, A, n, B, C, e, o, f, p, d, q, r, s int32
	var t, g, h, u, v, i, w, x, j, k, c int32
	l = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	z = Fn2158(m, l1, l2, b+8)
	a = m.M
	if l <= z {
		goto d
	}
	c = -1
a:
	m.G0 = b + 16
	return c
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == 0 {
		c = l
		goto a
	}
	n = -1
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = Fn2158(m, B, l2, b+12)
	a = m.M
	if n < C {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		c = n
		goto a
	}
	f = -1
	p = o + f
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p == 0 {
		j = e
		k = f
		goto b
	}
	c = f
	goto a
b:
	Fn2144(m, j)
	a = m.M
	c = k
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r <= 1073741823 {
		goto g
	}
	c = 1
	goto a
f:
	g = Fn2162(m, q, d, 3)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		c = g
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	if x != 0 {
		c = g
		goto a
	}
	j = i
	k = g
	goto b
g:
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	t = 1
	if s == 0 {
		j = d
		k = t
		goto b
	}
	c = t
	goto a
}
func Fn2841(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, r, b, c, s, t, u, v, w, i, x, j, y, k, g, l int32
	var z, n, A, o, B, C, D, E, F, e, f, p, q, d int32
	_, _ = w, F
	h = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	c = Fn2634(m, l0, 20277164, b+28)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == h {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	w = Fn4103(m, v, 16890550, b+16)
	a = m.M
	d = -1
a:
	m.G0 = b + 32
	return d
d:
	if c != 0 {
		goto e
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if j == i {
		k = i
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = y
f:
	if k != 0 {
		goto c
	}
	g = Fn2634(m, l0, 20279588, 0)
	a = m.M
	if g != 0 {
		goto g
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if n == l {
		o = l
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = A
h:
	if o != 0 {
		goto c
	}
	d = 1
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		d = e
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		d = e
		goto a
	}
	Fn2144(m, f)
	a = m.M
	d = e
	goto a
e:
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if C != 20150792 {
		goto i
	}
	D = Fn2163(m, c)
	a = m.M
	e = D
	f = c
	goto b
g:
	B = Fn2163(m, g)
	a = m.M
	e = B
	f = g
	goto b
c:
	d = -1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	F = Fn4103(m, E, 16975394, b)
	a = m.M
	e = -1
	f = c
	goto b
}
func Fn2876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, l, n, o, p, F, f, d, q, G, i, r, s, H, I int32
	var J, K, t, L, N, O, e, u, v, b, w, P, x, Q, y, R int32
	var z, A, B, g, j, S, C, T, D, k, U, V, W, X, Y, Z int32
	var aa, h int32
	_, _ = O, aa
	E = m.G0
	c = E - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l != 1 {
		goto i
	}
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	F = m.G0
	f = F - n
	m.G0 = f
	d = Fn507(m, o)
	a = m.M
	if d != 0 {
		goto j
	}
	b = -1
b:
	m.G0 = f + 16
	if b != -1 {
		goto k
	}
	w = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(P+88)))
	if x == w {
		y = w
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = Q
l:
	if y == 0 {
		goto d
	}
e:
	j = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(S+88)))
	if C == j {
		D = j
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = T
m:
	if D != 0 {
		h = j
		goto c
	}
	k = -1
f:
	U = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, k)
	a = m.M
	h = U
c:
	m.G0 = c + 16
	return h
i:
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if V == 20216096 {
		goto n
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, X, 16924280)
	a = m.M
	h = W
	goto c
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if z == 0 {
		g = b
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		g = b
		goto g
	}
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if B < 0 {
		goto e
	}
	g = B + b
g:
	if g != -1 {
		k = g
		goto f
	}
	goto e
k:
	if -1 < b {
		k = b
		goto f
	}
	goto d
j:
	q = Fn1656(m, d)
	a = m.M
	if q != -1 {
		e = q
		goto h
	}
	G = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if r == G {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if s == 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	J = Fn4118(m, s, I)
	a = m.M
	if J == H {
		goto a
	}
	Fn4109(m, i)
	a = m.M
	if p != 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if K&3 == 2 {
		goto p
	}
	t = 2147483647
q:
	e = t
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		b = e
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		b = e
		goto b
	}
	Fn2144(m, d)
	a = m.M
	b = e
	goto b
a:
	e = -1
	goto h
o:
	L = *(*int32)(unsafe.Add(a, uint32(o+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	O = Fn4108(m, i, p, 16871016, f)
	a = m.M
	goto a
p:
	t = -2147483648
	goto q
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17063712
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[21]))
	aa = Fn4103(m, Z, 16937850, c)
	a = m.M
	h = Y
	goto c
}
func Fn2922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, b int32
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+32)))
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
	t = Fn1904(m, l0, l1, l2)
	a = m.M
	b = t
a:
	return b
}
func Fn2995(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, o, c, g, p, q, h, r, s, b, i, t, d, j, k int32
	var e, u, v, w int32
	var f int64
	if !(-1 < l0) {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, n, 16908126)
		a = m.M
		return l
	}
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if g == o {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = q + -1
	b = g
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 127
	if l0 == i {
		goto b
	}
	t = Fn2996(m, b, l0, 127)
	a = m.M
	if -1 < t {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	if u != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64]))) = b
	return 0
c:
	h = Fn2362(m, 36)
	a = m.M
	if h != 0 {
		b = h
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn1132(m, r)
	a = m.M
	return s
b:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(w)
	return b
e:
	Fn2365(m, b)
	a = m.M
	return 0
}
func Fn3029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, h, i, d, y, b, j, k, l, c, n, o, p, q, e int32
	var r, s, f, g, t, z, u, v int32
	var A, B int64
	if 1114111 < uint32(l0) {
		h = 0
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[66]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<8|l0&127<<1)+uint32(_consts[67]))))
	h = x
b:
	i = h << 4
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[69]))))
	if y&64 == 0 {
		goto c
	}
	b = d >> 24
	if b < 1 {
		goto a
	}
	j = b & 3
	k = d & 65535 << 2
	if uint32(b) < 4 {
		r = 0
		goto d
	}
	l = 0
	c = l
	n = l
e:
	o = l1 + c
	p = k + 17144256 + c
	A = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = A
	q = 8
	B = *(*int64)(unsafe.Add(a, uint32(p+q)))
	*(*int64)(unsafe.Add(a, uint32(o+q))) = B
	e = n + 4
	if b&2147483644 != e {
		c = c + 16
		n = e
		goto e
	}
	if j == 0 {
		goto a
	}
	r = e
d:
	s = r << 2
	f = s + k + 17144256
	g = l1 + s
	t = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	u = 4
	v = t + -1
	if v != 0 {
		f = f + u
		g = g + u
		t = v
		goto f
	}
a:
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + l0
	return 1
}
func Fn3030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, h, i, d, y, b, j, k, l, c, n, o, p, q, e int32
	var r, s, f, g, t, z, u, v int32
	var A, B int64
	if 1114111 < uint32(l0) {
		h = 0
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[66]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<8|l0&127<<1)+uint32(_consts[67]))))
	h = x
b:
	i = h << 4
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[69]))))
	if y&64 == 0 {
		goto c
	}
	b = d >> 24
	if b < 1 {
		goto a
	}
	j = b & 3
	k = d & 65535 << 2
	if uint32(b) < 4 {
		r = 0
		goto d
	}
	l = 0
	c = l
	n = l
e:
	o = l1 + c
	p = k + 17144256 + c
	A = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = A
	q = 8
	B = *(*int64)(unsafe.Add(a, uint32(p+q)))
	*(*int64)(unsafe.Add(a, uint32(o+q))) = B
	e = n + 4
	if b&2147483644 != e {
		c = c + 16
		n = e
		goto e
	}
	if j == 0 {
		goto a
	}
	r = e
d:
	s = r << 2
	f = s + k + 17144256
	g = l1 + s
	t = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	u = 4
	v = t + -1
	if v != 0 {
		f = f + u
		g = g + u
		t = v
		goto f
	}
a:
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + l0
	return 1
}
func Fn3031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, h, i, d, y, b, j, k, l, c, n, o, p, q, e int32
	var r, s, f, g, t, z, u, v int32
	var A, B int64
	if 1114111 < uint32(l0) {
		h = 0
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[66]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<8|l0&127<<1)+uint32(_consts[67]))))
	h = x
b:
	i = h << 4
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[69]))))
	if y&64 == 0 {
		goto c
	}
	b = d >> 24
	if b < 1 {
		goto a
	}
	j = b & 3
	k = d & 65535 << 2
	if uint32(b) < 4 {
		r = 0
		goto d
	}
	l = 0
	c = l
	n = l
e:
	o = l1 + c
	p = k + 17144256 + c
	A = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = A
	q = 8
	B = *(*int64)(unsafe.Add(a, uint32(p+q)))
	*(*int64)(unsafe.Add(a, uint32(o+q))) = B
	e = n + 4
	if b&2147483644 != e {
		c = c + 16
		n = e
		goto e
	}
	if j == 0 {
		goto a
	}
	r = e
d:
	s = r << 2
	f = s + k + 17144256
	g = l1 + s
	t = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	u = 4
	v = t + -1
	if v != 0 {
		f = f + u
		g = g + u
		t = v
		goto f
	}
a:
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + l0
	return 1
}
func Fn3078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, aH, aI, aJ, N, d, O, P, Q, e, au, f, g, R, h, S int32
	var T, U, i, av, j, k, V, l, W, X, Y, n, aw, o, p, q int32
	var ax, ay, Z, r, aa, ab, ac, s, az, t, u, ad, v, ae, af, ag int32
	var w, aA, x, y, ah, z, ai, aj, ak, A, aB, B, C, al, D, am int32
	var an, ao, E, aC, F, G, ap, H, aq, ar, as, I, aD, J, K, aK int32
	var aL, b, aM, aN, at, aO, aE, aP, aQ, aR, c, aF, aG int32
	_ = aR
	if l0|l1 == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	aH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[72])))
	if aH == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[73])))
	if aI == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(L+3724)))
	if aJ != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d == 0 {
		f = N
		g = d
		goto c
	}
	if d != N&255 {
		f = N
		g = d
		goto c
	}
	O = l0 + 1
	P = 16999567
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if e == 0 {
		f = Q
		g = e
		goto c
	}
	au = 1
	if e == Q&255 {
		O = O + au
		P = P + au
		goto l
	}
	f = Q
	g = e
c:
	if g-f&255 == 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h == 0 {
		j = R
		k = h
		goto d
	}
	if h != R&255 {
		j = R
		k = h
		goto d
	}
	S = l0 + 1
	T = 16999447
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if i == 0 {
		j = U
		k = i
		goto d
	}
	av = 1
	if i == U&255 {
		S = S + av
		T = T + av
		goto m
	}
	j = U
	k = i
d:
	if k-j&255 == 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 0 {
		o = V
		p = l
		goto e
	}
	if l != V&255 {
		o = V
		p = l
		goto e
	}
	W = l0 + 1
	X = 16897991
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if n == 0 {
		o = Y
		p = n
		goto e
	}
	aw = 1
	if n == Y&255 {
		W = W + aw
		X = X + aw
		goto n
	}
	o = Y
	p = n
e:
	if p-o&255 == 0 {
		goto b
	}
	q = Fn3792(m, l0)
	a = m.M
	if q != 0 {
		goto o
	}
	return -1
a:
	return 0
b:
	if l1 == 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if r == 0 {
		t = Z
		u = r
		goto f
	}
	if r != Z&255 {
		t = Z
		u = r
		goto f
	}
	aa = l1 + 1
	ab = 16798101
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if s == 0 {
		t = ac
		u = s
		goto f
	}
	az = 1
	if s == ac&255 {
		aa = aa + az
		ab = ab + az
		goto p
	}
	t = ac
	u = s
f:
	if u-t&255 == 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v == 0 {
		x = ad
		y = v
		goto g
	}
	if v != ad&255 {
		x = ad
		y = v
		goto g
	}
	ae = l1 + 1
	af = 16916141
q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if w == 0 {
		x = ag
		y = w
		goto g
	}
	aA = 1
	if w == ag&255 {
		ae = ae + aA
		af = af + aA
		goto q
	}
	x = ag
	y = w
g:
	if y-x&255 == 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if z == 0 {
		B = ah
		C = z
		goto h
	}
	if z != ah&255 {
		B = ah
		C = z
		goto h
	}
	ai = l1 + 1
	aj = 16936859
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if A == 0 {
		B = ak
		C = A
		goto h
	}
	aB = 1
	if A == ak&255 {
		ai = ai + aB
		aj = aj + aB
		goto r
	}
	B = ak
	C = A
h:
	if C-B&255 == 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D == 0 {
		F = al
		G = D
		goto i
	}
	if D != al&255 {
		F = al
		G = D
		goto i
	}
	am = l1 + 1
	an = 16918739
s:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if E == 0 {
		F = ao
		G = E
		goto i
	}
	aC = 1
	if E == ao&255 {
		am = am + aC
		an = an + aC
		goto s
	}
	F = ao
	G = E
i:
	if G-F&255 == 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if H == 0 {
		J = ap
		K = H
		goto j
	}
	if H != ap&255 {
		J = ap
		K = H
		goto j
	}
	aq = l1 + 1
	ar = 16809079
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if I == 0 {
		J = as
		K = I
		goto j
	}
	aD = 1
	if I == as&255 {
		aq = aq + aD
		ar = ar + aD
		goto t
	}
	J = as
	K = I
j:
	if K-J&255 == 0 {
		goto a
	}
	aK = 0
	aL = m.G0
	b = aL - 16
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[82])))
	if l1 != 0 {
		goto u
	}
	at = 16798100
v:
	aO = Fn1869(m, aN, at, b+12)
	a = m.M
	if aO < 0 {
		c = aK
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aE != 0 {
		c = aE
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[83]))
	aR = Fn4103(m, aQ, 17043047, b)
	a = m.M
	c = aP
k:
	m.G0 = b + 16
	if c != 0 {
		goto w
	}
	return -1
o:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto b
	}
	Fn2144(m, q)
	a = m.M
	goto b
w:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
u:
	at = l1
	goto v
}
func Fn3178(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, i, r, z, b, A, B, C, d, D, E, s, F, f int32
	var j, G, H, t, I, u, k, l, n, J, K, v, L, w, o, p int32
	var q, N, O, x, P, y, e int32
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == g {
		e = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	i = int32(uint32(h)>>2) & 7
	if h&32 == 0 {
		goto d
	}
	if h&64 != 0 {
		goto e
	}
	r = 28
f:
	b = l0 + r
g:
	switch i + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	d = C
c:
	if 1114111 < uint32(d) {
		s = 0
		goto j
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[66]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<8|d&127<<1)+uint32(_consts[67]))))
	s = E
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[69]))))
	if d == 95 {
		goto k
	}
	if F&1 == 0 {
		e = g
		goto a
	}
k:
	if c < 2 {
		e = 1
		goto a
	}
	switch i + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	o = 1
	p = b + 4
n:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1114111 < uint32(q) {
		x = 0
		goto o
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>6)&67108862)+uint32(_consts[66]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<8|q&127<<1)+uint32(_consts[67]))))
	x = O
o:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[84]))))
	if int32(uint32(P)>>9)&1 == 0 {
		e = o
		goto a
	}
	y = o + 1
	if c != y {
		o = y
		p = p + 4
		goto n
	}
b:
	e = c
a:
	return e
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = z
	goto g
e:
	r = 20
	goto f
i:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	d = B
	goto c
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = A
	goto c
m:
	k = 1
	l = b + 2
p:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if 1114111 < uint32(n) {
		v = 0
		goto q
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&67108862)+uint32(_consts[66]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<8|n&127<<1)+uint32(_consts[67]))))
	v = K
q:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(v<<4)+uint32(_consts[84]))))
	if int32(uint32(L)>>9)&1 == 0 {
		e = k
		goto a
	}
	w = k + 1
	if c != w {
		k = w
		l = l + 2
		goto p
	}
	goto b
l:
	f = i
r:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	if 1114111 < uint32(j) {
		t = 0
		goto s
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&67108862)+uint32(_consts[66]))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<8|j&127<<1)+uint32(_consts[67]))))
	t = H
s:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(t<<4)+uint32(_consts[84]))))
	if int32(uint32(I)>>9)&1 == 0 {
		return f
	}
	u = f + 1
	if c != u {
		f = u
		goto r
	}
	goto b
	goto b
}
func Fn3292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, l, D, b, n, f, o, g, p, E, F, q, r, h, s int32
	var i, t, G, H, u, v, I, J, K, d, w, L, N, x, y, j int32
	var z, k, A, O, P, B, C int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e&32 == 0 {
		goto c
	}
	if e&64 != 0 {
		goto d
	}
	l = 28
e:
	b = l0 + l
f:
	n = int32(uint32(e)>>2) & 7
	switch c {
	case 0:
		goto a
	case 1:
		goto g
	default:
	}
	if 1 <= c {
		goto h
	}
	return 20150616
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = D
	goto f
d:
	l = 20
	goto e
a:
	return 20150632
i:
	j = b
	z = c
j:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1114111 < uint32(k) {
		goto k
	}
	A = 1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&67108862)+uint32(_consts[66]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<8|k&127<<(uint(A)%32))+uint32(_consts[67]))))
	if 65525 < uint32((P+-16)&65535) {
		B = A
		goto l
	}
k:
	B = 0
l:
	if B == 0 {
		goto a
	}
	C = z + -1
	if C != 0 {
		j = j + 4
		z = C
		goto j
	}
	return 20150616
g:
	switch n + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	d = K
b:
	if 1114111 < uint32(d) {
		goto o
	}
	w = 1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[66]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<8|d&127<<(uint(w)%32))+uint32(_consts[67]))))
	if 65525 < uint32((N+-16)&65535) {
		x = w
		goto p
	}
o:
	x = 0
p:
	if x != 0 {
		goto q
	}
	y = 20150632
r:
	return y
h:
	switch n + -1 {
	case 0:
		goto s
	case 1:
	default:
		goto i
	}
	h = b
	s = c
t:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if 1114111 < uint32(i) {
		goto u
	}
	t = 1
	G = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[66]))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<8|i&127<<(uint(t)%32))+uint32(_consts[67]))))
	if 65525 < uint32((H+-16)&65535) {
		u = t
		goto v
	}
u:
	u = 0
v:
	if u == 0 {
		goto a
	}
	v = s + -1
	if v != 0 {
		h = h + 2
		s = v
		goto t
	}
	return 20150616
s:
	f = b
	o = c
w:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 1114111 < uint32(g) {
		goto x
	}
	p = 1
	E = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&67108862)+uint32(_consts[66]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<8|g&127<<(uint(p)%32))+uint32(_consts[67]))))
	if 65525 < uint32((F+-16)&65535) {
		q = p
		goto y
	}
x:
	q = 0
y:
	if q == 0 {
		goto a
	}
	r = o + -1
	if r != 0 {
		f = f + 1
		o = r
		goto w
	}
	return 20150616
n:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	d = J
	goto b
m:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = I
	goto b
q:
	y = 20150616
	goto r
}
func Fn3293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, l, z, b, n, f, o, g, A, B, p, C, q, h, r int32
	var i, D, E, s, F, t, G, H, I, d, J, K, u, L, v, j int32
	var w, k, N, O, x, P, y int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e&32 == 0 {
		goto c
	}
	if e&64 != 0 {
		goto d
	}
	l = 28
e:
	b = l0 + l
f:
	n = int32(uint32(e)>>2) & 7
	switch c {
	case 0:
		goto a
	case 1:
		goto g
	default:
	}
	if 1 <= c {
		goto h
	}
	return 20150616
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = z
	goto f
d:
	l = 20
	goto e
a:
	return 20150632
i:
	j = b
	w = c
j:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1114111 < uint32(k) {
		x = 0
		goto k
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&67108862)+uint32(_consts[66]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<8|k&127<<1)+uint32(_consts[67]))))
	x = O
k:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[84]))))
	if int32(uint32(P)>>2)&1 == 0 {
		goto a
	}
	y = w + -1
	if y != 0 {
		j = j + 4
		w = y
		goto j
	}
	return 20150616
g:
	switch n + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	d = I
b:
	if 1114111 < uint32(d) {
		u = 0
		goto n
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[66]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<8|d&127<<1)+uint32(_consts[67]))))
	u = K
n:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[84]))))
	if int32(uint32(L)>>2)&1 != 0 {
		goto o
	}
	v = 20150632
p:
	return v
h:
	switch n + -1 {
	case 0:
		goto q
	case 1:
	default:
		goto i
	}
	h = b
	r = c
r:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if 1114111 < uint32(i) {
		s = 0
		goto s
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[66]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<8|i&127<<1)+uint32(_consts[67]))))
	s = E
s:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[84]))))
	if int32(uint32(F)>>2)&1 == 0 {
		goto a
	}
	t = r + -1
	if t != 0 {
		h = h + 2
		r = t
		goto r
	}
	return 20150616
q:
	f = b
	o = c
t:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 1114111 < uint32(g) {
		p = 0
		goto u
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&67108862)+uint32(_consts[66]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<8|g&127<<1)+uint32(_consts[67]))))
	p = B
u:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p<<4)+uint32(_consts[84]))))
	if int32(uint32(C)>>2)&1 == 0 {
		goto a
	}
	q = o + -1
	if q != 0 {
		f = f + 1
		o = q
		goto t
	}
	return 20150616
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	d = H
	goto b
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = G
	goto b
o:
	v = 20150616
	goto p
}
func Fn3294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, l, z, b, n, f, o, g, A, B, p, C, q, h, r int32
	var i, D, E, s, F, t, G, H, I, d, J, K, u, L, v, j int32
	var w, k, N, O, x, P, y int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e&32 == 0 {
		goto c
	}
	if e&64 != 0 {
		goto d
	}
	l = 28
e:
	b = l0 + l
f:
	n = int32(uint32(e)>>2) & 7
	switch c {
	case 0:
		goto a
	case 1:
		goto g
	default:
	}
	if 1 <= c {
		goto h
	}
	return 20150616
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = z
	goto f
d:
	l = 20
	goto e
a:
	return 20150632
i:
	j = b
	w = c
j:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1114111 < uint32(k) {
		x = 0
		goto k
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&67108862)+uint32(_consts[66]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<8|k&127<<1)+uint32(_consts[67]))))
	x = O
k:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[84]))))
	if int32(uint32(P)>>11)&1 == 0 {
		goto a
	}
	y = w + -1
	if y != 0 {
		j = j + 4
		w = y
		goto j
	}
	return 20150616
g:
	switch n + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	d = I
b:
	if 1114111 < uint32(d) {
		u = 0
		goto n
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[66]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<8|d&127<<1)+uint32(_consts[67]))))
	u = K
n:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[84]))))
	if int32(uint32(L)>>11)&1 != 0 {
		goto o
	}
	v = 20150632
p:
	return v
h:
	switch n + -1 {
	case 0:
		goto q
	case 1:
	default:
		goto i
	}
	h = b
	r = c
r:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if 1114111 < uint32(i) {
		s = 0
		goto s
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[66]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<8|i&127<<1)+uint32(_consts[67]))))
	s = E
s:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[84]))))
	if int32(uint32(F)>>11)&1 == 0 {
		goto a
	}
	t = r + -1
	if t != 0 {
		h = h + 2
		r = t
		goto r
	}
	return 20150616
q:
	f = b
	o = c
t:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 1114111 < uint32(g) {
		p = 0
		goto u
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&67108862)+uint32(_consts[66]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<8|g&127<<1)+uint32(_consts[67]))))
	p = B
u:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p<<4)+uint32(_consts[84]))))
	if int32(uint32(C)>>11)&1 == 0 {
		goto a
	}
	q = o + -1
	if q != 0 {
		f = f + 1
		o = q
		goto t
	}
	return 20150616
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	d = H
	goto b
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = G
	goto b
o:
	v = 20150616
	goto p
}
func Fn3295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, l, z, b, n, f, o, g, A, B, p, C, q, h, r int32
	var i, D, E, s, F, t, G, H, I, d, J, K, u, L, v, j int32
	var w, k, N, O, x, P, y int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e&32 == 0 {
		goto c
	}
	if e&64 != 0 {
		goto d
	}
	l = 28
e:
	b = l0 + l
f:
	n = int32(uint32(e)>>2) & 7
	switch c {
	case 0:
		goto a
	case 1:
		goto g
	default:
	}
	if 1 <= c {
		goto h
	}
	return 20150616
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = z
	goto f
d:
	l = 20
	goto e
a:
	return 20150632
i:
	j = b
	w = c
j:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1114111 < uint32(k) {
		x = 0
		goto k
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&67108862)+uint32(_consts[66]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<8|k&127<<1)+uint32(_consts[67]))))
	x = O
k:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[84]))))
	if P&1 == 0 {
		goto a
	}
	y = w + -1
	if y != 0 {
		j = j + 4
		w = y
		goto j
	}
	return 20150616
g:
	switch n + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	d = I
b:
	if 1114111 < uint32(d) {
		u = 0
		goto n
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[66]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<8|d&127<<1)+uint32(_consts[67]))))
	u = K
n:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[84]))))
	if L&1 != 0 {
		goto o
	}
	v = 20150632
p:
	return v
h:
	switch n + -1 {
	case 0:
		goto q
	case 1:
	default:
		goto i
	}
	h = b
	r = c
r:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if 1114111 < uint32(i) {
		s = 0
		goto s
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[66]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<8|i&127<<1)+uint32(_consts[67]))))
	s = E
s:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[84]))))
	if F&1 == 0 {
		goto a
	}
	t = r + -1
	if t != 0 {
		h = h + 2
		r = t
		goto r
	}
	return 20150616
q:
	f = b
	o = c
t:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 1114111 < uint32(g) {
		p = 0
		goto u
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&67108862)+uint32(_consts[66]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<8|g&127<<1)+uint32(_consts[67]))))
	p = B
u:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p<<4)+uint32(_consts[84]))))
	if C&1 == 0 {
		goto a
	}
	q = o + -1
	if q != 0 {
		f = f + 1
		o = q
		goto t
	}
	return 20150616
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	d = H
	goto b
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = G
	goto b
o:
	v = 20150616
	goto p
}
func Fn3306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, w, h, S, T, U, V, x, i, W, X, Y, e, y, z, A int32
	var B, C, f, D, q, E, F, G, r, j, k, l, n, g, Z, aa int32
	var ab, b, ac, H, I, ad, ae, s, af, ag, ah, ai, c, J, K, aj int32
	var L, t, N, ak, O, P, Q, u, al, d, o, am, an, ao, p, v int32
	_, _ = U, Y
	R = m.G0
	w = 16
	h = R - w
	m.G0 = h
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&w != 0 {
		goto e
	}
	U = 0
	V = m.G0
	x = 16
	i = V - x
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i))) = 16960939
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 2441
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = Fn4108(m, W, X, 16879944, i)
	a = m.M
	m.G0 = i + x
	v = 0
d:
	m.G0 = h + 16
	return v
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if y&64 != 0 {
		f = 127
		goto f
	}
	z = 2
	A = int32(uint32(y)>>(uint(z)%32)) & 7
	if A == z {
		goto g
	}
	B = 1114111
h:
	if A == 1 {
		goto i
	}
	C = B
j:
	f = C
f:
	if e != 0 {
		goto k
	}
	c = 20275416
a:
	if c != 0 {
		goto l
	}
	v = 0
	goto d
g:
	B = 65535
	goto h
i:
	C = 255
	goto j
l:
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if J&32 == 0 {
		goto m
	}
	if J&64 != 0 {
		goto n
	}
	K = 28
o:
	L = c + K
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if t&32 == 0 {
		goto q
	}
	if t&64 != 0 {
		goto r
	}
	N = 28
s:
	O = l0 + N
t:
	P = int32(uint32(t)>>2) & 7 * e
	if P == 0 {
		goto u
	}
	base.MemoryCopy(m, L, O, P)
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	Q = 17037769
	u = 0
	al = m.G0
	d = al - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	o = Fn4648(m, Q, u)
	a = m.M
	if o < u {
		p = u
		goto b
	}
	if o != 0 {
		goto v
	}
	p = 20198636
b:
	m.G0 = d + 16
	v = p
	goto d
k:
	if 128 <= uint32(f) {
		goto w
	}
	D = 1
	j = 20
	k = D
	l = 0
	n = 64
	g = D
c:
	if -1 < e {
		goto x
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, aa, 16786371)
	a = m.M
	c = Z
	goto a
y:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, ai, 16786321)
	a = m.M
	c = ah
	goto a
w:
	q = 28
	if !(256 <= uint32(f)) {
		E = 1
		F = 0
		j = q
		k = E
		l = F
		n = F
		g = E
		goto c
	}
	if !(65536 <= uint32(f)) {
		G = 0
		j = q
		k = G
		l = 1
		n = G
		g = 2
		goto c
	}
	if 1114112 <= uint32(f) {
		goto y
	}
	r = 0
	j = q
	k = r
	l = r
	n = r
	g = 4
	goto c
x:
	if !(uint32(e) < uint32(int32(uint32(j^2147483647)>>(uint(base.I32_ctz(g))%32)))) {
		ab = Fn4137(m)
		a = m.M
		c = ab
		goto a
	}
	b = Fn2372(m, j+g*(e+1))
	a = m.M
	if b == 0 {
		ac = Fn4137(m)
		a = m.M
		c = ac
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20225472
	H = *(*int32)(unsafe.Add(a, _consts[85]))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = H + 1
z:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	I = b + 16
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ad&-256 | g<<2 | n | 32
	if !(127 < uint32(f)) {
		ae = 0
		*(*uint8)(unsafe.Add(a, uint32(b+20+e))) = uint8(ae)
		c = b
		goto a
	}
	s = b + 28
	if k != 0 {
		af = 0
		*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(af)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if l != 0 {
		ag = 0
		*(*uint16)(unsafe.Add(a, uint32(s+e<<1))) = uint16(ag)
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s+e<<2))) = 0
	c = b
	goto a
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c+28)))
	L = aj
	goto p
n:
	K = 20
	goto o
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	O = ak
	goto t
r:
	N = 20
	goto s
v:
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	if o == 1 {
		an = Fn4649(m, d+8, d+4)
		a = m.M
		p = an
		goto b
	}
	ao = Fn4650(m, d+8, d+4, 0, o)
	a = m.M
	p = ao
	goto b
}
func Fn3627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var Y, b, s, Z, t, c, u, aa, f, g, v, w, x, y, z, A int32
	var B, C, D, i, E, F, G, j, H, I, J, ab, ac, k, K, l int32
	var L, ad, e, n, o, N, ae, af, ag, ah, ai, O, d, P, h, Q int32
	var p, R, S, T, aj, ak, q, U, V, al, am, W, X int32
	var r int64
	Y = m.G0
	b = Y - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	s = b + 28
	*(*int64)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 20
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 3
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch Z + -1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
b:
	W = 1
j:
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if X == 0 {
		goto k
	}
	Fn2365(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
k:
	m.G0 = b + 48
	return W
c:
	W = 0
	goto j
i:
	V = 4
	al = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	am = Fn3630(m, al, l1, b+V)
	a = m.M
	if am != 0 {
		goto b
	}
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q < 1 {
		goto b
	}
	p = h + 8
	R = Q
	S = 0
l:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if T == 0 {
		q = R
		goto m
	}
	aj = Fn3629(m, T, l1, b+4)
	a = m.M
	if aj == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	q = ak
m:
	U = S + 1
	if U < q {
		p = p + 4
		R = q
		S = U
		goto l
	}
	goto b
g:
	t = 4
	c = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	u = Fn3622(m, c)
	a = m.M
	if u == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aa < 2 {
		goto e
	}
	f = 0
	if c == f {
		d = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 1 {
		goto n
	}
	v = c + 8
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w+32)))
	y = *(*int32)(unsafe.Add(a, uint32(w+36)))
	z = Fn3482(m, x, y, x, y+4, l1)
	a = m.M
	if z == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z
	i = 0
o:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E < 1 {
		l = i
		goto d
	}
	F = E
	G = i
p:
	j = c + 8
	H = 0
	I = F
q:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == 0 {
		k = I
		goto f
	}
	ab = Fn3629(m, J, l1, b+t)
	a = m.M
	if ab != 0 {
		goto r
	}
	P = 0
s:
	if P != 0 {
		goto b
	}
	goto c
a:
	P = d
	goto s
d:
	L = 1
	if l != 0 {
		d = L
		goto a
	}
	ad = Fn3622(m, c)
	a = m.M
	if ad == 0 {
		d = L
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = 0
	o = Fn3442(m, 1, l1)
	a = m.M
	if o == n {
		d = n
		goto a
	}
	N = e + 4
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e+32)))
	ag = *(*int32)(unsafe.Add(a, uint32(e+36)))
	ah = *(*int32)(unsafe.Add(a, uint32(e+40)))
	ai = *(*int32)(unsafe.Add(a, uint32(e+44)))
	O = Fn3504(m, o, af, ag, ah, ai, l1)
	a = m.M
	if O == 0 {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	d = 1
	goto a
e:
	C = 0
	D = base.B2i32(u != C)
	if c == C {
		l = D
		goto d
	}
	i = D
	goto o
n:
	if g < 1 {
		d = f
		goto a
	}
	A = g<<2 + -4
	if A == 0 {
		goto t
	}
	base.MemoryCopy(m, c+8, c+12, A)
t:
	B = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	F = B
	G = 0
	goto p
u:
	l = G
	goto d
f:
	K = H + 1
	if K < k {
		j = j + 4
		H = K
		I = k
		goto q
	}
	goto u
r:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	k = ac
	goto f
}
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, b, K, L, N, O, i, s, P, Q, R, S, T, j, t, u int32
	var U, n, v, V, W, X, Y, f, Z, k, w, x, d, e, aa, ab int32
	var y, ac, ad, ae, af, ag, ah, z, A, o, B, C, D, p, q, ai int32
	var aj, E, F, g, ak, h, al, l, G, H, r, I, c int32
	_ = T
	J = m.G0
	b = J - 16
	m.G0 = b
	if l0 == 20230320 {
		goto f
	}
	if l2 == 0 {
		goto c
	}
	K = 148
	L = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	N = *(*int32)(unsafe.Add(a, _consts[86]))
	if L == N {
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	t = 0
	u = 2
	U = m.G0
	n = U - 16
	m.G0 = n
	v = 4
	V = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&v != 0 {
		goto g
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, Y, 16924280)
	a = m.M
	g = X
b:
	m.G0 = n + 16
	if g == 0 {
		c = t
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = Fn571(m, ak)
	a = m.M
	if h == 0 {
		c = t
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	l = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if l != 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G <= 1073741823 {
		goto i
	}
	c = 0
a:
	m.G0 = b + 16
	return c
e:
	O = m.G0
	i = O - 16
	m.G0 = i
	s = 1
	if l2 == 0 {
		j = s
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if P == 20190240 {
		goto j
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	j = 0
d:
	m.G0 = i + 16
	if j != 0 {
		goto c
	}
	c = 0
	goto a
f:
	if l2 == 0 {
		goto c
	}
	goto e
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if Q == 0 {
		j = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 16865429
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	T = Fn4103(m, S, 16806929, i)
	a = m.M
	j = R
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Z = Fn4245(m, 16865429, f, u, u)
	a = m.M
	if Z == 0 {
		g = 0
		goto b
	}
	k = 1
	if f < k {
		g = k
		goto b
	}
	w = f & 3
	if uint32(f) < 4 {
		B = 0
		C = b
		goto k
	}
	x = 0
	d = l1 + 28
	e = b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	y = 4
	ac = *(*int32)(unsafe.Add(a, uint32(e+y)))
	ad = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e+8)))
	af = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	z = 16
	A = e + z
	o = x + y
	if f&2147483644 != o {
		x = o
		d = d + z
		e = A
		goto l
	}
	if w == 0 {
		g = k
		goto b
	}
	B = o
	C = A
k:
	D = w
	p = B<<2 + l1 + 16
	q = C
m:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	E = 4
	F = D + -1
	if F != 0 {
		D = F
		p = p + E
		q = q + E
		goto m
	}
	g = k
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = h
	*(*int32)(unsafe.Add(a, uint32(l+8))) = r
	c = l
	goto a
i:
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		c = 0
		goto a
	}
	Fn2144(m, h)
	a = m.M
	c = 0
	goto a
}
func Fn3677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, B, C, d, h, i, j, k, l, n, o, p, q, r, s int32
	var D, t, E, u, g, F, G, v, H, w, I, x, J, y, f, z int32
	var A, c int32
	e = 0
	b = Fn571(m, l1)
	a = m.M
	if b == e {
		c = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+112)))
f:
	d = m.T0[C].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == 0 {
		goto g
	}
	h = Fn2163(m, d)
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
	Fn2144(m, d)
	a = m.M
c:
	if -1 < h {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		c = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return c
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	s = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if t == s {
		u = s
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = E
i:
	if u == 0 {
		c = 20150616
		goto a
	}
	g = 0
	F = *(*int32)(unsafe.Add(a, _consts[87]))
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if v == g {
		w = g
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = H
j:
	I = Fn4118(m, w, F)
	a = m.M
	if I == 0 {
		c = g
		goto a
	}
	x = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	y = J + 88
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if f == x {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	c = 20150616
	goto a
e:
	n = 20150632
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
	Fn2144(m, b)
	a = m.M
	return 20150632
h:
	if h != 0 {
		goto f
	}
	goto e
	goto e
}
func Fn3678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, B, C, d, h, i, j, k, l, n, o, p, q, r, s int32
	var D, t, E, u, g, F, G, v, H, w, I, x, J, y, f, z int32
	var A, c int32
	e = 0
	b = Fn571(m, l1)
	a = m.M
	if b == e {
		c = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+112)))
f:
	d = m.T0[C].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == 0 {
		goto g
	}
	h = Fn2163(m, d)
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
	Fn2144(m, d)
	a = m.M
c:
	if -1 < h {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		c = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return c
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	s = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if t == s {
		u = s
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = E
i:
	if u == 0 {
		c = 20150632
		goto a
	}
	g = 0
	F = *(*int32)(unsafe.Add(a, _consts[87]))
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if v == g {
		w = g
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = H
j:
	I = Fn4118(m, w, F)
	a = m.M
	if I == 0 {
		c = g
		goto a
	}
	x = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	y = J + 88
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if f == x {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	c = 20150632
	goto a
e:
	n = 20150616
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
	Fn2144(m, b)
	a = m.M
	return 20150616
h:
	if h == 0 {
		goto f
	}
	goto e
	goto e
}
func Fn3716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, ad, z, d, A, ae, q, af, l, B, e, C, f, ag, ah, r int32
	var ai, aj, D, ak, al, E, am, an, F, G, s, H, I, t, J, u int32
	var ao, ap, K, L, n, N, O, P, Q, aq, ar, as, h, g, o, R int32
	var S, T, U, i, b, j, V, W, v, p, X, Y, Z, aa, w, ab int32
	var ac, x, y, c int32
	k = 0
	ad = m.G0
	z = 16
	d = ad - z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	A = 1
	ae = m.G0
	q = ae - z
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	af = Fn4245(m, 16947945, l2, A, A)
	a = m.M
	if af != 0 {
		goto h
	}
	n = 0
c:
	m.G0 = q + 16
	if n == 0 {
		c = k
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N != 0 {
		goto i
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+88)))
	if Q == O {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if aq != 0 {
		i = O
		goto b
	}
j:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, P, as, 16920368)
	a = m.M
	b = ar
e:
	if b == 0 {
		c = k
		goto a
	}
	j = Fn2167(m, b, 20299396)
	a = m.M
	if j != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		c = k
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	v = 0
	if W == v {
		x = b
		y = v
		goto d
	}
	c = v
a:
	m.G0 = d + 16
	return c
h:
	l = 1
	if l2 < l {
		n = l
		goto c
	}
	B = l2 & 3
	if uint32(l2) < 4 {
		H = 0
		I = d
		goto l
	}
	e = l1
	C = 0
	f = d
m:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	r = 4
	ai = *(*int32)(unsafe.Add(a, uint32(f+r)))
	aj = *(*int32)(unsafe.Add(a, uint32(e+r)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	D = 8
	ak = *(*int32)(unsafe.Add(a, uint32(f+D)))
	al = *(*int32)(unsafe.Add(a, uint32(e+D)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	E = 12
	am = *(*int32)(unsafe.Add(a, uint32(f+E)))
	an = *(*int32)(unsafe.Add(a, uint32(e+E)))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	F = 16
	G = f + F
	s = C + r
	if l2&2147483644 != s {
		e = e + F
		C = s
		f = G
		goto m
	}
	if B == 0 {
		n = l
		goto c
	}
	H = s
	I = G
l:
	t = l1 + H<<2
	J = B
	u = I
n:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	K = 4
	L = J + -1
	if L != 0 {
		t = t + K
		J = L
		u = u + K
		goto n
	}
	n = l
	goto c
b:
	b = i
	goto e
i:
	h = 0
	g = Fn1558(m, h)
	a = m.M
	if g == h {
		i = h
		goto b
	}
	o = Fn1575(m, g, N)
	a = m.M
	if o != 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		i = h
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		i = h
		goto b
	}
	Fn2144(m, g)
	a = m.M
	b = 0
	goto e
o:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto f
	}
	Fn2144(m, o)
	a = m.M
f:
	i = g
	goto b
d:
	Fn2144(m, x)
	a = m.M
	c = y
	goto a
k:
	p = Fn859(m, j, l1+4, l2+-1, l3)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto g
	}
	Fn2144(m, j)
	a = m.M
g:
	if p != 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		c = k
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	w = 0
	if aa == w {
		x = b
		y = w
		goto d
	}
	c = w
	goto a
p:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ab <= 1073741823) {
		c = b
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		c = b
		goto a
	}
	x = p
	y = b
	goto d
}
func Fn3743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, g, h, i, d, j, k, l, y, z, A, n, o, B, C, D int32
	var E, p, q, e, r, F, G, H, I, s, t, u, b, J, K, c int32
	var v, w, f int32
	_ = G
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if g&67108864 == 0 {
		goto g
	}
	h = l1 + 8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i < 1 {
		goto e
	}
	d = l1 + 16
	j = i
h:
	k = 16947434
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(l+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if -1 < z {
		b = k
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if A&64 == 0 {
		b = k
		goto a
	}
	n = j + -1
	if n == 0 {
		goto e
	}
	d = d + 4
	j = n
	goto h
b:
	return f
f:
	f = -1
	goto b
a:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	c = Fn3052(m, b)
	a = m.M
	if c == J {
		goto c
	}
	Fn4107(m, l0, K, c)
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
	Fn2144(m, c)
	a = m.M
c:
	goto f
d:
	b = 17018097
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1 <= q {
		goto i
	}
	return 0
g:
	o = 16947434
	if -1 < g {
		b = o
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+87))))
	if B&64 == 0 {
		b = o
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[88]))
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn589(m, E, l1, D)
	a = m.M
	if p < 0 {
		goto f
	}
	if p != 0 {
		goto d
	}
	f = C
	goto b
i:
	e = l1 + 16
	r = q
j:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[88]))
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn589(m, I, F, H)
	a = m.M
	if s != 0 {
		goto k
	}
	t = r + -1
	if t != 0 {
		e = e + 4
		r = t
		goto j
	}
	return 0
k:
	u = -1
	if s <= u {
		f = u
		goto b
	}
	goto d
	goto d
}
func Fn3856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, z, b, ac, ad, ae, af, k, g, A, B, ag, C, d, D, l int32
	var ah, ai, E, aj, F, G, h, n, ak, o, H, al, e, I, am, J int32
	var K, p, L, an, q, N, r, O, ao, i, s, P, Q, R, S, c int32
	var ap, t, u, T, aq, f, U, v, w, ar, as, V, at, W, X, j int32
	var x, Y, Z, aa, au, y int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	ab = m.G0
	z = 48
	b = ab - z
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+61))))
	if ae&4 == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	k = *(*int32)(unsafe.Add(a, uint32(af+28)))
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	g = -1
	A = 0
	B = b + 32
	ag = m.G0
	C = 16
	d = ag - C
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	D = k + 8
	ax = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	l = k + C
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = Fn3828(m, d, ah+1)
	a = m.M
	if ai == g {
		n = g
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aj
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	G = F + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	if G == 0 {
		n = g
		goto b
	}
	h = E + F*44
	*(*int32)(unsafe.Add(a, uint32(h))) = 46
	*(*int32)(unsafe.Add(a, uint32(h+4))) = A
	ay = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(h+8))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = az
	n = 0
b:
	m.G0 = d + 16
	if n == -1 {
		y = g
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	o = *(*int32)(unsafe.Add(a, uint32(ak+732)))
	H = 20277648
	al = m.G0
	e = al - 16
	m.G0 = e
	I = -1
	am = Fn1799(m, o, H, e+12)
	a = m.M
	if am < 0 {
		c = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(o+8)))
	p = Fn1670(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	if p == 0 {
		c = I
		goto a
	}
	L = -1
	an = Fn1807(m, o, H, p)
	a = m.M
	if L < an {
		i = K
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		c = L
		goto a
	}
	r = -1
	O = N + r
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	if O == 0 {
		R = q
		S = r
		goto e
	}
	c = r
a:
	m.G0 = e + 16
	if c == -1 {
		Y = A
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	t = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	u = 16
	T = b + u
	aq = m.G0
	f = aq - u
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	U = t + 8
	aC = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aC
	v = -1
	w = t + u
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	as = Fn3828(m, f, ar+1)
	a = m.M
	if as == v {
		x = v
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = at
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	if X == 0 {
		x = v
		goto f
	}
	j = V + W*44
	*(*int32)(unsafe.Add(a, uint32(j))) = 115
	*(*int32)(unsafe.Add(a, uint32(j+4))) = c
	aD = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(j+8))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(j+16))) = aE
	x = 0
f:
	m.G0 = f + 16
	Y = base.B2i32(x != -1)
j:
	Z = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, _consts[89])) = aa
	if aa != 0 {
		goto g
	}
	Fn2144(m, 20277648)
	a = m.M
g:
	if Y == 0 {
		y = -1
		goto c
	}
h:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	au = Fn3857(m, l0, b, l2, l3)
	a = m.M
	y = au
c:
	m.G0 = b + 48
	return y
e:
	Fn2144(m, R)
	a = m.M
	c = S
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P <= 1073741823 {
		goto k
	}
	c = i
	goto a
i:
	ao = Fn1654(m, J)
	a = m.M
	i = ao
	goto d
k:
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	if Q != 0 {
		c = i
		goto a
	}
	R = s
	S = i
	goto e
}
func Fn3903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, Y, n, h, x, Z, y, c, z, o, aa, ab, A, ac, B int32
	var C, i, p, D, ad, E, j, F, G, ae, q, e, af, ag, ah, H int32
	var ai, aj, I, J, ak, al, am, K, L, an, r, k, s, N, ao, O int32
	var d, P, t, ap, aq, Q, ar, R, S, l, u, T, f, as, at, U int32
	var au, V, v, av, aw, w, W, g int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	X = m.G0
	b = X - 64
	m.G0 = b
	if l2 != 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	n = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	h = -1
	x = 0
	Z = m.G0
	y = 16
	c = Z - y
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	z = n + 8
	az = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	o = n + y
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = Fn3828(m, c, aa+1)
	a = m.M
	if ab == h {
		p = h
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ac
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = B + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C == 0 {
		p = h
		goto c
	}
	i = A + B*44
	*(*int32)(unsafe.Add(a, uint32(i))) = 29
	*(*int32)(unsafe.Add(a, uint32(i+4))) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = aB
	p = 0
c:
	m.G0 = c + 16
	if p == -1 {
		goto h
	}
	D = x
i:
	g = D
a:
	m.G0 = b + 64
	return g
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = Fn577(m, ad, l2)
	a = m.M
	switch E + 1 {
	case 0:
		g = E
		goto a
	case 1:
		goto j
	default:
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	j = b + 32
	F = 16
	G = b + F
	ae = m.G0
	q = ae - F
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = G
	e = Fn3064(m, 16876987, G)
	a = m.M
	if e == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = 1
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn4161(m, e, af, ag, ah+H, ai, aj+H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	m.G0 = q + 16
	g = -1
	goto a
h:
	D = h
	goto i
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	am = *(*int32)(unsafe.Add(a, uint32(al+8)))
	K = ak + am
	if K+1 < 2 {
		goto k
	}
	L = K + 2
l:
	an = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	r = *(*int32)(unsafe.Add(a, uint32(an+28)))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	k = -1
	s = L + k
	N = b + 48
	ao = m.G0
	O = 16
	d = ao - O
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	P = r + 8
	aG = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aG
	t = r + O
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	aq = Fn3828(m, d, ap+1)
	a = m.M
	if aq == k {
		u = k
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = ar
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if S == 0 {
		u = k
		goto d
	}
	l = Q + R*44
	*(*int32)(unsafe.Add(a, uint32(l))) = 116
	*(*int32)(unsafe.Add(a, uint32(l+4))) = s
	aH = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = aI
	u = 0
d:
	m.G0 = d + 16
	if u == -1 {
		g = -1
		goto a
	}
	if 3 <= s {
		L = s
		goto l
	}
k:
	T = 0
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l2 == T {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as+84)))
	if at&33554432 == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < U {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = U + 1
m:
	au = *(*int32)(unsafe.Add(a, uint32(f+16)))
	V = f + 8
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	if au <= v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = v + 1
	av = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(av+v<<2))) = l2
	w = 0
f:
	if w == -1 {
		goto o
	}
	W = T
p:
	g = W
	goto a
e:
	Fn4147(m, 16960581, 569)
	a = m.M
	w = -1
	goto f
n:
	aw = Fn1566(m, f, l2)
	a = m.M
	w = aw
	goto f
o:
	W = -1
	goto p
}
func Fn4161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, b, h, i, j, d, k, l, g, v, c, f, w, x, y, e int32
	var n, o, z, A, B, p, q, r, s, t int32
	_ = z
	u = m.G0
	b = u - 32
	m.G0 = b
	h = Fn4159(m, l1, l2, 0)
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	i = 20198636
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < j {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = j + 1
	d = i
c:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	k = 16
	*(*int32)(unsafe.Add(a, uint32(b+k))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	l = 17030199
	g = 0
	v = m.G0
	c = v - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	f = Fn4648(m, l, g)
	a = m.M
	if f < g {
		e = g
		goto b
	}
	if f != 0 {
		goto f
	}
	e = 20198636
b:
	m.G0 = c + 16
	if e != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o == 0 {
		t = d
		goto d
	}
a:
	m.G0 = b + 32
	return
d:
	Fn2144(m, t)
	a = m.M
	goto a
g:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4107(m, A, B, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto a
	}
	t = e
	goto d
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	if f == 1 {
		x = Fn4649(m, c+8, c+4)
		a = m.M
		e = x
		goto b
	}
	y = Fn4650(m, c+8, c+4, 0, f)
	a = m.M
	e = y
	goto b
}
func Fn4283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, H, f, j, e, k, I, c, J, l, n, o, p, q, h, r int32
	var s, K, L, t, u, b, v, N, w, x, y, z, A, g, O, B int32
	var C, D, E, F, P, G, Q, R, S, d int32
	i = 0
	H = m.G0
	f = H - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	j = Fn2165(m, l1)
	a = m.M
	if j == -1 {
		d = i
		goto a
	}
	e = 0
	k = l0 + 8
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	c = Fn4284(m, I, e, j, l1, l2, f+12)
	a = m.M
	if c == e {
		d = e
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if c != J {
		goto d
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o <= 1073741823 {
		goto e
	}
	d = l0
a:
	m.G0 = f + 16
	return d
d:
	p = 20235504
	q = 0
	h = *(*int32)(unsafe.Add(a, _consts[90]))
	r = *(*int32)(unsafe.Add(a, _consts[91]))
	if h&4 == q {
		u = r
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[92]))
	K = *(*int32)(unsafe.Add(a, uint32(s+16)))
	L = *(*int32)(unsafe.Add(a, uint32(s+12)))
	t = K + L
	u = r + t<<2 + (t+3)&-4 + 4
f:
	b = Fn4221(m, u, (int32(uint32(h)>>14)&1+base.B2i32(h&24 != q))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = p
	v = *(*int32)(unsafe.Add(a, _consts[93]))
	if 1073741823 < v {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = v + 1
g:
	Fn2197(m, b)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if N&4 == 0 {
		goto c
	}
	Fn1893(m, b, p)
	a = m.M
c:
	if b != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		d = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		d = e
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = e
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	d = l0
	goto a
h:
	y = b + 8
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	z = b + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	g = b + -8
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O == A {
		goto i
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(z))) = R + base.B2i32(S != 0)
	d = b
	goto a
i:
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	F = b + -4
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | P&3
	G = B + 3824
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	goto j
}
func Fn4368(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, h, i, y, z, j, k, l, b, n, o, e, p, q, A, f int32
	var r, s, B, C, g, D, t, u, v, d, c, E, w int32
	_, _, _, _, _ = x, y, C, D, E
	x = 1924
	h = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if h != 0 {
		goto f
	}
	i = 1
g:
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(i)
	if h != 0 {
		y = Fn4595(m, 20244964, -1, 1)
		a = m.M
	}
	z = *(*int32)(unsafe.Add(a, _consts[95]))
	if z == 0 {
		goto a
	}
	j = 0
	k = Fn4367(m, l0, l1, j)
	a = m.M
	if k == j {
		goto a
	}
	l = k + 12
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	o = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if o == n {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = 0
	Fn2361(m, b)
	a = m.M
a:
	C = 1924
	g = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	D = base.B2i32(g == 1)
	if g == 1 {
		goto i
	}
	t = g
j:
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(t)
	if g == 1 {
		goto d
	}
	u = 20244964
	v = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if v&1 == 0 {
		goto e
	}
	d = v
k:
	if d&2 == 0 {
		goto l
	}
	Fn4674(m, u, 1904, u)
	a = m.M
d:
	return
f:
	i = h
	goto g
i:
	t = 0
	goto j
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto e
l:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	E = base.B2i32(c == d&255)
	if c == d&255 {
		goto n
	}
	w = c
o:
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(w)
	if c == d&255 {
		goto d
	}
	if c&1 != 0 {
		d = c
		goto k
	}
	goto m
n:
	w = 0
	goto o
}
func Fn4452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, D, j, b, E, l, F, G, g, H, n, h, o, I, p, J int32
	var q, K, L, N, r, s, O, t, P, u, v, Q, R, S, d, w int32
	var T, U, e, V, W, x, y, X, f, Y, z, A, B, k, C, c int32
	i = 0
	D = m.G0
	j = 16
	b = D - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	E = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	l = 4
	F = *(*int32)(unsafe.Add(a, uint32(E+l)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = G + j
	H = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	n = Fn5265(m, F, g, H+j, l1)
	a = m.M
	if n == i {
		h = -1
		o = 0
		I = *(*int32)(unsafe.Add(a, _consts[1]))
		p = *(*int32)(unsafe.Add(a, uint32(I+88)))
		if p == o {
			q = o
		} else {
			J = *(*int32)(unsafe.Add(a, uint32(p+4)))
			q = J
		}
		if q != 0 {
			c = h
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(l0+24)))
			L = *(*int32)(unsafe.Add(a, uint32(K)))
			N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			r = Fn5265(m, L, g, N+16, l1)
			a = m.M
			if r == 0 {
				s = 0
				O = *(*int32)(unsafe.Add(a, _consts[1]))
				t = *(*int32)(unsafe.Add(a, uint32(O+88)))
				if t == s {
					u = s
				} else {
					P = *(*int32)(unsafe.Add(a, uint32(t+4)))
					u = P
				}
				if u != 0 {
					c = h
				} else {
					v = *(*int32)(unsafe.Add(a, uint32(l0+24)))
					Q = *(*int32)(unsafe.Add(a, uint32(v+4)))
					R = *(*int32)(unsafe.Add(a, uint32(v)))
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
					*(*int32)(unsafe.Add(a, uint32(b))) = Q
					S = m.G0
					d = S - 48
					m.G0 = d
					*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
					w = d + 12
					Fn2994(m, w)
					a = m.M
					T = Fn3065(m, w, 17027395, b)
					a = m.M
					if -1 < T {
						U = Fn3011(m, d+12)
						a = m.M
						e = U
					} else {
						Fn2998(m, d+12)
						a = m.M
						e = 0
					}
					m.G0 = d + 48
					if e == 0 {
						c = h
					} else {
						V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
						W = *(*int32)(unsafe.Add(a, uint32(l0)))
						x = 0
						y = *(*int32)(unsafe.Add(a, _consts[1]))
						X = *(*int32)(unsafe.Add(a, _consts[96]))
						f = Fn4143(m, y, X, e, V, W, x)
						a = m.M
						if f == x {
						} else {
							Y = *(*int32)(unsafe.Add(a, uint32(f+4)))
							Fn4107(m, y, Y, f)
							a = m.M
							z = *(*int32)(unsafe.Add(a, uint32(f)))
							if 1073741823 < z {
							} else {
								A = z + -1
								*(*int32)(unsafe.Add(a, uint32(f))) = A
								if A != 0 {
								} else {
									Fn2144(m, f)
									a = m.M
								}
							}
						}
						B = *(*int32)(unsafe.Add(a, uint32(e)))
						if 1073741823 < B {
							c = h
						} else {
							k = -1
							C = B + k
							*(*int32)(unsafe.Add(a, uint32(e))) = C
							if C != 0 {
								c = k
							} else {
								Fn2144(m, e)
								a = m.M
								c = k
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = r
				c = 1
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l3))) = n
		c = 2
	}
	m.G0 = b + 16
	return c
}
func Fn4532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, e, k, l, n, o, p, f, g, q, r, d, s, t int32
	var u, v, h, c int32
	_, _, _, _ = l, p, r, u
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20157512 {
		goto b
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[21]))
	l = Fn4103(m, k, 16801168, e)
	a = m.M
	c = e
a:
	m.G0 = b + 32
	return c
b:
	if !(uint32(l0) < 6) {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[3]))
		p = Fn4103(m, o, 17038325, b)
		a = m.M
		c = n
		goto a
	}
	if l2&196608 == 0 {
		goto c
	}
	f = 196624
	if l2&f != f {
		g = 0
		q = *(*int32)(unsafe.Add(a, _consts[3]))
		r = Fn4103(m, q, 16783243, g)
		a = m.M
		c = g
		goto a
	}
c:
	if l2&262144 != 0 {
		goto d
	}
	d = l2 & -196609
e:
	if !(uint32(d) < 65536) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[3]))
		u = Fn4103(m, t, 16785787, b+16)
		a = m.M
		c = s
		goto a
	}
	v = Fn4512(m, l1, l0, d)
	a = m.M
	if v != 0 {
		goto f
	}
	h = 20198636
g:
	c = h
	goto a
d:
	d = l2&-459521 | 768
	goto e
f:
	h = 0
	goto g
}
func Fn4630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, E, j, aB, F, G, H, I, k, aC, f, n, J, o, c, aD int32
	var p, K, L, aE, N, O, P, aF, aG, aH, aI, Q, aJ, g, q, R int32
	var r, aK, S, aL, aM, T, s, U, V, W, aN, X, Y, t, Z, aa int32
	var ab, d, aO, u, ac, ad, aP, ae, af, ag, aQ, aR, aS, aT, ah, aU int32
	var h, v, ai, w, aV, aj, aW, aX, ak, x, al, am, an, aY, aZ, y int32
	var ao, a0, z, a1, l, e, a2, A, ap, aq, a3, ar, as, at, a4, a5 int32
	var a6, a7, au, a8, i, B, av, C, a9, aw, ba, bb, ax, D, ay, az int32
	var aA, bc int32
	_, _, _, _, _, _, _ = aF, aI, aQ, aT, a0, a4, a7
	b = l1
	E = l2 + 16
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	aB = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if j != aB {
		l = j
		goto d
	}
	if j == 0 {
		goto e
	}
	F = l2 + 24
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = j - G
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I != 0 {
		goto m
	}
	k = l2 + 12
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	f = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	if 16777216 < f {
		goto n
	}
	n = f + 1024
o:
	J = 1
	if J < n {
		goto p
	}
	o = J
q:
	if o <= f^2147483647 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	if b == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if c == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	p = aD - c
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if K == 0 {
		goto s
	}
	if p < b {
		goto t
	}
	if b == 0 {
		goto u
	}
	base.MemoryCopy(m, c, l0, b)
u:
	L = l2 + 16
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aE + b
a:
	return
e:
	if b == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if e == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	A = a2 - e
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap == 0 {
		goto v
	}
	if A < b {
		goto w
	}
	if b == 0 {
		goto x
	}
	base.MemoryCopy(m, e, l0, b)
x:
	aq = l2 + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a3 + b
b:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(E))) = l + 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(b)
	goto e
m:
	ao = 1
	a0 = Fn12646(m, G, ao, H, I)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = z
	a1 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if a1-z < ao {
		goto e
	}
	l = z
	goto d
r:
	X = o + f
	Y = Fn779(m, k, X)
	a = m.M
	if -1 < Y {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto h
	}
	Fn2144(m, t)
	a = m.M
h:
	if Y == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = ab
	if b == ab {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if d == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	u = aO - d
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac == 0 {
		goto z
	}
	if u < b {
		goto A
	}
	if b == 0 {
		goto B
	}
	base.MemoryCopy(m, d, l0, b)
B:
	ad = l2 + 16
	aP = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aP + b
c:
	return
n:
	n = int32(uint32(f) >> 3)
	goto o
p:
	o = n
	goto q
f:
	goto a
s:
	if b <= p {
		V = c
		goto j
	}
	Q = l2 + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	g = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if 16777216 < g {
		goto C
	}
	q = g + 1024
D:
	R = b - p
	if R < q {
		goto E
	}
	r = R
F:
	if r <= g^2147483647 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	goto a
t:
	N = l2 + 24
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = 1
	aF = Fn12646(m, O, P, c-O, K)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	aI = Fn12646(m, l0, P, b, aH)
	a = m.M
	goto a
j:
	if b == 0 {
		goto H
	}
	base.MemoryCopy(m, V, l0, b)
H:
	W = l2 + 16
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aN + b
	goto f
G:
	aK = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	S = r + g
	aL = Fn780(m, Q, S)
	a = m.M
	if aL == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	goto a
C:
	q = int32(uint32(g) >> 3)
	goto D
E:
	r = q
	goto F
I:
	aM = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	T = 16
	s = aM + T
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = s
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = s + S
	U = s + (c - aK)
	*(*int32)(unsafe.Add(a, uint32(l2+T))) = U
	V = U
	goto j
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	y = aZ + 16
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = y
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = y + X
	l = y + H
	goto d
i:
	goto c
z:
	if b <= u {
		am = d
		goto k
	}
	ah = l2 + 12
	aU = *(*int32)(unsafe.Add(a, uint32(ah)))
	h = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	if 16777216 < h {
		goto J
	}
	v = h + 1024
K:
	ai = b - u
	if ai < v {
		goto L
	}
	w = ai
M:
	if w <= h^2147483647 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	goto c
A:
	ae = l2 + 24
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = 1
	aQ = Fn12646(m, af, ag, d-af, ac)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	aT = Fn12646(m, l0, ag, b, aS)
	a = m.M
	goto c
k:
	if b == 0 {
		goto O
	}
	base.MemoryCopy(m, am, l0, b)
O:
	an = l2 + 16
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aY + b
	goto i
N:
	aV = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	aj = w + h
	aW = Fn780(m, ah, aj)
	a = m.M
	if aW == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	goto c
J:
	v = int32(uint32(h) >> 3)
	goto K
L:
	w = v
	goto M
P:
	aX = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	ak = 16
	x = aX + ak
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = x
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = x + aj
	al = x + (d - aV)
	*(*int32)(unsafe.Add(a, uint32(l2+ak))) = al
	am = al
	goto k
g:
	goto b
v:
	if b <= A {
		az = e
		goto l
	}
	au = l2 + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(au)))
	i = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	if 16777216 < i {
		goto Q
	}
	B = i + 1024
R:
	av = b - A
	if av < B {
		goto S
	}
	C = av
T:
	if C <= i^2147483647 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	goto b
w:
	ar = l2 + 24
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = 1
	a4 = Fn12646(m, as, at, e-as, ap)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a7 = Fn12646(m, l0, at, b, a6)
	a = m.M
	goto b
l:
	if b == 0 {
		goto V
	}
	base.MemoryCopy(m, az, l0, b)
V:
	aA = l2 + 16
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + b
	goto g
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	aw = C + i
	ba = Fn780(m, au, aw)
	a = m.M
	if ba == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	goto b
Q:
	B = int32(uint32(i) >> 3)
	goto R
S:
	C = B
	goto T
W:
	bb = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	ax = 16
	D = bb + ax
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = D
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = D + aw
	ay = D + (e - a9)
	*(*int32)(unsafe.Add(a, uint32(l2+ax))) = ay
	az = ay
	goto l
}
func Fn4743(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var b int64
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97]))) = d | 32
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97]))) = g | 32768
c:
	h = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if h == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97]))) = i | 65536
d:
	j = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97]))) = k | 1024
e:
	l = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if l == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97]))) = n | 2048
f:
	o = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if o == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[97]))) = p | 256
g:
	q = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	if uint32(q) < 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16912087
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16839014
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16844781
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16839014
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
h:
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn4748(m *base.Module, l0 int32) {
	a := m.M
	var n int64
	var f, F, o, p, c, j, d, g, q, r, k, h, l, s, t, e int32
	var u, v, w, x, y, b, G, i, z, A, B, C, D, E int32
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	f = Fn3052(m, 16835801)
	a = m.M
	if f != 0 {
		goto i
	}
	c = 0
j:
	if c == 0 {
		goto k
	}
	j = 0
	d = Fn3052(m, 16876252)
	a = m.M
	if d == j {
		b = j
		goto a
	}
	g = Fn3052(m, 16889973)
	a = m.M
	if g != 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		b = j
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	k = 0
	if r == k {
		y = k
		goto e
	}
	b = k
a:
	if b == 0 {
		goto c
	}
	G = Fn2170(m, c, 16889973, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != -1 {
		goto m
	}
	if 1073741823 < i {
		goto c
	}
	z = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16889953
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16889930
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto b
	}
n:
	Fn2144(m, c)
	a = m.M
	return
b:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16889953
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16889930
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
i:
	F = Fn4396(m, f)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto f
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	c = F
	goto j
m:
	if 1073741823 < i {
		goto g
	}
	C = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		goto n
	}
	goto b
e:
	Fn2144(m, d)
	a = m.M
	b = y
	goto a
l:
	h = Fn4396(m, d)
	a = m.M
	if h != 0 {
		goto o
	}
	e = 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto h
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto h
	}
	Fn2144(m, g)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		b = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		b = e
		goto a
	}
	y = e
	goto e
o:
	l = Fn2167(m, h, g)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		e = l
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		e = l
		goto d
	}
	Fn2144(m, h)
	a = m.M
	e = l
	goto d
}
func Fn4819(m *base.Module) int32 {
	a := m.M
	var ak, j, t, B, k, al, u, C, am, D, e, E, an, l, ao, F int32
	var h, v, G, ap, n, aq, H, I, i, ar, g, as, w, at, au, av int32
	var x, aw, ax, J, o, ay, az, K, L, aA, aB, aC, y, N, O, aD int32
	var b, aE, c, P, z, Q, R, S, T, d, p, aF, U, A, V, W int32
	var X, aG, aH, q, aI, Y, Z, f, r, aa, ab, ac, ad, ae, aJ, af int32
	var aK, aL, aM, aN, s, ag, ah, ai, aO, aP, aQ, aR int32
	var aj, aS int64
	_, _, _, _, _, _, _, _, _, _, _, _ = al, am, an, ao, ap, aq, aw, aI, aJ, aL, aM, aP
	ak = 0
	j = *(*int32)(unsafe.Add(a, _consts[98]))
	if j != 0 {
		goto g
	}
	t = Fn2358(m, 8)
	a = m.M
	if t == 0 {
		goto a
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = aj
	B = 0
	k = Fn2358(m, 4)
	a = m.M
	if k == B {
		I = B
		goto b
	}
	al = 920
	u = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if u != 0 {
		goto h
	}
	C = 1
i:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(C)
	if u == 0 {
		goto j
	}
	am = Fn4595(m, 20243960, -1, 0)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, _consts[100]))
	if D == 0 {
		goto k
	}
	e = D
l:
	aS = *(*int64)(unsafe.Add(a, uint32(e+3648)))
	if aj == aS {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+3644)))
	if E != 0 {
		e = E
		goto l
	}
k:
	an = 920
	l = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	ao = base.B2i32(l == 1)
	if l == 1 {
		goto m
	}
	F = l
n:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(F)
	if l == 1 {
		goto d
	}
	Fn4611(m, 20243960)
	a = m.M
d:
	Fn2361(m, k)
	a = m.M
	i = 0
o:
	Fn2361(m, t)
	a = m.M
	if i == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	g = Fn4780(m, ar, 4)
	a = m.M
	if g == 0 {
		goto p
	}
	as = m.G0
	w = as - 16
	m.G0 = w
	at = *(*int32)(unsafe.Add(a, _consts[101]))
	if at != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 1
	au = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if au != 0 {
		goto q
	}
	av = 1
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(av)
q:
	x = 20244208
	aw = Fn12477(m, x)
	a = m.M
	ax = Fn12478(m, x, 20130272)
	a = m.M
	if ax != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = x
e:
	J = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = J
	m.G0 = w + 16
	o = g + 16
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ay | 2
	*(*int32)(unsafe.Add(a, uint32(g+108))) = J
	az = 0
	K = *(*int32)(unsafe.Add(a, _consts[98]))
	if K == az {
		goto r
	}
	L = K + 16
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aA & -9
r:
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = g
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aC | 8
	*(*int32)(unsafe.Add(a, uint32(g+100))) = aB
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	N = y + 114852
	O = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104]))) = O + -1
	if O != 1 {
		goto s
	}
	aD = m.G0
	b = aD - 16
	m.G0 = b
	aE = base.I32_rem_u_s(N, int32(257))
	c = aE << 4
	P = c + 20238912
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	if z != 0 {
		goto t
	}
	Q = 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = Q
	R = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if z == 0 {
		goto v
	}
	Fn4598(m, P)
	a = m.M
v:
	S = c + 20238916
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	if T == S {
		goto w
	}
	d = T
x:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+-80)))
	if aF != N {
		goto y
	}
	U = 4
	A = d + U
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(p+U))) = V
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(A))) = W
	X = 8
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b + X
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
y:
	if p != S {
		d = p
		goto x
	}
w:
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	aI = base.B2i32(q == 1)
	if q == 1 {
		goto z
	}
	Y = q
A:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = Y
	if q == 1 {
		goto B
	}
	Fn4599(m, P)
	a = m.M
B:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == b+8 {
		goto C
	}
	f = Z
D:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = 4
	ab = f + aa
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(r+aa))) = ac
	*(*int32)(unsafe.Add(a, uint32(ac))) = r
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	ae = f + -76
	aJ = Fn12504(m, ae)
	a = m.M
	af = f + -4
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
	aL = Fn12495(m, f+-52)
	a = m.M
	aM = Fn12508(m, ae)
	a = m.M
	if r != b+8 {
		f = r
		goto D
	}
C:
	m.G0 = b + 16
s:
	Fn2361(m, i)
	a = m.M
	s = g
E:
	if s != 0 {
		goto F
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aQ = *(*int32)(unsafe.Add(a, _consts[108]))
	aR = Fn12625(m, aQ)
	a = m.M
	Fn4723(m, aR, 1, 16916036, 16955695, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aP = Fn12334(m, 9999999)
	a = m.M
	goto a
f:
	ai = ah + 100
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
	return ag
g:
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if j == aN {
		ag = ak
		ah = j
		goto f
	}
	s = j
	goto E
b:
	i = I
	goto o
h:
	C = u
	goto i
c:
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	if h == -1 {
		goto G
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	if v == h {
		goto H
	}
	G = v
I:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104]))) = G
	if v != h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = e
G:
	ap = 920
	n = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	aq = base.B2i32(n == 1)
	if n == 1 {
		goto J
	}
	H = n
K:
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(H)
	if n == 1 {
		goto L
	}
	Fn4611(m, 20243960)
	a = m.M
L:
	if h == -1 {
		goto d
	}
	I = k
	goto b
m:
	F = 0
	goto n
H:
	G = h + 1
	goto I
J:
	H = 0
	goto K
t:
	Q = z
	goto u
z:
	Y = 0
	goto A
M:
	ag = 1
	ah = s
	goto f
F:
	Fn4781(m, s)
	a = m.M
	goto M
}
func Fn4847(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, u, k, B, v, af, q, ag, ah, ai, aj, ak, al, am, an, C int32
	var ao, w, ap, aq, D, b, ar, c, l, E, as, at, f, au, av, aw int32
	var ax, x, ay, az, F, aA, aB, aC, aD, aE, aF, aG, aH, G, aI, aJ int32
	var aK, aL, d, n, H, aM, aN, g, aO, aP, aQ, aR, y, aS, aT, I int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, J, a2, K, L, r, a3, e, o int32
	var N, a4, a5, h, a6, a7, a8, a9, z, ba, bb, O, bc, bd, be, bf int32
	var bg, bh, bi, bj, P, bk, bl, bm, Q, R, bn, p, bo, bp, bq, s int32
	var br, S, T, i, bs, U, V, t, W, X, Y, Z, j, bt, bu, bv int32
	var aa, ab, bw, A, ac, ad int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ak, as, au, aw, ax, ay, aA, aB, aC, aF, aG, aH, aI, aK, aM, aO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aR, aS, aU, aV, aW, aZ, a0, a1, a2, a4, a6, a8, a9, ba, bc
	_, _, _, _, _, _, _, _, _ = bd, be, bh, bi, bj, bk, bm, br, bv
	ae = m.G0
	u = 16
	k = ae - u
	m.G0 = k
	B = 20299796
	v = k + 12
	af = m.G0
	q = af - u
	m.G0 = q
	ag = *(*int32)(unsafe.Add(a, _consts[109]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if ah&u != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[21]))
	ak = Fn4103(m, aj, 17050044, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	w = -1
i:
	m.G0 = q + 16
	if -1 < w {
		goto l
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	D = aq + 88
	b = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	ar = m.G0
	c = ar - 80
	m.G0 = c
	if uint32(l1) < 256 {
		goto a
	}
	if l1 == -842150451 {
		goto a
	}
	if l1 == -572662307 {
		goto a
	}
	if l1 == -33686019 {
		goto a
	}
	if 4294967039 < uint32(l1) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if uint32(l) < 256 {
		goto a
	}
	if l == -842150451 {
		goto a
	}
	if l == -572662307 {
		goto a
	}
	if l == -33686019 {
		goto a
	}
	if uint32(l) < 4294967040 {
		goto m
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	E = *(*int32)(unsafe.Add(a, _consts[108]))
	as = Fn12634(m, E, 17056440, c)
	a = m.M
	G = E
n:
	aI = Fn12620(m, G)
	a = m.M
	m.G0 = c + 80
	aJ = *(*int32)(unsafe.Add(a, _consts[108]))
	aK = Fn12646(m, 17054656, 16, 1, aJ)
	a = m.M
	aL = m.G0
	d = aL - 80
	m.G0 = d
	if uint32(b) < 256 {
		goto b
	}
	if b == -842150451 {
		goto b
	}
	if b == -572662307 {
		goto b
	}
	if b == -33686019 {
		goto b
	}
	if 4294967039 < uint32(b) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(n) < 256 {
		goto b
	}
	if n == -842150451 {
		goto b
	}
	if n == -572662307 {
		goto b
	}
	if n == -33686019 {
		goto b
	}
	if uint32(n) < 4294967040 {
		goto o
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	H = *(*int32)(unsafe.Add(a, _consts[108]))
	aM = Fn12634(m, H, 17056440, d)
	a = m.M
	J = H
p:
	a2 = Fn12620(m, J)
	a = m.M
	m.G0 = d + 80
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	m.G0 = k + 16
	return
l:
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if r != 0 {
		goto q
	}
	a3 = m.G0
	e = a3 - 80
	m.G0 = e
	if uint32(l1) < 256 {
		goto d
	}
	if l1 == -842150451 {
		goto d
	}
	if l1 == -572662307 {
		goto d
	}
	if l1 == -33686019 {
		goto d
	}
	if 4294967039 < uint32(l1) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if uint32(o) < 256 {
		goto d
	}
	if o == -842150451 {
		goto d
	}
	if o == -572662307 {
		goto d
	}
	if o == -33686019 {
		goto d
	}
	if uint32(o) < 4294967040 {
		goto r
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	N = *(*int32)(unsafe.Add(a, _consts[108]))
	a4 = Fn12634(m, N, 17056440, e)
	a = m.M
	P = N
s:
	bk = Fn12620(m, P)
	a = m.M
	m.G0 = e + 80
	bl = *(*int32)(unsafe.Add(a, _consts[108]))
	bm = Fn12646(m, 17054656, 16, 1, bl)
	a = m.M
	goto c
k:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*int32)(unsafe.Add(a, uint32(am+8)))
	C = *(*int32)(unsafe.Add(a, uint32(an+3840)))
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = al
		goto i
	}
	ao = Fn1799(m, C, B, v)
	a = m.M
	w = ao
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1
	at = 0
	f = *(*int32)(unsafe.Add(a, _consts[108]))
	au = Fn12634(m, f, 17054771, c+64)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = av
	aw = Fn12634(m, f, 17055587, c+48)
	a = m.M
	ax = Fn12620(m, f)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	ay = Fn12634(m, f, 17054793, c+32)
	a = m.M
	if x == at {
		F = 16986575
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(x+12)))
	F = az
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	aA = Fn12634(m, f, 17054577, c+16)
	a = m.M
	aB = Fn12646(m, 17053026, 18, 1, f)
	a = m.M
	aC = Fn12620(m, f)
	a = m.M
	aD = Fn4819(m)
	a = m.M
	aE = Fn4125(m)
	a = m.M
	aF = Fn2151(m, l1, f, 0)
	a = m.M
	aG = Fn12620(m, f)
	a = m.M
	Fn4105(m, aE)
	a = m.M
	Fn4821(m, aD)
	a = m.M
	aH = Fn12637(m, 10, f)
	a = m.M
	G = f
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b
	aN = 0
	g = *(*int32)(unsafe.Add(a, _consts[108]))
	aO = Fn12634(m, g, 17054771, d+64)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aP
	aQ = Fn12634(m, g, 17055587, d+48)
	a = m.M
	aR = Fn12620(m, g)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	aS = Fn12634(m, g, 17054793, d+32)
	a = m.M
	if y == aN {
		I = 16986575
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y+12)))
	I = aT
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	aU = Fn12634(m, g, 17054577, d+16)
	a = m.M
	aV = Fn12646(m, 17053026, 18, 1, g)
	a = m.M
	aW = Fn12620(m, g)
	a = m.M
	aX = Fn4819(m)
	a = m.M
	aY = Fn4125(m)
	a = m.M
	aZ = Fn2151(m, b, g, 0)
	a = m.M
	a0 = Fn12620(m, g)
	a = m.M
	Fn4105(m, aY)
	a = m.M
	Fn4821(m, aX)
	a = m.M
	a1 = Fn12637(m, 10, g)
	a = m.M
	J = g
	goto p
q:
	if r != 20198636 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, _consts[49])) = R
	if R != 0 {
		goto c
	}
	Fn2144(m, 20198636)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = l1
	a5 = 0
	h = *(*int32)(unsafe.Add(a, _consts[108]))
	a6 = Fn12634(m, h, 17054771, e+64)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a7
	a8 = Fn12634(m, h, 17055587, e+48)
	a = m.M
	a9 = Fn12620(m, h)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	ba = Fn12634(m, h, 17054793, e+32)
	a = m.M
	if z == a5 {
		O = 16986575
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z+12)))
	O = bb
w:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	bc = Fn12634(m, h, 17054577, e+16)
	a = m.M
	bd = Fn12646(m, 17053026, 18, 1, h)
	a = m.M
	be = Fn12620(m, h)
	a = m.M
	bf = Fn4819(m)
	a = m.M
	bg = Fn4125(m)
	a = m.M
	bh = Fn2151(m, l1, h, 0)
	a = m.M
	bi = Fn12620(m, h)
	a = m.M
	Fn4105(m, bg)
	a = m.M
	Fn4821(m, bf)
	a = m.M
	bj = Fn12637(m, 10, h)
	a = m.M
	P = h
	goto s
v:
	bn = m.G0
	p = bn - 16
	m.G0 = p
	if l2 == 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+84)))
	if bp&1073741824 == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bq != 20429180 {
		goto e
	}
	s = Fn1098(m, l1)
	a = m.M
	if s != 0 {
		goto x
	}
	br = Fn1099(m, l1, l2)
	a = m.M
e:
	i = Fn4415(m, 16897477, 16888449)
	a = m.M
	if i == 0 {
		goto f
	}
	bs = Fn2184(m, i)
	a = m.M
	if bs != 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = r
	j = Fn2460(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = j
	if j != 0 {
		goto z
	}
	Fn4127(m)
	a = m.M
z:
	bt = Fn4850(m, p+8, l1)
	a = m.M
	if -1 < bt {
		goto A
	}
	Fn4127(m)
	a = m.M
	Fn2143(m, l1)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, _consts[108]))
	bv = Fn12646(m, 17054656, 16, 1, bu)
	a = m.M
A:
	if j == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	bw = Fn1327(m, r)
	a = m.M
	if -1 < bw {
		goto g
	}
	Fn4127(m)
	a = m.M
g:
	m.G0 = p + 16
	A = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	if ad != 0 {
		goto c
	}
	Fn2144(m, A)
	a = m.M
	goto c
x:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	if T != 0 {
		goto e
	}
	Fn2144(m, s)
	a = m.M
	goto e
y:
	t = Fn862(m, i, l1)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto j
	}
	Fn2144(m, i)
	a = m.M
j:
	if t == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto g
	}
	Fn2144(m, t)
	a = m.M
	goto g
}
func Fn4879(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	z := m.M
	var f, b, g, h, i, j, A, B, k, C, D, c, l, n, o, p int64
	var q, r, d, s, t, u, v, a, e, w, x, y, E int64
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
	q = 1000
	r = base.I64_div_u_s(l0, q)
	a = r + base.I64_extend_i32_u(base.B2i32(l0-r*q != 0))
a:
	e = 1000000
	w = base.I64_div_s(a, e)
	x = a - w*e
	y = x >> 63
	*(*int64)(unsafe.Add(z, uint32(l1))) = y + w
	E = y&e + x
	*(*uint32)(unsafe.Add(z, uint32(l2))) = uint32(E)
	return
b:
	if l0 < 0 {
		goto f
	}
	D = base.I64_div_u_s(l0, int64(1000))
	a = D
	goto a
c:
	if l0 < 0 {
		goto g
	}
	j = 1000
	A = base.I64_div_u_s(l0, j)
	B = base.I64_rem_u_s(l0, j)
	a = A + base.I64_extend_i32_u(base.B2i32(B != 0))
	goto a
d:
	f = 1000
	b = base.I64_div_s(l0, f)
	g = l0 - b*f
	h = g >> 63
	i = g ^ h - h
	if 500 < uint64(i) {
		goto h
	}
	if b&1 == 0 {
		a = b
		goto a
	}
	if i != 500 {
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
	k = 0
	C = base.I64_div_u_s(k-l0, int64(1000))
	a = k - C
	goto a
f:
	c = 0
	l = c - l0
	n = 1000
	o = base.I64_div_u_s(l, n)
	if l-o*n != c {
		goto i
	}
	p = c
j:
	a = p - o
	goto a
i:
	p = -1
	goto j
e:
	d = 0
	s = d - l0
	t = 1000
	u = base.I64_div_u_s(s, t)
	if s-u*t != d {
		goto k
	}
	v = d
l:
	a = v - u
	goto a
k:
	v = -1
	goto l
}
func Fn4905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, s, b, t, h, u, v, w, i, j, k, l, n, c, f, g int32
	var o, p, x, d, q, r int32
	if l2 != 0 {
		s = *(*int32)(unsafe.Add(a, _consts[1]))
		b = *(*int32)(unsafe.Add(a, uint32(s+8)))
		t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))))
		h = 3
		u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
		v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))))
		w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))))
		i = t<<(uint(h)%32) | u
		j = 9
		k = v<<(uint(h)%32) | w
	} else {
		e = 7
		i = e
		j = e
		k = e
	}
	l = l1 + -1
	if l < 1 {
	} else {
		if l3&384 != 0 {
			n = 2
		} else {
			n = 3
		}
		c = 0
		for {
			f = l0 + c<<1
			g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[114]))))
			if g != 70 {
			} else {
				p = f + 1
				x = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
				if x&255 == 0 {
				} else {
					*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(n)
				}
			}
			if o == 0 {
				q = c
			} else {
				switch g + -74 {
				case 0:
					d = k
				default:
					d = j
				case 25, 26, 27, 28:
					d = 21845
				case 54:
					d = i
				}
				*(*uint16)(unsafe.Add(a, uint32(f+2))) = uint16(d)
				q = c + o
			}
			r = q + 1
			if r < l {
				c = r
				continue
			}
			break
			break
		}
	}
	return
}
func Fn4912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, j, e, k, l, n, o, p, q, r, f, s, t, u int32
	var v, g, w, x, h, y, z, A, B, C, i, D, E int32
	c = l0 & -2
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if d != 20187664 {
		goto c
	}
	b = l1 & -2
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if j != 20189268 {
		goto d
	}
	e = 8
	k = *(*int32)(unsafe.Add(a, uint32(b+e)))
	if uint32(e) < uint32(k&-5) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+12)))
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(n) <= uint32(l) {
		goto a
	}
	o = 209
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(o)
	p = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(p)
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if h == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if y != 804 {
		goto b
	}
	z = 208
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(z)
	A = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(A)
	return
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[115]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(v)
	g = l2 + 2
	w = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w&7<<1)+uint32(_consts[116]))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(x)
	return
a:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[115]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(r)
	f = l2 + 2
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s&7<<1)+uint32(_consts[116]))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(t)
	return
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[115]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(C)
	i = l2 + 2
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D&7<<1)+uint32(_consts[116]))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(E)
	return
}
func Fn5109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, e, t, u, v, j, w, k, g, x, h, c, l, y, n, d int32
	var z, A, B, o, C, i, p, q, r, f int32
	var b int64
	_ = w
	s = m.G0
	e = s - 48
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, _consts[101]))
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 1
	u = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if u != 0 {
		goto e
	}
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(v)
e:
	j = 20244208
	*(*int32)(unsafe.Add(a, _consts[117])) = 0
	w = Fn12478(m, j, 20130276)
	a = m.M
	k = 28
	g = *(*int32)(unsafe.Add(a, _consts[118]))
	if g < 0 {
		h = k
		goto d
	}
	if g&2147483646 == 2 {
		h = k
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = x&-2147483648 | g
	h = 0
d:
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = j
c:
	c = e + 8
	l = 0
	y = m.G0
	n = 48
	d = y - n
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
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	Fn12516(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	A = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	Fn12517(m)
	a = m.M
	m.G0 = d + n
	B = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o == B {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(o+8)))
	i = *(*int32)(unsafe.Add(a, uint32(C+3712)))
	if i == 0 {
		goto a
	}
	p = e + 8
	if uint32(i+-1073743872) < 3221225472 {
		r = 28
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	q = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	r = q
f:
	if r == 0 {
		goto a
	}
b:
	m.G0 = e + 48
	return -1
a:
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	*(*int32)(unsafe.Add(a, uint32(f+4))) = l1
	Fn12726(m, f)
	a = m.M
	goto b
	goto b
}
func Fn5133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, D, t, E, u, h, F, G, i, c, H, I, J, v, K, w int32
	var x, L, N, O, y, P, ai, Q, z, A, B, aj, ak, d, al, am int32
	var an, R, ao, b, ap, aq, j, ar, as, at, k, S, au, T, av, U int32
	var V, aw, ax, l, ay, az, aA, C, aB, n, W, aC, aD, aE, o, X int32
	var aF, e, Y, Z, p, aa, aG, ab, aH, ac, aI, q, ad, aJ, aK, aL int32
	var r, ae, aM, f, af, ag, s, g int32
	_ = ao
	ah = m.G0
	D = 16
	t = ah - D
	m.G0 = t
	E = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	u = l1 + D
	if u == 0 {
		goto g
	}
	if l2 != 0 {
		goto g
	}
	if E == 4 {
		i = u
		goto q
	}
g:
	h = 0
	F = 4
	G = Fn4244(m, u, E, l2, h, 20429432, F, F, h, h, t)
	a = m.M
	if G == h {
		g = h
		goto a
	}
	i = G
q:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	H = 4
	I = i + H
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	v = *(*int32)(unsafe.Add(a, uint32(J+H)))
	if v == 20184124 {
		b = J
		goto h
	}
	K = 20184124
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto r
	}
	x = v
s:
	if x != K {
		goto t
	}
	A = 1
i:
	B = *(*int32)(unsafe.Add(a, uint32(I)))
	if A != 0 {
		b = B
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, _consts[121]))
	ak = m.G0
	d = ak - 16
	m.G0 = d
	al = *(*int32)(unsafe.Add(a, _consts[21]))
	if B != 20198636 {
		goto u
	}
	R = 16920033
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17048285
	*(*int32)(unsafe.Add(a, uint32(d))) = 16897477
	ao = Fn4103(m, al, 16847981, d)
	a = m.M
	m.G0 = d + 16
	g = 0
a:
	m.G0 = t + 16
	return g
h:
	ap = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aq = m.G0
	j = aq - 16
	m.G0 = j
	ar = Fn1653(m, ap, j+12)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if as == 0 {
		k = ar
		goto w
	}
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, at, 16791302)
	a = m.M
	k = -1
w:
	m.G0 = j + 16
	if k != -1 {
		goto j
	}
	S = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if T == S {
		U = S
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = av
x:
	if U == 0 {
		goto j
	}
	g = 0
	goto a
b:
	A = z
	goto i
r:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if O < 1 {
		z = N
		goto b
	}
	y = w + 16
	P = O
y:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if ai == K {
		goto z
	}
	Q = P + -1
	if Q == 0 {
		z = N
		goto b
	}
	y = y + 4
	P = Q
	goto y
A:
	z = 0
	goto b
t:
	L = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if L != 0 {
		x = L
		goto s
	}
	goto A
z:
	A = 1
	goto i
u:
	am = *(*int32)(unsafe.Add(a, uint32(B+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	R = an
	goto v
j:
	V = 12
	aw = *(*int32)(unsafe.Add(a, uint32(i+V)))
	ax = m.G0
	l = ax - 16
	m.G0 = l
	ay = Fn1653(m, aw, l+V)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if az == 0 {
		C = ay
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aA, 16791302)
	a = m.M
	C = -1
B:
	m.G0 = l + 16
	if C == -1 {
		goto C
	}
	aB = m.G0
	n = aB - 16
	m.G0 = n
	if c == 20198636 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if W == 20429180 {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(W+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	aD = *(*int32)(unsafe.Add(a, _consts[21]))
	aE = Fn4103(m, aD, 17046380, n)
	a = m.M
	p = aE
c:
	m.G0 = n + 16
	g = p
	goto a
C:
	aa = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(aG+88)))
	if ab == aa {
		ac = aa
		goto E
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aH
E:
	if ac == 0 {
		goto F
	}
	g = 0
	goto a
G:
	e = Fn4220(m, 20429180)
	a = m.M
	if e != 0 {
		goto H
	}
	p = 0
	goto c
d:
	Fn4147(m, 16961259, 86)
	a = m.M
	p = 0
	goto c
l:
	aF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aF == 20184124 {
		goto G
	}
	goto d
k:
	if b == 0 {
		goto d
	}
	o = 0
	X = 1
	goto l
D:
	if c == 0 {
		goto k
	}
	if b == 0 {
		goto d
	}
	o = c
	X = 0
	goto l
H:
	if X != 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Y + 1
m:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = o
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = C
	*(*int32)(unsafe.Add(a, uint32(e+16))) = k
	*(*int32)(unsafe.Add(a, uint32(e+12))) = b
	Fn4215(m, e)
	a = m.M
	p = e
	goto c
F:
	aI = m.G0
	q = aI - 16
	m.G0 = q
	if c == 20198636 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ad == 20429180 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[21]))
	aL = Fn4103(m, aK, 17046380, q)
	a = m.M
	s = aL
e:
	m.G0 = q + 16
	g = s
	goto a
K:
	f = Fn4220(m, 20429180)
	a = m.M
	if f != 0 {
		goto L
	}
	s = 0
	goto e
f:
	Fn4147(m, 16961259, 86)
	a = m.M
	s = 0
	goto e
o:
	aM = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aM == 20184124 {
		goto K
	}
	goto f
n:
	if b == 0 {
		goto f
	}
	r = 0
	ae = 1
	goto o
J:
	if c == 0 {
		goto n
	}
	if b == 0 {
		goto f
	}
	r = c
	ae = 0
	goto o
L:
	if ae != 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
p:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = r
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 1
M:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+16))) = k
	*(*int32)(unsafe.Add(a, uint32(f+12))) = b
	Fn4215(m, f)
	a = m.M
	s = f
	goto e
}
func Fn5134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, d, i, C, D, E, e, j, F, G, H, k, c, I, J, K int32
	var l, n, h, o, p, L, N, q, r, b, s, O, t, u, f, P int32
	var v, w, x, y, z, Q, A, R, g int32
	_, _ = G, K
	B = m.G0
	d = B - 16
	m.G0 = d
	if l0 == 20198636 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20429180 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	E = Fn4103(m, D, 17046380, d)
	a = m.M
	g = E
a:
	m.G0 = d + 16
	return g
h:
	l = 20429180
	n = 0
	h = *(*int32)(unsafe.Add(a, _consts[122]))
	o = *(*int32)(unsafe.Add(a, _consts[123]))
	if h&4 == n {
		r = o
		goto i
	}
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	L = *(*int32)(unsafe.Add(a, uint32(p+16)))
	N = *(*int32)(unsafe.Add(a, uint32(p+12)))
	q = L + N
	r = o + q<<2 + (q+3)&-4 + 4
i:
	b = Fn4221(m, r, (int32(uint32(h)>>14)&1+base.B2i32(h&24 != n))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l
	s = *(*int32)(unsafe.Add(a, _consts[125]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = s + 1
j:
	Fn2197(m, b)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if O&4 == 0 {
		goto d
	}
	Fn1893(m, b, l)
	a = m.M
d:
	if b != 0 {
		goto k
	}
	g = 0
	goto a
b:
	G = 0
	H = m.G0
	k = 16
	c = H - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16961259
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 86
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = Fn4108(m, I, J, 16879944, c)
	a = m.M
	m.G0 = c + k
	g = 0
	goto a
e:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if F == 20184124 {
		goto h
	}
	goto b
c:
	if l1 == 0 {
		goto b
	}
	e = 0
	j = 1
	goto e
g:
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto b
	}
	e = l0
	j = 0
	goto e
k:
	if j != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	f = b + -8
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P == 0 {
		goto m
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g = b
	goto a
m:
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(v+3836)))
	x = w + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	z = b + -4
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y | Q&3
	A = v + 3824
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	goto n
}
func Fn5341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, n, O, P, o, g, s, k, d, t, u, v, w, p, x, y int32
	var Q, z, A, B, l, R, b, S, C, h, T, U, D, E, V, F int32
	var G, W, X, Y, c, i, H, Z, e, aa, I, q, ab, J, K, ac int32
	var ad, j, r, L, ae, f int32
	_, _, _, _, _, _ = V, W, X, Y, ac, ad
	N = m.G0
	n = N - 16
	m.G0 = n
	if l3 == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	o = O + l2
e:
	g = 0
	s = 1
	k = Fn4244(m, l1, l2, g, l3, 20433508, s, s, g, g, n+4)
	a = m.M
	if k == g {
		f = g
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	t = o + -1
	if t == 0 {
		i = d
		goto f
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if v == u {
		x = u
		goto h
	}
	w = 0
	p = Fn2163(m, v)
	a = m.M
	if p < w {
		f = w
		goto b
	}
	if t == 1 {
		A = p
		B = 0
		goto i
	}
	x = p
h:
	y = 0
	Q = *(*int32)(unsafe.Add(a, uint32(k+8)))
	z = Fn2163(m, Q)
	a = m.M
	if z < y {
		f = y
		goto b
	}
	A = x
	B = z
i:
	l = 16906061
	R = m.G0
	b = R - 64
	m.G0 = b
	if d != 0 {
		goto j
	}
	S = Fn4784(m)
	a = m.M
	h = S
k:
	T = Fn4770(m, h)
	a = m.M
	if T == 0 {
		goto l
	}
	if B == 0 {
		c = h
		goto a
	}
	U = Fn4771(m, h)
	a = m.M
	if U == 5 {
		c = h
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[126]))
	if d != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	V = Fn4103(m, E, 16865946, b)
	a = m.M
	c = D
a:
	m.G0 = b + 64
	if c != 0 {
		goto n
	}
	f = 0
b:
	m.G0 = n + 16
	return f
c:
	L = r + 3656
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
	f = 20198636
	goto b
n:
	if A == 0 {
		r = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+3660))) = 1
	r = c
	goto c
f:
	H = 16906061
	Z = m.G0
	e = Z - 64
	m.G0 = e
	if i != 0 {
		goto o
	}
	aa = Fn4784(m)
	a = m.M
	q = aa
p:
	ab = Fn4770(m, q)
	a = m.M
	if ab == 0 {
		goto q
	}
	j = q
d:
	m.G0 = e + 64
	if j != 0 {
		r = j
		goto c
	}
	f = 0
	goto b
g:
	if l1 == 0 {
		o = l2
		goto e
	}
	if l2 != 1 {
		o = l2
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = P
	goto f
j:
	C = Fn4786(m, d)
	a = m.M
	if C != 0 {
		h = C
		goto k
	}
	c = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Y = Fn4103(m, E, 16981939, b+16)
	a = m.M
	c = D
	goto a
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[126]))
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
		W = Fn4103(m, G, 17023206, b+32)
		a = m.M
		c = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	X = Fn4103(m, G, 17023248, b+48)
	a = m.M
	c = F
	goto a
o:
	I = Fn4786(m, i)
	a = m.M
	if I != 0 {
		q = I
		goto p
	}
	j = 0
	goto d
q:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[126]))
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
		ac = Fn4103(m, K, 17023206, e+32)
		a = m.M
		j = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = H
	ad = Fn4103(m, K, 17023248, e+48)
	a = m.M
	j = J
	goto d
}
func Fn5362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, l, e, H, n, I, o, p, q, J, K, r, s, c, f int32
	var L, t, u, v, w, x, j, y, z, A, B, C, N, D, O, E int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, g int32
	var aa, k, ab, h, F, i, d int64
	_, _, _ = S, U, Z
	G = m.G0
	b = G - 64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l != 0 {
		goto i
	}
	e = 16992139
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(H+48)))
	if n != 0 {
		goto k
	}
	o = 0
l:
	if o == 0 {
		goto m
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	q = b + 60
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if l0 != 0 {
		goto n
	}
	Fn4147(m, 16960771, 1748)
	a = m.M
	d = -1
e:
	if d != -1 {
		goto o
	}
	C = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if D == C {
		E = C
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = O
p:
	if E != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P != 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9223372036854775807
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = Fn4103(m, R, 16981156, b+16)
	a = m.M
	g = Q
b:
	m.G0 = b + 64
	return g
i:
	e = l
	goto j
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[21]))
	Z = Fn4103(m, Y, 16855829, b)
	a = m.M
	g = X
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(n+132)))
	o = base.B2i32(I != 0)
	goto l
q:
	*(*int64)(unsafe.Add(a, uint32(l1+8))) = d
	g = 1
	goto b
f:
	g = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = Fn4103(m, T, 16980872, b+48)
	a = m.M
	goto f
o:
	if -1 < d {
		goto q
	}
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+84)))
	r = K & 16777216
	if r != 0 {
		c = l0
		goto h
	}
	s = Fn507(m, l0)
	a = m.M
	if s != 0 {
		c = s
		goto h
	}
	d = -1
	goto e
h:
	f = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(f) {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+12)))
	i = base.I64_extend_i32_s(L * (1 - f&3))
c:
	if r != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	d = i
	goto e
r:
	t = 3
	u = int32(uint32(f) >> (uint(t) % 32))
	v = f & t
	w = 1 - v
	x = u<<2 + c
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(x+8))))
	j = x + 4
	y = u + -1
	k = aa
s:
	if 17179869184 <= uint64(k) {
		goto a
	}
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	h = k<<30 + ab
	z = y + -1
	if 0 < z {
		j = j + -4
		y = z
		k = h
		goto s
	}
	if h < 0 {
		goto t
	}
	i = h * base.I64_extend_i32_s(w)
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	i = -1
	goto c
t:
	if uint32(v) < 2 {
		goto a
	}
	F = int64(-9223372036854775807 - 1)
	if h == F {
		i = F
		goto c
	}
	goto a
	goto a
}
func Fn5469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, K, d, L, N, O, l, P, h, Q, R, S, i, n, o int32
	var p, c, T, U, V, W, X, Y, Z, q, aa, r, s, t, ab, u int32
	var j, v, ac, w, ad, e, ae, af, ag, ah, ai, aj, g, x, b, ak int32
	var al, am, an, ao, ap, aq, ar, as, y, at, z, A, B, au, C, k int32
	var D, av, E, aw, f, ax, F, G, ay, H, az, aA int32
	_, _, _, _, _, _ = P, ad, af, ai, aw, ay
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&16 != 0 {
		goto l
	}
	K = m.G0
	d = K - 16
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, _consts[21]))
	if l1 != 20198636 {
		goto m
	}
	l = 16920033
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(d))) = 16934206
	P = Fn4103(m, L, 16847981, d)
	a = m.M
	m.G0 = d + 16
	return 0
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch Q + -117 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
d:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aA, 17040291)
	a = m.M
	return az
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	l = O
	goto n
e:
	return H
c:
	H = 20198636
	goto e
q:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if ah&16 != 0 {
		goto r
	}
	ai = Fn4136(m)
	a = m.M
	g = -1
s:
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = g + x
	if uint32(b) < 536870912 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	al = Fn1132(m, ak)
	a = m.M
	return al
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if S != 0 {
		goto d
	}
	i = 0
	n = Fn3073(m, l1, i, i)
	a = m.M
	if n < 2 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = n + -1
	c = o + p
	T = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if T < 1 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == U {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn4116(m, V, 16811542)
	a = m.M
	e = -1
a:
	if e == -1 {
		H = i
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	af = Fn3073(m, l1, ae+o<<2, p)
	a = m.M
	goto c
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if R == 0 {
		goto q
	}
	goto d
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if W < c {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c+16 <= X {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Y != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
		e = 0
		goto a
	}
g:
	if c == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2365(m, Z)
		a = m.M
		q = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = q
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		e = q
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = 4
	s = *(*int32)(unsafe.Add(a, uint32(aa+r)))
	t = 7
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if t < ab {
		goto u
	}
	u = 3
v:
	j = c>>(uint(r)%32) + c + u
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(s)*base.I64_extend_i32_u(j))>>32)) != 0 {
		goto h
	}
	v = j * s
	if v < 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	w = Fn2364(m, ac, v)
	a = m.M
	if w != 0 {
		goto w
	}
h:
	ad = Fn4137(m)
	a = m.M
	e = -1
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = j
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = w
	e = 0
	goto a
u:
	u = t
	goto v
t:
	am = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if am < 1 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == an {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn4116(m, ao, 16811542)
	a = m.M
	f = -1
b:
	if f != -1 {
		goto x
	}
	return 0
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g = aj
	goto s
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	F = ax + x<<2
	G = 0
	if F == G {
		goto y
	}
	if -1 < g {
		goto z
	}
y:
	Fn4147(m, 16960939, 2558)
	a = m.M
A:
	goto c
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ap < b {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b+16 <= aq {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ar != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
		f = 0
		goto b
	}
j:
	if b == 0 {
		as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2365(m, as)
		a = m.M
		y = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = y
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		f = y
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	z = 4
	A = *(*int32)(unsafe.Add(a, uint32(at+z)))
	B = 7
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B < au {
		goto B
	}
	C = 3
C:
	k = b>>(uint(z)%32) + b + C
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(A)*base.I64_extend_i32_u(k))>>32)) != 0 {
		goto k
	}
	D = k * A
	if D < 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	E = Fn2364(m, av, D)
	a = m.M
	if E != 0 {
		goto D
	}
k:
	aw = Fn4137(m)
	a = m.M
	f = -1
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = E
	f = 0
	goto b
B:
	C = B
	goto C
z:
	ay = Fn3062(m, l1, F, g, G)
	a = m.M
	goto A
}
func Fn5569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, ak, b, B, al, n, C, am, an, ao, ap, aq, ar, D, as, E int32
	var at, au, av, aw, ax, ay, o, p, az, aA, F, f, G, H, I, J int32
	var K, w, L, aB, N, aC, j, aD, aE, d, O, P, e, aF, q, r int32
	var aG, aH, l, aI, Q, s, R, S, k, aJ, T, U, x, y, V, c int32
	var W, X, aK, t, u, aL, aM, Y, Z, aa, z, ab, ac, g, aN, aO int32
	var aP, aQ, ad, ae, af, ag, A, ah, aR, ai, aS, v, aj, h int32
	_, _, _ = ax, aI, aJ
	i = 0
	ak = m.G0
	b = ak - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	B = 16
	al = m.G0
	n = al - B
	m.G0 = n
	if l1 == i {
		goto d
	}
	C = 4
	am = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&C == 0 {
		goto d
	}
	if l2 == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+84)))
	if ap&536870912 == 0 {
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b + B
	aq = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ar = Fn4235(m, l1+16, aq, l2, 0, 16934853, 20438656, n+12)
	a = m.M
	D = ar
h:
	m.G0 = n + 16
	if D == 0 {
		h = i
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if at&16 != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[21]))
	ax = Fn4103(m, aw, 16847918, b)
	a = m.M
	h = av
a:
	m.G0 = b + 48
	return h
d:
	Fn4147(m, 16961155, 1435)
	a = m.M
	D = 0
	goto h
i:
	ay = 0
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128])))
	if p == ay {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129]))) = aA + -1
	Fn2197(m, p)
	a = m.M
	f = p
k:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	w = f + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = w
	L = f + -4
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | aB&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = G
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = G
	N = H + 3824
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = w
	j = f
l:
	if j == 0 {
		h = i
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = Fn5570(m, l0, j, aD, aE, b+36)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
e:
	if d == 0 {
		h = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 1029 < uint32(e+5) {
		goto m
	}
	c = e<<4 + 20252432
b:
	if c != 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		h = i
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		h = i
		goto a
	}
	Fn2144(m, d)
	a = m.M
	h = i
	goto a
j:
	F = Fn4220(m, 20190240)
	a = m.M
	if F != 0 {
		f = F
		goto k
	}
	Fn1777(m, 20193444)
	a = m.M
	j = 0
	goto l
n:
	aK = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	if u == aK {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29]))) = aM + -1
	Fn2197(m, u)
	a = m.M
	g = u
p:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = c
	*(*int32)(unsafe.Add(a, uint32(g+16))) = d
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	aN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+85))))
	if aO&64 != 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+85))))
	if aQ&64 == 0 {
		v = g
		goto c
	}
q:
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+3836)))
	af = ae + 4
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	A = g + -8
	*(*int32)(unsafe.Add(a, uint32(ag))) = A
	ah = g + -4
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag | aR&3
	ai = ad + 3824
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	aj = g
r:
	h = aj
	goto a
m:
	if 2147483646 < uint32(e+1073741823) {
		goto s
	}
	aF = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	if r == aF {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[24]))) = aH + -1
	Fn2197(m, r)
	a = m.M
	s = r
u:
	R = e >> 31
	*(*int32)(unsafe.Add(a, uint32(s+12))) = e ^ R - R
	S = 8
	*(*int32)(unsafe.Add(a, uint32(s+S))) = int32(uint32(e)>>30)&2 | S
	c = s
	goto b
s:
	k = Fn2372(m, 20)
	a = m.M
	if k != 0 {
		goto v
	}
	aJ = Fn4137(m)
	a = m.M
	c = 0
	goto b
t:
	l = Fn2372(m, 16)
	a = m.M
	if l == 0 {
		aI = Fn4137(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20189268
	Q = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = Q + 1
w:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	s = l
	goto u
v:
	T = e >> 31
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20189268
	U = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = U + 1
x:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = int32(uint32(e)>>30)&2 | 16
	x = k + 12
	y = e ^ T - T
y:
	*(*int32)(unsafe.Add(a, uint32(x))) = y & 1073741823
	V = int32(uint32(y) >> 30)
	if V != 0 {
		x = x + 4
		y = V
		goto y
	}
	c = k
	goto b
c:
	aj = v
	goto r
o:
	Y = Fn4222(m, 20216096, 2)
	a = m.M
	if Y != 0 {
		g = Y
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	z = 0
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		v = z
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		v = z
		goto c
	}
	Fn2144(m, c)
	a = m.M
	v = z
	goto c
}
func Fn5766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, e, o, E, F, G, H, p, I, J, K, q, f, b, L, N int32
	var O, r, d, P, Q, h, s, i, t, j, R, u, v, S, k, l int32
	var w, T, x, U, y, z, V, W, g, n, X, Y, A, Z, B, aa int32
	var C, ab, ac, ad, ae, c int32
	D = m.G0
	e = D - 2496
	m.G0 = e
	o = 4
	E = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if F&o != 0 {
		goto f
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, H, 16924681)
	a = m.M
	c = G
a:
	m.G0 = e + 2496
	return c
f:
	p = 4
	I = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&p != 0 {
		goto g
	}
	Fn4147(m, 16960884, 96)
	a = m.M
	q = -1
h:
	if q != 625 {
		goto i
	}
	f = 0
j:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+f)))
	if b != 0 {
		goto k
	}
	Fn4147(m, 16960771, 763)
	a = m.M
b:
	k = -1
d:
	l = k
l:
	if l != -1 {
		goto e
	}
	w = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if x == w {
		y = w
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = U
m:
	if y == 0 {
		goto e
	}
	c = 0
	goto a
i:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ae, 16907530)
	a = m.M
	c = ad
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	q = K
	goto h
n:
	V = *(*int32)(unsafe.Add(a, uint32(l1+2512)))
	W = m.G0
	g = W - 16
	m.G0 = g
	n = Fn1653(m, V, g+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if X == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, Y, 16900847)
	a = m.M
o:
	m.G0 = g + 16
	if n != -1 {
		goto p
	}
	A = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if B == A {
		C = A
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = aa
q:
	if C == 0 {
		goto c
	}
	c = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(e+f))) = l
	z = f + 4
	if z != 2496 {
		f = z
		goto j
	}
	goto n
k:
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&1 == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[21]))
		Fn4116(m, O, 16951298)
		a = m.M
		goto b
	}
	r = 8
	d = *(*int32)(unsafe.Add(a, uint32(b+r)))
	if !(uint32(r) < uint32(d&-5)) {
		P = *(*int32)(unsafe.Add(a, uint32(b+12)))
		l = P * (1 - d&3)
		goto l
	}
	if d&3 == 2 {
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, Q, 16791257)
		a = m.M
		goto b
	}
	h = int32(uint32(d) >> 3)
	s = *(*int32)(unsafe.Add(a, uint32(b+h<<2+8)))
	if uint32(d) < 16 {
		k = s
		goto d
	}
	i = h<<2 + b + 4
	t = h + -1
	j = s
r:
	if 3 < uint32(j) {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	u = R | j<<30
	v = t + -1
	if 0 < v {
		i = i + -4
		t = v
		j = u
		goto r
	}
	k = u
	goto d
s:
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, S, 16900796)
	a = m.M
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	base.MemoryCopy(m, l0+12, e, int32(2496))
	c = 20198636
	goto a
c:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ac, 16914407)
	a = m.M
	c = ab
	goto a
p:
	if uint32(n) < 625 {
		goto t
	}
	goto c
	goto c
}
func Fn5862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, c, H, I, J, j, K, k, L, l, n, b, N, O, P, d int32
	var Q, o, p, q, r, R, g, h, s, S, e, t, u, T, v, f int32
	var w, x, y, U, z, V, A, B, C, W, X, D, Y, E, Z, aa int32
	var ab, ac, F, ad, i int32
	_ = ad
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&1 != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	j = *(*int32)(unsafe.Add(a, uint32(J+48)))
	if j != 0 {
		goto j
	}
	k = 0
k:
	if k != 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, L, 16870139)
	a = m.M
c:
	B = -1
	C = 0
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if D == C {
		E = C
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = Y
m:
	Z = Fn4118(m, E, W)
	a = m.M
	if Z == 0 {
		i = B
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	F = 32 - ab<<3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(base.Ui32(int32(2147483647)) >> (uint(F) % 32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(-2147483648) >> (uint(F) % 32)
	ad = Fn4103(m, aa, 16942763, c)
	a = m.M
	i = B
d:
	m.G0 = c + 16
	return i
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	i = 0
	goto d
b:
	if b != 0 {
		goto n
	}
	Fn4147(m, 16960771, 714)
	a = m.M
f:
	v = -1
o:
	f = v
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	if f != -1 {
		goto e
	}
	y = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if z == y {
		A = y
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = V
p:
	if A == 0 {
		goto e
	}
	goto c
l:
	n = Fn507(m, l2)
	a = m.M
	if n == 0 {
		goto c
	}
	b = n
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		b = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 1
	b = l2
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(j+132)))
	k = base.B2i32(K != 0)
	goto k
n:
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&1 == 0 {
		P = *(*int32)(unsafe.Add(a, _consts[21]))
		Fn4116(m, P, 16951298)
		a = m.M
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(d)) {
		Q = *(*int32)(unsafe.Add(a, uint32(b+12)))
		f = Q * (1 - d&3)
		goto g
	}
	o = 3
	p = int32(uint32(d) >> (uint(o) % 32))
	q = d & o
	r = p<<2 + b
	R = *(*int32)(unsafe.Add(a, uint32(r+8)))
	g = R
	h = r + 4
	s = p + -1
q:
	if 3 < uint32(g) {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	e = S | g<<30
	t = s + -1
	if 0 < t {
		g = e
		h = h + -4
		s = t
		goto q
	}
	if e < 0 {
		goto r
	}
	f = e * (1 - q)
	goto g
a:
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, T, 16803312)
	a = m.M
	goto f
r:
	if uint32(q) < 2 {
		goto a
	}
	u = -2147483648
	if e == u {
		v = u
		goto o
	}
	goto a
	goto a
}
func Fn5864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, d, E, F, G, j, H, k, I, l, n, b, J, K, L, o int32
	var e, N, O, f, p, g, q, h, P, Q, r, s, t, c, u, v int32
	var w, R, x, S, y, z, T, U, A, V, B, W, X, Y, Z, C int32
	var aa, i int32
	_ = aa
	D = m.G0
	d = D - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if F&1 != 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	j = *(*int32)(unsafe.Add(a, uint32(G+48)))
	if j != 0 {
		goto i
	}
	k = 0
j:
	if k != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, I, 16870139)
	a = m.M
c:
	z = 0
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if A == z {
		B = z
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = V
l:
	W = Fn4118(m, B, T)
	a = m.M
	if W != 0 {
		goto m
	}
	i = -1
d:
	m.G0 = d + 16
	return i
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	i = 0
	goto d
b:
	if b != 0 {
		goto n
	}
	Fn4147(m, 16960771, 816)
	a = m.M
	c = -1
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto f
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	if c != -1 {
		goto e
	}
	w = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(R+88)))
	if x == w {
		y = w
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = S
o:
	if y == 0 {
		goto e
	}
	goto c
k:
	n = Fn507(m, l2)
	a = m.M
	if n == 0 {
		goto c
	}
	b = n
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		b = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 1
	b = l2
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(j+132)))
	k = base.B2i32(H != 0)
	goto j
n:
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&1 == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[21]))
		Fn4116(m, L, 16951298)
		a = m.M
		c = -1
		goto a
	}
	o = 8
	e = *(*int32)(unsafe.Add(a, uint32(b+o)))
	if !(uint32(o) < uint32(e&-5)) {
		N = *(*int32)(unsafe.Add(a, uint32(b+12)))
		c = N * (1 - e&3)
		goto a
	}
	if e&3 == 2 {
		O = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, O, 16803357)
		a = m.M
		c = -1
		goto a
	}
	f = int32(uint32(e) >> 3)
	p = *(*int32)(unsafe.Add(a, uint32(b+f<<2+8)))
	if uint32(e) < 16 {
		t = p
		goto g
	}
	g = f<<2 + b + 4
	q = f + -1
	h = p
p:
	if uint32(h) < 4 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, P, 16803430)
	a = m.M
	c = -1
	goto a
g:
	c = t
	goto a
r:
	t = r
	goto g
q:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = Q | h<<30
	s = q + -1
	if 0 < s {
		g = g + -4
		q = s
		h = r
		goto p
	}
	goto r
m:
	X = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	C = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(C) >> (uint(32-Y<<3) % 32))
	aa = Fn4103(m, X, 16786814, d)
	a = m.M
	i = C
	goto d
}
func Fn5866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, H, i, I, j, J, k, l, b, K, e, L, N int32
	var n, o, c, p, O, q, g, P, r, s, t, u, v, w, Q, x int32
	var R, y, z, A, S, T, B, U, C, V, W, X, Y, h int32
	var Z, D, f int64
	_ = Y
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&1 != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	i = *(*int32)(unsafe.Add(a, uint32(H+48)))
	if i != 0 {
		goto j
	}
	j = 0
k:
	if j != 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, J, 16870139)
	a = m.M
c:
	z = -1
	A = 0
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if B == A {
		C = A
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = U
m:
	V = Fn4118(m, C, S)
	a = m.M
	if V == 0 {
		h = z
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	Y = Fn4103(m, W, 16945403, d)
	a = m.M
	h = z
d:
	m.G0 = d + 32
	return h
e:
	*(*int64)(unsafe.Add(a, uint32(l1))) = f
	h = 0
	goto d
a:
	K = m.G0
	e = K - 16
	m.G0 = e
	if b != 0 {
		goto n
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	f = -1
f:
	m.G0 = e + 16
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	if f != -1 {
		goto e
	}
	w = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if x == w {
		y = w
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = R
o:
	if y == 0 {
		goto e
	}
	goto c
l:
	l = Fn507(m, l2)
	a = m.M
	if l == 0 {
		goto c
	}
	b = l
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k {
		b = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
	b = l2
	goto a
j:
	I = *(*int32)(unsafe.Add(a, uint32(i+132)))
	j = base.B2i32(I != 0)
	goto k
n:
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+84)))
	n = N & 16777216
	if n != 0 {
		c = b
		goto h
	}
	o = Fn507(m, b)
	a = m.M
	if o != 0 {
		c = o
		goto h
	}
	f = -1
	goto f
h:
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(p) {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_s(O * (1 - p&3))
	r = 0
q:
	if n != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	Z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if r != 0 {
		goto r
	}
	D = Z
s:
	f = D
	goto f
p:
	q = 8
	g = 1
	P = Fn1664(m, c, e+q, q, g, g, g)
	a = m.M
	r = int32(uint32(P) >> 31)
	goto q
r:
	D = -1
	goto s
}
func Fn5958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, d, h, w, o, x, p, q, i, y, z, A, r, B, C, j int32
	var D, e, k, E, F, G, H, f, l, I, J, g, K, s, c, t int32
	var b int32
	var n, u float64
	_, _ = C, G
	v = m.G0
	d = v - 16
	m.G0 = d
	n = Fn1341(m, l0)
	a = m.M
	if base.F64_ne(n, float64(-1)) != 0 {
		goto e
	}
	h = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if o == h {
		p = h
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = x
f:
	if p != 0 {
		b = h
		goto a
	}
e:
	q = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = q
	u = m.T0[l1].(func(*base.Module, float64) float64)(m, n)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[32]))
	if i == q {
		goto c
	}
	if i == 68 {
		goto g
	}
	if i != 18 {
		goto h
	}
	if l2 != 0 {
		goto b
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, z, 16862517)
	a = m.M
	b = y
a:
	m.G0 = d + 16
	return b
c:
	H = 0
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	if l == H {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132]))) = J + -1
	c = l
d:
	Fn2197(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+8))) = u
	t = c
j:
	b = t
	goto a
b:
	j = 0
	if l2 == j {
		b = j
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[32]))
	if D != 18 {
		b = j
		goto a
	}
	e = 0
	k = Fn5197(m, n, 114, e, 2, e)
	a = m.M
	if k == e {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = Fn4103(m, F, l2, d)
	a = m.M
	Fn2365(m, k)
	a = m.M
	b = E
	goto a
h:
	r = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = Fn4139(m, B, r, r)
	a = m.M
	goto b
g:
	if base.F64_lt(base.F64_abs(u), float64(1.5)) != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, A, 16862776)
	a = m.M
	goto b
i:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		K = Fn4137(m)
		a = m.M
		t = K
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20182860
	s = *(*int32)(unsafe.Add(a, _consts[131]))
	if 1073741823 < s {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = s + 1
	c = g
	goto d
}
func Fn6097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, ac, w, ad, ae, x, e, y, s, z, A, af, ag, B, C int32
	var i, D, ah, f, E, t, F, G, ai, aj, H, I, j, J, ak, b int32
	var K, o, al, L, N, O, P, Q, am, R, an, d, u, S, ao, T int32
	var ap, U, v, g, p, c, h, l, q, aq, ar, r, as, V, W, n int32
	var k, at, X, Y, Z int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	_, _, _, _ = ao, ar, as, at
	if l3 != 0 {
		goto j
	}
	if l4 == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if aa == 0 {
		goto a
	}
j:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, ac, 16805622)
	a = m.M
	return ab
a:
	w = 4
	ad = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	x = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	e = *(*int32)(unsafe.Add(a, uint32(x+w)))
	if ad != e {
		goto k
	}
	y = 0
	s = *(*int32)(unsafe.Add(a, uint32(e+84)))
	z = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if s&4 == y {
		C = z
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+444)))
	af = *(*int32)(unsafe.Add(a, uint32(A+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(A+12)))
	B = af + ag
	C = z + B<<2 + (B+3)&-4 + 4
l:
	i = Fn4221(m, C, (int32(uint32(s)>>14)&1+base.B2i32(s&24 != y))<<3)
	a = m.M
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = e
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
m:
	Fn2197(m, i)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if ah&4 == 0 {
		goto b
	}
	Fn1893(m, i, e)
	a = m.M
b:
	if i != 0 {
		b = i
		goto c
	}
	return 0
c:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(K)
	o = b + -8
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if al == K {
		goto n
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	E = 0
	t = *(*int32)(unsafe.Add(a, uint32(f+84)))
	F = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if t&4 == E {
		I = F
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(f+444)))
	ai = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(G+12)))
	H = ai + aj
	I = F + H<<2 + (H+3)&-4 + 4
o:
	j = Fn4221(m, I, (int32(uint32(t)>>14)&1+base.B2i32(t&24 != E))<<3)
	a = m.M
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
p:
	Fn2197(m, j)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if ak&4 == 0 {
		goto d
	}
	Fn1893(m, j, f)
	a = m.M
d:
	if j != 0 {
		b = j
		goto c
	}
	return 0
q:
	d = l0 + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if u != 0 {
		goto r
	}
	S = 1
s:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(S)
	if u != 0 {
		ao = Fn4595(m, d, -1, 1)
		a = m.M
	}
	T = 12
	ap = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	*(*int32)(unsafe.Add(a, uint32(b+T))) = ap
	U = 16
	v = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	au = *(*int64)(unsafe.Add(a, uint32(v)+8))
	g = *(*int32)(unsafe.Add(a, uint32(v)+4))
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	c = Fn12727(m, 64, 1)
	a = m.M
	if c == 0 {
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aC
	h = Fn12727(m, 8, 4)
	a = m.M
	if h == 0 {
		goto f
	}
	aD = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aG
	l = Fn12722(m, 16)
	a = m.M
	if l == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	q = l
u:
	*(*int32)(unsafe.Add(a, uint32(b+U))) = q
	if q == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[1]))
		ar = Fn1132(m, aq)
		a = m.M
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	as = base.B2i32(r == 1)
	if r == 1 {
		goto v
	}
	V = r
w:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(V)
	if r == 1 {
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if W&1 == 0 {
		goto h
	}
	n = W
x:
	if n&2 == 0 {
		goto y
	}
	Fn4674(m, d, 1904, d)
	a = m.M
g:
	if q == 0 {
		goto z
	}
	return b
n:
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	Q = b + -4
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | am&3
	R = L + 3824
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	goto q
r:
	S = u
	goto s
e:
	q = 0
	goto u
f:
	Fn12725(m, c)
	a = m.M
	goto e
t:
	Fn12725(m, h)
	a = m.M
	goto f
v:
	V = 0
	goto w
h:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto h
y:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	at = base.B2i32(k == n&255)
	if k == n&255 {
		goto B
	}
	X = k
C:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(X)
	if k == n&255 {
		goto g
	}
	if k&1 != 0 {
		n = k
		goto x
	}
	goto A
B:
	X = 0
	goto C
z:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	return 0
}
func Fn6159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, c, n, d, o, e, p, q, r, s, t, u, v int32
	var f, w, g, x, h, y, z, A, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&16 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, k, 16904423)
	a = m.M
b:
	b = -1
c:
	return b
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l+80)))
	if c != 0 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[21]))
		Fn4116(m, o, 16951514)
		a = m.M
		goto b
	}
	e = -1
	p = Fn516(m, l0, l1, 0)
	a = m.M
	if p == e {
		b = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if q < 2 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn4116(m, r, 16887575)
	a = m.M
	Fn515(m, l1)
	a = m.M
	return -1
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(n != 0)
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&16 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, u, 16904423)
	a = m.M
a:
	Fn515(m, l1)
	a = m.M
	goto b
h:
	v = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	f = *(*int32)(unsafe.Add(a, uint32(v+80)))
	if f != 0 {
		goto i
	}
	g = 0
j:
	if g == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[21]))
		Fn4116(m, x, 16951514)
		a = m.M
		goto a
	}
	h = 0
	y = Fn516(m, l2, l3, h)
	a = m.M
	if y == -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	if z < 2 {
		b = h
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn4116(m, A, 16887575)
	a = m.M
	Fn515(m, l3)
	a = m.M
	goto a
i:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = base.B2i32(w != 0)
	goto j
}
func Fn6257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, f, g, h, i, s, j, k, t, l, u, n, d, e, v int32
	var o, c, p, q, w, x int32
	if l1 == 0 {
		r = *(*int32)(unsafe.Add(a, _consts[135]))
		Fn4116(m, r, 16912885)
		a = m.M
		return -1
	}
	b = l2 - 20453904
	if b != 96 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if f == 0 {
		goto a
	}
	g = l0 + 40
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	s = Fn6206(m, l0, f, h)
	a = m.M
	if i <= s {
		goto a
	}
	return -1
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	o = v + b>>3
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	m.T0[x].(func(*base.Module, int32, int32))(m, w, e)
	a = m.M
	return 0
f:
	l = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if u != 0 {
		goto g
	}
	n = l
h:
	d = l
	e = n
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	d = l1
	e = t
	goto b
a:
	if l1 == 20198636 {
		goto f
	}
	goto d
e:
	if l1 != 20198636 {
		goto d
	}
	j = 0
	d = j
	e = j
	goto b
g:
	n = 2864
	goto h
}
func Fn6972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, n, b, o, p, e, q, r, c, s, t, u, f, d, v int32
	var y, g, h, i, z, w, A, B, j, x int32
	k = l0 + -1
	l = 146097
	n = base.I32_div_s(k, l)
	b = k - n*l
	o = 36524
	p = base.I32_div_s(b, o)
	e = b - p*o
	q = 1461
	r = base.I32_div_s(e, q)
	c = e - r*q
	s = base.I32_div_s(base.I32_extend16_s(c), int32(365))
	t = base.I32_extend16_s(s) + (r<<2 + (p*100 + n*400))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	if c == 1460 {
		goto c
	}
	if b != 146096 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	*(*int32)(unsafe.Add(a, uint32(l3))) = 31
	return
d:
	u = 365
	f = base.I32_extend16_s(c - s*u)
	d = (f + 50) >> 5
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 2
	y = *(*int32)(unsafe.Add(a, uint32(d<<(uint(v)%32))+uint32(_consts[136])))
	g = y + base.B2i32(v < d)&base.B2i32(uint32(c+-1095) < uint32(u))&(base.B2i32(e < 35064)|base.B2i32(uint32(b+-109572) < 36524))
	if g <= f {
		x = g
		goto e
	}
	h = d + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if h != 2 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i&3 != 0 {
		goto a
	}
	z = base.I32_rem_u_s(i, int32(400))
	w = 29
	A = base.I32_rem_u_s(i, int32(100))
	if A != 0 {
		j = w
		goto b
	}
	if z == 0 {
		j = w
		goto b
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[137])))
	j = B
b:
	x = g - j
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f - x + 1
	return
}
func Fn6999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, e, u, v, f, g, w, x, y, h, z, U, A, i, j, B int32
	var k, C, l, n, D, E, F, o, G, V, H, p, q, I, r, J int32
	var K, c, L, s, N, b, O, P, Q, R, S, T, d int32
	t = 20475824
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == t {
		k = t
		goto f
	}
	u = 20199428
	v = 20475824
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto g
	}
	g = e
h:
	if g != v {
		goto i
	}
	j = 1
d:
	if j == 0 {
		d = u
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B == 20477916 {
		d = u
		goto a
	}
	k = B
f:
	C = 20477916
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto j
	}
	n = k
k:
	if n != C {
		goto l
	}
	q = 1
e:
	if q != 0 {
		d = 20199428
		goto a
	}
	I = 13
	r = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	J = 16
	K = -16711936
	c = 8
	L = int32(uint32((r^base.I32_rotr(r, J))&K)>>(uint(c)%32)) ^ base.I32_rotr(r, c)
	s = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	N = int32(uint32((s^base.I32_rotr(s, J))&K)>>(uint(c)%32)) ^ base.I32_rotr(s, c)
	b = base.B2i32(uint32(N) < uint32(L)) - base.B2i32(uint32(L) < uint32(N))
	switch l2 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	}
	if b < 0 {
		goto r
	}
	Q = 20150632
s:
	return Q
a:
	return d
b:
	j = i
	goto d
g:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if y < 1 {
		i = x
		goto b
	}
	h = f + 16
	z = y
t:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if U == v {
		goto u
	}
	A = z + -1
	if A == 0 {
		i = x
		goto b
	}
	h = h + 4
	z = A
	goto t
v:
	i = 0
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if w != 0 {
		g = w
		goto h
	}
	goto v
u:
	j = 1
	goto d
c:
	q = p
	goto e
j:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if F < 1 {
		p = E
		goto c
	}
	o = l + 16
	G = F
w:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if V == C {
		goto x
	}
	H = G + -1
	if H == 0 {
		p = E
		goto c
	}
	o = o + 4
	G = H
	goto w
y:
	p = 0
	goto c
l:
	D = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if D != 0 {
		n = D
		goto k
	}
	goto y
x:
	q = 1
	goto e
q:
	if -1 < b {
		goto z
	}
	T = 20150632
A:
	d = T
	goto a
m:
	if b < 1 {
		goto B
	}
	S = 20150632
C:
	return S
p:
	if 0 < b {
		goto D
	}
	R = 20150632
E:
	return R
o:
	if b != 0 {
		goto F
	}
	P = 20150632
G:
	return P
n:
	if b != 0 {
		goto H
	}
	O = 20150616
I:
	return O
H:
	O = 20150632
	goto I
F:
	P = 20150616
	goto G
r:
	Q = 20150616
	goto s
D:
	R = 20150616
	goto E
B:
	S = 20150616
	goto C
z:
	T = 20150616
	goto A
}
func Fn7081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, e, l, f, g, n, o, p, h, q, w, r, i, j, x int32
	var y, z, A, B, C, D, s, E, c, k, t, u, d int32
	var F int64
	_ = B
	v = m.G0
	b = v - 16
	m.G0 = b
	if l2 == 20198636 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if e == 20474464 {
		goto b
	}
	l = 20474464
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto e
	}
	g = e
f:
	if g != l {
		goto g
	}
	j = 1
d:
	if j != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	y = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	B = Fn4103(m, A, 17046881, b)
	a = m.M
	d = z
a:
	m.G0 = b + 16
	return d
b:
	C = Fn4867(m, l1, b+8, b+4, 1000000, 2)
	a = m.M
	if C != -1 {
		goto h
	}
	d = 0
	goto a
c:
	j = i
	goto d
e:
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if p < 1 {
		i = o
		goto c
	}
	h = f + 16
	q = p
i:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w == l {
		goto j
	}
	r = q + -1
	if r == 0 {
		i = o
		goto c
	}
	h = h + 4
	q = r
	goto i
k:
	i = 0
	goto c
g:
	n = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if n != 0 {
		g = n
		goto f
	}
	goto k
j:
	j = 1
	goto d
h:
	D = base.B2i32(l2 == 20198636)
	if l2 == 20198636 {
		goto l
	}
	s = 3518
m:
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = Fn7078(m, l0, s, F, E, l2)
	a = m.M
	if D == 0 {
		goto n
	}
	d = c
	goto a
l:
	s = 3517
	goto m
n:
	if c == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	k = Fn873(m, 20290480, b+8, -2147483646, 0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		d = k
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		d = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = k
	goto a
}
func Fn7103(m *base.Module, l0 int64) int64 {
	a := m.M
	var i, s, b, j, t, e, u, v, w, x, k, f, l, y, z, A int32
	var B, n, c, o, C, D, d, g, p, E, F int32
	var q, G, H, I, r, h int64
	_, _ = x, z
	i = 0
	s = m.G0
	b = s - 64
	m.G0 = b
	q = -1
	j = 16
	t = m.G0
	e = t - j
	m.G0 = e
	*(*int32)(unsafe.Add(a, _consts[32])) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l0 + -62135683200
	u = Fn12523(m, e+8, b+j)
	a = m.M
	if u != 0 {
		k = i
	} else {
		v = *(*int32)(unsafe.Add(a, _consts[32]))
		if v != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[32])) = 28
		}
		w = *(*int32)(unsafe.Add(a, _consts[33]))
		x = Fn4141(m, w)
		a = m.M
		k = -1
	}
	m.G0 = e + 16
	if k != 0 {
		h = q
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)+36))
		l = f + 1900
		if 4294957296 < uint32(f+-8100) {
			G = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
			H = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
			I = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
			A = *(*int32)(unsafe.Add(a, uint32(b)+28))
			B = *(*int32)(unsafe.Add(a, uint32(b)+32))
			n = B + 1
			c = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[136])))
			if n < 3 {
				d = c
			} else {
				if f&3 != 0 {
					d = c
				} else {
					o = l & 65535
					C = base.I32_rem_u_s(o, int32(100))
					if C == 0 {
						D = base.I32_rem_u_s(o, int32(400))
						if D != 0 {
							d = c
						} else {
							d = c + 1
						}
					} else {
						d = c + 1
					}
				}
			}
			g = f + 1899
			p = g & 65535
			E = base.I32_div_u_s(p, int32(100))
			F = base.I32_div_u_s(p, int32(400))
			r = 60
			h = ((base.I64_extend_i32_s(g*365+A+int32(uint32(g)>>2)-E+F+d)*24+I)*r+H)*r + G
		} else {
			*(*int64)(unsafe.Add(a, uint32(b))) = 42945377992705
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
			y = *(*int32)(unsafe.Add(a, _consts[3]))
			z = Fn4103(m, y, 16956848, b)
			a = m.M
			h = q
		}
	}
	m.G0 = b + 64
	return h
}
func Fn7202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, h, i, u, v, j, k, l, n, o, p, w, c, e, x, q int32
	var f, b, g, r, s, d int32
	t = Fn7221(m, l0, 0-l1)
	a = m.M
	if t != 0 {
		d = -1
	} else {
		h = l0 + 8
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		if i != 0 {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = j
			k = l0 + 20
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			n = 1
			o = l + n
			*(*int32)(unsafe.Add(a, uint32(k))) = o
			p = l0 + 28
			w = *(*int32)(unsafe.Add(a, uint32(p)))
			*(*int32)(unsafe.Add(a, uint32(p))) = w + n
			c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
			e = *(*int32)(unsafe.Add(a, uint32(c+l<<2+4)))
			if o != 64 {
				b = e
			} else {
				if j == 0 {
					*(*int64)(unsafe.Add(a, uint32(l0+20))) = 133143986208
					b = e
				} else {
					x = *(*int32)(unsafe.Add(a, uint32(c+260)))
					q = l0 + 36
					f = *(*int32)(unsafe.Add(a, uint32(q)))
					if 15 < f {
						Fn2365(m, c)
						a = m.M
					} else {
						*(*int32)(unsafe.Add(a, uint32(q))) = f + 1
						*(*int32)(unsafe.Add(a, uint32(l0+f<<2+40))) = c
					}
					*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
					*(*int32)(unsafe.Add(a, uint32(l0+12))) = x
					b = e
				}
			}
		} else {
			u = 0
			v = *(*int32)(unsafe.Add(a, _consts[138]))
			Fn4116(m, v, 16909296)
			a = m.M
			b = u
		}
		g = Fn7221(m, l0, l1)
		a = m.M
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < r {
			d = g
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			if s != 0 {
				d = g
			} else {
				Fn2144(m, b)
				a = m.M
				d = g
			}
		}
	}
	return d
}
func Fn7226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, N, O, P, i, d, j, b, p, q, r, s, t, Q, R int32
	var S, u, T, v, w, x, e, y, U, z, A, V, W, B, C, D int32
	var E, F, G, X, f, k, Y, H, l, c, n, I, J, g, K, Z int32
	var aa, L int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 1 <= h {
		goto f
	}
	e = 0
g:
	if e == h {
		goto c
	}
	y = 0
	U = Fn7221(m, l0, y-e)
	a = m.M
	if U != 0 {
		g = -1
		goto a
	}
	z = l0 + 8
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		goto h
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[138]))
	Fn4116(m, W, 16909296)
	a = m.M
	c = V
b:
	n = Fn7221(m, l0, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		g = n
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		g = n
		goto a
	}
	Fn2144(m, c)
	a = m.M
	g = n
a:
	if g == -1 {
		goto i
	}
	K = 20198636
j:
	return K
d:
	return L
c:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aa, 16909402)
	a = m.M
	L = Z
	goto d
f:
	o = l0 + 28
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = 0
	d = O
	j = P
k:
	b = *(*int32)(unsafe.Add(a, uint32(d+j<<2+4)))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
l:
	q = Fn2162(m, b, l1, 2)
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
	Fn2144(m, b)
	a = m.M
e:
	t = 0
	if q < t {
		L = t
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if N != Q {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[138]))
		Fn4116(m, S, 16885447)
		a = m.M
		return R
	}
	if q != 0 {
		e = i
		goto g
	}
	u = j + 1
	if u != 64 {
		v = d
		w = u
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+260)))
	v = T
	w = 0
m:
	x = i + 1
	if h != x {
		i = x
		d = v
		j = w
		goto k
	}
	goto c
h:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = B
	C = l0 + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = 1
	F = D + E
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	G = l0 + 28
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = X + E
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = *(*int32)(unsafe.Add(a, uint32(f+D<<2+4)))
	if F != 64 {
		c = k
		goto b
	}
	if B == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f+260)))
	H = l0 + 36
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	if 15 < l {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0+l<<2+40))) = f
p:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = Y
	c = k
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 133143986208
	c = k
	goto b
o:
	Fn2365(m, f)
	a = m.M
	goto p
i:
	K = y
	goto j
}
func Fn7280(m *base.Module, l0 int32) {
	a := m.M
	var F, G, b, H, j, I, J, k, K, l, d, n, o, L, N, h int32
	var p, q, r, O, s, e, t, u, P, v, Q, w, f, x, y, c int32
	var R, z, i, A, B, S, T, C, g, D, E int32
	F = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	j = H + 88
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	J = Fn2158(m, l0, 20286236, b+8)
	a = m.M
	if 0 < J {
		L = *(*int32)(unsafe.Add(a, uint32(b)+8))
		N = Fn2163(m, L)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		p = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = q
			if q != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
		switch N + 1 {
		case 0:
			r = 0
			O = *(*int32)(unsafe.Add(a, _consts[1]))
			s = O + 88
			e = *(*int32)(unsafe.Add(a, uint32(s)))
			*(*int32)(unsafe.Add(a, uint32(s))) = r
			if e == r {
			} else {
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
		case 1:
			P = Fn2171(m, l0, 20282720, 20150616)
			a = m.M
			if P == 0 {
			} else {
				v = 0
				Q = *(*int32)(unsafe.Add(a, _consts[1]))
				w = Q + 88
				f = *(*int32)(unsafe.Add(a, uint32(w)))
				*(*int32)(unsafe.Add(a, uint32(w))) = v
				if f == v {
				} else {
					x = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < x {
					} else {
						y = x + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = y
						if y != 0 {
						} else {
							Fn2144(m, f)
							a = m.M
						}
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
			c = Fn873(m, 20286208, b+12, -2147483647, 0)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
			if c != 0 {
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < A {
				} else {
					B = A + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = B
					if B != 0 {
					} else {
						Fn2144(m, c)
						a = m.M
					}
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(b))) = l0
				R = m.G0
				z = 16
				i = R - z
				m.G0 = i
				*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
				Fn4120(m, 16983010, b, 0)
				a = m.M
				m.G0 = i + z
			}
		default:
		}
	} else {
		k = 0
		K = *(*int32)(unsafe.Add(a, _consts[1]))
		l = K + 88
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = k
		if d == k {
		} else {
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
		}
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	C = T + 88
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = I
	if g == S {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = E
			if E != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return
}
func Fn7377(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, b, T, l, U, V, w, W, x, X, y, Y, z, i, A, B int32
	var Z, aa, C, ab, ac, c, D, ad, ae, E, n, F, o, af, G, p int32
	var ag, j, q, ah, r, H, ai, I, aj, e, s, ak, J, al, am, K int32
	var an, d, L, ao, ap, N, aq, O, f, ar, as, t, at, u, k, au int32
	var P, av, aw, ax, ay, az, aA, g, v, Q, R, h int32
	_, _ = av, aA
	S = m.G0
	b = S - 48
	m.G0 = b
	T = Fn2158(m, l0, 20294932, b+44)
	a = m.M
	if -1 < T {
		goto b
	}
	l = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if w == l {
		x = l
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = W
f:
	X = Fn4118(m, x, U)
	a = m.M
	if X == 0 {
		h = l
		goto c
	}
	y = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = Y + 88
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if i == y {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Z != 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = 12
	ab = *(*int32)(unsafe.Add(a, uint32(aa+C)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = m.G0
	c = ac - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	D = c + C
	Fn2994(m, D)
	a = m.M
	ad = Fn3065(m, D, 16997336, b)
	a = m.M
	if -1 < ad {
		goto h
	}
	Fn2998(m, c+12)
	a = m.M
	E = 0
i:
	m.G0 = c + 48
	h = E
c:
	m.G0 = b + 48
	return h
g:
	n = Fn4796(m)
	a = m.M
	if n != 0 {
		goto j
	}
	s = 0
k:
	if s != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = 12
	al = *(*int32)(unsafe.Add(a, uint32(ak+J)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	K = b + 16
	an = m.G0
	d = an - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	L = d + J
	Fn2994(m, L)
	a = m.M
	ao = Fn3065(m, L, 16998897, K)
	a = m.M
	if -1 < ao {
		goto m
	}
	Fn2998(m, d+12)
	a = m.M
	N = 0
n:
	m.G0 = d + 48
	aq = Fn4125(m)
	a = m.M
	O = Fn4796(m)
	a = m.M
	if O == 0 {
		goto a
	}
	f = Fn1801(m, O, 20276392)
	a = m.M
	if f == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&2 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if t+-1 < 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+12)))
	u = t<<2 + at + -4
	k = t
o:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if au == l0 {
		goto p
	}
	P = k + -1
	if P < 1 {
		goto a
	}
	u = u + -4
	k = P
	goto o
h:
	ae = Fn3011(m, c+12)
	a = m.M
	E = ae
	goto i
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		h = g
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	if R != 0 {
		h = g
		goto c
	}
	Fn2144(m, v)
	a = m.M
	h = g
	goto c
l:
	if 1 <= s {
		goto q
	}
	g = 0
	goto e
j:
	F = Fn1801(m, n, 20276392)
	a = m.M
	if F != 0 {
		j = F
		goto r
	}
	o = -1
	af = Fn4117(m)
	a = m.M
	if af != 0 {
		e = o
		goto d
	}
	G = 0
	p = Fn1558(m, G)
	a = m.M
	if p == G {
		e = o
		goto d
	}
	ag = Fn1804(m, n, 20276392, p)
	a = m.M
	if ag < 0 {
		e = o
		goto d
	}
	j = p
r:
	q = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if q+-1 < 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j+12)))
	r = q<<2 + ah + -4
	H = q
t:
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if ai == l0 {
		e = 1
		goto d
	}
	I = H + -1
	if 1 <= I {
		r = r + -4
		H = I
		goto t
	}
s:
	aj = Fn1567(m, j, l0)
	a = m.M
	e = aj >> 31
d:
	s = e
	goto k
m:
	ap = Fn3011(m, d+12)
	a = m.M
	N = ap
	goto n
u:
	g = N
	goto e
a:
	Fn4105(m, aq)
	a = m.M
	goto u
p:
	av = Fn1573(m, f, k+-1, k, 0)
	a = m.M
	goto a
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[135]))
	aA = Fn4103(m, az, 16965294, b+32)
	a = m.M
	g = ay
	goto e
}
func Fn7582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, A, d, B, g, C, n, o, h, p, q, D, i, E, r, F int32
	var G, H, I, j, J, s, t, K, L, N, e, u, O, P, Q, R int32
	var S, f, v, w, T, k, U, b, V, c, x, y, z int32
	_, _ = I, S
	l = 20489836
	A = m.G0
	d = A - 16
	m.G0 = d
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if B&2 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if g == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if C == l {
		j = g
		goto d
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	o = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if o < 2 {
		goto c
	}
	h = n + 20
	p = o + -1
i:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q+85))))
	if D&2 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(q+448)))
	if i == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if E == l {
		j = i
		goto d
	}
e:
	r = p + -1
	if r != 0 {
		h = h + 4
		p = r
		goto i
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = Fn4103(m, H, 16923199, d)
	a = m.M
	j = G
d:
	m.G0 = d + 16
	J = *(*int32)(unsafe.Add(a, uint32(j+12)))
	s = *(*int32)(unsafe.Add(a, uint32(J+32)))
	if l0 == s {
		goto j
	}
	if l2 == 0 {
		goto a
	}
	t = 148
	K = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	L = *(*int32)(unsafe.Add(a, uint32(s+t)))
	if K == L {
		goto f
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if v == 2 {
		goto g
	}
	w = 2
	T = Fn4245(m, 16925363, v, w, w)
	a = m.M
	if T != 0 {
		goto g
	}
	return 0
f:
	N = m.G0
	e = N - 16
	m.G0 = e
	u = 1
	if l2 == 0 {
		f = u
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if O == 20190240 {
		goto k
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	f = 0
b:
	m.G0 = e + 16
	if f != 0 {
		goto a
	}
	return 0
j:
	if l2 == 0 {
		goto a
	}
	goto f
k:
	P = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if P == 0 {
		f = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16925363
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[21]))
	S = Fn4103(m, R, 16806929, e)
	a = m.M
	f = Q
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	b = Fn571(m, U)
	a = m.M
	if b == 0 {
		return 0
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if c != 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x <= 1073741823 {
		goto m
	}
	return 0
l:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = b
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	return c
m:
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		return 0
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn7626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, A, d, B, g, C, n, o, h, p, q, D, i, E, r, F int32
	var G, H, I, j, J, s, t, K, L, N, e, u, O, P, Q, R int32
	var S, f, v, w, T, k, U, b, V, c, x, y, z int32
	_, _ = I, S
	l = 20489836
	A = m.G0
	d = A - 16
	m.G0 = d
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if B&2 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if g == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if C == l {
		j = g
		goto d
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	o = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if o < 2 {
		goto c
	}
	h = n + 20
	p = o + -1
i:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q+85))))
	if D&2 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(q+448)))
	if i == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if E == l {
		j = i
		goto d
	}
e:
	r = p + -1
	if r != 0 {
		h = h + 4
		p = r
		goto i
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = Fn4103(m, H, 16923199, d)
	a = m.M
	j = G
d:
	m.G0 = d + 16
	J = *(*int32)(unsafe.Add(a, uint32(j+12)))
	s = *(*int32)(unsafe.Add(a, uint32(J+72)))
	if l0 == s {
		goto j
	}
	if l2 == 0 {
		goto a
	}
	t = 148
	K = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	L = *(*int32)(unsafe.Add(a, uint32(s+t)))
	if K == L {
		goto f
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if v == 2 {
		goto g
	}
	w = 2
	T = Fn4245(m, 16925383, v, w, w)
	a = m.M
	if T != 0 {
		goto g
	}
	return 0
f:
	N = m.G0
	e = N - 16
	m.G0 = e
	u = 1
	if l2 == 0 {
		f = u
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if O == 20190240 {
		goto k
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	f = 0
b:
	m.G0 = e + 16
	if f != 0 {
		goto a
	}
	return 0
j:
	if l2 == 0 {
		goto a
	}
	goto f
k:
	P = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if P == 0 {
		f = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16925383
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[21]))
	S = Fn4103(m, R, 16806929, e)
	a = m.M
	f = Q
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	b = Fn571(m, U)
	a = m.M
	if b == 0 {
		return 0
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if c != 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x <= 1073741823 {
		goto m
	}
	return 0
l:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = b
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	return c
m:
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		return 0
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn7842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, af, b, ag, ah, ai, aj, F, G, w, l, n, ak, e, H, al int32
	var I, J, K, c, f, am, L, x, y, t, q, z, N, O, o, P int32
	var Q, R, A, an, g, S, ao, T, U, V, d, h, ap, W, B, C int32
	var u, r, D, X, Y, p, Z, aa, ab, E, ac, ad, ae, v, i int32
	var aq, ar, as, at, au, av, aw, ax, j, ay, az, aA, aB, aC, aD, aE int64
	var aF, k int64
	s = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = Fn2167(m, l1, 20282204)
	a = m.M
	if b == s {
		i = s
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == ah {
		goto i
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, aj, 16917519)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		i = ai
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	w = 0
	if G == w {
		v = w
		goto b
	}
	i = w
a:
	return i
b:
	Fn2144(m, b)
	a = m.M
	i = v
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(b+16)))
	n = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if n == 0 {
		goto e
	}
	ak = m.G0
	e = ak - 64
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if H == 20213584 {
		goto f
	}
	al = Fn2627(m, H, 20213584)
	a = m.M
	if al != 0 {
		goto f
	}
	Fn4147(m, 16960608, 3052)
	a = m.M
	P = -1
j:
	m.G0 = e + 64
	if -1 < P {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		i = s
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	A = 0
	if R == A {
		v = A
		goto b
	}
	i = A
	goto a
e:
	if l == 0 {
		goto g
	}
	an = m.G0
	g = an - 64
	m.G0 = g
	S = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if S == 20213584 {
		goto h
	}
	ao = Fn2627(m, S, 20213584)
	a = m.M
	if ao != 0 {
		goto h
	}
	Fn4147(m, 16960608, 3052)
	a = m.M
	Z = -1
k:
	m.G0 = g + 64
	if -1 < Z {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		i = s
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	E = 0
	if ab == E {
		v = E
		goto b
	}
	i = E
	goto a
f:
	I = *(*int32)(unsafe.Add(a, uint32(n+12)))
	J = n + 8
	K = n + 20
	c = *(*int32)(unsafe.Add(a, uint32(K)))
	f = n + 32
	if c != f {
		L = c
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if am < 1 {
		x = c
		goto m
	}
	aq = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ax
	L = e
l:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(n+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(n+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(J))) = j
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	x = L
m:
	if I < 1 {
		goto n
	}
	y = x
	t = I
o:
	q = *(*int32)(unsafe.Add(a, uint32(y)))
	if q == 0 {
		o = t
		goto c
	}
	if q == 20214372 {
		o = t
		goto c
	}
	z = t + -1
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		o = z
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	if O != 0 {
		o = z
		goto c
	}
	Fn2144(m, q)
	a = m.M
	o = z
c:
	if 0 < o {
		y = y + 8
		t = o
		goto o
	}
n:
	if c == f {
		goto p
	}
	Fn2365(m, x)
	a = m.M
p:
	P = 0
	goto j
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		i = 20198636
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = 20198636
	if ad != 0 {
		i = ae
		goto a
	}
	v = ae
	goto b
h:
	T = *(*int32)(unsafe.Add(a, uint32(l+12)))
	U = l + 8
	V = l + 20
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	h = l + 32
	if d != h {
		W = d
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if ap < 1 {
		B = d
		goto r
	}
	ay = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aF
	W = g
q:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(l+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(l+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(U))) = k
	*(*int32)(unsafe.Add(a, uint32(V))) = h
	B = W
r:
	if T < 1 {
		goto s
	}
	C = B
	u = T
t:
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	if r == 0 {
		p = u
		goto d
	}
	if r == 20214372 {
		p = u
		goto d
	}
	D = u + -1
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		p = D
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		p = D
		goto d
	}
	Fn2144(m, r)
	a = m.M
	p = D
d:
	if 0 < p {
		C = C + 8
		u = p
		goto t
	}
s:
	if d == h {
		goto u
	}
	Fn2365(m, B)
	a = m.M
u:
	Z = 0
	goto k
}
func Fn7845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, j, d, t, u, v, w, k, x, T, y, U, i, b, l, c int32
	var z, g, A, n, B, f, C, D, E, o, F, G, V, W, H, X int32
	var Y, Z, aa, ab, I, J, K, L, p, N, ac, O, ad, ae, h, P int32
	var Q, R, S, q, r, e int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		b = s
		goto d
	}
	j = 0
	d = Fn2624(m, 20213584, j)
	a = m.M
	if d == j {
		i = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d+20))) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	k = d + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	x = d + -4
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | T&3
	y = t + 3824
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	i = d
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i != 0 {
		b = i
		goto d
	}
	return -1
d:
	l = -1
	c = Fn3353(m, 20228184, b, 0)
	a = m.M
	if c == 0 {
		e = l
		goto a
	}
	z = 0
	g = Fn2068(m, 20498648, c, z, z)
	a = m.M
	if g != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = l
		goto a
	}
	n = -1
	B = A + n
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		q = c
		r = n
		goto b
	}
	e = n
a:
	return e
b:
	Fn2144(m, q)
	a = m.M
	e = r
	goto a
j:
	f = Fn3353(m, 20228184, l1, g)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
e:
	if f != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		e = l
		goto a
	}
	o = -1
	F = E + o
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F == 0 {
		q = c
		r = o
		goto b
	}
	e = o
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if G == 20213584 {
		goto l
	}
	V = Fn2627(m, G, 20213584)
	a = m.M
	if V == 0 {
		goto m
	}
l:
	W = Fn2470(m, b, f)
	a = m.M
	h = W
f:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto g
	}
	Fn2144(m, c)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		e = h
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		e = h
		goto a
	}
	q = f
	r = h
	goto b
m:
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if H == 20214160 {
		goto n
	}
	X = Fn2627(m, H, 20214160)
	a = m.M
	if X == 0 {
		goto h
	}
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y != 1 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if Z != 20214160 {
		goto c
	}
	aa = Fn4225(m, b)
	a = m.M
	if aa != 0 {
		goto c
	}
	ab = Fn4225(m, f)
	a = m.M
	if ab == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(I+3836)))
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	N = b + -4
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | ac&3
	O = I + 3824
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = p
c:
	ae = Fn2470(m, b, f)
	a = m.M
	h = ae
	goto f
h:
	Fn4147(m, 16960608, 3121)
	a = m.M
	h = -1
	goto f
}
func Fn8011(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, k, l, n, d, o, p, q, e, r, s int32
	var t, f, u, v int32
	g = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	j = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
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
	n = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	q = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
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
	t = l0 + 24
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8129(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, l, L, u, v, d, n, w, x, y, z, N, A, e int32
	var j, B, O, C, g, h, D, E, k, F, G, o, f, i, c, p int32
	var q, r, s int32
	var t, P, Q, H, I int64
	J = m.G0
	b = J - 32
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	P = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	H = t & 63
	u = base.I32_wrap_i64(H)
	if H == 0 {
		v = 64
	} else {
		v = u
	}
	if t != 0 {
		d = v
	} else {
		d = u
	}
	n = d & 63
	if n != 0 {
		w = n
	} else {
		w = 64
	}
	if d != 0 {
		x = w
	} else {
		x = n
	}
	y = K + d - x
	z = 0
	N = m.G0
	A = 128
	e = N - A
	m.G0 = e
	Fn8124(m, b, y, int32(uint32(d)>>6))
	a = m.M
	base.MemoryFill(m, e, z, A)
	j = d & 63
	if j == z {
	} else {
		base.MemoryCopy(m, e, y+d&-64, j)
	}
	B = e + j
	O = 128
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(O)
	C = B + 1
	I = t - base.I64_extend_i32_u(d) + base.I64_extend_i32_u(d)
	g = base.I32_wrap_i64(I)
	h = (55 - g) & 63
	if h == 0 {
	} else {
		if h == 0 {
		} else {
			base.MemoryFill(m, C, int32(0), h)
		}
	}
	D = 65280
	E = 16711680
	k = base.I32_wrap_i64(int64(uint64(I) >> 29))
	F = 24
	G = 8
	*(*int64)(unsafe.Add(a, uint32(C+h))) = base.I64_extend_i32_u(g<<27|int32(uint32(g)>>21)&255|int32(uint32(g)>>5)&D|g<<11&E)<<32 | base.I64_extend_i32_u(k<<(uint(F)%32)|int32(uint32(k)>>(uint(F)%32))|int32(uint32(k)>>(uint(G)%32))&D|k<<(uint(G)%32)&E)
	Fn8124(m, b, e, int32(uint32(j+h+9)>>6))
	a = m.M
	m.G0 = e + 128
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	f = 16
	i = -16711936
	c = 8
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32((o^base.I32_rotr(o, f))&i)>>(uint(c)%32)) ^ base.I32_rotr(o, c)
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = int32(uint32((p^base.I32_rotr(p, f))&i)>>(uint(c)%32)) ^ base.I32_rotr(p, c)
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1+c))) = int32(uint32((q^base.I32_rotr(q, f))&i)>>(uint(c)%32)) ^ base.I32_rotr(q, c)
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = int32(uint32((r^base.I32_rotr(r, f))&i)>>(uint(c)%32)) ^ base.I32_rotr(r, c)
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1+f))) = int32(uint32((s^base.I32_rotr(s, f))&i)>>(uint(c)%32)) ^ base.I32_rotr(s, c)
	m.G0 = b + 32
	return
}
func Fn8201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int64
	var j int32
	b = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(l0+120))) = b
	c = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(l0+112))) = c
	d = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(l0+104))) = d
	e = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(l0+96))) = e
	f = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = f
	g = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = g
	h = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = h
	i = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = i
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = c
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = d
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = e
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = f
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = g
	j = 8
	*(*int64)(unsafe.Add(a, uint32(l0+j))) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(l1<<(uint(j)%32)&65280|l2&255|16842752) ^ i
	return
}
func Fn8259(m *base.Module, l0 int32) {
	a := m.M
	var j, f, k, l, d, n, o, C, p, D, q, g, E, F, G, r int32
	var b, H, I, J, s, h, t, u, e, v, w, K, x, L, y, i int32
	var N, O, P, z, c, Q, R, S int32
	var A, B int64
	_, _ = I, R
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
	} else {
		f = j
		for {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
			d = l
			for {
				n = *(*int32)(unsafe.Add(a, uint32(d+516)))
				if n != 0 {
					d = n
					continue
				}
				break
				break
			}
			o = d + 592
			C = *(*int32)(unsafe.Add(a, uint32(o)))
			p = f + -8
			D = *(*int32)(unsafe.Add(a, uint32(p)))
			q = D + 8
			g = C - q
			*(*int32)(unsafe.Add(a, uint32(o))) = g
			E = *(*int32)(unsafe.Add(a, uint32(d+600)))
			if uint32(E) < 2 {
			} else {
				F = *(*int32)(unsafe.Add(a, uint32(d+596)))
				G = m.G0
				r = 48
				b = G - r
				m.G0 = b
				A = *(*int64)(unsafe.Add(a, uint32(d+560)))
				*(*int32)(unsafe.Add(a, uint32(b+40))) = 8437
				*(*int32)(unsafe.Add(a, uint32(b+28))) = F
				*(*int32)(unsafe.Add(a, uint32(b+24))) = g
				*(*int32)(unsafe.Add(a, uint32(b+20))) = q
				*(*int32)(unsafe.Add(a, uint32(b+16))) = 45
				*(*float64)(unsafe.Add(a, uint32(b+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(g), base.F32_convert_i64_u(A)))
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
				*(*int32)(unsafe.Add(a, uint32(b))) = d
				H = *(*int32)(unsafe.Add(a, _consts[108]))
				I = Fn12634(m, H, 17058643, b)
				a = m.M
				m.G0 = b + r
			}
			J = *(*int32)(unsafe.Add(a, uint32(l+20)))
			m.T0[J].(func(*base.Module, int32))(m, p)
			a = m.M
			if k != 0 {
				f = k
				continue
			}
			break
			break
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s == 0 {
	} else {
		h = s
		for {
			t = *(*int32)(unsafe.Add(a, uint32(h)))
			u = *(*int32)(unsafe.Add(a, uint32(l0+20)))
			e = u
			for {
				v = *(*int32)(unsafe.Add(a, uint32(e+516)))
				if v != 0 {
					e = v
					continue
				}
				break
				break
			}
			w = e + 592
			K = *(*int32)(unsafe.Add(a, uint32(w)))
			x = h + -8
			L = *(*int32)(unsafe.Add(a, uint32(x)))
			y = L + 8
			i = K - y
			*(*int32)(unsafe.Add(a, uint32(w))) = i
			N = *(*int32)(unsafe.Add(a, uint32(e+600)))
			if uint32(N) < 2 {
			} else {
				O = *(*int32)(unsafe.Add(a, uint32(e+596)))
				P = m.G0
				z = 48
				c = P - z
				m.G0 = c
				B = *(*int64)(unsafe.Add(a, uint32(e+560)))
				*(*int32)(unsafe.Add(a, uint32(c+40))) = 8443
				*(*int32)(unsafe.Add(a, uint32(c+28))) = O
				*(*int32)(unsafe.Add(a, uint32(c+24))) = i
				*(*int32)(unsafe.Add(a, uint32(c+20))) = y
				*(*int32)(unsafe.Add(a, uint32(c+16))) = 45
				*(*float64)(unsafe.Add(a, uint32(c+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(i), base.F32_convert_i64_u(B)))
				*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
				*(*int32)(unsafe.Add(a, uint32(c))) = e
				Q = *(*int32)(unsafe.Add(a, _consts[108]))
				R = Fn12634(m, Q, 17058643, c)
				a = m.M
				m.G0 = c + z
			}
			S = *(*int32)(unsafe.Add(a, uint32(u+20)))
			m.T0[S].(func(*base.Module, int32))(m, x)
			a = m.M
			if t != 0 {
				h = t
				continue
			}
			break
			break
		}
	}
	return
}
func Fn8330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, C, D, E, o, p, b, f, q, g, h, r, i, s, t, u int32
	var j, k, v, F, c, w, G, x, y, z, H, I, l, n, A, B int32
	var d int32
	e = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0+516)))
	D = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	o = Fn8349(m, l0, base.B2i32(C != e), D, l1, l2, l3, base.B2i32(E == e), e)
	a = m.M
	if o != 0 {
		d = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	if p == 0 {
		goto b
	}
	b = p
c:
	f = b + 4
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = b + 36
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(b+24)))
	i = r + 1
	s = h + i
	if q == s {
		goto b
	}
	t = 1
	u = b + 8
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(-2-r) < uint32(j) {
		d = t
		goto a
	}
	k = j + i
	v = b + 40
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(k) <= uint32(F-h) {
		l = s
		n = j
		A = q
		goto d
	}
	c = Fn8338(m, l0, h, k, 3418)
	a = m.M
	if c == 0 {
		d = t
		goto a
	}
	w = b + 12
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != x {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = c
e:
	y = b + 16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = c + (z - x)
f:
	*(*int32)(unsafe.Add(a, uint32(v))) = c + k
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	l = c + i
	n = H
	A = I
d:
	if n == 0 {
		goto g
	}
	base.MemoryCopy(m, l, A, n)
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 0 {
		b = B
		goto c
	}
b:
	d = 0
a:
	return d
}
func Fn8361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, C, D, o, p, b, e, q, f, g, r, h, s, t, u, i int32
	var j, v, E, c, w, F, x, y, z, G, H, k, l, A, B, d int32
	n = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	o = Fn8349(m, l0, n, C, l1, l2, l3, base.B2i32(D == 0), n)
	a = m.M
	if o != 0 {
		d = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	if p == 0 {
		goto b
	}
	b = p
c:
	e = b + 4
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = b + 36
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(b+24)))
	h = r + 1
	s = g + h
	if q == s {
		goto b
	}
	t = 1
	u = b + 8
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(-2-r) < uint32(i) {
		d = t
		goto a
	}
	j = i + h
	v = b + 40
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(j) <= uint32(E-g) {
		k = s
		l = i
		A = q
		goto d
	}
	c = Fn8338(m, l0, g, j, 3418)
	a = m.M
	if c == 0 {
		d = t
		goto a
	}
	w = b + 12
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if F != x {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = c
e:
	y = b + 16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = c + (z - x)
f:
	*(*int32)(unsafe.Add(a, uint32(v))) = c + j
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	k = c + h
	l = G
	A = H
d:
	if l == 0 {
		goto g
	}
	base.MemoryCopy(m, k, A, l)
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 0 {
		b = B
		goto c
	}
b:
	d = 0
a:
	return d
}
func Fn8362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, d, q, J, K, r, s, L, N, O, P, Q, R, t, g, S int32
	var T, u, v, b, h, w, i, j, x, k, y, z, A, l, n, B int32
	var U, e, C, V, D, E, F, W, X, o, p, G, H, f, c int32
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	J = *(*int32)(unsafe.Add(a, uint32(q+4)))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, l1, l2, d+12)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+312))) = r
	switch K + 2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		t = l1
	case 14:
		goto h
	}
i:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0+340))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4475
	S = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	u = Fn8349(m, l0, g, S, t, l2, l3, base.B2i32(T == 0), g)
	a = m.M
	if u != 0 {
		f = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	if v == 0 {
		goto c
	}
	b = v
j:
	h = b + 4
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = b + 36
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(b+24)))
	k = x + 1
	y = j + k
	if w == y {
		goto c
	}
	z = 1
	A = b + 8
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(-2-x) < uint32(l) {
		f = z
		goto b
	}
	n = l + k
	B = b + 40
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(n) <= uint32(U-j) {
		o = y
		p = l
		G = w
		goto k
	}
	e = Fn8338(m, l0, j, n, 3418)
	a = m.M
	if e == 0 {
		f = z
		goto b
	}
	C = b + 12
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if V != D {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = e
l:
	E = b + 16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = e + (F - D)
m:
	*(*int32)(unsafe.Add(a, uint32(B))) = e + n
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	o = e + k
	p = W
	G = X
k:
	if p == 0 {
		goto n
	}
	base.MemoryCopy(m, o, G, p)
n:
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 0 {
		b = H
		goto j
	}
c:
	f = 0
b:
	c = f
a:
	m.G0 = d + 16
	return c
d:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = R
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	c = 0
	goto a
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if Q == 0 {
		goto e
	}
	c = 6
	goto a
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if P == 0 {
		goto e
	}
	c = 5
	goto a
h:
	s = Fn8329(m, l0, 1, l1, r)
	a = m.M
	if s != 0 {
		c = s
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	switch L + -1 {
	case 0:
	case 1:
		c = 35
		goto a
	case 2:
		goto o
	default:
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+632))))
	if O == 0 {
		goto d
	}
	c = 23
	goto a
o:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	c = 0
	goto a
}
func Fn8433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, aq, b, K, ar, as, at, au, L, e, o, N, O, P, p, Q int32
	var q, av, c, f, r, R, S, T, s, U, t, g, u, V, W, X int32
	var v, Y, w, h, x, Z, aa, ab, y, ac, i, j, z, ad, ae, af int32
	var A, ag, B, k, C, ah, ai, aj, D, ak, E, l, F, al, am, an int32
	var G, ao, H, ap, I, d, aw, n int32
	_ = as
	J = 0
	aq = m.G0
	b = aq - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l1
	K = b + 16
	base.MemoryFill(m, K, J, int32(128))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	as = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+156, l2, b+12, b+143)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if at != l2 {
		n = J
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(L)
	e = L
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+e))))
	if uint32((o+-97)&255) < 26 {
		goto e
	}
	N = o
f:
	O = N & 255
	if O != 0 {
		goto g
	}
	P = 2
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[139]))))
	if uint32((p+-97)&255) < 26 {
		goto i
	}
	Q = p
j:
	if O == Q&255 {
		goto k
	}
	q = 1
l:
	if q == 0 {
		e = e + 1
		goto d
	}
	switch q + -1 {
	default:
	case 1:
		goto m
	}
n:
	c = b + 16
	if c != 0 {
		goto o
	}
	d = 6
a:
	if d != -1 {
		goto p
	}
	n = 0
b:
	m.G0 = b + 160
	return n
e:
	N = o + -32
	goto f
g:
	P = 0
	goto h
i:
	Q = p + -32
	goto j
k:
	q = P
	goto l
m:
	av = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if av == 2 {
		n = l0
		goto b
	}
	goto n
p:
	aw = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[145])))
	n = aw
	goto b
o:
	f = 0
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	if uint32((r+-97)&255) < 26 {
		goto r
	}
	R = r
s:
	S = R & 255
	if S != 0 {
		goto t
	}
	T = 2
u:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[140]))))
	if uint32((s+-97)&255) < 26 {
		goto v
	}
	U = s
w:
	if S == U&255 {
		goto x
	}
	t = 1
y:
	if t == 0 {
		f = f + 1
		goto q
	}
	switch t + -1 {
	default:
	case 1:
		goto z
	}
	g = 0
A:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	if uint32((u+-97)&255) < 26 {
		goto B
	}
	V = u
C:
	W = V & 255
	if W != 0 {
		goto D
	}
	X = 2
E:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[141]))))
	if uint32((v+-97)&255) < 26 {
		goto F
	}
	Y = v
G:
	if W == Y&255 {
		goto H
	}
	w = 1
I:
	if w == 0 {
		g = g + 1
		goto A
	}
	switch w + -1 {
	default:
	case 1:
		goto J
	}
	h = 0
K:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+h))))
	if uint32((x+-97)&255) < 26 {
		goto L
	}
	Z = x
M:
	aa = Z & 255
	if aa != 0 {
		goto N
	}
	ab = 2
O:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[142]))))
	if uint32((y+-97)&255) < 26 {
		goto P
	}
	ac = y
Q:
	if aa == ac&255 {
		goto R
	}
	i = 1
S:
	if i == 0 {
		h = h + 1
		goto K
	}
	switch i + -1 {
	default:
	case 1:
		I = i
		goto c
	}
	j = 0
T:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	if uint32((z+-97)&255) < 26 {
		goto U
	}
	ad = z
V:
	ae = ad & 255
	if ae != 0 {
		goto W
	}
	af = 2
X:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[139]))))
	if uint32((A+-97)&255) < 26 {
		goto Y
	}
	ag = A
Z:
	if ae == ag&255 {
		goto aa
	}
	B = 1
ab:
	if B == 0 {
		j = j + 1
		goto T
	}
	switch B + -1 {
	default:
	case 1:
		goto ac
	}
	k = 0
ad:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+k))))
	if uint32((C+-97)&255) < 26 {
		goto ae
	}
	ah = C
af:
	ai = ah & 255
	if ai != 0 {
		goto ag
	}
	aj = 2
ah:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[143]))))
	if uint32((D+-97)&255) < 26 {
		goto ai
	}
	ak = D
aj:
	if ai == ak&255 {
		goto ak
	}
	E = 1
al:
	if E == 0 {
		k = k + 1
		goto ad
	}
	switch E + -1 {
	default:
	case 1:
		goto am
	}
	l = 0
an:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+l))))
	if uint32((F+-97)&255) < 26 {
		goto ao
	}
	al = F
ap:
	am = al & 255
	if am != 0 {
		goto aq
	}
	an = 2
ar:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[144]))))
	if uint32((G+-97)&255) < 26 {
		goto as
	}
	ao = G
at:
	if am == ao&255 {
		goto au
	}
	H = 1
av:
	if H == 0 {
		l = l + 1
		goto an
	}
	ap = -1
	switch H + ap {
	default:
		I = ap
	case 1:
		goto aw
	}
c:
	d = I
	goto a
r:
	R = r + -32
	goto s
t:
	T = 0
	goto u
v:
	U = s + -32
	goto w
x:
	t = T
	goto y
z:
	I = 0
	goto c
B:
	V = u + -32
	goto C
D:
	X = 0
	goto E
F:
	Y = v + -32
	goto G
H:
	w = X
	goto I
J:
	d = 1
	goto a
L:
	Z = x + -32
	goto M
N:
	ab = 0
	goto O
P:
	ac = y + -32
	goto Q
R:
	i = ab
	goto S
U:
	ad = z + -32
	goto V
W:
	af = 0
	goto X
Y:
	ag = A + -32
	goto Z
aa:
	B = af
	goto ab
ac:
	d = 3
	goto a
ae:
	ah = C + -32
	goto af
ag:
	aj = 0
	goto ah
ai:
	ak = D + -32
	goto aj
ak:
	E = aj
	goto al
am:
	d = 4
	goto a
ao:
	al = F + -32
	goto ap
aq:
	an = 0
	goto ar
as:
	ao = G + -32
	goto at
au:
	H = an
	goto av
aw:
	d = 5
	goto a
}
func Fn8441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, aq, b, K, ar, as, at, au, L, e, o, N, O, P, p, Q int32
	var q, av, c, f, r, R, S, T, s, U, t, g, u, V, W, X int32
	var v, Y, w, h, x, Z, aa, ab, y, ac, i, j, z, ad, ae, af int32
	var A, ag, B, k, C, ah, ai, aj, D, ak, E, l, F, al, am, an int32
	var G, ao, H, ap, I, d, aw, n int32
	_ = as
	J = 0
	aq = m.G0
	b = aq - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l1
	K = b + 16
	base.MemoryFill(m, K, J, int32(128))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	as = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+156, l2, b+12, b+143)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if at != l2 {
		n = J
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(L)
	e = L
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+e))))
	if uint32((o+-97)&255) < 26 {
		goto e
	}
	N = o
f:
	O = N & 255
	if O != 0 {
		goto g
	}
	P = 2
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[139]))))
	if uint32((p+-97)&255) < 26 {
		goto i
	}
	Q = p
j:
	if O == Q&255 {
		goto k
	}
	q = 1
l:
	if q == 0 {
		e = e + 1
		goto d
	}
	switch q + -1 {
	default:
	case 1:
		goto m
	}
n:
	c = b + 16
	if c != 0 {
		goto o
	}
	d = 6
a:
	if d != -1 {
		goto p
	}
	n = 0
b:
	m.G0 = b + 160
	return n
e:
	N = o + -32
	goto f
g:
	P = 0
	goto h
i:
	Q = p + -32
	goto j
k:
	q = P
	goto l
m:
	av = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if av == 2 {
		n = l0
		goto b
	}
	goto n
p:
	aw = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[146])))
	n = aw
	goto b
o:
	f = 0
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	if uint32((r+-97)&255) < 26 {
		goto r
	}
	R = r
s:
	S = R & 255
	if S != 0 {
		goto t
	}
	T = 2
u:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[140]))))
	if uint32((s+-97)&255) < 26 {
		goto v
	}
	U = s
w:
	if S == U&255 {
		goto x
	}
	t = 1
y:
	if t == 0 {
		f = f + 1
		goto q
	}
	switch t + -1 {
	default:
	case 1:
		goto z
	}
	g = 0
A:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	if uint32((u+-97)&255) < 26 {
		goto B
	}
	V = u
C:
	W = V & 255
	if W != 0 {
		goto D
	}
	X = 2
E:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[141]))))
	if uint32((v+-97)&255) < 26 {
		goto F
	}
	Y = v
G:
	if W == Y&255 {
		goto H
	}
	w = 1
I:
	if w == 0 {
		g = g + 1
		goto A
	}
	switch w + -1 {
	default:
	case 1:
		goto J
	}
	h = 0
K:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+h))))
	if uint32((x+-97)&255) < 26 {
		goto L
	}
	Z = x
M:
	aa = Z & 255
	if aa != 0 {
		goto N
	}
	ab = 2
O:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[142]))))
	if uint32((y+-97)&255) < 26 {
		goto P
	}
	ac = y
Q:
	if aa == ac&255 {
		goto R
	}
	i = 1
S:
	if i == 0 {
		h = h + 1
		goto K
	}
	switch i + -1 {
	default:
	case 1:
		I = i
		goto c
	}
	j = 0
T:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	if uint32((z+-97)&255) < 26 {
		goto U
	}
	ad = z
V:
	ae = ad & 255
	if ae != 0 {
		goto W
	}
	af = 2
X:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[139]))))
	if uint32((A+-97)&255) < 26 {
		goto Y
	}
	ag = A
Z:
	if ae == ag&255 {
		goto aa
	}
	B = 1
ab:
	if B == 0 {
		j = j + 1
		goto T
	}
	switch B + -1 {
	default:
	case 1:
		goto ac
	}
	k = 0
ad:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+k))))
	if uint32((C+-97)&255) < 26 {
		goto ae
	}
	ah = C
af:
	ai = ah & 255
	if ai != 0 {
		goto ag
	}
	aj = 2
ah:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[143]))))
	if uint32((D+-97)&255) < 26 {
		goto ai
	}
	ak = D
aj:
	if ai == ak&255 {
		goto ak
	}
	E = 1
al:
	if E == 0 {
		k = k + 1
		goto ad
	}
	switch E + -1 {
	default:
	case 1:
		goto am
	}
	l = 0
an:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+l))))
	if uint32((F+-97)&255) < 26 {
		goto ao
	}
	al = F
ap:
	am = al & 255
	if am != 0 {
		goto aq
	}
	an = 2
ar:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[144]))))
	if uint32((G+-97)&255) < 26 {
		goto as
	}
	ao = G
at:
	if am == ao&255 {
		goto au
	}
	H = 1
av:
	if H == 0 {
		l = l + 1
		goto an
	}
	ap = -1
	switch H + ap {
	default:
		I = ap
	case 1:
		goto aw
	}
c:
	d = I
	goto a
r:
	R = r + -32
	goto s
t:
	T = 0
	goto u
v:
	U = s + -32
	goto w
x:
	t = T
	goto y
z:
	I = 0
	goto c
B:
	V = u + -32
	goto C
D:
	X = 0
	goto E
F:
	Y = v + -32
	goto G
H:
	w = X
	goto I
J:
	d = 1
	goto a
L:
	Z = x + -32
	goto M
N:
	ab = 0
	goto O
P:
	ac = y + -32
	goto Q
R:
	i = ab
	goto S
U:
	ad = z + -32
	goto V
W:
	af = 0
	goto X
Y:
	ag = A + -32
	goto Z
aa:
	B = af
	goto ab
ac:
	d = 3
	goto a
ae:
	ah = C + -32
	goto af
ag:
	aj = 0
	goto ah
ai:
	ak = D + -32
	goto aj
ak:
	E = aj
	goto al
am:
	d = 4
	goto a
ao:
	al = F + -32
	goto ap
aq:
	an = 0
	goto ar
as:
	ao = G + -32
	goto at
au:
	H = an
	goto av
aw:
	d = 5
	goto a
}
func Fn8499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, c, g, j, k, h, e, l, n, o, i, d int32
	var p, q, r, s, t, u int64
	if l2-l1 < 2 {
		goto d
	}
	f = l0 + 72
	b = l3 + 8
	c = l1
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if uint32(g+-216) < 4 {
		goto b
	}
	if g != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f+j))))
	switch k + -5 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto b
	default:
	case 4:
		goto i
	case 5:
		goto j
	}
f:
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u + 1
c:
	d = c + 2
a:
	if 1 < l2-d {
		c = d
		goto e
	}
d:
	return
i:
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = t + 1
	h = 2
	e = c + h
	if h <= l2-e {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = e
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = s + 1
	goto c
b:
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r + 1
	d = c + 4
	goto a
h:
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q + 1
	d = c + 3
	goto a
g:
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p + 1
	goto c
k:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if l != 0 {
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		d = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+n))))
	if o == 10 {
		goto l
	}
	i = e
m:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = i
	goto a
l:
	i = c + 4
	goto m
}
func Fn8527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, c, g, j, k, h, e, l, n, o, i, d int32
	var p, q, r, s, t, u int64
	if l2-l1 < 2 {
		goto d
	}
	f = l0 + 72
	b = l3 + 8
	c = l1
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(g+-216) < 4 {
		goto b
	}
	if g != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f+j))))
	switch k + -5 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto b
	default:
	case 4:
		goto i
	case 5:
		goto j
	}
f:
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u + 1
c:
	d = c + 2
a:
	if 1 < l2-d {
		c = d
		goto e
	}
d:
	return
i:
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = t + 1
	h = 2
	e = c + h
	if h <= l2-e {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = e
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = s + 1
	goto c
b:
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r + 1
	d = c + 4
	goto a
h:
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q + 1
	d = c + 3
	goto a
g:
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p + 1
	goto c
k:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l != 0 {
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		d = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+n))))
	if o == 10 {
		goto l
	}
	i = e
m:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = i
	goto a
l:
	i = c + 4
	goto m
}
func Fn8563(m *base.Module) {
	a := m.M
	var s, t, c, d, g, u, h, i, j, k, l, n, v, e, f, o int32
	var p, q, w, b, r, x int32
	_ = u
	s = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if d == 1 {
		goto c
	}
	g = d
d:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(g)
	if d != 1 {
		goto a
	}
	u = 0
	h = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	i = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(h)
	if h == i {
		goto e
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[149]))
	if k == j {
		goto f
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[150]))
	v = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = l
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(l)
	e = j
g:
	f = *(*int32)(unsafe.Add(a, uint32(n+e)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	q = e + 4
	if k<<2 != q {
		e = q
		goto g
	}
	if v != 0 {
		Fn12726(m, n)
		a = m.M
	}
a:
	m.G0 = c + 16
	return
c:
	g = s
	goto d
f:
	x = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(x)
	goto a
e:
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17063712
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 15
	r = 20102832
	Fn9160(m, 0, b+8, r, b+12, r, 20103702, 65, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, d, i, j, k, e, c, l, f int32
	var g, n int64
	h = m.G0
	b = h - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l1)
		Fn8591(m, b, 17040219, b+32)
		a = m.M
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
		i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
		g = base.I64_extend_i32_u(int32(4606)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = g | base.I64_extend_i32_u(l1)
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = g | base.I64_extend_i32_u(b+24)
		Fn8591(m, b, 17040216, b+32)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+12, 17052684, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn12726(m, k)
		a = m.M
	}
	e = 12
	Fn11451(m, b+e, l2, l3)
	a = m.M
	c = Fn12723(m, e)
	a = m.M
	if c != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(c))) = n
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19764056
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
		m.G0 = b + 48
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, d, r, e, s, t, i, f, u, v, w, x, c, j, k, y int32
	var z, A, B, g, l, C, n, b, D, h int32
	var o, E float64
	var F, G, H, I, J, K, L, N, p int64
	q = m.G0
	d = q - 48
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == 20182860 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[131]))
	if 1073741823 < e {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = e + 1
	if e == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = e
	if e != 0 {
		goto a
	}
	Fn2144(m, 20182860)
	a = m.M
a:
	o = Fn1341(m, l1)
	a = m.M
	if base.F64_eq(o, float64(-1)) != 0 {
		goto d
	}
e:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = o
f:
	p = 0
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = d + 48
	return
d:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	i = t + 88
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if f == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, _consts[152]))
	if v == 2 {
		goto h
	}
	w = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = w
	k = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 47
	y = *(*int32)(unsafe.Add(a, _consts[152]))
	if y != 2 {
		goto i
	}
	Fn4273(m, k)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = j
	A = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if A == z {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = c + 16
h:
	B = *(*int32)(unsafe.Add(a, _consts[154]))
	if u != B {
		goto j
	}
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = E
	goto f
i:
	Fn11406(m, c+4)
	a = m.M
	goto b
j:
	g = d + 8
	l = 0
	C = m.G0
	n = 48
	b = C - n
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(l)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(D)
	Fn11411(m, b+36, b+47)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = I
	m.G0 = b + n
	h = d + 8
	J = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	p = 1
	goto g
}
func Fn8751(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, g, s, t, e, u, v, w, c, h, i, x, j, y, k int32
	var z, l, A, n, B, C, o, f, p, D, d int32
	var E, F, G, H, I, J, K, L, N, O, q int64
	r = m.G0
	b = r - 96
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = Fn8824(m, g)
	a = m.M
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19608888
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19759534
	t = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 95
	if t != 2 {
		goto c
	}
	o = 20539704
d:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
f:
	m.G0 = b + 96
	return
g:
	K = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	D = m.G0
	d = D - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	q = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(q)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(q)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19608896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto f
c:
	e = b + 48
	u = 20539700
	v = 0
	w = m.G0
	c = w - 64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = v
	i = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	j = 20539704
	y = *(*int32)(unsafe.Add(a, _consts[155]))
	if y != 2 {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	Fn4273(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[153])) = h
	z = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if z == k {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = c + 64
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if B != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o = C
	goto d
h:
	Fn9145(m, c+24, u, c)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if F == 1 {
		G = *(*int64)(unsafe.Add(a, uint32(c)+56))
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = G
		H = *(*int64)(unsafe.Add(a, uint32(c)+48))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = H
		I = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = I
		J = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = J
		*(*int32)(unsafe.Add(a, uint32(e))) = 1
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	A = *(*int32)(unsafe.Add(a, _consts[156]))
	if A != 0 {
		goto i
	}
	n = l
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	goto a
i:
	n = j
	goto j
}
func Fn8766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, g, t, h, u, e, v, w, x, c, i, j, y, k, z int32
	var l, A, n, B, o, C, D, p, f, q, E, d int32
	var F, G, H, I, J, K, L, N, O, P, r int64
	s = m.G0
	b = s - 96
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = *(*int32)(unsafe.Add(a, uint32(t+112)))
	if 0 < base.B2i32(h != 0)&base.B2i32(h != 50) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19582288
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19759534
	u = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 95
	if u != 2 {
		goto c
	}
	p = 20539684
d:
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
f:
	m.G0 = b + 96
	return
g:
	L = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	E = m.G0
	d = E - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	r = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(r)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(r)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19582296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto f
c:
	e = b + 48
	v = 20539680
	w = 0
	x = m.G0
	c = x - 64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = w
	j = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	k = 20539684
	z = *(*int32)(unsafe.Add(a, _consts[157]))
	if z != 2 {
		goto h
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	Fn4273(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[153])) = i
	A = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if A == l {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = c + 64
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	p = D
	goto d
h:
	Fn9145(m, c+24, v, c)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if G == 1 {
		H = *(*int64)(unsafe.Add(a, uint32(c)+56))
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = H
		I = *(*int64)(unsafe.Add(a, uint32(c)+48))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = I
		J = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = J
		K = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
		*(*int32)(unsafe.Add(a, uint32(e))) = 1
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	B = *(*int32)(unsafe.Add(a, _consts[158]))
	if B != 0 {
		goto i
	}
	o = n
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	goto a
i:
	o = k
	goto j
}
func Fn8770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, l, w, c, n, o, x, p, y, d, q, r, z, A, B int32
	var C, D, E int32
	var F, h, G, e, f, H, i, I, s, g, j, k float64
	var t, u, J, K int64
	_ = I
	v = m.G0
	b = v - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l == 20158236 {
		goto e
	}
	w = Fn2627(m, l, 20158236)
	a = m.M
	if w == 0 {
		goto f
	}
e:
	F = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	f = F
c:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20158236 {
		goto g
	}
	y = Fn2627(m, p, 20158236)
	a = m.M
	if y == 0 {
		goto h
	}
g:
	H = *(*float64)(unsafe.Add(a, uint32(l1+16)))
	j = H
d:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = j
	t = base.I64_extend_i32_u(int32(4649)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t | base.I64_extend_i32_u(b+16)
	Fn8591(m, b+24, 16897629, b+56)
	a = m.M
	if base.F64_eq(f, float64(0)) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1
	k = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_ne(k, k) != 0 {
		goto j
	}
	if base.I64_reinterpret_f64(k) < 0 {
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630216
k:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t | base.I64_extend_i32_u(b+8)
	u = 32
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4631))<<(uint(u)%64) | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4606))<<(uint(u)%64) | base.I64_extend_i32_u(b+36)
	Fn8591(m, b+44, 16777216, b+56)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn12726(m, C)
		a = m.M
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	J = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 80
	return
f:
	c = Fn974(m, l1)
	a = m.M
	if c == 0 {
		goto l
	}
	h = *(*float64)(unsafe.Add(a, uint32(c+8)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		e = h
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		e = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	f = h
	goto c
a:
	f = e
	goto c
l:
	x = Fn4117(m)
	a = m.M
	if x != 0 {
		e = float64(-1)
		goto a
	}
	G = Fn1341(m, l1)
	a = m.M
	e = G
	goto a
h:
	d = Fn974(m, l1)
	a = m.M
	if d == 0 {
		goto m
	}
	i = *(*float64)(unsafe.Add(a, uint32(d+16)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		g = i
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		g = i
		goto b
	}
	Fn2144(m, d)
	a = m.M
	j = i
	goto d
b:
	j = g
	goto d
m:
	z = Fn4117(m)
	a = m.M
	if z != 0 {
		g = float64(-1)
		goto b
	}
	I = Fn1341(m, l1)
	a = m.M
	A = Fn4117(m)
	a = m.M
	if A != 0 {
		goto n
	}
	s = float64(0)
o:
	g = s
	goto b
n:
	s = float64(-1)
	goto o
}
func Fn8772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, e, f, c, n, g, h, i, j, d, o, k int32
	var p int64
	l = m.G0
	b = l - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	}
	f = b + 12
	Fn8725(m, f, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4641))<<32 | base.I64_extend_i32_u(f)
	Fn8591(m, b, 16779855, b+24)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch n + 1 {
	case 0:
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
	case 1:
	default:
		Fn12726(m, c)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
	} else {
		j = i + -1
		*(*int32)(unsafe.Add(a, uint32(l1))) = j
		if j != 0 {
		} else {
			Fn2144(m, l1)
			a = m.M
		}
	}
	d = Fn12723(m, 12)
	a = m.M
	if d != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(d))) = p
		k = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19577732
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8888(m *base.Module, l0 int32) {
	a := m.M
	var q, i, r, j, U, s, t, V, W, X, u, Y, Z, k, aa, ab int32
	var ac, ad, g, l, v, ae, w, x, y, z, A, B, af, n, o, C int32
	var D, E, ag, b, ah, h, ai, F, G, H, I, aj, ak, d, al, am int32
	var J, K, e, an, ao, L, N, O, f, P, Q, R, S, T, ap, aq int32
	var ar, p, as, c int32
	_, _ = ae, ap
	q = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	if i == 0 {
		goto h
	}
	r = -4
	j = l0 + r
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	s = U & r
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	t = i + 4
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = V&3 | s
	W = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	u = X + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Y + -1
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Z & 1
h:
	k = *(*int32)(unsafe.Add(a, _consts[153]))
	if k <= -1 {
		goto i
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = k + 1
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if ab == aa {
		goto j
	}
	ac = 0
	ad = m.G0
	g = ad - 16
	m.G0 = g
	l = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if l == 1 {
		goto k
	}
	v = l
l:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(v)
	if l != 1 {
		goto c
	}
	ae = 0
	w = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(w)
	if w == x {
		goto m
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[149]))
	if z == y {
		goto n
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	af = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = A
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(A)
	n = y
o:
	o = *(*int32)(unsafe.Add(a, uint32(B+n)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if D != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
e:
	E = n + 4
	if z<<2 != E {
		n = E
		goto o
	}
	if af == 0 {
		goto c
	}
	Fn12725(m, B)
	a = m.M
c:
	m.G0 = g + 16
j:
	b = l0 + 8
	ah = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ai = *(*int32)(unsafe.Add(a, _consts[153]))
	if ah < ai {
		goto p
	}
	Fn8601(m, h)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+228))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + -1
	if I != 1 {
		goto q
	}
	Fn8865(m, l0+236)
	a = m.M
q:
	Fn8866(m, b)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn8867(m, aj, ak)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if d == 0 {
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[153]))
	if al < am {
		goto r
	}
	Fn8601(m, d)
	a = m.M
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if e == 0 {
		goto b
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[153]))
	if an < ao {
		goto s
	}
	Fn8601(m, e)
	a = m.M
t:
	O = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < O {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = O + 1
u:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if P == 0 {
		goto w
	}
	m.T0[P].(func(*base.Module, int32))(m, l0)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, _consts[159])) = T
	if T != 0 {
		goto g
	}
	Fn2144(m, 20217688)
	a = m.M
g:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = aq + -1
	return
w:
	as = m.G0
	c = as - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ar = m.G0
	p = ar - 16
	m.G0 = p
	if k != -1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	v = ac
	goto l
n:
	ag = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(ag)
	goto c
m:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
	goto d
r:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
b:
	goto t
s:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
x:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, d, f, e, l, n, o, g, p, q, r, s, t, C, D int32
	var u, h, c, v, w, x, y, E, i, j, z, F, k, A, G int32
	B = m.G0
	b = B - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(d) < 1000 {
		h = 10
		c = d
		goto a
	}
	f = 10
	e = d
b:
	l = b + 6 + f
	n = -4
	o = 10000
	g = base.I32_div_u_s(e, o)
	p = e - g*o
	q = 65535
	r = 100
	s = base.I32_div_u_s(p&q, r)
	t = 1
	C = int32(*(*uint16)(unsafe.Add(a, uint32(s<<(uint(t)%32))+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(C)
	D = int32(*(*uint16)(unsafe.Add(a, uint32((p-s*r)&q<<(uint(t)%32))+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(l+-2))) = uint16(D)
	u = f + n
	if 9999999 < uint32(e) {
		f = u
		e = g
		goto b
	}
	h = u
	c = g
a:
	if 9 < uint32(c) {
		goto c
	}
	i = c
	j = h
d:
	if d == 0 {
		goto e
	}
	if i == 0 {
		k = j
		goto f
	}
e:
	z = j + -1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(b+6+z))) = uint8(F)
	k = z
f:
	A = 1
	G = Fn9165(m, l1, A, A, 0, b+6+k, 10-k)
	a = m.M
	m.G0 = b + 16
	return G
c:
	v = h + -2
	w = 65535
	x = 100
	y = base.I32_div_u_s(c&w, x)
	E = int32(*(*uint16)(unsafe.Add(a, uint32((c-y*x)&w<<1)+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(b+6+v))) = uint16(E)
	i = y
	j = v
	goto d
}
func Fn8910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, b, k, ad, g, u, ae, o, B, v, p, w, C, x, af, ag int32
	var h, D, q, y, E, F, i, j, ah, d, G, H, ai, aj, I, r int32
	var J, ak, f, al, z, K, s, am, an, L, ao, e, ap, N, c, O int32
	var aq, ar, P, Q, A, R, t, as, at, S, T, U, au, V, l, av int32
	var aw, W, X, ax, ay, n, az, aA, Y, Z int32
	var aa, ab, aB, aC int64
	ac = m.G0
	b = ac - 48
	m.G0 = b
	if l4 == 20198636 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+216)))
	if ad&255 != 0 {
		goto m
	}
	g = l1 + 144
	if k != 0 {
		goto n
	}
	u = 0
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if ae == 0 {
		goto p
	}
	if u != 0 {
		goto q
	}
	v = 0
h:
	if l3 != 0 {
		goto r
	}
	w = 1
i:
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741824 <= C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = C + 1
s:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != af {
		goto t
	}
	Fn8926(m, g)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x + 1
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ag + x*36
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
p:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
j:
	m.G0 = b + 48
	return
u:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l3 != 0 {
		goto v
	}
	y = 1
k:
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741824 <= E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	F = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	i = l0 + 8
	j = b + 12
	ah = m.G0
	d = ah - 32
	m.G0 = d
	G = Fn8818(m)
	a = m.M
	Fn8799(m, d+4, j)
	a = m.M
	if G == F {
		goto x
	}
	Fn4821(m, G)
	a = m.M
x:
	H = -1
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[153]))
	I = aj + H
	*(*int32)(unsafe.Add(a, _consts[153])) = I
	r = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if r == ai {
		goto d
	}
	if 0 < I {
		goto y
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
m:
	if k == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if D < 1073741824 {
		goto z
	}
	goto c
n:
	u = l1 + 212
	goto o
A:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(u)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= B {
		v = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	v = o
	goto h
r:
	p = Fn12722(m, l3)
	a = m.M
	if p == 0 {
		goto A
	}
	if l3 == 0 {
		w = p
		goto i
	}
	base.MemoryCopy(m, p, l2, l3)
	w = p
	goto i
v:
	q = Fn12723(m, l3)
	a = m.M
	if q == 0 {
		goto u
	}
	if l3 == 0 {
		y = q
		goto k
	}
	base.MemoryCopy(m, q, l2, l3)
	y = q
	goto k
B:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	c = b + 12
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 2 {
		goto e
	}
	if O != 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = ar
D:
	Fn12725(m, V)
	a = m.M
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l == 0 {
		goto a
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[153]))
	if av < aw {
		goto E
	}
	Fn8601(m, l)
	a = m.M
a:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ax < 1 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn12725(m, ay)
	a = m.M
F:
	n = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if n == 0 {
		goto b
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[153]))
	if az < aA {
		goto G
	}
	Fn8601(m, n)
	a = m.M
H:
	goto j
d:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ak != -1 {
		goto I
	}
	K = H
	ab = 0
J:
	s = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if s == 0 {
		goto f
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[153]))
	if am < an {
		goto K
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	goto d
f:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ao
	aB = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aB
	e = Fn12722(m, 32)
	a = m.M
	if e == 0 {
		goto L
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	aC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(N)
	m.G0 = d + 32
	goto B
M:
	Fn8633(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	f = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if f != 0 {
		goto N
	}
	aa = 1
O:
	K = f
	ab = base.I64_extend_i32_u(f)<<32 | aa
	goto J
N:
	al = *(*int32)(unsafe.Add(a, uint32(j)+20))
	z = Fn12722(m, f)
	a = m.M
	if z == 0 {
		goto M
	}
	if f == 0 {
		goto P
	}
	base.MemoryCopy(m, z, al, f)
P:
	aa = base.I64_extend_i32_u(z)
	goto O
K:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
	goto f
L:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q == 0 {
		goto Q
	}
	A = P
	R = Q
R:
	t = *(*int32)(unsafe.Add(a, uint32(A)))
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[153]))
	if as < at {
		goto S
	}
	Fn8601(m, t)
	a = m.M
g:
	U = R + -1
	if U != 0 {
		A = A + 4
		R = U
		goto R
	}
Q:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if au == 0 {
		goto e
	}
	V = P
	goto D
S:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	if T != 0 {
		goto g
	}
	Fn2144(m, t)
	a = m.M
	goto g
E:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
b:
	goto H
G:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto b
}
func Fn9084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, c, g, H, I, h, s, J, i, t, K, L, j, k int32
	var N, l, u, O, n, v, w, e, P, Q, o, f, x, y, z, R int32
	var S, T, A, p, q, B, C, U, V, W, X, D, Y, Z, aa, ab int32
	var d int32
	var r, ac, ad, E int64
	F = m.G0
	b = F - 64
	m.G0 = b
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if G == 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if H == 1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(I-h) {
		i = h
		goto d
	}
	s = 1
	Fn8631(m, c, h, 2, s, s)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = J
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = 2604
	*(*uint16)(unsafe.Add(a, uint32(t+i))) = uint16(K)
	n = i + 2
	v = t
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	o = Q
	f = n
	x = v
	y = w
f:
	if uint32(e) <= uint32(o-f) {
		A = o
		p = f
		q = x
		goto g
	}
	z = 1
	Fn8631(m, c, f, e, z, z)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = S
	p = T
	q = R
g:
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, q+p, P, e)
h:
	B = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	C = y + -1
	if C != 0 {
		o = A
		f = B
		x = q
		y = C
		goto f
	}
a:
	U = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if V == 255 {
		goto i
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	W = Fn9132(m, b+24, b+44)
	a = m.M
	if W != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	if r&255 != 3 {
		goto k
	}
	D = base.I32_wrap_i64(int64(uint64(r) >> 32))
	Y = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.T0[Y].(func(*base.Module, int32))(m, D)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
l:
	m.G0 = b + 64
	return
j:
	ab = m.G0
	d = ab - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	E = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(E)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(E)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != j {
		l = j
		goto m
	}
	k = 1
	Fn8631(m, c, j, k, k, k)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = N
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = 10
	*(*uint8)(unsafe.Add(a, uint32(u+l))) = uint8(O)
	n = l + 1
	v = u
	goto e
i:
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(aa)
	Fn9094(m, l0, c, l2, l3)
	a = m.M
	goto l
}
func Fn9112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, c, g, H, I, h, s, J, i, t, K, L, j, k int32
	var N, l, u, O, n, v, w, e, P, Q, o, f, x, y, z, R int32
	var S, T, A, p, q, B, C, U, V, W, X, D, Y, Z, aa, ab int32
	var d int32
	var r, ac, ad, E int64
	F = m.G0
	b = F - 64
	m.G0 = b
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if G == 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if H == 1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(I-h) {
		i = h
		goto d
	}
	s = 1
	Fn8631(m, c, h, 2, s, s)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = J
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = 2604
	*(*uint16)(unsafe.Add(a, uint32(t+i))) = uint16(K)
	n = i + 2
	v = t
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	o = Q
	f = n
	x = v
	y = w
f:
	if uint32(e) <= uint32(o-f) {
		A = o
		p = f
		q = x
		goto g
	}
	z = 1
	Fn8631(m, c, f, e, z, z)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = S
	p = T
	q = R
g:
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, q+p, P, e)
h:
	B = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	C = y + -1
	if C != 0 {
		o = A
		f = B
		x = q
		y = C
		goto f
	}
a:
	U = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if V == 255 {
		goto i
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	W = Fn9132(m, b+24, b+44)
	a = m.M
	if W != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	if r&255 != 3 {
		goto k
	}
	D = base.I32_wrap_i64(int64(uint64(r) >> 32))
	Y = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.T0[Y].(func(*base.Module, int32))(m, D)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
l:
	m.G0 = b + 64
	return
j:
	ab = m.G0
	d = ab - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	E = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(E)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(E)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != j {
		l = j
		goto m
	}
	k = 1
	Fn8631(m, c, j, k, k, k)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = N
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = 10
	*(*uint8)(unsafe.Add(a, uint32(u+l))) = uint8(O)
	n = l + 1
	v = u
	goto e
i:
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(aa)
	Fn9121(m, l0, c, l2, l3)
	a = m.M
	goto l
}
func Fn9150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, c, g, H, I, h, s, J, i, t, K, L, j, k int32
	var N, l, u, O, n, v, w, e, P, Q, o, f, x, y, z, R int32
	var S, T, A, p, q, B, C, U, V, W, X, D, Y, Z, aa, ab int32
	var d int32
	var r, ac, ad, E int64
	F = m.G0
	b = F - 64
	m.G0 = b
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if G == 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if H == 1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(I-h) {
		i = h
		goto d
	}
	s = 1
	Fn8631(m, c, h, 2, s, s)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = J
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = 2604
	*(*uint16)(unsafe.Add(a, uint32(t+i))) = uint16(K)
	n = i + 2
	v = t
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	o = Q
	f = n
	x = v
	y = w
f:
	if uint32(e) <= uint32(o-f) {
		A = o
		p = f
		q = x
		goto g
	}
	z = 1
	Fn8631(m, c, f, e, z, z)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = S
	p = T
	q = R
g:
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, q+p, P, e)
h:
	B = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	C = y + -1
	if C != 0 {
		o = A
		f = B
		x = q
		y = C
		goto f
	}
a:
	U = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if V == 255 {
		goto i
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	W = Fn9132(m, b+24, b+44)
	a = m.M
	if W != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	if r&255 != 3 {
		goto k
	}
	D = base.I32_wrap_i64(int64(uint64(r) >> 32))
	Y = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.T0[Y].(func(*base.Module, int32))(m, D)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
l:
	m.G0 = b + 64
	return
j:
	ab = m.G0
	d = ab - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	E = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(E)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(E)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != j {
		l = j
		goto m
	}
	k = 1
	Fn8631(m, c, j, k, k, k)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = N
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = 10
	*(*uint8)(unsafe.Add(a, uint32(u+l))) = uint8(O)
	n = l + 1
	v = u
	goto e
i:
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(aa)
	Fn9121(m, l0, c, l2, l3)
	a = m.M
	goto l
}
func Fn9218(m *base.Module, l0 int32) {
	a := m.M
	var p, h, q, i, R, r, s, S, T, U, t, V, W, j, X, Y int32
	var Z, aa, e, k, u, ab, v, w, x, y, z, A, ac, l, n, B int32
	var C, D, ad, f, E, F, g, ae, af, G, H, c, ag, ah, I, J int32
	var K, d, L, N, O, P, Q, ai, aj, ak, o, al, b int32
	_, _ = ab, ai
	p = l0 + -8
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	if h == 0 {
		goto g
	}
	q = -4
	i = l0 + q
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	r = R & q
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	s = h + 4
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S&3 | r
	T = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	t = U + 3824
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = V + -1
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = W & 1
g:
	j = *(*int32)(unsafe.Add(a, _consts[153]))
	if j <= -1 {
		goto h
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = j + 1
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if Y == X {
		goto i
	}
	Z = 0
	aa = m.G0
	e = aa - 16
	m.G0 = e
	k = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if k == 1 {
		goto j
	}
	u = k
k:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(u)
	if k != 1 {
		goto b
	}
	ab = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(v)
	if v == w {
		goto l
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[149]))
	if y == x {
		goto m
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[150]))
	ac = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = z
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(z)
	l = x
n:
	n = *(*int32)(unsafe.Add(a, uint32(A+l)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	if C != 0 {
		goto d
	}
	Fn2144(m, n)
	a = m.M
d:
	D = l + 4
	if y<<2 != D {
		l = D
		goto n
	}
	if ac == 0 {
		goto b
	}
	Fn12725(m, A)
	a = m.M
b:
	m.G0 = e + 16
i:
	f = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(f)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + -1
	if F != 1 {
		goto o
	}
	Fn8865(m, l0+64)
	a = m.M
o:
	Fn9224(m, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+60))
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[153]))
	if ae < af {
		goto p
	}
	Fn8601(m, g)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if c == 0 {
		goto a
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[153]))
	if ag < ah {
		goto q
	}
	Fn8601(m, c)
	a = m.M
r:
	K = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = K + 1
s:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if L == 0 {
		goto u
	}
	m.T0[L].(func(*base.Module, int32))(m, l0)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, _consts[159])) = Q
	if Q != 0 {
		goto f
	}
	Fn2144(m, 20217688)
	a = m.M
f:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = aj + -1
	return
u:
	al = m.G0
	b = al - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(b))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8594(m, 16780778, b+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ak = m.G0
	o = ak - 16
	m.G0 = o
	if j != -1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, o+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	u = Z
	goto k
m:
	ad = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(ad)
	goto b
l:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
	goto c
a:
	goto r
q:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
v:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9289(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var C, b, e, l, n, o, p, q, r, s, D, E, t, f, u, v int32
	var w, x, y, F, g, z, G, h, H int32
	var A, i, c, B, j, d, k int64
	C = m.G0
	b = C - 32
	m.G0 = b
	A = l0 >> 63
	i = l0 ^ A - A
	if uint64(i) < 1000 {
		f = 20
		d = i
		goto a
	}
	e = 20
	c = i
b:
	l = b + 12 + e
	n = -4
	B = 10000
	j = base.I64_div_u_s(c, B)
	o = base.I32_wrap_i64(c - j*B)
	p = 65535
	q = 100
	r = base.I32_div_u_s(o&p, q)
	s = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(r<<(uint(s)%32))+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32((o-r*q)&p<<(uint(s)%32))+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(l+-2))) = uint16(E)
	t = e + n
	if 9999999 < uint64(c) {
		e = t
		c = j
		goto b
	}
	f = t
	d = j
a:
	if uint64(d) <= 9 {
		g = f
		k = d
		goto c
	}
	u = f + -2
	v = base.I32_wrap_i64(d)
	w = 65535
	x = 100
	y = base.I32_div_u_s(v&w, x)
	F = int32(*(*uint16)(unsafe.Add(a, uint32((v-y*x)&w<<1)+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(b+12+u))) = uint16(F)
	g = u
	k = base.I64_extend_i32_u(y)
c:
	if l0 == 0 {
		goto d
	}
	if k == 0 {
		h = g
		goto e
	}
d:
	z = g + -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)<<1)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(b+12+z))) = uint8(G)
	h = z
e:
	H = Fn9165(m, l1, base.B2i32(-1 < l0), 1, 0, b+12+h, 20-h)
	a = m.M
	m.G0 = b + 32
	return H
}
func Fn9291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19615476, 11)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn9295(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
c:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn9295(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630309, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn9298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, f, l, n, o, p, q, r, s, D, E, t, g, u, v int32
	var w, x, y, F, h, z, G, i, A, H int32
	var c, d, B, j, e, k int64
	C = m.G0
	b = C - 32
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(c) < 1000 {
		g = 20
		e = c
		goto a
	}
	f = 20
	d = c
b:
	l = b + 12 + f
	n = -4
	B = 10000
	j = base.I64_div_u_s(d, B)
	o = base.I32_wrap_i64(d - j*B)
	p = 65535
	q = 100
	r = base.I32_div_u_s(o&p, q)
	s = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(r<<(uint(s)%32))+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32((o-r*q)&p<<(uint(s)%32))+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(l+-2))) = uint16(E)
	t = f + n
	if 9999999 < uint64(d) {
		f = t
		d = j
		goto b
	}
	g = t
	e = j
a:
	if uint64(e) <= 9 {
		h = g
		k = e
		goto c
	}
	u = g + -2
	v = base.I32_wrap_i64(e)
	w = 65535
	x = 100
	y = base.I32_div_u_s(v&w, x)
	F = int32(*(*uint16)(unsafe.Add(a, uint32((v-y*x)&w<<1)+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(b+12+u))) = uint16(F)
	h = u
	k = base.I64_extend_i32_u(y)
c:
	if c == 0 {
		goto d
	}
	if k == 0 {
		i = h
		goto e
	}
d:
	z = h + -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)<<1)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(b+12+z))) = uint8(G)
	i = z
e:
	A = 1
	H = Fn9165(m, l1, A, A, 0, b+12+i, 20-i)
	a = m.M
	m.G0 = b + 32
	return H
}
func Fn9320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, l, e, f, d, n, o, p, g, q, r, s, t, u, C int32
	var D, v, h, c, w, x, y, z, E, i, j, A, F, k, G int32
	B = m.G0
	b = B - 16
	m.G0 = b
	l = l0 >> 31
	e = l0 ^ l - l
	if uint32(e) < 1000 {
		h = 10
		c = e
		goto a
	}
	f = 10
	d = e
b:
	n = b + 6 + f
	o = -4
	p = 10000
	g = base.I32_div_u_s(d, p)
	q = d - g*p
	r = 65535
	s = 100
	t = base.I32_div_u_s(q&r, s)
	u = 1
	C = int32(*(*uint16)(unsafe.Add(a, uint32(t<<(uint(u)%32))+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(n+o))) = uint16(C)
	D = int32(*(*uint16)(unsafe.Add(a, uint32((q-t*s)&r<<(uint(u)%32))+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(n+-2))) = uint16(D)
	v = f + o
	if 9999999 < uint32(d) {
		f = v
		d = g
		goto b
	}
	h = v
	c = g
a:
	if 9 < uint32(c) {
		goto c
	}
	i = h
	j = c
d:
	if l0 == 0 {
		goto e
	}
	if j == 0 {
		k = i
		goto f
	}
e:
	A = i + -1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(b+6+A))) = uint8(F)
	k = A
f:
	G = Fn9165(m, l1, int32(uint32(l0^-1)>>31), 1, 0, b+6+k, 10-k)
	a = m.M
	m.G0 = b + 16
	return G
c:
	w = h + -2
	x = 65535
	y = 100
	z = base.I32_div_u_s(c&x, y)
	E = int32(*(*uint16)(unsafe.Add(a, uint32((c-z*y)&x<<1)+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(b+6+w))) = uint16(E)
	i = w
	j = z
	goto d
}
func Fn9327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, l2)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, l0)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
c:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630309, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn9336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, i, d, f, e, l, n, g, o, p, q, r, s, h int32
	var t, u, v, w, x, y, z, A, B, c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto c
	}
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if l != 0 {
		c = i
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto d
	}
	g = 1
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, g)
	a = m.M
	if o != 0 {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = Fn9162(m, p, q, d, f)
	a = m.M
	if r == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 20102543, 4)
	a = m.M
	c = B
	goto a
b:
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = x
	goto a
d:
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if s != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = Fn9162(m, t, u, b, 19630584)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	w = Fn9216(m, b, 19630309, 2)
	a = m.M
	if w != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn9558(m *base.Module, l0 int32) {
	a := m.M
	var q, i, r, j, S, s, t, T, U, V, u, W, X, k, Y, Z int32
	var aa, ab, h, l, v, ac, w, x, y, z, A, B, ad, n, o, C int32
	var D, E, ae, b, d, af, ag, F, G, e, ah, ai, H, I, f, aj int32
	var ak, J, K, al, am, an, ao, L, g, N, O, P, Q, R, ap, aq int32
	var ar, p, as, c int32
	_, _ = ac, ap
	q = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	if i == 0 {
		goto h
	}
	r = -4
	j = l0 + r
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	s = S & r
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	t = i + 4
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = T&3 | s
	U = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	u = V + 3824
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = W + -1
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = X & 1
h:
	k = *(*int32)(unsafe.Add(a, _consts[153]))
	if k <= -1 {
		goto i
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = k + 1
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if Z == Y {
		goto j
	}
	aa = 0
	ab = m.G0
	h = ab - 16
	m.G0 = h
	l = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if l == 1 {
		goto k
	}
	v = l
l:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(v)
	if l != 1 {
		goto d
	}
	ac = 0
	w = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(w)
	if w == x {
		goto m
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[149]))
	if z == y {
		goto n
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	ad = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = A
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(A)
	n = y
o:
	o = *(*int32)(unsafe.Add(a, uint32(B+n)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if D != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
e:
	E = n + 4
	if z<<2 != E {
		n = E
		goto o
	}
	if ad == 0 {
		goto d
	}
	Fn12725(m, B)
	a = m.M
d:
	m.G0 = h + 16
j:
	b = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		goto a
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[153]))
	if af < ag {
		goto p
	}
	Fn8601(m, d)
	a = m.M
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e == 0 {
		goto b
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[153]))
	if ah < ai {
		goto q
	}
	Fn8601(m, e)
	a = m.M
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f == 0 {
		goto c
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[153]))
	if aj < ak {
		goto r
	}
	Fn8601(m, f)
	a = m.M
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if al < 1 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn12725(m, am)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an < 1 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12725(m, ao)
	a = m.M
t:
	L = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = L + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+160))
	if N == 0 {
		goto w
	}
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, _consts[159])) = R
	if R != 0 {
		goto g
	}
	Fn2144(m, 20217688)
	a = m.M
g:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = aq + -1
	return
w:
	as = m.G0
	c = as - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ar = m.G0
	p = ar - 16
	m.G0 = p
	if k != -1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	v = aa
	goto l
n:
	ae = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(ae)
	goto d
m:
	Fn10203(m, h+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
q:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
r:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
x:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, c, g, H, I, h, s, J, i, t, K, L, j, k int32
	var N, l, u, O, n, v, w, e, P, Q, o, f, x, y, z, R int32
	var S, T, A, p, q, B, C, U, V, W, X, D, Y, Z, aa, ab int32
	var d int32
	var r, ac, ad, E int64
	F = m.G0
	b = F - 64
	m.G0 = b
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if G == 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if H == 1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(I-h) {
		i = h
		goto d
	}
	s = 1
	Fn8631(m, c, h, 2, s, s)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = J
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = 2604
	*(*uint16)(unsafe.Add(a, uint32(t+i))) = uint16(K)
	n = i + 2
	v = t
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	o = Q
	f = n
	x = v
	y = w
f:
	if uint32(e) <= uint32(o-f) {
		A = o
		p = f
		q = x
		goto g
	}
	z = 1
	Fn8631(m, c, f, e, z, z)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = S
	p = T
	q = R
g:
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, q+p, P, e)
h:
	B = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	C = y + -1
	if C != 0 {
		o = A
		f = B
		x = q
		y = C
		goto f
	}
a:
	U = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if V == 255 {
		goto i
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	W = Fn9132(m, b+24, b+44)
	a = m.M
	if W != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	if r&255 != 3 {
		goto k
	}
	D = base.I32_wrap_i64(int64(uint64(r) >> 32))
	Y = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.T0[Y].(func(*base.Module, int32))(m, D)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
l:
	m.G0 = b + 64
	return
j:
	ab = m.G0
	d = ab - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	E = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(E)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(E)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != j {
		l = j
		goto m
	}
	k = 1
	Fn8631(m, c, j, k, k, k)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = N
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = 10
	*(*uint8)(unsafe.Add(a, uint32(u+l))) = uint8(O)
	n = l + 1
	v = u
	goto e
i:
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(aa)
	Fn9094(m, l0, c, l2, l3)
	a = m.M
	goto l
}
func Fn9713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, d, n, f, g, e, o, p, q, h, r, s, t, u, v int32
	var D, E, w, i, c, x, y, z, A, F, j, k, B, G, l, H int32
	C = m.G0
	b = C - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = d >> 31
	f = d ^ n - n
	if uint32(f) < 1000 {
		i = 10
		c = f
		goto a
	}
	g = 10
	e = f
b:
	o = b + 6 + g
	p = -4
	q = 10000
	h = base.I32_div_u_s(e, q)
	r = e - h*q
	s = 65535
	t = 100
	u = base.I32_div_u_s(r&s, t)
	v = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(u<<(uint(v)%32))+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(o+p))) = uint16(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32((r-u*t)&s<<(uint(v)%32))+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(o+-2))) = uint16(E)
	w = g + p
	if 9999999 < uint32(e) {
		g = w
		e = h
		goto b
	}
	i = w
	c = h
a:
	if 9 < uint32(c) {
		goto c
	}
	j = c
	k = i
d:
	if d == 0 {
		goto e
	}
	if j == 0 {
		l = k
		goto f
	}
e:
	B = k + -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(b+6+B))) = uint8(G)
	l = B
f:
	H = Fn9165(m, l1, int32(uint32(d^-1)>>31), 1, 0, b+6+l, 10-l)
	a = m.M
	m.G0 = b + 16
	return H
c:
	x = i + -2
	y = 65535
	z = 100
	A = base.I32_div_u_s(c&y, z)
	F = int32(*(*uint16)(unsafe.Add(a, uint32((c-A*z)&y<<1)+uint32(_consts[160]))))
	*(*uint16)(unsafe.Add(a, uint32(b+6+x))) = uint16(F)
	j = A
	k = x
	goto d
}
func Fn9722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, F, c, d, G, e, r, H, s, I, t, u, J, v, h, K int32
	var L, N, i, o, w, O, x, P, Q, y, R, S, z, j, T, U int32
	var V, W, f, A, B, X, Y, Z, aa, k, C, ab, D, b, ac, g int32
	var l, E, n, p int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	_ = I
	q = 0
	F = m.G0
	c = F - 96
	m.G0 = c
	d = c + 8
	G = m.G0
	e = G - 48
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, _consts[162]))
	if r == q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	o = q
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.G0 = e + 48
	w = 1
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != w {
		goto f
	}
	ah = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	p = w
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = c + 96
	return
e:
	H = *(*int32)(unsafe.Add(a, _consts[162]))
	if H != 0 {
		goto c
	}
	s = Fn882(m, 16987679, 1)
	a = m.M
	if s == 0 {
		goto c
	}
	I = 0
	t = *(*int32)(unsafe.Add(a, _consts[162]))
	if t != 0 {
		goto g
	}
	u = s
h:
	*(*int32)(unsafe.Add(a, _consts[162])) = u
c:
	J = 0
	v = *(*int32)(unsafe.Add(a, _consts[162]))
	if v == J {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	o = 0
	goto a
g:
	u = t
	goto h
i:
	h = Fn4125(m)
	a = m.M
	if h == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, _consts[152]))
	if L == 2 {
		goto k
	}
	Fn8564(m, e+47)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, _consts[154]))
	if K == N {
		goto l
	}
	Fn8565(m, e+8, h)
	a = m.M
m:
	i = e + 8
	ad = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ag
	o = 1
	goto a
l:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8566(m, e+8)
	a = m.M
	goto m
n:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+36))
	y = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, l3, 1, P)
	a = m.M
	if y != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
		p = 0
		goto b
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	z = S + 88
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = R
	if j == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = *(*int32)(unsafe.Add(a, _consts[152]))
	if U == 2 {
		goto p
	}
	V = 0
	W = m.G0
	f = W - 16
	m.G0 = f
	A = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = V
	B = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 95
	X = *(*int32)(unsafe.Add(a, _consts[152]))
	if X != 2 {
		goto q
	}
	Fn4273(m, B)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = A
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if Z == Y {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = f + 16
p:
	aa = *(*int32)(unsafe.Add(a, _consts[154]))
	if T == aa {
		goto n
	}
	k = c + 56
	C = 0
	ab = m.G0
	D = 48
	b = ab - D
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(C)
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ac)
	Fn11411(m, b+36, b+47)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ao
	m.G0 = b + D
r:
	n = c + 56
	ap = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	p = 1
	goto b
o:
	g = c + 56
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto s
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11406(m, f+4)
	a = m.M
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(E)
	goto r
}
func Fn9729(m *base.Module, l0 int32) {
	a := m.M
	var q, i, r, j, V, s, t, W, X, Y, u, Z, aa, k, ab, ac int32
	var ad, ae, f, l, v, af, w, x, y, z, A, B, ag, n, o, C int32
	var D, E, ah, b, F, G, g, ai, aj, H, I, d, ak, al, J, am int32
	var K, L, an, ao, h, N, O, P, e, Q, R, S, T, U, ap, aq int32
	var ar, p, as, c int32
	_, _ = af, ap
	q = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	if i == 0 {
		goto i
	}
	r = -4
	j = l0 + r
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	s = V & r
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	t = i + 4
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = W&3 | s
	X = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	u = Y + 3824
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Z + -1
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa & 1
i:
	k = *(*int32)(unsafe.Add(a, _consts[153]))
	if k <= -1 {
		goto j
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = k + 1
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if ac == ab {
		goto k
	}
	ad = 0
	ae = m.G0
	f = ae - 16
	m.G0 = f
	l = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if l == 1 {
		goto l
	}
	v = l
m:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(v)
	if l != 1 {
		goto a
	}
	af = 0
	w = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(w)
	if w == x {
		goto n
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[149]))
	if z == y {
		goto o
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	ag = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = A
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(A)
	n = y
p:
	o = *(*int32)(unsafe.Add(a, uint32(B+n)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if D != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
e:
	E = n + 4
	if z<<2 != E {
		n = E
		goto p
	}
	if ag == 0 {
		goto a
	}
	Fn12725(m, B)
	a = m.M
a:
	m.G0 = f + 16
k:
	b = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G + -1
	if G != 1 {
		goto q
	}
	Fn9750(m, l0+60)
	a = m.M
q:
	Fn9751(m, b)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[153]))
	if ai < aj {
		goto r
	}
	Fn8601(m, g)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d == 0 {
		goto c
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[153]))
	if ak < al {
		goto s
	}
	Fn8601(m, d)
	a = m.M
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[153]))
	if an < ao {
		h = L
		goto f
	}
	Fn8601(m, L)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < P {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = P + 1
t:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if Q == 0 {
		goto v
	}
	m.T0[Q].(func(*base.Module, int32))(m, l0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, _consts[159])) = U
	if U != 0 {
		goto h
	}
	Fn2144(m, 20217688)
	a = m.M
h:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = aq + -1
	return
v:
	as = m.G0
	c = as - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ar = m.G0
	p = ar - 16
	m.G0 = p
	if k != -1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	v = ad
	goto m
o:
	ah = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(ah)
	goto a
n:
	Fn10203(m, f+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
f:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
	goto d
s:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(J < 1073741824) {
		am = *(*int32)(unsafe.Add(a, uint32(b)+60))
		h = am
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
w:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9786(m *base.Module, l0 int32) {
	a := m.M
	var d, k, l, n, F, G, o, p, H, q, b, r, s, t, I, u int32
	var v, f, g, w, x, h, y, c, i, z, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, A, ai, B, aj, ak, j, C, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, e, D, aJ, E int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + -1
	if k != 1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + -1
	if n != 1 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Fn9793(m, F, G)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + -1
	if p != 1 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn9794(m, H)
	a = m.M
i:
	if d == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q + -1
	if q != 1 {
		goto b
	}
	Fn12725(m, d)
	a = m.M
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+752))
	s = *(*int32)(unsafe.Add(a, uint32(b)+756))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto j
	}
	m.T0[t].(func(*base.Module, int32))(m, r)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if I != 0 {
		Fn12726(m, r)
		a = m.M
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+768))
	v = *(*int32)(unsafe.Add(a, uint32(b)+772))
	if v == 0 {
		goto k
	}
	f = 0
l:
	g = u + f<<6
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == 0 {
		goto m
	}
	h = w
	y = x
n:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z + -1
	if z != 1 {
		goto o
	}
	Fn9795(m, i)
	a = m.M
o:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn12725(m, K)
	a = m.M
p:
	L = *(*int32)(unsafe.Add(a, uint32(c)+616))
	switch L + 1 {
	case 0:
		goto c
	case 1:
		goto q
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+620))
	Fn12725(m, N)
	a = m.M
q:
	O = *(*int32)(unsafe.Add(a, uint32(c)+628))
	if O == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+632))
	Fn12725(m, P)
	a = m.M
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if Q == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+644))
	Fn12725(m, R)
	a = m.M
s:
	S = *(*int32)(unsafe.Add(a, uint32(c)+656))
	if S == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+660))
	Fn12725(m, T)
	a = m.M
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)+676))
	if U == 0 {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+680))
	Fn12725(m, V)
	a = m.M
u:
	W = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if W == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+692))
	Fn12725(m, X)
	a = m.M
v:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+704))
	if Y == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+708))
	Fn12725(m, Z)
	a = m.M
c:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+724))
	switch aa + 1 {
	case 0:
		goto d
	case 1:
		goto w
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+728))
	Fn12725(m, ab)
	a = m.M
w:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+736))
	if ac == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+740))
	Fn12725(m, ad)
	a = m.M
d:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if ae < 1 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+604))
	Fn12725(m, af)
	a = m.M
x:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+584))
	if ag == 2 {
		goto y
	}
	Fn9796(m, c+216)
	a = m.M
	Fn9796(m, c+408)
	a = m.M
y:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if ah == 2 {
		goto z
	}
	Fn9796(m, c+24)
	a = m.M
z:
	Fn12726(m, c)
	a = m.M
	A = y + -1
	if A != 0 {
		h = h + 4
		y = A
		goto n
	}
m:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ai != 0 {
		Fn12726(m, w)
		a = m.M
	}
	B = f + 1
	if B != v {
		f = B
		goto l
	}
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if aj != 0 {
		Fn12726(m, u)
		a = m.M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak == 2 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C + -1
	if C != 1 {
		goto A
	}
	Fn9795(m, j)
	a = m.M
A:
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if al == 0 {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12725(m, am)
	a = m.M
B:
	an = *(*int32)(unsafe.Add(a, uint32(b)+616))
	switch an + 1 {
	case 0:
		goto f
	case 1:
		goto C
	default:
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+620))
	Fn12725(m, ao)
	a = m.M
C:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+628))
	if ap == 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+632))
	Fn12725(m, aq)
	a = m.M
D:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+640))
	if ar == 0 {
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+644))
	Fn12725(m, as)
	a = m.M
E:
	at = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if at == 0 {
		goto F
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+660))
	Fn12725(m, au)
	a = m.M
F:
	av = *(*int32)(unsafe.Add(a, uint32(b)+676))
	if av == 0 {
		goto G
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+680))
	Fn12725(m, aw)
	a = m.M
G:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if ax == 0 {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+692))
	Fn12725(m, ay)
	a = m.M
H:
	az = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if az == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+708))
	Fn12725(m, aA)
	a = m.M
f:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+724))
	switch aB + 1 {
	case 0:
		goto g
	case 1:
		goto I
	default:
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+728))
	Fn12725(m, aC)
	a = m.M
I:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if aD == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+740))
	Fn12725(m, aE)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if aF < 1 {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+604))
	Fn12725(m, aG)
	a = m.M
J:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if aH == 2 {
		goto K
	}
	Fn9796(m, b+216)
	a = m.M
	Fn9796(m, b+408)
	a = m.M
K:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aI == 2 {
		goto e
	}
	Fn9796(m, b+24)
	a = m.M
e:
	Fn12726(m, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D + -1
	if D != 1 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == -1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E + -1
	if E != 1 {
		goto a
	}
	if uint32(aJ+11) < 4 {
		goto a
	}
	Fn12725(m, e)
	a = m.M
a:
	return
}
func Fn9814(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, e, a, c, f, d, g, h, j int32
	i = m.G0
	e = 96
	a = i - e
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = 19613900
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = 19612888
	f = 92
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c + f
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 19613884
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
	d = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 90
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 89
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 88
	g = 19610884
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 84
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 80
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19612872
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 91
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610632
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 68
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19613868
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 56
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = c + 93
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = a + f
	h = 11
	j = Fn9323(m, l1, 19614032, 20, 19613944, h, a+4, h)
	b = m.M
	m.G0 = a + e
	return j
}
func Fn9881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, i, d, f, e, l, n, g, o, p, q, r, s, h int32
	var t, u, v, w, x, y, z, A, B, c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == -1 {
		goto c
	}
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if l != 0 {
		c = i
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto d
	}
	g = 1
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, g)
	a = m.M
	if o != 0 {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = Fn9162(m, p, q, d, f)
	a = m.M
	if r == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 20102543, 4)
	a = m.M
	c = B
	goto a
b:
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = x
	goto a
d:
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if s != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = Fn9162(m, t, u, b, 19630584)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	w = Fn9216(m, b, 19630309, 2)
	a = m.M
	if w != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn10089(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, J, b, K, L, p, N, O, g, q, r, P, Q, R, S, s int32
	var e, T, t, u, U, c, v, h, V, i, W, X, Y, Z, j, aa int32
	var ab, w, x, y, ac, z, f, ad, A, ae, d, B, k, af, l, ag int32
	var ah, ai, aj, n, ak, al, C, D, E, am, an, o, F, G, H int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	_ = I
	I = 0
	J = m.G0
	b = J - 96
	m.G0 = b
	ao = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ao
	K = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 95
	if K == 2 {
		s = 20506260
		goto e
	}
	L = 20506256
	p = b + 48
	N = 0
	O = m.G0
	g = O - 32
	m.G0 = g
	q = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = N
	r = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ap
	Q = *(*int32)(unsafe.Add(a, _consts[164]))
	if Q != 2 {
		goto f
	}
	Fn4273(m, r)
	a = m.M
	R = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = q
	S = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if S == R {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = g + 32
	s = 20506260
e:
	e = b + 48
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = 0
	U = m.G0
	c = U - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	v = Fn1799(m, T, t, c+44)
	a = m.M
	if v < u {
		goto g
	}
	if v == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8690(m, c, h)
	a = m.M
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V == 0 {
		goto i
	}
	aq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = at
	w = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
a:
	m.G0 = c + 96
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ac != 1 {
		goto k
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
l:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	H = 1
m:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	m.G0 = b + 96
	return
f:
	Fn8670(m, L, g+8)
	a = m.M
	goto c
n:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ab)
	w = 0
	goto j
h:
	aa = 512
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aa)
	goto a
g:
	i = Fn4125(m)
	a = m.M
	if i == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = *(*int32)(unsafe.Add(a, _consts[152]))
	if X == 2 {
		goto p
	}
	Fn8564(m, c+95)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, _consts[154]))
	if W == Y {
		goto n
	}
	Fn8565(m, c+56, i)
	a = m.M
q:
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Z)
	j = c + 56
	au = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ax
	goto a
o:
	Fn8566(m, c+56)
	a = m.M
	goto q
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if z != 2 {
		o = z
		goto d
	}
	if l2 == 0 {
		o = 2
		goto d
	}
	f = b + 8
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = 0
	ae = m.G0
	d = ae - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = A
	B = Fn1799(m, ad, t, d+44)
	a = m.M
	if B < A {
		goto r
	}
	if B == 0 {
		goto s
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, k)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if af == 0 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aF
	C = 1
u:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
b:
	m.G0 = d + 96
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if am != 0 {
		goto l
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	o = an
d:
	F = 0
	if o&255 == 2 {
		goto v
	}
	G = o
w:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(G)
	H = F
	goto m
x:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(al)
	C = 0
	goto u
s:
	ak = 512
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ak)
	goto b
r:
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = *(*int32)(unsafe.Add(a, _consts[152]))
	if ah == 2 {
		goto z
	}
	Fn8564(m, d+95)
	a = m.M
z:
	ai = *(*int32)(unsafe.Add(a, _consts[154]))
	if ag == ai {
		goto x
	}
	Fn8565(m, d+56, l)
	a = m.M
A:
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aj)
	n = d + 56
	aG = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aJ
	goto b
y:
	Fn8566(m, d+56)
	a = m.M
	goto A
v:
	G = F
	goto w
}
func Fn10102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, k, j, l, x, y, n, f, z, A, B, C, d, o, p int32
	var D, E, F, G, g, q, H, r, b, I, e, h, s, i, t, u int32
	var v int32
	var J, K, L, N, O, P, Q, R int64
	w = m.G0
	c = w - 64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	j = 0
	l = Fn873(m, l2, c+12, -2147483647, j)
	a = m.M
	if l == j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	t = j
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	if v != 0 {
		goto a
	}
	Fn2144(m, l2)
	a = m.M
a:
	m.G0 = c + 64
	return
d:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	n = y + 88
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	if f == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, _consts[152]))
	if A == 2 {
		goto g
	}
	B = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = B
	p = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 63
	D = *(*int32)(unsafe.Add(a, _consts[152]))
	if D != 2 {
		goto h
	}
	Fn4273(m, p)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = o
	F = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if F == E {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 16
g:
	G = *(*int32)(unsafe.Add(a, _consts[154]))
	if z == G {
		goto i
	}
	g = c + 24
	q = 0
	H = m.G0
	r = 48
	b = H - r
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(q)
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(I)
	Fn11411(m, b+36, b+47)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	m.G0 = b + r
j:
	i = c + 24
	O = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	t = 1
	goto e
i:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = c + 24
	h = Fn12722(m, 8)
	a = m.M
	if h != 0 {
		goto k
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11406(m, d+4)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(s)
	goto j
}
func Fn10346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, p, O, P, Q, c, R, q, S, r, T, s, U, t, V int32
	var u, W, v, X, w, Y, x, e, b, Z, aa, f, y, ab, g, z int32
	var ac, h, A, ad, i, B, ae, j, C, af, k, D, ag, l, E, ah int32
	var n, F, G, o, d, ai, aj, H, I, J, K int32
	_, _, _, _, _, _, _ = ab, ac, ad, ae, af, ag, ah
	if uint32(l1+-2) < 62 {
		goto f
	}
	if -1 < l1 {
		goto g
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, N, 16907809)
	a = m.M
	c = L
d:
	if c != 0 {
		K = c
		goto e
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11121(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return K
f:
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = R
	if q != 0 {
		b = q
		goto a
	}
	S = 0
	r = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = S
	if r != 0 {
		b = r
		goto a
	}
	T = 0
	s = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = T
	if s != 0 {
		b = s
		goto a
	}
	U = 0
	t = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, _consts[168])) = U
	if t != 0 {
		b = t
		goto a
	}
	V = 0
	u = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = V
	if u != 0 {
		b = u
		goto a
	}
	W = 0
	v = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = W
	if v != 0 {
		b = v
		goto a
	}
	X = 0
	w = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = X
	if w != 0 {
		b = w
		goto a
	}
	Y = 0
	x = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, _consts[172])) = Y
	if x != 0 {
		b = x
		goto a
	}
	e = Fn12723(m, 40)
	a = m.M
	if e == 0 {
		goto h
	}
	Fn11346(m, e)
	a = m.M
	b = e
a:
	Z = 0
	aa = Fn11347(m, b, l0, l1, Z)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[165]))
	if f != 0 {
		goto i
	}
	y = b
j:
	*(*int32)(unsafe.Add(a, _consts[165])) = y
	if f == 0 {
		goto b
	}
	ab = 0
	g = *(*int32)(unsafe.Add(a, _consts[166]))
	if g != 0 {
		goto k
	}
	z = b
l:
	*(*int32)(unsafe.Add(a, _consts[166])) = z
	if g == 0 {
		goto b
	}
	ac = 0
	h = *(*int32)(unsafe.Add(a, _consts[167]))
	if h != 0 {
		goto m
	}
	A = b
n:
	*(*int32)(unsafe.Add(a, _consts[167])) = A
	if h == 0 {
		goto b
	}
	ad = 0
	i = *(*int32)(unsafe.Add(a, _consts[168]))
	if i != 0 {
		goto o
	}
	B = b
p:
	*(*int32)(unsafe.Add(a, _consts[168])) = B
	if i == 0 {
		goto b
	}
	ae = 0
	j = *(*int32)(unsafe.Add(a, _consts[169]))
	if j != 0 {
		goto q
	}
	C = b
r:
	*(*int32)(unsafe.Add(a, _consts[169])) = C
	if j == 0 {
		goto b
	}
	af = 0
	k = *(*int32)(unsafe.Add(a, _consts[170]))
	if k != 0 {
		goto s
	}
	D = b
t:
	*(*int32)(unsafe.Add(a, _consts[170])) = D
	if k == 0 {
		goto b
	}
	ag = 0
	l = *(*int32)(unsafe.Add(a, _consts[171]))
	if l != 0 {
		goto u
	}
	E = b
v:
	*(*int32)(unsafe.Add(a, _consts[171])) = E
	if l == 0 {
		goto b
	}
	ah = 0
	n = *(*int32)(unsafe.Add(a, _consts[172]))
	if n != 0 {
		goto w
	}
	F = b
x:
	*(*int32)(unsafe.Add(a, _consts[172])) = F
	if n == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+32)))
	o = 8
y:
	d = *(*int32)(unsafe.Add(a, uint32(G+o)))
	if d == 0 {
		goto c
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[153]))
	if ai < aj {
		goto z
	}
	Fn8601(m, d)
	a = m.M
c:
	J = o + 16
	if J != 262152 {
		o = J
		goto y
	}
	Fn12725(m, G)
	a = m.M
	Fn12725(m, b)
	a = m.M
b:
	K = aa
	goto e
g:
	if l0 != 0 {
		p = 0
		O = Fn3050(m, l0, l1, 1, p, p)
		a = m.M
		c = O
		goto d
	}
	if l1 == 0 {
		c = 20275416
		goto d
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, Q, 16907861)
	a = m.M
	c = P
	goto d
i:
	y = f
	goto j
k:
	z = g
	goto l
m:
	A = h
	goto n
o:
	B = i
	goto p
q:
	C = j
	goto r
s:
	D = k
	goto t
u:
	E = l
	goto v
w:
	F = n
	goto x
z:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
}
func Fn10359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, B, C, o, D, E, p, i, F, G, H, I, e, q, r int32
	var J, K, L, N, j, s, O, t, b, P, u, f, k, v, l, Q int32
	var g, n, w, R, h, S, x, y, z, d int32
	var T, U, V, W int64
	A = m.G0
	c = A - 48
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	o = Fn586(m, C, B, l1)
	a = m.M
	if -1 < o {
		goto c
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	p = E + 88
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	if i == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = *(*int32)(unsafe.Add(a, _consts[152]))
	if G == 2 {
		goto e
	}
	H = 0
	I = m.G0
	e = I - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = H
	r = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 47
	J = *(*int32)(unsafe.Add(a, _consts[152]))
	if J != 2 {
		goto f
	}
	Fn4273(m, r)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = q
	L = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if L == K {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = e + 16
e:
	N = *(*int32)(unsafe.Add(a, _consts[154]))
	if F == N {
		goto g
	}
	j = c + 8
	s = 0
	O = m.G0
	t = 48
	b = O - t
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(s)
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(P)
	Fn11411(m, b+36, b+47)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = W
	m.G0 = b + t
h:
	l = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Q == l {
		d = l
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if n == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w == 0 {
		goto j
	}
	m.T0[w].(func(*base.Module, int32))(m, n)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if R == 0 {
		d = l
		goto a
	}
	Fn12726(m, n)
	a = m.M
	d = l
a:
	m.G0 = c + 48
	return d
g:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if o == 1 {
		goto k
	}
	z = 0
l:
	d = z
	goto a
d:
	u = 8
	f = c + u
	k = Fn12722(m, u)
	a = m.M
	if k != 0 {
		goto m
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11406(m, e+4)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765396
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	goto h
i:
	h = 0
	S = *(*int32)(unsafe.Add(a, _consts[153]))
	if !(h < S) {
		Fn8601(m, g)
		a = m.M
		d = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		d = h
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		d = h
		goto a
	}
	Fn2144(m, g)
	a = m.M
	d = h
	goto a
k:
	z = l0
	goto l
}
func Fn10413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, s, b, g, t, u, h, v, i, w, e, n, f, o, j, k int32
	var l, x, c, y, z, d, A int32
	var p, q, B, C int64
	r = l1
	s = m.G0
	b = s - 32
	m.G0 = b
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	g = base.I32_wrap_i64(q)
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.I32_wrap_i64(p) != t {
		x = m.G0
		c = x - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 81
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590536
		y = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(y)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19590576
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
		Fn11145(m, c+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if u == -1 {
			z = m.G0
			d = z - 32
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+16)) = 81
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19590479
			A = 1
			*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(A)
			*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19590520
			*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
			Fn11145(m, d+20)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			h = 0
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
			v = Fn1785(m, g, b+8|4, b+24, b+28, h)
			a = m.M
			if v != 0 {
				i = -1
				w = *(*int32)(unsafe.Add(a, uint32(b)+20))
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + i
				e = *(*int32)(unsafe.Add(a, uint32(b)+24))
				n = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < n {
				} else {
					*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
				}
				f = *(*int32)(unsafe.Add(a, uint32(b)+28))
				o = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < o {
					j = f
					k = i
					l = e
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
					j = f
					k = i
					l = e
				}
			} else {
				j = g
				k = -2
				l = 0
			}
			B = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(l0)+48)) = B
			C = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = C
			*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(r)
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
			*(*int32)(unsafe.Add(a, uint32(l0))) = k
			m.G0 = b + 32
			return
		}
	}
}
func Fn10433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, G, c, d, H, e, r, I, s, J, t, u, K, v, h, L int32
	var N, O, i, o, w, P, x, y, Q, R, z, S, T, A, j, U int32
	var V, W, X, f, B, C, Y, Z, aa, ab, k, D, ac, E, b, ad int32
	var g, l, F, n, p int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	_ = J
	q = 0
	G = m.G0
	c = G - 96
	m.G0 = c
	d = c + 8
	H = m.G0
	e = H - 48
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, _consts[162]))
	if r == q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	o = q
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.G0 = e + 48
	w = 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P != w {
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	p = w
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = c + 96
	return
e:
	I = *(*int32)(unsafe.Add(a, _consts[162]))
	if I != 0 {
		goto c
	}
	s = Fn882(m, 16987679, 1)
	a = m.M
	if s == 0 {
		goto c
	}
	J = 0
	t = *(*int32)(unsafe.Add(a, _consts[162]))
	if t != 0 {
		goto g
	}
	u = s
h:
	*(*int32)(unsafe.Add(a, _consts[162])) = u
c:
	K = 0
	v = *(*int32)(unsafe.Add(a, _consts[162]))
	if v == K {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	o = 0
	goto a
g:
	u = t
	goto h
i:
	h = Fn4125(m)
	a = m.M
	if h == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, _consts[152]))
	if N == 2 {
		goto k
	}
	Fn8564(m, e+47)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, _consts[154]))
	if L == O {
		goto l
	}
	Fn8565(m, e+8, h)
	a = m.M
m:
	i = e + 8
	ae = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ah
	o = 1
	goto a
l:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8566(m, e+8)
	a = m.M
	goto m
n:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = 255
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = *(*int32)(unsafe.Add(a, uint32(y)+24))
	z = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2&x, l3&x, Q)
	a = m.M
	if z != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
		p = 0
		goto b
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	A = T + 88
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	if j == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = *(*int32)(unsafe.Add(a, _consts[152]))
	if V == 2 {
		goto p
	}
	W = 0
	X = m.G0
	f = X - 16
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = W
	C = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 95
	Y = *(*int32)(unsafe.Add(a, _consts[152]))
	if Y != 2 {
		goto q
	}
	Fn4273(m, C)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = B
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if aa == Z {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = f + 16
p:
	ab = *(*int32)(unsafe.Add(a, _consts[154]))
	if U == ab {
		goto n
	}
	k = c + 56
	D = 0
	ac = m.G0
	E = 48
	b = ac - E
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(D)
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ad)
	Fn11411(m, b+36, b+47)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ap
	m.G0 = b + E
r:
	n = c + 56
	aq = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	p = 1
	goto b
o:
	g = c + 56
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto s
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11406(m, f+4)
	a = m.M
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(F)
	goto r
}
func Fn10590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var G, c, j, H, I, d, k, u, J, v, l, w, K, L, N, O int32
	var x, y, P, f, Q, R, S, n, b, z, A, T, U, g, V, h int32
	var i, o, B, e, C, W, p, q, r, s, D, t, E, F int32
	var X int64
	var Y float64
	_ = Q
	G = m.G0
	c = G - 96
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	if j != H {
		goto b
	}
	I = m.G0
	d = I - 16
	m.G0 = d
	k = 4
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	J = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	v = u << 1
	if uint32(k) < uint32(v) {
		goto f
	}
	l = k
g:
	w = 4
	Fn11412(m, d+k, u, J, l, w, w)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K != 1 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, L, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = 1
	y = j + x
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = y
	P = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(P+j<<2))) = l5
	if l1 != x {
		goto i
	}
	if uint32(l2) < uint32(y) {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
k:
	m.G0 = c + 96
	return
f:
	l = v
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = O
	m.G0 = d + 16
	goto b
l:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = Fn12723(m, 5)
	a = m.M
	if f == 0 {
		goto m
	}
	Q = 0
	R = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	n = Fn12723(m, 72)
	a = m.M
	if n == 0 {
		goto l
	}
	b = c + 80
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if z < 0 {
		goto n
	}
	A = 3
o:
	switch A {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
a:
	F = c + 8
	Fn10560(m, F, c+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l6
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 6442450970
	base.MemoryCopy(m, n, F, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto k
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	goto a
c:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8633(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8633(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	if E < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	goto a
u:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
	if 0 <= D {
		goto w
	}
	goto c
t:
	B = -1
	e = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if W != B {
		goto z
	}
	q = C
	r = B
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	Y = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = Y
	goto a
r:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g != 0 {
		goto A
	}
	o = 4
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(T)
	goto a
n:
	A = z ^ -2147483648
	goto o
A:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	h = g << 2
	i = Fn12722(m, h)
	a = m.M
	if i == 0 {
		goto y
	}
	if h == 0 {
		o = i
		goto e
	}
	base.MemoryCopy(m, i, V, h)
	o = i
	goto e
z:
	if e == 0 {
		q = 1
		r = 0
		goto d
	}
	p = Fn12722(m, e)
	a = m.M
	if p == 0 {
		goto x
	}
	if e == 0 {
		goto B
	}
	base.MemoryCopy(m, p, C, e)
B:
	q = p
	r = e
	goto d
}
func Fn10593(m *base.Module, l0 int32) {
	a := m.M
	var o, e, p, f, g, b, q, r, h, i, c, s, t, j, k, d int32
	var u, v, l, n int32
	o = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, _consts[153]))
	if o < p {
		goto e
	}
	Fn8601(m, e)
	a = m.M
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[153]))
	if q < r {
		goto f
	}
	Fn8601(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[153]))
	if s < t {
		goto g
	}
	Fn8601(m, c)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto c
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[153]))
	if u < v {
		goto h
	}
	Fn8601(m, d)
	a = m.M
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		goto d
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	if g != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
f:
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
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
c:
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
}
func Fn10613(m *base.Module, l0 int32) {
	a := m.M
	var p, g, q, h, S, r, s, T, U, V, t, W, X, i, Y, Z int32
	var aa, ab, e, j, u, ac, v, w, x, y, z, A, ad, k, l, B int32
	var C, D, ae, E, n, c, f, af, ag, F, G, ah, ai, H, I, J int32
	var K, aj, L, d, N, O, P, Q, R, ak, al, am, o, an, b int32
	_, _ = ac, ak
	p = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if g == 0 {
		goto h
	}
	q = -4
	h = l0 + q
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	r = S & q
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	s = g + 4
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = T&3 | r
	U = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	t = V + 3824
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = W + -1
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X & 1
h:
	i = *(*int32)(unsafe.Add(a, _consts[153]))
	if i <= -1 {
		goto i
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = i + 1
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if Z == Y {
		goto j
	}
	aa = 0
	ab = m.G0
	e = ab - 16
	m.G0 = e
	j = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if j == 1 {
		goto k
	}
	u = j
l:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(u)
	if j != 1 {
		goto b
	}
	ac = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(v)
	if v == w {
		goto m
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[149]))
	if y == x {
		goto n
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[150]))
	ad = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = z
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(z)
	k = x
o:
	l = *(*int32)(unsafe.Add(a, uint32(A+k)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if C != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	D = k + 4
	if y<<2 != D {
		k = D
		goto o
	}
	if ad == 0 {
		goto b
	}
	Fn12725(m, A)
	a = m.M
b:
	m.G0 = e + 16
j:
	E = l0 + 8
	n = l0 + 228
	c = *(*int32)(unsafe.Add(a, uint32(E)+216))
	if c == 0 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[153]))
	if af < ag {
		goto q
	}
	Fn8601(m, c)
	a = m.M
d:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[153]))
	if ah < ai {
		goto e
	}
	Fn8601(m, f)
	a = m.M
a:
	aj = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if aj == 2 {
		goto r
	}
	Fn10420(m, l0+24)
	a = m.M
r:
	L = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < L {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = L + 1
s:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if N == 0 {
		goto u
	}
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, _consts[159])) = R
	if R != 0 {
		goto g
	}
	Fn2144(m, 20217688)
	a = m.M
g:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = al + -1
	return
u:
	an = m.G0
	b = an - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(b))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8594(m, 16780778, b+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	am = m.G0
	o = am - 16
	m.G0 = o
	if i != -1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, o+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	u = aa
	goto l
n:
	ae = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(ae)
	goto b
m:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + -1
	if K != 1 {
		goto a
	}
	Fn9647(m, n)
	a = m.M
	goto a
e:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
v:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10623(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, i, u, e, b, j, k, l, f, v, c, g, n, w, o, h int32
	var x, y, z, A, p, B, q, d, r int32
	var s, C, D, E, F, G int64
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		goto a
	}
	s = base.I64_extend_i32_u(l2)
	b = i + 56
	j = e * 72
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == -1 {
		goto f
	}
	l = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f != k {
		goto b
	}
	v = m.G0
	c = v - 16
	m.G0 = c
	g = 4
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = n << 1
	if uint32(g) < uint32(o) {
		goto g
	}
	h = g
h:
	Fn8635(m, c+g, n, w, h, 8, 16)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
c:
	r = j + -72
	if r != 0 {
		b = b + 72
		j = r
		goto e
	}
	goto a
f:
	d = Fn12723(m, 48)
	a = m.M
	if d == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = f + 1
	p = 4
	B = *(*int32)(unsafe.Add(a, uint32(b+p)))
	q = B + f<<(uint(p)%32)
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	goto c
g:
	h = o
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	m.G0 = c + 16
	goto b
}
func Fn10643(m *base.Module, l0 int32) {
	a := m.M
	var r, j, s, k, V, t, u, W, X, Y, v, Z, aa, l, ab, ac int32
	var ad, ae, g, n, w, af, x, y, z, A, B, C, ag, o, p, D int32
	var E, F, ah, h, ai, i, aj, G, H, c, ak, al, I, J, d, am int32
	var an, K, L, e, ao, ap, N, O, P, f, Q, R, S, T, U, aq int32
	var ar, as, q, at, b int32
	_, _ = af, aq
	r = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	if j == 0 {
		goto i
	}
	s = -4
	k = l0 + s
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	t = V & s
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	u = j + 4
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = W&3 | t
	X = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	v = Y + 3824
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + -1
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aa & 1
i:
	l = *(*int32)(unsafe.Add(a, _consts[153]))
	if l <= -1 {
		goto j
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = l + 1
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if ac == ab {
		goto k
	}
	ad = 0
	ae = m.G0
	g = ae - 16
	m.G0 = g
	n = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if n == 1 {
		goto l
	}
	w = n
m:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(w)
	if n != 1 {
		goto d
	}
	af = 0
	x = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(x)
	if x == y {
		goto n
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[149]))
	if A == z {
		goto o
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[150]))
	ag = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = B
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(B)
	o = z
p:
	p = *(*int32)(unsafe.Add(a, uint32(C+o)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	if E != 0 {
		goto f
	}
	Fn2144(m, p)
	a = m.M
f:
	F = o + 4
	if A<<2 != F {
		o = F
		goto p
	}
	if ag == 0 {
		goto d
	}
	Fn12725(m, C)
	a = m.M
d:
	m.G0 = g + 16
k:
	h = l0 + 8
	ai = 0
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, _consts[153]))
	if ai < aj {
		goto q
	}
	Fn8601(m, i)
	a = m.M
e:
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c == 0 {
		goto a
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[153]))
	if ak < al {
		goto r
	}
	Fn8601(m, c)
	a = m.M
a:
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d == 0 {
		goto b
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[153]))
	if am < an {
		goto s
	}
	Fn8601(m, d)
	a = m.M
b:
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e == 0 {
		goto c
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[153]))
	if ao < ap {
		goto t
	}
	Fn8601(m, e)
	a = m.M
u:
	P = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < P {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = P + 1
v:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if Q == 0 {
		goto x
	}
	m.T0[Q].(func(*base.Module, int32))(m, l0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, _consts[159])) = U
	if U != 0 {
		goto h
	}
	Fn2144(m, 20217688)
	a = m.M
h:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = ar + -1
	return
x:
	at = m.G0
	b = at - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(b))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8594(m, 16780778, b+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	as = m.G0
	q = as - 16
	m.G0 = q
	if l != -1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, q+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = ad
	goto m
o:
	ah = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(ah)
	goto d
n:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
	goto e
r:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
s:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
c:
	goto u
t:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
y:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10652(m *base.Module, l0 int32) {
	a := m.M
	var s, j, t, k, Z, u, v, aa, ab, ac, w, ad, ae, l, af, ag int32
	var ah, ai, i, n, x, aj, y, z, A, B, C, D, ak, o, p, E int32
	var F, G, al, b, am, an, H, I, d, ao, ap, J, K, e, aq, ar int32
	var L, N, f, as, at, O, P, g, au, av, Q, R, aw, q, S, ax int32
	var T, h, U, V, W, X, Y, ay, az, aA, r, aB, c int32
	_, _ = aj, ay
	s = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	if j == 0 {
		goto j
	}
	t = -4
	k = l0 + t
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	u = Z & t
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	v = j + 4
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aa&3 | u
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	w = ac + 3824
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ad + -1
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ae & 1
j:
	l = *(*int32)(unsafe.Add(a, _consts[153]))
	if l <= -1 {
		goto k
	}
	af = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = l + 1
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if ag == af {
		goto l
	}
	ah = 0
	ai = m.G0
	i = ai - 16
	m.G0 = i
	n = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if n == 1 {
		goto m
	}
	x = n
n:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(x)
	if n != 1 {
		goto e
	}
	aj = 0
	y = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(y)
	if y == z {
		goto o
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[149]))
	if B == A {
		goto p
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[150]))
	ak = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = C
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(C)
	o = A
q:
	p = *(*int32)(unsafe.Add(a, uint32(D+o)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F != 0 {
		goto g
	}
	Fn2144(m, p)
	a = m.M
g:
	G = o + 4
	if B<<2 != G {
		o = G
		goto q
	}
	if ak == 0 {
		goto e
	}
	Fn12725(m, D)
	a = m.M
e:
	m.G0 = i + 16
l:
	b = l0 + 8
	am = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if am == 0 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn12725(m, an)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+164))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + -1
	if I != 1 {
		goto s
	}
	Fn9750(m, l0+172)
	a = m.M
s:
	d = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if d == 0 {
		goto a
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[153]))
	if ao < ap {
		goto t
	}
	Fn8601(m, d)
	a = m.M
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if e == 0 {
		goto b
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[153]))
	if aq < ar {
		goto u
	}
	Fn8601(m, e)
	a = m.M
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if f == 0 {
		goto c
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[153]))
	if as < at {
		goto v
	}
	Fn8601(m, f)
	a = m.M
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if g == 0 {
		goto d
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[153]))
	if au < av {
		goto w
	}
	Fn8601(m, g)
	a = m.M
d:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		goto f
	}
	S = q << 3
	if S+q == -17 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, ax-S+-8)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < T {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = T + 1
x:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+160))
	if U == 0 {
		goto z
	}
	m.T0[U].(func(*base.Module, int32))(m, l0)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto h
	}
	Fn2144(m, h)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, _consts[159])) = Y
	if Y != 0 {
		goto i
	}
	Fn2144(m, 20217688)
	a = m.M
i:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = az + -1
	return
z:
	aB = m.G0
	c = aB - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aA = m.G0
	r = aA - 16
	m.G0 = r
	if l != -1 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, r+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	x = ah
	goto n
p:
	al = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(al)
	goto e
o:
	Fn10203(m, i+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
u:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
v:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
w:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	goto d
A:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10831(m *base.Module, l0 int32) {
	a := m.M
	var p, h, q, i, Q, r, s, R, S, T, t, U, V, j, W, X int32
	var Y, Z, e, k, u, aa, v, w, x, y, z, A, ab, l, n, B int32
	var C, D, ac, c, ad, f, ae, E, af, F, G, ag, ah, g, H, I int32
	var J, d, K, L, N, O, P, ai, aj, ak, o, al, b int32
	_, _ = aa, ai
	p = l0 + -8
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	if h == 0 {
		goto h
	}
	q = -4
	i = l0 + q
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = Q & q
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	s = h + 4
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = R&3 | r
	S = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	t = T + 3824
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = U + -1
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V & 1
h:
	j = *(*int32)(unsafe.Add(a, _consts[153]))
	if j <= -1 {
		goto i
	}
	W = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = j + 1
	X = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if X == W {
		goto j
	}
	Y = 0
	Z = m.G0
	e = Z - 16
	m.G0 = e
	k = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if k == 1 {
		goto k
	}
	u = k
l:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(u)
	if k != 1 {
		goto a
	}
	aa = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(v)
	if v == w {
		goto m
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[149]))
	if y == x {
		goto n
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[150]))
	ab = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = z
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(z)
	l = x
o:
	n = *(*int32)(unsafe.Add(a, uint32(A+l)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	if C != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
b:
	D = l + 4
	if y<<2 != D {
		l = D
		goto o
	}
	if ab == 0 {
		goto a
	}
	Fn12725(m, A)
	a = m.M
a:
	m.G0 = e + 16
j:
	c = l0 + 8
	ad = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+200))
	ae = *(*int32)(unsafe.Add(a, _consts[153]))
	if ad < ae {
		goto p
	}
	Fn8601(m, f)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(c)+212))
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[153]))
	if ag < ah {
		g = G
		goto d
	}
	Fn8601(m, G)
	a = m.M
e:
	Fn10420(m, c)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = J + 1
r:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if K == 0 {
		goto t
	}
	m.T0[K].(func(*base.Module, int32))(m, l0)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, _consts[159])) = P
	if P != 0 {
		goto g
	}
	Fn2144(m, 20217688)
	a = m.M
g:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = aj + -1
	return
t:
	al = m.G0
	b = al - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(b))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8594(m, 16780778, b+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ak = m.G0
	o = ak - 16
	m.G0 = o
	if j != -1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, o+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	u = Y
	goto l
n:
	ac = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(ac)
	goto a
m:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
	Fn10420(m, c)
	a = m.M
	goto q
p:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(E < 1073741824) {
		af = *(*int32)(unsafe.Add(a, uint32(c)+212))
		g = af
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
u:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10929(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, b, g, H, I, J, K, e, h, q, L, r, s, t, u, v int32
	var w, N, i, j, x, y, z, O, P, Q, R, A, S, T, k, l int32
	var U, V, B, W, X, Y, c, Z, n, C, aa, ab, D, f, E, F int32
	var ac, d, ad, ae, o, af, ag, ah, p int32
	_, _ = L, af
	G = m.G0
	b = G - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[153]))
	if g <= -1 {
		goto f
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = g + 1
	I = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if I == H {
		goto g
	}
	J = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if h == 1 {
		goto h
	}
	q = h
i:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(q)
	if h != 1 {
		goto b
	}
	L = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(r)
	if r == s {
		goto j
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[149]))
	if u == t {
		goto k
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[150]))
	N = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = v
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(v)
	i = t
l:
	j = *(*int32)(unsafe.Add(a, uint32(w+i)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	z = i + 4
	if u<<2 != z {
		i = z
		goto l
	}
	if N == 0 {
		goto b
	}
	Fn12725(m, w)
	a = m.M
b:
	m.G0 = e + 16
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if R != 0 {
		goto m
	}
	A = 0
n:
	Fn9385(m, b+8, P, Q, A)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < l {
		goto p
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, V, 16907809)
	a = m.M
	c = U
c:
	if c == 0 {
		goto q
	}
	if T == 0 {
		o = c
		goto e
	}
	Fn12726(m, k)
	a = m.M
	o = c
e:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = ag + -1
	m.G0 = b + 48
	return o
q:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G0
	p = ah - 16
	m.G0 = p
	if g != -1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = J
	goto i
k:
	O = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(O)
	goto b
j:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	A = l0 + 60
	goto n
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Z != 1 {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C != 0 {
		goto t
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	D = ab + 88
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	if f == aa {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	o = 0
	goto e
p:
	if k != 0 {
		B = 0
		W = Fn3050(m, k, l, 1, B, B)
		a = m.M
		c = W
		goto c
	}
	if l == 0 {
		c = 20275416
		goto c
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, Y, 16907861)
	a = m.M
	c = X
	goto c
t:
	ad = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn8567(m, C, ad, ae)
	a = m.M
	goto a
s:
	ac = m.G0
	d = ac - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, g, H, I, J, K, e, h, q, L, r, s, t, u, v int32
	var w, N, i, j, x, y, z, O, P, Q, R, A, S, T, k, l int32
	var U, V, B, W, X, Y, c, Z, n, C, aa, ab, D, f, E, F int32
	var ac, d, ad, ae, o, af, ag, ah, p int32
	_, _ = L, af
	G = m.G0
	b = G - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[153]))
	if g <= -1 {
		goto f
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = g + 1
	I = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if I == H {
		goto g
	}
	J = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if h == 1 {
		goto h
	}
	q = h
i:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(q)
	if h != 1 {
		goto b
	}
	L = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(r)
	if r == s {
		goto j
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[149]))
	if u == t {
		goto k
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[150]))
	N = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = v
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(v)
	i = t
l:
	j = *(*int32)(unsafe.Add(a, uint32(w+i)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	z = i + 4
	if u<<2 != z {
		i = z
		goto l
	}
	if N == 0 {
		goto b
	}
	Fn12725(m, w)
	a = m.M
b:
	m.G0 = e + 16
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if R != 0 {
		goto m
	}
	A = 0
n:
	Fn9385(m, b+8, P, Q, A)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < l {
		goto p
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, V, 16907809)
	a = m.M
	c = U
c:
	if c == 0 {
		goto q
	}
	if T == 0 {
		o = c
		goto e
	}
	Fn12726(m, k)
	a = m.M
	o = c
e:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = ag + -1
	m.G0 = b + 48
	return o
q:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G0
	p = ah - 16
	m.G0 = p
	if g != -1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = J
	goto i
k:
	O = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(O)
	goto b
j:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	A = l0 + 60
	goto n
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Z != 1 {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C != 0 {
		goto t
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	D = ab + 88
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	if f == aa {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	o = 0
	goto e
p:
	if k != 0 {
		B = 0
		W = Fn3050(m, k, l, 1, B, B)
		a = m.M
		c = W
		goto c
	}
	if l == 0 {
		c = 20275416
		goto c
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, Y, 16907861)
	a = m.M
	c = X
	goto c
t:
	ad = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn8567(m, C, ad, ae)
	a = m.M
	goto a
s:
	ac = m.G0
	d = ac - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10947(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, o, l, h, p, q, f, r, i, s, g, t, u, j int32
	var k, v, e int32
	var n int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if d == 0 {
		goto c
	}
	if uint32(d) < uint32(b) {
		goto e
	}
	if b == d {
		goto c
	}
f:
	Fn11158(m, c, b, d, b, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = 0
	if 3 <= uint32(b-d) {
		goto g
	}
	j = d
	k = l
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
e:
	o = int32(*(*int8)(unsafe.Add(a, uint32(c+d))))
	if o < -64 {
		goto f
	}
	goto c
b:
	Fn11158(m, c, b, i, g, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = m.G0
	e = v - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	n = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 20105548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = c + d
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if (p^12090|(q^47))&65535 != 0 {
		j = h
		k = l
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if f == b {
		j = h
		k = l
		goto a
	}
	if uint32(b) <= uint32(f) {
		goto h
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	if r != 58 {
		j = h
		k = l
		goto a
	}
	i = f + 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	g = s + -1
	if uint32(g) <= uint32(f) {
		goto b
	}
	if uint32(b) < uint32(g) {
		goto b
	}
	if i == b {
		goto d
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(c+i))))
	if t < -64 {
		goto b
	}
	if g == b {
		goto d
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(c+g))))
	if u <= -65 {
		goto b
	}
d:
	j = g - i
	k = c + i
	goto a
}
func Fn10978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, b, g, E, F, G, H, e, h, n, I, o, p, q, r, s int32
	var t, J, i, j, u, v, w, K, L, x, N, O, c, P, Q, k int32
	var y, R, S, z, f, A, B, T, d, U, V, C, W, X, Y, l int32
	_, _ = I, W
	D = m.G0
	b = D - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[153]))
	if g <= -1 {
		goto e
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = g + 1
	F = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if F == E {
		goto f
	}
	G = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if h == 1 {
		goto g
	}
	n = h
h:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(n)
	if h != 1 {
		goto b
	}
	I = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(o)
	if o == p {
		goto i
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	if r == q {
		goto j
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[150]))
	J = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = s
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(s)
	i = q
k:
	j = *(*int32)(unsafe.Add(a, uint32(t+i)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	w = i + 4
	if r<<2 != w {
		i = w
		goto k
	}
	if J == 0 {
		goto b
	}
	Fn12725(m, t)
	a = m.M
b:
	m.G0 = e + 16
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn8626(m, b+8, 19594100, l1, l2, l3, b+4, 1)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < x {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if N != 0 {
		C = l0
		goto d
	}
	O = m.G0
	c = O - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19759420
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = m.G0
	l = Y - 16
	m.G0 = l
	if g != -1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, l+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n = G
	goto h
j:
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(K)
	goto b
i:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = X + -1
	m.G0 = b + 48
	return C
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Q != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if y != 0 {
		goto p
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	z = S + 88
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	if f == R {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	C = 0
	goto d
p:
	U = *(*int32)(unsafe.Add(a, uint32(k+4)))
	V = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn8567(m, y, U, V)
	a = m.M
	goto a
o:
	T = m.G0
	d = T - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10981(m *base.Module, l0 int32) {
	a := m.M
	var o, g, p, h, Q, q, r, R, S, T, s, U, V, i, W, X int32
	var Y, Z, e, j, t, aa, u, v, w, x, y, z, ab, k, l, A int32
	var B, C, ac, b, ad, ae, D, af, ag, E, F, G, f, H, ah, ai int32
	var I, J, d, K, L, N, O, P, aj, ak, al, n, am, c int32
	_, _ = aa, aj
	o = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if g == 0 {
		goto g
	}
	p = -4
	h = l0 + p
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	q = Q & p
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	r = g + 4
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = R&3 | q
	S = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	s = T + 3824
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U + -1
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V & 1
g:
	i = *(*int32)(unsafe.Add(a, _consts[153]))
	if i <= -1 {
		goto h
	}
	W = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = i + 1
	X = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if X == W {
		goto i
	}
	Y = 0
	Z = m.G0
	e = Z - 16
	m.G0 = e
	j = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if j == 1 {
		goto j
	}
	t = j
k:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(t)
	if j != 1 {
		goto a
	}
	aa = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(u)
	if u == v {
		goto l
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[149]))
	if x == w {
		goto m
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[150]))
	ab = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = y
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(y)
	k = w
n:
	l = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	C = k + 4
	if x<<2 != C {
		k = C
		goto n
	}
	if ab == 0 {
		goto a
	}
	Fn12725(m, z)
	a = m.M
a:
	m.G0 = e + 16
i:
	b = l0 + 8
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ad == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12725(m, ae)
	a = m.M
o:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if uint32(D) < 2 {
		goto b
	}
	switch D + -2 {
	default:
	case 1:
		goto p
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	am = m.G0
	c = am - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = m.G0
	n = al - 16
	m.G0 = n
	if i != -1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, n+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	t = Y
	goto k
m:
	ac = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(ac)
	goto a
l:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	J = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = J + 1
u:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if K == 0 {
		goto q
	}
	m.T0[K].(func(*base.Module, int32))(m, l0)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, _consts[159])) = P
	if P != 0 {
		goto e
	}
	Fn2144(m, 20217688)
	a = m.M
e:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = ak + -1
	return
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if E == -1 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto v
	}
	f = F + 20
	H = G
w:
	ah = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	if ah == 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn12725(m, ai)
	a = m.M
x:
	I = H + -1
	if I != 0 {
		f = f + 72
		H = I
		goto w
	}
v:
	if E == 0 {
		goto f
	}
	Fn12725(m, F)
	a = m.M
f:
	goto t
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn12725(m, ag)
	a = m.M
	goto b
s:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, e, y, p, h, f, g, k, q, l, n, z, A, r, s, B int32
	var C, D, E, F, t, G, u, H, I, J, K, d, L, c, i, N int32
	var b int32
	var v, j, w, x int64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(o) <= uint32(l2) {
		goto c
	}
	if uint32(l4) < uint32(l5) {
		goto d
	}
	e = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = y + l2*12
	h = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(l4-l5) < uint32(h) {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = l3 + l5
	if uint32(h) < 4 {
		goto e
	}
	k = h + -4
	q = g + k
	if k == 0 {
		goto f
	}
	l = f
	n = g
g:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if z != A {
		d = e
		goto a
	}
	r = 4
	s = n + r
	if uint32(s) < uint32(q) {
		l = l + r
		n = s
		goto g
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	C = *(*int32)(unsafe.Add(a, uint32(f+k)))
	if B == C {
		goto b
	}
	d = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return
d:
	i = 19621180
	N = m.G0
	b = N - 32
	m.G0 = b
	if uint32(l4) < uint32(l5) {
		goto h
	}
	if uint32(l4) < uint32(l4) {
		goto i
	}
	j = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l5) <= uint32(l4) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	v = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19621164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l5
	d = 1
	goto a
e:
	switch h {
	default:
		goto b
	case 1:
	case 2:
		goto k
	case 3:
		goto l
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if J != K {
		d = e
		goto a
	}
	goto b
l:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	t = 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g+t))))
	u = 16
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f+t))))
	if F|G<<(uint(u)%32) == H|I<<(uint(u)%32) {
		goto b
	}
	d = e
	goto a
k:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if D == E {
		goto b
	}
	d = e
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	x = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	w = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, p, q, r, f, s, g, h, t, u, I, v, J, i int32
	var w, x, y, j, k, z, A, K, L, B, C, D, N, b, O, c int32
	var P, d, Q, e int32
	var E, F, G, H int64
	n = l0
	p = l0 + 4
	r = 0
	l = n
	o = p
	q = r
b:
	f = *(*int32)(unsafe.Add(a, uint32(l)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(g) <= uint32(f) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(g) <= uint32(h) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = 12
	I = *(*int32)(unsafe.Add(a, uint32(t+h*u)+8))
	v = f * u
	J = *(*int32)(unsafe.Add(a, uint32(t+v)+8))
	if uint32(J) <= uint32(I) {
		goto e
	}
	i = q
	w = h
f:
	x = l0 + i
	*(*int32)(unsafe.Add(a, uint32(x+4))) = w
	if i != 0 {
		goto g
	}
	B = l0
h:
	*(*int32)(unsafe.Add(a, uint32(B))) = f
e:
	C = 4
	D = o + C
	if D != l0+l1<<2 {
		n = o
		p = D
		r = q + C
		l = n
		o = p
		q = r
		goto b
	}
	return
i:
	Q = m.G0
	e = Q - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	H = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = H | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = H | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19620780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	P = m.G0
	d = P - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	G = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = G | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = G | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19620764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G0
	c = O - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	F = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19620780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G0
	b = N - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	E = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E | base.I64_extend_i32_u(b+12)
	Fn8594(m, 16778292, b+16, 19620764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = l0 + z + 4
	goto h
g:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(j) <= uint32(f) {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(x+-4)))
	if uint32(j) <= uint32(k) {
		goto i
	}
	z = i + -4
	A = *(*int32)(unsafe.Add(a, uint32(y)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A+k*12)+8))
	L = *(*int32)(unsafe.Add(a, uint32(A+v)+8))
	if uint32(K) < uint32(L) {
		i = z
		w = k
		goto f
	}
	goto a
	goto a
}
func Fn11077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775751, 6)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn11078(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
c:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn11078(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630309, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn11080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775852, 8)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn11082(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
c:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn11082(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630309, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn11117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, k, l, f, g, x, y, n, i, h, j, o, p, q, z, r int32
	var A, B, b, C, c, D, d, E, e int32
	var F, G, H, I, s, t, u, v int64
	w = m.G0
	k = w - 32
	m.G0 = k
	if l3 == l4 {
		goto a
	}
	if uint32(l2) <= uint32(l3) {
		goto b
	}
	if uint32(l2) <= uint32(l4) {
		goto c
	}
	l = 20
	f = l1 + l3*l
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	g = l1 + l4*l
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	G = *(*int64)(unsafe.Add(a, uint32(g)+8))
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	I = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = G
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(g))) = F
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(uint32(l3) >> (uint(n) % 32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) <= uint32(i) {
		goto d
	}
	j = int32(uint32(l4) >> (uint(n) % 32))
	if uint32(h) <= uint32(j) {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 2
	q = o + i<<(uint(p)%32)
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	r = o + j<<(uint(p)%32)
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(r))) = z
a:
	m.G0 = k + 32
	return
e:
	E = m.G0
	e = E - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	v = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19620292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = m.G0
	d = D - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	u = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19620292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	t = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19622732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	s = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+12)
	Fn8594(m, 16778292, b+16, 19622732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11343(m *base.Module, l0 int32) {
	a := m.M
	var l, e, n, f, H, o, p, I, J, K, q, L, N, g, O, P int32
	var Q, R, d, h, r, S, s, t, u, v, w, x, T, i, j, y int32
	var z, A, U, V, W, B, c, C, D, E, F, G, X, Y, Z, k int32
	var aa, b int32
	_, _ = S, X
	l = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto e
	}
	n = -4
	f = l0 + n
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	o = H & n
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	p = e + 4
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = I&3 | o
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	q = K + 3824
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L + -1
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N & 1
e:
	g = *(*int32)(unsafe.Add(a, _consts[153]))
	if g <= -1 {
		goto f
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = g + 1
	P = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if P == O {
		goto g
	}
	Q = 0
	R = m.G0
	d = R - 16
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if h == 1 {
		goto h
	}
	r = h
i:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(r)
	if h != 1 {
		goto a
	}
	S = 0
	s = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	t = 1
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(s)
	if s == t {
		goto j
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[149]))
	if v == u {
		goto k
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[150]))
	T = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, _consts[151])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[149])) = w
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(w)
	i = u
l:
	j = *(*int32)(unsafe.Add(a, uint32(x+i)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
b:
	A = i + 4
	if v<<2 != A {
		i = A
		goto l
	}
	if T == 0 {
		goto a
	}
	Fn12725(m, x)
	a = m.M
a:
	m.G0 = d + 16
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn12726(m, W)
		a = m.M
	}
	B = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < B {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = B + 1
m:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if C == 0 {
		goto o
	}
	m.T0[C].(func(*base.Module, int32))(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, _consts[159])) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, 20217688)
	a = m.M
d:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = Y + -1
	return
o:
	aa = m.G0
	b = aa - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(b))) = 19765668
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8594(m, 16780778, b+8, 19765708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = m.G0
	k = Z - 16
	m.G0 = k
	if g != -1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, k+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = Q
	goto i
k:
	U = 0
	*(*uint8)(unsafe.Add(a, _consts[148])) = uint8(U)
	goto a
j:
	Fn10203(m, d+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, i, d, f, e, l, n, g, o, p, q, r, s, h int32
	var t, u, v, w, x, y, z, A, B, c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == -1 {
		goto c
	}
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if l != 0 {
		c = i
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto d
	}
	g = 1
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, g)
	a = m.M
	if o != 0 {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = Fn9162(m, p, q, d, f)
	a = m.M
	if r == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 20102543, 4)
	a = m.M
	c = B
	goto a
b:
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = x
	goto a
d:
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if s != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = Fn9162(m, t, u, b, 19630584)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	w = Fn9216(m, b, 19630309, 2)
	a = m.M
	if w != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn11416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, h, i, d, j, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, k, l, B, c int32
	var C int64
	n = m.G0
	b = n - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19765988, 8)
	a = m.M
	if o != 0 {
		c = i
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto b
	}
	f = 1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = Fn11417(m, h, l1)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	k = s
	l = u
c:
	B = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, k, 19775928, 1)
	a = m.M
	c = B
a:
	m.G0 = b + 32
	return c
b:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if v != 0 {
		c = i
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn11417(m, h, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19630309, 2)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	k = d
	l = e
	goto c
}
func Fn11417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, B, f, C, g, N, O, i, P, Q, c, D, R, j, S int32
	var k, T, l, U, n, V, o, W, X, Y, Z, p, h, aa, d, E int32
	var ab, q, ac, r, ad, s, ae, t, af, u, ag, ah, ai, aj, F, G int32
	var ak, e int32
	var v, w, H, x, I, al, y, z, J, A, K int64
	L = m.G0
	b = L - 32
	m.G0 = b
	B = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(C)+12))
	N = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19765988, 8)
	a = m.M
	if N != 0 {
		e = B
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if O&128 != 0 {
		goto d
	}
	i = 1
	P = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, i)
	a = m.M
	if P != 0 {
		e = i
		goto a
	}
	Q = m.G0
	c = Q - 32
	m.G0 = c
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D&33554432 != 0 {
		goto e
	}
	if D&67108864 != 0 {
		goto f
	}
	R = Fn9298(m, c+8, l1)
	a = m.M
	o = R
b:
	m.G0 = c + 32
	if o != 0 {
		e = i
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	F = W
	G = Y
g:
	ak = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, F, 19775928, 1)
	a = m.M
	e = ak
a:
	m.G0 = b + 32
	return e
d:
	Z = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if Z != 0 {
		e = B
		goto a
	}
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	h = b + 16
	aa = m.G0
	d = aa - 32
	m.G0 = d
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = y
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if E&33554432 != 0 {
		goto h
	}
	if E&67108864 != 0 {
		goto i
	}
	ab = Fn9298(m, d+8, h)
	a = m.M
	u = ab
c:
	m.G0 = d + 32
	if u != 0 {
		e = p
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, 19630309, 2)
	a = m.M
	if aj != 0 {
		e = p
		goto a
	}
	F = f
	G = g
	goto g
f:
	l = 17
	x = v
j:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(x)&15)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(c+16+l+-2))) = uint8(U)
	n = l + -1
	I = int64(uint64(x) >> 4)
	if I != 0 {
		l = n
		x = I
		goto j
	}
	V = Fn9165(m, l1, 1, 20106596, 2, c+16+n+-1, 17-n)
	a = m.M
	o = V
	goto b
e:
	j = 17
	w = v
k:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)&15)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(c+16+j+-2))) = uint8(S)
	k = j + -1
	H = int64(uint64(w) >> 4)
	if H != 0 {
		j = k
		w = H
		goto k
	}
	T = Fn9165(m, l1, 1, 20106596, 2, c+16+k+-1, 17-k)
	a = m.M
	o = T
	goto b
i:
	s = 17
	A = y
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&15)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(d+16+s+-2))) = uint8(ae)
	t = s + -1
	K = int64(uint64(A) >> 4)
	if K != 0 {
		s = t
		A = K
		goto l
	}
	af = Fn9165(m, h, 1, 20106596, 2, d+16+t+-1, 17-t)
	a = m.M
	u = af
	goto c
h:
	q = 17
	z = y
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(z)&15)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(d+16+q+-2))) = uint8(ac)
	r = q + -1
	J = int64(uint64(z) >> 4)
	if J != 0 {
		q = r
		z = J
		goto m
	}
	ad = Fn9165(m, h, 1, 20106596, 2, d+16+r+-1, 17-r)
	a = m.M
	u = ad
	goto c
}
func Fn11421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, d, i, e, j, k, f, l, n, g, h, s, t int32
	var o, u, v, w, c, x int32
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, _consts[21]))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4950))<<32 | base.I64_extend_i32_u(b+24)
	Fn8591(m, b+12, 16780778, b+40)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j {
	} else {
		k = j + -1
		*(*int32)(unsafe.Add(a, uint32(e))) = k
		if k != 0 {
		} else {
			Fn2144(m, e)
			a = m.M
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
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
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < h {
		if g == 0 {
			if h != 0 {
				v = 0
				w = *(*int32)(unsafe.Add(a, _consts[9]))
				Fn4116(m, w, 16907861)
				a = m.M
				c = v
			} else {
				c = 20275416
			}
		} else {
			o = 0
			u = Fn3050(m, g, h, 1, o, o)
			a = m.M
			c = u
		}
	} else {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4116(m, t, 16907809)
		a = m.M
		c = s
	}
	if c == 0 {
		Fn8544(m, 19763332)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if x == 0 {
		} else {
			Fn12726(m, g)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.G0 = b + 48
		return
	}
}
func Fn11490(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var g, u, b, o, h, e, p, v, c, i, q, w, r, j, k, x int32
	var y, z, A, d, B, s, f, l, n int32
	var t int64
	g = 0
	u = m.G0
	b = u - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 4311744512
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 42949673210
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 17179869184
	o = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+82)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(b)+74)) = 144680345676153346
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(o)
	h = 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 45035996273704961
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 9007199254740993
	e = b + 84
	p = 1
	v = m.G0
	c = v - 16
	m.G0 = c
	i = 4
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = q << 1
	if uint32(p) < uint32(r) {
		goto b
	}
	j = p
c:
	if uint32(j) < uint32(i) {
		goto d
	}
	k = j
e:
	Fn11492(m, c+i, q, w, k, 4, 12)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x != 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = int64(uint64(l1) >> 32)
	d = base.I32_wrap_i64(t)
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == 0 {
		l = 1
		goto a
	}
	f = Fn12723(m, d)
	a = m.M
	if f == 0 {
		goto h
	}
	if d == 0 {
		l = f
		goto a
	}
	base.MemoryCopy(m, f, base.I32_wrap_i64(l1), d)
	l = f
a:
	n = B + s*12
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s + 1
	base.MemoryCopy(m, l0, b+8, int32(104))
	m.G0 = b + 112
	return
b:
	j = r
	goto c
d:
	k = i
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	m.G0 = c + 16
	goto g
h:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, d, A, g, B, h, N, O, j, P, Q, e, C, R, S int32
	var k, l, T, n, D, U, V, o, p, W, q, E, X, r, Y, Z int32
	var aa, ab, s, F, i, ac, f, G, ad, ae, t, u, af, v, H, ag int32
	var ah, w, x, ai, y, I, aj, z, ak, al, am, an, J, K, ao, c int32
	var ap int64
	L = m.G0
	b = L - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(B)+12))
	N = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19776224, 11)
	a = m.M
	if N != 0 {
		c = A
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if O&128 != 0 {
		goto d
	}
	j = 1
	P = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630311, j)
	a = m.M
	if P != 0 {
		c = j
		goto a
	}
	Q = m.G0
	e = Q - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C&33554432 != 0 {
		goto e
	}
	if C&67108864 != 0 {
		goto f
	}
	R = Fn8900(m, d, l1)
	a = m.M
	r = R
b:
	m.G0 = e + 16
	if r != 0 {
		c = j
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	J = Y
	K = aa
g:
	ao = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, J, 19775928, 1)
	a = m.M
	c = ao
a:
	m.G0 = b + 32
	return c
d:
	ab = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630312, 2)
	a = m.M
	if ab != 0 {
		c = A
		goto a
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	F = 16
	i = b + F
	ac = m.G0
	f = ac - F
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if G&33554432 != 0 {
		goto h
	}
	if G&67108864 != 0 {
		goto i
	}
	ad = Fn8900(m, d, i)
	a = m.M
	z = ad
c:
	m.G0 = f + 16
	if z != 0 {
		c = s
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, 19630309, 2)
	a = m.M
	if an != 0 {
		c = s
		goto a
	}
	J = g
	K = h
	goto g
f:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	o = 9
	p = V
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+o+-2))) = uint8(W)
	q = o + -1
	E = int32(uint32(p) >> 4)
	if E != 0 {
		o = q
		p = E
		goto j
	}
	X = Fn9165(m, l1, 1, 20106596, 2, e+8+q+-1, 9-q)
	a = m.M
	r = X
	goto b
e:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	k = 9
	l = S
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+k+-2))) = uint8(T)
	n = k + -1
	D = int32(uint32(l) >> 4)
	if D != 0 {
		k = n
		l = D
		goto k
	}
	U = Fn9165(m, l1, 1, 20106596, 2, e+8+n+-1, 9-n)
	a = m.M
	r = U
	goto b
i:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	w = 9
	x = ah
l:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x&15)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+w+-2))) = uint8(ai)
	y = w + -1
	I = int32(uint32(x) >> 4)
	if I != 0 {
		w = y
		x = I
		goto l
	}
	aj = Fn9165(m, i, 1, 20106596, 2, f+8+y+-1, 9-y)
	a = m.M
	z = aj
	goto c
h:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 9
	u = ae
m:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u&15)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+t+-2))) = uint8(af)
	v = t + -1
	H = int32(uint32(u) >> 4)
	if H != 0 {
		t = v
		u = H
		goto m
	}
	ag = Fn9165(m, i, 1, 20106596, 2, f+8+v+-1, 9-v)
	a = m.M
	z = ag
	goto c
}
func Fn11553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, z, f, A, g, L, N, i, O, P, d, B, Q, R, j int32
	var k, S, l, C, T, U, n, o, V, p, D, W, q, X, Y, Z int32
	var aa, r, E, h, ab, e, F, ac, ad, s, t, ae, u, G, af, ag int32
	var v, w, ah, x, H, ai, y, aj, ak, al, am, I, J, an, c int32
	var ao int64
	K = m.G0
	b = K - 32
	m.G0 = b
	z = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(A)+12))
	L = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19776224, 11)
	a = m.M
	if L != 0 {
		c = z
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if N&128 != 0 {
		goto d
	}
	i = 1
	O = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, i)
	a = m.M
	if O != 0 {
		c = i
		goto a
	}
	P = m.G0
	d = P - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B&33554432 != 0 {
		goto e
	}
	if B&67108864 != 0 {
		goto f
	}
	Q = Fn8900(m, l0, l1)
	a = m.M
	q = Q
b:
	m.G0 = d + 16
	if q != 0 {
		c = i
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	I = X
	J = Z
g:
	an = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, I, 19775928, 1)
	a = m.M
	c = an
a:
	m.G0 = b + 32
	return c
d:
	aa = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if aa != 0 {
		c = z
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	E = 16
	h = b + E
	ab = m.G0
	e = ab - E
	m.G0 = e
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if F&33554432 != 0 {
		goto h
	}
	if F&67108864 != 0 {
		goto i
	}
	ac = Fn8900(m, l0, h)
	a = m.M
	y = ac
c:
	m.G0 = e + 16
	if y != 0 {
		c = r
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, 19630309, 2)
	a = m.M
	if am != 0 {
		c = r
		goto a
	}
	I = f
	J = g
	goto g
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 9
	o = U
j:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+n+-2))) = uint8(V)
	p = n + -1
	D = int32(uint32(o) >> 4)
	if D != 0 {
		n = p
		o = D
		goto j
	}
	W = Fn9165(m, l1, 1, 20106596, 2, d+8+p+-1, 9-p)
	a = m.M
	q = W
	goto b
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 9
	k = R
k:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k&15)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+j+-2))) = uint8(S)
	l = j + -1
	C = int32(uint32(k) >> 4)
	if C != 0 {
		j = l
		k = C
		goto k
	}
	T = Fn9165(m, l1, 1, 20106596, 2, d+8+l+-1, 9-l)
	a = m.M
	q = T
	goto b
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 9
	w = ag
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+v+-2))) = uint8(ah)
	x = v + -1
	H = int32(uint32(w) >> 4)
	if H != 0 {
		v = x
		w = H
		goto l
	}
	ai = Fn9165(m, h, 1, 20106596, 2, e+8+x+-1, 9-x)
	a = m.M
	y = ai
	goto c
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 9
	t = ad
m:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+s+-2))) = uint8(ae)
	u = s + -1
	G = int32(uint32(t) >> 4)
	if G != 0 {
		s = u
		t = G
		goto m
	}
	af = Fn9165(m, h, 1, 20106596, 2, e+8+u+-1, 9-u)
	a = m.M
	y = af
	goto c
}
func Fn11568(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, e, i, o, b, p, g, f, q, k, j, r, l, s, c int32
	var t, u, h int32
	n = m.G0
	d = n - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(o)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	if b == 0 {
		goto a
	}
	if uint32(b) < uint32(e) {
		goto c
	}
	if b == e {
		goto a
	}
d:
	Fn11158(m, i, e, b, e, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if b == e {
		goto e
	}
	g = i + b
	f = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if f <= -1 {
		goto f
	}
	h = f & 255
b:
	m.G0 = d + 16
	return h
c:
	p = int32(*(*int8)(unsafe.Add(a, uint32(i+b))))
	if p < -64 {
		goto d
	}
	goto a
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	h = l<<6 | u&63 | j<<18&1835008
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(d+4)
	s = m.G0
	c = s - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16778016
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19779956
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	k = q & 63
	j = f & 31
	if !(4294967263 < uint32(f)) {
		h = j<<6 | k
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	l = k<<6 | r&63
	if 4294967280 <= uint32(f) {
		goto g
	}
	h = l | j<<12
	goto b
}
func Fn11569(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, e, A, f, B, s, L, g, j, t, N, b, O, o, k, P int32
	var C, u, Q, D, R, p, E, F, G, S, h, l, v, T, c, U int32
	var q, n, V, H, w, W, I, X, i, J, x, d, y, Y, K, Z int32
	var r int32
	z = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+80))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == f {
		r = z
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+88))
	s = *(*int32)(unsafe.Add(a, uint32(e)+84))
	L = m.G0
	g = L - 16
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(N)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	if b == 0 {
		goto c
	}
	if uint32(b) < uint32(j) {
		goto j
	}
	if b == j {
		goto c
	}
k:
	Fn8634(m, t, j, b, j, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11158(m, y, f, d, f, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return r
i:
	S = m.G0
	h = S - 16
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(T)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	if c == 0 {
		goto d
	}
	if uint32(c) < uint32(l) {
		goto l
	}
	if c == l {
		goto d
	}
m:
	Fn8634(m, v, l, c, l, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8672(m, 19631636, 43, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if B == -1 {
		goto p
	}
	F = B + 1
	G = s
	goto i
q:
	if p != 10 {
		goto o
	}
	if s == -1 {
		goto n
	}
	E = 1
	F = E
	G = s + E
	goto i
c:
	if b == j {
		goto r
	}
	o = t + b
	k = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if k <= -1 {
		goto s
	}
	p = k & 255
e:
	m.G0 = g + 16
	goto q
j:
	O = int32(*(*int8)(unsafe.Add(a, uint32(t+b))))
	if O < -64 {
		goto k
	}
	goto c
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	p = D<<6 | R&63 | u<<18&1835008
	goto e
r:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(g+4)
	Fn8594(m, 16778016, g+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	C = P & 63
	u = k & 31
	if !(4294967263 < uint32(k)) {
		p = u<<6 | C
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	D = C<<6 | Q&63
	if 4294967280 <= uint32(k) {
		goto t
	}
	p = D | u<<12
	goto e
p:
	Fn8672(m, 19631636, 43, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = G
	d = x + A
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto b
	}
	if uint32(d) < uint32(f) {
		goto u
	}
	if d == f {
		goto b
	}
	goto h
v:
	if 2048 <= uint32(i) {
		goto w
	}
	x = 2
	goto f
x:
	if 128 <= uint32(i) {
		goto v
	}
	x = 1
	goto f
d:
	if c == l {
		goto y
	}
	q = v + c
	n = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if n <= -1 {
		goto z
	}
	i = n & 255
g:
	m.G0 = h + 16
	goto x
l:
	U = int32(*(*int8)(unsafe.Add(a, uint32(v+c))))
	if U < -64 {
		goto m
	}
	goto d
A:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	i = I<<6 | X&63 | w<<18&1835008
	goto g
y:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(h+4)
	Fn8594(m, 16778016, h+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	H = V & 63
	w = n & 31
	if !(4294967263 < uint32(n)) {
		i = w<<6 | H
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	I = H<<6 | W&63
	if 4294967280 <= uint32(n) {
		goto A
	}
	i = I | w<<12
	goto g
w:
	if uint32(i) < 65536 {
		goto B
	}
	J = 4
C:
	x = J
	goto f
B:
	J = 3
	goto C
b:
	if d == f {
		r = z
		goto a
	}
	K = 1
	Z = int32(*(*int8)(unsafe.Add(a, uint32(y+d))))
	if -1 < Z {
		r = K
		goto a
	}
	r = K
	goto a
u:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(y+d))))
	if Y < -64 {
		goto h
	}
	goto b
	goto b
}
func Fn11689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19778597, 13)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn11735(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
c:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn11735(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630309, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn11696(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aN, b, aO, aP, G, H, aQ, aR, f, aS, I, A, J, s, g, h int32
	var aT, K, aU, t, L, N, O, P, Q, R, S, T, c, aV, U, V int32
	var aW, aX, i, aY, W, B, X, u, j, k, aZ, Y, a0, v, Z, aa int32
	var ab, ac, ad, ae, af, ag, d, a1, ah, ai, a2, a3, l, a4, aj, C int32
	var ak, w, n, o, a5, al, a6, x, am, an, ao, ap, aq, ar, as, at int32
	var e, a7, au, av, a8, a9, p, ba, aw, D, ax, y, q, r, bb, ay int32
	var bc, z, az, aA, aB, aC, aD, aE, aF, aG int32
	var E, aH, bd, aI, F, aJ, be, aK, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, aL, bs, aM int64
	aN = m.G0
	b = aN - 96
	m.G0 = b
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO != -1 {
		goto e
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	aH = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	Fn11628(m, b, aP)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if H != 0 {
		goto f
	}
	f = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	I = aS << 1
	if uint32(I) < uint32(f) {
		goto h
	}
	A = I
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+336)))
	aI = bd * base.I64_extend_i32_u(f)
	if base.I32_wrap_i64(int64(uint64(aI)>>32)) != 0 {
		goto a
	}
	J = base.I32_wrap_i64(aI)
	s = J + A
	if uint32(s) < uint32(J) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(s) <= uint32(g) {
		T = s
		goto j
	}
	h = s - g
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(h) <= uint32(aT-g) {
		t = g
		goto k
	}
	K = 4
	Fn11525(m, b+28, g, h, K, K)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	t = aU
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = 2
	O = L + t<<(uint(N)%32)
	if uint32(h) < uint32(N) {
		R = t
		S = O
		goto l
	}
	P = h<<2 + -4
	if P == 0 {
		goto m
	}
	base.MemoryFill(m, O, int32(0), P)
m:
	Q = t + h
	R = Q + -1
	S = L + Q<<2 + -4
l:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = R + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	aJ = 4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 17179869184
	c = b + 48
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	Fn11628(m, c, aV)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if V != 0 {
		goto n
	}
	i = 0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	W = aY << 1
	if uint32(W) < uint32(i) {
		goto p
	}
	B = W
q:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B
	be = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+336)))
	aK = be * base.I64_extend_i32_u(i)
	if base.I32_wrap_i64(int64(uint64(aK)>>32)) != 0 {
		goto b
	}
	X = base.I32_wrap_i64(aK)
	u = X + B
	if uint32(u) < uint32(X) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(u) <= uint32(j) {
		ag = u
		goto r
	}
	k = u - j
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(k) <= uint32(aZ-j) {
		v = j
		goto s
	}
	Y = 4
	Fn11525(m, b+76, j, k, Y, Y)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	v = a0
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aa = 2
	ab = Z + v<<(uint(aa)%32)
	if uint32(k) < uint32(aa) {
		ae = v
		af = ab
		goto t
	}
	ac = k<<2 + -4
	if ac == 0 {
		goto u
	}
	base.MemoryFill(m, ab, int32(0), ac)
u:
	ad = v + k
	ae = ad + -1
	af = Z + ad<<2 + -4
t:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = ae + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
	bf = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = bq
e:
	d = l0 + 12
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	Fn11628(m, d, a1)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if ai != 0 {
		goto v
	}
	l = 0
w:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	aj = a4 << 1
	if uint32(aj) < uint32(l) {
		goto x
	}
	C = aj
y:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = C
	br = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+336)))
	aL = br * base.I64_extend_i32_u(l)
	if base.I32_wrap_i64(int64(uint64(aL)>>32)) != 0 {
		goto c
	}
	ak = base.I32_wrap_i64(aL)
	w = ak + C
	if uint32(w) < uint32(ak) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(w) <= uint32(n) {
		at = w
		goto z
	}
	o = w - n
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(o) <= uint32(a5-n) {
		x = n
		goto A
	}
	al = 4
	Fn11525(m, l0+40, n, o, al, al)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	x = a6
A:
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	an = 2
	ao = am + x<<(uint(an)%32)
	if uint32(o) < uint32(an) {
		ar = x
		as = ao
		goto B
	}
	ap = o<<2 + -4
	if ap == 0 {
		goto C
	}
	base.MemoryFill(m, ao, int32(0), ap)
C:
	aq = x + o
	ar = aq + -1
	as = am + aq<<2 + -4
B:
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = ar + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = at
	e = l0 + 60
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	Fn11628(m, e, a7)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if av != 0 {
		goto D
	}
	p = 0
E:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = p
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	aw = ba << 1
	if uint32(aw) < uint32(p) {
		goto F
	}
	D = aw
G:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = D
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+336)))
	aM = bs * base.I64_extend_i32_u(p)
	if base.I32_wrap_i64(int64(uint64(aM)>>32)) != 0 {
		goto d
	}
	ax = base.I32_wrap_i64(aM)
	y = ax + D
	if uint32(y) < uint32(ax) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if uint32(y) <= uint32(q) {
		aG = y
		goto H
	}
	r = y - q
	bb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(r) <= uint32(bb-q) {
		z = q
		goto I
	}
	ay = 4
	Fn11525(m, l0+88, q, r, ay, ay)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(e)+36))
	z = bc
I:
	az = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aA = 2
	aB = az + z<<(uint(aA)%32)
	if uint32(r) < uint32(aA) {
		aE = z
		aF = aB
		goto J
	}
	aC = r<<2 + -4
	if aC == 0 {
		goto K
	}
	base.MemoryFill(m, aB, int32(0), aC)
K:
	aD = z + r
	aE = aD + -1
	aF = az + aD<<2 + -4
J:
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = aE + 1
H:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aG
	m.G0 = b + 96
	return
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+H<<3+-4)))
	f = aR
	goto g
h:
	A = f
	goto i
a:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aW = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+V<<3+-4)))
	i = aX
	goto o
p:
	B = i
	goto q
b:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+ai<<3+-4)))
	l = a3
	goto w
x:
	C = l
	goto y
c:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+av<<3+-4)))
	p = a9
	goto E
F:
	D = p
	goto G
d:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11697(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bg, h, bh, O, P, z, bi, Q, d, bj, b, bk, A, i, j, bl int32
	var R, bm, B, S, T, U, V, W, X, Y, Z, k, l, bn, aa, bo int32
	var C, ab, ac, ad, ae, af, ag, ah, ai, e, bp, D, n, o, bq, aj int32
	var br, E, ak, al, am, an, ao, ap, aq, ar, p, q, bs, as, bt, F int32
	var at, au, av, aw, ax, ay, az, aA, aB, bu, aC, aD, G, bv, aE, f int32
	var bw, c, bx, H, r, s, by, aF, bz, I, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, t, u, bA, aO, bB, J, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var g, bC, K, v, w, bD, aX, bE, L, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, x, y, bF, a6, bG, N, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	bg = m.G0
	h = bg - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bh != 1 {
	} else {
		O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		P = *(*int32)(unsafe.Add(a, uint32(O)))
		*(*int32)(unsafe.Add(a, uint32(O))) = P + -1
		if P != 1 {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			bi = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			if z == -1 {
			} else {
				Q = *(*int32)(unsafe.Add(a, uint32(z)+4))
				*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q + -1
				if Q != 1 {
				} else {
					if uint32(bi+11) < 4 {
					} else {
						Fn12725(m, z)
						a = m.M
					}
				}
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	Fn11548(m, h+8)
	a = m.M
	d = l0 + 48
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	b = *(*int32)(unsafe.Add(a, uint32(bj)+336))
	bk = m.G0
	A = bk - 16
	m.G0 = A
	if b <= -1 {
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(int32(4637))<<32 | base.I64_extend_i32_u(int32(19769232))
		Fn8594(m, 16779088, A+8, 19773004)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
		i = *(*int32)(unsafe.Add(a, uint32(d)+8))
		if uint32(b) <= uint32(i) {
			Z = b
		} else {
			j = b - i
			bl = *(*int32)(unsafe.Add(a, uint32(d)))
			if uint32(j) <= uint32(bl-i) {
				B = i
			} else {
				R = 4
				Fn11525(m, d, i, j, R, R)
				a = m.M
				bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
				B = bm
			}
			S = *(*int32)(unsafe.Add(a, uint32(d)+4))
			T = 2
			U = S + B<<(uint(T)%32)
			if uint32(j) < uint32(T) {
				X = B
				Y = U
			} else {
				V = j<<2 + -4
				if V == 0 {
				} else {
					base.MemoryFill(m, U, int32(0), V)
				}
				W = B + j
				X = W + -1
				Y = S + W<<2 + -4
			}
			*(*int32)(unsafe.Add(a, uint32(Y))) = 0
			Z = X + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
		k = *(*int32)(unsafe.Add(a, uint32(d)+20))
		if uint32(b) <= uint32(k) {
			ai = b
		} else {
			l = b - k
			bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
			if uint32(l) <= uint32(bn-k) {
				C = k
			} else {
				aa = 4
				Fn11525(m, l0+60, k, l, aa, aa)
				a = m.M
				bo = *(*int32)(unsafe.Add(a, uint32(d)+20))
				C = bo
			}
			ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
			ac = 2
			ad = ab + C<<(uint(ac)%32)
			if uint32(l) < uint32(ac) {
				ag = ad
				ah = C
			} else {
				ae = l<<2 + -4
				if ae == 0 {
				} else {
					base.MemoryFill(m, ad, int32(0), ae)
				}
				af = C + l
				ag = ab + af<<2 + -4
				ah = af + -1
			}
			*(*int32)(unsafe.Add(a, uint32(ag))) = 0
			ai = ah + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = ai
		m.G0 = A + 16
		e = l0 + 76
		bp = m.G0
		D = bp - 16
		m.G0 = D
		if b <= -1 {
			*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(int32(4637))<<32 | base.I64_extend_i32_u(int32(19769232))
			Fn8594(m, 16779088, D+8, 19773004)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
			n = *(*int32)(unsafe.Add(a, uint32(e)+8))
			if uint32(b) <= uint32(n) {
				ar = b
			} else {
				o = b - n
				bq = *(*int32)(unsafe.Add(a, uint32(e)))
				if uint32(o) <= uint32(bq-n) {
					E = n
				} else {
					aj = 4
					Fn11525(m, e, n, o, aj, aj)
					a = m.M
					br = *(*int32)(unsafe.Add(a, uint32(e)+8))
					E = br
				}
				ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
				al = 2
				am = ak + E<<(uint(al)%32)
				if uint32(o) < uint32(al) {
					ap = E
					aq = am
				} else {
					an = o<<2 + -4
					if an == 0 {
					} else {
						base.MemoryFill(m, am, int32(0), an)
					}
					ao = E + o
					ap = ao + -1
					aq = ak + ao<<2 + -4
				}
				*(*int32)(unsafe.Add(a, uint32(aq))) = 0
				ar = ap + 1
			}
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = ar
			p = *(*int32)(unsafe.Add(a, uint32(e)+20))
			if uint32(b) <= uint32(p) {
				aA = b
			} else {
				q = b - p
				bs = *(*int32)(unsafe.Add(a, uint32(e)+12))
				if uint32(q) <= uint32(bs-p) {
					F = p
				} else {
					as = 4
					Fn11525(m, l0+88, p, q, as, as)
					a = m.M
					bt = *(*int32)(unsafe.Add(a, uint32(e)+20))
					F = bt
				}
				at = *(*int32)(unsafe.Add(a, uint32(e)+16))
				au = 2
				av = at + F<<(uint(au)%32)
				if uint32(q) < uint32(au) {
					ay = av
					az = F
				} else {
					aw = q<<2 + -4
					if aw == 0 {
					} else {
						base.MemoryFill(m, av, int32(0), aw)
					}
					ax = F + q
					ay = at + ax<<2 + -4
					az = ax + -1
				}
				*(*int32)(unsafe.Add(a, uint32(ay))) = 0
				aA = az + 1
			}
			*(*int32)(unsafe.Add(a, uint32(e)+20)) = aA
			m.G0 = D + 16
			aB = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+176)) = aB
			*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aB
			*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0 + 192
			*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1 + 656
			bu = *(*int32)(unsafe.Add(a, uint32(l0)+224))
			if bu != 1 {
			} else {
				aC = *(*int32)(unsafe.Add(a, uint32(l0)+232))
				aD = *(*int32)(unsafe.Add(a, uint32(aC)))
				*(*int32)(unsafe.Add(a, uint32(aC))) = aD + -1
				if aD != 1 {
				} else {
					G = *(*int32)(unsafe.Add(a, uint32(l0)+232))
					bv = *(*int32)(unsafe.Add(a, uint32(l0)+236))
					if G == -1 {
					} else {
						aE = *(*int32)(unsafe.Add(a, uint32(G)+4))
						*(*int32)(unsafe.Add(a, uint32(G)+4)) = aE + -1
						if aE != 1 {
						} else {
							if uint32(bv+11) < 4 {
							} else {
								Fn12725(m, G)
								a = m.M
							}
						}
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
			Fn11548(m, h+8)
			a = m.M
			f = l0 + 240
			bw = *(*int32)(unsafe.Add(a, uint32(l1)+1296))
			c = *(*int32)(unsafe.Add(a, uint32(bw)+336))
			bx = m.G0
			H = bx - 16
			m.G0 = H
			if c <= -1 {
				*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(int32(4637))<<32 | base.I64_extend_i32_u(int32(19769232))
				Fn8594(m, 16779088, H+8, 19773004)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
				r = *(*int32)(unsafe.Add(a, uint32(f)+8))
				if uint32(c) <= uint32(r) {
					aN = c
				} else {
					s = c - r
					by = *(*int32)(unsafe.Add(a, uint32(f)))
					if uint32(s) <= uint32(by-r) {
						I = r
					} else {
						aF = 4
						Fn11525(m, f, r, s, aF, aF)
						a = m.M
						bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
						I = bz
					}
					aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
					aH = 2
					aI = aG + I<<(uint(aH)%32)
					if uint32(s) < uint32(aH) {
						aL = I
						aM = aI
					} else {
						aJ = s<<2 + -4
						if aJ == 0 {
						} else {
							base.MemoryFill(m, aI, int32(0), aJ)
						}
						aK = I + s
						aL = aK + -1
						aM = aG + aK<<2 + -4
					}
					*(*int32)(unsafe.Add(a, uint32(aM))) = 0
					aN = aL + 1
				}
				*(*int32)(unsafe.Add(a, uint32(f)+8)) = aN
				t = *(*int32)(unsafe.Add(a, uint32(f)+20))
				if uint32(c) <= uint32(t) {
					aW = c
				} else {
					u = c - t
					bA = *(*int32)(unsafe.Add(a, uint32(f)+12))
					if uint32(u) <= uint32(bA-t) {
						J = t
					} else {
						aO = 4
						Fn11525(m, l0+252, t, u, aO, aO)
						a = m.M
						bB = *(*int32)(unsafe.Add(a, uint32(f)+20))
						J = bB
					}
					aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
					aQ = 2
					aR = aP + J<<(uint(aQ)%32)
					if uint32(u) < uint32(aQ) {
						aU = aR
						aV = J
					} else {
						aS = u<<2 + -4
						if aS == 0 {
						} else {
							base.MemoryFill(m, aR, int32(0), aS)
						}
						aT = J + u
						aU = aP + aT<<2 + -4
						aV = aT + -1
					}
					*(*int32)(unsafe.Add(a, uint32(aU))) = 0
					aW = aV + 1
				}
				*(*int32)(unsafe.Add(a, uint32(f)+20)) = aW
				m.G0 = H + 16
				g = l0 + 268
				bC = m.G0
				K = bC - 16
				m.G0 = K
				if c <= -1 {
					*(*int64)(unsafe.Add(a, uint32(K)+8)) = base.I64_extend_i32_u(int32(4637))<<32 | base.I64_extend_i32_u(int32(19769232))
					Fn8594(m, 16779088, K+8, 19773004)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
					v = *(*int32)(unsafe.Add(a, uint32(g)+8))
					if uint32(c) <= uint32(v) {
						a5 = c
					} else {
						w = c - v
						bD = *(*int32)(unsafe.Add(a, uint32(g)))
						if uint32(w) <= uint32(bD-v) {
							L = v
						} else {
							aX = 4
							Fn11525(m, g, v, w, aX, aX)
							a = m.M
							bE = *(*int32)(unsafe.Add(a, uint32(g)+8))
							L = bE
						}
						aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
						aZ = 2
						a0 = aY + L<<(uint(aZ)%32)
						if uint32(w) < uint32(aZ) {
							a3 = L
							a4 = a0
						} else {
							a1 = w<<2 + -4
							if a1 == 0 {
							} else {
								base.MemoryFill(m, a0, int32(0), a1)
							}
							a2 = L + w
							a3 = a2 + -1
							a4 = aY + a2<<2 + -4
						}
						*(*int32)(unsafe.Add(a, uint32(a4))) = 0
						a5 = a3 + 1
					}
					*(*int32)(unsafe.Add(a, uint32(g)+8)) = a5
					x = *(*int32)(unsafe.Add(a, uint32(g)+20))
					if uint32(c) <= uint32(x) {
						be = c
					} else {
						y = c - x
						bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
						if uint32(y) <= uint32(bF-x) {
							N = x
						} else {
							a6 = 4
							Fn11525(m, l0+280, x, y, a6, a6)
							a = m.M
							bG = *(*int32)(unsafe.Add(a, uint32(g)+20))
							N = bG
						}
						a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
						a8 = 2
						a9 = a7 + N<<(uint(a8)%32)
						if uint32(y) < uint32(a8) {
							bc = a9
							bd = N
						} else {
							ba = y<<2 + -4
							if ba == 0 {
							} else {
								base.MemoryFill(m, a9, int32(0), ba)
							}
							bb = N + y
							bc = a7 + bb<<2 + -4
							bd = bb + -1
						}
						*(*int32)(unsafe.Add(a, uint32(bc))) = 0
						be = bd + 1
					}
					*(*int32)(unsafe.Add(a, uint32(g)+20)) = be
					m.G0 = K + 16
					bf = 0
					*(*int32)(unsafe.Add(a, uint32(l0)+368)) = bf
					*(*int32)(unsafe.Add(a, uint32(l0)+300)) = bf
					m.G0 = h + 16
					return
				}
			}
		}
	}
}
func Fn11725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775278, 10)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn11726(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
c:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn11726(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630309, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn11765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19778258, 6)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn11766(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
c:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn11766(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630309, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn11767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19778264, 12)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn11768(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
c:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn11768(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630309, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn11779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19777412, 18)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn11780(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
c:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn11780(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630309, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn11781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19778085, 24)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn11782(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
c:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn11782(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630309, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn11785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19777576, 6)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn11786(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
c:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn11786(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630309, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn11786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19777582, 12)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn11787(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
c:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn11787(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630309, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn11791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, j, d, g, e, l, n, h, o, p, q, i, r, s int32
	var t, u, v, w, x, c int32
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto c
	}
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if l != 0 {
		c = j
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto d
	}
	h = 1
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, h)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = Fn11755(m, f+16, d, g)
	a = m.M
	if p == 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 16
	return c
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 20102543, 4)
	a = m.M
	c = x
	goto a
b:
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = t
	goto a
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if q != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	r = Fn11755(m, f+16, b, 19630584)
	a = m.M
	if r != 0 {
		c = i
		goto a
	}
	s = Fn9216(m, b, 19630309, 2)
	a = m.M
	if s != 0 {
		c = i
		goto a
	}
	goto b
	goto b
}
func Fn11795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19778109, 9)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn11796(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
c:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn11796(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630309, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn11863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, g int32
	var v, w, x, y, z, j, k, A, c int32
	var B int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775852, 8)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn11864(m, l0, l1)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = r
	k = t
c:
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19775928, 1)
	a = m.M
	c = A
a:
	m.G0 = b + 32
	return c
b:
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn11864(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630309, 2)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn11936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, i, c, D, E, j, o, k, l, F, b, q, G, d, r, g int32
	var s, p, H, I, e, t, J, f, u, v, K, h, w int32
	var n, x, y, z, A, B int64
	C = m.G0
	i = C - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) < uint32(l1) {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	if c == l1 {
		goto b
	}
	j = c - l1
	o = E + l1<<2
	k = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if k != 255 {
		goto c
	}
	g = D + 2
d:
	if uint32(j) <= uint32(g) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(o+g<<2)))
	if s <= -1 {
		goto f
	}
	p = l2 + g + 1
	if uint32(j) <= uint32(p) {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(o+p<<2)))
	t = H
h:
	m.G0 = i + 16
	return t
c:
	r = 2
	g = k + int32(uint32(k)>>(uint(r)%32)) + base.B2i32(k&3 != 0) + r
	goto d
b:
	q = 0
	G = m.G0
	d = G - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	z = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = z | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19769904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = 19775148
	F = m.G0
	b = F - 32
	m.G0 = b
	if uint32(c) < uint32(l1) {
		goto i
	}
	if uint32(c) < uint32(c) {
		goto j
	}
	n = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l1) <= uint32(c) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	y = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	x = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	u = 0
	v = 12
	K = m.G0
	h = K - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i + v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 19781384
	w = 19630168
	Fn9160(m, u, h+8, w, h+v, w, u, g, 19769952)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = m.G0
	f = J - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	B = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = B | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = B | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19769920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l2 != 0 {
		goto l
	}
	t = s & 2147483647
	goto h
g:
	I = m.G0
	e = I - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	A = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = A | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19769936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, f, g, i, o, p, q, r, s, t, u, v, w, x, d int32
	var y, z, A, h, B, j, C, k, D, E, e, F, G, c int32
	var l int64
	n = m.G0
	b = n - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(g) < uint32(f) {
		goto a
	}
	i = l0 + 4
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn11831(m, b+4, i, p, q, f, g)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 0 {
		goto e
	}
	h = 0
b:
	if h == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if B == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if C != 0 {
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(k)
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = D + k
a:
	m.G0 = b + 16
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(c))) = 19773836
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19773820
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 4
	l = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19773880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = m.G0
	e = E - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19767312
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = 1
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(A) < uint32(z) {
		goto g
	}
	goto c
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(v) <= uint32(w) {
		goto c
	}
	x = m.G0
	d = x - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19767312
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn11830(m, b+4, i, s, t, f, g)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u != 0 {
		goto h
	}
	h = 0
	goto b
}
func Fn11984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, d, A, g, B, h, N, O, j, P, Q, e, C, R, S int32
	var k, l, T, n, D, U, V, o, p, W, q, E, X, r, Y, Z int32
	var aa, ab, s, F, i, ac, f, G, ad, ae, t, u, af, v, H, ag int32
	var ah, w, x, ai, y, I, aj, z, ak, al, am, an, J, K, ao, c int32
	var ap int64
	L = m.G0
	b = L - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(B)+12))
	N = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19778248, 10)
	a = m.M
	if N != 0 {
		c = A
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if O&128 != 0 {
		goto d
	}
	j = 1
	P = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630311, j)
	a = m.M
	if P != 0 {
		c = j
		goto a
	}
	Q = m.G0
	e = Q - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C&33554432 != 0 {
		goto e
	}
	if C&67108864 != 0 {
		goto f
	}
	R = Fn8900(m, d, l1)
	a = m.M
	r = R
b:
	m.G0 = e + 16
	if r != 0 {
		c = j
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	J = Y
	K = aa
g:
	ao = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, J, 19775928, 1)
	a = m.M
	c = ao
a:
	m.G0 = b + 32
	return c
d:
	ab = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630312, 2)
	a = m.M
	if ab != 0 {
		c = A
		goto a
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	F = 16
	i = b + F
	ac = m.G0
	f = ac - F
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if G&33554432 != 0 {
		goto h
	}
	if G&67108864 != 0 {
		goto i
	}
	ad = Fn8900(m, d, i)
	a = m.M
	z = ad
c:
	m.G0 = f + 16
	if z != 0 {
		c = s
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, 19630309, 2)
	a = m.M
	if an != 0 {
		c = s
		goto a
	}
	J = g
	K = h
	goto g
f:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	o = 9
	p = V
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+o+-2))) = uint8(W)
	q = o + -1
	E = int32(uint32(p) >> 4)
	if E != 0 {
		o = q
		p = E
		goto j
	}
	X = Fn9165(m, l1, 1, 20106596, 2, e+8+q+-1, 9-q)
	a = m.M
	r = X
	goto b
e:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	k = 9
	l = S
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+k+-2))) = uint8(T)
	n = k + -1
	D = int32(uint32(l) >> 4)
	if D != 0 {
		k = n
		l = D
		goto k
	}
	U = Fn9165(m, l1, 1, 20106596, 2, e+8+n+-1, 9-n)
	a = m.M
	r = U
	goto b
i:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	w = 9
	x = ah
l:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x&15)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+w+-2))) = uint8(ai)
	y = w + -1
	I = int32(uint32(x) >> 4)
	if I != 0 {
		w = y
		x = I
		goto l
	}
	aj = Fn9165(m, i, 1, 20106596, 2, f+8+y+-1, 9-y)
	a = m.M
	z = aj
	goto c
h:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 9
	u = ae
m:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u&15)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+t+-2))) = uint8(af)
	v = t + -1
	H = int32(uint32(u) >> 4)
	if H != 0 {
		t = v
		u = H
		goto m
	}
	ag = Fn9165(m, i, 1, 20106596, 2, f+8+v+-1, 9-v)
	a = m.M
	z = ag
	goto c
}
func Fn12018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, H, i, d, e, f, w, I, l, J, r, s, t, x, y, z int32
	var A, B, u, K, g, L, n, N, b, C, v, O, P, Q, R, j int32
	var o, S, c, T, h, U int32
	var p, D, E, q, F, G int64
	k = 0
	H = m.G0
	i = H - 16
	m.G0 = i
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(d) < uint32(e) {
		j = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I == 0 {
		goto c
	}
	if uint32(f) < uint32(d) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(d-e) < uint32(l) {
		j = k
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	r = 0
	if l == r {
		u = r
		goto b
	}
	s = J
	t = w + e
	x = l
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if y != z {
		goto f
	}
	A = 1
	B = x + -1
	if B != 0 {
		s = s + A
		t = t + A
		x = B
		goto e
	}
	u = r
b:
	if u != 0 {
		j = k
		goto a
	}
	if uint32(l) <= uint32(e^-1) {
		j = 1
		goto a
	}
	K = m.G0
	g = K - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19767312
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	T = m.G0
	h = T - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19767312
	U = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o = 19776796
	S = m.G0
	c = S - 32
	m.G0 = c
	if uint32(f) < uint32(e) {
		goto i
	}
	if uint32(f) < uint32(d) {
		goto j
	}
	q = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(d) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = i + 16
	return j
c:
	if uint32(f) < uint32(d) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	C = d - e
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(C) < uint32(v) {
		j = k
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, i, l0, i+8, w+e, C, O, v)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q&1 == 0 {
		j = k
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(R+e^-1) < uint32(v) {
		goto g
	}
	j = 1
	goto a
d:
	n = 19776820
	N = m.G0
	b = N - 32
	m.G0 = b
	if uint32(f) < uint32(e) {
		goto l
	}
	if uint32(f) < uint32(d) {
		goto m
	}
	p = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(d) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = y - z
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	E = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	D = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	G = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	F = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, j, d, g, e, l, n, h, o, p, q, r, i, s int32
	var t, u, v, w, x, y, z, c int32
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto c
	}
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20102547, 4)
	a = m.M
	if l != 0 {
		c = j
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto d
	}
	h = 1
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, h)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = Fn9162(m, f, p, d, g)
	a = m.M
	if q == 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 16
	return c
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 20102543, 4)
	a = m.M
	c = z
	goto a
b:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = v
	goto a
d:
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if r != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = Fn9162(m, f, s, b, 19630584)
	a = m.M
	if t != 0 {
		c = i
		goto a
	}
	u = Fn9216(m, b, 19630309, 2)
	a = m.M
	if u != 0 {
		c = i
		goto a
	}
	goto b
	goto b
}
func Fn12119(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, h, i, j, k, F, G, H, I, J, c, K, d, L, N, ao int32
	var l, n, o, p, q, O, P, Q, R, S, e, T, r, U, V, ap int32
	var s, t, u, v, w, W, X, Y, Z, aa, f, ab, x, ac, aq, y int32
	var z, A, B, C, ad, ae, af, ag, ah, g, D, ai, aj, ar, as, ak int32
	var al, at, am, au, b int32
	var an int64
	E = 6
	if uint32(l2) < uint32(E) {
		goto e
	}
	h = E
f:
	i = 0
	if h == i {
		c = i
		goto a
	}
	j = 19780556
	k = l1
	F = h
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if G != H {
		goto h
	}
	I = 1
	J = F + -1
	if J != 0 {
		j = j + I
		k = k + I
		F = J
		goto g
	}
	c = i
a:
	if c != 0 {
		goto i
	}
	K = 6 - l2
j:
	if 0 < K {
		goto k
	}
	d = 3
l:
	L = d + 2
	N = L << 4
	ao = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[177])))
	l = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[178])))
	if uint32(l) < uint32(l2) {
		goto m
	}
	n = l2
n:
	o = 0
	if n == o {
		e = o
		goto b
	}
	p = ao
	q = l1
	O = n
o:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if P != Q {
		goto p
	}
	R = 1
	S = O + -1
	if S != 0 {
		p = p + R
		q = q + R
		O = S
		goto o
	}
	e = o
b:
	if e != 0 {
		goto q
	}
	T = l - l2
r:
	if 0 < T {
		goto s
	}
	r = L
t:
	U = r + 1
	V = U << 4
	ap = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[177])))
	s = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[178])))
	if uint32(s) < uint32(l2) {
		goto u
	}
	t = l2
v:
	u = 0
	if t == u {
		f = u
		goto c
	}
	v = ap
	w = l1
	W = t
w:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if X != Y {
		goto x
	}
	Z = 1
	aa = W + -1
	if aa != 0 {
		v = v + Z
		w = w + Z
		W = aa
		goto w
	}
	f = u
c:
	if f != 0 {
		goto y
	}
	ab = s - l2
z:
	if 0 < ab {
		goto A
	}
	x = U
B:
	ac = x << 4
	aq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[177])))
	y = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[178])))
	if uint32(y) < uint32(l2) {
		goto C
	}
	z = l2
D:
	A = 0
	if z == A {
		g = A
		goto d
	}
	B = aq
	C = l1
	ad = z
E:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ae != af {
		goto F
	}
	ag = 1
	ah = ad + -1
	if ah != 0 {
		B = B + ag
		C = C + ag
		ad = ah
		goto E
	}
	g = A
d:
	if g != 0 {
		goto G
	}
	D = y - l2
H:
	if D != 0 {
		ak = d
		al = 0
		goto I
	}
	ai = int32(uint32(D)>>31) + x
	if 6 < uint32(ai) {
		goto J
	}
	aj = ai << 4
	ar = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[179])))
	as = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[180])))
	ak = ar
	al = as
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(at)
	return
e:
	h = l2
	goto f
h:
	c = G - H
	goto a
i:
	K = c
	goto j
k:
	d = 0
	goto l
m:
	n = l
	goto n
p:
	e = P - Q
	goto b
q:
	T = e
	goto r
s:
	r = d
	goto t
J:
	am = 7
	au = m.G0
	b = au - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	an = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an | base.I64_extend_i32_u(b+12)
	Fn8594(m, 16778292, b+16, 19951276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	t = s
	goto v
x:
	f = X - Y
	goto c
y:
	ab = f
	goto z
A:
	x = r
	goto B
C:
	z = y
	goto D
F:
	g = ae - af
	goto d
G:
	D = g
	goto H
}
func Fn12186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, aE, x, aF, s, aG, j, y, ac, aH, ad, z, aI, aJ, aK, aL int32
	var b, d, A, aM, B, C, ae, D, t, af, E, ag, k, F, G, H int32
	var I, J, K, aN, o, ah, ai, u, f, aj, ak, aO, al, am, p, an int32
	var ao, L, ap, aP, e, N, aQ, aR, l, O, aq, aS, ar, P, aT, aU int32
	var aV, aW, aX, Q, c, g, aY, R, S, as, T, v, at, U, au, n int32
	var V, W, X, Y, Z, aa, aZ, q, av, aw, w, h, ax, ay, a0, az int32
	var aA, r, aB, aC, a1, i int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var aD int64
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ab == aE {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != aF {
		goto b
	}
	s = l0 + 12
	aG = m.G0
	j = aG - 16
	m.G0 = j
	y = 4
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ad = ac << 1
	if uint32(y) < uint32(ad) {
		goto e
	}
	z = y
f:
	Fn12063(m, j+y, ac, aH, z, 4, 24)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aI != 1 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, aJ, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	L = ab + -1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ap) <= uint32(L) {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = aP + L*12
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if N != aQ {
		goto c
	}
	aR = m.G0
	l = aR - 16
	m.G0 = l
	O = 4
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = aq << 1
	if uint32(O) < uint32(ar) {
		goto i
	}
	P = O
j:
	Fn12063(m, l+O, aq, aS, P, 4, 24)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aT != 1 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, aU, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = x + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = d + x*24
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(A))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = a4
	if uint32(b) < 2 {
		goto a
	}
	if uint32(b) < 21 {
		goto l
	}
	aM = m.G0
	B = aM - 4096
	m.G0 = B
	C = b - int32(uint32(b)>>1)
	ae = 333333
	if uint32(b) < uint32(ae) {
		goto m
	}
	D = ae
n:
	if uint32(D) < uint32(C) {
		goto o
	}
	t = D
p:
	if uint32(t) < 171 {
		goto q
	}
	if 89478486 <= uint32(C) {
		goto r
	}
	af = t * 24
	E = Fn12722(m, af)
	a = m.M
	if E == 0 {
		goto s
	}
	Fn12051(m, d, b, E, t, base.B2i32(uint32(b) < 65))
	a = m.M
	Fn12725(m, E)
	a = m.M
t:
	m.G0 = B + 4096
	return
e:
	z = ad
	goto f
g:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = z
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aL
	m.G0 = j + 16
	goto b
l:
	ag = 24
	F = d
	H = d + ag
	J = 0
	k = F
	G = H
	I = J
u:
	K = *(*int32)(unsafe.Add(a, uint32(k+36)))
	aN = *(*int32)(unsafe.Add(a, uint32(k+12)))
	o = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if o == ah {
		goto v
	}
	ai = base.B2i32(uint32(o) < uint32(ah))
w:
	if ai != 1 {
		goto x
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(k)+40))
	a6 = *(*int64)(unsafe.Add(a, uint32(k)+28))
	u = I
y:
	f = d + u
	a7 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f+40))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f+32))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f+24))) = a9
	if u != 0 {
		goto z
	}
	p = d
A:
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = K
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(p))) = o
x:
	an = 24
	ao = G + an
	if ao != d+b*ag {
		F = G
		H = ao
		J = I + an
		k = F
		G = H
		I = J
		goto u
	}
	goto a
s:
	Fn8633(m, 4, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn12051(m, d, b, B, 170, base.B2i32(uint32(b) < 65))
	a = m.M
	goto t
m:
	D = b
	goto n
o:
	t = C
	goto p
v:
	ai = base.B2i32(uint32(K) < uint32(aN))
	goto w
B:
	p = d + ak + 24
	goto A
z:
	aj = -24
	ak = u + aj
	aO = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	al = *(*int32)(unsafe.Add(a, uint32(f+aj)))
	if o == al {
		goto C
	}
	am = base.B2i32(uint32(o) < uint32(al))
D:
	if am != 0 {
		u = ak
		goto y
	}
	goto B
C:
	am = base.B2i32(uint32(K) < uint32(aO))
	goto D
h:
	a1 = m.G0
	i = a1 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	aD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aD | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aD | base.I64_extend_i32_u(i+12)
	Fn8594(m, 16778292, i+16, 19830532)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = aX + N*24
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = bc
	c = N + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	if uint32(c) < 2 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(c) < 21 {
		goto E
	}
	aY = m.G0
	R = aY - 4096
	m.G0 = R
	S = c - int32(uint32(c)>>1)
	as = 333333
	if uint32(c) < uint32(as) {
		goto F
	}
	T = as
G:
	if uint32(T) < uint32(S) {
		goto H
	}
	v = T
I:
	if uint32(v) < 171 {
		goto J
	}
	if 89478486 <= uint32(S) {
		goto K
	}
	at = v * 24
	U = Fn12722(m, at)
	a = m.M
	if U == 0 {
		goto L
	}
	Fn12051(m, g, c, U, v, base.B2i32(uint32(c) < 65))
	a = m.M
	Fn12725(m, U)
	a = m.M
M:
	m.G0 = R + 4096
	return
i:
	P = ar
	goto j
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aW
	m.G0 = l + 16
	goto c
E:
	au = 24
	V = g
	X = g + au
	Z = 0
	n = V
	W = X
	Y = Z
N:
	aa = *(*int32)(unsafe.Add(a, uint32(n+36)))
	aZ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	q = *(*int32)(unsafe.Add(a, uint32(n)+24))
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if q == av {
		goto O
	}
	aw = base.B2i32(uint32(q) < uint32(av))
P:
	if aw != 1 {
		goto Q
	}
	bd = *(*int64)(unsafe.Add(a, uint32(n)+40))
	be = *(*int64)(unsafe.Add(a, uint32(n)+28))
	w = Y
R:
	h = g + w
	bf = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h+40))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h+32))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h+24))) = bh
	if w != 0 {
		goto S
	}
	r = g
T:
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(r))) = q
Q:
	aB = 24
	aC = W + aB
	if aC != g+c*au {
		V = W
		X = aC
		Z = Y + aB
		n = V
		W = X
		Y = Z
		goto N
	}
	return
L:
	Fn8633(m, 4, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn12051(m, g, c, R, 170, base.B2i32(uint32(c) < 65))
	a = m.M
	goto M
F:
	T = c
	goto G
H:
	v = S
	goto I
O:
	aw = base.B2i32(uint32(aa) < uint32(aZ))
	goto P
U:
	r = g + ay + 24
	goto T
S:
	ax = -24
	ay = w + ax
	a0 = *(*int32)(unsafe.Add(a, uint32(h+-12)))
	az = *(*int32)(unsafe.Add(a, uint32(h+ax)))
	if q == az {
		goto V
	}
	aA = base.B2i32(uint32(q) < uint32(az))
W:
	if aA != 0 {
		w = ay
		goto R
	}
	goto U
V:
	aA = base.B2i32(uint32(aa) < uint32(a0))
	goto W
}
func Fn12325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, D, b, E, k, l, n, F, c, o, G, H, I, p, h int32
	var d, f, e, q, J, r, K, L, s, t, u, i, v, w, x, y int64
	var z, A, B, C, g int64
	j = l1
	D = m.G0
	b = D - 112
	m.G0 = b
	if 1 < uint32(j) {
		h = 28
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(j)
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 999999999 < uint32(k) {
		h = 28
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	if f < 0 {
		g = d
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	e = 0
	q = 1000000000
	n = b + 20
	F = m.G0
	c = F - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if f|int64(-9223372036854775807-1) != e {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
c:
	Fn12736(m, c, q, e, f, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	m.G0 = c + 48
	s = -1
	t = 0
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	i = t - u&1
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if base.B2i32(i^u != t)|base.B2i32(G != 0) != 0 {
		g = s
		goto a
	}
	if i < 0 {
		g = s
		goto a
	}
	v = -1
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	x = w + base.I64_extend_i32_u(k)
	y = 0
	z = base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(w))) + i
	A = y - z&1
	if A < y {
		goto f
	}
	B = x
g:
	if A^z != 0 {
		goto h
	}
	C = B
i:
	g = C
a:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	H = Fn12371(m, b+64, b+24, 1, b+60)
	a = m.M
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (H|I)&65535 != 0 {
		goto j
	}
	p = 0
k:
	h = p
b:
	m.G0 = b + 112
	return h
d:
	if uint64(f) < 2 {
		goto c
	}
	Fn12739(m, c+16, -1, 9223372036854775807, q, e)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(c)+16))
	r = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if e == r {
		goto l
	}
	o = base.B2i32(uint64(r) < uint64(e))
m:
	if o != 0 {
		goto e
	}
	goto c
l:
	o = base.B2i32(uint64(J) < uint64(f))
	goto m
f:
	B = v
	goto g
h:
	C = v
	goto i
j:
	p = 58
	goto k
}
func Fn12613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, b, d, i, t, K, L, o, j, N, e, u, v, w, O, k int32
	var x, c, f, p, y, z, P, Q, g, R, A, l, S, B, C, D int32
	var E, T, F, U, q, V, h, G, H, I, W, n, r, X, s int32
	_ = L
	J = m.G0
	b = J - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = i - d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = base.B2i32(i == d)
	if i == d {
		goto e
	}
	o = b
f:
	if i == d {
		goto g
	}
	j = 2
h:
	N = m.G0
	e = N - 16
	m.G0 = e
	u = -1
	if u < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 28
	k = u
a:
	m.G0 = e + 16
	x = t + l2
	if k == x {
		goto b
	}
	c = k
	f = o
	p = j
	y = x
j:
	if -1 < c {
		goto k
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P | 32
	if p == 2 {
		s = z
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = l2 - Q
c:
	m.G0 = b + 16
	return s
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + X
	s = l2
	goto c
e:
	o = b | 8
	goto f
g:
	j = 1
	goto h
i:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	w = Fn12360(m, K, o, j, e+12)
	a = m.M
	if w != v {
		*(*int32)(unsafe.Add(a, _consts[32])) = w
		k = -1
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = O
	goto a
k:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = base.B2i32(uint32(g) < uint32(c))
	if uint32(g) < uint32(c) {
		goto l
	}
	A = 0
m:
	l = f + A
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(g) < uint32(c) {
		goto n
	}
	B = 0
o:
	C = c - B
	*(*int32)(unsafe.Add(a, uint32(l))) = S + C
	if uint32(g) < uint32(c) {
		goto p
	}
	D = 4
q:
	E = f + D
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = T - C
	F = y - c
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = p - R
	V = m.G0
	h = V - 16
	m.G0 = h
	G = -1
	if G < q {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 28
	n = G
d:
	m.G0 = h + 16
	if F != n {
		c = n
		f = l
		p = q
		y = F
		goto j
	}
	goto b
l:
	A = 8
	goto m
n:
	B = g
	goto o
p:
	D = 12
	goto q
r:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	I = Fn12360(m, U, l, q, h+12)
	a = m.M
	if I != H {
		*(*int32)(unsafe.Add(a, _consts[32])) = I
		n = -1
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = W
	goto d
}
